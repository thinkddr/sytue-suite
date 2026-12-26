// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

// llego dice qué guardados y qué títulos han llegado al servicio, y con qué respuesta sigue.
func (s *servicioDocs) llego(fallo int) (ops, titulos []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fallo = fallo
	return append(ops, s.ops...), append(titulos, s.renombres...)
}

// Cerrar la ventana espera a que se guarde lo último, y el título. Si el servicio falla, la ventana
// se queda y lo dice; cerrar otra vez sin cambiar nada cierra.
func TestCerrarLaVentanaGuardaLoUltimo(t *testing.T) {
	s := &servicioDocs{rol: "editor", html: "<p>Hola</p>"}
	a, f := abrirParaEscribir(t, s)
	cerradas, aviso := 0, ""
	a.cierre.Avisar = func(titulo, _ string) { aviso = titulo }
	cerrar := func() bool {
		ya := a.AntesDeCerrar(func() { cerradas++ })
		fyne.DoAndWait(func() {})
		return ya
	}
	if !cerrar() {
		t.Error("sin cambios no hay nada que esperar")
	}
	f.escribir("!")
	a.abierto.ctx.AlRenombrar("Acta")
	ya := cerrar()
	ops, titulos := s.llego(http.StatusBadGateway)
	if ya || cerradas != 1 || len(ops) != 1 || !strings.Contains(ops[0], "Hola!") || len(titulos) != 1 || !strings.Contains(titulos[0], "Acta") {
		t.Fatalf("ya %v, cerradas %d, guardados %v, títulos %v", ya, cerradas, ops, titulos)
	}
	if !cerrar() {
		t.Error("con todo guardado no deja cerrar")
	}
	f.escribir("?")
	if cerrar() || cerradas != 1 || a.abierto.ctx.Guardado != editor.FalloAlGuardar || aviso != "No se ha podido guardar" {
		t.Errorf("sin servicio: cerradas %d, chip %v, aviso %q", cerradas, a.abierto.ctx.Guardado, aviso)
	}
	if !cerrar() {
		t.Error("la segunda vez no deja cerrar")
	}
}

// Volver a la portada manda ya el título que esperaba su pausa, y un documento que no se ha podido
// guardar se sigue intentando guardar aunque ya no esté delante.
func TestVolverNoPierdeLoUltimo(t *testing.T) {
	s := &servicioDocs{rol: "editor", html: "<p>Hola</p>"}
	a, _ := abrirParaEscribir(t, s)
	a.abierto.ctx.AlRenombrar("Acta")
	a.Volver()
	if _, titulos := s.llego(0); len(titulos) != 1 {
		t.Fatalf("títulos: %v", titulos)
	}
	b, f := abrirParaEscribir(t, s)
	a = b
	s.llego(http.StatusBadGateway)
	f.escribir("!")
	a.Volver()
	fyne.DoAndWait(func() {})
	s.llego(0)
	disparar(t)
	if ops, _ := s.llego(0); len(ops) != 1 || !strings.Contains(ops[0], "Hola!") {
		t.Errorf("guardados: %v", ops)
	}
	if !a.AntesDeCerrar(nil) {
		t.Error("con todo guardado no deja cerrar")
	}
}

// Descargar, copiar o cerrar con un guardado en marcha esperan a que acabe: dos a la vez mandaban
// dos veces las mismas letras y la segunda respuesta las quitaba de una lista ya vacía.
func TestDescargarEsperaAlGuardadoEnMarcha(t *testing.T) {
	llega, sigue := make(chan struct{}, 2), make(chan struct{})
	s := &servicioDocs{rol: "editor", html: "<p>Hola</p>", alGuardar: func() { llega <- struct{}{}; <-sigue }}
	a, f := abrirParaEscribir(t, s)
	a.carpeta = func() (string, error) { return t.TempDir(), nil }
	var fondo sync.WaitGroup
	a.lanzar = func(f func()) { fondo.Go(f) }
	f.escribir("!")
	disparar(t)
	<-llega
	f.escribir("?")
	a.abierto.ctx.Exportar("ooxml")
	for i := 0; i < 20; i++ { // el tiempo de que la descarga mande otro, si no espera
		time.Sleep(5 * time.Millisecond)
		fyne.DoAndWait(func() {})
	}
	if len(llega) != 0 {
		t.Error("dos guardados a la vez")
	}
	close(sigue)
	acabado := make(chan struct{})
	go func() { fondo.Wait(); close(acabado) }()
	for vivo := true; vivo; {
		fyne.DoAndWait(func() {})
		select {
		case <-acabado:
			vivo = false
		default:
			time.Sleep(time.Millisecond)
		}
	}
	fyne.DoAndWait(func() {})
	ops, _ := s.llego(0)
	if len(ops) != 2 || !strings.Contains(ops[1], "Hola!?") || strings.Count(ops[1], `"kind":"insert"`) != 1 {
		t.Errorf("guardados: %v", ops)
	}
	if a.abierto.ctx.Exportando != "" || a.abierto.ctx.Guardado != editor.Limpio {
		t.Errorf("queda exportando %q y el chip %v", a.abierto.ctx.Exportando, a.abierto.ctx.Guardado)
	}
}
