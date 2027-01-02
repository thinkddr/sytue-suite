// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaCuentaDelCuadernoQueSeAbre: mientras llegan sus notas, y si no llegan, el cuaderno abierto
// enseña las que dijo el servidor, como en la web (NotesApp.tsx: `!cargandoNotas`); leídas, las
// que hay.
//
// VISTO EN ROJO: al abrirlo se quedaba sin número hasta que llegaban sus notas, y sin red, para
// siempre.
func TestLaCuentaDelCuadernoQueSeAbre(t *testing.T) {
	test.NewTempApp(t)
	p, _ := pantallaConServicio(t, nil, notaTexto("a", "Obra", ""))
	p.svc = api.NewNotes("http://127.0.0.1:1", nil, nil)
	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	p.lateral.Fase = Exito // la lista de cuadernos ya está
	c2 := p.cuadernos[1]
	cuenta := func() (n int) {
		fyne.DoAndWait(func() { p.Repintar(); n = p.lateral.cuantas(c2) })
		return n
	}
	p.abrirCuaderno(c2)
	if n := cuenta(); n != 5 {
		t.Errorf("mientras llegan sus notas dice %d", n)
	}
	esperar(t, func() (ya bool) {
		fyne.DoAndWait(func() { ya = p.lienzo.Fase != Cargando })
		return ya
	})
	if n := cuenta(); n != 5 {
		t.Errorf("sin haberlas podido leer dice %d", n)
	}
	fyne.DoAndWait(func() { p.cuadernoLeido, p.notas = c2.ID, nil })
	if n := cuenta(); n != 0 {
		t.Errorf("leído y vacío dice %d", n)
	}
}

// TestAlSalirDeUnCuadernoSeQuedaSuCuenta: el abierto cuenta las notas que hay, y al abrir otro
// enseña esas y no las que dijo el servidor al cargar la lista.
//
// VISTO EN ROJO (2026-12-27): con una nota nueva y otra borrada desde entonces volvía al número
// de antes hasta la siguiente lectura.
func TestAlSalirDeUnCuadernoSeQuedaSuCuenta(t *testing.T) {
	test.NewTempApp(t)
	p, _ := pantallaConServicio(t, nil, notaTexto("a", "Obra", ""), notaTexto("b", "Luz", ""))
	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	p.lateral.Fase, p.cuadernoLeido = Exito, "c1"
	p.cuadernos[0].Notas = 7
	fyne.DoAndWait(func() { p.abrirCuaderno(p.cuadernos[1]); p.Repintar() })
	if n := p.lateral.cuantas(p.cuadernos[0]); n != 2 {
		t.Errorf("al salir dice %d", n)
	}
}

// TestElLateralEnseñaLasNotasComoElArbol: en un cuaderno en árbol, las notas que cuelgan de su
// fila van en el orden propio, también las de otra columna y la que se acaba de mover, y la que no
// tiene título enseña cómo empieza (web: `n.title || resumenNota(n, 60)`).
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): salían como las da el servidor —por columna
// y después por posición— y todas las sin título decían «Sin título».
func TestElLateralEnseñaLasNotasComoElArbol(t *testing.T) {
	p, _ := pantallaConServicio(t, nil,
		api.Note{ID: "a", NotebookID: "c1", Kind: "text", Title: "Primera", Position: 0},
		api.Note{ID: "c", NotebookID: "c1", Kind: "text", Title: "Tercera", Position: 2},
		api.Note{ID: "b", NotebookID: "c1", Kind: "text", Content: "Llamar al casero<div>y pagar</div>", Col: 1, Position: 1},
		api.Note{ID: "d", NotebookID: "c1", Kind: "text", Col: 1, Position: 3})
	p.activo.Vista = VistaArbol
	for i := range p.cuadernos {
		if p.cuadernos[i].ID == p.activo.ID {
			p.cuadernos[i].Vista = VistaArbol
		}
	}
	montar(t, p)
	salen := func() string {
		p.Repintar()
		var rotulos []string
		recorrerInterno(p.lateralHecho, func(o fyne.CanvasObject) {
			if f, ok := o.(*ui.FilaLateral); ok && f.Rama != nil && f.Rama.Hoja {
				rotulos = append(rotulos, f.Rotulo)
			}
		})
		return strings.Join(rotulos, " · ")
	}
	if s := salen(); s != "Primera · Llamar al casero y pagar · Tercera · Sin título" {
		t.Errorf("el lateral dice %q", s)
	}
	p.notas[slices.IndexFunc(p.notas, func(n Nota) bool { return n.ID == "a" })].Posicion = 9
	if s := salen(); s != "Llamar al casero y pagar · Tercera · Sin título · Primera" {
		t.Errorf("al mover, el lateral dice %q", s)
	}
	i := slices.IndexFunc(p.notas, func(n Nota) bool { return n.ID == "d" })
	p.notas[i].Doc = LeerNota("<b>Medir</b> el salón")
	if s := salen(); s != "Llamar al casero y pagar · Tercera · Medir el salón · Primera" {
		t.Errorf("al escribir en la nota, el lateral dice %q", s)
	}
}

// TestPulsarUnaNotaDelArbolLaAbre: también desde Fijadas, Recordatorios o Buscar, donde el árbol
// del cuaderno abierto sigue a la vista.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): la página se quedaba en Fijadas.
func TestPulsarUnaNotaDelArbolLaAbre(t *testing.T) {
	p, _ := pantallaConServicio(t, map[string]string{"GET /notes/pinned": `[]`},
		api.Note{ID: "t1", NotebookID: "c1", Kind: "text", Content: "<p>uno</p>"},
		api.Note{ID: "t2", NotebookID: "c1", Kind: "text", Content: "<p>dos</p>"})
	p.activo.Vista = VistaArbol
	for i := range p.cuadernos {
		if p.cuadernos[i].ID == p.activo.ID {
			p.cuadernos[i].Vista = VistaArbol
		}
	}
	montar(t, p)
	p.irA(VistaFijadas)
	var fila *ui.FilaLateral
	recorrerInterno(p.lateralHecho, func(o fyne.CanvasObject) {
		if f, ok := o.(*ui.FilaLateral); ok && f.Rotulo == "dos" {
			fila = f
		}
	})
	if fila == nil {
		t.Fatal("el árbol no está a la vista")
	}
	test.Tap(fila)
	if p.vista != VistaCuaderno || p.lienzo.Seleccionada != "t2" {
		t.Errorf("se queda en la vista %v, con %q elegida", p.vista, p.lienzo.Seleccionada)
	}
}
