// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Los CUADROS DE TEXTO (`canvas/cuadros.ts`): un `<div data-marco>` con sus párrafos, que flota a un
// lado de los de debajo o va centrado en su renglón. Es el mismo bloque con el que entran los marcos y
// los cuadros de un fichero de Word (`nucleo/office/model/import_docx_marcos.go`). Los vectores son los
// de la web: `packages/office/test/vectores/docus-cuadro-texto.json`.
const (
	atrMarco = "data-marco"
	// AireCuadro es lo que separa el cuadro del texto que lo rodea, en px.
	AireCuadro   = 16
	aireMarco    = "16px"
	rellenoMarco = "8px 10px"
	estiloMarco  = "float:right;width:240px;margin-left:" + aireMarco + ";margin-bottom:8px;border:1px solid #64748b;padding:" + rellenoMarco + ";"

	// Entre estos dos puede estar el ancho de un cuadro, en px.
	anchoMinCuadro = 48
	// AnchoMaxCuadro es también lo más que se separa de su margen: `SEPARA_MAX`.
	AnchoMaxCuadro = 1600
	// BajadaMaxCuadro es lo más que baja desde el párrafo al que va: `BAJADA_MAX`.
	BajadaMaxCuadro = 900
)

// LadoDeCuadro es dónde va un cuadro: "left", "center" o "right".
type LadoDeCuadro string

// Los tres lados de un cuadro.
const (
	CuadroIzquierda LadoDeCuadro = "left"
	CuadroCentro    LadoDeCuadro = "center"
	CuadroDerecha   LadoDeCuadro = "right"
)

// Marco es un cuadro de texto. Sus bloques van seguidos y comparten el puntero.
type Marco struct {
	Lado LadoDeCuadro
	// Flota es que el texto lo rodea; si no, va en su renglón.
	Flota bool
	// Ancho es el de fuera, en px; 0, el que haya.
	Ancho float32
	// Margen es el de cada lado, en el orden de CSS; el de los lados de uno centrado no cuenta.
	Margen [4]float32
	Caja   Caja
	nodo   *html.Node
}

func esMarco(n *html.Node) bool {
	return n != nil && n.DataAtom == atom.Div && n.Namespace == "" && tieneAtributo(n, atrMarco)
}

// cuadro recorre un cuadro de texto. Lo que dice su `style` es de la caja, no del texto que lleva.
func (c *caminante) cuadro(n *html.Node, e Estilo, tipo Tipo, nivel, prof int) {
	if c.marco != nil || c.celda != nil || c.columnas != nil || c.recuadro != nil || c.region.Hay() || c.notas {
		c.contenedor(n, e, tipo, nivel, prof) // dentro de otra cosa, solo su texto
		return
	}
	c.marco = marcoDe(n)
	desde := len(c.bloques)
	c.contenedor(n, e, tipo, nivel, prof)
	c.marco = nil
	if len(c.bloques) > desde {
		c.bloques[len(c.bloques)-1].Abajo = 0 // `.sytue-page [data-marco] > :last-child { margin-bottom: 0 }`
	}
}

func marcoDe(n *html.Node) *Marco {
	m := &Marco{Lado: CuadroIzquierda, nodo: n}
	css := atributo(n, "style")
	auto := false
	for _, d := range declaraciones(css) {
		prop, valor := strings.ToLower(d[0]), strings.ToLower(d[1])
		px, _ := largoCSS(valor, estiloBase.Tamano)
		switch prop {
		case "float":
			m.Flota = valor == "left" || valor == "right"
			if valor == "right" {
				m.Lado = CuadroDerecha
			}
		case "width":
			m.Ancho = max(px, 0)
		case "margin-left":
			auto = valor == "auto"
			m.Margen[3] = px
		case "margin-right":
			m.Margen[1] = px
		case "margin-top":
			m.Margen[0] = px
		case "margin-bottom":
			m.Margen[2] = px
		case "background-color":
			m.Caja.Fondo, _ = colorCSS(valor)
		}
	}
	if auto && !m.Flota {
		m.Lado = CuadroCentro
	}
	m.Caja.leer(css, estiloBase.Tamano)
	return m
}

// Borde es el color del borde, y Fondo el del fondo; "" si no lleva.
func (m *Marco) Borde() string {
	for v := range strings.FieldsSeq(declaracion(m.nodo, "border")) {
		if _, ok := colorCSS(v); ok {
			return v
		}
	}
	return ""
}

// Fondo es el color del fondo; "" si no lleva.
func (m *Marco) Fondo() string { return declaracion(m.nodo, "background-color") }

// ponerEstiloMarco escribe el `style` como la web: sin blancos entre las declaraciones.
func ponerEstiloMarco(n *html.Node, css [][2]string) {
	var b strings.Builder
	for _, d := range css {
		b.WriteString(strings.ToLower(d[0]) + ":" + d[1] + ";")
	}
	ponerAtributo(n, "style", b.String())
}

func conDeclaracion(css [][2]string, prop, valor string) [][2]string {
	i := slices.IndexFunc(css, func(d [2]string) bool { return strings.EqualFold(d[0], prop) })
	switch {
	case valor == "" && i >= 0:
		return slices.Delete(css, i, i+1)
	case valor == "":
		return css
	case i >= 0:
		css[i][1] = valor
		return css
	}
	return append(css, [2]string{prop, valor})
}

// conLado pone el cuadro a ese lado: flotando, a `separa` px de su margen, o centrado en su renglón, que
// no se rodea.
func conLado(css [][2]string, lado LadoDeCuadro, separa int) [][2]string {
	var out [][2]string
	poner := func(prop, valor string) {
		if valor != "" {
			out = append(out, [2]string{prop, valor})
		}
	}
	margen := func(de LadoDeCuadro) string {
		switch {
		case lado == CuadroCentro:
			return "auto"
		case de != lado:
			return aireMarco
		case separa > 0:
			return strconv.Itoa(separa) + "px"
		}
		return ""
	}
	if lado != CuadroCentro {
		poner("float", string(lado))
	}
	for _, d := range css {
		if strings.EqualFold(d[0], "width") {
			poner("width", d[1])
		}
	}
	poner("margin-left", margen(CuadroIzquierda))
	poner("margin-right", margen(CuadroDerecha))
	for _, d := range css {
		if strings.EqualFold(d[0], "margin-top") {
			poner("margin-top", d[1])
		}
	}
	for _, d := range css {
		if !slices.Contains([]string{"float", "width", "margin-left", "margin-right", "margin-top"}, strings.ToLower(d[0])) {
			out = append(out, d)
		}
	}
	return out
}

// conRelleno: con borde o fondo, el texto no va pegado al canto; sin ninguno, vuelve a su sitio.
func conRelleno(css [][2]string) [][2]string {
	hay := func(prop string) bool {
		return slices.ContainsFunc(css, func(d [2]string) bool { return strings.EqualFold(d[0], prop) })
	}
	switch {
	case !hay("border") && !hay("background-color"):
		return conDeclaracion(css, "padding", "")
	case !hay("padding"):
		return conDeclaracion(css, "padding", rellenoMarco)
	}
	return css
}

// PonerLado cambia el lado del cuadro.
func (m *Marco) PonerLado(lado LadoDeCuadro) bool {
	if lado != CuadroIzquierda && lado != CuadroCentro && lado != CuadroDerecha {
		return false
	}
	ponerEstiloMarco(m.nodo, conLado(declaraciones(atributo(m.nodo, "style")), lado, 0))
	return true
}

// SitioDeCuadro es a dónde se lleva uno: delante del elemento Ante del folio, contados con él, a Separa px
// del margen de ese lado y Baja px por debajo de donde empieza el elemento.
type SitioDeCuadro struct {
	Ante         int
	Lado         LadoDeCuadro
	Separa, Baja int
}

// String es el valor de `textBoxMove`: «ante,lado,separa,baja».
func (s SitioDeCuadro) String() string {
	return strconv.Itoa(s.Ante) + "," + string(s.Lado) + "," + strconv.Itoa(s.Separa) + "," + strconv.Itoa(s.Baja)
}

// leerSitio es lo inverso de String.
func leerSitio(valor string) (s SitioDeCuadro, ok bool) {
	c := strings.Split(valor, ",")
	if len(c) != 4 {
		return s, false
	}
	var n [3]int
	for i, v := range [3]string{c[0], c[2], c[3]} {
		f, err := strconv.ParseFloat(v, 64)
		if f = math.Round(f); err != nil || !(f >= 0 && f <= 1e6) {
			return s, false
		}
		n[i] = int(f)
	}
	s = SitioDeCuadro{Ante: n[0], Lado: LadoDeCuadro(c[1]), Separa: n[1], Baja: n[2]}
	return s, (s.Lado == CuadroIzquierda || s.Lado == CuadroDerecha) && s.Separa <= AnchoMaxCuadro && s.Baja <= BajadaMaxCuadro
}

// MoverCuadro lleva el cuadro a ese sitio (`textBoxMove`).
func (d *Documento) MoverCuadro(m *Marco, valor string) bool {
	s, ok := leerSitio(valor)
	if !ok || m == nil || m.nodo.Parent != d.raiz {
		return false
	}
	ancla := d.elementoDelFolio(s.Ante)
	if ancla == nil || ancla != m.nodo && !cabeEnMarco[ancla.DataAtom] {
		return false
	}
	baja := ""
	if s.Baja > 0 {
		baja = strconv.Itoa(s.Baja) + "px"
	}
	css := conDeclaracion(declaraciones(atributo(m.nodo, "style")), "margin-top", baja)
	ponerEstiloMarco(m.nodo, conLado(css, s.Lado, s.Separa))
	if ancla != m.nodo {
		d.raiz.RemoveChild(m.nodo)
		d.raiz.InsertBefore(m.nodo, ancla)
	}
	return true
}

// elementoDelFolio es el elemento i de los que cuelgan de la raíz, contados como `children`.
func (d *Documento) elementoDelFolio(i int) *html.Node {
	for h := d.raiz.FirstChild; h != nil; h = h.NextSibling {
		if h.Type != html.ElementNode {
			continue
		}
		if i == 0 {
			return h
		}
		i--
	}
	return nil
}

// AnclaDeCuadro dice qué elemento del folio es el del bloque b, contados como en [SitioDeCuadro], y si un
// cuadro puede ir delante de él; conTexto, si el que baja va al lado de sus renglones.
func (d *Documento) AnclaDeCuadro(bloques []Bloque, b int) (i int, conTexto, ok bool) {
	n, _ := d.hijosDelFolio(bloques, b, b)
	if n == nil || !cabeEnMarco[n.DataAtom] {
		return 0, false, false
	}
	for h := d.raiz.FirstChild; h != n; h = h.NextSibling {
		if h.Type == html.ElementNode {
			i++
		}
	}
	return i, n.DataAtom != atom.Table && n.DataAtom != atom.Figure && n.DataAtom != atom.Hr, true
}

// PonerAncho cambia el ancho del cuadro, en px.
func (m *Marco) PonerAncho(px float64) bool {
	px = math.Round(px)
	if !(px >= anchoMinCuadro && px <= AnchoMaxCuadro) {
		return false
	}
	ponerEstiloMarco(m.nodo, conDeclaracion(declaraciones(atributo(m.nodo, "style")), "width", strconv.Itoa(int(px))+"px"))
	return true
}

// PonerFondo cambia el fondo del cuadro; "" o «transparent» lo quita.
func (m *Marco) PonerFondo(color string) {
	m.poner("background-color", "", color)
}

// PonerBorde cambia el color del borde; "" o «transparent» lo quita.
func (m *Marco) PonerBorde(color string) {
	m.poner("border", "1px solid ", color)
}

func (m *Marco) poner(prop, delante, color string) {
	valor := delante + color
	if color == "" || color == "transparent" {
		valor = ""
	}
	ponerEstiloMarco(m.nodo, conRelleno(conDeclaracion(declaraciones(atributo(m.nodo, "style")), prop, valor)))
}

// cabeEnMarco es lo que se puede meter en un cuadro: ni lo que es de la página ni otro envoltorio.
var cabeEnMarco = map[atom.Atom]bool{
	atom.P: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Blockquote: true, atom.Ul: true, atom.Ol: true, atom.Table: true, atom.Figure: true, atom.Hr: true,
}

func parrafoVacio() *html.Node {
	p := elemento("p")
	p.AppendChild(elemento("br"))
	return p
}

// InsertarCuadro pone un cuadro delante del párrafo i o, con `rodear`, alrededor de los bloques [i, j].
// No se mete uno dentro de otro, ni en un encabezado: ahí va al principio del texto. Devuelve dónde
// queda el cursor; un lugar vacío deja el que había.
func (d *Documento) InsertarCuadro(bloques []Bloque, i, j int, rodear bool) (Lugar, bool) {
	a, z := d.hijosDelFolio(bloques, i, j)
	if a == nil || bloques[i].Marco != nil {
		return Lugar{}, false
	}
	n := elemento("div", html.Attribute{Key: atrMarco}, html.Attribute{Key: "style", Val: estiloMarco})
	if !rodear {
		for a != nil && regionDe(a) != "" {
			a = a.NextSibling
		}
		n.AppendChild(parrafoVacio())
		d.raiz.InsertBefore(n, a)
		if a == nil {
			d.raiz.AppendChild(parrafoVacio())
		}
		return d.primeroDesde(n)
	}
	fin := z.NextSibling
	for h := a; h != fin; h = h.NextSibling {
		if h.Type == html.ElementNode && !cabeEnMarco[h.DataAtom] {
			return Lugar{}, false
		}
	}
	d.raiz.InsertBefore(n, a)
	for h := a; h != fin; {
		sig := h.NextSibling
		d.raiz.RemoveChild(h)
		n.AppendChild(h)
		h = sig
	}
	// Tras el cuadro tiene que haber donde seguir escribiendo.
	if fin == nil || !cabeEnMarco[fin.DataAtom] {
		d.raiz.InsertBefore(parrafoVacio(), fin)
	}
	return Lugar{}, true
}

func vacioMarco(n *html.Node) bool {
	if textoDe(n) != "" {
		return false
	}
	for _, a := range []atom.Atom{atom.Img, atom.Svg, atom.Hr, atom.Table, atom.Figure} {
		if len(elementosDe(n, a)) > 0 {
			return false
		}
	}
	return true
}

// QuitarCuadro quita el cuadro y deja su texto donde estaba; sin texto, se va entero, y entonces dice
// dónde queda el cursor.
func (d *Documento) QuitarCuadro(m *Marco) (Lugar, bool) {
	padre := m.nodo.Parent
	if padre == nil {
		return Lugar{}, false
	}
	if vacioMarco(m.nodo) {
		sigue := m.nodo.NextSibling
		if sigue == nil {
			sigue = m.nodo.PrevSibling
		}
		padre.RemoveChild(m.nodo)
		if sigue == nil {
			return Lugar{}, true
		}
		l, _ := d.primeroDesde(sigue)
		return l, true
	}
	for h := m.nodo.FirstChild; h != nil; h = m.nodo.FirstChild {
		m.nodo.RemoveChild(h)
		padre.InsertBefore(h, m.nodo)
	}
	padre.RemoveChild(m.nodo)
	return Lugar{}, true
}

// vecinoDeCuadro es el bloque con el que se junta el i si se borra hacia `paso` (-1 o 1) en el borde de
// un cuadro, y si está en uno. Su texto no se mezcla con el de fuera: desde fuera, el vecino es el de
// detrás de los cuadros; desde dentro no hay ninguno. -1 si no lo hay.
func vecinoDeCuadro(bloques []Bloque, i, paso int) (k int, borde bool) {
	k = i + paso
	if k < 0 || k >= len(bloques) || bloques[k].Marco == bloques[i].Marco {
		return k, false
	}
	if bloques[i].Marco != nil {
		return -1, true
	}
	for k >= 0 && k < len(bloques) && bloques[k].Marco != nil {
		k += paso
	}
	if k < 0 || k >= len(bloques) || bloques[k].Region != bloques[i].Region || bloques[k].Celda != nil || !bloques[k].Tipo.EsTexto() {
		return -1, true
	}
	return k, true
}

// juntarSobreCuadros es Retroceso o Suprimir en el borde de un cuadro. `atendida` dice si lo es.
func (d *Documento) juntarSobreCuadros(bloques []Bloque, i, paso int) (l Lugar, en int, cambia, atendida bool) {
	m := bloques[i].Marco
	k, borde := vecinoDeCuadro(bloques, i, paso)
	switch {
	case m != nil && (borde || k < 0 || k >= len(bloques)):
		if !vacioMarco(m.nodo) {
			return Lugar{}, 0, false, true
		}
		l, _ = d.QuitarCuadro(m)
		return l, 0, true, true
	case !borde:
		return Lugar{}, 0, false, false
	case paso < 0 && bloques[i-1].EnCapital():
		// Delante de lo que sigue a una letra capital no hay otro párrafo sino la letra: vuelve a él.
		l, en, cambia = d.PonerCapital(&bloques[i], "none")
		return l, en, cambia, true
	case k < 0 || bloques[i].Celda != nil:
		return Lugar{}, 0, false, true
	}
	l, en = juntarBloques(&bloques[min(i, k)], &bloques[max(i, k)])
	return l, en, true, true
}

// juntarBloques añade al primero lo del segundo y dice dónde queda la costura.
func juntarBloques(a, z *Bloque) (Lugar, int) {
	e, arriba := z.Editar(), a.Editar()
	en := len(arriba.runas)
	arriba.runas, arriba.cadenas = append(arriba.runas, e.runas...), append(arriba.cadenas, e.cadenas...)
	e.runas, e.cadenas = nil, nil
	e.quitar()
	arriba.reescribir()
	return arriba.Lugar, en
}

// Suprimir es la tecla al final del bloque i: junta con él el siguiente.
func (d *Documento) Suprimir(bloques []Bloque, i int) (Lugar, int, bool) {
	if i < 0 || i >= len(bloques) {
		return Lugar{}, 0, false
	}
	if l, en, cambia, atendida := d.juntarSobreCuadros(bloques, i, 1); atendida {
		return l, en, cambia
	}
	return d.Unir(bloques, i+1)
}
