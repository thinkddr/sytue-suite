// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

const etiquetaLarga = "Acepto las condiciones de uso y la política de privacidad de la organización, y que mis datos se traten como en ella se dice"

// TestElControlVaConLaPrimeraLineaDeSuEtiqueta: la casilla, el radio y el conmutador van
// con la PRIMERA línea de su etiqueta, no centrados en el bloque entero. Es la rejilla de
// `CON_ETIQUETA` con los márgenes de `PRIMERA_LINEA` en Form.tsx.
//
// Centrado, con una etiqueta de tres líneas el control flotaba frente a la segunda. Lo
// que se fija: con varias líneas el centro del control es el centro del primer renglón;
// con una, todo queda donde estaba (el centro del hueco); y con el dedo y una línea, el
// conjunto sigue centrado en los 44.
//
// VISTO EN ROJO (2026-11-29) con el centrado de antes en `filaDeControl`: «la casilla:
// con 4 líneas su centro cae en y=44 y el del primer renglón en 11».
func TestElControlVaConLaPrimeraLineaDeSuEtiqueta(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/Form.tsx")
	for _, trozo := range []string{
		"'inline-grid max-w-full cursor-pointer grid-cols-[auto_minmax(0,1fr)] content-center items-start text-base'",
		"control: 'mt-[max(0px,calc((1lh-1rem)/2))]',",
		"texto: 'mt-[max(0px,calc((1rem-1lh)/2))]',",
		"control: 'mt-[max(0px,calc((1lh-1.25rem)/2))]',",
		"texto: 'mt-[max(0px,calc((1.25rem-1lh)/2))]',",
	} {
		if !strings.Contains(web, trozo) {
			t.Fatalf("Form.tsx ya no dice %q: revisad `filaDeControl`", trozo)
		}
	}
	linea := tema.TextoBase.Linea

	type medida struct {
		lineas           int
		control, parrafo fyne.Position
		alto             float32
	}
	casilla := func(etiqueta string, ancho float32) medida {
		e := NuevaCasilla(etiqueta, nil)
		e.AnchoEtiqueta = ancho
		m := e.MinSize()
		e.Resize(m)
		r := test.WidgetRenderer(e).(*eleccionRenderer)
		r.Layout(m)
		y := r.texto.Position().Y - DesfaseTexto(r.texto, linea)
		if r.parrafo.Visible() {
			y = r.parrafo.Position().Y
		}
		return medida{int(e.altoEtiqueta(m.Width)/linea + 0.5), r.pieza.caja.origen, fyne.NewPos(0, y), m.Height}
	}
	conmutador := func(etiqueta string, ancho float32) medida {
		c := NuevoConmutador(etiqueta, nil)
		c.AnchoEtiqueta = ancho
		m := c.MinSize()
		c.Resize(m)
		r := test.WidgetRenderer(c).(*conmutadorRenderer)
		r.Layout(m)
		y := r.texto.Position().Y - DesfaseTexto(r.texto, linea)
		if r.parrafo.Visible() {
			y = r.parrafo.Position().Y
		}
		return medida{int(m.Height/linea + 0.5), r.carril.Position(), fyne.NewPos(0, y), m.Height}
	}

	for _, c := range []struct {
		que   string
		lado  float32
		medir func(string, float32) medida
	}{{"la casilla", LadoEleccion, casilla}, {"el conmutador", AltoCarril, conmutador}} {
		// Varias líneas: el control, con la primera.
		m := c.medir(etiquetaLarga, 240)
		if m.lineas < 3 {
			t.Fatalf("%s: la etiqueta larga ocupa %d líneas en 240: el caso no prueba nada", c.que, m.lineas)
		}
		if centro, quiero := m.control.Y+c.lado/2, m.parrafo.Y+linea/2; centro != quiero {
			t.Errorf("%s: con %d líneas su centro cae en y=%v y el del primer renglón en %v", c.que, m.lineas, centro, quiero)
		}
		if m.parrafo.Y != 0 {
			t.Errorf("%s: la etiqueta repartida empieza en y=%v y llena el alto del control", c.que, m.parrafo.Y)
		}
		// Una línea: todo donde estaba, en el centro del hueco.
		una := c.medir("Notificaciones", 0)
		if centro := una.control.Y + c.lado/2; centro != una.alto/2 {
			t.Errorf("%s: con una línea su centro cae en y=%v y el del hueco en %v", c.que, centro, una.alto/2)
		}
		if centro := una.parrafo.Y + linea/2; centro != una.alto/2 {
			t.Errorf("%s: con una línea el centro del renglón cae en y=%v y el del hueco en %v", c.que, centro, una.alto/2)
		}
	}

	// Con el dedo y una línea, el conjunto sigue centrado en los 44 (`content-center`).
	t.Cleanup(TactilDePrueba(true))
	for que, m := range map[string]medida{"la casilla": casilla("Notificaciones", 0), "el conmutador": conmutador("Notificaciones", 0)} {
		if m.alto != SueloTactilBarra {
			t.Fatalf("%s mide %v de alto con el dedo y son %v", que, m.alto, float32(SueloTactilBarra))
		}
		if centro := m.parrafo.Y + linea/2; centro != m.alto/2 {
			t.Errorf("%s: con el dedo el renglón se centra en y=%v y el hueco en %v", que, centro, m.alto/2)
		}
	}
}

// TestLaFilaDeControlEsLaCuentaDeLaHoja son los cuatro casos de `PRIMERA_LINEA`, a mano:
// medio renglón menos medio control, y al revés cuando el control es más alto.
func TestLaFilaDeControlEsLaCuentaDeLaHoja(t *testing.T) {
	for _, c := range []struct {
		que                       string
		alto, lado, linea, texto  float32
		quieroControl, quieroText float32
	}{
		{"casilla de 16 con text-base, una línea", 22, 16, 22, 22, 3, 0},
		{"casilla de 16 con text-base, tres líneas", 66, 16, 22, 66, 3, 0},
		{"casilla de 16 con text-xs (renglón de 16)", 16, 16, 16, 16, 0, 0},
		{"carril de 20 con text-base", 22, 20, 22, 22, 1, 0},
		{"carril de 20 con text-xs: baja el texto", 20, 20, 16, 16, 0, 2},
		{"carril de 20 con text-xs, dos líneas", 34, 20, 16, 32, 0, 2},
		{"casilla con el dedo, una línea: centrada en 44", 44, 16, 22, 22, 14, 11},
	} {
		yc, yt := filaDeControl(c.alto, c.lado, c.linea, c.texto)
		if yc != c.quieroControl || yt != c.quieroText {
			t.Errorf("%s: control en y=%v y texto en y=%v; quiero %v y %v", c.que, yc, yt, c.quieroControl, c.quieroText)
		}
	}
}
