// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestGuardianDetectaCarreraYSeSaltaLoMonohilo verifica las dos direcciones del
// guardián: las pruebas monohilo corren en la pasada 1 y no se repiten con `-race`,
// las pruebas que lanzan goroutines (incluso un instante o desde un ayudante) o dejan
// un goroutine vivo sí se seleccionan, y una carrera real falla el proceso.
func TestGuardianDetectaCarreraYSeSaltaLoMonohilo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	escribirArchivo(t, filepath.Join(dir, "go.mod"), "module ejemplo.local/prueba\n\ngo 1.26\n")
	escribirArchivo(t, filepath.Join(dir, "muestra_test.go"), `package prueba

import (
	"sync"
	"testing"
	"time"
)

func TestSoloUnHilo(t *testing.T) {
	sum := 0
	for i := range 100 {
		sum += i
	}
	if sum != 4950 {
		t.Fatal(sum)
	}
}

func TestConSubpruebasEnSerie(t *testing.T) {
	for _, nombre := range []string{"a", "b"} {
		t.Run(nombre, func(t *testing.T) {
			if nombre == "" {
				t.Fatal("vacío")
			}
		})
	}
}

func TestLanzaGoroutine(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(time.Millisecond)
	}()
	wg.Wait()
	// Margen para que el runtime complete Running->NotExist antes de la siguiente prueba con -shuffle=on.
	time.Sleep(10 * time.Millisecond)
}
`)

	traza := filepath.Join(dir, "trace.out")
	cfg := config{dir: dir, timeout: "2m", p: 1, umbral: 0.99}
	intervalos, salida, err := correrPasadaUno(t.Context(), cfg, ".", traza)
	if err != nil {
		t.Fatalf("pasada 1 falló: %v\n%s", err, salida)
	}
	concurrentes, _, _, err := seleccionarConcurrentes(t.Context(), traza, intervalos)
	if err != nil {
		t.Fatalf("seleccionarConcurrentes: %v", err)
	}
	if !slices.Contains(concurrentes, "TestLanzaGoroutine") {
		t.Fatalf("no detectó TestLanzaGoroutine; seleccionadas=%v", concurrentes)
	}
	if slices.Contains(concurrentes, "TestSoloUnHilo") || slices.Contains(concurrentes, "TestConSubpruebasEnSerie") {
		t.Fatalf("marcó pruebas estrictamente monohilo como concurrentes: %v", concurrentes)
	}

	// Caso rojo: una carrera real en una prueba tiene que tumbar ejecutarPaquete.
	escribirArchivo(t, filepath.Join(dir, "carrera_test.go"), `package prueba

import (
	"sync"
	"testing"
)

func TestCarreraReal(t *testing.T) {
	x := 0
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); x++ }()
	go func() { defer wg.Done(); x++ }()
	wg.Wait()
	_ = x
}
`)
	if _, err := ejecutarPaquete(t.Context(), cfg, "."); err == nil {
		t.Fatal("ejecutarPaquete dejó pasar una carrera de datos real")
	} else if !strings.Contains(err.Error(), "-race") {
		t.Fatalf("falló pero no en la pasada -race: %v", err)
	}
}

func TestFugaDormidaNoContaminaPeroDespiertaSi(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	escribirArchivo(t, filepath.Join(dir, "go.mod"), "module ejemplo.local/fuga\n\ngo 1.26\n")
	escribirArchivo(t, filepath.Join(dir, "fuga_test.go"), `package fuga

import (
	"testing"
	"time"
)

var (
	listo     = make(chan struct{})
	despertar = make(chan struct{})
	hecho     = make(chan struct{})
)

func TestAFugaDormida(t *testing.T) {
	go func() {
		close(listo)
		<-despertar
		close(hecho)
	}()
	<-listo
	// Margen para que el goroutine entre en estado Waiting en <-despertar antes de TestB.
	time.Sleep(10 * time.Millisecond)
}

func TestBMonohiloDespuesDeLaFuga(t *testing.T) {
	sum := 0
	for i := range 5000 {
		sum += i
	}
	if sum == 0 {
		t.Fatal(sum)
	}
}

func TestCDespiertaFuga(t *testing.T) {
	close(despertar)
	<-hecho
}
`)

	traza := filepath.Join(dir, "trace.out")
	cfg := config{dir: dir, timeout: "2m", p: 1, umbral: 0.99}
	// Sin shuffle en esta prueba para garantizar el orden A -> B -> C.
	args := []string{"test", "-count=1", "-timeout=2m", "-json", "-trace=" + traza, "."}
	cmd := execCommandTest(t, cfg.dir, args)
	intervalos, salida, err := leerEventosJSON(strings.NewReader(cmd))
	if err != nil {
		t.Fatalf("leerEventosJSON: %v\n%s", err, salida)
	}
	concurrentes, _, _, err := seleccionarConcurrentes(t.Context(), traza, intervalos)
	if err != nil {
		t.Fatalf("seleccionarConcurrentes: %v", err)
	}
	if !slices.Contains(concurrentes, "TestAFugaDormida") {
		t.Fatalf("debió seleccionar TestAFugaDormida; seleccionadas=%v", concurrentes)
	}
	if slices.Contains(concurrentes, "TestBMonohiloDespuesDeLaFuga") {
		t.Fatalf("una goroutine dormida contaminó una prueba monohilo: %v", concurrentes)
	}
	if !slices.Contains(concurrentes, "TestCDespiertaFuga") {
		t.Fatalf("debió seleccionar TestCDespiertaFuga al despertarse la goroutine; seleccionadas=%v", concurrentes)
	}
}

func execCommandTest(t *testing.T, dir string, args []string) string {
	t.Helper()
	out, err := ejecutarGoTest(t.Context(), dir, args)
	if err != nil {
		t.Fatalf("go %v: %v\n%s", args, err, out)
	}
	return out
}

func escribirArchivo(t *testing.T, ruta, contenido string) {
	t.Helper()
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
}
