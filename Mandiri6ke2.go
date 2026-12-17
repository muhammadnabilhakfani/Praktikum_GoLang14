package main

import "fmt"
func main() {
	var k int
	fmt.Print("Nilai K = ")
	fmt.Scan(&k)

	akar2 := 1.0
	for i := 0; i <= k; i++ {
		fi := float64(i)
		pembilang := (4*fi + 2) * (4*fi + 2)
		penyebut := (4*fi + 1) * (4*fi + 3)
		akar2 *= pembilang / penyebut
	}

	fmt.Printf("Nilai akar 2 = %.10f\n", akar2)
}

// //MUHAMMAD NABIL HAKFANI 109082600111
