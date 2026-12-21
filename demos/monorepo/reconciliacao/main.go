// Reconciliação: confere se débitos e créditos fecham no dia.
package main

import (
	"fmt"

	"example.com/tramo/ledger"
)

func main() {
	l, err := ledger.Novo("caixa", "vendedor-42", 5272)
	if err != nil {
		panic(err)
	}
	fmt.Printf("reconciliacao: conferindo %+v\n", l)
}
