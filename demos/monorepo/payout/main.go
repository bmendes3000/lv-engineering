// Payout: debita o saldo do vendedor para pagar via Pix.
package main

import (
	"fmt"

	"example.com/tramo/ledger"
)

func main() {
	l, err := ledger.Novo("vendedor-42", "pix-externo", 5272)
	if err != nil {
		panic(err)
	}
	fmt.Printf("payout: lançamento %+v\n", l)
}
