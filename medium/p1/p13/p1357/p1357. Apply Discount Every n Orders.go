package p1357

import "math"

const t = 10e5

type Cashier struct {
	n        int
	discount int
	products map[int]int
	prices   []int
	current  int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	m := make(map[int]int, len(products))
	for i, product := range products {
		m[product] = i
	}
	return Cashier{n: n, discount: discount, products: m, prices: prices, current: 1}
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	total := 0
	for i, p := range product {
		index := this.products[p]
		total += this.prices[index] * amount[i]
	}

	var k float64 = 1
	if this.current%this.n == 0 {
		k = (100.0 - float64(this.discount)) / 100.0
	}
	res := math.Round(k*float64(total*t)) / t
	this.current++
	return res
}

func run(comands []string, param []any) []any {
	var cashier Cashier
	res := make([]any, 0, len(comands))
	for i, c := range comands {
		switch c {
		case "Cashier":
			slice := param[i].([]any)
			cashier = Constructor(slice[0].(int), slice[1].(int), slice[2].([]int), slice[3].([]int))
			res = append(res, nil)
		case "getBill":
			slice := param[i].([][]int)
			res = append(res, cashier.GetBill(slice[0], slice[1]))
		}
	}
	return res
}
