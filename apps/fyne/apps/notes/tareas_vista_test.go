// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// conTareas deja la vista «Tareas» con una pendiente de ayer, una de hoy y una de un
// cuaderno con color.
func conTareas(t *testing.T, estado string) (*Pantalla, *servicioFalso) {
	t.Helper()
	test.NewTempApp(t)
	hoy := time.Now().Format(time.DateOnly)
	ayer := time.Now().AddDate(0, 0, -1).Format(time.DateOnly)
	p, falso := pantallaConServicio(t, map[string]string{
		"POST /notes/t1/postpone": `{"id":"dia-hoy","title":"Hoy"}`,
	})
	p.cuadernos[1].Color = "#0e7490" // «Trabajo»
	terminada := estado != api.TareaAbierta
	p.vista, p.tareas = VistaTareas, estadoTareas{fase: Exito, estado: estado, lista: []api.Tarea{
		{Note: api.Note{ID: "t1", NotebookID: "dia-ayer", Kind: "todo", Title: "Llamar a la gestoría", Checked: terminada}, Notebook: "Ayer", DailyDate: ayer},
		{Note: api.Note{ID: "t2", NotebookID: "dia-hoy", Kind: "todo", Title: "Reservar la furgoneta", Checked: terminada}, Notebook: "Hoy", DailyDate: hoy},
		{Note: api.Note{ID: "t3", NotebookID: "c2", Kind: "todo", Title: "Comprar cinta", Checked: terminada}, Notebook: "Reunión de equipo"},
	}}
	return p, falso
}

// titulosDeTareas son los títulos de las filas que pinta la vista.
func titulosDeTareas(p *Pantalla) []string {
	var out []string
	for _, x := range p.tareas.lista {
		if slices.Contains(textosInternos(p.vistaTareas(tema.Claro)), x.Title) {
			out = append(out, x.Title)
		}
	}
	return out
}

// botonesDe son los `ui.Boton` que pinta un objeto.
func botonesDe(o fyne.CanvasObject) []*ui.Boton {
	var out []*ui.Boton
	recorrerInterno(o, func(x fyne.CanvasObject) {
		if b, ok := x.(*ui.Boton); ok {
			out = append(out, b)
		}
	})
	return out
}

// puntosDe son los colores de los puntos de cuaderno (`punto` a LadoPuntoCuaderno).
func puntosDe(o fyne.CanvasObject) []color.Color {
	var out []color.Color
	recorrerInterno(o, func(x fyne.CanvasObject) {
		if r, ok := x.(*canvas.Rectangle); ok && r.CornerRadius == LadoPuntoCuaderno/2 &&
			r.MinSize() == fyne.NewSize(LadoPuntoCuaderno, LadoPuntoCuaderno) {
			out = append(out, r.FillColor)
		}
	})
	return out
}

// TestElFiltroDeTareasDejaLasQueCoinciden: el campo de la vista filtra por título o por
// sitio, sin acentos ni mayúsculas; sin coincidencias lo dice y «Quitar filtro» vuelve
// a enseñarlas todas.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. «Tareas» junta las de todos los
// cuadernos y no había forma de buscar una. Guarda el filtro, su vacío y quitarlo.
// VISTO EN ROJO: sin el cambio no hay campo (`filaFiltroTareas` no existe) y las tres
// filas salen siempre.
func TestElFiltroDeTareasDejaLasQueCoinciden(t *testing.T) {
	p, _ := conTareas(t, api.TareaAbierta)
	campo := p.campoFiltroTareas()
	if !slices.ContainsFunc(entradasDe(p.vistaTareas(tema.Claro)), func(e *ui.Entrada) bool { return e == campo }) {
		t.Fatal("la vista no pinta el campo del filtro")
	}
	for escrito, quiero := range map[string][]string{
		"FURGONETA": {"Reservar la furgoneta"},
		"reunion":   {"Comprar cinta"}, // el sitio, sin tilde
		"":          {"Llamar a la gestoría", "Reservar la furgoneta", "Comprar cinta"},
	} {
		campo.PonerTexto(escrito)
		if got := titulosDeTareas(p); !slices.Equal(got, quiero) {
			t.Errorf("con %q salen %q, quiero %q", escrito, got, quiero)
		}
	}
	campo.PonerTexto("nada de esto")
	vs := vaciosDe(p.vistaTareas(tema.Claro))
	if len(vs) != 1 || vs[0].Titulo != p.tr.T("tasks.noMatches", nil) {
		t.Fatalf("sin coincidencias no se dice: %d vacíos", len(vs))
	}
	quitar, ok := vs[0].Accion.(*ui.Boton)
	if !ok || quitar.Texto != p.tr.T("filter.clear", nil) {
		t.Fatal("sin coincidencias no se ofrece quitar el filtro")
	}
	test.Tap(quitar)
	if got := titulosDeTareas(p); len(got) != 3 || campo.Texto() != "" {
		t.Errorf("después de quitar el filtro salen %q y el campo dice %q", got, campo.Texto())
	}
}

// entradasDe son los campos (`ui.Entrada`) que pinta un objeto.
func entradasDe(o fyne.CanvasObject) []*ui.Entrada {
	var out []*ui.Entrada
	recorrerInterno(o, func(x fyne.CanvasObject) {
		if e, ok := x.(*ui.Entrada); ok {
			out = append(out, e)
		}
	})
	return out
}

// TestLasTareasAtrasadasSeMarcanYSeTraenAHoy: una pendiente de un día que ya pasó lleva
// su día marcado «Atrasadas» y, en vez de «Mañana», «Hoy», que la pospone a hoy y la deja
// en la lista con su sitio nuevo; las hechas no están atrasadas.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): una mejora visual (la marca) y una de funciones (traerla
// a hoy). Guarda la marca solo en las pendientes, el botón y la petición con la fecha
// de hoy.
// VISTO EN ROJO: sin el cambio no sale «Atrasadas», las tres filas ofrecen «Mañana» y no
// hay ningún botón «Pasar a hoy».
func TestLasTareasAtrasadasSeMarcanYSeTraenAHoy(t *testing.T) {
	p, falso := conTareas(t, api.TareaAbierta)
	atrasadas := p.tr.T("tasks.overdue", nil)
	contar := func(o fyne.CanvasObject, s string) int {
		n := 0
		for _, x := range textosInternos(o) {
			if x == s {
				n++
			}
		}
		return n
	}
	vista := p.vistaTareas(tema.Claro)
	if n := contar(vista, atrasadas); n != 1 {
		t.Errorf("«%s» sale %d veces, quiero una (el día de ayer)", atrasadas, n)
	}
	var hoy *ui.Boton
	mananas := 0
	for _, b := range botonesDe(vista) {
		switch {
		case b.Rotulo == p.tr.T("task.toToday", nil):
			if hoy != nil {
				t.Error("hay más de un «Pasar a hoy»")
			}
			hoy = b
		case b.Texto == p.tr.T("task.tomorrow", nil):
			mananas++
		}
	}
	if hoy == nil || hoy.Texto != p.tr.T("daily.today", nil) || mananas != 2 {
		t.Fatalf("botones: hoy=%v, %d «Mañana»; quiero «Hoy» en la atrasada y «Mañana» en las otras dos", hoy != nil, mananas)
	}
	test.Tap(hoy)
	esperarRuta(t, falso, "POST /notes/t1/postpone")
	if c := falso.ultima(t, "POST /notes/t1/postpone"); c["date"] != time.Now().Format(time.DateOnly) {
		t.Errorf("«Hoy» la pospone a %v", c["date"])
	}
	for range 200 {
		fyne.DoAndWait(func() {})
		if p.tareas.lista[0].DailyDate == time.Now().Format(time.DateOnly) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if x := p.tareas.lista[0]; len(p.tareas.lista) != 3 || x.NotebookID != "dia-hoy" || x.DailyDate != time.Now().Format(time.DateOnly) {
		t.Errorf("traída a hoy, la lista queda %+v", p.tareas.lista)
	}
	if n := contar(p.vistaTareas(tema.Claro), atrasadas); n != 0 {
		t.Errorf("traída a hoy sigue «%s»", atrasadas)
	}

	hechas, _ := conTareas(t, api.TareaHecha)
	if n := contar(hechas.vistaTareas(tema.Claro), atrasadas); n != 0 {
		t.Errorf("en las hechas sale «%s» %d veces", atrasadas, n)
	}
}

// TestCadaSitioLlevaElPuntoDeSuCuaderno: en Tareas el rótulo de cada sitio lleva el punto
// del color de su cuaderno, y en Fijadas y la búsqueda cada fila junto al nombre del
// cuaderno; sin color conocido, sin punto.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual. El cuaderno era solo un nombre gris; con
// su punto, el del lateral, se ve de un vistazo de dónde es cada cosa.
// VISTO EN ROJO: sin el cambio ninguna de las dos vistas pinta un punto.
func TestCadaSitioLlevaElPuntoDeSuCuaderno(t *testing.T) {
	p, _ := conTareas(t, api.TareaAbierta)
	tono, _ := tokens.TonoDeUsuario("#0e7490")
	if got := puntosDe(p.vistaTareas(tema.Claro)); len(got) != 1 || got[0] != tono.NRGBA() {
		t.Errorf("Tareas pinta los puntos %v, quiero solo el de «Trabajo» (%v)", got, tono.NRGBA())
	}
	p.fijadas.Fase = Exito
	p.fijadas.Notas = []api.NoteHit{
		{ID: "n1", NotebookID: "c2", Notebook: "Trabajo", Title: "Presupuesto"},
		{ID: "n2", NotebookID: "c1", Notebook: "Mudanza", Title: "Cajas"},
	}
	if got := puntosDe(p.fijadas.Objeto(tema.Claro)); len(got) != 1 || got[0] != tono.NRGBA() {
		t.Errorf("Fijadas pinta los puntos %v, quiero solo el de «Trabajo»", got)
	}
}
