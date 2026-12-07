// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"reflect"
	"sync"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// rubricaDePrueba es la cuenta: la rúbrica que tiene y lo que se le guarda u olvida.
// `abrir`, si no es nil, retiene la lectura hasta que se cierra.
type rubricaDePrueba struct {
	mu        sync.Mutex
	hay       api.Trazos
	abrir     chan struct{}
	guardadas []api.Trazos
	olvidos   int
}

func (r *rubricaDePrueba) Rubrica(ctx context.Context) (api.Trazos, error) {
	if r.abrir != nil {
		select {
		case <-r.abrir:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.hay, nil
}

func (r *rubricaDePrueba) GuardarRubrica(_ context.Context, t api.Trazos) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.guardadas = append(r.guardadas, t)
	return nil
}

func (r *rubricaDePrueba) OlvidarRubrica(context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.olvidos++
	return nil
}

func (r *rubricaDePrueba) visto() ([]api.Trazos, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]api.Trazos(nil), r.guardadas...), r.olvidos
}

// firmarConRubrica abre «Firmar» con la cuenta `r` (nil: la edición local) y devuelve
// el diálogo y lo que se ve en él.
func firmarConRubrica(t *testing.T, r RubricaGuardada) (*Pantalla, *dialogoFirmar, func() []fyne.CanvasObject) {
	t.Helper()
	p, w, _ := dialogoA(t, DialogoFirmar, fyne.NewSize(1280, 800))
	t.Cleanup(w.Close)
	var d *dialogoFirmar
	fyne.DoAndWait(func() {
		p.Rubrica = r
		d = nuevoDialogoFirmar(p.dialogo)
		p.dialogo.pintar = d.vista
		p.dialogo.rehacer()
	})
	objetos := func() []fyne.CanvasObject {
		var objs []fyne.CanvasObject
		fyne.DoAndWait(func() {
			todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) { objs = append(objs, o) })
		})
		return objs
	}
	return p, d, objetos
}

// recordarDe es la casilla «Recordar mi firma» y la ayuda que se lee debajo.
func recordarDe(objs []fyne.CanvasObject) (*casillaNativa, string) {
	var casilla *casillaNativa
	ayuda := ""
	for _, o := range objs {
		switch x := o.(type) {
		case *casillaNativa:
			if x.rotulo == "Recordar mi firma" {
				casilla = x
			}
		case *ui.Parrafo:
			if x.Texto == textoGuardada || x.Texto == textoRecordar {
				ayuda = x.Texto
			}
		}
	}
	return casilla, ayuda
}

const (
	textoGuardada = "Es tu firma guardada. Desmarca la casilla y firma para olvidarla, o bórrala en Mi cuenta."
	textoRecordar = "Se guarda cifrada en tu cuenta para no tener que dibujarla otra vez. Puedes borrarla cuando quieras en Mi cuenta."
)

// firmarSinDocumento pulsa «Aplicar» sin documento: Aplicar no llega al motor y el
// diálogo se cierra, que es lo que interesa aquí (lo de la cuenta va antes).
func firmarSinDocumento(p *Pantalla, d *dialogoFirmar) {
	fyne.DoAndWait(func() { p.doc = nil; d.firmar() })
}

// TestLaRubricaGuardadaSePoneSolaYSeRecuerda: con una rúbrica en la cuenta, «Firmar a
// mano» la pone en el lienzo con la casilla marcada y su ayuda, y firmar la vuelve a
// guardar tal cual.
//
// VISTO EN ROJO (2026-12-05): sin leerRubrica en nuevoDialogoFirmar, «no llegó»
// esperando la casilla marcada; sin recordarRubrica en firmar, «no llegó» esperando
// lo guardado.
func TestLaRubricaGuardadaSePoneSolaYSeRecuerda(t *testing.T) {
	cuenta := &rubricaDePrueba{hay: api.Trazos{{{10, 20}, {30, 40}, {50, 30}}}}
	p, d, objetos := firmarConRubrica(t, cuenta)
	hasta(t, func() bool { return d.recordar })
	var trazos [][][2]float64
	fyne.DoAndWait(func() { trazos = d.lienzo.trazos })
	if !reflect.DeepEqual(trazos, cuenta.hay) {
		t.Fatalf("en el lienzo hay %v; quiero la guardada", trazos)
	}
	casilla, ayuda := recordarDe(objetos())
	if casilla == nil || !casilla.marcada || ayuda != textoGuardada {
		t.Fatalf("la casilla: %v, ayuda %q", casilla, ayuda)
	}
	firmarSinDocumento(p, d)
	hasta(t, func() bool { g, _ := cuenta.visto(); return len(g) == 1 })
	if g, o := cuenta.visto(); !reflect.DeepEqual(g[0], cuenta.hay) || o != 0 {
		t.Errorf("se guardó %v y se olvidó %d veces", g, o)
	}
}

// TestDesmarcarLaCasillaYFirmarOlvidaLaRubrica: la guardada se olvida con la casilla
// desmarcada, y no se guarda nada.
//
// VISTO EN ROJO (2026-12-05) sin recordarRubrica en firmar: «no llegó» esperando el
// olvido.
func TestDesmarcarLaCasillaYFirmarOlvidaLaRubrica(t *testing.T) {
	cuenta := &rubricaDePrueba{hay: api.Trazos{{{10, 20}, {30, 40}}}}
	p, d, objetos := firmarConRubrica(t, cuenta)
	hasta(t, func() bool { return d.recordar })
	casilla, _ := recordarDe(objetos())
	if casilla == nil {
		t.Fatal("no está «Recordar mi firma»")
	}
	fyne.DoAndWait(func() { casilla.AlPulsar() })
	firmarSinDocumento(p, d)
	hasta(t, func() bool { _, o := cuenta.visto(); return o == 1 })
	if g, _ := cuenta.visto(); len(g) != 0 {
		t.Errorf("con la casilla desmarcada se guardó %v", g)
	}
}

// TestSinRubricaSoloSeGuardaConLaCasilla: sin ninguna en la cuenta, la casilla sale sin
// marcar y con la ayuda de guardarla; firmar así no guarda ni olvida nada, y marcarla
// guarda lo dibujado, metido en el lienzo y a la décima (api.RedondearRubrica).
//
// VISTO EN ROJO (2026-12-05) sin recordarRubrica en firmar: «no llegó» esperando lo
// guardado tras marcar la casilla.
func TestSinRubricaSoloSeGuardaConLaCasilla(t *testing.T) {
	cuenta := &rubricaDePrueba{}
	p, d, objetos := firmarConRubrica(t, cuenta)
	casilla, ayuda := recordarDe(objetos())
	if casilla == nil || casilla.marcada || ayuda != textoRecordar {
		t.Fatalf("la casilla: %v, ayuda %q", casilla, ayuda)
	}
	// Otros trazos que los de después: si esta firma guardara, lo primero guardado no
	// sería lo que se mira abajo.
	fyne.DoAndWait(func() { d.lienzo.trazos = [][][2]float64{{{1, 1}, {2, 2}}} })
	firmarSinDocumento(p, d)
	if g, o := cuenta.visto(); len(g) != 0 || o != 0 {
		t.Fatalf("sin la casilla se guardó %v y se olvidó %d veces", g, o)
	}

	p, d, objetos = firmarConRubrica(t, cuenta)
	casilla, _ = recordarDe(objetos())
	fyne.DoAndWait(func() {
		casilla.AlPulsar()
		d.lienzo.trazos = [][][2]float64{{{-2, 10.04}, {490, 60}}}
	})
	firmarSinDocumento(p, d)
	hasta(t, func() bool { g, _ := cuenta.visto(); return len(g) == 1 })
	if g, _ := cuenta.visto(); !reflect.DeepEqual(g[0], api.Trazos{{{0, 10}, {480, 60}}}) {
		t.Errorf("se guardó %v", g[0])
	}
}

// TestLaRubricaQueLlegaTardeNoPisaLoDibujado: si se empezó a dibujar antes de que la
// cuenta conteste, lo dibujado se queda; la casilla sí se marca.
//
// VISTO EN ROJO (2026-12-05) poniendo la guardada en el lienzo sin mirar si ya había
// trazos: el lienzo acabó con la de la cuenta.
func TestLaRubricaQueLlegaTardeNoPisaLoDibujado(t *testing.T) {
	cuenta := &rubricaDePrueba{hay: api.Trazos{{{10, 20}, {30, 40}}}, abrir: make(chan struct{})}
	_, d, _ := firmarConRubrica(t, cuenta)
	mio := [][][2]float64{{{100, 100}, {200, 50}}}
	fyne.DoAndWait(func() { d.lienzo.trazos = mio })
	close(cuenta.abrir)
	hasta(t, func() bool { return d.guardada })
	var trazos [][][2]float64
	fyne.DoAndWait(func() { trazos = d.lienzo.trazos })
	if !reflect.DeepEqual(trazos, mio) || !d.recordar {
		t.Errorf("el lienzo tiene %v (casilla %v); quiero lo dibujado", trazos, d.recordar)
	}
}

// TestSinCuentaNoSeOfreceRecordar: la edición local no tiene cuenta donde guardarla.
// Pasa también sin el cambio (la casilla no existía): solo vigila que no aparezca.
func TestSinCuentaNoSeOfreceRecordar(t *testing.T) {
	_, _, objetos := firmarConRubrica(t, nil)
	if casilla, _ := recordarDe(objetos()); casilla != nil {
		t.Error("sin cuenta se ofrece «Recordar mi firma»")
	}
}
