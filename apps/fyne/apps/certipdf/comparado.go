// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Dos documentos uno al lado del otro: lo que dice el motor que cambia, puesto como lo gasta la
// pantalla (qué hay en cada página, en qué fila está), y las cuentas de dónde cae cada fila. Es
// el `comparado.ts` de la web. Las páginas se cuentan desde uno.

// ladoComparado es el de la izquierda o el de la derecha.
type ladoComparado int

const (
	elPrimero ladoComparado = iota
	elSegundo
)

var losDosLados = []ladoComparado{elPrimero, elSegundo}

const (
	seQuita  = "quitado"
	seAnade  = "anadido"
	seCambia = "cambiado"
	seMueve  = "movido"
	// cambiaLaPagina es la de una que está sola y en blanco: el motor no tiene nada que decir de
	// ella, y la pantalla sí.
	cambiaLaPagina = "pagina"
)

// clasesDeCambio es por lo que se filtra. Cada cambio es de una y solo de una.
var clasesDeCambio = []struct{ id, clave string }{
	{"texto", "pdf.dialog.comparar.modo.texto"},
	{"imagen", "pdf.space.images"},
	{"campo", "pdf.panel.fields"},
	{"comentario", "pdf.panel.comments"},
	{"dibujo", "pdf.compare.drawings"},
	{"adorno", "group.headerFooter"},
	{seMueve, "pdf.compare.moved"},
	{cambiaLaPagina, "pdf.panel.pages"},
}

// marcasDeCambio es cómo se marca cada cosa: el color y, para quien no lo distinga, la raya.
var marcasDeCambio = map[string]struct{ color, tinta, clave string }{
	seQuita:  {"danger", "danger-text", "pdf.compare.removed"},
	seAnade:  {"success", "success-text", "pdf.compare.added"},
	seCambia: {"warning", "warning-text", "pdf.compare.changed"},
	seMueve:  {"info", "info-text", "pdf.compare.moved"},
}

// cambioVisto es un cambio, con lo que hace falta para enseñarlo.
type cambioVisto struct {
	motor.CambioComparado
	filtro string
	// filas son las de cada lado; -1, ninguna.
	filas [2]int
}

func ladoDe(c *motor.CambioComparado, l ladoComparado) *motor.LadoDelCambio {
	if l == elPrimero {
		return &c.A
	}
	return &c.B
}

func (c *cambioVisto) de(l ladoComparado) *motor.LadoDelCambio { return ladoDe(&c.CambioComparado, l) }

func paginaDe(f motor.FilaComparada, l ladoComparado) int {
	if l == elPrimero {
		return f.A
	}
	return f.B
}

// marcaEnPagina es dónde está en una página el cambio que hace ese número.
type marcaEnPagina struct {
	cual  int
	zonas [][4]float64
}

type cotejado struct {
	motor.ComparacionLado
	cambios  []cambioVisto
	enPagina [2]map[int][]marcaEnPagina
}

// delReves es lo mismo con los dos documentos cambiados de sitio.
func delReves(r motor.ComparacionLado) motor.ComparacionLado {
	r.PaginasA, r.PaginasB, r.SinTextoA, r.SinTextoB = r.PaginasB, r.PaginasA, r.SinTextoB, r.SinTextoA
	r.Filas, r.Cambios = slices.Clone(r.Filas), slices.Clone(r.Cambios)
	for i := range r.Filas {
		r.Filas[i].A, r.Filas[i].B = r.Filas[i].B, r.Filas[i].A
	}
	for i := range r.Cambios {
		c := &r.Cambios[i]
		c.A, c.B = c.B, c.A
		switch c.Hace {
		case seQuita:
			c.Hace = seAnade
		case seAnade:
			c.Hace = seQuita
		}
	}
	return r
}

func cotejar(r motor.ComparacionLado, alReves bool) *cotejado {
	if alReves {
		r = delReves(r)
	}
	k := &cotejado{ComparacionLado: r}
	var filaDe [2]map[int]int
	for _, l := range losDosLados {
		filaDe[l], k.enPagina[l] = map[int]int{}, map[int][]marcaEnPagina{}
		for i, f := range r.Filas {
			if n := paginaDe(f, l); n > 0 {
				filaDe[l][n] = i
			}
		}
	}
	for _, c := range r.Cambios {
		x := cambioVisto{CambioComparado: c, filtro: c.Tipo, filas: [2]int{-1, -1}}
		switch {
		case c.Adorno:
			x.filtro = "adorno"
		case c.Hace == seMueve:
			x.filtro = seMueve
		}
		for _, l := range losDosLados {
			if s := x.de(l).Sitios; len(s) > 0 {
				if i, ok := filaDe[l][s[0].Pagina]; ok {
					x.filas[l] = i
				}
			}
		}
		k.cambios = append(k.cambios, x)
	}
	for i, f := range r.Filas {
		if f.Nueva && f.Cambios == 0 {
			k.conLaPagina(i, f)
		}
	}
	for i := range k.cambios {
		for _, l := range losDosLados {
			for _, s := range k.cambios[i].de(l).Sitios {
				k.enPagina[l][s.Pagina] = append(k.enPagina[l][s.Pagina], marcaEnPagina{i, s.Zonas})
			}
		}
	}
	return k
}

// conLaPagina apunta, donde le toca, una que está solo en uno y no tiene nada que cambie.
func (k *cotejado) conLaPagina(fila int, f motor.FilaComparada) {
	l, suya := elPrimero, cambioVisto{filtro: cambiaLaPagina, filas: [2]int{-1, -1}}
	suya.Tipo, suya.Hace = cambiaLaPagina, seQuita
	if f.A == 0 {
		l, suya.Hace = elSegundo, seAnade
	}
	suya.de(l).Sitios = []motor.SitioDelCambio{{Pagina: paginaDe(f, l)}}
	suya.filas[l] = fila
	detras := slices.IndexFunc(k.cambios, func(c cambioVisto) bool {
		a, b := c.filas[elPrimero], c.filas[elSegundo]
		if a < 0 || b >= 0 && b < a {
			a = b
		}
		return a < 0 || a > fila
	})
	if detras < 0 {
		detras = len(k.cambios)
	}
	k.cambios = slices.Insert(k.cambios, detras, suya)
}

// principal es el lado que se mira primero: donde está lo que se dice, que en lo quitado es el
// de antes.
func (c *cambioVisto) principal() ladoComparado {
	l := elSegundo
	if c.Hace == seQuita {
		l = elPrimero
	}
	if c.filas[l] < 0 {
		l = 1 - l
	}
	return l
}

// parejasDe es qué página va con cuál, «1-1 0-2 2-3», para compararlas por su aspecto.
func parejasDe(filas []motor.FilaComparada) string {
	p := make([]string, len(filas))
	for i, f := range filas {
		p[i] = strconv.Itoa(f.A) + "-" + strconv.Itoa(f.B)
	}
	return strings.Join(p, " ")
}

// paginas son las de un lado en las que está, sin repetir.
func (c *cambioVisto) paginas(l ladoComparado) (out []int) {
	for _, s := range c.de(l).Sitios {
		if !slices.Contains(out, s.Pagina) {
			out = append(out, s.Pagina)
		}
	}
	return out
}

// enDosFilas: lo que se ha movido, o cambia de una fila a otra, no se ve entero de una vez.
func (c *cambioVisto) enDosFilas() bool {
	a, b := c.filas[elPrimero], c.filas[elSegundo]
	return (c.Hace == seMueve || c.Hace == seCambia) && a >= 0 && b >= 0 && a != b
}

// claveDeQue es de qué es, si no es texto del documento.
func (c *cambioVisto) claveDeQue() string {
	switch {
	case c.Tipo == "imagen":
		return "drawing.node.image"
	case c.Tipo == "campo":
		return "common.field"
	case c.Tipo == "comentario":
		return claveDeTipo(c.Clase)
	case c.Tipo == "dibujo":
		return "pdf.compare.drawings"
	case c.Adorno:
		return "group.headerFooter"
	}
	return ""
}

// enUnaFrase es el cambio para quien no ve la página.
func (c *cambioVisto) enUnaFrase(t Traductor) string {
	if c.Tipo == cambiaLaPagina {
		return t(claveDeLaPagina(c.Hace))
	}
	dice := cmp.Or(c.B.Texto, c.A.Texto)
	if c.Hace == seCambia && c.A.Texto != "" && c.B.Texto != "" {
		dice = c.A.Texto + " → " + c.B.Texto
	}
	frase := t(marcasDeCambio[c.Hace].clave)
	if k := c.claveDeQue(); k != "" {
		frase += " · " + t(k)
	}
	for _, x := range []string{c.Campo, dice} {
		if x != "" {
			frase += ": " + x
		}
	}
	return frase
}

func claveDeLaPagina(hace string) string {
	if hace == seQuita {
		return "pdf.compare.pageRemoved"
	}
	return "pdf.compare.pageAdded"
}

// ---- Dónde cae cada fila ----

type medidasComparadas struct {
	// escalas son los píxeles por punto de cada fila: los mismos para sus dos páginas.
	escalas []float32
	// cimas es dónde empieza cada una; al final, dónde acaba la última.
	cimas []float32
}

// medirFilas: cada una llena el ancho de la columna con la página más ancha de las dos, así que
// una apaisada se ve entera y las dos de una fila se ven del mismo tamaño.
func medirFilas(filas []motor.FilaComparada, paginas [2][]Pagina, ancho float32) medidasComparadas {
	m := medidasComparadas{cimas: []float32{0}}
	for i, f := range filas {
		w, h := 1.0, 0.0
		for _, l := range losDosLados {
			if n := paginaDe(f, l); n > 0 && n <= len(paginas[l]) {
				w, h = max(w, paginas[l][n-1].Ancho), max(h, paginas[l][n-1].Alto)
			}
		}
		escala := ancho / float32(w)
		m.escalas = append(m.escalas, escala)
		m.cimas = append(m.cimas, m.cimas[i]+altoDelNombre+huecoDeFilas+escala*float32(h))
	}
	return m
}

func (m medidasComparadas) alto() float32 { return m.cimas[len(m.cimas)-1] }

// entre son las filas que asoman entre esas dos alturas: desde la primera, y hasta sin contar la
// última.
func (m medidasComparadas) entre(desde, hasta float32) (ini, fin int) {
	n := len(m.escalas)
	for ini < n-1 && m.cimas[ini+1] <= desde {
		ini++
	}
	for fin = ini; fin < n && m.cimas[fin] < hasta; fin++ { //nolint:revive // la cuenta es el bucle
	}
	return ini, fin
}

// puntoQuieto es uno del documento que no cambia de sitio al cambiar el tamaño: el nombre de la
// página no se amplía.
type puntoQuieto struct {
	fila int
	// delNombre son píxeles dentro del nombre, y puntos, de la página por debajo de él.
	delNombre, puntos float32
}

func (m medidasComparadas) puntoEn(y float32) puntoQuieto {
	if len(m.escalas) == 0 {
		return puntoQuieto{}
	}
	fila, _ := m.entre(y, y)
	dentro := y - m.cimas[fila]
	q := puntoQuieto{fila: fila, delNombre: min(dentro, altoDelNombre)}
	q.puntos = (dentro - q.delNombre) / m.escalas[fila]
	return q
}

func (m medidasComparadas) alturaDe(q puntoQuieto) float32 {
	if q.fila >= len(m.escalas) {
		return 0
	}
	return m.cimas[q.fila] + q.delNombre + q.puntos*m.escalas[q.fila]
}

// cajaDeZonas junta esas zonas de una página, en puntos y desde arriba a la izquierda.
func cajaDeZonas(p Pagina, zonas [][4]float64) CajaSVG {
	j := RectEnSVG(p, zonas[0])
	for _, z := range zonas[1:] {
		c := RectEnSVG(p, z)
		x, y := min(j.X, c.X), min(j.Y, c.Y)
		j = CajaSVG{x, y, max(j.X+j.Ancho, c.X+c.Ancho) - x, max(j.Y+j.Alto, c.Y+c.Alto) - y}
	}
	return j
}
