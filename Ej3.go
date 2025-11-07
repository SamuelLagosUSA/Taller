package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"time"
)

type Tarea struct {
	id        int
	prioridad int
	duracion  time.Duration
}

func ejecutarTarea(t Tarea, resultados chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(t.duracion)
	resultados <- fmt.Sprintf("Tarea %d (prioridad %d) completada en %v", t.id, t.prioridad, t.duracion)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	var wg sync.WaitGroup

	tareas := []Tarea{
		{1, 1, time.Duration(rand.Intn(1500)+500) * time.Millisecond},
		{2, 3, time.Duration(rand.Intn(1500)+500) * time.Millisecond},
		{3, 2, time.Duration(rand.Intn(1500)+500) * time.Millisecond},
		{4, 1, time.Duration(rand.Intn(1500)+500) * time.Millisecond},
		{5, 2, time.Duration(rand.Intn(1500)+500) * time.Millisecond},
	}

	ejecucion := make(chan Tarea)
	resultados := make(chan string)

	go func() {
		sort.Slice(tareas, func(i, j int) bool {
			return tareas[i].prioridad < tareas[j].prioridad
		})
		for _, t := range tareas {
			ejecucion <- t
		}
		close(ejecucion)
	}()

	numWorkers := 3
	for i := 0; i < numWorkers; i++ {
		go func() {
			for t := range ejecucion {
				wg.Add(1)
				go ejecutarTarea(t, resultados, &wg)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultados)
	}()

	for r := range resultados {
		fmt.Println(r)
	}

	fmt.Println("Todas las tareas han sido completadas.")
}
