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

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// Una página que es un lienzo: cada cosa va en su sitio, con su giro, su recorte y su opacidad,
// en vez de fluir de arriba abajo. Las coordenadas son las de PDF: en puntos, desde la esquina de
// abajo a la izquierda y con la y hacia arriba.

// Matriz es una transformación «a b c d e f» de PDF.
type Matriz [6]float64

// Identidad es la que no cambia nada.
var Identidad = Matriz{1, 0, 0, 1, 0, 0}

// Por es la transformación que aplica m y luego n.
func (m Matriz) Por(n Matriz) Matriz {
	return Matriz{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4], m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

// Sobre es la misma transformación, con (x, y) por origen: gira o voltea sobre ese punto.
func (m Matriz) Sobre(x, y float64) Matriz {
	return Matriz{1, 0, 0, 1, -x, -y}.Por(m).Por(Matriz{1, 0, 0, 1, x, y})
}

func (m Matriz) punto(x, y float64) (px, py float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// enPagina es el rectángulo, en coordenadas de la página, que ocupa uno del grupo en curso.
func (d *Doc) enPagina(r [4]float64) [4]float64 {
	if d.ctm == Identidad {
		return r
	}
	out := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, e := range [4][2]float64{{r[0], r[1]}, {r[2], r[1]}, {r[2], r[3]}, {r[0], r[3]}} {
		x, y := d.ctm.punto(e[0], e[1])
		out = [4]float64{min(out[0], x), min(out[1], y), max(out[2], x), max(out[3], y)}
	}
	return out
}

// Pagina abre una página de ese papel. Sin pie, no lleva el número de página.
func (d *Doc) Pagina(f Folio, conPie bool) {
	d.listas = nil
	d.abrirFolio(f, "")
	d.cur.sinPie = !conPie
	d.y = f.Alto - f.Arriba
}

// Grupo es lo que comparte lo que se pinta dentro de él.
type Grupo struct {
	Matriz   Matriz  // la cero no transforma
	Recorte  string  // un trazado de PDF, ya transformado; vacío = sin recorte
	Opacidad float64 // de 0 a 1
}

// Grupo pinta con esa transformación, ese recorte y esa opacidad.
//
// ponytail: la opacidad es la de cada elemento y no la del conjunto: dos que se pisan dentro del
// mismo grupo se transparentan entre sí. Para lo otro haría falta un grupo de transparencia.
func (d *Doc) Grupo(g Grupo, pintar func()) {
	ctm, opacidad := d.ctm, d.opacidad
	d.cerrarMC()
	c := &d.cur.contenido
	c.WriteString("q\n")
	if g.Matriz != (Matriz{}) && g.Matriz != Identidad {
		m := g.Matriz
		fmt.Fprintf(c, "%.5f %.5f %.5f %.5f %s %s cm\n", m[0], m[1], m[2], m[3], ftoa(m[4]), ftoa(m[5]))
		d.ctm = m.Por(ctm)
	}
	if g.Recorte != "" {
		c.WriteString(g.Recorte + " W n\n")
	}
	d.opacidad *= g.Opacidad
	if e := d.Estado(1, 1); e != "" {
		c.WriteString(e + "\n")
	}
	pintar()
	d.cerrarMC()
	c.WriteString("Q\n")
	d.ctm, d.opacidad = ctm, opacidad
}

// Adorno pinta algo que no es contenido del documento, sea lo que sea.
func (d *Doc) Adorno(pintar func()) {
	if d.mudo {
		pintar()
		return
	}
	d.cerrarMC()
	d.cur.contenido.WriteString("/Artifact BMC\n")
	d.mudo = true
	pintar()
	d.mudo = false
	d.cur.contenido.WriteString("EMC\n")
}

// Estado es el operador que pone la opacidad del relleno y la del trazo, sobre la del grupo; vacío
// si las dos son la de serie.
func (d *Doc) Estado(relleno, trazo float64) string {
	relleno, trazo = min(max(relleno*d.opacidad, 0), 1), min(max(trazo*d.opacidad, 0), 1)
	if relleno == 1 && trazo == 1 {
		return ""
	}
	e := fmt.Sprintf("<< /ca %.3f /CA %.3f >>", relleno, trazo)
	i := slices.Index(d.estados, e)
	if i < 0 {
		i = len(d.estados)
		d.estados = append(d.estados, e)
	}
	return "/G" + strconv.Itoa(i) + " gs"
}

// escribirEstados es el diccionario /ExtGState de los recursos.
func (d *Doc) escribirEstados() string {
	if len(d.estados) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(" /ExtGState <<")
	for i, e := range d.estados {
		b.WriteString(" /G" + strconv.Itoa(i) + " " + e)
	}
	return b.String() + " >>"
}

// Sombreado es el nombre del recurso de un degradado, por su diccionario /Shading, que va hecho para
// una caja de 1×1 (camino.Sombrear).
func (d *Doc) Sombreado(diccionario string) string {
	i := slices.Index(d.sombreados, diccionario)
	if i < 0 {
		i = len(d.sombreados)
		d.sombreados = append(d.sombreados, diccionario)
	}
	return "D" + strconv.Itoa(i)
}

func (d *Doc) escribirSombreados() string {
	if len(d.sombreados) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(" /Shading <<")
	for i, s := range d.sombreados {
		b.WriteString(" /D" + strconv.Itoa(i) + " " + s)
	}
	return b.String() + " >>"
}

// RectPDF es el trazado, en operadores de PDF, de un rectángulo desde su esquina de arriba a la izquierda.
func RectPDF(x, arriba, ancho, alto float64) string {
	return ftoa(x) + " " + ftoa(arriba-alto) + " " + ftoa(ancho) + " " + ftoa(alto) + " re"
}

// Fondo rellena un rectángulo de color «RRGGBB»; es un adorno.
func (d *Doc) Fondo(x, arriba, ancho, alto float64, color string) {
	if c, ok := colorPDF(color); ok {
		d.artefacto(func(b *strings.Builder) {
			b.WriteString("q " + c + " rg " + RectPDF(x, arriba, ancho, alto) + " f Q\n")
		})
	}
}

// Marco pinta el contorno de un rectángulo; es un adorno. El trazo va centrado en él.
func (d *Doc) Marco(x, arriba, ancho, alto float64, t Borde) {
	d.artefacto(func(b *strings.Builder) {
		d.trazar(b, t, RectPDF(x, arriba, ancho, alto))
	})
}

// Rotulo es un texto de una línea con su sitio en un Dibujo: X es donde empieza, su medio o donde
// acaba, según Alinear, y Base, su línea base. Con Ancho se parte en renglones que no pasan de él, y
// Base es el medio de todos.
type Rotulo struct {
	Fragmento
	X, Base, Tam float64
	Alinear      Alineacion
	Ancho        float64
}

// Dibujo pinta operadores escritos con la y hacia abajo desde (x, arriba), como los de un SVG, y sus
// rótulos, en las mismas coordenadas. Con texto alternativo es una figura; sin él, un adorno.
func (d *Doc) Dibujo(operadores string, x, arriba float64, alt string, rotulos ...Rotulo) {
	if alt = strings.TrimSpace(alt); alt == "" && !d.mudo {
		d.Adorno(func() { d.Dibujo(operadores, x, arriba, "", rotulos...) })
		return
	}
	f := &Elem{Tipo: "Figure"} // de un adorno, no va a ningún sitio
	if !d.mudo {
		f = d.nuevo("Figure", d.contenedor(), true)
		f.alt = alt
	}
	d.abrirMC(f)
	d.operar(operadores, rotulos, x, arriba, 1, f)
	d.cerrarMC()
}

// ftoa5 es ftoa4 sin los ceros de más.
func ftoa5(f float64) string { return strconv.FormatFloat(math.Round(f*1e5)/1e5, 'f', -1, 64) }

// operar escribe los operadores y los rótulos de un dibujo, `k` veces su tamaño, dentro de `f`.
func (d *Doc) operar(operadores string, rotulos []Rotulo, x, arriba, k float64, f *Elem) {
	d.cur.contenido.WriteString("q " + ftoa5(k) + " 0 0 " + ftoa5(-k) + " " + ftoa(x) + " " + ftoa(arriba) + " cm\n" + operadores + "Q\n")
	for _, r := range rotulos {
		tam, ancho := r.Tam*k, math.Inf(1)
		if r.Ancho > 0 {
			ancho = r.Ancho * k
		}
		renglones := d.romper(d.piezas([]Fragmento{r.Fragmento}, tam, f), tam, ancho)
		if r.Ancho <= 0 {
			renglones = renglones[:1]
		}
		base := arriba - r.Base*k
		if r.Ancho > 0 { // la letra, en medio de su renglón de 1,2
			base += float64(len(renglones)-1)*0.6*tam - 0.35*tam
		}
		for _, l := range renglones {
			d.pintar(l, x+r.X*k-l.ancho*r.Alinear.parte(), base, tam)
			base -= 1.2 * tam
		}
	}
}

// ColocarImagen pone una imagen con su esquina de arriba a la izquierda en (x, arriba) y las medidas
// que dice, sin encogerla.
func (d *Doc) ColocarImagen(img Imagen, x, arriba float64) error {
	l, err := d.maquetarImagen(d.contenedor(), img, math.Inf(1), math.Inf(1))
	if err == nil {
		d.dibujarImagen(l, x, arriba)
	}
	return err
}

// Enlazar hace de ese rectángulo un enlace, con el texto que se dice de él.
func (d *Doc) Enlazar(uri, texto string, x, arriba, ancho, alto float64) {
	uri, ok := urlSegura(uri)
	if !ok || d.mudo {
		return
	}
	e := &estilo{owner: d.nuevo("Link", d.contenedor(), true), enlace: &enlace{uri: uri, texto: texto}}
	d.anotar(e, [4]float64{x, arriba - alto, x + ancho, arriba})
}

// BloqueCuadro es un bloque de un cuadro de texto: un párrafo, un elemento de lista o una tabla.
// Rige el interlineado de CSS: cada tramo mide su cuerpo por Interlinea, con la letra en medio.
type BloqueCuadro struct {
	Parrafo
	Familia    Familia // la del bloque: la que da el alto de una línea vacía
	Interlinea float64
	Renglon    float64 // lo que mide cada uno, digan lo que digan sus tramos; 0, lo de Interlinea
	Antes      float64 // se funde con el Despues del bloque anterior
	Justificar bool
	Primera    float64 // lo que entra de más la primera línea; negativo, lo que sale
	Derecha    float64 // margen a la derecha
	Nivel      int     // 1 = elemento de una lista de primer nivel; 0 = no es de una lista
	Ordenada   bool
	Tinta      string // «RRGGBB» de la marca de la lista
	Fondo      string // «RRGGBB» detrás del texto; vacío = sin él
	Etiqueta   string // la de una estructura propia, delante del párrafo («1» en una nota); con Nivel 0
	Tabla      *TablaCuadro
	Regla      bool       // una raya de lado a lado, y nada más
	Caja       *CajaTexto // un cuadro de texto, y nada más
	Recuadro   *Recuadro  // lo que rodea al párrafo, desde su margen; con él no cuenta Fondo
	Destino    string     // el nombre con el que se llega a él desde un Fragmento
	SinNumeros bool       // sus renglones no cuentan en la numeración de línea

	al *rodeo // lo que flota a su lado
}

// Cuadro es un texto con su sitio.
type Cuadro struct {
	X, Arriba, Ancho, Alto float64
	Vertical               Alineacion // Izquierda = arriba, Derecha = abajo
	Bloques                []BloqueCuadro
}

// Cuadro maqueta y pinta un texto dentro de su cuadro. Lo que no cabe en el alto se recorta por
// los bordes de Ventana, que suele ser la caja con sus márgenes.
func (d *Doc) Cuadro(c Cuadro, ventana string) {
	padre := d.contenedor()
	if d.mudo { // lo que no es contenido se maqueta igual, con una etiqueta que no va a ningún sitio
		padre = &Elem{Tipo: "Document"}
		defer func(n int) { d.hUltimo = n }(d.hUltimo)
	}
	t := d.colocar(padre, c.Bloques, c.X, c.Ancho)
	arriba := c.Arriba - (c.Alto-t.alto)*c.Vertical.parte()
	if t.alto > c.Alto+0.5 {
		d.Grupo(Grupo{Recorte: ventana, Opacidad: 1}, func() { t.pintar(arriba) })
		return
	}
	t.pintar(arriba)
}

// parte es lo que hay que correr hacia abajo (o hacia la derecha), en partes de lo que sobra.
func (a Alineacion) parte() float64 {
	switch a {
	case Centro:
		return 0.5
	case Derecha:
		return 1
	case Izquierda:
	}
	return 0
}

// colocado es algo ya maquetado: lo que mide de alto y cómo se pinta, dado su borde de arriba.
type colocado struct {
	alto  float64
	pasos []paso
}

// paso es lo que no se parte: una línea o una tabla.
type paso struct {
	pinta   func(arriba float64) // dado el borde de arriba de lo que lo lleva
	y, alto float64              // su sitio en ello, hacia abajo
	nuevo   bool                 // empieza bloque
	notas   []llamada
	marcos  []marco // los recuadros que empiezan en él, el de fuera el primero
	cuelga  float64 // hasta dónde llega lo que flota desde él, contando desde su borde de arriba
	debajo  float64 // lo que hay hasta el borde de los recuadros que acaban en él
	pegado  bool    // va con el que le sigue: un título
	bases   []baseLinea
}

// llamada es una a la nota n (la primera, la 1), desde el párrafo de.
type llamada struct {
	n  int
	de *Elem
}

func (c *colocado) pintar(arriba float64) { c.pintarDe(arriba, 0, len(c.pasos)) }

// pintarDe pinta unos pasos seguidos, con sus recuadros abiertos por donde se parten.
func (c *colocado) pintarDe(arriba float64, desde, hasta int) {
	for i, p := range c.pasos[:hasta] {
		for _, m := range p.marcos {
			a, u := max(i, desde), min(i+m.n, hasta)-1
			if u < desde {
				continue
			}
			y, y2 := c.pasos[a].y, c.pasos[u].y+c.pasos[u].alto
			if a == i {
				y -= m.antes
			}
			if u == i+m.n-1 {
				y2 += m.despues
			}
			m.pinta(arriba-y, arriba-y2, a == i, u == i+m.n-1)
		}
	}
	for _, p := range c.pasos[desde:hasta] {
		p.pinta(arriba)
	}
}

// poner añade algo debajo de lo que hay.
func (c *colocado) poner(o colocado) {
	y := c.alto
	for _, p := range o.pasos {
		pinta := p.pinta
		p.pinta, p.y = func(arriba float64) { pinta(arriba - y) }, p.y+y
		c.pasos = append(c.pasos, p)
	}
	c.alto += o.alto
}

// colocar maqueta los bloques uno debajo de otro, con sus etiquetas bajo padre.
func (d *Doc) colocar(padre *Elem, bs []BloqueCuadro, x, ancho float64) colocado {
	defer func(l []*nivelLista) { d.listas = l }(d.listas)
	d.listas = nil
	d.pila = append(d.pila, padre)
	defer d.Cerrar()
	var c colocado
	var fl flotantes
	margen := 0.0
	for _, b := range bs {
		antes, previo := c.alto, margen
		c.alto += max(margen, b.Antes)
		margen = b.Despues
		switch {
		case b.Tabla != nil:
			d.listas = nil
			c.alto = max(c.alto, fl.fondo())
			c.poner(d.colocarTabla(padre, b.Tabla, x+b.Sangria, max(ancho-b.Sangria-b.Derecha, 1)))
			continue
		case b.Regla:
			d.listas = nil
			c.poner(d.regla(x, ancho, opacidadRaya))
			continue
		case b.Caja != nil:
			d.listas = nil
			c.alto = antes
			margen = c.ponerCaja(d, padre, b.Caja, &fl, x, ancho, previo)
			continue
		case len(fl) > 0 || hayFlotantes(b.Fragmentos):
			b.al = &rodeo{flotantes: &fl, y: c.alto}
		}
		p := d.colocarParrafo(padre, b, x, ancho)
		c.poner(p)
		if p.alto == 0 { // solo lleva algo que flota: sus márgenes se funden con los de los demás
			c.alto, margen = antes, max(previo, b.Antes, b.Despues)
		}
	}
	c.alto = max(c.alto+margen, fl.fondo())
	return c
}

// holgura es lo que se deja salir una línea antes de partirla: aquí las letras se miden sin su
// acercamiento, y un título que en pantalla cabe justo no debe irse a dos líneas.
const holgura = 1.01

func (d *Doc) colocarParrafo(padre *Elem, b BloqueCuadro, x, ancho float64) colocado {
	x, ancho = x+b.Sangria, max(ancho-b.Sangria-b.Derecha, 1)
	var mk *marcador
	switch {
	case b.Etiqueta != "":
		mk = &marcador{lbl: d.nuevo("Lbl", padre, true), txt: b.Etiqueta, x: x - 0.35*b.Tam}
	case b.Nivel > 0:
		lbl, lbody, n := d.elementoLista(b.Nivel-1, b.Ordenada)
		padre, mk = lbody, &marcador{lbl: lbl, txt: b.Marca, x: x - 0.35*b.Tam}
		if b.Ordenada {
			mk.x = x - 0.25*b.Tam
			if mk.txt == "" {
				mk.txt = strconv.Itoa(n) + "."
			}
		}
	default:
		d.listas = nil
	}
	if b.Cita {
		padre = d.nuevo("BlockQuote", padre, true)
	}
	bx, borde := x, ancho
	if m := b.Recuadro; m != nil {
		x, ancho, b.Fondo = x+m.hueco(3), max(ancho-m.hueco(1)-m.hueco(3), 1), ""
	}
	if b.al != nil {
		b.al.x, b.al.ancho = x, ancho
		if b.Recuadro != nil {
			b.al.y += b.Recuadro.hueco(0)
		}
		b.al.alto = func(l linea) float64 {
			_, alto := l.medidas(b.Familia.pila(false, false)[0], b.Tam, b.Interlinea, b.Renglon)
			return alto
		}
	}
	c := d.colocarLineas(d.lineasDe(padre, b, ancho, mk != nil), b, x, ancho, mk)
	if b.Recuadro != nil {
		c = d.enmarcar(c, *b.Recuadro, bx, borde)
	}
	c.pasos[len(c.pasos)-1].pegado = strings.HasPrefix(b.Rol, "H")
	d.senalar(&b, c, bx)
	return c
}

// lineasDe reparte el texto de un párrafo, con su etiqueta bajo padre.
func (d *Doc) lineasDe(padre *Elem, b BloqueCuadro, ancho float64, conMarca bool) []linea {
	lineas := []linea{{}}
	if tieneTexto(b.Fragmentos) {
		tipo := "P"
		if strings.HasPrefix(b.Rol, "H") && !conMarca {
			tipo = d.tipoCabecera(b.Rol)
		}
		if d.altoImagen > 0 {
			b.Fragmentos = d.encajarImagenes(b.Fragmentos, ancho)
		} else {
			ancho *= holgura
		}
		ps := d.piezas(b.Fragmentos, b.Tam, d.nuevo(tipo, padre, true))
		if b.Primera != 0 {
			ps = slices.Insert(ps, 0, pieza{ancho: b.Primera})
		}
		return romperAlLado(ps, b.Tam, ancho, b.al)
	}
	for _, f := range b.Fragmentos { // solo saltos: una línea por cada uno
		lineas = append(lineas, make([]linea, strings.Count(f.Texto, "\n"))...)
	}
	return lineas
}

// colocarLineas pone las de un párrafo una debajo de otra desde x, con la marca de la lista en la primera.
func (d *Doc) colocarLineas(lineas []linea, b BloqueCuadro, x, ancho float64, mk *marcador) colocado {
	var c colocado
	fuente := b.Familia.pila(false, false)[0]
	for i, l := range lineas {
		sube, alto := l.medidas(fuente, b.Tam, b.Interlinea, b.Renglon)
		x, ancho := x, ancho
		if l.rodea {
			x, ancho = x+l.entra, l.cabe
		}
		sobra := ancho - l.ancho
		lx := x + sobra*b.Alinear.parte()
		if b.Justificar && i < len(lineas)-1 && !l.corte && sobra > 0 {
			l = l.justificada(sobra)
		}
		if i < len(lineas)-1 {
			l = d.conEspacioFinal(l, b.Tam)
		}
		var rotulo linea
		if i == 0 && mk != nil && mk.txt != "" {
			rotulo = d.romper(d.piezas([]Fragmento{{Texto: mk.txt, Color: b.Tinta, Familia: b.Familia}}, b.Tam, mk.lbl), b.Tam, math.Inf(1))[0]
		}
		c.alto += l.baja
		var bases []baseLinea
		if alto > 0 && !b.SinNumeros {
			bases = []baseLinea{{baja: sube}}
		}
		c.poner(colocado{alto: alto, pasos: []paso{{alto: alto, nuevo: i == 0, notas: l.llamadas(), cuelga: l.cuelga(), bases: bases, pinta: func(arriba float64) {
			if alto > 0 {
				d.Fondo(x, arriba, ancho, alto+solape, b.Fondo)
			}
			for _, im := range l.flotan {
				d.dibujarImagen(im.imagenLay, im.x, arriba+l.baja-im.y)
			}
			if len(rotulo.piezas) > 0 {
				d.pintar(rotulo, mk.x+l.entra-rotulo.ancho, arriba-sube, b.Tam)
			}
			d.pintar(l, lx, arriba-sube, b.Tam)
			if b.Cita {
				d.Fondo(x-SangriaCita, arriba, anchoBarra, alto, colorBarraCita)
			}
		}}}})
	}
	return c
}

// solape es lo que un fondo se mete en el renglón siguiente, que si no se ve la junta.
const solape = 0.3

// La barra de una cita: lo que el texto se separa de donde empieza, y lo que mide.
const (
	SangriaCita    = 11.25
	anchoBarra     = 2.25
	colorBarraCita = "D9DADD"
)

// llamadas son las que hace la línea.
func (l linea) llamadas() []llamada {
	var out []llamada
	for _, p := range l.piezas {
		if p.est != nil && p.est.nota > 0 {
			out = append(out, llamada{p.est.nota, p.est.owner.padre})
		}
	}
	return out
}

// medidas es lo que ocupa una línea sobre su línea base y en total, como en CSS: la del bloque y la
// de cada tramo, con el blanco del interlineado repartido encima y debajo. Un índice no la agranda.
func (l linea) medidas(f *pdffuente.Fuente, tam, interlinea, renglon float64) (sube, alto float64) {
	if l.soloFlota() {
		return 0, 0
	}
	medir := func(f *pdffuente.Fuente, t float64) (s, b float64) {
		as, de := f.Metricas()
		alto, centro := cmp.Or(renglon, interlinea*t), (as-de)*t
		return (alto + centro) / 2, (alto - centro) / 2
	}
	sube, baja := medir(f, tam)
	for _, p := range l.piezas {
		if p.img != nil {
			sube, baja = max(sube, p.img.h-p.img.baja), max(baja, p.img.baja)
		}
		if p.est != nil && p.est.sube == 0 {
			s, b := medir(p.est.fuente, p.est.cuerpo(tam))
			sube, baja = max(sube, s), max(baja, b)
		}
	}
	return sube, sube + baja
}

// justificada reparte lo que sobra entre los espacios de la línea.
func (l linea) justificada(sobra float64) linea {
	n := 0
	for _, p := range l.piezas {
		if p.espacio {
			n++
		}
	}
	if n == 0 {
		return l
	}
	l.piezas = slices.Clone(l.piezas)
	for i := range l.piezas {
		if l.piezas[i].espacio {
			l.piezas[i].extra = sobra / float64(n)
		}
	}
	return l
}
