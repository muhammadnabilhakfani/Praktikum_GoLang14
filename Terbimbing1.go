package main

import "fmt"

func main() {
	var N int
	var i int

	fmt.Scan(&N)

	for i = 1; i<= N; i++ {
		if i % 2 != 0 {
			fmt.Print(i, " ")
		}
	}
}

// MUHAMMAD NABIL HAKFANI 109082600111
