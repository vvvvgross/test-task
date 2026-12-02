package main

import (
	"fmt"
	"strconv"
)

func main() {
	solve(8, 0, 9, 1, "9")
}

func solve(digit, sum, current, sign int, expr string) {
	if digit < 0 {
		if sum+sign*current == 200 {
			fmt.Println(expr + "=200")
		}

		return
	}

	dStr := strconv.Itoa(digit)

	solve(digit-1, sum+(sign*current), digit, 1, expr+"+"+dStr)

	solve(digit-1, sum+(sign*current), digit, -1, expr+"-"+dStr)

	solve(digit-1, sum, current*10+digit, sign, expr+dStr)
}
