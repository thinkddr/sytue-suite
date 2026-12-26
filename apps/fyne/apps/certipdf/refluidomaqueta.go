// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Una página de «Leer en una columna», colocada: de sus bloques a una lista de piezas con su
// sitio. No hay aquí ningún objeto de Fyne; se montan los de las que se ven (refluidohoja.go).

type claseDePieza uint8

const (
	piezaTexto claseDePieza = iota
	piezaFigura
	// piezaTabla es una más ancha que la columna, que se desplaza dentro de su caja.
	piezaTabla
	// piezaReconocer es el botón del OCR, junto a la foto de una hoja.
	piezaReconocer
	// Las demás son adornos: van debajo y no se leen.
	piezaRaya
	piezaFilo
	piezaCelda
	piezaCabecera
)

func (c claseDePieza) adorno() bool { return c >= piezaRaya }

// pieza es algo colocado en una página de la columna.
type pieza struct {
	clase             claseDePieza
	x, y, ancho, alto float32
	// pagina es la suya, desde 1, y orden, su turno entre las que se leen de ella; -1, un adorno
	// o lo que no es del documento.
	pagina int
	orden  int
	bloque *motor.BloqueRefluido

	texto     *textoLeido
	renglones []renglon
	// tam es el de la letra y linea, lo que mide un renglón.
	tam, linea float32
	alReves    bool
	// rotulo es el signo de una lista, y rotuloX, dónde va.
	rotulo  string
	rotuloX float32
	// tenue: no es del documento.
	tenue bool
	// dibujo es lo que mide el recorte de una figura, que puede ser menos que su caja.
	dibujo fyne.Size

	// dentro son las piezas de una tabla que se desplaza; anchoDentro, lo que mide, y corrida, lo
	// que se ha corrido. en es la tabla en la que está.
	dentro               []*pieza
	anchoDentro, corrida float32
	en                   *pieza
	// alLado: empieza una celda que no es la primera de su fila.
	alLado bool
}

// Las medidas de la columna, en em de la letra corriente si no se dice otra cosa.
const (
	anchoColumna = 36
	altoRenglon  = 1.55
	altoTitulo   = 1.3
	entreBloques = 0.75
	antesTitulo  = 1.2 // de su letra
	trasTitulo   = 0.4 // de su letra
	entrePuntos  = 0.3
	aireRotulo   = 0.5
	topeRotulo   = 4
	sangriaCita  = 1
	letraMenor   = 0.92 // la de una tabla o un pie, si no dice la suya
	tamMinimo    = 0.75
	tamMaximo    = 2.2
	// pixelesPorPunto: a tamaño natural, un punto son 4/3 de píxel.
	pixelesPorPunto = 96.0 / 72
)

// cuerpoColumna es la letra de la columna al 100 %: la de la interfaz sin clase.
var cuerpoColumna = tema.TextoRaiz.Tam

// maqueta coloca una página.
type maqueta struct {
	m *medidor
	// cuerpo es lo que mide un em.
	cuerpo float32
	// numero es el de la página, y alReves, que se lee de derecha a izquierda.
	numero  int
	alReves bool
	// deLaHoja es una caja del PDF como se ve en su página.
	deLaHoja func(caja [4]float64) CajaSVG

	piezas []*pieza
	y      float32
	// sep es lo que hay que dejar antes de lo siguiente, y minimo, hasta dónde llega el signo de
	// un punto que no empieza por texto.
	sep, minimo float32
	// signo es el de una lista que todavía no se ha escrito.
	signo *signoDeLista
}

// contexto es lo que un bloque hereda del que lo lleva.
type contexto struct {
	x, ancho float32
	letra    letraDeTrozo
	tam      float64
	codigo   bool
}

func (c contexto) mas(sangria float32, alReves bool) contexto {
	if !alReves {
		c.x += sangria
	}
	c.ancho = max(c.ancho-sangria, 1)
	return c
}

// signoDeLista es el rótulo que va a un lado del primer renglón de su punto. c es el de la lista.
type signoDeLista struct {
	texto   string
	sangria float32
	c       contexto
}

// conDibujo es lo que se enseña recortado de la hoja si no trae texto, y sinDibujo, lo que vacío
// no es nada. De lo que no se conoce, si no trae nada, también se enseña el recorte.
var (
	conDibujo = []string{"Figure", "Form", "Formula"}
	sinDibujo = []string{
		"P", "H", "H1", "H2", "H3", "H4", "H5", "H6", "L", "LI", "LBody", "Lbl", "TOC", "TOCI", "Table", "THead", "TBody", "TFoot",
		"TR", "TH", "TD", "Caption", "BlockQuote", "Code", "Note", "Div", "Sect", "Part", "Art", "Document", "Span",
	}
)

func (q *maqueta) dejar(em float32) { q.sep = max(q.sep, em) }

func (q *maqueta) separar() {
	if q.y > 0 {
		q.y += q.sep
	}
	q.sep = 0
}

// poner coloca una pieza debajo de lo que hay.
func (q *maqueta) poner(z *pieza) *pieza {
	q.separar()
	z.y = q.y
	q.y = max(q.y+z.alto, q.minimo)
	q.piezas = append(q.piezas, z)
	return z
}

func (q *maqueta) bloques(bs []motor.BloqueRefluido, c contexto) {
	for i := range bs {
		q.bloque(&bs[i], c)
	}
}

func (q *maqueta) bloque(b *motor.BloqueRefluido, c contexto) {
	if b.Tam != 0 {
		c.tam = min(max(b.Tam, tamMinimo), tamMaximo)
	}
	titulo := strings.HasPrefix(b.Tipo, "H") && len(b.Tipo) < 3
	switch {
	case titulo:
		q.dejar(antesTitulo * q.cuerpo * float32(c.tam))
		c.letra.titulo = true
		q.sencillo(b, c)
		q.dejar(trasTitulo * q.cuerpo * float32(c.tam))
		return
	case b.Tipo == "L":
		q.lista(b, c)
	case b.Tipo == "LI":
		q.punto(b, c, q.sangriaDe([]motor.BloqueRefluido{*b}))
	case b.Tipo == "TOCI":
		q.sencillo(b, c)
		return
	case b.Tipo == "Table":
		q.tabla(b, c)
	case b.Tipo == "BlockQuote":
		q.cita(b, c)
	case b.Tipo == "Code":
		c.letra.fija, c.codigo = true, true
		q.sencillo(b, c)
	case len(b.Trozos) == 0 && !slices.Contains(sinDibujo, b.Tipo) && (len(b.Bloques) == 0 || slices.Contains(conDibujo, b.Tipo)):
		q.figura(b, c)
		q.bloques(b.Bloques, c)
	default:
		if (b.Tipo == "Caption" || b.Tipo == "Note") && b.Tam == 0 {
			c.tam = letraMenor
		}
		q.sencillo(b, c)
	}
	q.dejar(entreBloques * q.cuerpo)
}

// sencillo es el texto de un bloque y, detrás, los que lleve dentro.
func (q *maqueta) sencillo(b *motor.BloqueRefluido, c contexto) {
	if len(b.Trozos) > 0 {
		q.parrafo(b, c)
		q.dejar(entrePuntos * q.cuerpo)
	}
	q.bloques(b.Bloques, c)
}

// seLeeAlReves: en una página que va de derecha a izquierda, un párrafo en latín no lo hace; y
// en una que no, manda su primera letra.
func (q *maqueta) seLeeAlReves(t *textoLeido) bool {
	if q.alReves {
		_, hay := t.primeraFuerte()
		return t.alReves || !hay
	}
	alReves, _ := t.primeraFuerte()
	return alReves
}

func (q *maqueta) parrafo(b *motor.BloqueRefluido, c contexto) *pieza {
	t := leerTrozos(b.Trozos, c.letra, b.Tipo == "TOCI", c.codigo)
	z := q.texto(t, c)
	z.bloque = b
	return z
}

// texto coloca un texto, con el signo de su lista si es lo primero de su punto.
func (q *maqueta) texto(t *textoLeido, c contexto) *pieza {
	z := &pieza{clase: piezaTexto, texto: t, x: c.x, ancho: c.ancho, alReves: q.seLeeAlReves(t)}
	z.tam = q.queQuepa(t, float32(c.tam)*q.cuerpo, c.ancho)
	z.linea = z.tam * altoRenglon
	if c.letra.titulo {
		z.linea = z.tam * altoTitulo
	}
	cola := float32(0)
	if t.cola >= 0 {
		cola = min(q.m.de(t, t.cola, len(t.runas), z.tam), c.ancho/2)
	}
	hueco := cola
	if cola > 0 {
		hueco += q.cuerpo
	}
	z.renglones = q.m.partir(t, z.tam, max(c.ancho-hueco, 1))
	if s := q.signo; s != nil {
		q.signo = nil
		q.conSigno(z, s)
	}
	for i := range z.renglones {
		r := &z.renglones[i]
		r.y = float32(i) * z.linea
		llega := q.m.trazar(t, r, r.desde, r.hasta, 0, z.tam, z.alReves)
		if z.alReves {
			r.correr(c.ancho - llega)
		}
	}
	if t.cola >= 0 {
		r := &z.renglones[len(z.renglones)-1]
		n := len(r.trazos)
		llega := q.m.trazar(t, r, t.cola, len(t.runas), 0, z.tam, z.alReves)
		r.hasta = len(t.runas)
		if !z.alReves {
			for k := n; k < len(r.trazos); k++ {
				r.trazos[k].x += c.ancho - llega
			}
		}
	}
	for i := range z.renglones {
		z.renglones[i].correr(c.x - z.x)
	}
	z.alto = float32(len(z.renglones)) * z.linea
	return q.poner(z)
}

func (r *renglon) correr(dx float32) {
	for i := range r.trazos {
		r.trazos[i].x += dx
	}
}

// queQuepa encoge un titular hasta que quepa su palabra más larga, sin bajar de la letra
// corriente: partido por la mitad de una palabra se lee peor que algo más pequeño.
func (q *maqueta) queQuepa(t *textoLeido, tam, ancho float32) float32 {
	if tam <= q.cuerpo {
		return tam
	}
	larga, _ := q.m.anchoDe(t, 1)
	if larga*tam > ancho {
		return max(ancho/larga, q.cuerpo)
	}
	return tam
}

// anchoDe es lo que ocupa su palabra más larga, y lo que ocupa sin partir.
func (m *medidor) anchoDe(t *textoLeido, tam float32) (minimo, entero float32) {
	for _, l := range t.lineas() {
		usado, blanco := float32(0), float32(0)
		for _, p := range t.palabras(l[0], l[1]) {
			w := m.de(t, p.desde, p.fin, tam)
			usado += blanco + w
			minimo, blanco = max(minimo, w), m.blanco(t, p, tam)
		}
		entero = max(entero, usado)
	}
	return minimo, entero
}

// ---- Listas y citas ----

// sangriaDe es la de los puntos de una lista: la de su signo más ancho.
func (q *maqueta) sangriaDe(puntos []motor.BloqueRefluido) float32 {
	ancho := float32(0)
	for _, b := range puntos {
		if w := q.m.em(b.Rotulo, tema.Regular); w <= topeRotulo {
			ancho = max(ancho, w)
		}
	}
	return max(ancho+aireRotulo, 1.5) * q.cuerpo
}

func (q *maqueta) lista(b *motor.BloqueRefluido, c contexto) {
	sangria := q.sangriaDe(b.Bloques)
	for i := range b.Bloques {
		if li := &b.Bloques[i]; li.Tipo == "LI" {
			q.punto(li, c, sangria)
		} else {
			q.bloque(li, c.mas(sangria, q.alReves))
		}
	}
}

// punto es uno de una lista. Un signo más ancho que su tope es texto, y va con él.
func (q *maqueta) punto(b *motor.BloqueRefluido, c contexto, sangria float32) {
	if b.Tam != 0 {
		c.tam = min(max(b.Tam, tamMinimo), tamMaximo)
	}
	q.signoAlLado()
	dentro := c.mas(sangria, q.alReves)
	switch {
	case b.Rotulo == "":
	case q.m.em(b.Rotulo, tema.Regular) > topeRotulo:
		q.texto(leerTrozos([]motor.TrozoRefluido{{Texto: b.Rotulo}}, c.letra, false, false), dentro).bloque = b
	default:
		q.signo = &signoDeLista{b.Rotulo, sangria, c}
	}
	q.sencillo(b, dentro)
	q.soloSigno()
}

// conSigno ensancha la pieza para que lleve el signo a su lado.
func (q *maqueta) conSigno(z *pieza, s *signoDeLista) {
	z.rotulo = s.texto
	aire := aireRotulo * q.cuerpo
	if q.alReves {
		z.ancho = s.c.x + s.c.ancho - z.x
		z.rotuloX = z.ancho - s.sangria + aire
		return
	}
	z.ancho += z.x - s.c.x
	z.x = s.c.x
	z.rotuloX = max(s.sangria-aire-q.m.em(s.texto, tema.Regular)*z.tam, 0)
}

// soloSigno escribe el de un punto que no lleva nada más.
func (q *maqueta) soloSigno() {
	if s := q.signo; s != nil {
		q.texto(&textoLeido{cola: -1}, s.c.mas(s.sangria, q.alReves)).orden = -1
	}
}

// signoAlLado escribe el de un punto que no empieza por texto, a la altura de lo que venga.
func (q *maqueta) signoAlLado() {
	antes, sep := q.y, q.sep
	q.soloSigno()
	q.y, q.sep, q.minimo = antes, sep, q.y
}

func (q *maqueta) cita(b *motor.BloqueRefluido, c contexto) {
	filo := &pieza{clase: piezaFilo, x: c.x, ancho: tema.Espacio(0.75)}
	if q.alReves {
		filo.x = c.x + c.ancho - filo.ancho
	}
	k := len(q.piezas)
	q.sencillo(b, c.mas(sangriaCita*q.cuerpo, q.alReves))
	if len(q.piezas) > k {
		filo.y = q.piezas[k].y
		filo.alto = q.y - filo.y
		q.piezas = append(q.piezas, filo)
	}
}

// ---- Lo que no es texto ----

// figura es un recorte de la página, a su tamaño y nunca más ancho que la columna.
func (q *maqueta) figura(b *motor.BloqueRefluido, c contexto) {
	caja := q.deLaHoja(b.Caja)
	if caja.Ancho <= 0 || caja.Alto <= 0 {
		return
	}
	escala := float32(pixelesPorPunto) * q.cuerpo / cuerpoColumna
	if w := float32(caja.Ancho) * escala; w > c.ancho {
		escala *= c.ancho / w
	}
	q.signoAlLado()
	z := &pieza{clase: piezaFigura, bloque: b, x: c.x, dibujo: fyne.NewSize(float32(caja.Ancho)*escala, float32(caja.Alto)*escala)}
	z.ancho, z.alto = ui.SueloTactil(z.dibujo.Width), ui.SueloTactil(z.dibujo.Height)
	if q.alReves {
		z.x = c.x + c.ancho - z.ancho
	}
	q.poner(z)
}

// ---- La página ----

// pagina coloca una entera: si no es la primera, detrás de una raya con su rótulo.
func (q *maqueta) pagina(pag *motor.PaginaRefluida, ancho float32, rotulo string) (piezas []*pieza, alto float32) {
	c := contexto{ancho: ancho, tam: 1}
	if rotulo != "" {
		q.poner(&pieza{clase: piezaRaya, ancho: ancho, alto: tema.Borde})
		q.sep = 0.4 * q.cuerpo
		q.nota(rotulo, c)
		q.sep = 1.2 * q.cuerpo
	}
	q.bloques(pag.Bloques, c)
	return q.terminar()
}

// nota es un texto de la interfaz entre los del documento.
func (q *maqueta) nota(texto string, c contexto) {
	c.tam = 0.8
	z := q.texto(leerTrozos([]motor.TrozoRefluido{{Texto: texto}}, letraDeTrozo{}, false, false), c)
	z.orden, z.tenue = -1, true
}

// terminar numera lo que se lee y dice cuánto mide todo.
func (q *maqueta) terminar() ([]*pieza, float32) {
	n := 0
	var numerar func(zs []*pieza, en *pieza)
	numerar = func(zs []*pieza, en *pieza) {
		for _, z := range zs {
			z.en, z.pagina = en, q.numero
			switch {
			case z.clase == piezaTabla:
				z.orden = -1
				numerar(z.dentro, z)
			case z.clase.adorno() || z.orden < 0 || z.clase == piezaReconocer:
				z.orden = -1
			default:
				z.orden = n
				n++
			}
		}
	}
	numerar(q.piezas, nil)
	return q.piezas, q.y
}

// dicho es lo que dice una pieza de texto, con el signo de su lista.
func (z *pieza) dicho() string {
	s := string(z.texto.runas)
	if z.rotulo == "" {
		return s
	}
	return strings.TrimSpace(z.rotulo + " " + s)
}
