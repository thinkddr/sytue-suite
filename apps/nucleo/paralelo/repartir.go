// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package paralelo reparte trabajo independiente entre los núcleos.
package paralelo

import (
	"runtime"
	"sync"
)

// Repartir llama a f(i) para cada i de 0 a n-1, repartidas entre los núcleos, y vuelve
// cuando han acabado todas. Con una sola, la llama aquí mismo.
//
// Abrir Calendar descodifica cada fila del catálogo (con el iCalendar de cada objeto), y
// eso era casi todo lo que tardaba abrir 20.000 eventos (3,8 s en la prueba de carga del
// almacén, §5.6): cada fila es independiente de las demás, así que se reparten. Bases
// lee así su catálogo al validarlo. Lo usan readCatalog y WithAggregates (calendar) y la
// validación del catálogo de Bases. Quien llama guarda el resultado de cada i en su
// sitio y elige después el error, por orden: el resultado no depende de qué núcleo acabe
// antes.
func Repartir(n int, f func(i int)) {
	if n <= 1 {
		for i := range n {
			f(i)
		}
		return
	}
	trabajo := make(chan int)
	var hechos sync.WaitGroup
	for range min(n, runtime.GOMAXPROCS(0)) {
		hechos.Go(func() {
			for i := range trabajo {
				f(i)
			}
		})
	}
	for i := range n {
		trabajo <- i
	}
	close(trabajo)
	hechos.Wait()
}
