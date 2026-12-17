package main

import "fmt"
func main() {
	var bunga, pita string
	var jumlah int
	pita = ""
	jumlah = 0
	for {
		fmt.Printf("Bunga %d: ", jumlah+1)
		fmt.Scan(&bunga)
		if bunga == "SELESAI" {
			break
		}
		pita = pita + bunga + " - "
		jumlah++
	}
	fmt.Println("Pita:", pita)
	fmt.Println("Bunga:", jumlah)
}

// MUHAMMAD NABIL HAKFANI 109082600111
