package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			fmt.Println("Numero:", i)
			time.Sleep(500 * time.Millisecond)
		}
	}()

	go func() {
		defer wg.Done()
		for c := 'A'; c <= 'E'; c++ {
			fmt.Println("Letra:", string(c))
			time.Sleep(700 * time.Millisecond)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			fmt.Println("Procesando...")
			time.Sleep(1 * time.Second)
		}
	}()

	wg.Wait()
	fmt.Println("Todas las tareas han finalizado.")
}
