package main

import "fmt"

func main() {
	exibirNumerosDivisiveis(100, 3)
	brincadeira(100)
}

func exibirNumerosDivisiveis(lmite int, divisor int) {

	for i := 0; i < lmite; i++ {
		if i%divisor == 0 {
			fmt.Println("Numero Divisivel", i)
		}
	}
}

func brincadeira(lmite int) {

	for i := 0; i < lmite; i++ {

		if i%3 == 0 && i%5 == 0 {
			fmt.Println("Pin, Pan")
		} else if i%3 == 0 {
			fmt.Println("Pin")
		} else if i%5 == 0 {
			fmt.Println("Pan")
		}

	}

}
