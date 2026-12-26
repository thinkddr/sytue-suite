// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Máscaras suaves del estado gráfico en la salida PNG (§11.6.5.2).
//
// Un `gs` con /SMask << /S /Luminosity|/Alpha /G grupo >> recorta todo lo que
// se pinte después con un «tanto por uno» por píxel: la luminosidad del grupo
// /G pintado sobre el color /BC, o su alfa. Es como Illustrator e InDesign
// exportan un desvanecido, una sombra o un degradado de opacidad, y sin ella el
// objeto salía entero y opaco: un rectángulo negro donde había una sombra.
//
// Cómo: /G se pinta con los mismos primitivos en una capa transparente
// (`pdfraster_mezcla.go`), con la CTM de cuando se ejecutó el `gs`, y de la capa
// sale un *image.Alpha del tamaño de la página que viaja en el estado gráfico.
// Cada operación se pinta entonces en otra capa y se compone multiplicada por
// la máscara; un grupo de transparencia, entero.
//
// Solo en PNG: en SVG pediría llevar /G a un <mask>, y ahí se sigue ignorando.
package pdf

import "image"

// maxMascarasGuardadas acota la caché de máscaras de una página: cada una es un
// byte por píxel (1,1 MB para un A4 en pantalla).
const maxMascarasGuardadas = 16

// claveMascara identifica una máscara ya calculada: el mismo grupo, con la misma
// CTM, el mismo modo, el mismo fondo y la misma transferencia, da la misma. El
// fondo y la transferencia cuentan: dos /SMask pueden compartir /G y cambiar
// solo /BC, y en `perf_transparency_group_stacks.pdf` la de /BC [0] —que fuera
// de /G lo oculta todo— se reutilizaba para la de /BC [0.4], y el grupo que esta
// dejaba ver al 40 % desaparecía.
type claveMascara struct {
	g     *pdfStream
	ctm   matriz
	lum   bool
	fondo [3]float64 // /BC, que solo cuenta con /Luminosity
	tr    [256]byte  // /TR como tabla, si hay una que no es la identidad
	hayTR bool
}

// mascaraSuave calcula la máscara de un /SMask del estado gráfico, o nil: con
// /None, sin grupo, fuera del PNG o si no cabe otra capa.
func (e *ejecucion) mascaraSuave(v pdfObj) (m *image.Alpha) {
	e.l.paraPantalla(func() { m = e.mascaraDePantalla(v) })
	return m
}

func (e *ejecucion) mascaraDePantalla(v pdfObj) *image.Alpha {
	l, r := e.l, e.l.r
	sm, ok := l.d.resolver(v).(pdfDict)
	if !ok || r == nil || !l.soloRaster {
		return nil
	}
	g, ok := l.d.resolver(sm["G"]).(*pdfStream)
	if !ok {
		return nil
	}
	tipo, _ := l.d.resolver(sm["S"]).(pdfName)
	clave := claveMascara{g: g, ctm: e.estado.ctm, lum: tipo != "Alpha"}
	if clave.lum {
		clave.fondo = l.fondoDeMascara(g, sm["BC"])
	}
	tabla := l.transferenciaDeMascara(sm["TR"])
	if tabla != nil {
		clave.tr, clave.hayTR = *tabla, true
	}
	// Basta con lo que deja ver el recorte de ahora: un `Q` que lo ensanche quita también la
	// máscara. Si la misma hace falta en otro sitio se calcula ya para toda la página.
	zonaVista := e.estado.recorte.area(r.pagina)
	if g, ok := l.mascaras[clave]; ok {
		if zonaVista.In(g.zona) {
			return g.mascara
		}
		zonaVista = r.pagina
	}
	if !r.puedeAbrirCapa() {
		return nil
	}

	// /G se pinta como un formulario más, con un estado gráfico nuevo (sin opacidad, máscara ni
	// más recorte que esa zona) y la CTM de ahora.
	r.abrirCapa(false)
	guardado := e.estado
	func() {
		defer func() { e.estado = guardado }()
		e.estado = estadoInicial(guardado.ctm)
		e.estado.recorte = &recorteRaster{rect: zonaVista}
		e.formulario(g)
	}()
	n, zona := r.sacarCapa()
	var m *image.Alpha
	if clave.lum {
		m = mascaraPorLuminosidad(n.capa, zonaVista, zona, clave.fondo, tabla)
	} else {
		m = mascaraPorAlfa(n.capa, zonaVista, zona, tabla)
	}
	// La capa vuelve transparente a las libres; solo tiene algo en la zona.
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i := n.capa.PixOffset(zona.Min.X, y)
		clear(n.capa.Pix[i : i+4*zona.Dx()])
	}
	r.libres = append(r.libres, n.capa)

	l.guardarMascara(clave, mascaraGuardada{mascara: m, zona: zonaVista})
	return m
}

// mascaraGuardada es una máscara ya calculada y la zona de la página para la que vale.
type mascaraGuardada struct {
	mascara *image.Alpha
	zona    image.Rectangle
}

func (l *lienzo) guardarMascara(clave claveMascara, m mascaraGuardada) {
	if _, otra := l.mascaras[clave]; !otra && len(l.mascaras) >= maxMascarasGuardadas {
		return
	}
	if l.mascaras == nil {
		l.mascaras = map[claveMascara]mascaraGuardada{}
	}
	l.mascaras[clave] = m
}

// fondoDeMascara es /BC, el color sobre el que se pinta /G para medir su
// luminosidad, en el espacio del grupo (/Group /CS). Sin él, negro: lo que /G no
// pinta queda fuera de la máscara.
func (l *lienzo) fondoDeMascara(g *pdfStream, bc pdfObj) [3]float64 {
	c := l.reales(bc)
	if len(c) == 0 {
		return [3]float64{}
	}
	ec := espacioDefecto
	if grupo, ok := l.d.resolver(g.Dict["Group"]).(pdfDict); ok {
		if cs, hay := grupo["CS"]; hay {
			ec = l.espacio(cs, 0)
		}
	}
	if ec.componentes() != len(c) {
		switch len(c) {
		case 1:
			ec = espacioGris
		case 3:
			ec = espacioRGB
		case 4:
			ec = espacioCMYK
		default:
			return [3]float64{}
		}
	}
	rr, gg, bb := desdeCSS(ec.css(c))
	return [3]float64{float64(rr) / 255, float64(gg) / 255, float64(bb) / 255}
}

// transferenciaDeMascara tabula /TR, la función que se aplica al valor de la
// máscara, en 256 escalones. Sin ella (o con /Identity), nil.
func (l *lienzo) transferenciaDeMascara(tr pdfObj) *[256]byte {
	if tr == nil {
		return nil
	}
	if _, ok := l.d.resolver(tr).(pdfName); ok {
		return nil
	}
	f := l.funcion(tr, 0)
	if f == nil {
		return nil
	}
	var t [256]byte
	for i := range t {
		v := f.evaluar(float64(i) / 255)
		if len(v) > 0 {
			t[i] = byteDe(acotar01(v[0]))
		}
	}
	return &t
}

// mascaraPorLuminosidad: cada píxel de /G compuesto sobre el fondo, y de ahí su
// luminosidad (la de los modos no separables, §11.3.5.3).
func mascaraPorLuminosidad(capa *image.RGBA, todo, zona image.Rectangle, fondo [3]float64, tabla *[256]byte) *image.Alpha {
	valor := func(p []byte) byte {
		falta := 1 - float64(p[3])/255
		var c [3]float64
		for k := range 3 {
			c[k] = float64(p[k])/255 + falta*fondo[k]
		}
		v := byteDe(acotar01(luminosidad(c)))
		if tabla != nil {
			v = tabla[v]
		}
		return v
	}
	m := nuevaMascara(todo, zona, valor([]byte{0, 0, 0, 0}))
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		fila, dst := capa.Pix[capa.PixOffset(zona.Min.X, y):], m.Pix[m.PixOffset(zona.Min.X, y):]
		for x := range zona.Dx() {
			dst[x] = valor(fila[4*x : 4*x+4])
		}
	}
	return m
}

// mascaraPorAlfa: el alfa de /G tal cual, o pasado por la tabla.
func mascaraPorAlfa(capa *image.RGBA, todo, zona image.Rectangle, tabla *[256]byte) *image.Alpha {
	if tabla == nil {
		tabla = &tablaIdentidad
	}
	m := nuevaMascara(todo, zona, tabla[0])
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		fila, dst := capa.Pix[capa.PixOffset(zona.Min.X, y):], m.Pix[m.PixOffset(zona.Min.X, y):]
		for x := range zona.Dx() {
			dst[x] = tabla[fila[4*x+3]]
		}
	}
	return m
}

var tablaIdentidad = func() (t [256]byte) {
	for i := range t {
		t[i] = byte(i & 0xFF)
	}
	return t
}()

// nuevaMascara es la de todo, con algo pintado solo en la zona. Fuera de ella solo hay el fondo, y
// todo él vale fuera: lo mismo cuando /G no pinta nada. Una que tapa lo de fuera es del tamaño de
// la zona, porque fuera de su mapa una máscara vale cero (valorDeMascara).
func nuevaMascara(todo, zona image.Rectangle, fuera byte) *image.Alpha {
	if fuera == 0 {
		return image.NewAlpha(zona)
	}
	m := image.NewAlpha(todo)
	if len(m.Pix) > 0 {
		m.Pix[0] = fuera
		for n := 1; n < len(m.Pix); n *= 2 {
			copy(m.Pix[n:], m.Pix[:n])
		}
	}
	return m
}

// tapadoEntero dice si la máscara suave no deja ver nada dentro del recorte: el grupo que se iba
// a pintar no cambia nada. Los recortes de Skia (el PDF que guarda Chrome) pintan cada cosa dos
// veces, y la primera, con la máscara al revés, suele quedar así. En un grupo de extracción su
// forma cuenta aunque no se vea.
func (e *ejecucion) tapadoEntero(rc *recorteRaster) bool {
	r, m := e.l.r, e.estado.mascara
	if r == nil || m == nil || r.necesitaForma() {
		return false
	}
	caja := rc.area(r.pagina).Intersect(m.Rect)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		if !todosSon(m.Pix[m.PixOffset(caja.Min.X, y):][:caja.Dx()], 0) {
			return false
		}
	}
	return true
}
