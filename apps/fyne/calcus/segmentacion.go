// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # La segmentación de datos: `SheetSlicer` y `slicer.ts`
//
// Una tarjeta que filtra una COLUMNA del autofiltro de la hoja con sus valores únicos
// como botones: los elegidos se ven, los demás se ocultan. No tiene filtro propio: la
// selección se traduce al `excl` del autofiltro (`excludedFromSelection`), que es la
// única fuente de verdad, así que el desplegable del filtro y la tarjeta nunca se
// contradicen.
//
//	<section class="border-border bg-surface absolute z-10 w-44 overflow-hidden rounded-lg
//	                border shadow-[var(--shadow-md)]">
//	  cabecera h-7 (icono, campo, borrar filtro, quitar)
//	  <ul class="max-h-56 overflow-auto p-1"> botones px-1.5 py-0.5 text-xs
//	  <div class="border-t sytue-meta-dense px-2 py-1">{n} de {m}</div>

var (
	anchoSegmentacion = tema.Espacio(44)  // w-44
	altoMaxListaSeg   = tema.Espacio(56)  // max-h-56
	rellenoListaSeg   = tema.Espacio(1)   // p-1
	margenFilaSegX    = tema.Espacio(1.5) // px-1.5
	margenFilaSegY    = tema.Espacio(0.5) // py-0.5
	huecoFilaSeg      = tema.Espacio(1.5) // gap-1.5
	rellenoAvisoSegY  = tema.Espacio(3)   // py-3
)

// excluidosDeSeleccion es `excludedFromSelection`: los únicos que no están elegidos, en
// su orden.
func excluidosDeSeleccion(unicos []string, elegidos map[string]bool) []string {
	var out []string
	for _, v := range unicos {
		if !elegidos[v] {
			out = append(out, v)
		}
	}
	return out
}

// Segmentaciones son las de la hoja activa.
func (l *Libro) Segmentaciones() []Segmentacion { return l.h().segs }

// AnadirSegmentacion es `sliceradd`: reutiliza el autofiltro de la hoja (o lo crea
// sobre el rango) ensanchándolo si el campo cae fuera, y añade la tarjeta. false y
// `repetida` si ya hay una de esa columna. Con `unidad`, es una escala de tiempo.
func (l *Libro) AnadirSegmentacion(rango string, col int, unidad string) (ok, repetida bool) {
	r, valido := celdasDeRango(rango)
	if !valido || col < 0 || col >= MaxColumnas {
		return false, false
	}
	h := l.h()
	if slices.ContainsFunc(h.segs, func(s Segmentacion) bool { return s.repite("", col, unidad) }) {
		return false, true
	}
	af := h.filtro
	nuevo := &Autofiltro{Row: r[1], C1: min(r[0], col), C2: max(r[2], col)}
	if af != nil {
		nuevo.Row, nuevo.C1, nuevo.C2, nuevo.Excl, nuevo.Cond = af.Row, min(af.C1, col), max(af.C2, col), af.Excl, af.Cond
	}
	nuevo.C1, nuevo.C2 = clamp(nuevo.C1, MaxColumnas-1), clamp(nuevo.C2, MaxColumnas-1)
	n := len(h.segs)
	x, y := float64(96+(n%8)*24), float64(48+(n%8)*24)
	l.anotar()
	h = l.h()
	h.filtro = nuevo
	h.segs = append(slices0(h.segs), Segmentacion{ID: nuevoID(), Col: col, Dates: unidad, X: &x, Y: &y})
	l.version++
	return true, false
}

// repite dice si ya es la de esa columna: una lista y una escala de tiempo de la misma caben.
func (s Segmentacion) repite(dinamica string, col int, unidad string) bool {
	return s.Pivot == dinamica && s.Col == col && (s.Dates == "") == (unidad == "")
}

// MoverSegmentacion es `moveSlicer`.
func (l *Libro) MoverSegmentacion(id string, x, y float64) bool {
	return l.cambiarSegmentacion(id, func(s Segmentacion) (Segmentacion, bool) {
		s.X, s.Y = &x, &y
		return s, true
	})
}

// QuitarSegmentacion es `removeSlicer`. La de un campo que no está en su tabla dinámica
// se lleva su filtro oculto (nada más lo enseña), en el mismo paso de deshacer, y una escala
// de tiempo, su tramo. Si la
// tabla no se puede reescribir, la tarjeta se queda y `fallo` dice por qué: "protected"
// con la hoja protegida, o el error de EscribirDinamica.
func (l *Libro) QuitarSegmentacion(id string, t func(string, i18n.Vars) string) (quitada bool, fallo string) {
	i := slices.IndexFunc(l.h().segs, func(s Segmentacion) bool { return s.ID == id })
	if i < 0 {
		return false, ""
	}
	s := l.h().segs[i]
	d, hay := l.dinamicaDe(s.Pivot)
	sin, conFiltro := sinFiltroOculto(d, s.Col)
	if s.Dates != "" {
		_, conFiltro = tramoDeDinamica(d, s.Col)
		sin = conTramo(d, s.Col, nil)
	}
	if !hay || !conFiltro {
		return l.cambiarSegmentacion(id, func(s Segmentacion) (Segmentacion, bool) { return s, false }), ""
	}
	if l.Proteccion() != nil {
		return false, "protected"
	}
	if fallo := l.escribirDinamicas([]analisis.Dinamica{sin}, t); fallo != "" {
		return false, fallo
	}
	// En el paso de deshacer que acaba de anotar escribirDinamicas.
	h := l.h()
	h.segs = slices.Delete(slices0(h.segs), i, i+1)
	if len(h.segs) == 0 {
		h.segs = nil
	}
	l.version++
	return true, ""
}

func (l *Libro) cambiarSegmentacion(id string, f func(Segmentacion) (Segmentacion, bool)) bool {
	h := l.h()
	i := slices.IndexFunc(h.segs, func(s Segmentacion) bool { return s.ID == id })
	if i < 0 {
		return false
	}
	nuevo, sigue := f(h.segs[i])
	l.anotar()
	lista := slices0(h.segs)
	if sigue {
		lista[i] = nuevo
	} else {
		lista = append(lista[:i], lista[i+1:]...)
	}
	if len(lista) == 0 {
		lista = nil
	}
	l.h().segs = lista
	l.version++
	return true
}

// Segmentar es `applySlicerSelection`: la selección de la tarjeta pasa al `excl` del
// autofiltro en UN paso de deshacer.
func (l *Libro) Segmentar(col int, elegidos map[string]bool) bool {
	af := l.h().filtro
	if af == nil {
		return false
	}
	nuevo := af.conExcluidos(col, l.fueraDeSeleccion(col, elegidos))
	l.anotar()
	l.h().filtro = nuevo
	l.version++
	return true
}

// fueraDeSeleccion son los valores de la columna que la tarjeta deja sin elegir.
func (l *Libro) fueraDeSeleccion(col int, elegidos map[string]bool) []string {
	valores := l.ValoresFiltro(col)
	unicos := make([]string, 0, len(valores))
	for _, e := range valores {
		unicos = append(unicos, e.Valor)
	}
	return excluidosDeSeleccion(unicos, elegidos)
}

// ---- la de una tabla dinámica ----

// dinamicaDe es la tabla dinámica de la hoja activa con ese nombre.
func (l *Libro) dinamicaDe(nombre string) (analisis.Dinamica, bool) {
	return l.dinamicaEnHoja(nombre, "")
}

// dinamicaEnHoja es la de esa hoja («», la activa).
func (l *Libro) dinamicaEnHoja(nombre, hoja string) (analisis.Dinamica, bool) {
	if h := l.hojaDeDatos(hoja); h != nil && nombre != "" {
		for _, d := range h.dinamicas {
			if d.Name == nombre {
				return d, true
			}
		}
	}
	return analisis.Dinamica{}, false
}

// AnadirSegmentacionDinamica es `sliceradd` con `pivot`: una tarjeta para el campo
// `campo` del origen de esa tabla, esté o no en ella (como Excel). No toca el
// autofiltro. false y `repetida` si ya hay una de ese campo en esa tabla.
func (l *Libro) AnadirSegmentacionDinamica(nombre string, campo int, unidad string) (ok, repetida bool) {
	d, hay := l.dinamicaDe(nombre)
	rejilla, _, leido := l.origenDinamica(d)
	if !hay || !leido || len(rejilla) == 0 || campo < 0 || campo >= len(rejilla[0]) {
		return false, false
	}
	h := l.h()
	if slices.ContainsFunc(h.segs, func(s Segmentacion) bool { return s.repite(nombre, campo, unidad) }) {
		return false, true
	}
	n := len(h.segs)
	x, y := float64(96+(n%8)*24), float64(48+(n%8)*24)
	l.anotar()
	h = l.h()
	h.segs = append(slices0(h.segs), Segmentacion{ID: nuevoID(), Col: campo, Pivot: nombre, Dates: unidad, X: &x, Y: &y})
	l.version++
	return true, false
}

// campoDeDinamica es el origen de la tabla de una segmentación y el nombre de su campo; false si
// la tabla ya no está o ya no lo tiene.
func (l *Libro) campoDeDinamica(s Segmentacion, t func(string, i18n.Vars) string) (rejilla [][]formula.Value, campo string, ok bool) {
	campo = t("common.columnN", i18n.Vars{"n": s.Col + 1})
	d, hay := l.dinamicaDe(s.Pivot)
	rejilla, _, leido := l.origenDinamica(d)
	if !hay || !leido || len(rejilla) == 0 || s.Col >= len(rejilla[0]) {
		return nil, campo, false
	}
	if nombre, _ := textoConFormato(rejilla[0][s.Col], nil); nombre != "" {
		campo = nombre
	}
	return rejilla, campo, true
}

// campoDeFiltro es el nombre de una columna del autofiltro —su cabecera, o su letra— y si el
// autofiltro la cubre.
func (l *Libro) campoDeFiltro(col int) (string, bool) {
	campo := formula.NumToCol(col)
	af := l.Autofiltro()
	if af == nil {
		return campo, false
	}
	if v := l.textoFiltro(col, af.Row); v != "" {
		campo = v
	}
	return campo, col >= af.C1 && col <= af.C2
}

// estadoDinamica es `pivotSlicerView`: el nombre del campo (su encabezado en el
// origen), sus elementos —por su clave, con su rótulo y lo que la tabla oculta— y si
// sigue viva (la tabla está y el campo existe en su origen).
func (l *Libro) estadoDinamica(s Segmentacion, t func(string, i18n.Vars) string) (activa bool, campo string, entradas []EntradaFiltro) {
	rejilla, campo, activa := l.campoDeDinamica(s, t)
	if !activa {
		return false, campo, nil
	}
	d, _ := l.dinamicaDe(s.Pivot)
	_, formatoCampo, _ := l.origenDinamica(d)
	return true, campo, aspecto.EntradasDinamica(rejilla, d.DefDinamica, s.Col, rotulosConFormato(t, formatoCampo))
}

// SegmentarDinamica es `applyPivotSlicer`: el campo oculta lo que no está elegido y la
// tabla se vuelve a escribir, en UN paso de deshacer.
func (l *Libro) SegmentarDinamica(s Segmentacion, elegidos map[string]bool, t func(string, i18n.Vars) string) bool {
	d, hay := l.dinamicaDe(s.Pivot)
	activa, _, entradas := l.estadoDinamica(s, t)
	if !hay || !activa {
		return false
	}
	unicos := make([]string, len(entradas))
	for i, e := range entradas {
		unicos[i] = e.Valor
	}
	return l.escribirDinamicas([]analisis.Dinamica{conOcultos(d, s.Col, excluidosDeSeleccion(unicos, elegidos))}, t) == ""
}

// conOcultos es `pivotWithHidden`: el campo oculta `ocultos` (vacío = todo a la vista)
// en TODOS los sitios en que está con la agrupación que enseña la segmentación; si no está
// en la tabla, en su filtro oculto. No toca las listas de d: son las de la foto de deshacer.
func conOcultos(d analisis.Dinamica, campo int, ocultos []string) analisis.Dinamica {
	var h []string
	if len(ocultos) > 0 {
		h = slices.Clone(ocultos)
	}
	uso, enTabla := aspecto.CampoSegmentado(d.DefDinamica, campo), false
	base := uso.Base()
	poner := func(cs []analisis.CampoDinamica) []analisis.CampoDinamica {
		out := slices.Clone(cs)
		for i := range out {
			if out[i].Field != campo {
				continue
			}
			enTabla = true
			if base.Es(out[i]) && (out[i].Bin == nil) == (uso.Bin == nil) {
				out[i].Hidden = h
			}
		}
		return out
	}
	d.Rows, d.Cols, d.Filters = poner(d.Rows), poner(d.Cols), poner(d.Filters)
	resto := slices.DeleteFunc(slices.Clone(d.HiddenFilters), func(c analisis.CampoDinamica) bool { return c.Field == campo })
	if !enTabla && h != nil {
		resto = append(resto, analisis.CampoDinamica{Field: campo, Hidden: h})
	}
	d.HiddenFilters = nil
	if len(resto) > 0 {
		d.HiddenFilters = resto
	}
	return d
}

// sinFiltroOculto es `pivotWithoutHiddenFilter`: d sin el filtro oculto del campo;
// false si no tenía.
func sinFiltroOculto(d analisis.Dinamica, campo int) (analisis.Dinamica, bool) {
	resto := slices.DeleteFunc(slices.Clone(d.HiddenFilters), func(c analisis.CampoDinamica) bool { return c.Field == campo })
	if len(resto) == len(d.HiddenFilters) {
		return d, false
	}
	d.HiddenFilters = nil
	if len(resto) > 0 {
		d.HiddenFilters = resto
	}
	return d, true
}

// ---- la tarjeta ----

// TarjetaSegmentacion es la tarjeta de UNA segmentación de la hoja activa.
type TarjetaSegmentacion struct {
	widget.BaseWidget
	lz *Lienzo
	id string

	moviendo  bool
	corriendo bool // el dedo corre la lista
	cancelado bool
	regla     estadoRegla // la de una escala de tiempo (escala_tarjeta.go)
	desp      fyne.Delta
	desY      float32 // el desplazamiento de la lista
	// puntero es dónde está el ratón sobre la tarjeta, si está (`conPuntero`): la fila no
	// elegida que tiene debajo se enciende (`hover:bg-bg-subtle`). Se guarda el sitio y no
	// la fila porque al desplazar la lista cambia la que queda debajo, como en el navegador.
	puntero    fyne.Position
	conPuntero bool
	// filasLista es cuántas filas tiene la lista en el último Layout (ninguna si la
	// tarjeta está inerte): el puntero la consulta en cada movimiento, y `estado` recorre
	// la columna.
	filasLista int

	borrar, quitar *botonTarjeta
	// Los de una escala de tiempo: pasar de página y la unidad.
	antes, despues, unidad *botonTarjeta
}

var (
	_ fyne.Widget       = (*TarjetaSegmentacion)(nil)
	_ fyne.Draggable    = (*TarjetaSegmentacion)(nil)
	_ fyne.Tappable     = (*TarjetaSegmentacion)(nil)
	_ fyne.Scrollable   = (*TarjetaSegmentacion)(nil)
	_ desktop.Mouseable = (*TarjetaSegmentacion)(nil)
	_ desktop.Hoverable = (*TarjetaSegmentacion)(nil)
)

func nuevaTarjetaSegmentacion(lz *Lienzo, id string) *TarjetaSegmentacion {
	t := &TarjetaSegmentacion{lz: lz, id: id}
	t.borrar = nuevoBotonTarjeta(iconos.EdFiltroQuitar, lz.t("slicer.clear", nil), func() {
		s, ok := t.segmentacion()
		if !ok {
			return
		}
		if s.Dates != "" {
			t.filtrarFechas(s, nil)
			return
		}
		todos := map[string]bool{}
		_, _, entradas := t.estado()
		for _, e := range entradas {
			todos[e.Valor] = true
		}
		t.aplicar(s, todos)
	})
	t.quitar = nuevoBotonTarjeta(iconos.EdCerrar, lz.t("slicer.remove", nil), func() {
		lz.quitarSegmentacion(id)
	})
	// La cabecera es `text-text-muted`, y sus botones heredan esa tinta (la del gráfico
	// lleva la apagada, `MUTED`).
	t.borrar.tinta, t.quitar.tinta = colorPapel("text-muted"), colorPapel("text-muted")
	t.botonesDeEscala()
	t.ExtendBaseWidget(t)
	return t
}

func (t *TarjetaSegmentacion) segmentacion() (Segmentacion, bool) {
	for _, s := range t.lz.Libro.Segmentaciones() {
		if s.ID == t.id {
			return s, true
		}
	}
	return Segmentacion{}, false
}

// Posicion es `left`/`top`, con los 96 y 48 de siempre.
func (s Segmentacion) Posicion() (x, y float32) {
	x, y = 96, 48
	if s.X != nil {
		x = float32(*s.X)
	}
	if s.Y != nil {
		y = float32(*s.Y)
	}
	return x, y
}

// estado es lo que pinta la tarjeta: si hay autofiltro que cubra la columna, el nombre
// del campo (su cabecera, o su letra) y las entradas.
func (t *TarjetaSegmentacion) estado() (activa bool, campo string, entradas []EntradaFiltro) {
	s, _ := t.segmentacion()
	l := t.lz.Libro
	if s.Pivot != "" {
		return l.estadoDinamica(s, t.lz.t)
	}
	if campo, activa = l.campoDeFiltro(s.Col); !activa {
		return false, campo, nil
	}
	return true, campo, l.ValoresFiltro(s.Col)
}

// alternar es `toggle`: elige o deja de elegir un valor y reaplica.
func (t *TarjetaSegmentacion) alternar(valor string) {
	s, ok := t.segmentacion()
	if !ok {
		return
	}
	elegidos := map[string]bool{}
	_, _, entradas := t.estado()
	for _, e := range entradas {
		if !e.Oculto {
			elegidos[e.Valor] = true
		}
	}
	elegidos[valor] = !elegidos[valor]
	t.aplicar(s, elegidos)
}

// aplicar lleva la selección al autofiltro o, si es de una tabla dinámica, a la tabla.
func (t *TarjetaSegmentacion) aplicar(s Segmentacion, elegidos map[string]bool) {
	if s.Pivot != "" {
		t.lz.segmentarDinamica(s, elegidos)
		return
	}
	t.lz.segmentar(s.Col, elegidos)
}

// MouseDown apunta si va con Mayús, que en una escala de tiempo alarga el tramo.
func (t *TarjetaSegmentacion) MouseDown(e *desktop.MouseEvent) {
	t.regla.mayus = e != nil && e.Modifier&fyne.KeyModifierShift != 0
}

// MouseUp no hace nada: pulsar y arrastrar tienen los suyos.
func (t *TarjetaSegmentacion) MouseUp(*desktop.MouseEvent) {}

// MouseIn, MouseMoved y MouseOut siguen el puntero para encender la fila de debajo.
func (t *TarjetaSegmentacion) MouseIn(e *desktop.MouseEvent) { t.seguirPuntero(e.Position, true) }

// MouseMoved sigue el puntero de fila en fila.
func (t *TarjetaSegmentacion) MouseMoved(e *desktop.MouseEvent) { t.seguirPuntero(e.Position, true) }

// MouseOut apaga la fila que estuviera encendida.
func (t *TarjetaSegmentacion) MouseOut() { t.seguirPuntero(fyne.Position{}, false) }

// seguirPuntero guarda dónde está el ratón y repinta solo si cambia la fila de debajo.
func (t *TarjetaSegmentacion) seguirPuntero(p fyne.Position, dentro bool) {
	antes, periodo := t.filaEncima(t.filasLista), t.periodoEncima()
	t.puntero, t.conPuntero = p, dentro
	if t.filaEncima(t.filasLista) != antes || t.periodoEncima() != periodo {
		t.Refresh()
	}
}

// filaEncima es la fila que tiene el puntero debajo, o −1.
func (t *TarjetaSegmentacion) filaEncima(n int) int {
	if !t.conPuntero {
		return -1
	}
	return t.filaEn(t.puntero, n)
}

// filaEn es la fila de la lista (de `n`) que hay en `p`, en coordenadas de la tarjeta, o
// −1: es el botón entero, y fuera de él —el `p-1` de los lados, la cabecera, el pie— no
// hay ninguna; tampoco en lo que la lista recorta al desplazarse (`overflow-auto`).
func (t *TarjetaSegmentacion) filaEn(p fyne.Position, n int) int {
	z := t.lz.Rejilla.z()
	cuerpo := (tema.Borde + altoCabeceraTarjeta) * z
	lista := min(float32(n)*altoFilaSeg()+2*rellenoListaSeg, altoMaxListaSeg) * z
	x := (tema.Borde + rellenoListaSeg) * z
	if p.Y < cuerpo || p.Y >= cuerpo+lista || p.X < x || p.X >= t.Size().Width-x {
		return -1
	}
	d := p.Y - cuerpo - rellenoListaSeg*z + t.desY
	if d < 0 {
		return -1
	}
	if i := int(d / (altoFilaSeg() * z)); i < n {
		return i
	}
	return -1
}

// Tapped alterna el valor de la fila pulsada.
func (t *TarjetaSegmentacion) Tapped(e *fyne.PointEvent) {
	if t.esEscala() {
		t.pulsarRegla(e.Position)
		return
	}
	activa, _, entradas := t.estado()
	if !activa {
		return
	}
	if i := t.filaEn(e.Position, len(entradas)); i >= 0 {
		t.alternar(entradas[i].Valor)
	}
}

// Scrolled desplaza la lista (`overflow-auto`).
func (t *TarjetaSegmentacion) Scrolled(e *fyne.ScrollEvent) {
	if t.esEscala() {
		t.lz.Rejilla.Scrolled(e) // no tiene nada que desplazar: se mueve la hoja, como en la web
		return
	}
	_, _, entradas := t.estado()
	z := t.lz.Rejilla.z()
	total := float32(len(entradas))*altoFilaSeg()*z - (altoMaxListaSeg-2*rellenoListaSeg)*z
	t.desY = clampF(t.desY-e.Scrolled.DY, 0, max(total, 0))
	t.Refresh()
}

// Dragged mueve la tarjeta desde su cabecera; con el dedo, en la lista la desplaza.
func (t *TarjetaSegmentacion) Dragged(e *fyne.DragEvent) {
	if t.cancelado {
		return
	}
	z := t.lz.Rejilla.z()
	if !t.moviendo && t.arrastrarRegla(e) {
		return
	}
	if !t.moviendo {
		if t.corriendo || e.Position.Y-e.Dragged.DY >= (tema.Borde+altoCabeceraTarjeta)*z {
			// El dedo no tiene rueda: sin esto, los valores que no caben no se alcanzaban.
			if t.corriendo = ui.EsTactil() && !t.esEscala(); t.corriendo {
				t.Scrolled(&fyne.ScrollEvent{Scrolled: e.Dragged})
			}
			return
		}
		t.moviendo, t.desp = true, fyne.Delta{}
	}
	t.desp.DX += e.Dragged.DX / z
	t.desp.DY += e.Dragged.DY / z
	t.lz.Rejilla.Refresh()
}

func (t *TarjetaSegmentacion) DragEnd() {
	t.corriendo = false
	if t.cancelado {
		t.cancelado = false
		return
	}
	t.soltarRegla()
	if !t.moviendo {
		return
	}
	t.moviendo = false
	s, ok := t.segmentacion()
	if ok && (t.desp.DX != 0 || t.desp.DY != 0) {
		x, y := s.Posicion()
		t.lz.moverObjeto(t.id, redondearJS(float64(x+t.desp.DX)), redondearJS(float64(y+t.desp.DY)))
	}
	t.desp = fyne.Delta{}
	t.lz.Rejilla.Refresh()
}

// CancelarArrastre descarta el desplazamiento provisional sin mover la segmentación.
func (t *TarjetaSegmentacion) CancelarArrastre() {
	if !t.moviendo && t.regla.gesto == nil {
		return
	}
	t.moviendo, t.cancelado, t.desp, t.regla.gesto = false, true, fyne.Delta{}, nil
	t.lz.Rejilla.Refresh()
}

func altoFilaSeg() float32 { return tema.TextoXS.Linea + 2*margenFilaSegY }

// medida es el tamaño a zoom 1.
func (t *TarjetaSegmentacion) medida() fyne.Size {
	if t.esEscala() {
		return t.medidaEscala()
	}
	activa, _, entradas := t.estado()
	alto := 2*tema.Borde + altoCabeceraTarjeta
	if !activa || len(entradas) == 0 {
		alto += 2*rellenoAvisoSegY + tema.Texto2XS.Linea
	} else {
		alto += min(float32(len(entradas))*altoFilaSeg()+2*rellenoListaSeg, altoMaxListaSeg)
		alto += tema.Borde + 2*rellenoLeyendaY + tema.Texto2XS.Linea
	}
	return fyne.NewSize(anchoSegmentacion, alto)
}

// CreateRenderer monta la tarjeta. Es `.sytue-papel`, como la del gráfico: fondo, líneas,
// tintas y selección son los del papel en los dos temas (ver `rolesPapel`).
func (t *TarjetaSegmentacion) CreateRenderer() fyne.WidgetRenderer {
	icono := iconos.EdSegmentacion
	if t.esEscala() {
		icono = iconos.EdEscalaTiempo
	}
	return &tarjetaSegRenderer{
		t: t, sombra: ui.NuevaSombra(tema.SombraMD, tema.RadioLG),
		caja:     ui.NuevaCaja(colorPapel("surface"), colorPapel("border"), tema.RadioLG),
		lineaCab: canvas.NewRectangle(colorPapel("border")), lineaPie: canvas.NewRectangle(colorPapel("border")),
		icono: iconos.TrazoEdConTinta(icono, iconoSM, colorPapel("text-muted")),
		campo: ui.Texto("", tema.TextoXS, ui.Medio, colorPapel("text")),
		aviso: ui.Texto("", tema.Texto2XS, ui.Normal, colorPapel("text-subtle")),
		pie:   ui.Texto("", tema.Texto2XS, ui.Normal, colorPapel("text-subtle")),
	}
}

type tarjetaSegRenderer struct {
	t                  *TarjetaSegmentacion
	sombra             *ui.Sombra
	caja               *ui.Caja
	lineaCab, lineaPie *canvas.Rectangle
	icono              *iconos.Dibujo
	campo, aviso, pie  *canvas.Text
	fondos             []*canvas.Rectangle
	textos             []*canvas.Text
	tics               []*iconos.Dibujo
	regla              dibujoRegla
	objetos            []fyne.CanvasObject
}

func (r *tarjetaSegRenderer) Destroy()                     {}
func (r *tarjetaSegRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *tarjetaSegRenderer) MinSize() fyne.Size {
	z := r.t.lz.Rejilla.z()
	m := r.t.medida()
	return fyne.NewSize(m.Width*z, m.Height*z)
}

func (r *tarjetaSegRenderer) Refresh() {
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}

func (r *tarjetaSegRenderer) Layout(tam fyne.Size) {
	if r.t.esEscala() {
		r.objetos = r.escala(tam)
		return
	}
	r.objetos = r.lista(tam)
}

// cabecera coloca la caja, el icono, el nombre del campo y los dos botones, que son iguales en
// la lista y en la escala de tiempo.
func (r *tarjetaSegRenderer) cabecera(tam fyne.Size, campo string, filtrado bool) []fyne.CanvasObject {
	t := r.t
	z := t.lz.Rejilla.z()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b := tema.Borde * z
	r.sombra.Ajustar(fyne.NewPos(0, 0), tam, v)
	r.caja.Redimensionar(tam)
	cab := altoCabeceraTarjeta * z
	caja(r.lineaCab, colorPapel("border"), b, cab, tam.Width-2*b, b)
	x := b + margenTarjeta*z
	r.icono.Colocar(x, b+(cab-b-iconoSM*z)/2, iconoSM*z)
	x += (iconoSM + huecoCabecera) * z
	lado := ladoBotonTarjeta * z
	der := tam.Width - b - margenTarjeta*z
	t.borrar.Inerte = !filtrado
	for _, bt := range []*botonTarjeta{t.quitar, t.borrar} {
		der -= lado
		bt.Move(fyne.NewPos(der, b+(cab-b-lado)/2))
		bt.Resize(fyne.NewSize(lado, lado))
		bt.Refresh()
		der -= huecoCabecera * z
	}
	esc := aZoom(tema.TextoXS, z)
	r.campo.TextSize = esc.Tam
	ui.Truncar(r.campo, campo, esc, ui.Medio, max(der-x, 0))
	ui.ColocarTexto(r.campo, esc, x, b+(cab-b-esc.Linea)/2)

	o := []fyne.CanvasObject{r.sombra.Objeto()}
	o = append(o, r.caja.Objetos()...)
	return append(o, r.lineaCab, r.icono.Objeto(), r.campo, t.borrar, t.quitar)
}

// aZoom es un escalón de texto al zoom de la hoja.
func aZoom(e tema.Escalon, z float32) tema.Escalon {
	return tema.Escalon{Tam: e.Tam * z, Linea: e.Linea * z}
}

// sinCuerpo es el aviso de una tarjeta que no tiene qué enseñar: `vacia` si lo que filtra sigue
// en la hoja, y si no, que ya no está.
func (r *tarjetaSegRenderer) sinCuerpo(activa bool, vacia string, tam fyne.Size) fyne.CanvasObject {
	t := r.t
	z := t.lz.Rejilla.z()
	b := tema.Borde * z
	if s, _ := t.segmentacion(); !activa && s.Pivot != "" {
		vacia = "slicer.pivotInactive"
	} else if !activa {
		vacia = "slicer.inactive"
	}
	esc := aZoom(tema.Texto2XS, z)
	r.aviso.TextSize = esc.Tam
	ui.Truncar(r.aviso, t.lz.t(vacia, nil), esc, ui.Normal, tam.Width-2*b-2*margenTarjeta*z)
	ui.ColocarTexto(r.aviso, esc, b+margenTarjeta*z, b+(altoCabeceraTarjeta+rellenoAvisoSegY)*z)
	return r.aviso
}

// lista es la tarjeta de los valores.
func (r *tarjetaSegRenderer) lista(tam fyne.Size) []fyne.CanvasObject {
	t := r.t
	z := t.lz.Rejilla.z()
	b := tema.Borde * z
	activa, campo, entradas := t.estado()
	t.filasLista = 0
	if activa {
		t.filasLista = len(entradas)
	}
	o := r.cabecera(tam, campo, slices.ContainsFunc(entradas, func(e EntradaFiltro) bool { return e.Oculto }))
	if !activa || len(entradas) == 0 {
		return append(o, r.sinCuerpo(activa, "slicer.noValues", tam))
	}
	cuerpo := b + altoCabeceraTarjeta*z
	o = append(o, r.filas(entradas, t.filaEncima(t.filasLista), cuerpo, tam, z)...)
	lista := min(float32(len(entradas))*altoFilaSeg()+2*rellenoListaSeg, altoMaxListaSeg) * z
	pie := cuerpo + lista
	caja(r.lineaPie, colorPapel("border"), b, pie, tam.Width-2*b, b)
	elegidos := 0
	for _, e := range entradas {
		if !e.Oculto {
			elegidos++
		}
	}
	r.pie.TextSize = tema.Texto2XS.Tam * z
	r.pie.Text = t.lz.t("slicer.count", i18n.Vars{"selected": elegidos, "total": len(entradas)})
	ui.ColocarTexto(r.pie, aZoom(tema.Texto2XS, z), b+margenTarjeta*z, pie+b+rellenoLeyendaY*z)
	return append(o, r.lineaPie, r.pie)
}

// filas pinta los botones de la lista que caben: `bg-selected text-text` los elegidos
// con su tic, `text-text-subtle` los ocultos, y con el puntero encima (`encima`) estos
// llevan el `bg-subtle` del papel; los elegidos no cambian.
func (r *tarjetaSegRenderer) filas(entradas []EntradaFiltro, encima int, arriba float32, tam fyne.Size, z float32) []fyne.CanvasObject {
	t := r.t
	b := tema.Borde * z
	alto := altoFilaSeg() * z
	tope := arriba + min(float32(len(entradas))*altoFilaSeg()+2*rellenoListaSeg, altoMaxListaSeg)*z - rellenoListaSeg*z
	y0 := arriba + rellenoListaSeg*z - t.desY
	var out []fyne.CanvasObject
	n := 0
	for i, e := range entradas {
		y := y0 + float32(i)*alto
		if y+alto <= arriba+rellenoListaSeg*z || y >= tope {
			continue
		}
		for len(r.fondos) <= n {
			f := canvas.NewRectangle(color.NRGBA{})
			f.CornerRadius = tema.RadioSM
			r.fondos = append(r.fondos, f)
			r.textos = append(r.textos, ui.Texto("", tema.TextoXS, ui.Normal, color.NRGBA{}))
			r.tics = append(r.tics, iconos.TrazoEdConTinta(iconos.EdTic, iconoSM, colorPapel("text")))
		}
		f, tx, tic := r.fondos[n], r.textos[n], r.tics[n]
		n++
		x := b + rellenoListaSeg*z
		w := tam.Width - 2*x
		switch {
		case e.Oculto && i == encima:
			caja(f, colorPapel("bg-subtle"), x, y, w, alto) // `hover:bg-bg-subtle`
			tx.Color = colorPapel("text-subtle")
		case e.Oculto:
			f.Hide()
			tx.Color = colorPapel("text-subtle")
		default:
			caja(f, colorPapel("selected"), x, y, w, alto)
			tx.Color = colorPapel("text")
		}
		rotulo := e.Rotulo
		if rotulo == "" {
			rotulo = e.Valor
		}
		if rotulo == "" {
			rotulo = t.lz.t("slicer.blanks", nil)
		}
		esc := tema.Escalon{Tam: tema.TextoXS.Tam * z, Linea: tema.TextoXS.Linea * z}
		tx.TextSize = esc.Tam
		cabe := w - 2*margenFilaSegX*z
		if !e.Oculto {
			cabe -= (iconoSM + huecoFilaSeg) * z
			tic.Colocar(x+w-margenFilaSegX*z-iconoSM*z, y+(alto-iconoSM*z)/2, iconoSM*z)
			tic.Ver(true)
			out = append(out, tic.Objeto())
		} else {
			tic.Ver(false)
		}
		ui.Truncar(tx, rotulo, esc, ui.Normal, max(cabe, 0))
		ui.ColocarTexto(tx, esc, x+margenFilaSegX*z, y+margenFilaSegY*z)
		out = append(out, f, tx)
	}
	return out
}

// ---- el lienzo ----

// segmentar aplica la selección de una tarjeta, con el permiso del autofiltro si la hoja
// está protegida (como `filterset`).
func (c *Lienzo) segmentar(col int, elegidos map[string]bool) {
	// Con una vista de filtro activa la tarjeta mueve LA VISTA, que solo la ve esta persona:
	// ni el papel ni la protección tienen nada que decir.
	if c.Libro.VistaActiva() != nil {
		fuera := c.Libro.fueraDeSeleccion(col, elegidos)
		c.Libro.editarVista(col, func(af *Autofiltro) *Autofiltro { return af.conExcluidos(col, fuera) })
		c.trasVista()
		return
	}
	if c.Rejilla.SoloLectura {
		return
	}
	if p := c.Libro.Proteccion(); p != nil && !p.AutoFilter {
		c.avisarProtegida(c.Rejilla.sel)
		return
	}
	if c.Libro.Segmentar(col, elegidos) {
		c.trasCambio()
	}
}

// segmentarDinamica aplica la selección de la tarjeta de una tabla dinámica.
func (c *Lienzo) segmentarDinamica(s Segmentacion, elegidos map[string]bool) {
	c.cambiarDinamica(func() bool { return c.Libro.SegmentarDinamica(s, elegidos, c.t) })
}

// cambiarDinamica es reescribir celdas, así que con la hoja protegida queda vetado como
// `pivot`.
func (c *Lienzo) cambiarDinamica(cambiar func() bool) {
	if c.Rejilla.SoloLectura {
		return
	}
	if c.Libro.Proteccion() != nil {
		c.avisarProtegida(c.Rejilla.sel)
		return
	}
	if cambiar() {
		c.trasCambio()
	}
}

// quitarSegmentacion quita la tarjeta o dice por qué no: la de un campo de fuera de su
// tabla dinámica reescribe la tabla, y la hoja protegida no lo deja.
func (c *Lienzo) quitarSegmentacion(id string) {
	if c.objetosCerrados() {
		return
	}
	quitada, fallo := c.Libro.QuitarSegmentacion(id, c.t)
	switch {
	case quitada:
		c.trasCambio()
	case fallo == "protected":
		c.avisar2(ui.AvisoInfo, "sheet.msg.protectedSheet", "sheet.msg.slicerPivotProtected")
	case fallo != "":
		c.avisarFalloDinamica(fallo)
	}
}

// anadirSegmentacion es el comando `sliceradd`.
func (c *Lienzo) anadirSegmentacion(valor string) bool {
	var req struct {
		Range string `json:"range"`
		Col   any    `json:"col"`
		Pivot string `json:"pivot"`
		Dates string `json:"dates"` // con unidad, una escala de tiempo
	}
	if json.Unmarshal([]byte(valor), &req) != nil {
		return false
	}
	col, ok := numeroEntero(req.Col)
	if !ok || req.Dates != "" && porPagina[req.Dates] == 0 {
		return false
	}
	if req.Pivot != "" {
		hecho, repetida := c.Libro.AnadirSegmentacionDinamica(req.Pivot, col, req.Dates)
		if repetida && c.AlAviso != nil {
			c.AlAviso(ui.AvisoInfo, c.t("sheet.msg.slicerExists", nil), "")
		}
		return hecho
	}
	hecho, repetida := c.Libro.AnadirSegmentacion(req.Range, col, req.Dates)
	if repetida && c.AlAviso != nil {
		c.AlAviso(ui.AvisoInfo, c.t("sheet.msg.slicerExists", nil), c.t("sheet.msg.slicerExists.detail", i18n.Vars{"col": formula.NumToCol(col)}))
	}
	return hecho
}
