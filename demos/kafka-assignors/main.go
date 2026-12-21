// Demonstração das quatro estratégias de atribuição de partições do Kafka
// (RangeAssignor, RoundRobinAssignor, StickyAssignor e
// CooperativeStickyAssignor), implementadas de forma fiel e simplificada.
//
// Cenários medidos:
//
//	A) 1 tópico, 12 partições, 3 consumidores -> um consumidor sai.
//	B) 1 tópico, 12 partições, 3 consumidores -> um quarto consumidor entra.
//	C) 2 tópicos x 4 partições, 3 consumidores (desequilíbrio do Range).
//
// Métricas:
//   - "mudam de dono": partições cujo consumidor final é diferente do inicial
//     (inclui as órfãs do consumidor que saiu).
//   - "revogadas": partições que um membro vivo precisa soltar durante o
//     rebalanceamento — ou seja, que param de ser consumidas no processo.
//     No protocolo eager, todo membro vivo revoga tudo o que tem.
//     No cooperativo, só revoga o que vai trocar de dono.
package main

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
)

// TopicPartition identifica uma partição de um tópico.
type TopicPartition struct {
	Topic     string
	Partition int
}

func (tp TopicPartition) String() string {
	return fmt.Sprintf("%s-%d", tp.Topic, tp.Partition)
}

// Assignment é o resultado de um assignor: consumidor -> partições dele.
type Assignment map[string][]TopicPartition

// subscriptions diz quais tópicos cada consumidor assina.
// topics diz quantas partições cada tópico tem.
type scenario struct {
	topics        map[string]int
	subscriptions map[string][]string
}

func (s scenario) consumers() []string {
	out := make([]string, 0, len(s.subscriptions))
	for c := range s.subscriptions {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func (s scenario) subscribersOf(topic string) []string {
	var out []string
	for _, c := range s.consumers() {
		for _, t := range s.subscriptions[c] {
			if t == topic {
				out = append(out, c)
			}
		}
	}
	return out
}

func (s scenario) allPartitions() []TopicPartition {
	var out []TopicPartition
	for topic, n := range s.topics {
		for p := 0; p < n; p++ {
			out = append(out, TopicPartition{topic, p})
		}
	}
	return out
}

// rangeAssign replica o RangeAssignor: para cada tópico, faixas contíguas
// de partições entre os consumidores que assinam o tópico. Os primeiros
// consumidores da lista levam a partição extra quando a divisão não é exata
// — em TODOS os tópicos, e é aí que mora o desequilíbrio.
func rangeAssign(s scenario) Assignment {
	out := Assignment{}
	for topic, n := range s.topics {
		subs := s.subscribersOf(topic)
		if len(subs) == 0 {
			continue
		}
		per := n / len(subs)
		extra := n % len(subs)
		for i, c := range subs {
			start := per*i + min(i, extra)
			length := per
			if i < extra {
				length++
			}
			for p := start; p < start+length; p++ {
				out[c] = append(out[c], TopicPartition{topic, p})
			}
		}
	}
	return out
}

// roundRobinAssign replica o RoundRobinAssignor: junta as partições de
// todos os tópicos, ordena (número da partição, depois hash do nome do
// tópico — como no cliente Java) e distribui uma a uma, em roda, pulando
// quem não assina o tópico da partição da vez. Ignora a atribuição anterior.
func roundRobinAssign(s scenario) Assignment {
	partitions := s.allPartitions()
	sort.Slice(partitions, func(i, j int) bool {
		if partitions[i].Partition != partitions[j].Partition {
			return partitions[i].Partition < partitions[j].Partition
		}
		return topicHash(partitions[i].Topic) < topicHash(partitions[j].Topic)
	})

	consumers := s.consumers()
	out := Assignment{}
	next := 0
	for _, tp := range partitions {
		// Avança na roda até achar um consumidor que assina o tópico.
		for !subscribes(s, consumers[next%len(consumers)], tp.Topic) {
			next++
		}
		c := consumers[next%len(consumers)]
		out[c] = append(out[c], tp)
		next++
	}
	return out
}

func topicHash(topic string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(topic))
	return h.Sum32()
}

func subscribes(s scenario, consumer, topic string) bool {
	for _, t := range s.subscriptions[consumer] {
		if t == topic {
			return true
		}
	}
	return false
}

// alive diz se o consumidor ainda é membro do grupo.
func alive(s scenario, consumer string) bool {
	_, ok := s.subscriptions[consumer]
	return ok
}

// stickyAssign replica o espírito do StickyAssignor (e, portanto, a
// atribuição final do CooperativeStickyAssignor, que usa o mesmo cálculo):
// parte da atribuição anterior, mantém tudo o que ainda faz sentido,
// distribui as órfãs para os menos carregados e só move o necessário
// para reequilibrar.
func stickyAssign(s scenario, previous Assignment) Assignment {
	out := Assignment{}
	owned := map[TopicPartition]bool{}
	for c, parts := range previous {
		if !alive(s, c) {
			continue // consumidor saiu: as partições dele viram órfãs
		}
		for _, tp := range parts {
			if subscribes(s, c, tp.Topic) {
				out[c] = append(out[c], tp)
				owned[tp] = true
			}
		}
	}
	return rebalanceMinimally(s, out, owned)
}

// rebalanceMinimally distribui as partições órfãs (ou novas) para os
// consumidores elegíveis menos carregados e depois move o mínimo
// necessário para equilibrar o grupo.
func rebalanceMinimally(s scenario, out Assignment, owned map[TopicPartition]bool) Assignment {
	var orphans []TopicPartition
	for _, tp := range s.allPartitions() {
		if !owned[tp] {
			orphans = append(orphans, tp)
		}
	}
	sortPartitions(orphans)
	for _, tp := range orphans {
		c := leastLoaded(s, out, tp.Topic)
		out[c] = append(out[c], tp)
	}

	// Reequilibra movendo o mínimo: enquanto a diferença entre o mais e o
	// menos carregado for maior que 1, move uma partição do primeiro para
	// o segundo.
	for {
		hi, lo := mostAndLeastLoaded(s, out)
		if len(out[hi])-len(out[lo]) <= 1 {
			break
		}
		// Move a última partição (ordenada) do mais carregado que o menos
		// carregado assina.
		sortPartitions(out[hi])
		moved := false
		for i := len(out[hi]) - 1; i >= 0; i-- {
			if subscribes(s, lo, out[hi][i].Topic) {
				out[lo] = append(out[lo], out[hi][i])
				out[hi] = append(out[hi][:i], out[hi][i+1:]...)
				moved = true
				break
			}
		}
		if !moved {
			break
		}
	}
	return out
}

func leastLoaded(s scenario, a Assignment, topic string) string {
	best := ""
	for _, c := range s.consumers() {
		if !subscribes(s, c, topic) {
			continue
		}
		if best == "" || len(a[c]) < len(a[best]) {
			best = c
		}
	}
	return best
}

func mostAndLeastLoaded(s scenario, a Assignment) (hi, lo string) {
	for _, c := range s.consumers() {
		if hi == "" || len(a[c]) > len(a[hi]) {
			hi = c
		}
		if lo == "" || len(a[c]) < len(a[lo]) {
			lo = c
		}
	}
	return hi, lo
}

func sortPartitions(parts []TopicPartition) {
	sort.Slice(parts, func(i, j int) bool {
		if parts[i].Topic != parts[j].Topic {
			return parts[i].Topic < parts[j].Topic
		}
		return parts[i].Partition < parts[j].Partition
	})
}

// ownerOf inverte uma atribuição: partição -> consumidor.
func ownerOf(a Assignment) map[TopicPartition]string {
	out := map[TopicPartition]string{}
	for c, parts := range a {
		for _, tp := range parts {
			out[tp] = c
		}
	}
	return out
}

// moved conta quantas partições trocaram de dono entre duas atribuições.
func moved(before, after Assignment) int {
	b, a := ownerOf(before), ownerOf(after)
	n := 0
	for tp, owner := range a {
		if b[tp] != owner {
			n++
		}
	}
	return n
}

// revokedEager: no protocolo eager, todo membro vivo revoga todas as suas
// partições antes da nova atribuição.
func revokedEager(before Assignment, alive map[string]bool) int {
	n := 0
	for c, parts := range before {
		if alive[c] {
			n += len(parts)
		}
	}
	return n
}

// revokedCooperative: no protocolo cooperativo, um membro vivo só revoga
// as partições que vão trocar de dono.
func revokedCooperative(before, after Assignment, alive map[string]bool) int {
	b, a := ownerOf(before), ownerOf(after)
	n := 0
	for tp, owner := range b {
		if alive[owner] && a[tp] != owner {
			n++
		}
	}
	return n
}

func formatAssignment(a Assignment) string {
	consumers := make([]string, 0, len(a))
	for c := range a {
		consumers = append(consumers, c)
	}
	sort.Strings(consumers)
	var lines []string
	for _, c := range consumers {
		parts := append([]TopicPartition(nil), a[c]...)
		sortPartitions(parts)
		names := make([]string, len(parts))
		for i, tp := range parts {
			names[i] = tp.String()
		}
		lines = append(lines, fmt.Sprintf("  %s (%d): %s", c, len(parts), strings.Join(names, " ")))
	}
	return strings.Join(lines, "\n")
}

func aliveSet(consumers []string) map[string]bool {
	out := map[string]bool{}
	for _, c := range consumers {
		out[c] = true
	}
	return out
}

// runRebalance roda um cenário de rebalanceamento para as quatro
// estratégias: cada uma calcula a atribuição inicial com o grupo completo
// e depois recalcula com o grupo novo.
func runRebalance(title string, before, after scenario) {
	fmt.Println(title)
	strategies := []struct {
		name        string
		assign      func(s scenario, previous Assignment) Assignment
		cooperative bool
	}{
		{"RangeAssignor", func(s scenario, _ Assignment) Assignment { return rangeAssign(s) }, false},
		{"RoundRobinAssignor", func(s scenario, _ Assignment) Assignment { return roundRobinAssign(s) }, false},
		{"StickyAssignor", stickyAssign, false},
		{"CooperativeStickyAssignor", stickyAssign, true},
	}
	alive := aliveSet(after.consumers())
	for _, st := range strategies {
		initial := st.assign(before, Assignment{})
		final := st.assign(after, initial)
		revoked := revokedEager(initial, alive)
		if st.cooperative {
			revoked = revokedCooperative(initial, final, alive)
		}
		fmt.Printf("%s: mudam de dono=%d revogadas=%d\n", st.name, moved(initial, final), revoked)
		fmt.Println(" antes:")
		fmt.Println(formatAssignment(initial))
		fmt.Println(" depois:")
		fmt.Println(formatAssignment(final))
	}
	fmt.Println()
}

func main() {
	oneTopic := func(consumers ...string) scenario {
		subs := map[string][]string{}
		for _, c := range consumers {
			subs[c] = []string{"pedidos"}
		}
		return scenario{topics: map[string]int{"pedidos": 12}, subscriptions: subs}
	}

	// Cenário A: 12 partições, 3 consumidores -> um sai.
	runRebalance(
		"=== Cenário A: pedidos (12 partições), c1+c2+c3 -> c3 sai ===",
		oneTopic("c1", "c2", "c3"),
		oneTopic("c1", "c2"),
	)

	// Cenário B: 12 partições, 3 consumidores -> um quarto entra.
	runRebalance(
		"=== Cenário B: pedidos (12 partições), c1+c2+c3 -> c4 entra ===",
		oneTopic("c1", "c2", "c3"),
		oneTopic("c1", "c2", "c3", "c4"),
	)

	// Cenário C: dois tópicos, divisão não exata — o desequilíbrio do Range.
	twoTopics := scenario{
		topics: map[string]int{"pedidos": 4, "pagamentos": 4},
		subscriptions: map[string][]string{
			"c1": {"pagamentos", "pedidos"},
			"c2": {"pagamentos", "pedidos"},
			"c3": {"pagamentos", "pedidos"},
		},
	}
	fmt.Println("=== Cenário C: pedidos+pagamentos (4 partições cada), 3 consumidores ===")
	fmt.Println("RangeAssignor:")
	fmt.Println(formatAssignment(rangeAssign(twoTopics)))
	fmt.Println("RoundRobinAssignor:")
	fmt.Println(formatAssignment(roundRobinAssign(twoTopics)))
}
