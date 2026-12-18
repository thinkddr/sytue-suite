// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almacen

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// TestVaciadoEsperarVaciadosEsperaAlSegundoTurno verifica que EsperarVaciados no vuelve
// antes de que termine un segundo Pronto armado mientras el primero estaba en curso, y
// que un turno sustituido que devuelve false no duplica temporizadores.
func TestVaciadoEsperarVaciadosEsperaAlSegundoTurno(t *testing.T) {
	antes := EsperaVaciar
	EsperaVaciar = 10 * time.Millisecond
	t.Cleanup(func() { EsperaVaciar = antes })

	var v Vaciado
	defer v.Parar()

	primeroDentro := make(chan struct{})
	soltarPrimero := make(chan struct{})
	var llamadasSegundo atomic.Int32

	v.Pronto(t.Context(), func(context.Context) bool {
		close(primeroDentro)
		<-soltarPrimero
		return false // sustituido por el segundo Pronto: no debe rearmar otro temporizador
	})

	<-primeroDentro

	// Segundo Pronto mientras el primero sigue dentro de vaciar.
	v.Pronto(t.Context(), func(context.Context) bool {
		llamadasSegundo.Add(1)
		return true
	})

	esperando := make(chan error, 1)
	go func() {
		ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancelar()
		esperando <- EsperarVaciados(ctx)
	}()

	close(soltarPrimero)

	if err := <-esperando; err != nil {
		t.Fatalf("EsperarVaciados: %v", err)
	}
	if got := llamadasSegundo.Load(); got != 1 {
		t.Fatalf("el segundo turno se ejecutó %d veces; se esperaba 1", got)
	}
}

func TestVaciadoPararLiberaEsperarVaciados(t *testing.T) {
	antes := EsperaVaciar
	EsperaVaciar = time.Hour
	t.Cleanup(func() { EsperaVaciar = antes })

	var v Vaciado
	v.Pronto(t.Context(), func(context.Context) bool { return true })
	v.Parar()
	v.Parar() // idempotente

	ctx, cancelar := context.WithTimeout(t.Context(), time.Second)
	defer cancelar()
	if err := EsperarVaciados(ctx); err != nil {
		t.Fatalf("EsperarVaciados tras Parar: %v", err)
	}
}

func TestVaciadoPararEsperaAlVaciadoEnCurso(t *testing.T) {
	antes := EsperaVaciar
	EsperaVaciar = 10 * time.Millisecond
	t.Cleanup(func() { EsperaVaciar = antes })

	var v Vaciado
	dentro := make(chan struct{})
	soltar := make(chan struct{})
	var terminado atomic.Bool

	v.Pronto(t.Context(), func(context.Context) bool {
		close(dentro)
		<-soltar
		terminado.Store(true)
		return true
	})

	<-dentro
	parado := make(chan struct{})
	go func() {
		v.Parar()
		close(parado)
	}()

	select {
	case <-parado:
		t.Fatal("Parar volvió mientras vaciar seguía en curso")
	case <-time.After(30 * time.Millisecond):
	}
	close(soltar)
	<-parado
	if !terminado.Load() {
		t.Fatal("Parar volvió antes de terminar vaciar")
	}
}
