// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// EL PIE NO VA DEBAJO DE LA BARRA PEGADA AL TECLADO.
//
// VISTO EN ROJO (2026-12-05, captura de un iPhone: «esa barra inferior solapada con los
// contadores de palabras y demás no puede quedarse así»): escribiendo en el teléfono, la
// barra de formato se pega encima del teclado (barra_teclado.go), pero el pie con las
// cuentas («1 palabra · 24 caracteres · 1 min de lectura») seguía al fondo del editor,
// justo donde cae la barra, y las dos líneas se pintaban una encima de otra. Con la nota
// larga, lo último de ella acababa igual: debajo de la barra o del teclado, sin forma de
// subirlo. Ahora el editor deja libre al final lo que tapan la barra y el teclado.

// abajoDe y arribaDe son el borde inferior y el superior de `o` en la ventana.
func abajoDe(o fyne.CanvasObject) float32 {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Y + o.Size().Height
}

func arribaDe(o fyne.CanvasObject) float32 {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Y
}

// TestElPieNoQuedaDebajoDeLaBarraDelTeclado: como en iOS, la zona de la app acaba en el
// teclado y el editor la llena; la barra va al fondo de esa zona y el pie, encima de ella.
func TestElPieNoQuedaDebajoDeLaBarraDelTeclado(t *testing.T) {
	test.NewTempApp(t)
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	ed := editorNotas(t, "<p>ES7902297206211008448680</p>")
	ed.portal = nuevoPortal()
	// Lo que queda por debajo de la app: el teclado.
	teclado := canvas.NewRectangle(nil)
	teclado.SetMinSize(fyne.NewSize(0, 300))
	w := test.NewWindow(container.NewBorder(nil, teclado, nil, nil, container.NewStack(ed, ed.portal.c)))
	defer w.Close()
	w.Resize(fyne.NewSize(390, 800))
	ed.zona.enfocado = true
	ed.ponerTeclado(300)

	if !ed.enTeclado() {
		t.Fatal("la barra no va pegada al teclado")
	}
	if abajo, zona := abajoDe(ed.barra), abajoDe(ed.portal.c); abajo < zona-1 || abajo > zona+1 {
		t.Fatalf("la barra acaba en %v y la zona de la app, en %v", abajo, zona)
	}
	if pie, barra := abajoDe(ed.estado), arribaDe(ed.barra); pie > barra+0.5 {
		t.Fatalf("el pie acaba en %v, debajo de la barra, que empieza en %v", pie, barra)
	}
	if !strings.Contains(ed.estado.texto, "1 min") {
		t.Fatalf("el pie dice %q", ed.estado.texto)
	}

	// Sin teclado, la barra vuelve arriba y el pie vuelve al fondo del editor.
	ed.zona.dejarTeclado()
	if abajo, fondo := abajoDe(ed.estado), abajoDe(ed); abajo < fondo-1 || abajo > fondo+1 {
		t.Fatalf("sin teclado, el pie acaba en %v y el editor en %v", abajo, fondo)
	}
}

// TestLoUltimoDeUnaNotaLargaSubeEncimaDeLaBarra: como en Android, el teclado tapa la
// parte de abajo de la app; con la nota más larga que la pantalla y bajada del todo, lo
// último (el pie) queda encima de la barra, no debajo de ella ni del teclado.
func TestLoUltimoDeUnaNotaLargaSubeEncimaDeLaBarra(t *testing.T) {
	test.NewTempApp(t)
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	ed := editorNotas(t, strings.Repeat("<p>Una línea de la nota que se alarga</p>", 60))
	ed.portal = nuevoPortal()
	desplazador := container.NewVScroll(ed)
	w := test.NewWindow(container.NewStack(desplazador, ed.portal.c))
	defer w.Close()
	w.Resize(fyne.NewSize(390, 800))
	ed.AlCrecer = desplazador.Refresh
	ed.zona.enfocado = true
	ed.ponerTeclado(300)
	desplazador.ScrollToBottom()

	if pie, barra := abajoDe(ed.estado), arribaDe(ed.barra); pie > barra+0.5 {
		t.Fatalf("bajada del todo, la nota acaba en %v, debajo de la barra (empieza en %v)", pie, barra)
	}

	// Sin teclado no queda hueco al final: la nota acaba con su pie.
	ed.zona.dejarTeclado()
	if alto, sinHueco := ed.MinSize().Height, ed.zona.altoPara(ed.Size().Width)+altoPie+altoDe(ed.barra, ed.Size().Width); alto > sinHueco+0.5 {
		t.Fatalf("sin teclado el editor mide %v y su contenido %v", alto, sinHueco)
	}
}

// TestElTecladoRecogidoNoVuelve: el alto del teclado se mira aparte, y la medida que venía de
// camino al dejar de escribir ya no vale.
//
// VISTO EN ROJO: llegaba después de dejarlo y el editor se quedaba con el alto de un teclado que
// ya no estaba.
func TestElTecladoRecogidoNoVuelve(t *testing.T) {
	test.NewTempApp(t)
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	midiendo, seguir := make(chan struct{}), make(chan struct{})
	var una sync.Once
	alto := ui.AltoTeclado
	ui.AltoTeclado = func(fyne.Canvas) float32 {
		una.Do(func() { close(midiendo) })
		<-seguir
		return 300
	}
	t.Cleanup(func() { ui.AltoTeclado = alto })
	ed := editorNotas(t, "<p>Leche</p>")
	ed.portal = nuevoPortal()
	w := test.NewWindow(container.NewStack(ed, ed.portal.c))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(390, 800))
	fyne.DoAndWait(func() { ed.zona.vigilarTeclado() })
	<-midiendo
	fyne.DoAndWait(func() { ed.zona.dejarTeclado() })
	close(seguir)
	time.Sleep(3 * intervaloTeclado)
	fyne.DoAndWait(func() {
		if ed.tecladoAlto != 0 {
			t.Errorf("sin teclado, el editor cree que tapa %v", ed.tecladoAlto)
		}
	})
}

// TestElTecladoQuietoNoDespiertaALaInterfaz: el alto se mira diez veces por segundo mientras se
// escribe, y al hilo de la interfaz solo llega cuando cambia.
//
// VISTO EN ROJO mandando cada medida.
func TestElTecladoQuietoNoDespiertaALaInterfaz(t *testing.T) {
	test.NewTempApp(t)
	defer ui.MovilDePrueba(true)()
	defer ui.TactilDePrueba(true)()
	var alto atomic.Int64
	alto.Store(300)
	antes := ui.AltoTeclado
	ui.AltoTeclado = func(fyne.Canvas) float32 { return float32(alto.Load()) }
	t.Cleanup(func() { ui.AltoTeclado = antes })
	ed := editorNotas(t, "<p>Leche</p>")
	ed.portal = nuevoPortal()
	w := test.NewWindow(container.NewStack(ed, ed.portal.c))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(390, 800))
	llega := func(quiere float32) {
		t.Helper()
		var hay float32
		for range 100 {
			fyne.DoAndWait(func() { hay = ed.tecladoAlto })
			if hay == quiere {
				return
			}
			time.Sleep(intervaloTeclado / 5)
		}
		t.Fatalf("el editor cree que el teclado mide %v y mide %v", hay, quiere)
	}
	fyne.DoAndWait(func() { ed.zona.vigilarTeclado() })
	defer fyne.DoAndWait(func() { ed.zona.dejarTeclado() })
	llega(300)
	fyne.DoAndWait(func() { ed.tecladoAlto = 1 }) // otra medida igual lo pisaría
	time.Sleep(4 * intervaloTeclado)
	llega(1)
	alto.Store(340)
	llega(340)
}
