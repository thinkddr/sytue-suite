// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Las tablas con formato
//
// Cómo se ven está en office/aspecto, que también las lleva al papel; aquí, lo que las cambia
// y el marco que se pinta encima.

// crecerPorEdicion es `expandRangeForEdit`: el rectángulo nuevo si escribir en (c, f)
// amplía la tabla por su borde derecho o por debajo (esto último solo sin fila de
// totales).
func crecerPorEdicion(ct tablaCompilada, c, f, maxC, maxF int) (formula.Rect, bool) {
	r := ct.Rect
	if c == r.C2+1 && c <= maxC && f >= r.R1 && f <= r.R2 {
		return formula.Rect{C1: r.C1, R1: r.R1, C2: c, R2: r.R2}, true
	}
	if !ct.Tot && f == r.R2+1 && f <= maxF && c >= r.C1 && c <= r.C2 {
		return formula.Rect{C1: r.C1, R1: r.R1, C2: r.C2, R2: f}, true
	}
	return formula.Rect{}, false
}

// ---- nombres ----

// nombreTablaLibre es `uniqueTableName`: «Tabla1», «Tabla2»… sin distinguir mayúsculas.
func nombreTablaLibre(existentes []string) string {
	usados := map[string]bool{}
	for _, n := range existentes {
		usados[strings.ToLower(n)] = true
	}
	for i := 1; ; i++ {
		n := "Tabla" + strconv.Itoa(i)
		if !usados[strings.ToLower(n)] {
			return n
		}
	}
}

// nombresCabecera es `uniqueHeaderNames`, compartido con el servicio.
var nombresCabecera = formula.NombresCabecera

// ---- referencias estructuradas ----

// tablaResoluble es `ResolvableTable`: vive en el motor porque las descargas del servicio
// resuelven `Tabla[Columna]` igual que el lienzo.
type tablaResoluble = formula.TablaResoluble

// tablasResolubles es `collectResolvableTables`. `cabecera` da el texto crudo de una
// celda de cualquier hoja.
func tablasResolubles(hojas []hojaLibro, cabecera func(hoja, c, f int) string) []tablaResoluble {
	var out []tablaResoluble
	for i, h := range hojas {
		for _, t := range h.tablas {
			tr, ok := formula.NuevaTablaResoluble(t.Name, h.nombre, t.Range, t.Headers == nil || *t.Headers, t.TotalsRow,
				func(c, f int) string { return cabecera(i, c, f) })
			if ok {
				out = append(out, tr)
			}
		}
	}
	return out
}

// resolverEstructurada es `resolveStructuredRef`.
var resolverEstructurada = formula.ResolverEstructurada

// ---- en el libro ----

// enCabeceraDeTabla dice si (c, f) es una celda de cabecera de alguna de esas tablas.
func enCabeceraDeTabla(lista []TablaFmt, c, f int) bool {
	for _, ct := range compilarTablas(lista) {
		if ct.Cab && f == ct.Rect.R1 && c >= ct.Rect.C1 && c <= ct.Rect.C2 {
			return true
		}
	}
	return false
}

// Tablas son las tablas con formato de la hoja activa.
func (l *Libro) Tablas() []TablaFmt { return l.h().tablas }

// tablasActivas son las de la hoja activa ya compiladas.
//
// ponytail: se compilan en cada llamada (un regexp por tabla). Son pocas y el pintado
// las pide una vez por pasada, no por celda; si una hoja llevara cientos, se guardan con
// la versión como `decorado`.
func (l *Libro) tablasActivas() []tablaCompilada { return compilarTablas(l.h().tablas) }

// TablaEn es `anchorIdx`: la ÚLTIMA tabla de la hoja activa que cubre la celda, con su
// índice; -1 si ninguna.
func (l *Libro) TablaEn(c, f int) (TablaFmt, int) {
	idx := -1
	for i, t := range l.h().tablas {
		if r, ok := formula.ParseRangeRef(t.Range); ok && c >= r.C1 && c <= r.C2 && f >= r.R1 && f <= r.R2 {
			idx = i
		}
	}
	if idx < 0 {
		return TablaFmt{}, -1
	}
	return l.h().tablas[idx], idx
}

// resolverTabla es el `resolveTable` del motor: las tablas del libro, rehechas solo
// cuando algo ha cambiado.
func (l *Libro) resolverTabla(q formula.TableQuery, aqui formula.Here) (*formula.RefRange, formula.Error) {
	return resolverEstructurada(l.tablasResolubles(), q, aqui)
}

func (l *Libro) tablasResolubles() []tablaResoluble {
	if l.resolubles.lista == nil || l.resolubles.version != l.version {
		l.resolubles.version = l.version
		l.resolubles.lista = tablasResolubles(l.f.hojas, func(hoja, c, f int) string {
			return textoLiteral(l.f.hojas[hoja].celdas[Celda{C: c, F: f}])
		})
		if l.resolubles.lista == nil {
			l.resolubles.lista = []tablaResoluble{}
		}
	}
	return l.resolubles.lista
}

// ResolverParaResaltar es el `resolveStructuredRect` del lienzo: resuelve una
// estructurada desde la celda ancla para enseñarla en la rejilla.
func (l *Libro) ResolverParaResaltar(ancla Celda) formula.ResolutorEstructurada {
	return l.tablasDesde(l.f.activa, ancla)
}

// tablasDesde resuelve las estructuradas de una fórmula que está en `aqui` de la hoja i.
func (l *Libro) tablasDesde(i int, aqui Celda) formula.ResolutorEstructurada {
	if len(l.tablasResolubles()) == 0 {
		return nil
	}
	hoja := l.f.hojas[i].nombre
	return func(q formula.TableQuery) (string, formula.Rect, bool) {
		rr, err := resolverEstructurada(l.tablasResolubles(), q, formula.Here{Sheet: hoja, Col: aqui.C, Row: aqui.F})
		if err != "" || rr == nil {
			return "", formula.Rect{}, false
		}
		return rr.Sheet, formula.Rect{C1: rr.C1, R1: rr.R1, C2: rr.C2, R2: rr.R2}, true
	}
}

// ColumnasDeTabla son los nombres de columna de la tabla que nombra un corchete (la
// implícita: la que contiene la celda ancla). Es `columnsForBracket`.
func (l *Libro) ColumnasDeTabla(tabla string, ancla Celda) []string {
	for _, t := range l.tablasResolubles() {
		if tabla == "" {
			if t.Hoja == l.Hoja() && ancla.C >= t.Rect.C1 && ancla.C <= t.Rect.C2 && ancla.F >= t.Rect.R1 && ancla.F <= t.Rect.R2 {
				return t.Columnas
			}
			continue
		}
		if strings.EqualFold(t.Nombre, tabla) {
			return t.Columnas
		}
	}
	return nil
}

// NombresDeTabla son los nombres de todas las tablas del libro, en orden.
func (l *Libro) NombresDeTabla() []string {
	var out []string
	for _, h := range l.f.hojas {
		for _, t := range h.tablas {
			out = append(out, t.Name)
		}
	}
	return out
}

// cambiarTablas pone otra lista de tablas en la hoja activa y rehace el motor: las
// estructuradas dependen de los rangos.
func (l *Libro) cambiarTablas(lista []TablaFmt) {
	if len(lista) == 0 {
		lista = nil
	}
	l.h().tablas = lista
	l.rehacerMotor()
}

// crecerTablas es `grownTables`: las tablas con el rango extendido si (c, f) cae en su
// borde derecho o inferior; nil si ninguna crece.
func crecerTablas(lista []TablaFmt, c, f int) []TablaFmt {
	var out []TablaFmt
	for i, t := range lista {
		ct, ok := aspecto.CompilarTabla(t)
		if !ok {
			continue
		}
		r, crece := crecerPorEdicion(ct, c, f, MaxColumnas-1, MaxFilas-1)
		if !crece {
			continue
		}
		if out == nil {
			out = slices.Clone(lista)
		}
		out[i].Range = Ref(r.C1, r.R1) + ":" + Ref(r.C2, r.R2)
	}
	return out
}

// CrearTabla es el comando `tableadd`: una tabla sobre el rango, con nombres de columna
// únicos en la cabecera y el autofiltro puesto en ella (los botones de filtro y orden).
// Devuelve la tabla creada.
func (l *Libro) CrearTabla(rango string, cabeceras bool, estilo string) (TablaFmt, bool) {
	r, ok := formula.ParseRangeRef(rango)
	if !ok || r.C1 >= MaxColumnas || r.R1 >= MaxFilas {
		return TablaFmt{}, false // ancla fuera de la rejilla: no se crea una tabla fantasma
	}
	c2, f2 := min(r.C2, MaxColumnas-1), min(r.R2, MaxFilas-1)
	t := TablaFmt{Name: l.tablaLibre(), Range: Ref(r.C1, r.R1) + ":" + Ref(c2, f2)}
	if estilo != "" {
		t.Style = estiloTablaDe(estilo).ID
	}
	if !cabeceras {
		no := false
		t.Headers = &no
	}
	l.anotar()
	h := l.h()
	if cabeceras {
		crudos := make([]string, c2-r.C1+1)
		for i := range crudos {
			crudos[i] = textoLiteral(h.celdas[Celda{C: r.C1 + i, F: r.R1}])
		}
		for i, n := range nombresCabecera(crudos) {
			k := Celda{C: r.C1 + i, F: r.R1}
			p := leerCelda(h.celdas[k]) // conserva negrita, cursiva y alineación
			p.dentro = escaparHTML(n)
			if html := p.html(); html != h.celdas[k] {
				l.poner(l.f.activa, k.C, k.F, html)
			}
		}
		h.filtro = &Autofiltro{Row: r.R1, C1: r.C1, C2: c2}
	}
	l.cambiarTablas(append(slices.Clone(h.tablas), t))
	return t, true
}

// QuitarTabla es `tabledel`: fuera la tabla i, y con ella el autofiltro si cubría justo
// su cabecera y su consulta si venía de fuera.
func (l *Libro) QuitarTabla(i int) {
	h := l.h()
	if i < 0 || i >= len(h.tablas) {
		return
	}
	l.anotar()
	if r, ok := formula.ParseRangeRef(h.tablas[i].Range); ok && h.filtro != nil &&
		h.filtro.Row == r.R1 && h.filtro.C1 == r.C1 && h.filtro.C2 == r.C2 {
		h.filtro = nil
	}
	h.externas = sinExterna(h.externas, h.tablas[i].Name)
	l.cambiarTablas(slices.Delete(slices.Clone(h.tablas), i, i+1))
}

// EstiloDeTabla es `tablestyle`.
func (l *Libro) EstiloDeTabla(i int, estilo string) {
	h := l.h()
	if i < 0 || i >= len(h.tablas) {
		return
	}
	l.anotar()
	lista := slices.Clone(h.tablas)
	lista[i].Style = estiloTablaDe(estilo).ID
	l.cambiarTablas(lista)
}

// AlternarTotales es `tabletotals`: pone la fila de totales debajo (con la suma en la
// última columna, como Excel) o la quita. false si no cabe: la tabla toca el fondo.
func (l *Libro) AlternarTotales(i int) bool {
	h := l.h()
	if i < 0 || i >= len(h.tablas) {
		return true
	}
	t := h.tablas[i]
	r, ok := formula.ParseRangeRef(t.Range)
	if !ok {
		return true
	}
	poner := !t.TotalsRow
	if poner && r.R2+1 >= MaxFilas {
		return false
	}
	nueva := t
	if poner {
		nueva.TotalsRow = true
		nueva.Range = Ref(r.C1, r.R1) + ":" + Ref(r.C2, r.R2+1)
		nueva.Totals = map[string]string{}
		maps.Copy(nueva.Totals, t.Totals)
		nueva.Totals[strconv.Itoa(r.C2-r.C1)] = "sum"
	} else {
		nueva.TotalsRow, nueva.Totals = false, nil
		nueva.Range = Ref(r.C1, r.R1) + ":" + Ref(r.C2, r.R2-1)
	}
	l.anotar()
	lista := slices.Clone(h.tablas)
	lista[i] = nueva
	l.cambiarTablas(lista)
	return true
}

// FuncionTotal es `tabletotalfn`: la función de la fila de totales de una columna.
func (l *Libro) FuncionTotal(nombre string, col int, fn string) bool {
	h := l.h()
	i := slices.IndexFunc(h.tablas, func(t TablaFmt) bool { return t.Name == nombre })
	if i < 0 || col < 0 || !esFuncionTotal(fn) {
		return false
	}
	t := h.tablas[i]
	totales := map[string]string{}
	maps.Copy(totales, t.Totals)
	if fn == "none" {
		delete(totales, strconv.Itoa(col))
	} else {
		totales[strconv.Itoa(col)] = fn
	}
	t.Totals = totales
	if len(totales) == 0 {
		t.Totals = nil
	}
	l.anotar()
	lista := slices.Clone(h.tablas)
	lista[i] = t
	l.cambiarTablas(lista)
	return true
}

// totalDeTabla es `tableTotalHtml` sin el HTML: el texto de una celda de la fila de
// totales, que va en semi-negrita. La primera columna sin función dice «Total».
func (l *Libro) totalDeTabla(info infoTabla, ocultas []bool, total string) string {
	v, hay := info.Total(l.Valor, func(f int) bool { return f < len(ocultas) && ocultas[f] })
	if !hay {
		if info.Col == 0 {
			return total
		}
		return ""
	}
	h, col := l.h(), info.Rect.C1+info.Col
	fm, ok := h.formatos[Celda{C: col, F: info.Rect.R2}]
	if !ok {
		fm, ok = h.formatos[Celda{C: col, F: info.Cuerpo2}]
	}
	var pf *FormatoNum
	if ok {
		pf = &fm
	}
	texto, _ := textoConFormato(v, pf)
	return texto
}

// pintarMarcosTabla es `tableOverlays`: el contorno de 1 px de cada tabla sobre la banda
// de filas que se ven, y el filo de 1,5 px bajo su cabecera, en el color del estilo.
// Como en la web, van en las coordenadas del CONTENIDO (se desplazan con él aunque haya
// paneles inmovilizados) y por encima de las celdas, bajo las cabeceras.
func (rr *rejillaRenderer) pintarMarcosTabla(vw vista, _ fyne.Size) {
	n := 0
	tomar := func(k int) []*canvas.Rectangle {
		for len(rr.marcosTabla) < n+k {
			rr.marcosTabla = append(rr.marcosTabla, canvas.NewRectangle(color.NRGBA{}))
			rr.recomponer()
		}
		out := rr.marcosTabla[n : n+k]
		n += k
		return out
	}
	x := func(c int) float32 { return vw.ox() + vw.cols.borde(c)*vw.z - vw.desX }
	y := func(puesto int) float32 { return vw.oy() + vw.filas.inicio(puesto)*vw.z - vw.desY }
	for _, ct := range rr.tablas {
		arriba, abajo := -1, -1
		for f := ct.Rect.R1; f <= ct.Rect.R2; f++ {
			if !vw.filas.oculta(f) {
				if arriba < 0 {
					arriba = vw.filas.puesto(f)
				}
				abajo = vw.filas.puesto(f)
			}
		}
		if abajo < 0 || ct.Rect.C1 >= MaxColumnas {
			continue
		}
		col, _ := tokens.ParseColor(estiloTablaDe(ct.T.Style).Borde)
		izq, der := x(ct.Rect.C1), x(min(ct.Rect.C2, MaxColumnas-1)+1)
		var cuatro [4]*canvas.Rectangle
		copy(cuatro[:], tomar(4))
		marco(cuatro, col, fyne.NewPos(izq, y(arriba)), fyne.NewSize(der-izq, y(abajo+1)-y(arriba)), tema.Borde*vw.z, vw.ox(), vw.oy(), true)
		if ultima := ct.Cuerpo1 - 1; ct.Cab && !vw.filas.oculta(ultima) {
			filo := tomar(1)[0]
			fy := y(vw.filas.puesto(ultima) + 1)
			if fy >= vw.oy() {
				caja(filo, col, max(izq, vw.ox()), fy, der-max(izq, vw.ox()), GrosorFiloCabecera*vw.z)
			} else {
				filo.Hide()
			}
		}
	}
	for ; n < len(rr.marcosTabla); n++ {
		rr.marcosTabla[n].Hide()
	}
}

// GrosorFiloCabecera es el `borderTop: 1.5px` bajo la cabecera de una tabla.
const GrosorFiloCabecera float32 = 1.5
