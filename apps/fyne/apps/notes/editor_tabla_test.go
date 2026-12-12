// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLasFlechasEntranEnLaTabla: con un párrafo encima de una tabla estrecha, subir desde
// el párrafo de debajo —con el cursor más a la derecha que la tabla— entra en su última
// fila, por la celda más cercana, y no se la salta; de una celda se sube a la de encima
// de su columna, sin pasar por las otras de su fila; y bajar desde el párrafo de arriba
// entra en la primera fila.
//
// VISTO EN ROJO (2026-09-25, en el frontal): con la preferencia por la columna mirando
// TODAS las líneas, el párrafo de arriba (de lado a lado, siempre «en la columna») ganaba
// a la última fila y la flecha saltaba la tabla entera. Es lo que vio Mail.
func TestLasFlechasEntranEnLaTabla(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer(`<p>arriba</p><table><tbody><tr><td>a1</td><td>b1</td></tr>`+
		`<tr><td>a2</td><td>b2</td></tr></tbody></table><p>una línea bastante más ancha que la tabla</p>`), "")
	w := test.NewWindow(ed)
	defer w.Close()
	w.Resize(fyne.NewSize(500, 300))
	z := ed.zona
	flecha := func(k fyne.KeyName, quiero int, que string) {
		t.Helper()
		z.TypedKey(&fyne.KeyEvent{Name: k})
		if ed.cur.B != quiero {
			t.Fatalf("%s: el cursor queda en el bloque %d (%q) y tenía que ir al %d", que, ed.cur.B,
				ed.doc.Bloques[ed.cur.B].Texto(), quiero)
		}
	}
	flecha(fyne.KeyUp, 4, "subir desde debajo de la tabla")
	flecha(fyne.KeyUp, 2, "subir de b2")
	flecha(fyne.KeyUp, 0, "subir de la primera fila")
	flecha(fyne.KeyDown, 2, "bajar desde el párrafo de arriba")

	ed.moverA(Pos{3, 1}) // en «a2»
	ed.hayX = false
	flecha(fyne.KeyUp, 1, "subir de a2")
}

// TestUnaCeldaCombinadaNoSaleCruzada: los bordes van por celda, así que la que ocupa dos
// columnas no lleva la raya de entre las dos por dentro.
//
// VISTO EN ROJO (2026-09-25, en el frontal): con la rejilla de lado a lado, la raya de
// entre columnas cruzaba «Todo junto».
func TestUnaCeldaCombinadaNoSaleCruzada(t *testing.T) {
	const td = `<td style="border: 1px solid #d4d0c8; padding: 6px 8px"`
	d := Leer(`<table><tbody><tr>` + td + `>Cuarto</td>` + td + `>Cajas</td></tr><tr>` + td +
		` colspan="2">Todo junto</td></tr></tbody></table>`)
	m := Maquetar(d, 300, tema.Claro)
	var junto LineaProsa
	for _, l := range m.Lineas {
		if len(l.Trozos) > 0 && l.Trozos[0].Texto == "Todo junto" {
			junto = l
		}
	}
	if junto.ZonaX1 == 0 {
		t.Fatal("no está la línea de la celda combinada")
	}
	rayas := 0
	for _, a := range m.Adornos {
		if a.Tipo != adornoCaja || a.An != 1 {
			continue
		}
		rayas++
		if a.X > junto.ZonaX0 && a.X < junto.ZonaX1-1 && a.Y < junto.Y+junto.Alto && a.Y+a.Al > junto.Y {
			t.Errorf("una raya vertical cruza la celda combinada en x=%.1f", a.X)
		}
	}
	if rayas < 6 {
		t.Errorf("solo hay %d rayas verticales: faltan bordes", rayas)
	}
}

// TestSeEntraEnUnaCeldaConRowspanDesdeCualquierFila: la celda que ocupa dos filas está en
// las dos, así que subir desde la fila de debajo, en su columna, entra en ella.
//
// VISTO EN ROJO (2026-09-26, en el frontal): agrupando por `Celda.Fila`, la flecha iba a
// «B2», la de la otra columna.
func TestSeEntraEnUnaCeldaConRowspanDesdeCualquierFila(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer(`<table><tbody><tr><td rowspan="2">A</td><td>B1</td></tr>`+
		`<tr><td>B2</td></tr><tr><td>C1</td><td>C2</td></tr></tbody></table>`), "")
	w := test.NewWindow(ed)
	defer w.Close()
	w.Resize(fyne.NewSize(500, 300))
	ed.moverA(Pos{3, 0}) // en «C1»
	ed.hayX = false
	ed.zona.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if ed.cur.B != 0 {
		t.Errorf("subir de C1 deja el cursor en %q y tenía que entrar en «A»", ed.doc.Bloques[ed.cur.B].Texto())
	}
}

// TestClicEnTablaNoSaltaDeLinea: al entrar en una tabla con el ratón (MouseDown seguido
// de Tapped), barraTabla no desplaza zonaEdicion antes de Tapped y el cursor cae en la
// celda pulsada; además pulsar en el relleno vertical de una celda alta no salta de fila.
func TestClicEnTablaNoSaltaDeLinea(t *testing.T) {
	ed := NuevoEditorNota(trInterno(t), Leer(`<p>arriba</p><table><tbody>`+
		`<tr><td>A1</td><td>B1 texto muy largo que envuelve en varias líneas dentro de la misma celda para darle altura a la fila entera</td></tr>`+
		`<tr><td>A2</td><td>B2</td></tr></tbody></table>`), "")
	w := test.NewWindow(ed)
	defer w.Close()
	w.Resize(fyne.NewSize(420, 400))
	ed.moverA(Pos{0, 0}) // fuera de la tabla: barraTabla oculta
	if ed.barraTabla.Visible() {
		t.Fatal("fuera de la tabla barraTabla debe estar oculta")
	}
	yZonaAntes := ed.zona.Position().Y
	m := ed.zona.maquetado()
	// Localizar la línea de A2 y el borde superior de la celda A1 (relleno vertical).
	var lineaA1, lineaA2 LineaProsa
	for _, l := range m.Lineas {
		if len(l.Trozos) > 0 && l.Trozos[0].Texto == "A1" {
			lineaA1 = l
		}
		if len(l.Trozos) > 0 && l.Trozos[0].Texto == "A2" {
			lineaA2 = l
		}
	}
	if lineaA2.ZonaY1 <= lineaA2.ZonaY0 || lineaA1.ZonaY1 <= lineaA1.ZonaY0 {
		t.Fatalf("las líneas de tabla no tienen ZonaY: A1=%+v A2=%+v", lineaA1, lineaA2)
	}
	posA2 := fyne.NewPos(ed.zona.pxIzq()+lineaA2.X0+4, PYZonaEd+lineaA2.Y+lineaA2.Alto/2)
	ed.zona.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: posA2}, Button: desktop.MouseButtonPrimary})
	if ed.zona.Position().Y != yZonaAntes {
		t.Fatalf("MouseDown desplazó zonaEdicion de %.1f a %.1f antes de Tapped", yZonaAntes, ed.zona.Position().Y)
	}
	ed.zona.Tapped(&fyne.PointEvent{Position: posA2})
	if got := ed.doc.Bloques[ed.cur.B].Texto(); got != "A2" {
		t.Fatalf("tras clicar A2 el cursor cayó en %q", got)
	}
	if !ed.barraTabla.Visible() {
		t.Fatal("tras clicar en la tabla barraTabla no apareció")
	}
	// Pulsar cerca del borde superior de la celda A1 (relleno vertical): sigue en A1, no en «arriba».
	posRellenoA1 := fyne.NewPos(ed.zona.pxIzq()+lineaA1.ZonaX0+4, PYZonaEd+lineaA1.ZonaY0+2)
	if p, ok := ed.zona.posEn(posRellenoA1); !ok || ed.doc.Bloques[p.B].Texto() != "A1" {
		t.Fatalf("clicar el relleno vertical de A1 devolvió %v (%v)", p, ok)
	}
}
