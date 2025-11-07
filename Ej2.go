package main

import (
	"fmt"
)

func main() {
	numeros := make(chan int)

	go func() {
		for i := 1; i <= 10; i++ {
			numeros <- i
		}
		close(numeros)
	}()

	for n := range numeros {
		if n%2 == 0 {
			fmt.Println("Numero par recibido:", n)
		}
	}

	fmt.Println("Proceso completado.")
}
