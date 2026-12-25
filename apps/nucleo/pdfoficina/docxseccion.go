// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Un DOCX seguido va en secciones: cambian donde cambia la hoja, el número de columnas o la
// cabecera. Una página nueva solo empieza donde la hoja del PDF se quedó a medias: lo demás se
// reparte solo.

const (
	// hojaLlena es la parte de la zona de texto que ocupa una página que sigue en la siguiente.
	hojaLlena = 0.82
	// margenMinimo es el que se deja aunque la hoja no tenga.
	margenMinimo = 14.0
	// margenDeSiempre es el de abajo de unas hojas que ninguna se llena.
	margenDeSiempre = 72.0
	// holgura es lo que se baja el final de la hoja: con otra letra, el último renglón de una llena
	// saltaría a otra página.
	holgura = 14.0
)

// finDeHoja es hasta dónde puede llegar el texto en unas hojas en las que, como mucho, llega hasta el
// final de esa zona: si acaba lejos de abajo no es que ahí esté el margen.
func finDeHoja(alto float64, zona Caja) float64 {
	margen := alto - zona[3]
	if margen > max(1.5*zona[1], margenDeSiempre) {
		margen = max(margenMinimo, min(zona[1], margenDeSiempre))
	}
	return alto - margen
}

// bloqueSeguido son piezas seguidas con las mismas columnas.
type bloqueSeguido struct {
	hoja     *Hoja // en la que empieza
	columnas [][2]float64
	piezas   []*puesta
	// pagina: empieza en una nueva.
	pagina bool
	// llenas: las columnas van llenas, y el texto pasa solo de una a otra.
	llenas bool
}

func (e *escritorDOCX) seguido() (paresDistintos bool) {
	bloques := e.enBloques()
	if len(bloques) == 0 {
		bloques = []*bloqueSeguido{{hoja: &Hoja{Ancho: 595, Alto: 842}, columnas: [][2]float64{{72, 523}}}}
	}
	c := e.leerCabeceras()
	hoja := -1
	for i, x := range bloques {
		e.bloque(x, &hoja)
		seccion := e.seccion(bloques, i, c)
		if i+1 == len(bloques) && len(e.giradas) > 0 { // las de unas hojas sin nada más
			e.girarHasta(len(e.d.Hojas))
			e.vacio("")
		}
		if i+1 < len(bloques) {
			e.vacio(seccion)
		} else {
			e.b.WriteString(seccion)
		}
	}
	return c.pares
}

// enBloques reparte las piezas.
func (e *escritorDOCX) enBloques() []*bloqueSeguido {
	d := &e.d
	todas, giradas := seguidas(*d)
	e.giradas = giradas
	zonas := zonasDeTexto(*d)
	nuevas := paginasQueEmpiezan(d, zonas)
	var out []*bloqueSeguido
	hoja := -1
	for i := 0; i < len(todas); {
		p := todas[i]
		h := &d.Hojas[p.hoja]
		j := i + 1
		for j < len(todas) && todas[j].hoja == p.hoja {
			j++
		}
		for k, x := range porColumnas(todas[i:j], zonas[p.hoja]) {
			x.hoja = h
			x.pagina = k == 0 && hoja >= 0 && slices.Contains(nuevas[hoja+1:p.hoja+1], true)
			if n := len(out); n > 0 && !x.pagina && out[n-1].sigueEn(x) {
				out[n-1].piezas = append(out[n-1].piezas, x.piezas...)
				continue
			}
			out = append(out, x)
		}
		hoja = p.hoja
		i = j
	}
	return out
}

// sigueEn dice si el siguiente cabe en la misma sección: la misma hoja y las mismas columnas.
func (x *bloqueSeguido) sigueEn(y *bloqueSeguido) bool {
	if len(x.columnas) != len(y.columnas) || math.Abs(x.hoja.Ancho-y.hoja.Ancho) > 1 || math.Abs(x.hoja.Alto-y.hoja.Alto) > 1 {
		return false
	}
	if len(x.columnas) == 1 {
		return true
	}
	for i, c := range x.columnas { // unas páginas pares llevan el margen al otro lado
		if math.Abs(c[1]-c[0]-y.columnas[i][1]+y.columnas[i][0]) > 6 {
			return false
		}
	}
	return x.llenas && y.llenas
}

// zonasDeTexto es, de cada hoja, lo que ocupa su texto, sin la cabecera ni el pie.
func zonasDeTexto(d Documento) []Caja {
	out := make([]Caja, len(d.Hojas))
	for i, h := range d.Hojas {
		z := Caja{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, p := range h.Piezas {
			if p.Papel != "" || p.Giro != 0 || p.Clase == Figura && p.Caja.Ancho() > 0.95*h.Ancho {
				continue
			}
			z = Caja{min(z[0], p.Caja[0]), min(z[1], p.Caja[1]), max(z[2], p.Caja[2]), max(z[3], p.Caja[3])}
			if p.esTexto() && p.Renglones > 1 {
				z[0], z[2] = min(z[0], p.Columna[0]), max(z[2], p.Columna[1])
			}
		}
		z = conSuMargen(z, &h)
		if z[0] > z[2] {
			z = Caja{0.1 * h.Ancho, 0.1 * h.Alto, 0.9 * h.Ancho, 0.9 * h.Alto}
		}
		for k, tope := range [4]float64{margenMinimo, margenMinimo, h.Ancho - margenMinimo, h.Alto - margenMinimo} {
			if k < 2 {
				z[k] = max(z[k], tope)
			} else {
				z[k] = min(z[k], tope)
			}
		}
		out[i] = z
	}
	return out
}

// conSuMargen ensancha la zona de una hoja de renglones sueltos, que acaban donde acaba lo que dicen:
// de ese lado, tanto margen como del otro.
func conSuMargen(z Caja, h *Hoja) Caja {
	izq, der := math.Inf(1), math.Inf(-1) // lo que llega ahí porque ahí está el margen
	for _, p := range h.Piezas {
		suelto := p.esTexto() && p.Renglones == 1 && (p.Alinear == Izquierda || p.Alinear == Derecha && h.RTL)
		if p.Papel == "" && p.Giro == 0 && !suelto {
			izq, der = min(izq, p.Caja[0], p.Columna[0]), max(der, p.Caja[2], p.Columna[1])
		}
	}
	if !h.RTL && der < z[2]-2 {
		z[2] = max(z[2], h.Ancho-z[0])
	} else if h.RTL && izq > z[0]+2 {
		z[0] = min(z[0], h.Ancho-z[2])
	}
	return z
}

// paginasQueEmpiezan dice qué hojas empiezan página en el documento: las que siguen a una que no se
// llenó, las de otro tamaño y las apaisadas, que son diapositivas.
func paginasQueEmpiezan(d *Documento, zonas []Caja) []bool {
	out := make([]bool, len(d.Hojas))
	todas := Caja{0, math.Inf(1), 0, 0}
	for _, z := range zonas {
		todas[3], todas[1] = max(todas[3], z[3]), min(todas[1], z[1])
	}
	arriba := todas[1]
	for i := 1; i < len(d.Hojas); i++ {
		a, b := &d.Hojas[i-1], &d.Hojas[i]
		abajo := finDeHoja(a.Alto, todas)
		out[i] = math.Abs(a.Ancho-b.Ancho) > 1 || math.Abs(a.Alto-b.Alto) > 1 || b.Ancho > b.Alto ||
			zonas[i-1][3]-arriba < hojaLlena*(abajo-arriba)
	}
	return out
}

// porColumnas separa las piezas de una hoja en bloques: las que van a lo ancho y las que van en
// columnas, una al lado de otra.
func porColumnas(ps []*puesta, zona Caja) []*bloqueSeguido {
	todo := [2]float64{zona[0], zona[2]}
	estrecha := func(p *puesta) bool {
		return p.Columna[1]-p.Columna[0] < 0.7*(todo[1]-todo[0]) && p.Columna[1] > p.Columna[0]
	}
	var out []*bloqueSeguido
	for i := 0; i < len(ps); {
		j := i + 1
		for j < len(ps) && estrecha(ps[j]) == estrecha(ps[i]) {
			j++
		}
		x := &bloqueSeguido{columnas: [][2]float64{todo}, piezas: ps[i:j]}
		if estrecha(ps[i]) {
			if cs := columnasDe(ps[i:j]); len(cs) > 1 {
				x.columnas = cs
				x.llenas = x.vanLlenas(zona)
			}
		}
		if n := len(out); n > 0 && len(out[n-1].columnas) == 1 && len(x.columnas) == 1 {
			out[n-1].piezas = append(slices.Clip(out[n-1].piezas), x.piezas...)
		} else {
			out = append(out, x)
		}
		i = j
	}
	return out
}

// columnasDe son las de unas piezas, si se leen una columna detrás de otra. Nada, si van
// mezcladas: entonces van una debajo de otra.
func columnasDe(ps []*puesta) [][2]float64 {
	var out [][2]float64
	for _, p := range ps {
		n := len(out)
		if n > 0 && p.Columna[0] < out[n-1][1]-2 && p.Columna[1] > out[n-1][0]+2 {
			out[n-1] = [2]float64{min(out[n-1][0], p.Columna[0]), max(out[n-1][1], p.Columna[1])}
			continue
		}
		if n > 0 && p.Columna[0] < out[n-1][1]-2 {
			return nil
		}
		out = append(out, p.Columna)
	}
	for i := 1; i < len(out); i++ {
		if out[i][0] < out[i-1][1] {
			return nil
		}
	}
	return out
}

// vanLlenas dice si sus columnas llegan todas al final de la zona, y el texto pasa de una a otra.
func (x *bloqueSeguido) vanLlenas(zona Caja) bool {
	fin := make([]float64, len(x.columnas))
	for _, p := range x.piezas {
		c := x.columnaDe(p)
		fin[c] = max(fin[c], p.Caja[3])
	}
	for _, f := range fin {
		if f < zona[3]-0.08*zona.Alto() {
			return false
		}
	}
	return true
}

func (x *bloqueSeguido) columnaDe(p *puesta) int {
	medio := (p.Columna[0] + p.Columna[1]) / 2
	mejor, lejos := 0, math.Inf(1)
	for i, c := range x.columnas {
		if d := math.Abs((c[0]+c[1])/2 - medio); d < lejos {
			mejor, lejos = i, d
		}
	}
	return mejor
}

// bloque escribe sus piezas. hoja es la última que se ha escrito.
func (e *escritorDOCX) bloque(x *bloqueSeguido, hoja *int) {
	var antes *puesta
	donde := 0
	zonas := map[int][][2]float64{}
	for _, p := range x.piezas {
		if zonas[p.hoja] == nil {
			zonas[p.hoja] = x.enSuHoja(p.hoja)
		}
		if p.hoja != *hoja {
			for n := *hoja + 1; n <= p.hoja; n++ {
				if m := e.d.Hojas[n].Numero; e.marcas[m] && (e.marca == 0 || !e.marcas[e.marca]) {
					e.marca = m
				}
			}
			*hoja = p.hoja
			e.girarHasta(p.hoja)
		}
		c := 0
		if len(x.columnas) > 1 {
			c = x.columnaDe(p)
		}
		var f forma
		hueco := 0.0
		switch {
		case antes == nil && x.pagina || antes != nil && c != donde || antes != nil && antes.hoja != p.hoja:
			f.columna = antes != nil && c != donde && !x.llenas
		case antes != nil:
			hueco = min(p.trasLa(antes), 0.6*e.d.Hojas[p.hoja].Alto)
		}
		e.pieza(p, zonas[p.hoja][c], hueco, f)
		antes, donde = p, c
	}
}

// girarHasta deja listos los textos girados de las hojas que ya han empezado: van en su sitio de la
// hoja, anclados al primer párrafo que se escriba.
func (e *escritorDOCX) girarHasta(hoja int) {
	var b strings.Builder
	antes := e.anclados
	e.anclados = "" // dentro de un cuadro no
	for len(e.giradas) > 0 && e.giradas[0].hoja <= hoja {
		if p := e.giradas[0]; p.esTexto() && len(p.Tramos) > 0 {
			b.WriteString(e.cuadro([]*puesta{p}))
		}
		e.giradas = e.giradas[1:]
	}
	if b.Len() > 0 {
		antes += `<w:r>` + b.String() + `</w:r>`
	}
	e.anclados = antes
}

// enSuHoja son las columnas de la sección en esa hoja: en una de una sola columna, de dónde a dónde
// va su texto allí, que en las páginas pares de un libro es otro sitio.
func (x *bloqueSeguido) enSuHoja(hoja int) [][2]float64 {
	if len(x.columnas) > 1 {
		return x.columnas
	}
	ancho := x.columnas[0][1] - x.columnas[0][0]
	izq, der := math.Inf(1), math.Inf(-1)
	for _, p := range x.piezas {
		if p.hoja == hoja {
			izq, der = min(izq, p.Caja[0], p.Columna[0]), max(der, p.Caja[2], p.Columna[1])
		}
	}
	switch {
	case math.IsInf(izq, 0):
		return x.columnas
	case x.hoja.RTL: // empieza por la derecha
		return [][2]float64{{der - ancho, der}}
	}
	return [][2]float64{{izq, izq + ancho}}
}

// seccion es el <w:sectPr> de un bloque.
func (e *escritorDOCX) seccion(bs []*bloqueSeguido, i int, c *cabecerasDOCX) string {
	x := bs[i]
	h := x.hoja
	var b strings.Builder
	b.WriteString(`<w:sectPr>` + c.refs)
	c.refs = "" // las demás heredan las de la primera
	tipo := "continuous"
	if x.pagina || i == 0 {
		tipo = "nextPage"
	}
	b.WriteString(`<w:type w:val="` + tipo + `"/><w:pgSz w:w="` + veinteavos(h.Ancho) + `" w:h="` + veinteavos(h.Alto) + `"`)
	if h.Ancho > h.Alto {
		b.WriteString(` w:orient="landscape"`)
	}
	zona := e.zonaComun(h)
	ult := x.columnas[len(x.columnas)-1]
	// Un poco más abajo que el último renglón, salvo que ya no haya margen.
	debajo := max(min(margenMinimo, h.Alto-zona[3]), h.Alto-finDeHoja(h.Alto, zona)-holgura)
	b.WriteString(`/><w:pgMar w:top="` + veinteavos(zona[1]) + `" w:right="` + veinteavos(max(0, h.Ancho-ult[1])) + `" w:bottom="` + veinteavos(debajo) +
		`" w:left="` + veinteavos(x.columnas[0][0]) + `" w:header="` + veinteavos(c.arriba) + `" w:footer="` + veinteavos(c.abajo) + `" w:gutter="0"/>`)
	if i == 0 && c.empieza != 0 {
		b.WriteString(`<w:pgNumType w:start="` + strconv.Itoa(c.empieza) + `"/>`)
	}
	if n := len(x.columnas); n > 1 {
		b.WriteString(`<w:cols w:num="` + strconv.Itoa(n) + `" w:equalWidth="0">`)
		for k, col := range x.columnas {
			b.WriteString(`<w:col w:w="` + veinteavos(col[1]-col[0]) + `"`)
			if k+1 < n {
				b.WriteString(` w:space="` + veinteavos(x.columnas[k+1][0]-col[1]) + `"`)
			}
			b.WriteString(`/>`)
		}
		b.WriteString(`</w:cols>`)
	}
	if c.primera {
		b.WriteString(`<w:titlePg/>`)
		c.primera = false
	}
	if h.RTL {
		b.WriteString(`<w:bidi/>`)
	}
	return b.String() + `</w:sectPr>`
}

// zonaComun es la que ocupa el texto en las hojas de ese tamaño.
func (e *escritorDOCX) zonaComun(h *Hoja) Caja {
	out := Caja{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for i, z := range zonasDeTexto(e.d) {
		if x := &e.d.Hojas[i]; math.Abs(x.Ancho-h.Ancho) <= 1 && math.Abs(x.Alto-h.Alto) <= 1 {
			out = Caja{min(out[0], z[0]), min(out[1], z[1]), max(out[2], z[2]), max(out[3], z[3])}
		}
	}
	if math.IsInf(out[0], 0) {
		return Caja{72, 72, h.Ancho - 72, h.Alto - 72}
	}
	return out
}

// --- Cabecera y pie -----------------------------------------------------------------

// cabecerasDOCX es lo que se repite arriba y abajo de las páginas.
type cabecerasDOCX struct {
	refs           string // <w:headerReference> y <w:footerReference>
	pares, primera bool
	arriba, abajo  float64 // a cuánto del borde
	empieza        int     // el número de la primera página, si no es el uno
}

// leerCabeceras busca la cabecera y el pie más repetidos, en las páginas impares y en las pares, y
// los escribe.
func (e *escritorDOCX) leerCabeceras() *cabecerasDOCX {
	c := &cabecerasDOCX{arriba: 36, abajo: 36}
	if len(e.d.Hojas) == 0 {
		return c
	}
	salto, hay := e.saltoDePaginas()
	primera := e.d.Hojas[0].Numero + salto
	if hay && primera != 1 && primera >= 0 {
		c.empieza = primera
	}
	var suyas [3][2]repetido // de [impar, par, la primera] y [cabecera, pie]
	alguna := false
	for k, papel := range [2]Papel{Cabecera, Pie} {
		for par := range 2 {
			suyas[par][k] = e.laMasRepetida(papel, par, salto, hay)
			alguna = alguna || !suyas[par][k].vacio()
		}
		suyas[2][k] = e.loQueRepite(&e.d.Hojas[0], papel, salto, hay)
	}
	if !alguna {
		return c
	}
	if ps := slices.Concat(suyas[0][0].piezas, suyas[1][0].piezas); len(ps) > 0 {
		c.arriba = max(0, slices.MinFunc(ps, func(a, b Pieza) int { return cmp.Compare(a.Caja[1], b.Caja[1]) }).Caja[1])
	}
	if ps := slices.Concat(suyas[0][1].piezas, suyas[1][1].piezas); len(ps) > 0 {
		c.abajo = max(0, e.d.Hojas[0].Alto-slices.MaxFunc(ps, func(a, b Pieza) int { return cmp.Compare(a.Caja[3], b.Caja[3]) }).Caja[3])
	}
	varias := len(e.d.Hojas) > 1
	c.pares = varias && (suyas[0][0].dice() != suyas[1][0].dice() || suyas[0][1].dice() != suyas[1][1].dice())
	suya := 0
	if c.pares && abs(primera)%2 == 0 {
		suya = 1
	}
	c.primera = varias && (suyas[2][0].dice() != suyas[suya][0].dice() || suyas[2][1].dice() != suyas[suya][1].dice())
	e.escribirCabeceras(c, &suyas)
	return c
}

// escribirCabeceras escribe la cabecera y el pie de cada clase de página que los tiene distintos.
func (e *escritorDOCX) escribirCabeceras(c *cabecerasDOCX, suyas *[3][2]repetido) {
	n := 0
	for cual, tipo := range [3]string{"default", "even", "first"} {
		if cual == 1 && !c.pares || cual == 2 && !c.primera {
			continue
		}
		for k, que := range [2]string{"header", "footer"} {
			n++
			nombre := que + strconv.Itoa(n) + ".xml"
			e.repetida(suyas[cual][k], que, nombre)
			c.refs += `<w:` + que + `Reference w:type="` + tipo + `" r:id="` + e.rels.a(que, nombre, false) + `"/>`
		}
	}
}

// repetido es una cabecera o un pie: lo que se lee y lo que lleva detrás.
type repetido struct{ piezas, fondo []Pieza }

func (r repetido) vacio() bool { return len(r.piezas)+len(r.fondo) == 0 }

// dice es algo que solo es igual en los que son iguales. Dónde está cada dibujo cuenta; dónde está el
// texto, que en las pares suele ir al otro lado, no.
func (r repetido) dice() string {
	var b strings.Builder
	for _, p := range r.piezas {
		b.WriteString(p.Texto() + "\n")
		if p.Imagen != nil {
			b.WriteString(strconv.Itoa(len(p.Imagen.Datos)))
		}
	}
	for _, p := range r.fondo {
		fmt.Fprintf(&b, "%.0f %s", p.Caja, p.Relleno)
		if p.Imagen != nil {
			b.WriteString(strconv.Itoa(len(p.Imagen.Datos)))
		}
	}
	return b.String()
}

// numeros son los que hay en un texto, con su sitio.
func numeros(s string) (out [][3]int) {
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i {
			i++
			continue
		}
		if n, err := strconv.Atoi(s[i:j]); err == nil && j-i <= 5 {
			out = append(out, [3]int{i, j, n})
		}
		i = j
	}
	return out
}

// saltoDePaginas es lo que se lleva el número escrito en cada página con el sitio que ocupa.
func (e *escritorDOCX) saltoDePaginas() (salto int, hay bool) {
	votos := map[int]int{}
	for _, h := range e.d.Hojas {
		suyos := map[int]bool{}
		for _, p := range h.Piezas {
			if p.Papel != "" {
				for _, n := range numeros(p.Texto()) {
					suyos[n[2]-h.Numero] = true
				}
			}
		}
		for s := range suyos {
			votos[s]++
		}
	}
	mas := 0
	for s, n := range votos {
		if n > mas || n == mas && abs(s) < abs(salto) {
			salto, mas = s, n
		}
	}
	return salto, mas >= 2 && 2*mas >= len(e.d.Hojas)-1
}

func abs(n int) int { return max(n, -n) }

// laMasRepetida es la de esas páginas que más sale. La de la primera, que puede llevar la suya, solo
// cuenta si no hay otra.
func (e *escritorDOCX) laMasRepetida(papel Papel, par, salto int, numerada bool) (out repetido) {
	var suyas []*Hoja
	for i := range e.d.Hojas {
		if h := &e.d.Hojas[i]; len(e.d.Hojas) == 1 || abs(h.Numero+salto)%2 != par { // las impares, en la posición cero
			suyas = append(suyas, h)
		}
	}
	if len(suyas) > 1 && suyas[0] == &e.d.Hojas[0] {
		suyas = suyas[1:]
	}
	cuantas := map[string]int{}
	mas := 0
	for _, h := range suyas {
		r := e.loQueRepite(h, papel, salto, numerada)
		s := r.dice()
		cuantas[s]++
		if !r.vacio() && cuantas[s] > mas {
			out, mas = r, cuantas[s]
		}
	}
	return out
}

// loQueRepite es la cabecera o el pie de una hoja, con el número de la página como un campo.
func (e *escritorDOCX) loQueRepite(h *Hoja, papel Papel, salto int, numerada bool) (out repetido) {
	for _, p := range h.Piezas {
		if p.Papel == papel {
			if numerada {
				p.Tramos = conSuCampo(p.Tramos, h.Numero+salto)
			}
			out.piezas = append(out.piezas, p)
		}
	}
	for _, p := range h.Fondo {
		if p.Papel == papel {
			out.fondo = append(out.fondo, p)
		}
	}
	return out
}

// conSuCampo cambia el número de la página por el campo que lo dice.
func conSuCampo(ts []Tramo, numero int) []Tramo {
	out := slices.Clone(ts)
	for i := range out {
		for _, n := range numeros(out[i].Texto) {
			if n[2] == numero {
				out[i].Texto = out[i].Texto[:n[0]] + string(campoPagina) + out[i].Texto[n[1]:]
				return out
			}
		}
	}
	return out
}

// repetida escribe una cabecera o un pie.
func (e *escritorDOCX) repetida(r repetido, que, nombre string) {
	cuerpo, rels, anclados := e.b, e.rels, e.anclados
	e.b, e.rels, e.anclados = &strings.Builder{}, &enlaces{}, ""
	for i := range r.fondo {
		e.anclados += e.suelta(&r.fondo[i], true)
	}
	if e.anclados != "" {
		e.anclados = `<w:r>` + e.anclados + `</w:r>`
	}
	etiqueta, estilo := "hdr", "Header"
	if que == "footer" {
		etiqueta, estilo = "ftr", "Footer"
	}
	h := &e.d.Hojas[0]
	zona := e.zonaComun(h)
	columna := [2]float64{zona[0], zona[2]}
	var antes *puesta
	for _, p := range enSuRenglon(colocadas(r.piezas)) {
		if slices.ContainsFunc(r.fondo, func(f Pieza) bool { return f.Relleno != "" && f.Caja.contiene(p.Caja) }) {
			p.Relleno = "" // ya va detrás
		}
		hueco := 0.0
		if antes != nil {
			hueco = p.trasLa(antes)
		}
		if p.Clase == Titulo {
			p.Clase = Parrafo
		}
		if p.esTexto() {
			f := e.formaDe(p, columna)
			f.antes, f.estilo = hueco, estilo
			e.texto(p, f)
		} else {
			e.pieza(p, columna, hueco, forma{estilo: estilo})
		}
		antes = p
	}
	if antes == nil || antes.Clase == Tabla || antes.Clase == Figura && antes.Imagen == nil {
		e.vacio("")
	}
	contenido, suyas := e.b.String(), e.rels
	e.b, e.rels, e.anclados = cuerpo, rels, anclados
	e.p.parte("word/"+nombre, tipoW+que+"+xml", `<w:`+etiqueta+` `+raizDOCX+`>`+contenido+`</w:`+etiqueta+`>`)
	if suyas.n > 0 {
		e.p.parte("word/_rels/"+nombre+".rels", "", suyas.parte())
	}
}
