// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

const rotuloLargo = "Nutzungsbedingungen und Datenschutzerklärung der Organisation"

// TestElBotonRecortaElRotuloQueNoCabe es el `max-w-full` de Button.tsx con su rótulo en
// `truncate`: en una caja más estrecha que el botón, el rótulo acaba en «…» y NADA se
// pinta fuera de la caja. Hasta el 2026-11-29 el texto se pintaba entero y centrado, así
// que se salía por los dos lados (Fyne no recorta): en un teléfono, la acción de un
// estado vacío con este rótulo perdía el principio y el final sin decir que faltaba nada.
//
// Se miran las dos cosas que importan: el texto que queda en el `canvas.Text` y los
// PÍXELES a los lados de la caja, que tienen que seguir siendo fondo.
//
// VISTO EN ROJO (2026-11-29) quitando el `Truncar` de `rotular`: «el rótulo no acaba en
// puntos suspensivos» y «hay tinta del botón fuera de su caja».
func TestElBotonRecortaElRotuloQueNoCabe(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/Button.tsx")
	for _, clase := range []string{"'inline-flex max-w-full items-center", `<span class="min-w-0 truncate">{children}</span>`} {
		if !strings.Contains(web, clase) {
			t.Fatalf("Button.tsx ya no lleva %q: revisad `botonRenderer.rotular`", clase)
		}
	}

	const estrecho, margen = 220, 40
	for _, c := range []struct {
		que string
		b   *Boton
	}{
		{"el principal", NuevoBoton(rotuloLargo, nil)},
		{"el secundario", NuevoBoton(rotuloLargo, nil).Con(Secundario, TallaMD)},
		{"el pequeño con icono", botonConIcono(NuevoBoton(rotuloLargo, nil).Con(Secundario, TallaSM))},
	} {
		natural := c.b.MinSize()
		if natural.Width <= estrecho {
			t.Fatalf("%s mide %v de ancho natural: el caso ya no es estrecho", c.que, natural.Width)
		}
		caja := fyne.NewSize(estrecho, natural.Height)
		c.b.Resize(caja)
		c.b.Move(fyne.NewPos(margen, 0))
		r := test.WidgetRenderer(c.b).(*botonRenderer)
		r.Layout(caja)

		if !strings.HasSuffix(r.texto.Text, "…") || r.texto.Text == rotuloLargo {
			t.Errorf("%s: en %v px el rótulo no acaba en puntos suspensivos: %q", c.que, float32(estrecho), r.texto.Text)
		}
		// El rótulo cabe DENTRO del relleno del botón, sin comerse el `px-*`.
		e := medidas[c.b.Talla].texto
		ancho := Medir(r.texto.Text, e, pesoRotulo(c.b.Talla)).Width
		izq, der := r.texto.Position().X, r.texto.Position().X+ancho
		if m := medidas[c.b.Talla].margen; izq < m-0.5 || der > estrecho-m+0.5 {
			t.Errorf("%s: el rótulo va de %.1f a %.1f y la caja sin su relleno, de %.1f a %.1f", c.que, izq, der, m, estrecho-m)
		}
		// Un repintado no le devuelve el texto entero (Refresh lo reescribe).
		c.b.Refresh()
		if !strings.HasSuffix(r.texto.Text, "…") {
			t.Errorf("%s: tras repintar vuelve el rótulo entero: %q", c.que, r.texto.Text)
		}
		// Y el nombre accesible sigue siendo el rótulo completo.
		if c.b.AccessibilityLabel() != rotuloLargo {
			t.Errorf("%s: el nombre accesible es %q y tiene que seguir siendo el rótulo entero", c.que, c.b.AccessibilityLabel())
		}

		// Los píxeles: a los lados de la caja solo hay fondo.
		img := pinta(t, estrecho+2*margen, natural.Height, c.b)
		if n := tintaFuera(img, margen, estrecho); n > 0 {
			t.Errorf("%s: hay tinta del botón fuera de su caja (%d píxeles a los lados)", c.que, n)
		}
	}

	// Con sitio, nada cambia: el rótulo entero, y con el píxel de holgura de un reparto
	// que redondea, también.
	b := NuevoBoton("Guardar cambios", nil)
	natural := b.MinSize()
	r := test.WidgetRenderer(b).(*botonRenderer)
	for _, w := range []float32{natural.Width, natural.Width - HolguraRotulo/2, natural.Width + 40} {
		r.Layout(fyne.NewSize(w, natural.Height))
		if r.texto.Text != "Guardar cambios" {
			t.Errorf("a %v px (natural %v) el rótulo sale %q: solo se recorta lo que no cabe", w, natural.Width, r.texto.Text)
		}
	}
}

func botonConIcono(b *Boton) *Boton {
	b.Icono = iconos.Descargar
	return b
}

// tintaFuera cuenta los píxeles que no son el blanco del fondo de `pinta` a la izquierda
// de `x0` y a la derecha de `x0+ancho` (en px de CSS).
func tintaFuera(img image.Image, x0, ancho float32) int {
	b := img.Bounds()
	izq, der := int(x0*escala), int((x0+ancho)*escala)
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if x >= izq && x < der {
				continue
			}
			if c := px(img, x, y); c.R < 250 || c.G < 250 || c.B < 250 {
				n++
			}
		}
	}
	return n
}

// TestElVacioNoDejaSalirSuAccion: la acción de un estado vacío no es más ancha que la
// columna sin su `px-6` (el `max-w-full` de la fila de acciones de EmptyState.tsx), y
// entonces el botón recorta su rótulo. Antes iba a su `MinSize` y, centrada, se salía por
// los dos lados de un teléfono.
//
// VISTO EN ROJO (2026-11-29) sin el tope en `vacioRenderer.Layout`: «la acción va de
// 24.0 a 443.8 y la columna, de 24 a 296».
func TestElVacioNoDejaSalirSuAccion(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/ui/src/components/EmptyState.tsx")
	if !strings.Contains(web, `<div class="mt-2 max-w-full">`) || !strings.Contains(web, `"mt-2 flex max-w-full flex-wrap items-center justify-center gap-2"`) {
		t.Fatal("EmptyState.tsx ya no acota su fila de acciones con `max-w-full`: revisad `vacioRenderer.Layout`")
	}
	const ancho = 320
	v := NuevoVacio("Sin resultados", "Prueba con otra búsqueda.")
	principal := NuevoBoton(rotuloLargo, nil).Con(Primario, TallaSM)
	secundaria := NuevoBoton("Filter zurücksetzen", nil).Con(Secundario, TallaSM)
	v.Accion, v.AccionSecundaria = principal, secundaria
	alto := v.MedidaVacio(ancho)
	v.Resize(fyne.NewSize(ancho, alto))
	test.WidgetRenderer(v).Layout(fyne.NewSize(ancho, alto))

	izq, der := v.margenX(), ancho-v.margenX()
	for que, b := range map[string]*Boton{"la acción": principal, "la secundaria": secundaria} {
		x0, x1 := b.Position().X, b.Position().X+b.Size().Width
		if x0 < izq-0.5 || x1 > der+0.5 {
			t.Errorf("%s va de %.1f a %.1f y la columna, de %.0f a %.0f", que, x0, x1, izq, der)
		}
	}
	if txt := test.WidgetRenderer(principal).(*botonRenderer).texto.Text; !strings.HasSuffix(txt, "…") {
		t.Errorf("la acción que no cabe no recorta su rótulo: %q", txt)
	}
	// La que cabe se queda como estaba: a su medida y con el rótulo entero.
	if secundaria.Size().Width != secundaria.MinSize().Width {
		t.Errorf("la secundaria mide %v y su medida es %v: el tope solo acota lo que no cabe", secundaria.Size().Width, secundaria.MinSize().Width)
	}
}
