// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tokens

import (
	"image/color"
	"testing"
)

// TestLasMedidasDeFormaSonLasDeLaTabla: las medidas salen de theme.css. Los esperados son
// la tabla del comentario «Tokens de forma» de theme.css, copiada a mano: si salieran del
// lector, el test se comprobaría a sí mismo.
func TestLasMedidasDeFormaSonLasDeLaTabla(t *testing.T) {
	px := func(n float64) Medida { return Medida{Valor: n, Unidad: "px"} }
	rem := func(n float64) Medida { return Medida{Valor: n, Unidad: "rem"} }
	sin := func(n float64) Medida { return Medida{Valor: n} }
	for _, c := range []struct {
		nombre string
		quiero Medida
	}{
		{"radius-control", px(4)},
		{"radius-nav", px(6)},
		{"radius-card", px(8)},
		{"nav-pad", rem(0.625)},
		{"nav-indicator", px(3)},
		{"nav-active-weight", sin(500)},
		{"row-bar", px(2)},
		{"title-weight", sin(600)},
		{"subtitle-weight", sin(600)},
		{"title-scale", sin(1)},
	} {
		if got := MedidaDeForma(c.nombre); got != c.quiero {
			t.Errorf("%s = %+v, quiero %+v", c.nombre, got, c.quiero)
		}
	}
}

// TestElItemActivoSigueAlCarril: el ítem activo del menú es el velo del carril, con su
// texto, en las tres apariencias. Los esperados, a mano de appearance.css.
func TestElItemActivoSigueAlCarril(t *testing.T) {
	blanco := rgb(0xffffff)
	for v, quiero := range []color.NRGBA{{255, 255, 255, 36}, {127, 211, 216, 41}, {255, 255, 255, 36}} {
		if got := Color("nav-active-bg", Variant(v)); got != quiero {
			t.Errorf("apariencia %d: nav-active-bg = %v, quiero %v", v, got, quiero)
		}
		if got := Color("nav-active-fg", Variant(v)); got != blanco {
			t.Errorf("apariencia %d: nav-active-fg = %v, quiero blanco", v, got)
		}
	}
}

// TestTodosLosJuegosDeLaHojaSeLeen: al arrancar solo se lee lo de la casa, así que una
// hoja con un bloque ilegible en otro color ya no impide arrancar: lo dice este test.
// Lee cada color que la hoja declara, y el de un producto.
func TestTodosLosJuegosDeLaHojaSeLeen(t *testing.T) {
	colores := append([]string{""}, Colores()...)
	if len(colores) < 3 {
		t.Fatalf("la hoja declara %v: faltan el cobalto o el de cada app", Colores())
	}
	for _, c := range colores {
		p := pedido{color: c}
		if c == ColorDeCadaApp {
			p.app = "mail"
		}
		crudas, err := parseCrudasDe(oscuroElegido, p, coloresCSS, aparienciaCSS)
		if err != nil {
			t.Errorf("%+v: %v", p, err)
			continue
		}
		for v := range crudas {
			if len(crudas[v]) != len(casa().paletas[Light]) {
				t.Errorf("%+v, apariencia %d: %d tokens y la casa tiene %d", p, v, len(crudas[v]), len(casa().paletas[Light]))
			}
		}
	}
}

// TestElCromoPapelEsUnEjeAparte: el cromo «papel» pone el menú y la barra en
// los colores de la página, con la tinta del texto, en las tres apariencias, sin tocar el
// color de marca; y se quita igual que se pone. Visto en rojo sin `apilarBloque` (el menú
// seguía en petróleo) y con la apertura del bloque mal escrita (ídem).
func TestElCromoPapelEsUnEjeAparte(t *testing.T) {
	t.Cleanup(func() { ElegirCromo(""); ElegirColor("") })
	primario := Color("primary", Light)
	if EsPapel() || !ElegirCromo(CromoPapel) || !EsPapel() {
		t.Fatal("el cromo por defecto no es el de color, o elegir «papel» no cambia nada")
	}
	if ElegirCromo(CromoPapel) {
		t.Error("elegir el cromo que ya está dice que ha cambiado: se repintaría sin motivo")
	}
	for v := range variantes {
		va := Variant(v)
		for nombre, quiero := range map[string]string{
			// El menú es `frame-bg`: el papel blanco queda para el contenido (ADR 0092).
			"sidebar-bg": "frame-bg",
			// La entrada activa del menú es papel, como una pestaña.
			"sidebar-active-bg": "surface",
			"sidebar-fg":        "text", "sidebar-fg-muted": "text-muted", "sidebar-indicator": "primary",
		} {
			if got := Color(nombre, va); got != Color(quiero, va) {
				t.Errorf("papel, apariencia %d: %s = %v y %s = %v", v, nombre, got, quiero, Color(quiero, va))
			}
		}
	}
	if Color("primary", Light) != primario {
		t.Error("el cromo ha tocado el color de marca")
	}
	// Con otro color de la suite el menú sigue en papel: el cromo pesa más que el carril.
	ElegirColor("cobalto")
	if Color("sidebar-bg", Light) != Color("frame-bg", Light) {
		t.Errorf("papel en cobalto: el menú pinta %v", Color("sidebar-bg", Light))
	}
	if !ElegirCromo("") || EsPapel() || Color("sidebar-bg", Light) != rgb(0x3355d6) {
		t.Error("quitar el cromo no devuelve el carril del color elegido")
	}
}
