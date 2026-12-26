// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// Los guardianes del repaso visual del 2026-11-30: cuatro cosas que se veían mal en las
// capturas de la app y que la web ya hacía bien (o deja de hacer mal en el mismo cambio).

// tarjetasVistas son las tarjetas colgadas en la ventana, de arriba abajo.
func tarjetasVistas(w fyne.Window) []*Tarjeta {
	var out []*Tarjeta
	recorrerInterno(w.Canvas().Content(), func(o fyne.CanvasObject) {
		if t, ok := o.(*Tarjeta); ok && t.Visible() {
			out = append(out, t)
		}
	})
	d := fyne.CurrentApp().Driver()
	slices.SortStableFunc(out, func(a, b *Tarjeta) int {
		return int(d.AbsolutePositionForObject(a).Y - d.AbsolutePositionForObject(b).Y)
	})
	return out
}

// TestLasColumnasApiladasNoSeMontan: en el teléfono las tres columnas van una debajo de
// otra, y la rejilla que las apila contaba el alto de cada una SIN repartir su texto (o
// al ancho de la vez anterior). A 360, «Pedir tres presupuestos a empresas de mudanza.»
// parte en dos líneas y la columna de debajo —«Cajas»— se montaba 11 px sobre el estado
// de «Presupuesto».
//
// VISTO EN ROJO con el `container.NewStack` de antes en lugar de `pilaColumna`: «Cajas»
// empieza en y=351,25 y «Presupuesto» acaba en 362.
func TestLasColumnasApiladasNoSeMontan(t *testing.T) {
	p, w := montarCaptura(t, 360, 740, "columns")
	p.Repintar()
	ts := tarjetasVistas(w)
	if len(ts) != 4 {
		t.Fatalf("se esperaban las cuatro tarjetas del cuaderno, hay %d", len(ts))
	}
	// La premisa: a este ancho la primera parte su texto. Si deja de hacerlo, este
	// guardián ya no guarda nada.
	if ancha := MedidaTarjetaNota(ts[0], 1000).Height; ts[0].Size().Height <= ancha {
		t.Fatalf("«%s» ya no parte su texto a 360 (%v de alto, %v sin partir)", ts[0].nota.Titulo, ts[0].Size().Height, ancha)
	}
	d := fyne.CurrentApp().Driver()
	for i := 1; i < len(ts); i++ {
		arriba, abajo := ts[i-1], ts[i]
		fin := d.AbsolutePositionForObject(arriba).Y + arriba.Size().Height
		if y := d.AbsolutePositionForObject(abajo).Y; y < fin+HuecoLista-0.5 {
			t.Errorf("«%s» empieza en y=%v y «%s» acaba en %v: se montan (o se tocan)",
				abajo.nota.Titulo, y, arriba.nota.Titulo, fin)
		}
	}
}

// TestUnaTareaSinTextoEsSuRenglonTambienEnLaTarjeta: la web calla el cuerpo de una
// tarea sin texto en todas las vistas (`note.kind === 'todo' && !contenido &&
// !seleccionada ? null`), y aquí solo se callaba en la libreta: en un cuaderno en
// columnas cada tarea suelta llevaba debajo un «Escribe algo…» con su lápiz, y medía el
// doble. Elegida, lo enseña: es donde se pulsa para añadirle texto.
//
// VISTO EN ROJO con el `t.Diario &&` de antes en `Tarjeta.cuerpo`: la marca se ve una vez.
func TestUnaTareaSinTextoEsSuRenglonTambienEnLaTarjeta(t *testing.T) {
	p, w := montarCaptura(t, 1280, 800, "columns")
	p.Repintar()
	marca := p.tr.T("note.placeholder", nil)
	if n := vistos(w, marca); n != 0 {
		t.Errorf("la tarea sin texto pinta «%s» %d veces sin estar elegida", marca, n)
	}
	web := webref.Read(t, "apps/frontend/apps/notes/src/components/NoteCard.tsx")
	if regla := "note.kind === 'todo' && !contenido && !seleccionada ? null"; !strings.Contains(web, regla) {
		t.Errorf("la web ya no dice %q", regla)
	}

	p.lienzo.Seleccionada = "n3"
	p.Repintar()
	if n := vistos(w, marca); n != 1 {
		t.Errorf("elegida, la tarea sin texto pinta «%s» %d veces; tocaba una", marca, n)
	}
}

// TestLosTitulosDeUnNivelDelArbolCaenEnLaMismaVertical: la fila sin hijas dejaba un
// hueco `w-7` (28) donde su hermana con hijas lleva el botón de plegar (24), y su título
// iba 4 px más adentro. En la web, con el dedo, el botón sube a 44 y eran 16 hacia el
// otro lado. El hueco mide ahora lo que el botón.
//
// VISTO EN ROJO con `HuecoSinPliegue = 7 * 0.25 * tema.Rem`: 28 frente a 24.
func TestLosTitulosDeUnNivelDelArbolCaenEnLaMismaVertical(t *testing.T) {
	for _, tactil := range []bool{false, true} {
		quitar := ui.TactilDePrueba(tactil)
		con := NuevaFilaNotaArbol("Con hijas")
		con.Pliegue = botonPliegue("Plegar", false, nil, nil)
		sin := NuevaFilaNotaArbol("Sin hijas")
		var xs [2]float32
		for i, f := range []*FilaNotaArbol{con, sin} {
			f.Resize(fyne.NewSize(300, AltoFilaArbol()))
			r, ok := test.WidgetRenderer(f).(*filaArbolRenderer)
			if !ok {
				quitar()
				t.Fatal("la fila del árbol ya no tiene su renderer")
			}
			r.Layout(f.Size())
			xs[i] = r.botonX
		}
		quitar()
		if xs[0] != xs[1] {
			t.Errorf("táctil=%v: el título de la fila con hijas empieza en x=%v y el de la que no, en x=%v", tactil, xs[0], xs[1])
		}
	}
	web := webref.Read(t, "apps/frontend/apps/notes/src/components/NoteTree.tsx")
	if hueco := `class="inline-block w-6 shrink-0 pointer-coarse:w-[max(44px,2.75rem)]"`; !strings.Contains(web, hueco) {
		t.Errorf("la web ya no dice %q", hueco)
	}
}

// TestElTituloDelArbolVaTrasElHuecoDelGlifo: el glifo de 18 (tarea, enlace o el icono
// elegido) solo lo llevan algunas notas, y su hueco solo existía en ellas: una tarea de
// primer nivel tenía el título 20 px más adentro que su hermana de texto, y más que una
// hija, así que el árbol mentía sobre quién cuelga de quién. Ahora el hueco está en
// todas (`data-hueco-glifo` de NoteTree.tsx).
func TestElTituloDelArbolVaTrasElHuecoDelGlifo(t *testing.T) {
	texto := NuevaFilaNotaArbol("Texto")
	tarea := NuevaFilaNotaArbol("Tarea")
	tarea.Glifo, tarea.TintaGlifo = GlifoPorNombre("todo"), "text-subtle"
	var xs [2]float32
	for i, f := range []*FilaNotaArbol{texto, tarea} {
		f.Resize(fyne.NewSize(300, AltoFilaArbol()))
		r, ok := test.WidgetRenderer(f).(*filaArbolRenderer)
		if !ok {
			t.Fatal("la fila del árbol ya no tiene su renderer")
		}
		r.Layout(f.Size())
		xs[i] = r.titulo.Position().X
	}
	if xs[0] != xs[1] {
		t.Errorf("el título de la nota de texto empieza en x=%v y el de la tarea, en x=%v", xs[0], xs[1])
	}
	web := webref.Read(t, "apps/frontend/apps/notes/src/components/NoteTree.tsx")
	if hueco := `<span data-hueco-glifo="" class="flex w-4.5 shrink-0 justify-center">`; !strings.Contains(web, hueco) {
		t.Errorf("la web ya no dice %q", hueco)
	}
}

// TestElPuntoDeUnEstadoVaCentradoConSuNombre: el punto de color de «● Alta» iba en una
// fila alineada ARRIBA, y sus 8 px quedaban 2 por encima del centro de la letra de 12.
// La web lo centra (`inline-flex items-center` de `Badge`).
//
// VISTO EN ROJO con `ui.Fila` en `insigniaEstado`: centros en y=8 y en y=10.
func TestElPuntoDeUnEstadoVaCentradoConSuNombre(t *testing.T) {
	o := insigniaEstado(api.NoteState{Name: "Alta", Color: "#b0413a"}, tema.Claro)
	o.Resize(o.MinSize())
	var punto, nombre float32 = -1, -1
	var ir func(o fyne.CanvasObject, y float32)
	ir = func(o fyne.CanvasObject, y float32) {
		y += o.Position().Y
		switch x := o.(type) {
		case *canvas.Rectangle:
			if x.Size().Width == PuntoEstado && x.Size().Height == PuntoEstado {
				punto = y + x.Size().Height/2
			}
		case *fyne.Container:
			// La caja de línea del nombre: su centro es el de la letra.
			if _, ok := x.Layout.(*cajaLinea); ok {
				nombre = y + x.Size().Height/2
			}
			for _, h := range x.Objects {
				ir(h, y)
			}
		}
	}
	ir(o, -o.Position().Y)
	if punto < 0 || nombre < 0 {
		t.Fatalf("no se encuentran el punto (%v) y el nombre (%v) de la insignia", punto, nombre)
	}
	if d := punto - nombre; d > 0.5 || d < -0.5 {
		t.Errorf("el centro del punto está en y=%v y el del nombre en y=%v", punto, nombre)
	}
}
