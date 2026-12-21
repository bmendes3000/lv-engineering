package ledger

import "testing"

func TestNovoRejeitaValorInvalido(t *testing.T) {
	if _, err := Novo("a", "b", 0); err == nil {
		t.Fatal("esperava erro para valor zero")
	}
	if _, err := Novo("a", "a", 100); err == nil {
		t.Fatal("esperava erro para contas iguais")
	}
}

func TestComissao(t *testing.T) {
	if got := Comissao(5990); got != 718 {
		t.Fatalf("Comissao(5990) = %d, esperado 718", got)
	}
}
