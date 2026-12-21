// Simulação em processo de um cluster Raft de 5 nós, para o artigo
// "Raft: como o etcd escolhe um líder e nunca perde um dado confirmado"
// do blog L&V. Mensagens passam por canais com atraso de 1 a 3 ms,
// imitando uma rede local. O cenário executado:
//
//  1. eleição inicial;
//  2. 100 escritas replicadas e confirmadas (commit por maioria);
//  3. morte do líder e eleição de um substituto;
//  4. o nó morto reinicia e volta ao cluster;
//  5. partição 2x3: a minoria não confirma nada, a maioria continua;
//  6. cura da partição e convergência dos logs.
//
// Rode com: go run .
package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// ---------- tipos básicos ----------

type entry struct {
	term int
	cmd  string
}

type role int

const (
	roleFollower role = iota
	roleCandidate
	roleLeader
)

func (r role) String() string {
	switch r {
	case roleCandidate:
		return "candidate"
	case roleLeader:
		return "leader"
	default:
		return "follower"
	}
}

// RPCs do Raft (RequestVote e AppendEntries), com as respostas.
type voteReq struct {
	from         int
	term         int
	lastLogIndex int
	lastLogTerm  int
}
type voteResp struct {
	from    int
	term    int
	granted bool
}
type appendReq struct {
	from         int
	term         int
	prevLogIndex int
	prevLogTerm  int
	entries      []entry
	leaderCommit int
}
type appendResp struct {
	from     int
	term     int
	success  bool
	matchIdx int // maior índice que o follower confirmou ter
	conflict int // dica: próximo nextIndex a tentar
}

// ---------- transporte (rede simulada) ----------

type transport struct {
	mu      sync.Mutex
	nodes   map[int]*node
	blocked map[[2]int]bool // pares isolados pela partição
	rng     *rand.Rand
}

func newTransport() *transport {
	return &transport{
		nodes:   make(map[int]*node),
		blocked: make(map[[2]int]bool),
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// send entrega a mensagem com atraso de 1 a 3 ms, se a "rede" permitir.
func (t *transport) send(from, to int, msg any) {
	t.mu.Lock()
	dst := t.nodes[to]
	blocked := t.blocked[[2]int{from, to}]
	delay := time.Duration(1+t.rng.Intn(3)) * time.Millisecond
	t.mu.Unlock()
	if dst == nil || blocked || !dst.isAlive() {
		return
	}
	go func() {
		time.Sleep(delay)
		select {
		case dst.inbox <- msg:
		case <-time.After(100 * time.Millisecond): // rede cheia = perda
		}
	}()
}

func (t *transport) partition(a, b []int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, x := range a {
		for _, y := range b {
			t.blocked[[2]int{x, y}] = true
			t.blocked[[2]int{y, x}] = true
		}
	}
}

func (t *transport) heal() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.blocked = make(map[[2]int]bool)
}

// ---------- nó Raft ----------

const (
	heartbeatEvery = 50 * time.Millisecond
	electionMin    = 150 * time.Millisecond
	electionMax    = 300 * time.Millisecond
)

type node struct {
	id    int
	peers []int
	net   *transport
	rng   *rand.Rand

	mu          sync.Mutex
	alive       atomic.Bool
	role        role
	currentTerm int
	votedFor    int // -1 = ainda não votou neste term
	log         []entry
	commitIndex int
	// estado do líder
	nextIndex  map[int]int
	matchIndex map[int]int
	votes      int

	electionAt  time.Time
	heartbeatAt time.Time
	inbox       chan any
}

func newNode(id int, peers []int, net *transport) *node {
	n := &node{
		id:         id,
		peers:      peers,
		net:        net,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)*7919)),
		role:       roleFollower,
		votedFor:   -1,
		log:        []entry{{term: 0, cmd: ""}}, // índice 0 é sentinela
		nextIndex:  make(map[int]int),
		matchIndex: make(map[int]int),
		inbox:      make(chan any, 1024),
	}
	n.alive.Store(true)
	n.resetElectionTimerLocked()
	return n
}

func (n *node) isAlive() bool { return n.alive.Load() }

func (n *node) kill() { n.alive.Store(false) }

// revive simula o processo subindo de novo: o estado persistente
// (term, voto e log) sobrevive; o nó volta como follower e as
// mensagens que chegaram enquanto ele estava morto são descartadas.
func (n *node) revive() {
drain:
	for {
		select {
		case <-n.inbox:
		default:
			break drain
		}
	}
	n.mu.Lock()
	n.role = roleFollower
	n.resetElectionTimerLocked()
	n.mu.Unlock()
	n.alive.Store(true)
	go n.run()
}

// O timeout de eleição é sorteado a cada reset: é a randomização que
// evita que todos os nós virem candidatos ao mesmo tempo (split vote).
func (n *node) resetElectionTimerLocked() {
	span := electionMax - electionMin
	n.electionAt = time.Now().Add(electionMin + time.Duration(n.rng.Int63n(int64(span))))
}

func (n *node) lastLogIndexLocked() int { return len(n.log) - 1 }
func (n *node) lastLogTermLocked() int  { return n.log[len(n.log)-1].term }

func (n *node) run() {
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case msg := <-n.inbox:
			n.handle(msg)
		case <-tick.C:
			if !n.isAlive() {
				return
			}
			n.onTick()
		}
	}
}

func (n *node) onTick() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.isAlive() {
		return
	}
	now := time.Now()
	if n.role == roleLeader {
		if now.After(n.heartbeatAt) {
			n.broadcastAppendLocked()
			n.heartbeatAt = now.Add(heartbeatEvery)
		}
		return
	}
	if now.After(n.electionAt) {
		n.startElectionLocked()
	}
}

func (n *node) startElectionLocked() {
	n.role = roleCandidate
	n.currentTerm++
	n.votedFor = n.id
	n.votes = 1
	n.resetElectionTimerLocked()
	req := voteReq{
		from:         n.id,
		term:         n.currentTerm,
		lastLogIndex: n.lastLogIndexLocked(),
		lastLogTerm:  n.lastLogTermLocked(),
	}
	for _, p := range n.peers {
		n.net.send(n.id, p, req)
	}
}

func (n *node) becomeLeaderLocked() {
	n.role = roleLeader
	for _, p := range n.peers {
		n.nextIndex[p] = n.lastLogIndexLocked() + 1
		n.matchIndex[p] = 0
	}
	// Entrada no-op no início do term: é assim que o líder confirma
	// entradas de terms anteriores (só se confirma por contagem
	// entradas do term atual). O etcd faz o mesmo.
	n.log = append(n.log, entry{term: n.currentTerm, cmd: "noop"})
	n.broadcastAppendLocked()
	n.heartbeatAt = time.Now().Add(heartbeatEvery)
}

func (n *node) stepDownLocked(term int) {
	n.role = roleFollower
	n.currentTerm = term
	n.votedFor = -1
	n.resetElectionTimerLocked()
}

func (n *node) handle(msg any) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.isAlive() {
		return
	}
	switch m := msg.(type) {
	case voteReq:
		n.onVoteReqLocked(m)
	case voteResp:
		n.onVoteRespLocked(m)
	case appendReq:
		n.onAppendReqLocked(m)
	case appendResp:
		n.onAppendRespLocked(m)
	}
}

func (n *node) onVoteReqLocked(m voteReq) {
	resp := voteResp{from: n.id, term: n.currentTerm}
	if m.term < n.currentTerm {
		n.net.send(n.id, m.from, resp)
		return
	}
	if m.term > n.currentTerm {
		n.stepDownLocked(m.term)
	}
	// A restrição que salva o sistema: só voto em candidato cujo log
	// esteja pelo menos tão atualizado quanto o meu. Compara primeiro
	// o term da última entrada, depois o tamanho do log.
	myLastTerm := n.lastLogTermLocked()
	upToDate := m.lastLogTerm > myLastTerm ||
		(m.lastLogTerm == myLastTerm && m.lastLogIndex >= n.lastLogIndexLocked())
	if (n.votedFor == -1 || n.votedFor == m.from) && upToDate {
		n.votedFor = m.from
		resp.granted = true
		n.resetElectionTimerLocked()
	}
	resp.term = n.currentTerm
	n.net.send(n.id, m.from, resp)
}

func (n *node) onVoteRespLocked(m voteResp) {
	if m.term > n.currentTerm {
		n.stepDownLocked(m.term)
		return
	}
	if n.role != roleCandidate || m.term != n.currentTerm || !m.granted {
		return
	}
	n.votes++
	if n.votes > (len(n.peers)+1)/2 {
		n.becomeLeaderLocked()
	}
}

func (n *node) onAppendReqLocked(m appendReq) {
	resp := appendResp{from: n.id, term: n.currentTerm}
	if m.term < n.currentTerm {
		n.net.send(n.id, m.from, resp)
		return
	}
	// Líder legítimo deste term: viro follower e reinicio o relógio.
	if m.term > n.currentTerm || n.role != roleFollower {
		n.stepDownLocked(m.term)
	}
	n.resetElectionTimerLocked()

	// Log matching: a entrada anterior precisa existir e bater o term.
	if m.prevLogIndex > n.lastLogIndexLocked() {
		resp.conflict = n.lastLogIndexLocked() + 1
		n.net.send(n.id, m.from, resp)
		return
	}
	if n.log[m.prevLogIndex].term != m.prevLogTerm {
		// Dica de conflito: volta até o início do term divergente.
		conflictTerm := n.log[m.prevLogIndex].term
		i := m.prevLogIndex
		for i > 1 && n.log[i-1].term == conflictTerm {
			i--
		}
		resp.conflict = i
		n.net.send(n.id, m.from, resp)
		return
	}
	// Sobrescreve qualquer cauda divergente e anexa o que falta.
	// Entradas confirmadas (commit) nunca estão nessa cauda.
	keep := m.prevLogIndex + 1
	for i, e := range m.entries {
		idx := keep + i
		if idx < len(n.log) {
			if n.log[idx].term != e.term {
				n.log = n.log[:idx]
				n.log = append(n.log, m.entries[i:]...)
				break
			}
		} else {
			n.log = append(n.log, m.entries[i:]...)
			break
		}
	}
	if m.leaderCommit > n.commitIndex {
		n.commitIndex = min(m.leaderCommit, n.lastLogIndexLocked())
	}
	resp.success = true
	resp.matchIdx = m.prevLogIndex + len(m.entries)
	resp.term = n.currentTerm
	n.net.send(n.id, m.from, resp)
}

func (n *node) onAppendRespLocked(m appendResp) {
	if m.term > n.currentTerm {
		n.stepDownLocked(m.term)
		return
	}
	if n.role != roleLeader || m.term != n.currentTerm {
		return
	}
	if m.success {
		if m.matchIdx > n.matchIndex[m.from] {
			n.matchIndex[m.from] = m.matchIdx
			n.nextIndex[m.from] = m.matchIdx + 1
		}
		n.advanceCommitLocked()
		// Se ainda há entradas para esse follower, manda já.
		if n.nextIndex[m.from] <= n.lastLogIndexLocked() {
			n.sendAppendLocked(m.from)
		}
		return
	}
	// Falhou a checagem de consistência: recua e tenta de novo.
	if m.conflict > 0 && m.conflict < n.nextIndex[m.from] {
		n.nextIndex[m.from] = m.conflict
	} else if n.nextIndex[m.from] > 1 {
		n.nextIndex[m.from]--
	}
	n.sendAppendLocked(m.from)
}

// O commit só avança até um índice que a maioria já tem — e, pela
// regra do Raft, só contando entradas do term atual do líder.
func (n *node) advanceCommitLocked() {
	majority := (len(n.peers)+1)/2 + 1
	for idx := n.lastLogIndexLocked(); idx > n.commitIndex; idx-- {
		if n.log[idx].term != n.currentTerm {
			continue
		}
		count := 1 // o próprio líder
		for _, p := range n.peers {
			if n.matchIndex[p] >= idx {
				count++
			}
		}
		if count >= majority {
			n.commitIndex = idx
			n.broadcastAppendLocked() // avisa os followers do novo commit
			return
		}
	}
}

func (n *node) sendAppendLocked(to int) {
	next := n.nextIndex[to]
	if next < 1 {
		next = 1
	}
	if next > n.lastLogIndexLocked()+1 {
		next = n.lastLogIndexLocked() + 1
	}
	prev := next - 1
	entries := append([]entry(nil), n.log[next:]...)
	n.net.send(n.id, to, appendReq{
		from:         n.id,
		term:         n.currentTerm,
		prevLogIndex: prev,
		prevLogTerm:  n.log[prev].term,
		entries:      entries,
		leaderCommit: n.commitIndex,
	})
}

func (n *node) broadcastAppendLocked() {
	for _, p := range n.peers {
		n.sendAppendLocked(p)
	}
}

// propose anexa a entrada no líder e devolve o índice dela.
func (n *node) propose(cmd string) (int, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.isAlive() || n.role != roleLeader {
		return 0, false
	}
	n.log = append(n.log, entry{term: n.currentTerm, cmd: cmd})
	idx := n.lastLogIndexLocked()
	n.broadcastAppendLocked()
	return idx, true
}

type snapshot struct {
	id          int
	role        role
	term        int
	logLen      int
	commitIndex int
	cmds        []string
}

func (n *node) snapshot() snapshot {
	n.mu.Lock()
	defer n.mu.Unlock()
	cmds := make([]string, len(n.log))
	for i, e := range n.log {
		cmds[i] = e.cmd
	}
	return snapshot{
		id: n.id, role: n.role, term: n.currentTerm,
		logLen: len(n.log) - 1, commitIndex: n.commitIndex, cmds: cmds,
	}
}

// ---------- cenário ----------

func findLeader(nodes []*node) *node {
	for _, n := range nodes {
		if s := n.snapshot(); n.isAlive() && s.role == roleLeader {
			return n
		}
	}
	return nil
}

func waitFor(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return cond()
}

// write propõe no líder e espera o commit; devolve a latência.
func write(leader *node, cmd string, timeout time.Duration) (time.Duration, bool) {
	start := time.Now()
	idx, ok := leader.propose(cmd)
	if !ok {
		return 0, false
	}
	done := waitFor(timeout, func() bool {
		return leader.snapshot().commitIndex >= idx
	})
	return time.Since(start), done
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

func main() {
	net := newTransport()
	const size = 5
	nodes := make([]*node, size)
	for i := 0; i < size; i++ {
		var peers []int
		for j := 0; j < size; j++ {
			if j != i {
				peers = append(peers, j)
			}
		}
		nodes[i] = newNode(i, peers, net)
		net.nodes[i] = nodes[i]
	}
	for _, n := range nodes {
		go n.run()
	}

	fmt.Println("== 1. Eleição inicial (5 nós) ==")
	start := time.Now()
	waitFor(5*time.Second, func() bool { return findLeader(nodes) != nil })
	leader := findLeader(nodes)
	ls := leader.snapshot()
	fmt.Printf("líder eleito: nó %d (term %d) em %.0f ms\n", ls.id, ls.term, ms(time.Since(start)))

	fmt.Println("\n== 2. Replicação: 100 escritas confirmadas por maioria ==")
	var lat []time.Duration
	wStart := time.Now()
	for i := 1; i <= 100; i++ {
		d, ok := write(leader, fmt.Sprintf("set /chave/%d = valor-%d", i, i), 2*time.Second)
		if !ok {
			fmt.Printf("escrita %d NÃO confirmou\n", i)
			return
		}
		lat = append(lat, d)
	}
	total := time.Since(wStart)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	var sum time.Duration
	for _, d := range lat {
		sum += d
	}
	fmt.Printf("100/100 confirmadas em %.0f ms | latência média %.1f ms | p95 %.1f ms | maior %.1f ms\n",
		ms(total), ms(sum)/100, ms(lat[94]), ms(lat[99]))
	ls = leader.snapshot()
	fmt.Printf("log do líder: %d entradas, commitIndex %d\n", ls.logLen, ls.commitIndex)

	fmt.Println("\n== 3. Morte do líder ==")
	oldLeader := leader
	killAt := time.Now()
	oldLeader.kill()
	var newLeader *node
	waitFor(5*time.Second, func() bool {
		for _, n := range nodes {
			if n != oldLeader && n.isAlive() && n.snapshot().role == roleLeader {
				newLeader = n
				return true
			}
		}
		return false
	})
	electMs := ms(time.Since(killAt))
	d, ok := write(newLeader, "set /depois-da-queda = ok", 2*time.Second)
	ns := newLeader.snapshot()
	fmt.Printf("nó %d morreu; nó %d virou líder (term %d) %.0f ms depois\n",
		oldLeader.id, ns.id, ns.term, electMs)
	fmt.Printf("primeira escrita pós-queda confirmada: %v (latência %.1f ms, total desde a queda %.0f ms)\n",
		ok, ms(d), ms(time.Since(killAt)))
	leader = newLeader

	fmt.Println("\n== 4. O nó morto reinicia e volta ao cluster ==")
	reviveAt := time.Now()
	oldLeader.revive()
	caughtUp := waitFor(5*time.Second, func() bool {
		return oldLeader.snapshot().commitIndex >= leader.snapshot().commitIndex
	})
	fmt.Printf("nó %d voltou como follower e alcançou o commitIndex %d em %.0f ms (alcançou: %v)\n",
		oldLeader.id, oldLeader.snapshot().commitIndex, ms(time.Since(reviveAt)), caughtUp)

	fmt.Println("\n== 5. Partição 2x3 (líder atual + 1 follower isolados) ==")
	var minority, majority []int
	minority = append(minority, leader.id)
	for _, n := range nodes {
		if n == leader {
			continue
		}
		if len(minority) < 2 {
			minority = append(minority, n.id)
		} else {
			majority = append(majority, n.id)
		}
	}
	net.partition(minority, majority)
	fmt.Printf("minoria: nós %v | maioria: nós %v\n", minority, majority)

	var majLeader *node
	waitFor(5*time.Second, func() bool {
		for _, id := range majority {
			if nodes[id].snapshot().role == roleLeader {
				majLeader = nodes[id]
				return true
			}
		}
		return false
	})
	majSnap := majLeader.snapshot()
	fmt.Printf("maioria elegeu o nó %d (term %d)\n", majSnap.id, majSnap.term)

	majOK := 0
	for i := 1; i <= 20; i++ {
		if _, ok := write(majLeader, fmt.Sprintf("set /maioria/%d = v%d", i, i), 2*time.Second); ok {
			majOK++
		}
	}
	fmt.Printf("escritas na maioria: %d/20 confirmadas\n", majOK)

	// Na minoria, o líder velho ainda se acha líder: aceita a escrita
	// no log local, mas ela nunca confirma (2 de 5 não é maioria).
	minSnapBefore := leader.snapshot()
	_, minOK := write(leader, "set /minoria = nao-vai-confirmar", 600*time.Millisecond)
	minSnap := leader.snapshot()
	fmt.Printf("escrita na minoria confirmou? %v (esperado 600 ms) | log do líder isolado: %d entradas, commitIndex parado em %d (antes: %d)\n",
		minOK, minSnap.logLen, minSnap.commitIndex, minSnapBefore.commitIndex)

	fmt.Println("\n== 6. Cura da partição e convergência ==")
	healAt := time.Now()
	net.heal()
	converged := waitFor(5*time.Second, func() bool {
		ref := majLeader.snapshot()
		for _, n := range nodes {
			if !n.isAlive() {
				continue
			}
			s := n.snapshot()
			if s.commitIndex != ref.commitIndex || s.logLen != ref.logLen {
				return false
			}
			for i := range ref.cmds {
				if s.cmds[i] != ref.cmds[i] {
					return false
				}
			}
		}
		return true
	})
	fmt.Printf("logs convergiram: %v em %.0f ms\n", converged, ms(time.Since(healAt)))
	for _, n := range nodes {
		if !n.isAlive() {
			fmt.Printf("nó %d: morto\n", n.id)
			continue
		}
		s := n.snapshot()
		fmt.Printf("nó %d: %s, term %d, log com %d entradas, commitIndex %d\n",
			s.id, s.role, s.term, s.logLen, s.commitIndex)
	}
	// A escrita da minoria sumiu do log final?
	found := false
	for _, c := range majLeader.snapshot().cmds {
		if c == "set /minoria = nao-vai-confirmar" {
			found = true
		}
	}
	fmt.Printf("a escrita não confirmada da minoria está no log final? %v\n", found)
}
