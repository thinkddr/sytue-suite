// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"maps"
	"math"
	"slices"
)

/*
A QUÉ TAMAÑO SE PINTA CADA IMAGEN. Para bajar la resolución de una sin que se note hay que
saber cuántos puntos por pulgada le quedan en el papel, y eso no lo dice ella: lo dice la
matriz con que la coloca cada página. Aquí se leen todas —las de los formularios que dibujan,
las de los motivos, las de las máscaras y las de las anotaciones, también en las capas
apagadas, que mañana pueden encenderse— y de cada imagen se queda la vez que se ve más grande.
*/

// usosDeImagenes son los puntos por pulgada de cada imagen, por su número de objeto, la vez
// que menos tiene.
type usosDeImagenes struct {
	l   *lienzo
	ppp map[int]float64
	// aMedias: alguna página no se pudo leer entera, y puede haber imágenes más grandes de
	// lo que se sabe.
	aMedias bool
	// intactas son las que se pintan con una función de transferencia que reparte colores: sus
	// muestras son números, y ni se promedian ni se redondean.
	intactas map[int]bool
	reparte  bool

	unidad  float64
	leidos  map[usoDeFormulario]bool
	motivos map[usoDeFormulario]bool
	// flujos son los contenidos leídos en alguna página, y catalogos, los recursos que tienen a
	// mano.
	flujos    map[*pdfStream]bool
	catalogos map[uintptr]*catalogoUsado
	// letras son las que se escriben con cada fuente. nil si no hacen falta.
	letras *letrasEscritas
}

// usoDeFormulario es un contenido dibujado a una escala: a la misma, da las mismas medidas.
type usoDeFormulario struct {
	st     *pdfStream
	escala [4]float64
}

func aEscala(st *pdfStream, m matriz) usoDeFormulario {
	u := usoDeFormulario{st: st}
	for i := range u.escala {
		u.escala[i] = math.Round(m[i]*1e4) / 1e4
	}
	return u
}

// maxNivelesDeUsos acota cuántos contenidos se leen de una página.
const maxNivelesDeUsos = 20000

// usosDeLasImagenes los mide en todo el documento, y a la vez apunta las letras si se le pide.
func (d *PDFDoc) usosDeLasImagenes(letras *letrasEscritas) *usosDeImagenes {
	u := &usosDeImagenes{
		l: &lienzo{d: d}, ppp: map[int]float64{}, intactas: map[int]bool{}, flujos: map[*pdfStream]bool{}, catalogos: map[uintptr]*catalogoUsado{},
		letras: letras,
	}
	for _, p := range d.paginas {
		u.l = &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
		u.l.recursosPagina, _ = d.resolver(p.dict["Resources"]).(pdfDict)
		u.reparte = false
		u.leidos, u.motivos = map[usoDeFormulario]bool{}, map[usoDeFormulario]bool{}
		u.unidad = cmp.Or(max(comoReal(d.resolver(p.dict["UserUnit"])), 0), 1)
		contenido, err := d.contenidoParaPintar(p)
		if err != nil {
			u.aMedias = true
			continue
		}
		u.nivel(u.l.nivelDePagina(p, contenido), 0)
		u.anotaciones(p)
	}
	return u
}

// de da los puntos por pulgada de la imagen num. false si no se sabe dónde se pinta.
func (u *usosDeImagenes) de(num int) (float64, bool) {
	v, ok := u.ppp[num]
	return v, ok && !u.aMedias
}

// anotaciones lee todas las apariencias de cada una, no solo la que se ve.
func (u *usosDeImagenes) anotaciones(p PDFPagina) {
	d := u.l.d
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	for _, o := range arrayResuelto(d, p.dict["Annots"]) {
		a, _ := d.resolver(o).(pdfDict)
		caja, ok := d.cajaDe(a["Rect"])
		apariencias, _ := d.resolver(a["AP"]).(pdfDict)
		if !ok || len(apariencias) == 0 {
			continue
		}
		for _, k := range clavesOrdenadas(apariencias) {
			var estados []pdfObj
			switch v := d.resolver(apariencias[k]).(type) {
			case *pdfStream:
				estados = []pdfObj{v}
			case pdfDict:
				estados = slices.AppendSeq(estados, maps.Values(v))
			}
			for _, v := range estados {
				if st, ok := d.resolver(v).(*pdfStream); ok {
					u.formulario(st, recursos, matrizDeApariencia(u.l, st, caja), 0)
				}
			}
		}
	}
}

// formulario lee uno que se dibuja con esa matriz, sin contar la suya.
func (u *usosDeImagenes) formulario(st *pdfStream, recursos pdfDict, m matriz, hondura int) {
	d := u.l.d
	m = d.matrizDe(st.Dict).por(m)
	quien := aEscala(st, m)
	if u.leidos[quien] {
		return
	}
	u.leidos[quien], u.flujos[st] = true, true
	if hondura >= maxFormulariosDentro || len(u.leidos)+len(u.motivos) > maxNivelesDeUsos {
		u.aMedias = true
		return
	}
	contenido, err := d.datosParaPintar(st)
	if err != nil {
		u.aMedias = true
		return
	}
	n := &nivelDeContenido{d: d, l: u.l, st: st, contenido: contenido, ops: d.opsDeContenido(contenido), recursos: recursos, base: m}
	if propios, ok := d.resolver(st.Dict["Resources"]).(pdfDict); ok {
		n.recursos = u.l.recursosConHerencia(st, propios)
	}
	u.nivel(n, hondura+1)
}

// nivel sigue la matriz de un contenido y mide lo que dibuja.
func (u *usosDeImagenes) nivel(n *nivelDeContenido, hondura int) {
	u.nombrados(n.contenido, n.recursos)
	var pila []matriz
	ctm := n.base
	escribe := u.letras.enNivel(n, hondura)
	for k, o := range n.ops {
		escribe.aplicar(o)
		switch o.op {
		case "q":
			pila = append(pila, ctm)
		case "Q":
			if len(pila) > 0 {
				ctm, pila = pila[len(pila)-1], pila[:len(pila)-1]
			}
		case "cm":
			if v := n.numeros(o); len(v) >= 6 {
				ctm = matriz(v[len(v)-6:]).por(ctm)
			}
		case "gs":
			u.estadoGrafico(n, o, ctm, hondura)
		case "Do":
			u.dibujo(n, n.dibuja(k), ctm, hondura)
		}
	}
	u.losMotivos(n, hondura)
}

func (u *usosDeImagenes) dibujo(n *nivelDeContenido, st *pdfStream, m matriz, hondura int) {
	if st == nil {
		return
	}
	if sub, _ := n.d.resolver(st.Dict["Subtype"]).(pdfName); sub != "Image" {
		u.formulario(st, n.recursos, m, hondura)
		return
	}
	u.medir(st, m)
	for _, k := range []pdfName{"SMask", "Mask"} {
		if mascara, ok := n.d.resolver(st.Dict[k]).(*pdfStream); ok {
			u.medir(mascara, m)
		}
	}
}

// medir apunta los puntos por pulgada que le quedan a una imagen con esa matriz.
func (u *usosDeImagenes) medir(st *pdfStream, m matriz) {
	ancho, alto := u.l.tamanoImagen(st.Dict)
	ppp := math.Inf(1)
	for _, lado := range [2][2]float64{{float64(ancho), math.Hypot(m[0], m[1])}, {float64(alto), math.Hypot(m[2], m[3])}} {
		if lado[1] > 0 {
			ppp = min(ppp, lado[0]*72/(lado[1]*u.unidad))
		}
	}
	if math.IsInf(ppp, 1) || math.IsNaN(ppp) {
		return // sin área: no se ve
	}
	if v, ya := u.ppp[st.Num]; !ya || ppp < v {
		u.ppp[st.Num] = ppp
	}
	if u.reparte {
		u.intactas[st.Num] = true
	}
}

// estadoGrafico lee el dibujo que hace de máscara en un estado, y su función de transferencia.
func (u *usosDeImagenes) estadoGrafico(n *nivelDeContenido, o opDeContenido, m matriz, hondura int) {
	estados, _ := n.d.resolver(n.recursos["ExtGState"]).(pdfDict)
	estado, _ := n.d.resolver(estados[o.nombre(len(o.operandos)-1)]).(pdfDict)
	if v := cmp.Or(estado["TR2"], estado["TR"]); v != nil && u.l.transferencia(v).reparte() {
		u.reparte = true
	}
	mascara, _ := n.d.resolver(estado["SMask"]).(pdfDict)
	if g, ok := n.d.resolver(mascara["G"]).(*pdfStream); ok {
		u.formulario(g, n.recursos, m, hondura)
	}
}

// losMotivos lee los que tiene a mano un contenido. Su matriz sale del principio del
// contenido, no de donde se usan (§8.7.3.1).
func (u *usosDeImagenes) losMotivos(n *nivelDeContenido, hondura int) {
	motivos, _ := n.d.resolver(n.recursos["Pattern"]).(pdfDict)
	for _, k := range clavesOrdenadas(motivos) {
		st, ok := n.d.resolver(motivos[k]).(*pdfStream)
		if !ok {
			continue
		}
		if quien := aEscala(st, n.base); !u.motivos[quien] {
			u.motivos[quien] = true
			u.formulario(st, n.recursos, n.base, hondura)
		}
	}
	// Una imagen dentro de una letra puede pintarse a cualquier tamaño: no se sabe a cuál.
	fuentes, _ := n.d.resolver(n.recursos["Font"]).(pdfDict)
	for _, v := range fuentes {
		f, _ := n.d.resolver(v).(pdfDict)
		if n.d.resolver(f["Subtype"]) != pdfName("Type3") {
			continue
		}
		suyos, propios := n.d.resolver(f["Resources"]).(pdfDict)
		if !propios {
			suyos = n.recursos
		}
		u.seQuedan(suyos)
		imagenes, _ := n.d.resolver(suyos["XObject"]).(pdfDict)
		for _, x := range imagenes {
			if st, ok := n.d.resolver(x).(*pdfStream); ok && propios {
				u.ppp[st.Num] = 0
			}
		}
	}
}

// --- Lo que nadie dibuja -------------------------------------------------------------------

// recursosQueSobran da, de cada catálogo de recursos con algo que ningún contenido nombra, el
// que lo sustituye sin ello. Sacar tres páginas de un catálogo deja en cada una las imágenes de
// las trescientas, y nadie las ve.
func (u *usosDeImagenes) recursosQueSobran() map[uintptr]pdfDict {
	out := map[uintptr]pdfDict{}
	if u.aMedias {
		return out
	}
	u.losQueNoSeLeen()
	for quien, c := range u.catalogos {
		quedan := pdfDict{}
		for k, v := range c.dict {
			if c.todos || c.nombres[k] {
				quedan[k] = v
			}
		}
		if len(quedan) < len(c.dict) {
			out[quien] = quedan
		}
	}
	return out
}

// catalogoUsado es un diccionario de recursos y los nombres suyos que aparecen escritos.
type catalogoUsado struct {
	dict    pdfDict
	nombres map[pdfName]bool
	// todos: lo usa algo que no se lee.
	todos bool
}

// catalogosQueSePodan son aquellos a los que solo se llega por un operador con el nombre: Do, Tf,
// scn y sh.
var catalogosQueSePodan = []pdfName{"XObject", "Font", "Pattern", "Shading"}

func (u *usosDeImagenes) catalogo(recursos pdfDict, clase pdfName) *catalogoUsado {
	dict, _ := u.l.d.resolver(recursos[clase]).(pdfDict)
	if len(dict) == 0 {
		return nil
	}
	quien := identidadDe(dict)
	if u.catalogos[quien] == nil {
		u.catalogos[quien] = &catalogoUsado{dict: dict, nombres: map[pdfName]bool{}}
	}
	return u.catalogos[quien]
}

// nombrados apunta los nombres que hay en un contenido. Se buscan en sus bytes y no en sus
// operadores: de un contenido roto cada lector lee hasta un sitio, y es mejor dejar uno que nadie
// usa que quitar uno que alguien pinta. También cuentan para la página, que es donde los buscan
// algunos lectores si el formulario no los tiene.
func (u *usosDeImagenes) nombrados(contenido []byte, recursos pdfDict) {
	nombres := nombresEscritos(contenido)
	for _, r := range []pdfDict{recursos, u.l.recursosPagina} {
		for _, clase := range catalogosQueSePodan {
			if c := u.catalogo(r, clase); c != nil {
				maps.Copy(c.nombres, nombres)
			}
		}
	}
}

func nombresEscritos(contenido []byte) map[pdfName]bool {
	out := map[pdfName]bool{}
	for i := 0; i < len(contenido); i++ {
		if contenido[i] != '/' {
			continue
		}
		lx := &pdfLexer{buf: contenido, pos: i}
		out[lx.nombre()] = true
	}
	return out
}

// losQueNoSeLeen deja enteros los recursos de todo lo que no se ha leído y puede usarlos: las
// letras de una fuente de tipo 3, una página plantilla, el icono de un botón, y los que guarda el
// formulario para rellenarlo, que a menudo son los mismos de una página.
func (u *usosDeImagenes) losQueNoSeLeen() {
	d := u.l.d
	paginas := map[int]bool{}
	for _, p := range d.paginas {
		paginas[p.num] = true
	}
	u.seQuedan(comoDict(d, d.formulario()["DR"]))
	for num := range d.xref {
		o, err := d.objeto(num)
		if err != nil {
			continue
		}
		switch v := o.(type) {
		case pdfDict:
			u.seQuedan(comoDict(d, v["DR"]))
			if d.resolver(v["Type"]) == pdfName("Pages") || paginas[num] {
				continue
			}
			// Una página que no está en el árbol puede heredarlos de él.
			for n := 0; v != nil && n < maxFormulariosDentro; n++ {
				u.seQuedan(comoDict(d, v["Resources"]))
				if d.resolver(v["Type"]) != pdfName("Page") && n == 0 {
					break
				}
				v = comoDict(d, v["Parent"])
			}
		case *pdfStream:
			if !u.flujos[v] {
				u.seQuedan(comoDict(d, v.Dict["Resources"]))
			}
		}
	}
}

func comoDict(d *PDFDoc, v pdfObj) pdfDict {
	dict, _ := d.resolver(v).(pdfDict)
	return dict
}

// seQuedan marca enteros unos recursos.
func (u *usosDeImagenes) seQuedan(recursos pdfDict) {
	for _, clase := range catalogosQueSePodan {
		if c := u.catalogo(recursos, clase); c != nil {
			c.todos = true
		}
	}
	u.letras.seQuedan(u.l.d, recursos)
}
