// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"github.com/go-text/typesetting/segmenter"
	"golang.org/x/text/unicode/bidi"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// El texto de «Leer en una columna»: de los trozos de un bloque a renglones que caben en la
// columna. Fyne pinta un texto en una línea, con una letra y de izquierda a derecha: partir los
// renglones, mezclar letras en uno y ordenar lo que se lee al revés se hace aquí.

// letraDeTrozo es cómo va un trozo.
type letraDeTrozo struct {
	negrita, cursiva, fija, titulo bool
	sube                           int
}

func (l letraDeTrozo) cara() fyne.Resource {
	switch {
	case l.fija:
		return tema.Mono
	case l.cursiva && (l.negrita || l.titulo):
		return tema.NegraCursiva
	case l.cursiva:
		return tema.Cursiva
	case l.titulo:
		return tema.SemiNegra
	case l.negrita:
		return tema.Negra
	}
	return tema.Regular
}

// Lo que cambia la letra de un trozo respecto a la de su renglón, y cuánto sube o baja, en em.
const (
	letraFija   = 0.9
	letraDeNota = 0.72
	subeNota    = 0.36
	bajaNota    = 0.14
)

func (l letraDeTrozo) escala() float32 {
	switch {
	case l.sube != 0:
		return letraDeNota
	case l.fija:
		return letraFija
	}
	return 1
}

// tramoDeLetra es texto seguido con la misma letra y el mismo enlace, hasta esa runa.
type tramoDeLetra struct {
	hasta  int
	letra  letraDeTrozo
	enlace *motor.AdondeLleva
}

// textoLeido es el texto de un bloque.
type textoLeido struct {
	runas  []rune
	tramos []tramoDeLetra
	// alReves: tiene letras que se leen de derecha a izquierda.
	alReves bool
	// cola es dónde empieza lo que va pegado al otro borde, el número de un índice; -1, nada.
	cola int
}

// leerTrozos junta los de un bloque. El tabulador de un índice separa el número de su página;
// los demás, como los otros signos que no se ven, son un espacio.
func leerTrozos(trozos []motor.TrozoRefluido, base letraDeTrozo, indice, codigo bool) *textoLeido {
	t := &textoLeido{cola: -1}
	for _, z := range trozos {
		for _, r := range z.Texto {
			switch {
			case r == '\t' && indice:
				t.cola = len(t.runas) + 1
			case r == '\t' && codigo:
				t.runas = append(t.runas, ' ', ' ', ' ')
				r = ' '
			case r != '\n' && (unicode.IsControl(r) || r == '\u2028' || r == '\u2029'):
				r = ' '
			}
			t.runas = append(t.runas, r)
			t.alReves = t.alReves || deDerechaAIzquierda(r)
		}
		l := base
		l.negrita, l.cursiva = l.negrita || z.Negrita, l.cursiva || z.Cursiva
		l.fija, l.sube = l.fija || z.AnchoFijo, z.Sube
		if k := len(t.tramos) - 1; k >= 0 && t.tramos[k].letra == l && mismoEnlace(t.tramos[k].enlace, z.Enlace) {
			t.tramos[k].hasta = len(t.runas)
		} else {
			t.tramos = append(t.tramos, tramoDeLetra{len(t.runas), l, z.Enlace})
		}
	}
	return t
}

func mismoEnlace(a, b *motor.AdondeLleva) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// primeraFuerte dice hacia dónde se lee la primera letra; sin ninguna, no se sabe.
func (t *textoLeido) primeraFuerte() (alReves, hay bool) {
	for _, r := range t.runas {
		if unicode.IsLetter(r) {
			return deDerechaAIzquierda(r), true
		}
	}
	return false, false
}

// porLetras recorre [desde, hasta) por tramos de una sola letra.
func (t *textoLeido) porLetras(desde, hasta int, f func(ini, fin int, x tramoDeLetra)) {
	k, _ := slices.BinarySearchFunc(t.tramos, desde+1, func(x tramoDeLetra, n int) int { return cmp.Compare(x.hasta, n) })
	for ; k < len(t.tramos) && desde < hasta; k++ {
		fin := min(t.tramos[k].hasta, hasta)
		if fin > desde {
			f(desde, fin, t.tramos[k])
			desde = fin
		}
	}
}

// medidor sabe cuánto ocupa cada palabra, en em: al cambiar el tamaño de la letra o el ancho de
// la columna no hay que volver a medir nada.
type medidor struct{ anchos map[anchoDe]float32 }

type anchoDe struct {
	texto string
	cara  fyne.Resource
}

const (
	// letraDeMedir es a la que se mide: grande, para que el redondeo no cuente.
	letraDeMedir float32 = 64
	// palabrasMedidas es cuántas se guardan.
	palabrasMedidas = 1 << 16
	// casiCabe es lo que se sale al sumar lo que se midió por separado.
	casiCabe = 0.05
)

func (m *medidor) em(texto string, cara fyne.Resource) float32 {
	k := anchoDe{texto, cara}
	w, ok := m.anchos[k]
	if !ok {
		if m.anchos == nil || len(m.anchos) >= palabrasMedidas {
			m.anchos = map[anchoDe]float32{}
		}
		w = ui.MedirConCara(texto, tema.Escalon{Tam: letraDeMedir}, cara).Width / letraDeMedir
		m.anchos[k] = w
	}
	return w
}

// de es lo que ocupa [desde, hasta) con la letra de ese tamaño.
func (m *medidor) de(t *textoLeido, desde, hasta int, tam float32) (w float32) {
	t.porLetras(desde, hasta, func(ini, fin int, x tramoDeLetra) {
		w += m.em(string(t.runas[ini:fin]), x.letra.cara()) * x.letra.escala() * tam
	})
	return w
}

// trazo es lo que se pinta de una vez en un renglón.
type trazo struct {
	desde, hasta int
	x, ancho     float32
	letra        letraDeTrozo
	alReves      bool
	enlace       *motor.AdondeLleva
}

// renglon son las runas [desde, hasta) de su texto, y dónde van.
type renglon struct {
	desde, hasta int
	y            float32
	trazos       []trazo
}

// palabra es lo que no se parte: hasta el blanco, y con él.
type palabra struct{ desde, fin, hasta int }

// palabras parte [desde, hasta) por donde se puede pasar al renglón siguiente.
func (t *textoLeido) palabras(desde, hasta int) (out []palabra) {
	var s segmenter.Segmenter
	s.Init(t.runas[desde:hasta])
	for it := s.LineIterator(); it.Next(); {
		l := it.Line()
		p := palabra{desde: desde + l.Offset, hasta: desde + l.Offset + len(l.Text)}
		p.fin = p.hasta
		for p.fin > p.desde && unicode.IsSpace(t.runas[p.fin-1]) {
			p.fin--
		}
		out = append(out, p)
	}
	return out
}

// lineas son los trozos entre un salto y otro.
func (t *textoLeido) lineas() (out [][2]int) {
	fin := len(t.runas)
	if t.cola >= 0 {
		fin = t.cola - 1
	}
	desde := 0
	for i := range fin {
		if t.runas[i] == '\n' {
			out = append(out, [2]int{desde, i})
			desde = i + 1
		}
	}
	return append(out, [2]int{desde, fin})
}

// partir reparte el texto en renglones de ese ancho. Una palabra que no cabe ni sola se corta.
func (m *medidor) partir(t *textoLeido, tam, cabe float32) (out []renglon) {
	cabe += casiCabe
	for _, l := range t.lineas() {
		ini, fin, usado, blanco := l[0], l[0], float32(0), float32(0)
		cerrar := func(sigue int) {
			out = append(out, renglon{desde: ini, hasta: fin})
			ini, fin, usado, blanco = sigue, sigue, 0, 0
		}
		for _, p := range t.palabras(l[0], l[1]) {
			w := m.de(t, p.desde, p.fin, tam)
			if fin > ini && usado+blanco+w > cabe {
				cerrar(p.desde)
			}
			for corte := p.desde; w > cabe; w = m.de(t, corte, p.fin, tam) {
				if corte = m.corte(t, corte, p.fin, tam, cabe); corte >= p.fin {
					break
				}
				fin = corte
				cerrar(corte)
			}
			usado, fin = usado+blanco+w, max(p.fin, ini)
			blanco = m.blanco(t, p, tam)
		}
		cerrar(l[1])
	}
	return out
}

// blanco es lo que ocupa el de detrás de una palabra. Entre dos que no son latinas sale de su
// letra, que no es la de la interfaz, y no mide lo mismo: se mide entre dos de las suyas.
func (m *medidor) blanco(t *textoLeido, p palabra, tam float32) (w float32) {
	const ultimaLatina = '\u024f'
	k := p.fin - 1
	for k >= p.desde && (t.runas[k] <= ultimaLatina || !unicode.IsLetter(t.runas[k])) {
		k--
	}
	if k < p.desde {
		return m.de(t, p.fin, p.hasta, tam)
	}
	t.porLetras(k, k+1, func(_, _ int, x tramoDeLetra) {
		suya, cara := string(t.runas[k]), x.letra.cara()
		w = (m.em(suya+string(t.runas[p.fin:p.hasta])+suya, cara) - 2*m.em(suya, cara)) * x.letra.escala() * tam
	})
	return w
}

// corte es hasta dónde cabe una palabra, sin separar una letra de su acento.
func (m *medidor) corte(t *textoLeido, desde, hasta int, tam, cabe float32) int {
	var s segmenter.Segmenter
	s.Init(t.runas[desde:hasta])
	usado, corte := float32(0), desde
	for it := s.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		fin := desde + g.Offset + len(g.Text)
		usado += m.de(t, desde+g.Offset, fin, tam)
		if usado > cabe && corte > desde {
			return corte
		}
		corte = fin
	}
	return corte
}

// trazar coloca lo que se pinta de un renglón, desde x, y dice hasta dónde llega.
func (m *medidor) trazar(t *textoLeido, r *renglon, desde, hasta int, x, tam float32, alReves bool) float32 {
	poner := func(ini, fin int, l tramoDeLetra, rev bool) {
		w := ui.MedirConCara(string(t.runas[ini:fin]), tema.Escalon{Tam: tam * l.letra.escala()}, l.letra.cara()).Width
		r.trazos = append(r.trazos, trazo{ini, fin, x, w, l.letra, rev, l.enlace})
		x += w
	}
	if !alReves && !t.alReves {
		t.porLetras(desde, hasta, func(ini, fin int, l tramoDeLetra) { poner(ini, fin, l, false) })
		return x
	}
	for _, s := range ordenVisual(t.runas[desde:hasta], alReves) {
		type parte struct {
			ini, fin int
			l        tramoDeLetra
		}
		var partes []parte
		t.porLetras(desde+s.desde, desde+s.hasta, func(ini, fin int, l tramoDeLetra) {
			for s.alReves && ini < fin {
				k := t.mismaEscritura(ini, fin)
				partes = append(partes, parte{ini, k, l})
				ini = k
			}
			if ini < fin {
				partes = append(partes, parte{ini, fin, l})
			}
		})
		if s.alReves {
			slices.Reverse(partes)
		}
		for _, q := range partes {
			poner(q.ini, q.fin, q.l, s.alReves)
		}
	}
	return x
}

// mismaEscritura es hasta dónde siguen, desde ini, solo letras o solo signos: los signos salen de
// la cara de la interfaz y las letras de la de reserva, y Fyne pinta cada cara detrás de la
// anterior, de izquierda a derecha, vayan hacia donde vayan.
func (t *textoLeido) mismaEscritura(ini, fin int) int {
	letras, sabido := false, false
	for k := ini; k < fin; k++ {
		r := t.runas[k]
		if unicode.IsSpace(r) || unicode.In(r, unicode.Mn, unicode.Cf) {
			continue
		}
		if s := deDerechaAIzquierda(r); !sabido {
			letras, sabido = s, true
		} else if s != letras {
			return k
		}
	}
	return fin
}

// sentido es texto seguido que se lee hacia el mismo lado.
type sentido struct {
	desde, hasta int
	alReves      bool
}

// ordenVisual son los sentidos de un renglón, de izquierda a derecha en la pantalla. La
// biblioteca los da en el orden en que se leen.
func ordenVisual(rs []rune, alReves bool) []sentido {
	const deIzquierda = "\u200e" // obliga: sin ella manda la primera letra del renglón
	antes, dir := deIzquierda, bidi.LeftToRight
	if alReves {
		antes, dir = "", bidi.RightToLeft
	}
	var p bidi.Paragraph
	if _, err := p.SetString(antes+string(rs), bidi.DefaultDirection(dir)); err != nil {
		return []sentido{{0, len(rs), alReves}}
	}
	o, err := p.Order()
	if err != nil {
		return []sentido{{0, len(rs), alReves}}
	}
	var out []sentido
	sobra := len([]rune(antes))
	for i := range o.NumRuns() {
		x := o.Run(i)
		ini, fin := x.Pos()
		if s := (sentido{max(ini-sobra, 0), fin + 1 - sobra, x.Direction() == bidi.RightToLeft}); s.hasta > s.desde {
			out = append(out, s)
		}
	}
	if alReves {
		slices.Reverse(out)
		return out
	}
	return gruposAlReves(rs, out)
}

// gruposAlReves da la vuelta, en un renglón que se lee de izquierda a derecha, a lo que va al
// revés junto con los números que lleve en medio o detrás.
func gruposAlReves(rs []rune, en []sentido) (out []sentido) {
	for i := 0; i < len(en); {
		if !en[i].alReves {
			out = append(out, en[i])
			i++
			continue
		}
		grupo := []sentido{en[i]}
		for i++; i < len(en) && !en[i].alReves; i++ {
			n := en[i]
			cifras := numeroDelante(rs[n.desde:n.hasta])
			if cifras > 0 {
				grupo = append(grupo, sentido{n.desde, n.desde + cifras, false})
			}
			if n.desde+cifras < n.hasta || i+1 == len(en) {
				en[i].desde += cifras
				break
			}
			i++
			grupo = append(grupo, en[i])
		}
		slices.Reverse(grupo)
		out = append(out, grupo...)
	}
	return slices.DeleteFunc(out, func(s sentido) bool { return s.hasta <= s.desde })
}

// numeroDelante es cuánto ocupa el número con el que empieza, si empieza por uno.
func numeroDelante(rs []rune) (n int) {
	for i, r := range rs {
		switch {
		case unicode.IsDigit(r):
			n = i + 1
		case unicode.IsLetter(r):
			return n
		}
	}
	return n
}

// marcaAlReves rodea lo que se lee de derecha a izquierda: Fyne conforma de izquierda a derecha
// y, sin ella, el punto final se iría al otro lado.
const marcaAlReves = "\u200f"

// escrito es lo que se le da a Fyne para pintar un trazo.
func (z trazo) escrito(t *textoLeido) string {
	s := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		return r
	}, string(t.runas[z.desde:z.hasta]))
	if z.alReves {
		return marcaAlReves + s + marcaAlReves
	}
	return s
}
