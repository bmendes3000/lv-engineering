// Demo educacional: colateralização, health factor, liquidação e
// arbitragem de peg de uma stablecoin. Números determinísticos,
// sem rede e sem preço real — é uma simulação de mecanismo.
package main

import "fmt"

// Vault é uma posição sobrecolateralizada estilo Maker/Sky:
// trava colateral volátil e emite stablecoin contra ele.
type Vault struct {
	CollateralETH      float64 // colateral travado (ETH)
	Debt               float64 // stablecoins emitidas (dívida, em US$)
	LiquidationRatio   float64 // razão mínima, ex.: 1.50 = 150%
	LiquidationPenalty float64 // bônus do liquidante, ex.: 0.13 = 13%
}

// Ratio devolve a razão de colateralização: valor do colateral / dívida.
func (v Vault) Ratio(ethPrice float64) float64 {
	return v.CollateralETH * ethPrice / v.Debt
}

// HealthFactor resume a distância até a liquidação num número só:
// acima de 1 a posição está segura; abaixo de 1, pode ser liquidada.
func (v Vault) HealthFactor(ethPrice float64) float64 {
	return v.Ratio(ethPrice) / v.LiquidationRatio
}

// Liquidate executa uma liquidação parcial: o liquidante paga
// repayFraction da dívida e recebe colateral no valor pago + penalidade.
// Devolve o ETH entregue ao liquidante e a posição restante.
func (v *Vault) Liquidate(ethPrice, repayFraction float64) (seizedETH float64) {
	repaid := v.Debt * repayFraction
	seizedETH = repaid * (1 + v.LiquidationPenalty) / ethPrice
	v.CollateralETH -= seizedETH
	v.Debt -= repaid
	return seizedETH
}

// ArbitrageProfit calcula o lucro bruto de arbitrar o peg com
// mint/redeem a US$ 1,00: comprar abaixo de 1 e resgatar a 1,
// ou emitir a 1 e vender acima de 1.
func ArbitrageProfit(marketPrice, amount float64) float64 {
	if marketPrice < 1 {
		return amount * (1 - marketPrice) // compra barato, resgata a 1
	}
	return amount * (marketPrice - 1) // emite a 1, vende caro
}

func main() {
	v := Vault{
		CollateralETH:      10,
		Debt:               10_000,
		LiquidationRatio:   1.50,
		LiquidationPenalty: 0.13,
	}

	fmt.Println("== Posição sobrecolateralizada ==")
	fmt.Printf("Colateral: %.0f ETH | Dívida: %.0f stablecoins | Liquidação abaixo de %.0f%%\n",
		v.CollateralETH, v.Debt, v.LiquidationRatio*100)
	for _, price := range []float64{3000, 2500, 2000, 1600, 1500, 1400} {
		status := "segura"
		if v.HealthFactor(price) < 1 {
			status = "LIQUIDÁVEL"
		}
		fmt.Printf("ETH a US$ %6.0f -> colateral US$ %7.0f | razão %5.1f%% | health factor %.3f | %s\n",
			price, v.CollateralETH*price, v.Ratio(price)*100, v.HealthFactor(price), status)
	}

	fmt.Println("\n== Liquidação parcial a ETH = US$ 1.400 ==")
	seized := v.Liquidate(1400, 0.50)
	fmt.Printf("Liquidante paga US$ 5.000 (50%% da dívida) e recebe %.4f ETH (US$ %.0f com penalidade de 13%%)\n",
		seized, seized*1400)
	fmt.Printf("Posição restante: %.4f ETH (US$ %.0f) | dívida US$ %.0f | razão %.1f%% | health factor %.3f\n",
		v.CollateralETH, v.CollateralETH*1400, v.Debt, v.Ratio(1400)*100, v.HealthFactor(1400))

	fmt.Println("\n== Arbitragem de peg (mint/redeem a US$ 1,00) ==")
	for _, price := range []float64{0.98, 0.995, 1.005, 1.02} {
		side := "comprar no mercado e resgatar a 1,00"
		if price > 1 {
			side = "emitir a 1,00 e vender no mercado"
		}
		fmt.Printf("Preço de mercado US$ %.3f -> %s: lucro bruto de US$ %.0f em 10.000 unidades\n",
			price, side, ArbitrageProfit(price, 10_000))
	}
}
