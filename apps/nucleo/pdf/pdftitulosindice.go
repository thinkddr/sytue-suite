// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Proponer el índice de un documento por sus títulos: los que dice su autor, si está
// etiquetado, y si no, los que se ven en la página (ponerTitulos). Solo se propone: quien lo
// ha pedido los repasa antes de guardarlos.

// MarcadoresPropuestos es el índice que saldría de los títulos.
type MarcadoresPropuestos struct {
	Marcadores []Marcador `json:"marcadores"`
	// DeEtiquetas: los títulos los dice el autor, no el aspecto de la página.
	DeEtiquetas bool `json:"de_etiquetas"`
	// Leidas son las páginas que ha dado tiempo a leer, desde la primera.
	Leidas int `json:"leidas"`
	// Recortado: había tantos títulos que faltan los de los niveles más hondos.
	Recortado bool `json:"recortado,omitempty"`
}

const (
	maxPaginasConTitulos = 5000
	maxTitulosPropuestos = 2000
	// letrasDeMarcador: un título más largo no cabe en ningún panel.
	letrasDeMarcador = 200
)

// plazoDeTitulos cabe en los 30 s que espera el servicio.
var plazoDeTitulos = 15 * time.Second

// MarcadoresDeTitulos propone un marcador por título, a su altura en la página.
func (d *PDFDoc) MarcadoresDeTitulos() MarcadoresPropuestos {
	hasta := plazoDe(plazoDeTitulos)
	out, hay := d.titulosDelAutor(hasta)
	if !hay {
		out = d.titulosQueSeVen(hasta)
	}
	for nivel := maxNivelDeEt - 1; len(out.Marcadores) > maxTitulosPropuestos && nivel > 0; nivel-- {
		out.Marcadores = slices.DeleteFunc(out.Marcadores, func(m Marcador) bool { return m.Nivel >= nivel })
		out.Recortado = true
	}
	if len(out.Marcadores) > maxTitulosPropuestos {
		out.Marcadores = out.Marcadores[:maxTitulosPropuestos]
	}
	antes := -1
	for i, m := range out.Marcadores {
		antes = min(m.Nivel, antes+1)
		out.Marcadores[i].Nivel = antes
	}
	return out
}

// --- Los del autor ------------------------------------------------------------------

// tituloDelAutor es un título del árbol de etiquetas y lo que se escribe de él.
type tituloDelAutor struct {
	nivel, pagina int
	dicho         string // su /ActualText
	marcas        []marcaDeContenido
	textos        map[marcaDeContenido][]*textoMostrado
}

// titulosDelAutor lee los H y H1…H6 del árbol. Falso si no tiene ninguno que diga algo.
func (d *PDFDoc) titulosDelAutor(hasta plazo) (MarcadoresPropuestos, bool) {
	out := MarcadoresPropuestos{DeEtiquetas: true, Leidas: d.NumPaginas(), Marcadores: []Marcador{}}
	raiz := d.estructura()
	if raiz == nil {
		return out, false
	}
	paginas := d.paginaPorObjeto()
	var titulos []*tituloDelAutor
	enPagina := map[int]map[marcaDeContenido]*tituloDelAutor{}
	raiz.recorrer(func(e *elementoLeido) {
		t := &tituloDelAutor{nivel: nivelDeTitulo(e.tipo), dicho: e.texto(d, "ActualText"), textos: map[marcaDeContenido][]*textoMostrado{}}
		if e.tipo == "H" {
			t.nivel = e.hondura()
		}
		if t.nivel == 0 {
			return
		}
		e.recorrer(func(x *elementoLeido) {
			for _, h := range x.hijos {
				if h.elemento == nil && h.objeto == 0 {
					t.marcas = append(t.marcas, h.marca())
				}
			}
		})
		if len(t.marcas) == 0 {
			return
		}
		i, ok := paginas[t.marcas[0].pagina] // el que sigue en otra empieza en esta
		if !ok {
			return
		}
		if enPagina[i] == nil {
			enPagina[i] = map[marcaDeContenido]*tituloDelAutor{}
		}
		for _, m := range t.marcas {
			enPagina[i][m] = t
		}
		t.pagina = i
		titulos = append(titulos, t)
	})
	for i := range d.NumPaginas() {
		if enPagina[i] == nil {
			continue
		}
		if !hasta.queda() {
			out.Leidas = i
			break
		}
		d.leerTitulosDe(i, enPagina[i])
	}
	for _, t := range titulos {
		out.Marcadores = t.marcador(out.Marcadores, d.paginas[t.pagina])
	}
	return out, len(out.Marcadores) > 0
}

// marcador lo añade a los que hay, si dice algo.
func (t *tituloDelAutor) marcador(ms []Marcador, p PDFPagina) []Marcador {
	m := Marcador{Titulo: tituloLimpio(t.dicho), Pagina: t.pagina, Nivel: t.nivel - 1}
	var textos []*textoMostrado
	for _, x := range t.marcas {
		textos = append(textos, t.textos[x]...)
		delete(t.textos, x)
	}
	if len(textos) > 0 {
		rs := enUnParrafo(textos)
		m.Altura = alturaDeRenglones(p, rs)
		m.Titulo = cmp.Or(m.Titulo, tituloLimpio(textoDeRenglones(rs)))
	}
	if m.Titulo == "" {
		return ms
	}
	return append(ms, m)
}

// hondura de un H, que no dice su nivel: cuántas de las partes en que está dentro tienen el
// suyo.
func (e *elementoLeido) hondura() int {
	n := 1
	for p := e.padre; p != nil && p.padre != nil; p = p.padre {
		if slices.ContainsFunc(p.padre.hijos, func(h hijoLeido) bool { return h.elemento != nil && h.elemento.tipo == "H" }) {
			n++
		}
	}
	return min(n, maxNivelDeEt)
}

// leerTitulosDe apunta a cada título lo que se escribe de él en la página.
func (d *PDFDoc) leerTitulosDe(i int, de map[marcaDeContenido]*tituloDelAutor) {
	p := d.paginas[i]
	contenido, err := d.contenidoDePagina(p)
	if err != nil {
		return
	}
	marcas, _ := d.marcasDePagina(p, contenido)
	for _, x := range d.textosQueSeLeen(p, contenido, nil) {
		m, marcado := marcas[x.id()]
		if t := de[m]; marcado && t != nil {
			x.grupo = "" // al leer da igual que cada palabra vaya en su marca
			t.textos[m] = append(t.textos[m], x)
		}
	}
}

// --- Los que se ven -----------------------------------------------------------------

// titulosQueSeVen los busca en la página: lo que va más grande que el texto corriente.
func (d *PDFDoc) titulosQueSeVen(hasta plazo) MarcadoresPropuestos {
	out := MarcadoresPropuestos{Leidas: d.NumPaginas(), Marcadores: []Marcador{}}
	var paginas []*lecturaDePagina
	fuentes := map[string]*fuentePDF{}
	for i := range d.NumPaginas() {
		if i >= maxPaginasConTitulos || i > 0 && !hasta.queda() {
			out.Leidas = i
			break
		}
		if l, err := d.leerPagina(i, fuentes); err == nil {
			paginas = append(paginas, l.soloTitulos())
		}
	}
	apartarLoQueSeRepite(paginas)
	ponerTitulos(paginas)
	for _, l := range paginas {
		for _, z := range l.piezas {
			nivel := nivelDeTitulo(z.tipo)
			if nivel == 0 {
				continue
			}
			if texto := tituloLimpio(textoDeRenglones(z.renglones)); texto != "" {
				out.Marcadores = append(out.Marcadores, Marcador{
					Titulo: texto, Pagina: l.indice, Nivel: nivel - 1, Altura: alturaDeRenglones(l.pagina, z.renglones),
				})
			}
		}
	}
	return out
}

// soloTitulos suelta lo que no hace falta para buscarlos: con miles de páginas no cabe todo.
func (l *lecturaDePagina) soloTitulos() *lecturaDePagina {
	l.cajas, l.textos, l.annots, l.adornos = nil, nil, nil, nil
	var soltar func(zs []*piezaDePagina, dentro bool)
	soltar = func(zs []*piezaDePagina, dentro bool) {
		for _, z := range zs {
			if dentro || z.tipo != etParrafo || utf8.RuneCountInString(z.texto) > letrasDeTitulo {
				z.renglones = nil
			}
			soltar(z.hijos, true)
		}
	}
	soltar(l.piezas, false)
	return l
}

// --- Lo que dicen y dónde están ------------------------------------------------------

func textoDeRenglones(rs []*renglonDeTexto) string {
	us, _ := (&bloqueDeTexto{renglones: rs}).unidades()
	var b strings.Builder
	for _, t := range (&refluidor{}).trozos(rs, enSuOrden(rs, us)) {
		b.WriteString(t.Texto)
	}
	return b.String()
}

// tituloLimpio lo deja en una línea. Vacío si no se sabe qué letras son.
func tituloLimpio(s string) string {
	s = Excerpt(recortarMetadato(strings.ReplaceAll(s, "\n", " ")), letrasDeMarcador)
	if n := strings.Count(s, letraDesconocida); float64(n) > letrasIlegibles*float64(utf8.RuneCountInString(s)) {
		return ""
	}
	return s
}

// alturaDeRenglones es a cuánto del borde de arriba empiezan, con la página como se ve.
func alturaDeRenglones(p PDFPagina, rs []*renglonDeTexto) *float64 {
	c := cajaDePuntos(nil)
	for _, r := range rs {
		c = cajaQueJunta(c, cajaDePuntos(r.esquinas()))
	}
	y := min(max(math.Round(rectEn(matrizBase(p), c)[1]*100)/100, 0), p.Alto)
	return &y
}
