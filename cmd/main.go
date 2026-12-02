// Напишите, пожалуйста, программу на любом языке программирования,
// которая поместит + (2+3), - (3-2), или ничего ( ) в промежутках
// между цифрами от 9 до 0 (в таком порядке) так, чтобы в результате
// получилось 200. Например: 98+76-5+43-2-10=200.

package main

import (
	"fmt"
	"iter"
	"strconv"
)

const EXPECTED_RES int = 200
/*
Функция productRepeat вычисляет декартово множество длины n из переданных элементов слайса items
и возвращает итератор по данным комбинациям
*/
func productRepeat[T any](items []T, n int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		if n == 0 {
			yield([]T{})
			return
		}
		if n < 0 || len(items) == 0 {
			return
		}

		indxs := make([]int, n)
		results := make([]T, n)

		for {
			for i, idx := range indxs {
				results[i] = items[idx]
			}

			out := make([]T, n)
			copy(out, results)
			if !yield(out) {
				return
			}

			next := n - 1 // Сдвиг справа налево
			for next >= 0 && (indxs[next]+1 >= len(items)) {
				next--
			}

			if next < 0 {
				return
			}

			indxs[next]++
			for i := next + 1; i < n; i++ {
				indxs[i] = 0
			}

		}
	}

}

/*
Функция findExpressionsForReqSum находит все возможные комбинации цифр от 9 до 0 с операторами +, - или склеивания,
которые дают требуемый результат target
*/
func findExpressionsForReqSum(target int) []string {
	digits := [10]int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
	ops := []string{"+", "-", ""}
	result := []string{}
	for combo := range productRepeat(ops, len(digits)-1) {
		expr := strconv.Itoa(digits[0])
		total := 0
		cur := digits[0]
		sign := 1
		for i, op := range combo {
			d := digits[i+1]
			if op == "" {
				cur = cur*10 + d
			} else {
				total += sign * cur
				if op == "+" {
					sign = 1
				} else {
					sign = -1
				}
				cur = d
			}
			expr += op + strconv.Itoa(d)
		}

		total += sign * cur

		if total == target {
			result = append(result, expr)
		}
	}
	return result
}

func main() {
	res := findExpressionsForReqSum(EXPECTED_RES)
	for i, v := range res {
		fmt.Printf("%d. %s\n", i, v)
	}
}
