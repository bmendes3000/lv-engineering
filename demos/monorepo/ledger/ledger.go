// Package ledger é o pacote compartilhado do monorepo: a regra de
// lançamento em partidas dobradas que todos os serviços usam.
package ledger

import "errors"

// Lancamento é um lançamento contábil: débito e crédito sempre iguais.
type Lancamento struct {
	ContaDebito  string
	ContaCredito string
	ValorCentavos int64
}

// Novo valida e cria um lançamento. Valor precisa ser positivo e as
// contas precisam ser diferentes — dinheiro não nasce do nada.
func Novo(debito, credito string, valorCentavos int64) (Lancamento, error) {
	if valorCentavos <= 0 {
		return Lancamento{}, errors.New("valor deve ser positivo")
	}
	if debito == credito {
		return Lancamento{}, errors.New("débito e crédito devem ser contas diferentes")
	}
	return Lancamento{ContaDebito: debito, ContaCredito: credito, ValorCentavos: valorCentavos}, nil
}

// Comissao calcula a comissão da plataforma em centavos (12%).
func Comissao(valorCentavos int64) int64 {
	return (valorCentavos * 12) / 100
}

