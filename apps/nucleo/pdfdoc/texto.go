// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
	"git.sytue.eu/sytue/one/apps/nucleo/silabas"
)

// Alineacion de un párrafo. «Justificado» NO existe: con Identity-H el operador Tw no
// actúa (solo vale para el código de un byte 32), y repartir el espacio a mano pide
// partir cada Tj. ponytail: se alinea a la izquierda; justificar cuando un cliente lo pida.
type Alineacion int

const (
	Izquierda Alineacion = iota
	Centro
	Derecha
)

// Fragmento es un tramo de texto con su formato de carácter.
type Fragmento struct {
	Texto                                string
	Negrita, Cursiva, Subrayado, Tachado bool
	Color                                string // «RRGGBB»; vacío = negro (azul y subrayado si es un enlace)
	Enlace                               string // destino saliente; solo http, https, mailto y tel
	Destino                              string // en lugar de Enlace, el de un bloque de este documento
	Liso                                 bool   // un enlace que se ve como su texto, sin el azul ni la raya
	Idioma                               string // BCP 47 del tramo si no es el del documento

	Tam     float64 // cuerpo propio en puntos; 0 = el del párrafo
	Familia Familia
	Fondo   string // «RRGGBB» del resaltado; vacío = sin él
	Borde   Borde  // el que lo rodea, uno por renglón
	Indice  int    // 1 = superíndice, -1 = subíndice

	Espaciado  float64 // puntos de más entre letra y letra; negativo, de menos
	Versalitas bool    // las minúsculas, como mayúsculas más pequeñas

	Contorno efectos.Contorno // los del texto decorativo, en puntos
	Sombra   efectos.Sombra

	Raya         efectos.Raya // la del subrayado
	TachadoDoble bool

	Guiones string // el idioma en el que se dividen sus palabras al final del renglón; vacío, no se dividen

	Imagen *Imagen // en el renglón, sobre la línea base, en lugar de Texto
	Nota   int     // la llamada a esa nota de un Flujo; la primera es la 1
}

// Familia es la letra de un tramo, de las que se incrustan en un PDF.
type Familia int

const (
	FamiliaDocumento Familia = iota // la de los documentos (Figtree)
	FamiliaPalo                     // Liberation Sans, con las métricas de Arial
	FamiliaRemate                   // Liberation Serif, con las de Times New Roman
	FamiliaFija                     // JetBrains Mono, con los avances de Courier New
)

// pila son las fuentes de la familia, en orden de preferencia.
func (f Familia) pila(negrita, cursiva bool) []*pdffuente.Fuente {
	serie := pdffuente.Pila(negrita, cursiva)
	switch f {
	case FamiliaPalo:
		return []*pdffuente.Fuente{serie[1], serie[0]}
	case FamiliaRemate:
		return append([]*pdffuente.Fuente{pdffuente.Serif(negrita, cursiva)}, serie...)
	case FamiliaFija:
		return append([]*pdffuente.Fuente{pdffuente.Fija()}, serie...)
	case FamiliaDocumento:
	}
	return serie
}

// Parrafo es un bloque de texto con ajuste de línea por palabras.
type Parrafo struct {
	Fragmentos []Fragmento
	Rol        string  // "" = P; «H1»…«H6» para encabezados (la etiqueta se normaliza, el tamaño no)
	Tam        float64 // cuerpo en puntos; 0 = 11
	Alinear    Alineacion
	Sangria    float64 // margen izquierdo extra en puntos
	Despues    float64 // espacio tras el párrafo
	Cita       bool    // BlockQuote con barra lateral
	Marca      string  // rótulo del elemento en una lista ordenada («c)»); "" = la cuenta, en cifras
}

type glifo struct {
	g      uint16
	r      rune
	blando bool // detrás hay un guion opcional
}

// estilo es lo que comparten las piezas de un fragmento: el elemento de estructura que
// posee su contenido marcado y cómo se pintan.
type estilo struct {
	owner      *Elem
	color      [3]float64
	conColor   bool
	subr, tach bool
	enlace     *enlace
	tam        float64 // el del tramo; 0 = el del párrafo
	sube       float64 // de un índice, sobre la línea base
	fondo      string
	borde      Borde
	fuente     *pdffuente.Fuente // la primera de su pila: la que da el alto de la línea
	nota       int               // la que llama
	negrita    bool
	cursiva    bool
	espaciado  float64
	guiones    string
	contorno   efectos.Contorno
	sombra     efectos.Sombra
	raya       efectos.Raya // la de subr
	doble      bool         // tach son dos rayas
}

// indice hace de él un <sup> (1) o un <sub> (-1) del editor web: el 75 %, y medio o un cuarto de él.
func (e *estilo) indice(cual int, tam float64) {
	if cual == 0 {
		return
	}
	e.tam = e.cuerpo(tam) * 0.75
	e.sube = e.tam / 2
	if cual < 0 {
		e.sube = -e.tam / 4
	}
}

// parteVersalitas es lo que miden de una mayúscula, en un navegador que las hace él.
const parteVersalitas = 0.7

// avance es lo que mide una letra de ese ancho, en milésimas, con lo que la separa de la siguiente.
func (e *estilo) avance(milesimas int, tam float64) float64 {
	return float64(milesimas)*e.cuerpo(tam)/1000 + e.espaciado
}

// cuerpo es el tamaño de lo que lleva este estilo en un párrafo de ese cuerpo.
func (e *estilo) cuerpo(tam float64) float64 { return cmp.Or(e.tam, tam) }

// pieza es un tramo sin espacios de una sola cara; una palabra puede ser varias piezas si
// parte de sus letras salen de la fuente de reserva. Sin cara es una imagen o, sin ella, un hueco.
type pieza struct {
	cara    *caraUsada
	img     *imagenLay
	est     *estilo
	glifos  []glifo
	ancho   float64
	espacio bool
	salto   bool
	guion   bool    // el que se enseña donde se parte una palabra: no está escrito
	final   bool    // espacio añadido al final de una línea que continúa: no se subraya ni cuenta
	extra   float64 // lo que se ensancha un espacio para justificar la línea
}

type linea struct {
	piezas []pieza
	ancho  float64
	corte  bool // la acaba un salto puesto a mano: no se justifica

	// Al lado de algo que flota: lo que entra y lo que cabe en ella, lo que baja si a la altura en la que
	// tocaba no cabe nada, y las imágenes que flotan desde ella.
	rodea             bool
	entra, cabe, baja float64
	flotan            []imagenPuesta
}

const interlineado = 1.4

// Parrafo maqueta y pinta un párrafo, paginando línea a línea.
func (d *Doc) Parrafo(p Parrafo) {
	d.listas = nil
	padre := d.contenedor()
	if p.Cita {
		padre = d.nuevo("BlockQuote", padre, true)
		p.Sangria += 18
	}
	tipo := "P"
	if strings.HasPrefix(p.Rol, "H") {
		tipo = d.tipoCabecera(p.Rol)
	}
	d.escribir(padre, tipo, p, nil)
}

// marcador es la etiqueta (Lbl) de un elemento de lista, colgada a la izquierda.
type marcador struct {
	lbl *Elem
	txt string
	x   float64
}

type nivelLista struct {
	l, lbody *Elem
	ordenada bool
	n        int
}

const sangriaLista = 18.0

// ItemLista escribe un elemento de lista de un nivel (0 = el primero). La estructura
// L › LI › (Lbl, LBody) se arma sola a partir de la lista plana: un nivel más hondo anida
// su L dentro del LBody del elemento anterior.
func (d *Doc) ItemLista(nivel int, ordenada bool, p Parrafo) {
	nivel = max(0, min(nivel, 8))
	lbl, lbody, n := d.elementoLista(nivel, ordenada)
	txt := "•"
	if ordenada {
		txt = strconv.Itoa(n) + "."
		if p.Marca != "" {
			txt = p.Marca
		}
	}
	mk := &marcador{lbl: lbl, txt: txt, x: Margin + p.Sangria + float64(nivel)*sangriaLista}
	p.Sangria += float64(nivel+1) * sangriaLista
	d.escribir(lbody, "P", p, mk)
}

// elementoLista abre un LI con su Lbl y su LBody en la lista de ese nivel, abriendo o cerrando
// las que hagan falta; n es su puesto en ella.
func (d *Doc) elementoLista(nivel int, ordenada bool) (lbl, lbody *Elem, n int) {
	if len(d.listas) > nivel+1 {
		d.listas = d.listas[:nivel+1]
	}
	if len(d.listas) == nivel+1 && d.listas[nivel].ordenada != ordenada {
		d.listas = d.listas[:nivel]
	}
	for len(d.listas) <= nivel {
		padre := d.contenedor()
		if n := len(d.listas); n > 0 {
			if d.listas[n-1].lbody == nil { // nivel intermedio sin elemento propio: uno vacío
				li := d.nuevo("LI", d.listas[n-1].l, true)
				d.listas[n-1].lbody = d.nuevo("LBody", li, true)
			}
			padre = d.listas[n-1].lbody
		}
		d.listas = append(d.listas, &nivelLista{l: d.nuevo("L", padre, true), ordenada: ordenada})
	}
	top := d.listas[nivel]
	top.n++
	li := d.nuevo("LI", top.l, true)
	lbl = d.nuevo("Lbl", li, true)
	top.lbody = d.nuevo("LBody", li, true)
	return lbl, top.lbody, top.n
}

// Regla dibuja una línea horizontal (un artefacto: no es contenido).
func (d *Doc) Regla() {
	d.listas = nil
	if d.y-12 < Margin {
		d.NuevaPagina()
	}
	d.y -= 6
	y := d.y
	d.artefacto(func(b *strings.Builder) {
		fmt.Fprintf(b, "q 0.6 G 0.75 w %s %s m %s %s l S Q\n", ftoa(Margin), ftoa(y), ftoa(PageW-Margin), ftoa(y))
	})
	d.y -= 6
}

func tieneTexto(frs []Fragmento) bool {
	for _, fr := range frs {
		if fr.Imagen != nil {
			return true
		}
		for _, r := range fr.Texto {
			if r != ' ' && r != '\t' && r != '\n' && !sinContenido(r) {
				return true
			}
		}
	}
	return false
}

func (d *Doc) escribir(padre *Elem, tipo string, p Parrafo, mk *marcador) {
	tam := p.Tam
	if tam == 0 {
		tam = 11
	}
	alto := tam * interlineado
	if !tieneTexto(p.Fragmentos) && mk == nil {
		d.y -= alto + p.Despues
		return
	}
	var pe *Elem
	var lineas []linea
	ancho := PageW - 2*Margin - p.Sangria
	if tieneTexto(p.Fragmentos) {
		pe = d.nuevo(tipo, padre, true)
		lineas = d.romper(d.piezas(p.Fragmentos, tam, pe), tam, ancho)
	} else {
		lineas = []linea{{}}
	}
	for i, l := range lineas {
		need := alto
		if i == 0 && tipo != "P" {
			need = alto * 3 // un encabezado no se queda solo al pie de la página
		}
		if d.y-need < Margin {
			d.NuevaPagina()
		}
		x := Margin + p.Sangria
		switch p.Alinear {
		case Izquierda:
			// x ya es el margen
		case Centro:
			x += (ancho - l.ancho) / 2
		case Derecha:
			x += ancho - l.ancho
		}
		base := d.y - tam*1.05
		if i == 0 && mk != nil {
			// Un rótulo ancho («xviii)») crece hacia la izquierda, como en el navegador.
			lbl := d.romper(d.piezas([]Fragmento{{Texto: mk.txt}}, tam, mk.lbl), tam, PageW)[0]
			d.pintar(lbl, min(mk.x, Margin+p.Sangria-lbl.ancho-2), base, tam)
		}
		if i < len(lineas)-1 {
			l = d.conEspacioFinal(l, tam)
		}
		d.pintar(l, x, base, tam)
		if p.Cita {
			top := d.y
			d.artefacto(func(b *strings.Builder) {
				fmt.Fprintf(b, "q 0.7 G 2 w %s %s m %s %s l S Q\n", ftoa(x-8), ftoa(top), ftoa(x-8), ftoa(top-alto))
			})
		}
		d.y -= alto
	}
	d.y -= p.Despues
}

// conEspacioFinal añade un espacio real al final de una línea que continúa en la
// siguiente: sin él un lector de pantalla junta la última palabra de una línea con la
// primera de la otra. No cuenta para el ancho (no mueve la alineación).
func (d *Doc) conEspacioFinal(l linea, tam float64) linea {
	n := len(l.piezas)
	if n == 0 || l.piezas[n-1].cara == nil {
		return l
	}
	u := l.piezas[n-1]
	f := u.cara.f
	g := f.Glifo(' ')
	if g == 0 {
		return l
	}
	w := float64(f.Avance(g)) * u.est.cuerpo(tam) / 1000
	out := l
	out.piezas = append(slices.Clone(l.piezas), pieza{cara: u.cara, est: u.est, glifos: []glifo{{g: g, r: ' '}}, ancho: w, espacio: true, final: true})
	return out
}

// piezas convierte los fragmentos en piezas, cada carácter con la primera fuente de la
// pila que lo trae. Un carácter que ninguna trae se sustituye por «?» y se cuenta. padre es
// el elemento (P, H1, Lbl…) que posee el contenido; un enlace o un cambio de idioma crean
// su Link o Span como hijo suyo.
func (d *Doc) piezas(frs []Fragmento, tam float64, padre *Elem) []pieza {
	var out []pieza
	var prev *estilo
	var prevLang string
	for _, fr := range frs {
		if fr.Imagen != nil {
			if l, err := d.medirImagen(*fr.Imagen, math.Inf(1), math.Inf(1)); err == nil {
				l.figurar(d, padre, false)
				out, prev = append(out, pieza{img: l, ancho: l.w}), nil
			}
			continue
		}
		est := d.estiloDe(fr, padre, prev, prevLang)
		prev, prevLang = est, fr.Idioma
		pila := fr.Familia.pila(fr.Negrita, fr.Cursiva)
		est.tam, est.fondo, est.fuente, est.negrita, est.cursiva = fr.Tam, fr.Fondo, pila[0], fr.Negrita, fr.Cursiva
		est.borde = fr.Borde
		est.indice(fr.Indice, tam)
		est.espaciado, est.guiones = fr.Espaciado, fr.Guiones
		normal, chica := est, est
		if fr.Versalitas {
			suya := *est
			suya.tam = est.cuerpo(tam) * parteVersalitas
			chica = &suya
			fr.Texto = strings.ReplaceAll(fr.Texto, "ß", "ss")
		}
		for _, r := range fr.Texto {
			if est = normal; fr.Versalitas && unicode.IsLower(r) {
				r, est = unicode.ToUpper(r), chica
			}
			if r == '\n' {
				out = append(out, pieza{salto: true})
				continue
			}
			if sinContenido(r) {
				marcarCorte(out, r)
				continue
			}
			esp := r == ' ' || r == '\t'
			if esp {
				r = ' '
			}
			f, g, r := d.glifoDe(pila, r, esp, out, est)
			if g == 0 {
				continue
			}
			c := d.cara(f)
			w := est.avance(f.Avance(g), tam)
			out = conGlifo(out, pieza{cara: c, est: est, glifos: []glifo{{g: g, r: r}}, ancho: w, espacio: esp})
		}
	}
	return out
}

// marcarCorte apunta un guion opcional en la letra que lleva delante.
func marcarCorte(ps []pieza, r rune) {
	if r != silabas.GuionOpcional || len(ps) == 0 {
		return
	}
	if gs := ps[len(ps)-1].glifos; len(gs) > 0 {
		gs[len(gs)-1].blando = true
	}
}

// conGlifo añade una pieza de una letra, fundida con la última si es de la misma palabra y se ve igual.
func conGlifo(ps []pieza, p pieza) []pieza {
	if n := len(ps); n > 0 && !p.espacio && !ps[n-1].espacio && !ps[n-1].salto && ps[n-1].cara == p.cara && ps[n-1].est == p.est {
		ps[n-1].glifos = append(ps[n-1].glifos, p.glifos...)
		ps[n-1].ancho += p.ancho
		return ps
	}
	return append(ps, p)
}

// estiloDe decide el elemento propietario y el aspecto de un fragmento. Fragmentos
// consecutivos del mismo enlace (o del mismo idioma) comparten elemento.
func (d *Doc) estiloDe(fr Fragmento, padre *Elem, prev *estilo, prevLang string) *estilo {
	est := &estilo{owner: padre, subr: fr.Subrayado, tach: fr.Tachado, nota: fr.Nota, contorno: fr.Contorno, sombra: fr.Sombra, raya: fr.Raya, doble: fr.TachadoDoble}
	if len(fr.Color) == 6 {
		if v, err := strconv.ParseUint(fr.Color, 16, 32); err == nil {
			est.color = [3]float64{float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255}
			est.conColor = true
		}
	}
	if fr.Nota > 0 {
		est.owner = d.nuevo("Reference", padre, false)
		return est
	}
	lang := d.idiomaDe(fr)
	uri, ok := urlSegura(fr.Enlace)
	if fr.Destino != "" {
		uri, ok = "#"+fr.Destino, true
	}
	if ok {
		if prev != nil && prev.enlace != nil && prev.enlace.uri == uri {
			est.owner, est.enlace = prev.owner, prev.enlace
			est.enlace.texto += fr.Texto
		} else {
			est.owner, est.enlace = d.nuevo("Link", padre, false), &enlace{uri: uri, texto: fr.Texto}
			est.owner.lang = lang
		}
		if !est.conColor && !fr.Liso {
			est.color, est.conColor = [3]float64{0.04, 0.27, 0.62}, true
		}
		est.subr = est.subr || !fr.Liso
	} else if lang != "" {
		if prev != nil && prev.owner != padre && prev.enlace == nil && prevLang == fr.Idioma {
			est.owner = prev.owner
		} else {
			est.owner = d.nuevo("Span", padre, false)
			est.owner.lang = lang
		}
	}
	return est
}

// idiomaDe devuelve el idioma del fragmento si difiere del idioma del documento: el que declara,
// si es un BCP 47 válido, o griego si el texto lo es en su mayoría (la única lengua de la
// UE que usa esa escritura). El cirílico no se adivina: puede ser búlgaro o ruso.
func (d *Doc) idiomaDe(fr Fragmento) string {
	l := strings.TrimSpace(fr.Idioma)
	if l != "" && reIdioma.MatchString(l) && !strings.EqualFold(l, d.op.Idioma) {
		return l
	}
	if l == "" && !strings.HasPrefix(d.op.Idioma, "el") {
		letras, griego := 0, 0
		for _, r := range fr.Texto {
			if unicode.IsLetter(r) {
				letras++
				if unicode.Is(unicode.Greek, r) {
					griego++
				}
			}
		}
		if letras > 0 && griego*2 > letras {
			return "el"
		}
	}
	return ""
}

// sinContenido: controles, guion blando y caracteres de ancho cero. No se pintan ni cuentan.
func sinContenido(r rune) bool {
	return r == 0xad || r == '\r' || (r >= 0x200b && r <= 0x200d) || r == 0x2060 || r == 0xfeff ||
		(r < 0x20 && r != '\t') || (r >= 0x7f && r < 0xa0)
}

// glifoDe elige cara y glifo de r. Un espacio va en la cara de la palabra vecina (menos
// cortes de cadena); un carácter sin glifo en ninguna fuente se cuenta y se sustituye por «?».
func (d *Doc) glifoDe(pila []*pdffuente.Fuente, r rune, esp bool, out []pieza, est *estilo) (*pdffuente.Fuente, uint16, rune) {
	if esp && len(out) > 0 && out[len(out)-1].est == est && out[len(out)-1].cara != nil {
		if g := out[len(out)-1].cara.f.Glifo(' '); g != 0 {
			return out[len(out)-1].cara.f, g, r
		}
	}
	f, g := buscar(pila, r)
	if g == 0 && (r == '\u2010' || r == '\u2011') { // el guion y el que no parte se ven como el del teclado
		f, g = buscar(pila, '-')
	}
	if g == 0 {
		d.avisos[r]++
		f, g = buscar(pila, '?')
		r = '?'
	}
	return f, g, r
}

func buscar(pila []*pdffuente.Fuente, r rune) (*pdffuente.Fuente, uint16) {
	for _, f := range pila {
		if g := f.Glifo(r); g != 0 {
			return f, g
		}
	}
	return nil, 0
}

// romper reparte las piezas en líneas que caben en ancho. Los espacios entre palabras que
// caen en el corte se descartan; una palabra más ancha que la línea se parte por glifos.
func (d *Doc) romper(ps []pieza, tam, ancho float64) []linea {
	return romperAlLado(ps, tam, ancho, nil)
}

// romperAlLado es romper con algo que flota al lado, que estrecha los renglones a su altura.
func romperAlLado(ps []pieza, tam, ancho float64, al *rodeo) []linea {
	r := &rompedor{tam: tam, ancho: ancho, al: al}
	r.abrir()
	for i := 0; i < len(ps); {
		switch p := ps[i]; {
		case p.salto:
			r.cur.corte = true
			r.pasar()
			i++
		case p.espacio:
			if len(r.cur.piezas) > 0 {
				r.pend, r.pendW = append(r.pend, p), r.pendW+p.ancho
			}
			i++
		case p.img != nil && p.img.flota != SinFlotar && al != nil:
			r.flotar(p.img, r.pendW)
			i++
		default:
			j, w := finDePalabra(ps, i)
			r.palabra(ps[i:j], w)
			i = j
		}
	}
	return r.acabar()
}

// palabra pone una, partida por donde se pueda si no cabe entera.
func (r *rompedor) palabra(ps []pieza, w float64) {
	if len(r.cur.piezas) > 0 && r.cur.ancho+r.pendW+w > r.ancho {
		if antes, resto, ok := r.cortar(ps, r.ancho-r.cur.ancho-r.pendW); ok {
			r.escribir(antes, anchoDe(antes))
			ps, w = resto, anchoDe(resto)
		}
		r.pasar()
	}
	for len(r.cur.piezas) == 0 && w > r.ancho {
		if antes, resto, ok := r.cortar(ps, r.ancho); ok {
			r.escribir(antes, anchoDe(antes))
			r.pasar()
			ps, w = resto, anchoDe(resto)
		} else if !r.bajar() { // al lado no cabe ni una palabra
			break
		}
	}
	if w > r.ancho && ps[0].cara != nil {
		r.partir(ps)
		return
	}
	r.escribir(ps, w)
}

// escribir pone unas piezas en el renglón, con los espacios que esperaban delante.
func (r *rompedor) escribir(ps []pieza, w float64) {
	r.cur.piezas, r.cur.ancho = append(append(r.cur.piezas, r.pend...), ps...), r.cur.ancho+r.pendW+w
	r.pend, r.pendW = nil, 0
}

// Renglones reparte un texto, con sus saltos de línea, en los renglones que caben en ese ancho.
func (d *Doc) Renglones(f Fragmento, tam, ancho float64) []string {
	lineas := d.romper(d.piezas([]Fragmento{f}, tam, nil), tam, ancho)
	out := make([]string, len(lineas))
	for i, l := range lineas {
		var b strings.Builder
		for _, p := range l.piezas {
			for _, g := range p.glifos {
				b.WriteRune(g.r)
			}
		}
		out[i] = b.String()
	}
	return out
}

// finDePalabra es dónde acaba la que empieza en i, y lo que mide. Una imagen es una palabra ella sola.
func finDePalabra(ps []pieza, i int) (fin int, ancho float64) {
	fin = i
	for fin < len(ps) && !ps[fin].espacio && !ps[fin].salto && (fin == i || ps[fin].img == nil && ps[fin-1].img == nil) {
		ancho += ps[fin].ancho
		fin++
	}
	return fin, ancho
}

func anchoDe(ps []pieza) float64 {
	w := 0.0
	for _, p := range ps {
		w += p.ancho
	}
	return w
}

// cortar corta por donde se puede una palabra que no cabe: tras un guion escrito, en uno opcional o, si se
// dividen, entre dos sílabas (silabas.Cortes), con el guion que haga falta enseñar. Es `cortarPalabra` de la
// maqueta nativa.
func (r *rompedor) cortar(palabra []pieza, cabe float64) (antes, resto []pieza, ok bool) {
	var letras []rune
	var sitios [][2]int // detrás de cada letra: en qué pieza, y cuántos glifos de ella
	for i, p := range palabra {
		for k, g := range p.glifos {
			letras, sitios = append(letras, g.r), append(sitios, [2]int{i, k + 1})
			if g.blando {
				letras, sitios = append(letras, silabas.GuionOpcional), append(sitios, [2]int{i, k + 1})
			}
		}
	}
	if len(letras) == 0 {
		return nil, nil, false
	}
	for _, c := range slices.Backward(silabas.Cortes(letras, palabra[0].est.guiones)) {
		i, k := sitios[c.En-1][0], sitios[c.En-1][1]
		p := palabra[i]
		a, b := p, p
		a.glifos, b.glifos = p.glifos[:k:k], p.glifos[k:]
		a.ancho = 0
		for _, g := range a.glifos {
			a.ancho += p.est.avance(p.cara.f.Avance(g.g), r.tam)
		}
		b.ancho = p.ancho - a.ancho
		antes = append(slices.Clone(palabra[:i]), a)
		if g := p.cara.f.Glifo('-'); c.Guion && g != 0 {
			antes = append(antes, pieza{cara: p.cara, est: p.est, glifos: []glifo{{g: g, r: '-'}}, ancho: p.est.avance(p.cara.f.Avance(g), r.tam), guion: true})
		}
		if anchoDe(antes) > cabe {
			continue
		}
		resto = slices.Clone(palabra[i+1:])
		if len(b.glifos) > 0 {
			resto = append([]pieza{b}, resto...)
		}
		return antes, resto, len(resto) > 0
	}
	return nil, nil, false
}

// partir reparte por glifos una palabra más ancha que la línea.
func (r *rompedor) partir(palabra []pieza) {
	for _, q := range palabra {
		for _, g := range q.glifos {
			gw := q.est.avance(q.cara.f.Avance(g.g), r.tam)
			if r.cur.ancho+gw > r.ancho && len(r.cur.piezas) > 0 {
				r.pasar()
			}
			r.cur = r.cur.con(q.cara, q.est, g, gw)
		}
	}
}

// con añade un glifo a la línea, fundiéndolo con la última pieza si es de la misma cara.
func (l linea) con(c *caraUsada, est *estilo, g glifo, w float64) linea {
	if n := len(l.piezas); n > 0 && l.piezas[n-1].cara == c && l.piezas[n-1].est == est && !l.piezas[n-1].espacio {
		last := &l.piezas[n-1]
		last.glifos = append(last.glifos[:len(last.glifos):len(last.glifos)], g)
		last.ancho += w
	} else {
		l.piezas = append(l.piezas, pieza{cara: c, est: est, glifos: []glifo{g}, ancho: w})
	}
	l.ancho += w
	return l
}

// pintar emite una línea en (x, base): una cadena Tj por racha de piezas de la misma cara y
// el mismo estilo, con los espacios dentro (son glifos reales, no huecos: lo que lee un
// lector de pantalla). Cada racha va dentro de la secuencia de contenido marcado de su
// elemento; subrayados y tachados, como artefactos, después.
func (d *Doc) pintar(l linea, x, base, tam float64) {
	d.resaltar(l, x, base, tam)
	var decos []decoracion
	for i := 0; i < len(l.piezas); {
		c, est := l.piezas[i].cara, l.piezas[i].est
		if c == nil {
			if im := l.piezas[i].img; im != nil {
				d.dibujarImagen(im, x, base+im.h-im.baja)
			}
			x += l.piezas[i].ancho
			i++
			continue
		}
		t, y := est.cuerpo(tam), base+est.sube
		var hex strings.Builder
		w, visible, ajustes := 0.0, 0.0, false
		j := i
		for ; j < len(l.piezas) && l.piezas[j].cara == c && l.piezas[j].est == est && l.piezas[j].guion == l.piezas[i].guion; j++ {
			pz := l.piezas[j]
			for _, g := range pz.glifos {
				fmt.Fprintf(&hex, "%04X", g.g)
				c.sub.Usar(g.g, g.r)
			}
			if pz.extra != 0 { // en milésimas del cuerpo, y hacia atrás
				fmt.Fprintf(&hex, "> %s <", ftoa(-pz.extra*1000/t))
				ajustes = true
			}
			w += pz.ancho + pz.extra
			if !pz.final {
				visible += pz.ancho + pz.extra
			}
		}
		texto := operadorTexto(hex.String(), est, ajustes, l.piezas[i].guion)
		d.escribirEfectos(c, est, t, x, y, texto)
		d.abrirMC(est.owner)
		d.escribirRacha(c, est, t, x, y, texto)
		if est.enlace != nil && visible > 0 {
			d.anotar(est, [4]float64{x, y - t*0.25, x + visible, y + t*0.85})
		}
		if est.subr {
			decos = append(decos, est.subrayado(x, x+visible, y, t))
		}
		if est.tach {
			decos = append(decos, est.tachado(x, x+visible, y, t))
		}
		x += w
		i = j
	}
	d.rayar(decos)
}

// operadorTexto es lo que escribe unos glifos, con sus ajustes entre medias si los hay.
func operadorTexto(hex string, est *estilo, ajustes, guion bool) string {
	texto := "<" + hex + "> Tj"
	if ajustes {
		texto = "[<" + hex + ">] TJ"
	}
	if est.espaciado != 0 {
		texto = ftoa(est.espaciado) + " Tc " + texto + " 0 Tc"
	}
	if guion { // no es del texto: quien lo copia o lo escucha lee la palabra entera (§14.8.2.2.3)
		texto = "/Span <</ActualText <FEFF00AD>>> BDC " + texto + " EMC"
	}
	return texto
}

// escribirRacha emite el texto, ya en glifos, de una racha con su color y su cara.
func (d *Doc) escribirRacha(c *caraUsada, est *estilo, t, x, y float64, texto string) {
	color := "0 g"
	if est.conColor {
		color = fmt.Sprintf("%.3f %.3f %.3f rg", est.color[0], est.color[1], est.color[2])
	}
	if antes, sitio, ok := estiloFingido(c, est, t); ok {
		fmt.Fprintf(&d.cur.contenido, "q %s %sBT /%s %s Tf %s %s %s Tm %s ET Q\n", color, antes, c.nombre, ftoa(t), sitio, ftoa(x), ftoa(y), texto)
		return
	}
	fmt.Fprintf(&d.cur.contenido, "%s BT /%s %s Tf %s %s Td %s ET\n", color, c.nombre, ftoa(t), ftoa(x), ftoa(y), texto)
}

// capasDeSombra son las de una difuminada, de fuera adentro: en un PDF no hay desenfoque, y una letra
// trazada cada vez más fina y con opacidad se le parece.
const capasDeSombra = 4

// escribirEfectos pinta la sombra y el contorno de una racha debajo de ella. Son copias de su texto: van
// como artefactos y sin nada que leer, que al copiarlo o al oírlo saldría repetido.
func (d *Doc) escribirEfectos(c *caraUsada, est *estilo, t, x, y float64, texto string) {
	s := est.sombra
	if est.contorno.Px <= 0 && s.Color == "" {
		return
	}
	_, sitio, fingido := estiloFingido(c, est, t)
	if !fingido {
		sitio = "1 0 0 1"
	}
	d.artefacto(func(b *strings.Builder) {
		copia := func(dx, dy, trazo float64, color string, opaca float64) {
			fmt.Fprintf(b, "q %s %s rg ", d.Estado(opaca, opaca), color)
			if trazo > 0 {
				fmt.Fprintf(b, "%s RG %s w 1 j 2 Tr ", color, ftoa(trazo))
			}
			fmt.Fprintf(b, "BT /%s %s Tf %s %s %s Tm /Span <</ActualText <FEFF>>> BDC %s EMC ET Q\n", c.nombre, ftoa(t), sitio, ftoa(x+dx), ftoa(y-dy), texto)
		}
		if color, ok := colorPDF(s.Color); ok {
			opaca := 1.0
			for k := capasDeSombra; k > 0 && s.Desenfoque > 0; k-- {
				copia(s.X, s.Y, est.contorno.Px+1.6*s.Desenfoque*float64(k)/capasDeSombra, color, 0.12)
				opaca = 0.5
			}
			copia(s.X, s.Y, est.contorno.Px, color, opaca)
		}
		if est.contorno.Px <= 0 {
			return
		}
		color, ok := colorPDF(est.contorno.Color)
		if !ok {
			color = fmt.Sprintf("%.3f %.3f %.3f", est.color[0], est.color[1], est.color[2])
		}
		copia(0, 0, est.contorno.Px, color, 1)
	})
}

// estiloFingido es la negrita y la cursiva de una cara que solo tiene regular, como las pone un
// navegador: el trazo engordado con su propio contorno y la letra tumbada. `antes` prepara el estado y
// `sitio` son los cuatro primeros números de la matriz.
func estiloFingido(c *caraUsada, est *estilo, t float64) (antes, sitio string, ok bool) {
	if c.f != pdffuente.Fija() || !est.negrita && !est.cursiva {
		return "", "", false
	}
	sitio = "1 0 0 1"
	if est.cursiva {
		sitio = "1 0 0.2 1"
	}
	if est.negrita {
		antes = fmt.Sprintf("%.3f %.3f %.3f RG %s w 1 j 2 Tr ", est.color[0], est.color[1], est.color[2], ftoa(t/28))
	}
	return antes, sitio, true
}

// resaltar pinta el fondo de los tramos resaltados y el borde de los que lo llevan, antes que su texto y
// como artefacto.
func (d *Doc) resaltar(l linea, x, base, tam float64) {
	d.rodear(l, x, base, tam)
	var b strings.Builder
	for _, p := range l.piezas {
		w := p.ancho + p.extra
		if p.est == nil {
			x += w
			continue
		}
		if col, ok := colorPDF(p.est.fondo); ok && !p.final {
			t := p.est.cuerpo(tam)
			sube, baja := p.est.fuente.Metricas()
			fmt.Fprintf(&b, "q %s rg %s %s %s %s re f Q\n", col, ftoa(x), ftoa(base+p.est.sube-baja*t), ftoa(w), ftoa((sube+baja)*t))
		}
		x += w
	}
	if b.Len() > 0 {
		d.artefacto(func(s *strings.Builder) { s.WriteString(b.String()) })
	}
}

// rodear pinta el borde de los tramos: uno por renglón, por fuera de su letra, aunque lleve varios formatos.
func (d *Doc) rodear(l linea, x, base, tam float64) {
	var de Borde
	var x0, x1, arriba, abajo float64
	cerrar := func() {
		if g := de.Grosor / 2; g > 0 {
			d.artefacto(func(b *strings.Builder) {
				rayas, dentro := de.rayas()
				for i, a := range dentro {
					fuera := 2*g - a
					d.trazar(b, rayas[i], ftoa(x0-fuera)+" "+ftoa(abajo-fuera)+" "+ftoa(x1-x0+2*fuera)+" "+ftoa(arriba-abajo+2*fuera)+" re")
				}
			})
		}
		de = Borde{}
	}
	for _, p := range l.piezas {
		w := p.ancho + p.extra
		var suyo Borde
		if p.est != nil && !p.final {
			suyo = p.est.borde
		}
		if suyo != de {
			cerrar()
			de, x0, arriba, abajo = suyo, x, base, base
		}
		if suyo.Grosor > 0 {
			t := p.est.cuerpo(tam)
			sube, baja := p.est.fuente.Metricas()
			x1, arriba, abajo = x+w, max(arriba, base+p.est.sube+sube*t), min(abajo, base+p.est.sube-baja*t)
		}
		x += w
	}
	cerrar()
}

// anotar registra la anotación de enlace de una racha y la cuelga, como OBJR, del Link.
func (d *Doc) anotar(est *estilo, rect [4]float64) {
	if d.mudo { // un artefacto no lleva enlaces: no están en la estructura
		return
	}
	a := &anotacion{pg: d.cur, rect: d.enPagina(rect), uri: est.enlace.uri, contents: strings.TrimSpace(est.enlace.texto)}
	if a.contents == "" {
		a.contents = est.enlace.uri
	}
	d.cur.anots = append(d.cur.anots, a)
	est.owner.hijos = append(est.owner.hijos, hijo{an: a})
}
