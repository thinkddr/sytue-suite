// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// Una hoja de cálculo en papel: columnas y filas con su medida, partidas en páginas de arriba
// abajo y luego hacia la derecha, con las filas y columnas de título repetidas. No es una Tabla:
// ahí el texto manda en el ancho de las columnas; aquí lo fija la hoja.

// Folio es el papel de una página y sus márgenes, en puntos.
type Folio struct{ Ancho, Alto, Arriba, Derecha, Abajo, Izquierda float64 }

var folioSerie = Folio{PageW, PageH, Margin, Margin, Margin, Margin}

// Util es lo que queda dentro de los márgenes.
func (f Folio) Util() (ancho, alto float64) {
	return f.Ancho - f.Izquierda - f.Derecha, f.Alto - f.Arriba - f.Abajo
}

// Borde es un lado de una celda; Grosor 0 = sin borde. Trazo es el patrón de `d` de PDF.
type Borde struct {
	Grosor       float64
	Color, Trazo string
	Opacidad     float64 // la de una TablaCuadro; en las demás no cuenta
	Doble        bool    // dos rayas con su hueco en medio; solo en un Recuadro
}

// CeldaRejilla es lo que se ve en una celda.
type CeldaRejilla struct {
	Fragmento
	// Tramos son los de un texto que no lleva todo la misma letra, en vez de Fragmento: entre todos dan
	// su Texto.
	Tramos            []Fragmento
	Tam               float64
	Fondo             string // «RRGGBB»
	Alinear, Vertical Alineacion
	Sangria           float64
	// Ajustar parte el texto en líneas; Reducir encoge la letra hasta que quepa; Desborda sigue
	// sobre las celdas vacías de la derecha. Sin ninguno, se recorta.
	Ajustar, Reducir, Desborda bool
	Giro                       float64  // grados, positivo hacia arriba
	Bordes                     [4]Borde // arriba, derecha, abajo, izquierda
	// Barra es una barra de datos sobre el fondo, de dónde a dónde en fracción del ancho.
	Barra      [2]float64
	ColorBarra string
	// Iconos van en línea delante del texto, cada uno en un cuadro de LadoIcono unidades de
	// EscalaIcono puntos.
	Iconos      []Icono
	EscalaIcono float64
	// Dibujo, si hay, es el que ocupa la celda, en vez de su texto. AltDibujo es lo que dice; sin
	// él, un adorno.
	Dibujo    func(ancho, alto float64) Dibujo
	AltDibujo string
}

// Icono es un dibujo diminuto. Alt es lo que dice, para quien no lo ve; sin él, un adorno.
type Icono struct {
	Trazos []Trazo
	Alt    string
}

// LadoIcono es el del cuadro de un icono y huecoIcono, lo que lo separa de lo que le sigue.
const (
	LadoIcono  = 12.0
	huecoIcono = 3.0
)

func (c CeldaRejilla) fragmentos() []Fragmento {
	if len(c.Tramos) > 0 {
		return c.Tramos
	}
	return []Fragmento{c.Fragmento}
}

func (c CeldaRejilla) anchoIconos() float64 {
	return float64(len(c.Iconos)) * (LadoIcono + huecoIcono) * c.EscalaIcono
}

// Eje es una fila o una columna, con su medida en puntos.
type Eje = analisis.Eje

// Rejilla es una hoja (o un trozo) ya a escala.
type Rejilla struct {
	Folio                   Folio
	Filas, Cols             []Eje
	FilasFijas, ColsFijas   []Eje    // se repiten en las páginas que empiezan después de ellas
	SaltosFilas, SaltosCols []int    // las que empiezan página aunque quepan
	Combinadas              [][4]int // fila y columna de la primera y de la última
	Cuadricula              bool
	Pie                     string     // a la izquierda del número de página
	Marginales              Marginales // en lugar de Pie y del número de página
	Inicio                  bool       // aquí empieza lo que se imprime: su primera página puede llevar otros
	Celda                   func(fila, col int) CeldaRejilla
	Objetos                 []Objeto // lo que flota sobre las celdas
}

// Rejilla pinta la hoja en páginas propias, etiquetada como UNA tabla: lo que se repite en
// cada página es un artefacto, para que un lector de pantalla no lo lea otra vez.
func (d *Doc) Rejilla(r Rejilla) {
	if len(r.Filas) == 0 || len(r.Cols) == 0 {
		return
	}
	d.listas = nil
	h := &hojaPDF{d: d, Rejilla: r, padre: d.contenedor(), elem: map[[2]int]*Elem{}, union: map[[2]int]*union{}, dichos: map[int]bool{}}
	tabla := d.Abrir("Table")
	defer d.Cerrar()
	h.estructura(tabla)
	ancho, alto := r.Folio.Util()
	filas := analisis.Partir(r.Filas, r.FilasFijas, alto, r.SaltosFilas)
	inicio := r.Inicio
	for _, cols := range analisis.Partir(r.Cols, r.ColsFijas, ancho, r.SaltosCols) {
		for _, fs := range filas {
			d.abrirFolio(r.Folio, r.Pie)
			if r.Marginales != nil {
				inicia := inicio
				d.cur.marginales = func(n, total int) (Marginal, Marginal) { return r.Marginales(n, total, inicia) }
			}
			inicio = false
			h.pagina(fs, cols)
		}
	}
	d.y = 0 // lo siguiente, en otra página
}

// abrirFolio abre una página con su papel; la primera del documento, si está en blanco, vale.
func (d *Doc) abrirFolio(f Folio, pie string) {
	if d.cur.contenido.Len() > 0 || d.cur.abierto != nil {
		d.NuevaPagina()
	}
	d.cur.folio, d.cur.pie = f, pie
	// Que cuente como escrita aunque sus celdas estén vacías.
	d.cur.contenido.WriteString("q Q\n")
}

// union es una celda combinada tal como se imprime: `ancla` es la primera de sus celdas que
// sale, que lleva lo de la primera de verdad.
type union struct {
	de, ancla [2]int
	hasta     [2]int
}

type hojaPDF struct {
	Rejilla
	d      *Doc
	padre  *Elem // el de la tabla, y el de lo que flota
	elem   map[[2]int]*Elem
	union  map[[2]int]*union
	dichos map[int]bool // los Objetos que ya están en la estructura
}

// estructura crea las filas y celdas en el orden de la hoja, se impriman donde se impriman.
func (h *hojaPDF) estructura(tabla *Elem) {
	filas, cols := conFijas(h.Filas, h.FilasFijas), conFijas(h.Cols, h.ColsFijas)
	for _, c := range h.Combinadas {
		f1, f2 := tramoDe(filas, c[0], c[2])
		c1, c2 := tramoDe(cols, c[1], c[3])
		if f1 >= f2 || c1 >= c2 {
			continue
		}
		u := &union{de: [2]int{c[0], c[1]}, ancla: [2]int{filas[f1].N, cols[c1].N}, hasta: [2]int{filas[f2-1].N, cols[c2-1].N}}
		for _, f := range filas[f1:f2] {
			for _, x := range cols[c1:c2] {
				h.union[[2]int{f.N, x.N}] = u
			}
		}
	}
	fija := func(fs []Eje, n int) bool { return slices.ContainsFunc(fs, func(e Eje) bool { return e.N == n }) }
	for _, f := range filas {
		tr := h.d.nuevo("TR", tabla, true)
		cab := fija(h.FilasFijas, f.N)
		for _, c := range cols {
			pos := [2]int{f.N, c.N}
			u := h.union[pos]
			if u != nil && u.ancla != pos {
				continue
			}
			tipo, alcance := "TD", ""
			switch {
			case cab:
				tipo, alcance = "TH", "Column"
			case fija(h.ColsFijas, c.N):
				tipo, alcance = "TH", "Row"
			}
			e := h.d.nuevo(tipo, tr, true)
			e.scope, e.colSpan, e.rowSpan = alcance, 1, 1
			if u != nil {
				f1, f2 := tramoDe(filas, u.ancla[0], u.hasta[0])
				c1, c2 := tramoDe(cols, u.ancla[1], u.hasta[1])
				e.rowSpan, e.colSpan = f2-f1, c2-c1
			}
			h.elem[pos] = e
		}
	}
}

// conFijas son los ejes con los títulos que quedan por delante de ellos.
func conFijas(ejes, fijas []Eje) []Eje {
	var out []Eje
	for _, f := range fijas {
		if f.N < ejes[0].N {
			out = append(out, f)
		}
	}
	return append(out, ejes...)
}

// tramoDe son los índices [i, j) de los ejes con número entre a y b.
func tramoDe(ejes []Eje, a, b int) (i, j int) {
	porNumero := func(e Eje, n int) int { return e.N - n }
	i, _ = slices.BinarySearchFunc(ejes, a, porNumero)
	j, _ = slices.BinarySearchFunc(ejes, b+1, porNumero)
	return i, j
}

// caja es una celda en la página: su rectángulo y hasta dónde llega en filas y columnas.
type caja struct {
	CeldaRejilla
	pos        [2]int
	x, y, w, h float64 // y es el borde de arriba
	conTexto   bool
}

// trozo es lo que entra en una página: sus filas y columnas, dónde empieza cada una y las rayas
// de la cuadrícula que tapa una combinada o un texto que se sale de su celda (la de la derecha y
// la de debajo de cada celda, por su puesto en la página).
type trozo struct {
	filas, cols analisis.PaginaEje
	xs, ys      []float64
	sinV, sinH  map[[2]int]bool
}

func (h *hojaPDF) trozo(filas, cols analisis.PaginaEje) *trozo {
	t := &trozo{filas: filas, cols: cols, xs: make([]float64, len(cols.Ejes)+1), ys: make([]float64, len(filas.Ejes)+1), sinV: map[[2]int]bool{}, sinH: map[[2]int]bool{}}
	t.xs[0], t.ys[0] = h.Folio.Izquierda, h.Folio.Alto-h.Folio.Arriba
	for i, c := range cols.Ejes {
		t.xs[i+1] = t.xs[i] + c.Medida
	}
	for i, f := range filas.Ejes {
		t.ys[i+1] = t.ys[i] - f.Medida
	}
	return t
}

func (h *hojaPDF) pagina(filas, cols analisis.PaginaEje) {
	t := h.trozo(filas, cols)
	cajas := h.cajas(t)
	h.d.artefacto(func(s *strings.Builder) {
		for _, b := range cajas {
			if col, ok := colorPDF(b.Fondo); ok {
				fmt.Fprintf(s, "q %s rg %s %s %s %s re f Q\n", col, ftoa(b.x), ftoa(b.y-b.h), ftoa(b.w), ftoa(b.h))
			}
			if col, ok := colorPDF(b.ColorBarra); ok && b.Barra[1] > b.Barra[0] {
				fmt.Fprintf(s, "q %s rg %s %s %s %s re f Q\n", col, ftoa(b.x+b.w*b.Barra[0]), ftoa(b.y-b.h), ftoa(b.w*(b.Barra[1]-b.Barra[0])), ftoa(b.h))
			}
		}
		if h.Cuadricula {
			rayas(s, t.xs, t.ys, t.sinV, t.sinH)
		}
		for _, b := range cajas {
			b.bordes(s)
			if b.Dibujo != nil && b.AltDibujo == "" {
				h.d.dibujar(s, b.Dibujo(b.w, b.h), b.x, b.y)
			}
		}
	})
	for _, b := range cajas {
		if b.conTexto && (strings.TrimSpace(b.Texto) != "" || len(b.Iconos) > 0 || b.AltDibujo != "") {
			h.texto(b)
		}
	}
	h.objetos(t)
}

// cajas son las celdas del trozo, con cada combinada una sola vez.
func (h *hojaPDF) cajas(t *trozo) []caja {
	var out []caja
	vistas := map[*union]bool{}
	for i, f := range t.filas.Ejes {
		for j, c := range t.cols.Ejes {
			pos := [2]int{f.N, c.N}
			u := h.union[pos]
			if u == nil {
				b := caja{CeldaRejilla: h.Celda(f.N, c.N), pos: pos, x: t.xs[j], y: t.ys[i], w: t.xs[j+1] - t.xs[j], h: t.ys[i] - t.ys[i+1], conTexto: true}
				h.desbordar(&b, t, i, j)
				out = append(out, b)
				continue
			}
			if !vistas[u] {
				vistas[u] = true
				out = append(out, h.combinada(t, u, i, j))
			}
		}
	}
	return out
}

// combinada es la caja de una unión que en este trozo empieza en la fila i y la columna j.
func (h *hojaPDF) combinada(t *trozo, u *union, i, j int) caja {
	pos := [2]int{t.filas.Ejes[i].N, t.cols.Ejes[j].N}
	i2, j2 := i+1, j+1
	for i2 < len(t.filas.Ejes) && h.union[[2]int{t.filas.Ejes[i2].N, pos[1]}] == u {
		i2++
	}
	for j2 < len(t.cols.Ejes) && h.union[[2]int{pos[0], t.cols.Ejes[j2].N}] == u {
		j2++
	}
	for a := i; a < i2; a++ {
		for k := j; k < j2; k++ {
			t.sinV[[2]int{a, k}] = t.sinV[[2]int{a, k}] || k < j2-1
			t.sinH[[2]int{a, k}] = a < i2-1
		}
	}
	b := caja{CeldaRejilla: h.Celda(u.de[0], u.de[1]), pos: pos, x: t.xs[j], y: t.ys[i], w: t.xs[j2] - t.xs[j], h: t.ys[i] - t.ys[i2], conTexto: u.ancla == pos}
	b.Desborda = false
	return b
}

// desbordar alarga la caja sobre las celdas vacías de su derecha hasta que el texto quepa.
func (h *hojaPDF) desbordar(b *caja, t *trozo, i, j int) {
	if !b.Desborda || b.Ajustar || strings.TrimSpace(b.Texto) == "" {
		return
	}
	falta := h.d.medir(b.fragmentos(), b.Tam) + b.anchoIconos() + b.Sangria + 2*padRejilla
	fila := t.filas.Ejes[i].N
	for k := j + 1; k < len(t.cols.Ejes) && b.w < falta; k++ {
		if h.union[[2]int{fila, t.cols.Ejes[k].N}] != nil {
			return
		}
		if c := h.Celda(fila, t.cols.Ejes[k].N); strings.TrimSpace(c.Texto) != "" || c.AltDibujo != "" {
			return
		}
		t.sinV[[2]int{i, k - 1}] = true
		b.w = t.xs[k+1] - b.x
	}
}

const padRejilla = 2.0

// Medir es el ancho de un texto. Mide sin contar como sustituido lo que ninguna fuente trae: eso, al pintar.
func (d *Doc) Medir(f Fragmento, tam float64) float64 { return d.medir([]Fragmento{f}, tam) }

func (d *Doc) medir(fs []Fragmento, tam float64) float64 {
	avisos := d.avisos
	d.avisos = map[rune]int{}
	defer func() { d.avisos = avisos }()
	w, mayor := 0.0, 0.0
	for _, p := range d.piezas(fs, tam, nil) {
		if p.salto {
			w = 0
		}
		w += p.ancho
		mayor = max(mayor, w)
	}
	return mayor
}

// texto escribe una celda dentro de su caja. La segunda vez que sale (un título repetido) es
// un artefacto.
func (h *hojaPDF) texto(b caja) {
	d := h.d
	e := h.elem[b.pos]
	if e == nil {
		return
	}
	if len(e.hijos) > 0 {
		d.cerrarMC()
		d.cur.contenido.WriteString("/Artifact <</Type /Pagination>> BDC\n")
		d.mudo = true
		defer func() {
			d.mudo = false
			d.cur.contenido.WriteString("EMC\n")
		}()
	}
	if b.AltDibujo != "" {
		pintar := func(s *strings.Builder) { d.dibujar(s, b.Dibujo(b.w, b.h), b.x, b.y) }
		if d.mudo {
			d.artefacto(pintar)
		} else {
			d.figura(e, b.AltDibujo, pintar)
		}
		return
	}
	util := b.w - 2*padRejilla - b.Sangria - b.anchoIconos()
	if b.Giro != 0 { // cabe a lo largo de su diagonal: basta con que no se parta
		util = math.Hypot(b.w, b.h)
	}
	if b.Reducir && !b.Ajustar {
		if w := d.medir(b.fragmentos(), b.Tam); w > util && util > 0 {
			b.Tam *= util / w
			b.Tramos = slices.Clone(b.Tramos)
			for i := range b.Tramos {
				b.Tramos[i].Tam *= util / w
			}
		}
	}
	cabe := util
	if !b.Ajustar {
		cabe = math.Inf(1)
	}
	lineas := d.romper(d.piezas(b.fragmentos(), b.Tam, e), b.Tam, cabe)
	if len(lineas) == 0 { // solo iconos
		lineas = []linea{{}}
	}
	mayor := 0.0
	for _, l := range lineas {
		mayor = max(mayor, l.ancho)
	}
	switch {
	case b.Giro != 0:
		h.recorte(b, func() { d.girado(b, lineas) })
	case mayor > util+0.5 || b.altoDe(lineas) > b.h+0.5:
		h.recorte(b, func() { d.recto(b, e, lineas) })
	default:
		d.recto(b, e, lineas)
	}
}

// interlineaRejilla es lo que baja cada línea de una celda, en su tamaño de letra.
const interlineaRejilla = 1.2

func (b caja) altoDe(lineas []linea) (alto float64) {
	for _, l := range lineas {
		alto += b.cuerpo(l) * interlineaRejilla
	}
	return alto
}

// cuerpo es el de la letra más grande de una línea.
func (b caja) cuerpo(l linea) float64 {
	tam := b.Tam
	for _, p := range l.piezas {
		if p.est != nil && p.est.sube == 0 {
			tam = max(tam, p.est.cuerpo(b.Tam))
		}
	}
	return tam
}

func (d *Doc) girado(b caja, lineas []linea) {
	sin, cos := math.Sincos(b.Giro * math.Pi / 180)
	fmt.Fprintf(&d.cur.contenido, "%.4f %.4f %.4f %.4f %s %s cm\n", cos, sin, -sin, cos, ftoa(b.x+b.w/2), ftoa(b.y-b.h/2))
	for i, l := range lineas {
		d.pintar(l, -l.ancho/2, b.altoDe(lineas)/2-b.altoDe(lineas[:i])-b.cuerpo(l)*0.95, b.Tam)
	}
}

// iconos pinta los de la celda desde (x, pie), el pie un poco por debajo de la línea base.
func (d *Doc) iconos(b caja, e *Elem, x, pie float64) {
	k := b.EscalaIcono
	for _, ic := range b.Iconos {
		pintar := func(s *strings.Builder) { d.dibujar(s, Dibujo{Trazos: ic.Trazos, Escala: k}, x, pie+LadoIcono*k) }
		if ic.Alt == "" {
			d.artefacto(pintar)
		} else {
			d.figura(e, ic.Alt, pintar)
		}
		x += (LadoIcono + huecoIcono) * k
	}
}

func (d *Doc) recto(b caja, e *Elem, lineas []linea) {
	arriba := b.y - 1
	switch b.Vertical {
	case Izquierda: // arriba
	case Centro:
		arriba = b.y - max(b.h-b.altoDe(lineas), 0)/2
	case Derecha:
		arriba = b.y - max(b.h-b.altoDe(lineas)-1, 0)
	}
	for i, l := range lineas {
		iconos := 0.0
		if i == 0 {
			iconos = b.anchoIconos()
		}
		x := b.x + padRejilla
		switch b.Alinear {
		case Izquierda:
			x += b.Sangria
		case Centro:
			x = b.x + (b.w-l.ancho-iconos)/2
		case Derecha:
			x = b.x + b.w - padRejilla - b.Sangria - l.ancho - iconos
		}
		if iconos > 0 {
			d.iconos(b, e, x, arriba-b.cuerpo(l)*0.95-b.EscalaIcono)
			x += iconos
		}
		if i < len(lineas)-1 {
			l = d.conEspacioFinal(l, b.Tam)
		}
		d.pintar(l, x, arriba-b.altoDe(lineas[:i])-b.cuerpo(l)*0.95, b.Tam)
	}
}

// recorte pinta sin salirse de la caja. El contenido marcado se abre y se cierra dentro.
func (h *hojaPDF) recorte(b caja, pintar func()) {
	d := h.d
	d.cerrarMC()
	fmt.Fprintf(&d.cur.contenido, "q %s %s %s %s re W n\n", ftoa(b.x), ftoa(b.y-b.h), ftoa(b.w), ftoa(b.h))
	pintar()
	d.cerrarMC()
	d.cur.contenido.WriteString("Q\n")
}

func (b caja) bordes(s *strings.Builder) {
	x1, x2, y1, y2 := b.x, b.x+b.w, b.y, b.y-b.h
	for i, l := range [4][4]float64{{x1, y1, x2, y1}, {x2, y1, x2, y2}, {x1, y2, x2, y2}, {x1, y1, x1, y2}} {
		t := b.Bordes[i]
		if t.Grosor <= 0 {
			continue
		}
		col, ok := colorPDF(t.Color)
		if !ok {
			col = "0 0 0"
		}
		trazo := ""
		if t.Trazo != "" {
			trazo = "[" + t.Trazo + "] 0 d "
		}
		fmt.Fprintf(s, "q %s%s RG %s w %s %s m %s %s l S Q\n", trazo, col, ftoa(t.Grosor), ftoa(l[0]), ftoa(l[1]), ftoa(l[2]), ftoa(l[3]))
	}
}

// rayas pinta la cuadrícula en tramos seguidos: sinV[fila, col] es la raya a la derecha de esa
// celda y sinH la de abajo.
func rayas(s *strings.Builder, xs, ys []float64, sinV, sinH map[[2]int]bool) {
	filas, cols := len(ys)-1, len(xs)-1
	s.WriteString("q 0.8 G 0.4 w\n")
	raya := func(x1, y1, x2, y2 float64) {
		fmt.Fprintf(s, "%s %s m %s %s l\n", ftoa(x1), ftoa(y1), ftoa(x2), ftoa(y2))
	}
	raya(xs[0], ys[0], xs[0], ys[filas])
	raya(xs[0], ys[0], xs[cols], ys[0])
	for j := range cols {
		for i := 0; i < filas; i++ {
			ini := i
			for i < filas && !sinV[[2]int{i, j}] {
				i++
			}
			if i > ini {
				raya(xs[j+1], ys[ini], xs[j+1], ys[i])
			}
		}
	}
	for i := range filas {
		for j := 0; j < cols; j++ {
			ini := j
			for j < cols && !sinH[[2]int{i, j}] {
				j++
			}
			if j > ini {
				raya(xs[ini], ys[i+1], xs[j], ys[i+1])
			}
		}
	}
	s.WriteString("S Q\n")
}

// colorPDF son los tres componentes de «RRGGBB».
func colorPDF(c string) (string, bool) {
	v, err := strconv.ParseUint(c, 16, 32)
	if err != nil || len(c) != 6 {
		return "", false
	}
	return fmt.Sprintf("%.3f %.3f %.3f", float64(v>>16&255)/255, float64(v>>8&255)/255, float64(v&255)/255), true
}
