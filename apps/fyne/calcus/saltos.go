// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los saltos de página (`SaltosDePagina.tsx`): ponerlos y quitarlos en la celda activa, y la vista
// que enseña sobre la hoja dónde corta cada página. Los puestos a mano van con línea llena y se
// arrastran con el ratón; los que salen solos, a trazos. Quien reparte es el núcleo, el mismo que
// imprime.

// hayaSaltos dice si la hoja activa tiene alguno puesto a mano.
func (l *Libro) hayaSaltos() bool {
	p := l.h().impresion
	return p != nil && (p.RowBreaks != nil || p.ColBreaks != nil)
}

func (l *Libro) ponerSaltos(p *analisis.Impresion) {
	l.anotar()
	l.version++
	l.h().impresion = p
}

// saltosDeHoja son los dos de la celda activa: el de antes de su fila y el de antes de su columna.
func (lz *Lienzo) saltosDeHoja() []vistaDeHoja {
	p, k := lz.Libro.Impresion(), lz.Rejilla.sel
	return []vistaDeHoja{
		{iconos.EdSaltoFila, "sheet.break.row", CmdSaltoFila, slices.Contains(p.RowBreaks, k.F+1)},
		{iconos.EdSaltoColumna, "sheet.break.col", CmdSaltoColumna, slices.Contains(p.ColBreaks, k.C+1)},
	}
}

// mandarPapel son las que cambian cómo sale la hoja impresa.
func (c *Lienzo) mandarPapel(cmd editor.Comando, valor string) bool {
	switch cmd {
	case CmdImpresion:
		c.configurarImpresion(valor)
	case CmdEncabezadoYPie:
		c.ponerEncabezado(valor)
	case CmdSaltoFila, CmdSaltoColumna, CmdQuitarSaltos:
		c.mandarSalto(cmd)
	default:
		return false
	}
	return true
}

// mandarSalto pone o quita el de la celda activa, o los quita todos.
func (c *Lienzo) mandarSalto(cmd editor.Comando) {
	l, k := c.Libro, c.Rejilla.sel
	n := k.C + 1
	if cmd == CmdSaltoFila {
		n = k.F + 1
	}
	switch {
	case cmd == CmdQuitarSaltos && l.hayaSaltos():
		l.ponerSaltos(l.h().impresion.SinSaltos())
	case cmd != CmdQuitarSaltos && n > 1: // antes de la primera no hay nada que cortar
		l.ponerSaltos(l.h().impresion.ConSalto(cmd == CmdSaltoFila, n))
	default:
		return
	}
	c.trasCambio()
}

// ---- la vista ----

// repartoVivo es en qué páginas sale una hoja, con el libro al que corresponde.
type repartoVivo struct {
	libro   *Libro
	hoja    int
	version uint64
	paginas analisis.Paginas
}

// paginas es en cuáles sale la hoja activa, si se están enseñando. Se vuelve a repartir en cada
// cambio del libro: 0,1 s con 60 000 celdas.
func (r *Rejilla) paginas() *analisis.Paginas {
	if !r.personal.Saltos {
		r.reparto = nil
		return nil
	}
	if v := r.reparto; v == nil || v.libro != r.L || v.hoja != r.L.Activa() || v.version != r.L.version {
		r.reparto = &repartoVivo{r.L, r.L.Activa(), r.L.version, model.PaginasDeHoja(r.L.serializar(), r.L.Activa())}
	}
	return &r.reparto.paginas
}

// cortePagina es dónde empieza una página que no es la primera. mano es el salto puesto a mano que
// la empieza, que puede ser de una fila oculta de justo antes; 0 si sale sola.
type cortePagina struct{ n, mano int }

func cortesDe(tramos [][2]int, saltos []int) []cortePagina {
	var out []cortePagina
	for i := 1; i < len(tramos); i++ {
		k := cortePagina{n: tramos[i][0]}
		for _, s := range saltos {
			if s > tramos[i-1][1] && s <= k.n {
				k.mano = s
			}
		}
		out = append(out, k)
	}
	return out
}

// paginasPintadas son las líneas y los números de página.
type paginasPintadas struct {
	raster  *rasterSVG
	rotulos []*canvas.Text
}

func (p *paginasPintadas) objetos() []fyne.CanvasObject {
	if p.raster == nil {
		return nil
	}
	out := []fyne.CanvasObject{p.raster.raster}
	for _, t := range p.rotulos {
		out = append(out, t)
	}
	return out
}

// pintarPaginas las pone sobre lo que se desplaza, como el rastreo.
func (rr *rejillaRenderer) pintarPaginas(v tema.Variante, vw vista, t fyne.Size) {
	p, pg := &rr.paginas, rr.r.paginas()
	finX, finY := vw.finFijas()
	w, h := t.Width-finX, t.Height-finY
	if pg == nil || len(pg.Areas) == 0 || w <= 0 || h <= 0 {
		for _, o := range p.objetos() {
			o.Hide()
		}
		return
	}
	if p.raster == nil {
		p.raster = nuevoRasterSVG()
		rr.recomponer()
	}
	z := vw.z
	// Dónde empieza una columna y una fila (desde 1), en px de la hoja desde la ventana.
	x := func(n int) float64 { return float64(vw.cols.borde(n-1) - (finX-vw.ox()+vw.desX)/z) }
	y := func(n int) float64 { return float64(vw.filas.borde(n-1) - (finY-vw.oy()+vw.desY)/z) }
	p.raster.poner(rr.r.svgPaginas(pg, x, y, float64(w/z), float64(h/z), hexColor(tema.Color("primary-500", v))))
	p.raster.raster.Move(fyne.NewPos(finX, finY))
	p.raster.raster.Resize(fyne.NewSize(w, h))
	p.raster.raster.Show()

	usados, numero := 0, 0
	for _, a := range pg.Areas {
		for _, c := range a.Cols { // hacia abajo y luego hacia la derecha, como se imprimen
			for _, f := range a.Filas {
				numero++
				cx, cy := float32(x(c[0])+x(c[1]+1))/2*z, float32(y(f[0])+y(f[1]+1))/2*z
				rr.rotularPagina(numero, cx, cy, fyne.NewPos(finX, finY), fyne.NewSize(w, h), &usados, v)
			}
		}
	}
	for _, o := range p.rotulos[usados:] {
		o.Hide()
	}
}

// rotularPagina escribe «Página n» centrado en ese punto de la ventana, si cabe en ella.
func (rr *rejillaRenderer) rotularPagina(n int, x, y float32, origen fyne.Position, ventana fyne.Size, usados *int, v tema.Variante) {
	if x < 0 || y < 0 || x > ventana.Width || y > ventana.Height {
		return
	}
	p := &rr.paginas
	if *usados == len(p.rotulos) {
		p.rotulos = append(p.rotulos, ui.Texto("", tema.Texto2XL, ui.SemiNegrita, color.Black))
		rr.recomponer()
	}
	o := p.rotulos[*usados]
	*usados++
	texto := "pdf.page.n"
	if rr.r.T != nil {
		texto = rr.r.T(texto, i18n.Vars{"n": n})
	}
	tinta := tema.Color("text-muted", v)
	tinta.A /= 2
	if tam := tema.Texto2XL.Tam * rr.r.z(); o.Text != texto || o.Color != tinta || o.TextSize != tam {
		o.Text, o.Color, o.TextSize = texto, tinta, tam
		o.Refresh()
	}
	s := o.MinSize()
	o.Resize(s)
	o.Move(origen.AddXY(x-s.Width/2, y-s.Height/2))
	o.Show()
}

// svgPaginas son el contorno de cada área y sus cortes, en px de la hoja desde la ventana.
func (r *Rejilla) svgPaginas(pg *analisis.Paginas, x, y func(int) float64, w, h float64, tinta string) string {
	var sb strings.Builder
	p := r.L.Impresion()
	raya := func(filas bool, n int, desde, hasta, trazo float64) {
		if filas {
			trazos(&sb, desde, y(n), hasta, y(n), trazo, trazo*0.6, w, h)
		} else {
			trazos(&sb, x(n), desde, x(n), hasta, trazo, trazo*0.6, w, h)
		}
	}
	cortes := func(filas bool, tramos [][2]int, saltos []int, desde, hasta float64) {
		raya(filas, tramos[0][0], desde, hasta, 0)
		raya(filas, tramos[len(tramos)-1][1]+1, desde, hasta, 0)
		for _, c := range cortesDe(tramos, saltos) {
			g := r.salto
			switch {
			case c.mano == 0:
				raya(filas, c.n, desde, hasta, 5)
			case g != nil && g.filas == filas && g.de == c.mano:
				raya(filas, g.a, desde, hasta, 0)
			default:
				raya(filas, c.n, desde, hasta, 0)
			}
		}
	}
	for _, a := range pg.Areas {
		cortes(true, a.Filas, p.RowBreaks, x(a.Cols[0][0]), x(a.Cols[len(a.Cols)-1][1]+1))
		cortes(false, a.Cols, p.ColBreaks, y(a.Filas[0][0]), y(a.Filas[len(a.Filas)-1][1]+1))
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.2f %.2f"><path d=%q fill="none" stroke=%q stroke-width="2"/></svg>`, w, h, sb.String(), tinta)
}

// ---- arrastrar uno puesto a mano ----

// gestoSalto es un arrastre: de qué fila o columna (desde 1) era el salto y a cuál va.
type gestoSalto struct {
	filas  bool
	de, a  int
	inicio fyne.Position
}

// medioSalto es lo que se aparta el puntero de la línea, a cada lado, para cogerla.
const medioSalto float32 = 3

// saltoEn es el puesto a mano que hay bajo un punto.
func (r *Rejilla) saltoEn(p fyne.Position) (filas bool, n int, ok bool) {
	pg := r.paginas()
	if pg == nil || !r.L.hayaSaltos() {
		return false, 0, false
	}
	vw := r.vista()
	finX, finY := vw.finFijas()
	if p.X < finX || p.Y < finY {
		return false, 0, false
	}
	// El punto, en px de la hoja desde A1.
	px, py := (p.X-vw.ox()+vw.desX)/vw.z, (p.Y-vw.oy()+vw.desY)/vw.z
	cerca := func(borde, v float32) bool { return float32(math.Abs(float64(borde-v))) <= medioSalto/vw.z }
	imp := r.L.Impresion()
	for _, a := range pg.Areas {
		x1, x2 := vw.cols.borde(a.Cols[0][0]-1), vw.cols.borde(a.Cols[len(a.Cols)-1][1])
		y1, y2 := vw.filas.borde(a.Filas[0][0]-1), vw.filas.borde(a.Filas[len(a.Filas)-1][1])
		if px < x1 || px > x2 || py < y1 || py > y2 {
			continue
		}
		for _, c := range cortesDe(a.Filas, imp.RowBreaks) {
			if c.mano > 0 && cerca(vw.filas.borde(c.n-1), py) {
				return true, c.mano, true
			}
		}
		for _, c := range cortesDe(a.Cols, imp.ColBreaks) {
			if c.mano > 0 && cerca(vw.cols.borde(c.n-1), px) {
				return false, c.mano, true
			}
		}
	}
	return false, 0, false
}

func (r *Rejilla) empezarSalto(p fyne.Position) bool {
	if r.SoloLectura || r.editando {
		return false
	}
	filas, n, ok := r.saltoEn(p)
	if ok {
		r.salto = &gestoSalto{filas: filas, de: n, a: n, inicio: p}
	}
	return ok
}

// arrastrarSalto lo lleva a la fila o a la columna que hay bajo el puntero.
func (r *Rejilla) arrastrarSalto(p fyne.Position) {
	a := clamp(r.colEn(p.X), r.Cols-1) + 1
	if r.salto.filas {
		a = clamp(r.filaEn(p.Y), r.Fils-1) + 1
	}
	if a != r.salto.a {
		r.salto.a = a
		r.Refresh()
	}
}

// soltarSalto lo deja donde está; antes de la primera, lo quita.
func (r *Rejilla) soltarSalto() {
	g := r.salto
	r.salto = nil
	if g.a != g.de {
		r.L.ponerSaltos(r.L.h().impresion.MoverSalto(g.filas, g.de, g.a))
		if r.AlEditar != nil {
			r.AlEditar()
		}
	}
	r.Refresh()
}

func (r *Rejilla) cursorSalto() (desktop.Cursor, bool) {
	if r.salto != nil {
		return cursorDeEje(!r.salto.filas), true
	}
	if r.SoloLectura || r.puntero == nil {
		return nil, false
	}
	filas, _, ok := r.saltoEn(*r.puntero)
	return cursorDeEje(!filas), ok
}
