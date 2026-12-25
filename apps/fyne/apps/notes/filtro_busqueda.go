// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LOS FILTROS DE LA BÚSQUEDA: sobre lo que ya ha llegado, sin volver a preguntar. Es
// `filtrarHits` de la web, con los mismos casos (`testdata/filtro_busqueda.json`).

// filtroBusqueda: vacío, o cero días, es «cualquiera».
type filtroBusqueda struct {
	Cuaderno string `json:"cuaderno"`
	Tipo     string `json:"tipo"`
	Dias     int    `json:"dias"`
}

func filtrarHits(hits []api.NoteHit, f filtroBusqueda, ahora time.Time) []api.NoteHit {
	desde := ahora.Add(-time.Duration(f.Dias) * 24 * time.Hour)
	return slices.DeleteFunc(slices.Clone(hits), func(h api.NoteHit) bool {
		return f.Cuaderno != "" && h.NotebookID != f.Cuaderno ||
			f.Tipo != "" && h.Kind != f.Tipo ||
			f.Dias > 0 && h.UpdatedAt.Before(desde)
	})
}

// rotulosTipo son los nombres de los tipos de nota, los de PanelBusqueda.tsx.
var rotulosTipo = map[string]string{
	"text": "note.newText", "todo": "note.newTodo", "image": "note.newImage", "file": "editor.file",
	"link": "note.newLink", "launcher": "note.newLink", "color": "note.newColor", "crossref": "note.fromNotes",
	"doc": "note.fromDocs", "drive": "note.fromDrive", "event": "note.fromCalendar", "room": "note.fromRooms",
}

// fechasFiltro son las opciones de «Última edición», con sus días.
var fechasFiltro = [...]struct {
	dias  int
	clave string
}{{0, "search.anyDate"}, {7, "search.last7"}, {30, "search.last30"}, {365, "search.last365"}}

func (b *Busqueda) filtrar(f filtroBusqueda) {
	b.filtro = f
	llamar0(b.AlRepintar)
}

// vaciar la deja como recién abierta: los filtros y lo escrito son de una visita.
func (b *Busqueda) vaciar(q string) {
	b.filtro, b.Consulta = filtroBusqueda{}, q
	b.Resultados, b.Buscada, b.Fase = nil, "", Vacia
	b.Campo().PonerTexto(q)
}

// opcionFiltro es una opción de un desplegable: el valor del filtro y cómo se llama.
type opcionFiltro struct{ valor, nombre string }

// filtros son los tres desplegables: cuaderno, tipo y fecha. Los dos primeros solo ofrecen lo
// que hay en los resultados.
func (b *Busqueda) filtros(v tema.Variante) fyne.CanvasObject {
	t := b.tr.T
	if b.nombres == nil {
		b.nombres = map[string]string{}
	}
	// Los puestos, los primeros, se ofrecen aunque ya no haya ninguno: si no, no se podrían quitar.
	n := len(b.Resultados)
	cuadernos, tipos := make([]string, 1+n), make([]string, 1+n)
	cuadernos[0], tipos[0] = b.filtro.Cuaderno, b.filtro.Tipo
	for i, h := range b.Resultados {
		b.nombres[h.NotebookID] = h.Notebook
		cuadernos[i+1], tipos[i+1] = h.NotebookID, h.Kind
	}
	opciones := func(ids []string, todos string, nombre func(string) string) []opcionFiltro {
		var out []opcionFiltro
		for _, id := range slices.Compact(slices.Sorted(slices.Values(ids))) {
			if n := nombre(id); id != "" && n != "" {
				out = append(out, opcionFiltro{id, n})
			}
		}
		slices.SortStableFunc(out, func(a, b opcionFiltro) int { return cmp.Compare(a.nombre, b.nombre) })
		return append([]opcionFiltro{{"", t(todos, nil)}}, out...)
	}
	campo := func(rotulo string, ops []opcionFiltro, puesto string, elegir func(string)) fyne.CanvasObject {
		nombres := make([]string, len(ops))
		for i, o := range ops {
			nombres[i] = o.nombre
		}
		s := ui.NuevoSelector(nombres, func(i int) { elegir(ops[i].valor) })
		s.Elegida = max(slices.IndexFunc(ops, func(o opcionFiltro) bool { return o.valor == puesto }), 0)
		s.Rotulo = t(rotulo, nil) + ": " + s.Valor()
		return grupoCampo(t(rotulo, nil), s, v)
	}
	poner := func(cambiar func(*filtroBusqueda)) {
		f := b.filtro
		cambiar(&f)
		b.filtrar(f)
	}
	deCuaderno := opciones(cuadernos, "search.anyNotebook", func(id string) string {
		return cmp.Or(b.nombres[id], t("notebook.untitled", nil))
	})
	deTipo := opciones(tipos, "search.anyKind", func(k string) string {
		if rotulosTipo[k] == "" {
			return ""
		}
		return t(rotulosTipo[k], nil)
	})
	fechas, puesta := make([]string, len(fechasFiltro)), 0
	for i, f := range fechasFiltro {
		fechas[i] = t(f.clave, nil)
		if f.dias == b.filtro.Dias {
			puesta = i
		}
	}
	fecha := ui.NuevoSelector(fechas, func(i int) { poner(func(f *filtroBusqueda) { f.Dias = fechasFiltro[i].dias }) })
	fecha.Elegida = puesta
	fecha.Rotulo = t("noteInfo.edited", nil) + ": " + fecha.Valor()
	columnas := 3
	if b.Ancho < ui.CorteSM {
		columnas = 2
	}
	return container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(2)},
		campo("noteInfo.notebook", deCuaderno, b.filtro.Cuaderno, func(s string) { poner(func(f *filtroBusqueda) { f.Cuaderno = s }) }),
		campo("search.kind", deTipo, b.filtro.Tipo, func(s string) { poner(func(f *filtroBusqueda) { f.Tipo = s }) }),
		grupoCampo(t("noteInfo.edited", nil), fecha, v))
}

// recientes son las últimas búsquedas que encontraron algo, para repetir una o quitarla.
func (b *Busqueda) recientes(v tema.Variante) fyne.CanvasObject {
	t := b.tr.T
	borrar := ui.NuevoBoton(t("search.clearRecent", nil), func() {
		llamar1(b.AlRecientes, []string{})
		b.enfocarReciente(0)
	}).Con(ui.Fantasma, ui.TallaSM)
	filas := make([]fyne.CanvasObject, 0, 1+len(b.Recientes))
	filas = append(filas, container.New(&filaElastica{hueco: tema.Espacio(2)},
		container.New(ui.Margen{Izq: tema.Espacio(2)}, lineaTok(t("search.recent", nil), tema.TextoXS, ui.Normal, "text-subtle", v)), borrar))
	for i, q := range b.Recientes {
		fila := NuevaOpcion(q, container.New(&filaElastica{hueco: tema.Espacio(2), elastico: 1},
			Icono(iconos.Reloj, GlifoLista, "text-subtle", v),
			ui.NuevoParrafo(q, tema.TextoBase, ui.Normal, "text", v).Recortado(1)), func() {
			b.Campo().PonerTexto(q)
			b.Consulta = q
			llamar1(b.AlBuscar, q)
			b.enfocar(b.Campo()) // la fila se va con la lista
		})
		fila.PX, fila.PY = tema.Espacio(2), tema.Espacio(1.5)
		aspa := enVozBaja(ui.NuevoBotonIcono(iconos.Cerrar, t("search.removeRecent", i18n.Vars{"query": q}), func() {
			llamar1(b.AlRecientes, slices.Delete(slices.Clone(b.Recientes), i, i+1))
			b.enfocarReciente(i)
		}))
		b.aspas = append(b.aspas, aspa)
		filas = append(filas, container.New(&filaElastica{hueco: tema.Espacio(1)}, filaDePagina(fila), aspa))
	}
	return container.New(ui.Columna{}, filas...)
}

// enfocarReciente lleva el foco al aspa que ocupa el sitio de la que se ha quitado o, si no
// queda ninguna, a la caja.
func (b *Busqueda) enfocarReciente(i int) {
	if n := len(b.aspas); n > 0 {
		b.enfocar(b.aspas[min(i, n-1)])
		return
	}
	b.enfocar(b.Campo())
}

func (b *Busqueda) enfocar(f fyne.Focusable) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(b.Campo()); c != nil {
		ui.Enfocar(c, f)
	}
}
