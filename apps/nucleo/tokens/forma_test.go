// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tokens

import (
	"image/color"
	"testing"
)

// TestLasMedidasDeFormaSonLasDeLaTabla: las medidas de Marco y de Carril salen de
// theme.css (y, los títulos de Marco, de la regla de la hoja en appearance.css). Los
// esperados son la tabla del comentario «Tokens de forma» de theme.css, copiada a mano:
// si salieran del lector, el test se comprobaría a sí mismo.
//
// Desde el ADR 0092 la hoja de Marco ya no reasigna los títulos (seminegrita y escala 1
// en las dos formas), así que la regla `.sytue-sheet` no aporta medidas; el lector la
// sigue leyendo por si vuelve a hacerlo.
//
// VISTO EN ROJO con la tabla anterior (píldora de 999 px, tarjeta de 16, títulos 800 a
// escala 1,1): catorce diferencias, una por medida que cambió.
func TestLasMedidasDeFormaSonLasDeLaTabla(t *testing.T) {
	px := func(n float64) Medida { return Medida{Valor: n, Unidad: "px"} }
	rem := func(n float64) Medida { return Medida{Valor: n, Unidad: "rem"} }
	sin := func(n float64) Medida { return Medida{Valor: n} }
	for _, c := range []struct {
		nombre        string
		marco, carril Medida
	}{
		{"radius-control", px(8), px(4)},
		{"radius-nav", px(12), px(6)},
		{"radius-card", px(12), px(8)},
		{"radius-row", px(8), px(0)},
		{"radius-sheet", px(12), px(0)},
		{"sheet-gap", px(10), px(0)},
		{"nav-pad", rem(0.75), rem(0.625)},
		{"nav-indicator", px(3), px(3)},
		{"nav-active-weight", sin(600), sin(500)},
		{"rail-indicator", px(3), px(0)},
		{"row-grow", px(2), px(0)},
		{"row-inset", px(8), px(0)},
		{"row-bar", px(0), px(2)},
		{"title-weight", sin(600), sin(600)},
		{"subtitle-weight", sin(600), sin(600)},
		{"title-scale", sin(1), sin(1)},
	} {
		if got := MedidaEnForma(c.nombre, false); got != c.marco {
			t.Errorf("Marco: %s = %+v, quiero %+v", c.nombre, got, c.marco)
		}
		if got := MedidaEnForma(c.nombre, true); got != c.carril {
			t.Errorf("Carril: %s = %+v, quiero %+v", c.nombre, got, c.carril)
		}
	}
}

// TestLaFormaEsUnEjeAparte: Marco es la hoja sin atributo y la forma por defecto; Carril
// se elige. La forma trae sus propios tokens de color —el ítem activo del menú, y en
// Marco el marco y la hoja— de los bloques finales de appearance.css, y no toca el
// color de la suite ni el tema. Los esperados, a mano de esos bloques.
//
// VISTO EN ROJO sin apilar los bloques de la forma: `frame-from` no existe y entra en
// pánico.
func TestLaFormaEsUnEjeAparte(t *testing.T) {
	t.Cleanup(func() { ElegirForma(""); ElegirColor("") })
	if EsCarril() {
		t.Fatal("la forma por defecto es Marco y sale Carril")
	}
	// Marco: el marco es el color del menú, liso en los tres modos, y la hoja del
	// traslúcido, `surface-raised` opaca (ADR 0092: ni degradado ni velo).
	for _, c := range []struct {
		nombre                    string
		claro, oscuro, traslucido color.NRGBA
	}{
		{"frame-from", rgb(0x0c5f68), rgb(0x0d2a2e), rgb(0x09545c)},
		{"frame-to", rgb(0x0c5f68), rgb(0x0d2a2e), rgb(0x09545c)},
		{"sheet-bg", Color("bg", Light), Color("bg", Dark), rgb(0xf8fafb)},
		// El ítem activo es el velo del menú, con su texto: los mismos en las dos formas.
		{"nav-active-bg", color.NRGBA{255, 255, 255, 36}, color.NRGBA{127, 211, 216, 41}, color.NRGBA{255, 255, 255, 36}},
		{"nav-active-fg", rgb(0xffffff), rgb(0xffffff), rgb(0xffffff)},
	} {
		for v, quiero := range []color.NRGBA{c.claro, c.oscuro, c.traslucido} {
			if got := Color(c.nombre, Variant(v)); got != quiero {
				t.Errorf("Marco, apariencia %d: %s = %v, quiero %v", v, c.nombre, got, quiero)
			}
		}
	}
	primario := Color("primary", Light)
	if !ElegirForma("carril") || !EsCarril() {
		t.Fatal("elegir Carril no ha cambiado nada")
	}
	if ElegirForma("carril") {
		t.Error("elegir la forma que ya está dice que ha cambiado: se repintaría sin motivo")
	}
	if Color("primary", Light) != primario || Color("nav-active-bg", Light) != (color.NRGBA{255, 255, 255, 36}) {
		t.Error("cambiar de forma ha tocado el color, o Carril ha perdido su ítem activo")
	}
	// Con otro color de la suite, la forma sigue siendo la elegida, y al revés.
	ElegirColor("cobalto")
	if !EsCarril() || Color("sidebar-bg", Light) != rgb(0x3355d6) {
		t.Error("cambiar de color ha cambiado la forma, o no ha cambiado el color")
	}
	if !ElegirForma("marco") || EsCarril() || Color("frame-from", Light) != rgb(0x3355d6) {
		t.Errorf("Marco en cobalto: el marco pinta %v y es el carril de cobalto", Color("frame-from", Light))
	}
	if ElegirForma("") || ElegirForma("hexagonal") {
		t.Error("el vacío, o una forma que no existe, tienen que dejar Marco sin cambiar nada")
	}
}

// TestTodosLosJuegosDeLaHojaSeLeen: al arrancar solo se lee lo de la casa, así que una
// hoja con un bloque ilegible en otro color o en la otra forma ya no impide arrancar: lo
// dice este test. Lee cada color que la hoja declara, en las dos formas, y el de un
// producto.
func TestTodosLosJuegosDeLaHojaSeLeen(t *testing.T) {
	colores := append([]string{""}, Colores()...)
	if len(colores) < 3 {
		t.Fatalf("la hoja declara %v: faltan el cobalto o el de cada app", Colores())
	}
	for _, carril := range []bool{false, true} {
		for _, c := range colores {
			p := pedido{color: c, carril: carril}
			if c == ColorDeCadaApp {
				p.app = "mail"
			}
			crudas, err := parseCrudasDe(oscuroElegido, p, coloresCSS, aparienciaCSS)
			if err != nil {
				t.Errorf("%+v: %v", p, err)
				continue
			}
			for v := range crudas {
				if len(crudas[v]) != len(casa().paletas[Light]) && !carril {
					t.Errorf("%+v, apariencia %d: %d tokens y la casa tiene %d", p, v, len(crudas[v]), len(casa().paletas[Light]))
				}
			}
		}
	}
}

// TestElCromoPapelEsUnEjeAparte: el cromo «papel» pone el marco, el menú y la hoja en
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
			// El marco es `frame-bg` y la hoja, el lienzo (`bg`): el papel blanco queda
			// para el contenido que va encima (ADR 0092). Fueron `bg` y `surface`.
			"sidebar-bg": "frame-bg", "frame-from": "frame-bg", "frame-to": "frame-bg", "sheet-bg": "bg",
			// La entrada activa del menú es papel sobre el marco, como una pestaña.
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
