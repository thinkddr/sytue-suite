// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"maps"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Buscar» con una hoja: el panel del carril es el de `editor` y lo que busca son las
// celdas de la hoja ACTIVA —o de todas las que se ven, con «Buscar en todas las hojas»—, fila
// a fila y de izquierda a derecha, en el texto que se edita —el literal o la fórmula, lo que enseña
// la barra de fórmulas—. La web hace lo mismo con
// `sheets/search.ts`; antes buscaba solo en la celda enfocada.
//
// Lo que no se encuentra, aquí y en la web: lo que el autofiltro esconde y lo que la
// protección no deja seleccionar, porque no se podría llevar a la vista, y las
// fórmulas OCULTAS de una hoja protegida, porque buscar en su texto la delataría.
//
// Reemplazar escribe por el mismo camino que teclear (`Rejilla.Escribir`): respeta la
// solo lectura, lo bloqueado y las validaciones estrictas, y cada reemplazo es un paso
// de deshacer. «Reemplazar todo» es UN paso, y se salta —avisando una vez— lo que no se
// puede escribir.

// hallazgo es un trozo del texto de una celda que casa con la búsqueda, en runas.
type hallazgo struct {
	c, f, desde, hasta int
	hoja               int
}

// antes ordena como se recorre: hoja, fila, columna y posición en el texto.
func (h hallazgo) antes(o hallazgo) bool {
	if h.hoja != o.hoja {
		return h.hoja < o.hoja
	}
	if h.f != o.f {
		return h.f < o.f
	}
	if h.c != o.c {
		return h.c < o.c
	}
	return h.desde < o.desde
}

// busqueda es el [editor.Buscable] de una hoja.
type busqueda struct {
	lz        *Lienzo
	hallazgos []hallazgo
	activa    int
	// De qué libro y qué hoja salieron los hallazgos, y con qué consulta: si cualquiera
	// de las dos cosas ha cambiado desde entonces, se vuelve a buscar antes de mover la
	// selección o de escribir, o se escribiría en la celda equivocada.
	version        uint64
	hoja           int
	q              string
	mayus, palabra bool
	// libro es buscar en todas las hojas, y pintada, que el panel está abierto y hay que
	// resaltar también al cambiar de hoja.
	libro, pintada bool
}

var _ editor.BuscableEnElLibro = (*busqueda)(nil)

// panelesDe es el `Paneles` del contexto de Calcus: «Buscar» sobre la hoja; el panel se
// monta una vez, para que lo tecleado se conserve al cerrar y abrir.
func panelesDe(lz *Lienzo, t func(string, i18n.Vars) string) func(editor.Panel) fyne.CanvasObject {
	b := &busqueda{lz: lz}
	lz.busqueda = b
	var panel *editor.Buscador
	return func(p editor.Panel) fyne.CanvasObject {
		if p != editor.PanelBuscar {
			return nil
		}
		if panel == nil {
			panel = editor.NuevoBuscador(b, t)
		}
		return panel.Objeto()
	}
}

// Buscar recorre las celdas con algo de la hoja activa, o de todas las que se ven. Las hojas
// ocultas no: no se podría ir a lo encontrado, y su dueño no espera que asomen.
func (b *busqueda) Buscar(q string, mayus, palabra bool) int {
	l := b.lz.Libro
	b.hallazgos, b.activa = nil, 0
	b.version, b.hoja, b.q, b.mayus, b.palabra = l.version, l.Activa(), q, mayus, palabra
	hojas := []int{l.Activa()}
	if b.libro {
		hojas = l.HojasVisibles()
	}
	if q != "" {
		for _, i := range hojas {
			l.enHoja(i, func() { b.buscarEnLaActiva([]rune(q)) })
		}
	}
	b.resaltar()
	return len(b.hallazgos)
}

func (b *busqueda) buscarEnLaActiva(aguja []rune) {
	l := b.lz.Libro
	fila, col := dentroDe(l.FilasOcultas()), dentroDe(l.ColumnasOcultas())
	for _, k := range l.celdasEnOrden() {
		if fila(k.F) || col(k.C) || !l.Seleccionable(k.C, k.F) || l.FormulaOculta(k.C, k.F) {
			continue
		}
		for _, m := range editor.Casar([]rune(l.Edicion(k.C, k.F)), aguja, b.mayus, b.palabra) {
			if len(b.hallazgos) == editor.MaxCoincidencias {
				return
			}
			b.hallazgos = append(b.hallazgos, hallazgo{k.C, k.F, m[0], m[1], l.Activa()})
		}
	}
}

// PonerLibro busca en todas las hojas, y no solo en la activa.
func (b *busqueda) PonerLibro(todas bool) { b.libro = todas }

// Donde es el nombre de la hoja de la activa, si se busca en todas.
func (b *busqueda) Donde() string {
	hojas := b.lz.Libro.Hojas()
	if !b.libro || b.activa >= len(b.hallazgos) || b.hallazgos[b.activa].hoja >= len(hojas) {
		return ""
	}
	return hojas[b.hallazgos[b.activa].hoja]
}

// resaltar pasa a la rejilla las celdas con coincidencias de la hoja que se ve.
func (b *busqueda) resaltar() {
	b.pintada = true
	var rs map[Celda]bool
	for _, h := range b.hallazgos {
		if h.hoja != b.lz.Libro.Activa() {
			continue
		}
		if rs == nil {
			rs = map[Celda]bool{}
		}
		rs[Celda{C: h.c, F: h.f}] = true
	}
	if len(rs) == 0 && len(b.lz.Rejilla.resaltes) == 0 {
		return
	}
	b.lz.Rejilla.resaltes = rs
	b.lz.Rejilla.Refresh()
}

// alDia vuelve a buscar si el libro —o, buscando solo en una, la hoja— ha cambiado desde la
// última búsqueda. Devuelve false si lo ha hecho: lo que se iba a hacer apuntaba a otra cosa.
func (b *busqueda) alDia() bool {
	l := b.lz.Libro
	if b.version == l.version && (b.libro || b.hoja == l.Activa()) {
		return true
	}
	b.Buscar(b.q, b.mayus, b.palabra)
	return false
}

// IrACoincidencia selecciona la celda de la i-ésima y la lleva a la vista. La celda que
// estuviera abierta se guarda antes, como al pulsar fuera de ella en la web (`blur`).
func (b *busqueda) IrACoincidencia(i int) {
	b.lz.guardarEdicion()
	b.alDia()
	n := len(b.hallazgos)
	if n == 0 {
		return
	}
	b.activa = (i%n + n) % n
	h := b.hallazgos[b.activa]
	b.lz.CambiarHoja(h.hoja)
	b.lz.Rejilla.Seleccionar(h.c, h.f, false)
}

// Activa es la coincidencia que se está viendo.
func (b *busqueda) Activa() int { return b.activa }

// Coincidencias es cuántas hay.
func (b *busqueda) Coincidencias() int { return len(b.hallazgos) }

// Editable es la hoja que no es de solo lectura; lo bloqueado se mira celda a celda.
func (b *busqueda) Editable() bool { return !b.lz.Rejilla.SoloLectura }

// reemplazado es el texto de la celda con ese trozo cambiado.
func reemplazado(rs []rune, desde, hasta int, por string) []rune {
	out := append(slices.Clone(rs[:desde]), []rune(por)...)
	return append(out, rs[hasta:]...)
}

// Reemplazar cambia la activa y pasa a la siguiente: la primera que empieza detrás de lo
// recién escrito (lo nuevo no se vuelve a encontrar aunque contenga lo buscado). Si la
// celda no deja escribir, lo dice y pasa igual a la siguiente, para no quedarse parado.
func (b *busqueda) Reemplazar(por, q string, mayus, palabra bool) {
	rj := b.lz.Rejilla
	b.lz.guardarEdicion()
	if !b.Editable() || !b.alDia() || len(b.hallazgos) == 0 {
		return
	}
	h := b.hallazgos[b.activa]
	b.lz.CambiarHoja(h.hoja)
	rj.Seleccionar(h.c, h.f, false)
	sigue := hallazgo{h.c, h.f, h.hasta, 0, h.hoja}
	if rj.Escribir(string(reemplazado([]rune(b.lz.Libro.Edicion(h.c, h.f)), h.desde, h.hasta, por))) {
		sigue.desde = h.desde + len([]rune(por))
	}
	b.Buscar(q, mayus, palabra)
	for i, o := range b.hallazgos {
		if !o.antes(sigue) {
			b.IrACoincidencia(i)
			return
		}
	}
	b.IrACoincidencia(0)
}

// ReemplazarTodo las cambia todas en UN paso de deshacer. Lo bloqueado y lo que una
// validación estricta no admite se queda como estaba, y se avisa una vez de lo primero
// que se saltó.
func (b *busqueda) ReemplazarTodo(por, q string, mayus, palabra bool) {
	lz, rj := b.lz, b.lz.Rejilla
	lz.guardarEdicion()
	if !b.Editable() || !b.alDia() || len(b.hallazgos) == 0 {
		return
	}
	l := lz.Libro
	type sitio struct {
		hoja int
		k    Celda
	}
	nuevos := map[sitio][]rune{}
	var orden []sitio
	for _, h := range slices.Backward(b.hallazgos) { // de atrás adelante: las posiciones de delante siguen valiendo
		k := sitio{h.hoja, Celda{C: h.c, F: h.f}}
		rs, ok := nuevos[k]
		if !ok {
			l.enHoja(h.hoja, func() { rs = []rune(l.Edicion(h.c, h.f)) })
			orden = append(orden, k)
		}
		nuevos[k] = reemplazado(rs, h.desde, h.hasta, por)
	}
	slices.Reverse(orden)
	textos := map[int]map[Celda]formula.Entrada{}
	avisado := false
	escribir := func(hoja int, k Celda, e formula.Entrada) {
		switch {
		case conTexto(l.HTML(k.C, k.F), e.Raw) == l.HTML(k.C, k.F): // nada que escribir
		case !l.Editable(k.C, k.F):
			if !avisado && rj.AlProtegida != nil {
				rj.AlProtegida(k)
			}
			avisado = true
		default:
			if titulo, msg, no := l.rechazaConTitulo(k.C, k.F, e.Raw); no {
				if !avisado && rj.AlRechazar != nil {
					rj.AlRechazar(titulo, msg)
				}
				avisado = true
				return
			}
			if textos[hoja] == nil {
				textos[hoja] = map[Celda]formula.Entrada{}
			}
			textos[hoja][k] = e
		}
	}
	for _, s := range orden {
		l.enHoja(s.hoja, func() { escribir(s.hoja, s.k, l.interpretar(s.k.C, s.k.F, string(nuevos[s]))) })
	}
	if l.escribirEnHojas(textos) {
		if rj.AlEditar != nil {
			rj.AlEditar()
		}
		rj.Refresh()
	}
	b.Buscar(q, mayus, palabra)
}

// celdasEnOrden son las celdas con algo de la hoja activa, fila a fila.
func (l *Libro) celdasEnOrden() []Celda {
	ks := slices.Collect(maps.Keys(l.h().celdas))
	slices.SortFunc(ks, func(a, b Celda) int {
		if a.F != b.F {
			return a.F - b.F
		}
		return a.C - b.C
	})
	return ks
}

// EscribirVarias pone el texto crudo de varias celdas de la hoja activa, cada una con su
// formato, en UN paso de deshacer. Devuelve si cambió algo.
func (l *Libro) EscribirVarias(textos map[Celda]string) bool {
	entradas := make(map[Celda]formula.Entrada, len(textos))
	for k, t := range textos {
		entradas[k] = formula.Entrada{Raw: t}
	}
	return l.escribirEnHojas(map[int]map[Celda]formula.Entrada{l.f.activa: entradas})
}

// escribirEnHojas es EscribirVarias en varias hojas a la vez, también en UN paso.
func (l *Libro) escribirEnHojas(porHoja map[int]map[Celda]formula.Entrada) bool {
	anotado := false
	for hoja, entradas := range porHoja {
		for k, e := range entradas {
			var antes string
			l.enHoja(hoja, func() { antes = l.HTML(k.C, k.F) })
			html := conTexto(antes, e.Raw)
			if html == antes {
				continue
			}
			if !anotado {
				l.anotar()
				anotado = true
			}
			l.poner(hoja, k.C, k.F, html)
			if e.Formato != nil && html != "" {
				l.f.hojas[hoja].formatos[k] = FormatoNum(*e.Formato)
			}
		}
	}
	return anotado
}

var _ editor.ResaltesDeBusqueda = (*Lienzo)(nil)

// OcultarResaltes quita el amarillo de las celdas al cerrar el panel «Buscar».
func (lz *Lienzo) OcultarResaltes() {
	if lz.busqueda != nil {
		lz.busqueda.pintada = false
	}
	if lz.Rejilla.resaltes != nil {
		lz.Rejilla.resaltes = nil
		lz.Rejilla.Refresh()
	}
}

// MostrarResaltes lo vuelve a pintar al abrirlo, con la búsqueda al día.
func (lz *Lienzo) MostrarResaltes() {
	if b := lz.busqueda; b != nil && b.q != "" && b.alDia() {
		b.resaltar() // si no estaba al día, alDia ya ha buscado y pintado
	}
}
