// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// El proceso de prueba hace de app en dos papeles, según lo que le llegue por el entorno:
// la que se cae y la que se abre después. Solo así se ve lo que importa, que el runtime
// de verdad escribe en el fichero al caer: dentro de la misma prueba no se puede caer.
const (
	entornoCarpeta = "SYTUE_PRUEBA_FALLOS_CARPETA"
	entornoPapel   = "SYTUE_PRUEBA_FALLOS_PAPEL"
	idPrueba       = "eu.sytue.prueba"
	motivoPrueba   = "sytue: caída de prueba"
)

func TestMain(m *testing.M) {
	if dir := os.Getenv(entornoCarpeta); dir != "" {
		os.Exit(hacerDeApp(dir, os.Getenv(entornoPapel)))
	}
	// Lo que abren las pruebas no va a los recientes de quien las corre.
	alReciente = func(string, string) error { return nil }
	os.Exit(m.Run())
}

// hacerDeApp prepara los fallos como lo hace Abrir y luego, según el papel, se cae desde
// otra gorrutina (como una carga de Drive) o dice qué informe encontró al abrir.
func hacerDeApp(dir, papel string) int {
	f, err := prepararFallos(dir, idPrueba)
	if err != nil {
		os.Stdout.WriteString("error: " + err.Error())
		return 3
	}
	switch papel {
	case "caer":
		// La gorrutina principal se queda esperando sin salida: con un `defer` que la
		// soltara, ese defer corre DURANTE el pánico y el proceso podía salir con 0 antes
		// de que el runtime terminara de caer.
		go func() { panic(motivoPrueba) }()
		select {}
	case "abrir":
		os.Stdout.WriteString(f.informe)
		return 0
	}
	return 4
}

func comoApp(t *testing.T, dir, papel string) (string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), entornoCarpeta+"="+dir, entornoPapel+"="+papel)
	salida, err := cmd.Output()
	if fin, ok := errors.AsType[*exec.ExitError](err); ok {
		return string(salida), fin.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(salida), 0
}

// Una app que se cae deja escrito por qué, y la siguiente vez que se abre lo tiene: el
// motivo y la pila de la gorrutina que cayó. Sin esto, en un iPhone no queda nada.
func TestUnaCaidaQuedaEscritaYSeLeeAlAbrirOtraVez(t *testing.T) {
	dir := t.TempDir()
	if _, codigo := comoApp(t, dir, "caer"); codigo != 2 {
		t.Fatalf("la app que se cae sale con %d, no con el 2 de un panic", codigo)
	}
	informe, codigo := comoApp(t, dir, "abrir")
	if codigo != 0 {
		t.Fatalf("al abrir otra vez sale con %d: %s", codigo, informe)
	}
	for _, debe := range []string{"panic: " + motivoPrueba, "goroutine ", "hacerDeApp"} {
		if !strings.Contains(informe, debe) {
			t.Fatalf("el informe no lleva %q:\n%s", debe, informe)
		}
	}
	// Sigue ahí al volver a abrir: hasta que la persona lo copia o lo cierra.
	if otra, _ := comoApp(t, dir, "abrir"); otra != informe {
		t.Fatalf("abrir otra vez sin caer ha perdido el informe:\n%s", otra)
	}
}

func TestSinCaerNoHayInforme(t *testing.T) {
	dir := t.TempDir()
	for range 2 {
		if informe, codigo := comoApp(t, dir, "abrir"); codigo != 0 || informe != "" {
			t.Fatalf("sin caídas, al abrir sale %d con %q", codigo, informe)
		}
	}
}

// Copiarlo o cerrarlo lo borra: no vuelve a salir al abrir.
func TestOlvidarElFalloLoBorra(t *testing.T) {
	dir := t.TempDir()
	if _, codigo := comoApp(t, dir, "caer"); codigo != 2 {
		t.Fatalf("la app que se cae sale con %d", codigo)
	}
	f, salida, err := rotarFallos(dir, idPrueba)
	if err != nil {
		t.Fatal(err)
	}
	salida.Close()
	s := &Suite{compartida: &compartida{fallos: f}}
	if !strings.Contains(s.FalloAnterior(), motivoPrueba) {
		t.Fatalf("FalloAnterior = %q", s.FalloAnterior())
	}
	s.OlvidarFallo()
	if s.FalloAnterior() != "" {
		t.Fatal("olvidado, sigue devolviendo el informe")
	}
	if _, err := os.Stat(filepath.Join(f.carpeta, f.anterior)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("el fichero del informe sigue ahí: %v", err)
	}
	if informe, _ := comoApp(t, dir, "abrir"); informe != "" {
		t.Fatalf("olvidado, vuelve a salir al abrir: %q", informe)
	}
}

// Sin identificador de app (las pruebas, una app sin FyneApp.toml) no se toca el
// destino del runtime, que es de todo el proceso; y un identificador con barras no se
// sale de la carpeta.
func TestSinIdentificadorNoSeHaceNada(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"", "../fuera", `a\b`, ".oculto"} {
		f, salida, err := rotarFallos(dir, id)
		if err != nil || salida != nil || f != (fallos{}) {
			t.Fatalf("con id %q: %+v %v %v", id, f, salida, err)
		}
	}
	if entradas, _ := os.ReadDir(dir); len(entradas) != 0 {
		t.Fatalf("ha escrito en la carpeta: %v", entradas)
	}
}

// Un informe enorme (cientos de gorrutinas) se lee hasta el tope: lo que explica la
// caída está al principio.
func TestUnInformeEnormeSeLeeHastaElTope(t *testing.T) {
	dir := t.TempDir()
	carpeta := filepath.Join(dir, carpetaFallos)
	if err := os.MkdirAll(carpeta, 0o700); err != nil {
		t.Fatal(err)
	}
	enorme := "panic: x\n" + strings.Repeat("goroutine 1 [running]:\n", topeInforme/10)
	if err := os.WriteFile(filepath.Join(carpeta, idPrueba+".txt"), []byte(enorme), 0o600); err != nil {
		t.Fatal(err)
	}
	f, salida, err := rotarFallos(dir, idPrueba)
	if err != nil {
		t.Fatal(err)
	}
	salida.Close()
	if len(f.informe) > topeInforme || !strings.HasPrefix(f.informe, "panic: x") {
		t.Fatalf("leídos %d bytes, empieza por %q", len(f.informe), f.informe[:min(20, len(f.informe))])
	}
}
