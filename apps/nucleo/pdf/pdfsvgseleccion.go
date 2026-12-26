// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
)

/*
El texto de la página que se SELECCIONA, se busca, se copia y se lee en voz alta: transparente
y encima de todo lo que se ve, que debajo una figura se llevaba el puntero.

Son los renglones de [PDFDoc.TextoDePagina], uno por <text>, porque el navegador pone un salto
de línea entre uno y otro: con uno por cadena del PDF, un documento que coloca letra a letra se
copiaba con una letra por línea y el doble clic no cogía ni una palabra. Dentro va un <tspan>
por palabra, estirado hasta lo que ocupa en la página, porque la letra del navegador no mide lo
mismo; si es de la clase de la del PDF, con remates o de ancho fijo, cada letra cae casi en su
sitio. Firefox no estira un <tspan>, y así se desvía menos de una palabra.
*/

// trozoDeTexto es una palabra de un fragmento, o parte de ella: el byte por el que empieza, su
// línea base, de un punto a otro, y el cuerpo y la clase de su letra (claseDeLetra).
type trozoDeTexto struct {
	desde               int
	x0, y0, x1, y1, tam float64
	clase               string
}

// sitioDeFragmento es dónde cae un [PDFFragmento].
type sitioDeFragmento struct {
	// ejes lleva a la página desde el renglón: la x a lo largo de él, desde donde empieza, y
	// la y hacia los pies de las letras.
	ejes     matriz
	vertical bool
	trozos   []trozoDeTexto
}

// sitioNuevo es el del fragmento que empieza en ini y avanza hacia (dx, dy).
func sitioNuevo(ini matriz, dx, dy, tamano float64, vertical bool) sitioDeFragmento {
	if vertical { // el renglón baja y las letras van derechas
		return sitioDeFragmento{ejes: matriz{-dy, dx, dx, dy, ini[4], ini[5]}, vertical: true}
	}
	pies := matriz{dx, dy, dy, -dx, ini[4], ini[5]}
	if (pies[2]*ini[2]+pies[3]*ini[3])*tamano > 0 { // en espejo
		pies[2], pies[3] = -pies[2], -pies[3]
	}
	return sitioDeFragmento{ejes: pies}
}

// enElRenglon son las coordenadas en él de un punto de la página.
func (s sitioDeFragmento) enElRenglon(x, y float64) (float64, float64) {
	x, y = x-s.ejes[4], y-s.ejes[5]
	return x*s.ejes[0] + y*s.ejes[1], x*s.ejes[2] + y*s.ejes[3]
}

// trozosDeCadena parte por palabras una cadena que empieza en ini, o letra a letra si va de
// arriba abajo. cortes es el byte de crudo en que empieza cada glifo. Dentro de un /ActualText
// no se sabe qué letra es cada glifo: va de una pieza.
func (e *ejecucion) trozosDeCadena(ini matriz, glifos []glifo, crudo string, cortes []int) []trozoDeTexto {
	f, t := e.estado.fuente, e.estado.tamano
	if f == nil {
		f = fuenteDeReserva()
	}
	entera := e.marcaConTexto() != nil
	cuerpo, clase := cuerpoDeLetra(f, glifos, t)*math.Hypot(ini[2], ini[3]), claseDeLetra(f)
	var out []trozoDeTexto
	avance := 0.0
	for i, g := range glifos {
		k := cortes[i]
		if i == 0 || !entera && (f.vertical || otraPalabraEn(crudo, k)) {
			out = append(out, trozoDeTexto{desde: k, tam: cuerpo, clase: clase})
		}
		u := &out[len(out)-1]
		x0, y0, ancho := avance, 0.0, e.avanceDeGlifo(f, g)
		avance += ancho
		if f.vertical {
			x0, y0, ancho = -g.vx/1000*t, x0-g.vy/1000*t, g.ancho/1000*t
		}
		if u.desde == k {
			u.x0, u.y0 = puntoEn(ini, x0, y0)
		}
		u.x1, u.y1 = puntoEn(ini, x0+ancho, y0)
	}
	return out
}

// otraPalabraEn dice si en ese byte empieza una palabra, o unos blancos que van aparte: con
// los cuarenta de una columna hecha a espacios, la palabra se estiraba con ellos.
func otraPalabraEn(s string, k int) bool {
	blanco := func(i int) bool { return i < len(s) && s[i] == ' ' }
	return k > 0 && (blanco(k-1) && !blanco(k) || !blanco(k-1) && blanco(k) && blanco(k+1))
}

// claseDeLetra es la font-family que más se parece a la fuente; vacía, la de la capa.
func claseDeLetra(f *fuentePDF) string {
	switch {
	case f.conRemate:
		return "serif"
	case f.deAnchoFijo:
		return "monospace"
	}
	return ""
}

// cuerpoDeLetra es lo que miden las letras de una cadena. El de una tipo 3 no lo dice su
// tamaño: con su propia /FontMatrix, una de 58 puntos puede medir 8. Lo dice su avance, y
// en la que se dibuja a escala natural, que se pide a 0,24 puntos, el alto de la fuente.
func cuerpoDeLetra(f *fuentePDF, glifos []glifo, tamano float64) float64 {
	avance := 0.0
	if f.type3 != nil {
		for _, g := range glifos {
			avance = max(avance, math.Abs(g.ancho/1000*tamano))
		}
	}
	tamano = math.Abs(tamano)
	if avance <= 0 {
		return tamano
	}
	if escala := math.Hypot(f.type3.matriz[2], f.type3.matriz[3]); escala > 0.004 {
		tamano *= cmp.Or(f.type3.alto, 1000) * escala
	}
	return min(tamano, 2.2*avance)
}

// apuntarSitio anota en el último fragmento los trozos de una cadena, que empieza en su byte
// `desde` y tiene metida `marca` bytes detrás de la primera letra.
func (r *recolectorTexto) apuntarSitio(trozos []trozoDeTexto, desde, marca int) {
	for k, t := range trozos {
		if t.desde += desde; k > 0 {
			t.desde += marca
		}
		s := &r.sitios[len(r.sitios)-1]
		s.trozos = append(s.trozos, t)
	}
}

// alargarSitio lleva hasta fin el último trozo: el /ActualText que ya salió ocupa también lo
// que pinta esta cadena.
func (r *recolectorTexto) alargarSitio(fin matriz) {
	if !r.conSitios {
		return
	}
	ts := r.sitios[len(r.sitios)-1].trozos
	if n := len(ts); n > 0 {
		ts[n-1].x1, ts[n-1].y1 = fin[4], fin[5]
	}
}

// palabraSVG es lo que va en un <tspan>: su texto y su sitio en el renglón.
type palabraSVG struct {
	texto          string
	x0, x1, y, tam float64
	clase          string
}

// capaDeSeleccion escribe la capa de una página ya pintada, con sus fuentes.
func (d *PDFDoc) capaDeSeleccion(p PDFPagina, pintada *lienzo) string {
	r := &recolectorTexto{conSitios: true}
	l := &lienzo{opts: pintada.opts, ocgApagados: pintada.ocgApagados, fuentes: pintada.fuentes, texto: r}
	if err := d.recorrerTexto(p, l, !pintada.opts.SinAnotaciones); err != nil {
		return ""
	}
	var b strings.Builder
	var renglon []palabraSVG
	var ejes matriz
	cerrar := func() {
		if len(renglon) > 0 && b.Len() < maxSVGBytes {
			escribirRenglon(&b, ejes, renglon)
		}
		renglon = nil
	}
	for k, f := range r.frags {
		if strings.TrimSpace(f.Texto) == "" {
			continue // solo espacios: ensucia la selección
		}
		suyos, palabras := r.sitios[k].palabras(f.Texto, f.izquierda)
		if len(palabras) == 0 {
			continue
		}
		s := sitioDeFragmento{ejes: ejes}
		if x, y := s.enElRenglon(suyos[4], suyos[5]); len(renglon) > 0 && math.Abs(y) <= 0.5 && mismosEjes(ejes, suyos) {
			// A la misma altura, el mismo renglón, como en juntarFragmentos: las celdas de
			// una fila se copian en una línea.
			if u := &renglon[len(renglon)-1]; !strings.HasSuffix(u.texto, " ") {
				u.texto += " "
				u.x1 += min(max(x+palabras[0].x0-u.x1, 0), anchoDeEspacio*u.tam)
			}
			for _, w := range palabras {
				w.x0, w.x1, w.y = w.x0+x, w.x1+x, w.y+y
				renglon = append(renglon, w)
			}
			continue
		}
		cerrar()
		ejes, renglon = suyos, palabras
	}
	cerrar()
	if b.Len() == 0 {
		return ""
	}
	return `<g class="` + pintada.letra.familia + `t" transform="` + matrizBase(p).svg() + `">` + "\n" + b.String() + "</g>\n"
}

// anchoDeEspacio es lo que mide uno, en ems.
const anchoDeEspacio = 0.25

func mismosEjes(a, b matriz) bool {
	return a[0]*b[0]+a[1]*b[1] > 0.999 && a[2]*b[2]+a[3]*b[3] > 0.999
}

// palabras son las del fragmento, en orden de lectura, y los ejes en los que van.
func (s sitioDeFragmento) palabras(texto string, izquierda bool) (matriz, []palabraSVG) {
	var out []palabraSVG
	for i, t := range s.trozos {
		hasta := len(texto)
		if i+1 < len(s.trozos) {
			hasta = s.trozos[i+1].desde
		}
		if hasta <= t.desde {
			continue // la letra que iba delante de su base
		}
		w := palabraSVG{texto: texto[t.desde:hasta], tam: t.tam, clase: t.clase}
		w.x0, w.y = s.enElRenglon(t.x0, t.y0)
		w.x1, _ = s.enElRenglon(t.x1, t.y1)
		if len(out) == 0 || s.vertical || !out[len(out)-1].sigueEn(w) {
			out = append(out, w)
			continue
		}
		u := &out[len(out)-1]
		u.texto, u.x1 = u.texto+w.texto, w.x1
	}
	for i := range out[:max(len(out)-1, 0)] {
		// El espacio llega hasta la palabra siguiente; si queda lejos, mide lo que mide.
		u, hueco := &out[i], out[i+1].x0-out[i].x1
		if !s.vertical && strings.HasSuffix(u.texto, " ") && hueco > 0 {
			if hueco > u.tam {
				hueco = anchoDeEspacio * u.tam
			}
			u.x1 += hueco
		}
	}
	ejes := s.ejes
	switch {
	case !strings.ContainsFunc(texto, esRTL):
	case izquierda:
		// Ya va en orden de lectura, con la x hacia la izquierda: se le da la vuelta, que en
		// espejo solo se veía el sitio.
		ejes[0], ejes[1] = -ejes[0], -ejes[1]
		for i := range out {
			out[i].x0, out[i].x1 = -out[i].x1, -out[i].x0
		}
	default:
		out = enOrdenLogico(out)
	}
	for i := range out {
		out[i].texto = strings.Map(sinControl, sinFormasDePresentacion(out[i].texto))
	}
	return ejes, slices.DeleteFunc(out, func(w palabraSVG) bool { return w.texto == "" })
}

// sinControl quita los caracteres de control, que no caben en un XML ni sirven copiados, y deja
// en un espacio los que lo son: un salto partiría el renglón.
func sinControl(r rune) rune {
	switch {
	case r == '\t' || r == '\n' || r == '\r':
		return ' '
	case unicode.IsControl(r) || r == 0xFFFE || r == 0xFFFF:
		return -1
	}
	return r
}

// sigueEn dice si w es más de la misma palabra: seguida, a la misma altura y del mismo cuerpo.
func (p palabraSVG) sigueEn(w palabraSVG) bool {
	hueco := w.x0 - p.x1
	return !strings.HasSuffix(p.texto, " ") && !strings.HasPrefix(w.texto, "  ") && math.Abs(hueco) < emEspacio*p.tam &&
		math.Abs(w.y-p.y) < 0.05*p.tam && math.Abs(w.tam-p.tam) < 0.05*p.tam
}

// enOrdenLogico es [ordenLogico] con cada letra en su sitio: las palabras vienen de izquierda a
// derecha y salen como se leen, partida la que se lea a trozos.
func enOrdenLogico(visuales []palabraSVG) []palabraSVG {
	var rs []rune
	var letras []palabraSVG // de cada runa, su parte de la palabra
	var suya []int
	for i, w := range visuales {
		las := []rune(w.texto)
		paso := (w.x1 - w.x0) / float64(len(las))
		for k := range las {
			l := w
			l.texto, l.x0 = "", w.x0+float64(k)*paso
			l.x1 = l.x0 + paso
			letras, suya = append(letras, l), append(suya, i)
		}
		rs = append(rs, las...)
	}
	orden, espejada := ordenBidi(rs)
	var out []palabraSVG
	for k, i := range orden {
		c, l := rs[i], letras[i]
		if par, ok := espejo[c]; ok && espejada[i] {
			c = par
		}
		if k == 0 || suya[i] != suya[orden[k-1]] {
			out = append(out, l)
		}
		u := &out[len(out)-1]
		u.texto += string(c)
		u.x0, u.x1 = min(u.x0, l.x0), max(u.x1, l.x1)
	}
	return out
}

// escribirRenglon escribe un <text>. La altura, el cuerpo y la clase de letra de una palabra se
// dicen solo si no son los del renglón.
func escribirRenglon(b *strings.Builder, ejes matriz, palabras []palabraSVG) {
	de, y := palabras[0], 0.0
	clase := func(c string) {
		if c == "" {
			c = "sans-serif"
		}
		b.WriteString(` font-family="` + c + `"`)
	}
	b.WriteString(`<text transform="` + ejes.svg() + `" font-size="` + num(de.tam) + `"`)
	if de.clase != "" {
		clase(de.clase)
	}
	b.WriteString(">")
	for _, w := range palabras {
		b.WriteString(`<tspan x="` + num(w.x0) + `"`)
		if math.Abs(w.y-y) > 0.02*w.tam {
			y = w.y
			b.WriteString(` y="` + num(y) + `"`)
		}
		if math.Abs(w.tam-de.tam) > 0.05*de.tam {
			b.WriteString(` font-size="` + num(w.tam) + `"`)
		}
		if w.clase != de.clase {
			clase(w.clase)
		}
		if largo := num(w.x1 - w.x0); w.x1 > w.x0 && largo != "0" {
			b.WriteString(` textLength="` + largo + `" lengthAdjust="spacingAndGlyphs"`)
		}
		b.WriteString(">" + escaparXML(w.texto) + "</tspan>")
	}
	b.WriteString("</text>\n")
}
