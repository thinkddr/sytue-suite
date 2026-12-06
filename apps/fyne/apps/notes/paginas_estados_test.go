// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// vaciosDe son los estados vacíos (`ui.Vacio`) que pinta un objeto.
func vaciosDe(o fyne.CanvasObject) []*ui.Vacio {
	var out []*ui.Vacio
	recorrerInterno(o, func(x fyne.CanvasObject) {
		if e, ok := x.(*ui.Vacio); ok {
			out = append(out, e)
		}
	})
	return out
}

// TestFijadasYPapeleraCarganConSuTituloYFilas: mientras llegan, Fijadas y la Papelera
// pintan ya su título y las filas en gris de una lista, como Tareas y «Compartido
// conmigo», no una rueda suelta en medio de la nada.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual de la carga de las páginas de Notepads.
// Guarda que las dos carguen con su título y FilasEsqueletoPagina filas, sin rueda.
// VISTO EN ROJO: con `estadoDeFase` de antes las dos dicen «0 filas, 1 rueda, sin título».
func TestFijadasYPapeleraCarganConSuTituloYFilas(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	p.fijadas.Fase, p.papelera.Fase = Cargando, Cargando
	for nombre, c := range map[string]struct {
		o      fyne.CanvasObject
		titulo string
	}{
		"fijadas":  {p.fijadas.Objeto(tema.Claro), p.tr.T("focus.pinned", nil)},
		"papelera": {p.papelera.Objeto(tema.Claro), p.tr.T("trash.title", nil)},
	} {
		_, filas, ruedas := piezasDeCarga(c.o)
		lineas := 0
		recorrerInterno(c.o, func(x fyne.CanvasObject) {
			if f, ok := x.(*ui.FilasEsqueleto); ok {
				f.Parar()
				lineas = f.Lineas
			}
		})
		titulo := slices.Contains(textosInternos(c.o), c.titulo)
		if filas != FilasEsqueletoPagina || lineas != 2 || ruedas != 0 || !titulo {
			t.Errorf("%s cargando: %d filas de %d líneas, %d ruedas, título=%v; quiero %d de 2 (las de la web), ninguna rueda y su título",
				nombre, filas, lineas, ruedas, titulo, FilasEsqueletoPagina)
		}
	}
}

// TestLasPaginasVaciasLlevanGlifoYPista: Fijadas, Archivo, Papelera, Tareas y «Compartido
// conmigo» vacías pintan el `<EmptyState>` con el glifo de su destino del menú y, debajo
// de la frase, qué hacer para que aparezca algo; no una frase gris sola.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual de los estados vacíos de Notepads. Guarda
// el glifo y la pista de cada página (las tareas hechas y canceladas, sin pista).
// VISTO EN ROJO: con `fraseVacia` de antes ninguna página pinta un `ui.Vacio`.
func TestLasPaginasVaciasLlevanGlifoYPista(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	p.fijadas.Fase, p.papelera.Fase, p.comp.fase = Vacia, Vacia, Vacia
	p.archivo.Cuadernos = nil
	tareas := func(estado string) fyne.CanvasObject {
		p.tareas = estadoTareas{fase: Vacia, estado: estado}
		return p.vistaTareas(tema.Claro)
	}
	casos := []struct {
		nombre       string
		o            fyne.CanvasObject
		frase, pista string
	}{
		{"fijadas", p.fijadas.Objeto(tema.Claro), "pinned.empty", "pinned.emptyHint"},
		{"archivo", p.archivo.Objeto(tema.Claro), "archive.empty", "archive.emptyHint"},
		{"papelera", p.papelera.Objeto(tema.Claro), "trash.empty", "trash.emptyHint"},
		{"tareas", tareas(api.TareaAbierta), "tasks.empty.open", "tasks.emptyHint"},
		{"tareas hechas", tareas(api.TareaHecha), "tasks.empty.done", ""},
		{"compartidas", p.vistaCompartidas(tema.Claro), "sharedWithMe.empty", ""},
	}
	for _, c := range casos {
		vs := vaciosDe(c.o)
		if len(vs) != 1 {
			t.Errorf("%s vacía pinta %d estados vacíos, quiero uno", c.nombre, len(vs))
			continue
		}
		e := vs[0]
		pista := ""
		if c.pista != "" {
			pista = p.tr.T(c.pista, nil)
		}
		if e.Glifo == nil || e.Titulo != p.tr.T(c.frase, nil) || e.Descripcion != pista {
			t.Errorf("%s vacía: glifo=%v, %q / %q; quiero glifo, %q / %q",
				c.nombre, e.Glifo != nil, e.Titulo, e.Descripcion, p.tr.T(c.frase, nil), pista)
		}
	}
}

// TestUnaPaginaQueNoCargaOfreceReintentar: si Fijadas, la Papelera, Tareas o «Compartido
// conmigo» no llegan, la página dice que no ha podido cargar en tono de error y ofrece
// «Reintentar», que vuelve a pedir esa misma lista sin salir y entrar.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. Guarda el botón y que pulsarlo
// repite la petición de la página.
// VISTO EN ROJO: sin el cambio el fallo es una frase sin botón y el bucle no encuentra
// ningún «Reintentar» en ninguna de las cuatro.
func TestUnaPaginaQueNoCargaOfreceReintentar(t *testing.T) {
	test.NewTempApp(t)
	p, falso := pantallaConServicio(t, nil)
	p.fijadas.Fase, p.papelera.Fase, p.comp.fase = Fallo, Fallo, Fallo
	p.tareas = estadoTareas{fase: Fallo, estado: api.TareaHecha}
	casos := []struct {
		nombre string
		o      func() fyne.CanvasObject
		ruta   string
	}{
		{"fijadas", func() fyne.CanvasObject { return p.fijadas.Objeto(tema.Claro) }, "GET /notes/pinned"},
		{"papelera", func() fyne.CanvasObject { return p.papelera.Objeto(tema.Claro) }, "GET /notes/trash"},
		{"tareas", func() fyne.CanvasObject { return p.vistaTareas(tema.Claro) }, "GET /tasks"},
		{"compartidas", func() fyne.CanvasObject { return p.vistaCompartidas(tema.Claro) }, "GET /shared/notes"},
	}
	for _, c := range casos {
		vs := vaciosDe(c.o())
		if len(vs) != 1 || vs[0].Tono != ui.VacioError {
			t.Errorf("%s sin cargar no pinta un estado vacío de error", c.nombre)
			continue
		}
		b, ok := vs[0].Accion.(*ui.Boton)
		if !ok || b.Texto != p.tr.T("common.retry", nil) {
			t.Errorf("%s sin cargar no ofrece «%s»", c.nombre, p.tr.T("common.retry", nil))
			continue
		}
		test.Tap(b)
		esperarRuta(t, falso, c.ruta)
		if !slices.Contains(falso.rutas(), c.ruta) {
			t.Errorf("«Reintentar» de %s no vuelve a pedir %s; llegaron %v", c.nombre, c.ruta, falso.rutas())
		}
	}
	if p.tareas.estado != api.TareaHecha {
		t.Errorf("«Reintentar» de Tareas cambia de pestaña: %q", p.tareas.estado)
	}
}
