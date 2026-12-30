// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"os"
	"strconv"
	"time"
)

// VolverAAbrir deja encargado que esta misma app se vuelva a abrir cuando salga; quien llama la
// cierra justo después. Es para lo que se decide una vez por proceso, como trabajar con
// cuenta o sin ella. Donde una app no se puede volver a abrir a sí misma (el móvil, la
// tienda de macOS, un `go run`), [ErrNoDisponible]: se le pide a la persona que la abra.
func VolverAAbrir() error { return volverAAbrir() }

// relevo es la variable con el proceso que se cierra, donde la app nueva se lanza sin esperar
// a que salga la de antes (Windows; en macOS y Linux la abre un `sleep` del sistema).
const relevo = "SYTUE_RELEVO"

// EsperarRelevo espera, diez segundos como mucho, a que salga la app de la que esta toma el
// relevo ([VolverAAbrir]). Va antes de mirar si ya hay otra copia abierta; sin relevo no hace
// nada.
func EsperarRelevo() {
	pid, err := strconv.Atoi(os.Getenv(relevo))
	_ = os.Unsetenv(relevo) // que no la hereden los programas que abra esta
	if err != nil || pid <= 0 || pid == os.Getpid() {
		return
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return // ya ha salido
	}
	fin := make(chan struct{})
	go func() {
		_, _ = p.Wait()
		close(fin)
	}()
	select {
	case <-fin:
	case <-time.After(10 * time.Second):
	}
}
