// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

const rutaVectoresTalla = "../../frontend/packages/office/test/vectores/docus-herramientas.json"

// Los mismos vectores que recorre `docs-herramientas.test.ts`.
func TestLeerPuntosComoLaWeb(t *testing.T) {
	raw, err := os.ReadFile(rutaVectoresTalla)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Puntos []struct {
			Texto string
			Tope  float64
			Sale  *float64
		}
	}
	if err := json.Unmarshal(raw, &v); err != nil || len(v.Puntos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	for _, c := range v.Puntos {
		n, ok := LeerPuntos(c.Texto, c.Tope)
		if ok != (c.Sale != nil) || ok && n != *c.Sale {
			t.Errorf("%q con tope %v da %v (%v) y la web otra cosa", c.Texto, c.Tope, n, ok)
		}
	}
}

func campoTallaDePrueba(t *testing.T, puntos float64) (*CampoTalla, *[]float64, fyne.Canvas) {
	t.Helper()
	var elegidos []float64
	c := NuevoCampoTalla("Tamaño", puntos, "es", func(n float64) { elegidos = append(elegidos, n) })
	w := test.NewWindow(c)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(200, 80))
	return c, &elegidos, w.Canvas()
}

func teclea(lz fyne.Canvas, texto string, teclas ...fyne.KeyName) {
	for _, r := range texto {
		lz.Focused().TypedRune(r)
	}
	for _, k := range teclas {
		lz.Focused().TypedKey(&fyne.KeyEvent{Name: k})
	}
}

// Al entrar queda elegido lo que hay, así que lo que se teclea lo sustituye; Intro lo acepta y
// Escape, o salir, lo olvidan.
func TestElTamanoDeLetraSeEscribe(t *testing.T) {
	c, elegidos, lz := campoTallaDePrueba(t, 10.5)
	if c.Texto() != "10,5" {
		t.Fatalf("enseña %q", c.Texto())
	}
	lz.Focus(c.Campo())
	teclea(lz, "13,2", fyne.KeyReturn)
	if !slices.Equal(*elegidos, []float64{13}) {
		t.Errorf("escribir 13,2 e Intro da %v", *elegidos)
	}
	teclea(lz, "44", fyne.KeyEscape)
	if c.Texto() != "10,5" || len(*elegidos) != 1 {
		t.Errorf("con Escape enseña %q y ha elegido %v", c.Texto(), *elegidos)
	}
	teclea(lz, "900", fyne.KeyEnter)
	if c.Texto() != "10,5" || len(*elegidos) != 1 {
		t.Errorf("900 no vale: enseña %q y ha elegido %v", c.Texto(), *elegidos)
	}
	teclea(lz, "44")
	lz.Focus(c.Lista())
	if c.Texto() != "10,5" || len(*elegidos) != 1 {
		t.Errorf("al salir enseña %q y ha elegido %v", c.Texto(), *elegidos)
	}
	c.Lista().elegir("28")
	if (*elegidos)[len(*elegidos)-1] != 28 {
		t.Errorf("de la lista sale %v", *elegidos)
	}
}

// Con el ratón pasa lo mismo: el clic que entra elige lo que hay, y el siguiente pone el cursor.
func TestElTamanoSeEligeEnteroAlEntrarConElRaton(t *testing.T) {
	c, _, lz := campoTallaDePrueba(t, 12)
	c.Campo().Tapped(nil)
	ed, ok := lz.Focused().(desktop.Mouseable)
	if !ok {
		t.Fatal("al pulsar no se entra en el campo")
	}
	if got := c.Campo().SelectedText(); got != "12" {
		t.Errorf("queda elegido %q", got)
	}
	lz.Unfocus()
	clic := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	ed.MouseDown(clic)
	ed.MouseUp(clic)
	if got := c.Campo().SelectedText(); got != "12" {
		t.Errorf("con el clic en la letra queda elegido %q", got)
	}
	ed.MouseDown(clic)
	ed.MouseUp(clic)
	if got := c.Campo().SelectedText(); got != "" {
		t.Errorf("el segundo clic no quita la selección: %q", got)
	}
}

// Calcus guarda puntos enteros y no pasa de 96.
func TestElTamanoEnteroYConTope(t *testing.T) {
	c, elegidos, lz := campoTallaDePrueba(t, 11)
	c.Tope, c.Enteros = 96, true
	lz.Focus(c.Campo())
	teclea(lz, "12,5", fyne.KeyReturn)
	teclea(lz, "97", fyne.KeyReturn)
	if !slices.Equal(*elegidos, []float64{13}) {
		t.Errorf("sale %v", *elegidos)
	}
	c.Inerte(true)
	if !c.Campo().Disabled() || !c.Lista().Inerte {
		t.Error("inerte, se puede seguir escribiendo o abrir la lista")
	}
}

func TestElCampoDeTallaConElDedo(t *testing.T) {
	c, _, _ := campoTallaDePrueba(t, 12)
	if got := c.MinSize(); got != fyne.NewSize(64, 28) {
		t.Errorf("con el ratón mide %v y son 64 × 28", got)
	}
	defer ui.TactilDePrueba(true)()
	c, _, _ = campoTallaDePrueba(t, 12)
	if got := c.MinSize(); got.Height < 44 || c.Lista().MinSize().Width < 44 {
		t.Errorf("con el dedo mide %v", got)
	}
}

// La cinta se rehace entera con cada cambio del documento, también con los de otra persona: lo que
// se estaba escribiendo sigue en el campo nuevo, con el foco y el cursor donde estaban.
func TestElTamanoAMedioEscribirSobreviveARehacerLaCinta(t *testing.T) {
	ctx := &Contexto{Tipo: Documento, Zoom: 100, Estado: Listo, T: func(k string, _ i18n.Vars) string { return k }}
	r := Genericas()
	var campo *CampoTalla
	r.Sustituir("inicio", func(*Contexto) fyne.CanvasObject {
		campo = NuevoCampoTalla("Tamaño", 12, "es", nil)
		return Grupos(NuevoGrupo("Fuente", campo))
	})
	cinta := NuevaCinta(ctx, r)
	w := test.NewWindow(cinta)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(900, 200))
	lz := w.Canvas()

	lz.Focus(campo.Campo())
	teclea(lz, "3")
	viejo := campo
	cinta.Reconstruir()
	if campo == viejo {
		t.Fatal("la cinta no se ha rehecho")
	}
	teclea(lz, "6")
	if ui.CampoDe(lz.Focused()) != campo.Campo() || campo.Texto() != "36" {
		t.Errorf("tras rehacer la cinta el campo dice %q", campo.Texto())
	}
	// Sin nada a medio escribir no se roba el foco a quien lo tenga.
	teclea(lz, "", fyne.KeyEscape)
	lz.Unfocus()
	cinta.Reconstruir()
	if lz.Focused() != nil {
		t.Errorf("rehacer la cinta ha dado el foco a %T", lz.Focused())
	}
}
