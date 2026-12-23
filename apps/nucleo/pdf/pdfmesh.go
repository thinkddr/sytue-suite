// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Sombreados de malla: los tipos 4 a 7 de §8.7.4.5.
//
// LOS OTROS SOMBREADOS SON UNA FÓRMULA; ESTOS SON GEOMETRÍA: una lista de TRIÁNGULOS con un
// color en cada vértice. Aquí se decodifica la malla a triángulos, y el mapa de bits los
// pinta con el color interpolado en cada píxel (`pdfraster_degradado.go`). SVG no tiene
// degradado de malla: la página que lleva una va pintada (pedirMapa).
package pdf

import (
	"math"
)

// verticeMalla es un punto de la malla con su color ya resuelto a RGB.
type verticeMalla struct {
	x, y float64
	css  string
}

// trianguloMalla es la unidad que se sabe pintar.
type trianguloMalla struct{ a, b, c verticeMalla }

// Topes de la decodificación. Una malla real tiene decenas o cientos de
// triángulos; los topes existen para que un fichero manipulado no describa un
// millón de polígonos en unos kilobytes comprimidos.
const maxTriangulosMalla = 20000

// lectorDeBits lee campos de anchura arbitraria de un flujo de malla.
//
// Las mallas empaquetan coordenadas de 24 o 32 bits y colores de 8 o 16 SIN
// alinear a byte, así que no hay forma de leerlas con índices normales.
type lectorDeBits struct {
	datos []byte
	pos   int // en BITS
}

// leer saca `n` bits como número sin signo. Devuelve false al agotarse, que es
// la señal de que la malla terminó.
func (r *lectorDeBits) leer(n int) (uint64, bool) {
	if n <= 0 || n > 32 || r.pos+n > len(r.datos)*8 {
		return 0, false
	}
	var v uint64
	for i := range n {
		idx := (r.pos + i) / 8
		bit := (r.datos[idx] >> uint(7-(r.pos+i)%8)) & 1
		v = v<<1 | uint64(bit)
	}
	r.pos += n
	return v, true
}

// alinearAByte descarta lo que quede del byte en curso. Los tipos 4, 6 y 7
// alinean cada vértice o parche, y sin esto el siguiente sale desplazado unos
// bits y la malla se convierte en ruido.
func (r *lectorDeBits) alinearAByte() {
	if r.pos%8 != 0 {
		r.pos += 8 - r.pos%8
	}
}

func (r *lectorDeBits) agotado() bool { return r.pos >= len(r.datos)*8 }

// escritorDeBits es el contrario de lectorDeBits.
type escritorDeBits struct {
	bytes []byte
	bits  int
}

func (w *escritorDeBits) poner(v uint64, n int) {
	for i := n - 1; i >= 0; i-- {
		if w.bits%8 == 0 {
			w.bytes = append(w.bytes, 0)
		}
		if (v>>uint(i))&1 == 1 {
			w.bytes[len(w.bytes)-1] |= 1 << uint(7-w.bits%8)
		}
		w.bits++
	}
}

func (w *escritorDeBits) alinear() {
	for w.bits%8 != 0 {
		w.poner(0, 1)
	}
}

// parametrosMalla son los campos comunes a los cuatro tipos.
type parametrosMalla struct {
	bitsCoord   int
	bitsComp    int
	bitsBandera int
	decode      []float64
	ec          *espacioColor
	// fn, si no es nil, convierte UN parámetro en color: con /Function la malla
	// guarda un valor t por vértice en vez de los componentes del color.
	fn *funcionPDF
	// comps es cuántos números de color trae cada vértice.
	comps int
}

func (l *lienzo) parametrosDeMalla(dict pdfDict) (parametrosMalla, bool) {
	var p parametrosMalla
	ent := func(clave pdfName) int {
		v, _ := comoInt(l.d.resolver(dict[clave]))
		return v
	}
	p.bitsCoord = ent("BitsPerCoordinate")
	p.bitsComp = ent("BitsPerComponent")
	p.bitsBandera = ent("BitsPerFlag")
	p.decode = l.reales(dict["Decode"])
	p.ec = l.espacio(dict["ColorSpace"], 0)
	p.fn = l.funcion(dict["Function"], 0)

	p.comps = p.ec.componentes()
	if p.ec.clase == "Indexed" {
		p.comps = 1
	}
	if p.fn != nil {
		// Con /Function el vértice guarda UN parámetro, no el color entero.
		p.comps = 1
	}
	// La validación importa: con anchuras absurdas el lector devolvería basura
	// consistente, que es la peor clase de fallo — una malla plausible y mal.
	if p.bitsCoord < 1 || p.bitsCoord > 32 || p.bitsComp < 1 || p.bitsComp > 32 {
		return p, false
	}
	if len(p.decode) < 4+2*p.comps {
		return p, false
	}
	return p, true
}

// leerVertice saca un vértice: coordenadas y color, cada campo con su anchura y
// pasado por /Decode.
func (p parametrosMalla) leerVertice(r *lectorDeBits) (verticeMalla, bool) {
	var v verticeMalla
	bx, ok := r.leer(p.bitsCoord)
	if !ok {
		return v, false
	}
	by, ok := r.leer(p.bitsCoord)
	if !ok {
		return v, false
	}
	maxCoord := math.Pow(2, float64(p.bitsCoord)) - 1
	v.x = p.decode[0] + float64(bx)/maxCoord*(p.decode[1]-p.decode[0])
	v.y = p.decode[2] + float64(by)/maxCoord*(p.decode[3]-p.decode[2])

	comps, ok := p.leerComponentes(r)
	if !ok {
		return v, false
	}
	if p.fn != nil {
		comps = p.fn.evaluar(comps[0])
	}
	v.css = p.ec.css(comps)
	return v, true
}

// trianguloDeMalla decodifica los tipos 4 y 5 a una lista de triángulos.
func (l *lienzo) trianguloDeMalla(st *pdfStream, tipo int) ([]trianguloMalla, bool) {
	datos, err := l.d.datosDeFlujo(st)
	if err != nil {
		return nil, false
	}
	p, ok := l.parametrosDeMalla(st.Dict)
	if !ok {
		return nil, false
	}
	r := &lectorDeBits{datos: datos}

	switch tipo {
	case 4:
		return mallaLibre(r, p)
	case 5:
		filas, ok := comoInt(l.d.resolver(st.Dict["VerticesPerRow"]))
		if !ok {
			return nil, false
		}
		return mallaEnRejilla(r, p, filas)
	}
	return nil, false
}

// mallaLibre lee el tipo 4: cada vértice lleva una BANDERA que dice si empieza
// un triángulo nuevo o continúa el anterior.
//
// Bandera 0 = arranca uno nuevo y hay que leer los tres vértices; 1 = tira del
// segundo y tercero del anterior; 2 = del primero y el tercero. Es una tira de
// triángulos, y confundir 1 con 2 la retuerce sin dar ningún error.
func mallaLibre(r *lectorDeBits, p parametrosMalla) ([]trianguloMalla, bool) {
	if p.bitsBandera < 1 || p.bitsBandera > 32 {
		return nil, false
	}
	var out []trianguloMalla
	var va, vb, vc verticeMalla
	tengo := 0

	for len(out) < maxTriangulosMalla && !r.agotado() {
		bandera, ok := r.leer(p.bitsBandera)
		if !ok {
			break
		}
		v, ok := p.leerVertice(r)
		if !ok {
			break
		}
		r.alinearAByte()

		switch {
		case bandera == 0 || tengo < 3:
			if bandera == 0 && tengo == 3 {
				tengo = 0
			}
			// Un triángulo nuevo son TRES vértices con su propia bandera cada uno.
			if tengo < 2 {
				if tengo == 0 {
					va = v
				} else {
					vb = v
				}
				tengo++
				continue
			}
			vc = v
			tengo = 3
		case bandera == 1:
			va, vb, vc = vb, vc, v
		default: // bandera 2
			vb, vc = vc, v
		}
		out = append(out, trianguloMalla{va, vb, vc})
	}
	return out, len(out) > 0
}

// mallaEnRejilla lee el tipo 5: sin banderas, los vértices vienen por filas de
// `porFila` y se triangulan entre filas consecutivas.
func mallaEnRejilla(r *lectorDeBits, p parametrosMalla, porFila int) ([]trianguloMalla, bool) {
	if porFila < 2 || porFila > 8192 {
		return nil, false
	}
	var anterior []verticeMalla
	var out []trianguloMalla

	for len(out) < maxTriangulosMalla {
		fila := make([]verticeMalla, 0, porFila)
		for range porFila {
			v, ok := p.leerVertice(r)
			if !ok {
				return out, len(out) > 0
			}
			fila = append(fila, v)
		}
		if len(anterior) == porFila {
			// Cada cuadrilátero entre dos filas son dos triángulos.
			for i := 0; i+1 < porFila; i++ {
				out = append(out,
					trianguloMalla{anterior[i], anterior[i+1], fila[i]},
					trianguloMalla{anterior[i+1], fila[i+1], fila[i]})
			}
		}
		// Sin más tope que el de triángulos: uno sobre «vértices por fila ×
		// triángulos» cortaba en la fila 50 una rejilla de 70 × 60 que no llega a
		// la mitad del tope (perf_shadings_mesh_triangles.pdf), y la página
		// quedaba con una franja en blanco.
		anterior = fila
	}
	return out, len(out) > 0
}

// mallaDeSombreado devuelve los triángulos de un sombreado si es de malla.
//
// Es la ÚNICA puerta: quien pinta un sombreado pregunta aquí primero y, si dice
// que no, sigue por el camino de los degradados. Así el conocimiento de qué tipos
// son malla vive en un solo sitio.
func (l *lienzo) mallaDeSombreado(sh pdfObj) ([]trianguloMalla, bool) {
	// Los datos de una malla van en el CUERPO del flujo, así que un sombreado
	// declarado como diccionario suelto no puede ser de malla.
	st, ok := sh.(*pdfStream)
	if !ok {
		return nil, false
	}
	tipo, _ := comoEntero(l.d.resolver(st.Dict["ShadingType"]))
	switch tipo {
	case 4, 5:
		return l.trianguloDeMalla(st, int(tipo))
	case 6, 7:
		return l.parchesDeMalla(st, int(tipo))
	}
	return nil, false
}

// --- Parches Coons y tensor (tipos 6 y 7) ------------------------------------

// pasosDelParche es en cuántos trozos se divide cada lado del parche al
// triangularlo. Ocho por lado son 128 triángulos por parche: suficiente para que
// una curva de Bézier no se vea poligonal y poco para que una portada con veinte
// parches siga siendo un SVG manejable. Es el máximo: con muchos parches se
// usan menos (ver pasosParaParches).
const pasosDelParche = 8

// pasosParaParches reparte el tope de triángulos entre los parches que puede
// traer el flujo. Con ocho pasos fijos, el tope cortaba la malla en el parche
// 156 y el resto de la página quedaba en blanco (perf_shadings_mesh_patches.pdf
// trae 216). Se cuenta por lo alto —como si todos fueran de los que heredan un
// borde, que ocupan menos— para que no falte ninguno: un parche con una rejilla
// algo más gruesa no se nota, porque el color se interpola dentro de cada
// triángulo; uno que falta deja un hueco.
func pasosParaParches(bytesDatos, bitsMinimosPorParche int) int {
	if bitsMinimosPorParche <= 0 {
		return pasosDelParche
	}
	parches := max(1, bytesDatos*8/bitsMinimosPorParche)
	pasos := int(math.Sqrt(float64(maxTriangulosMalla) / float64(2*parches)))
	return max(2, min(pasosDelParche, pasos))
}

// maxParches acota cuántos se leen de un flujo.
const maxParches = 2000

// parchesDeMalla decodifica los tipos 6 (Coons) y 7 (tensor).
//
// LA DIFERENCIA ENTRE LOS DOS ES CASI NADA para lo que aquí se hace: el tensor
// trae cuatro puntos de control INTERIORES además de los doce del borde. Esos
// cuatro solo curvan el interior de la superficie, así que se leen y se
// descartan; el borde —que es lo que se ve— es idéntico.
//
// Un parche son cuatro curvas de Bézier cúbicas encadenadas y un color en cada
// esquina. Se evalúa la superficie de Coons en una rejilla y se triangula: con
// eso el degradado sigue las curvas del borde en vez de recortarlas en recto.
func (l *lienzo) parchesDeMalla(st *pdfStream, tipo int) ([]trianguloMalla, bool) {
	datos, err := l.d.datosDeFlujo(st)
	if err != nil {
		return nil, false
	}
	p, ok := l.parametrosDeMalla(st.Dict)
	if !ok || p.bitsBandera < 1 || p.bitsBandera > 32 {
		return nil, false
	}
	puntosPorParche := 12
	if tipo == 7 {
		puntosPorParche = 16
	}

	r := &lectorDeBits{datos: datos}
	var out []trianguloMalla
	// El parche anterior hace falta porque una bandera distinta de 0 REUTILIZA uno
	// de sus bordes y dos de sus colores: así se encadenan sin repetir datos.
	var previo *parcheCoons
	pasos := pasosParaParches(len(datos),
		p.bitsBandera+2*p.bitsCoord*(puntosPorParche-4)+2*p.bitsComp*p.comps)

	for parches := 0; len(out) < maxTriangulosMalla && parches < maxParches; parches++ {
		if r.agotado() {
			break
		}
		bandera, ok := r.leer(p.bitsBandera)
		if !ok {
			break
		}
		// Con bandera 0 vienen los 12 (o 16) puntos y los 4 colores; con 1, 2 o 3
		// se heredan un borde y dos colores del parche anterior, así que solo
		// llegan 8 (o 12) puntos y 2 colores.
		nuevos, colores := puntosPorParche, 4
		if bandera != 0 && previo != nil {
			nuevos, colores = puntosPorParche-4, 2
		}

		pts := make([][2]float64, 0, nuevos)
		fallo := false
		for i := 0; i < nuevos; i++ {
			x, ok1 := r.leer(p.bitsCoord)
			y, ok2 := r.leer(p.bitsCoord)
			if !ok1 || !ok2 {
				fallo = true
				break
			}
			maxCoord := math.Pow(2, float64(p.bitsCoord)) - 1
			pts = append(pts, [2]float64{
				p.decode[0] + float64(x)/maxCoord*(p.decode[1]-p.decode[0]),
				p.decode[2] + float64(y)/maxCoord*(p.decode[3]-p.decode[2]),
			})
		}
		if fallo {
			break
		}
		cols := make([]string, 0, colores)
		ts := make([]float64, 0, colores)
		for i := 0; i < colores; i++ {
			css, t, ok := p.leerColor(r)
			if !ok {
				fallo = true
				break
			}
			cols = append(cols, css)
			ts = append(ts, t)
		}
		if fallo {
			break
		}
		r.alinearAByte()

		parche, ok := ensamblarParche(bandera, pts, cols, ts, p.fn, p.ec, previo)
		if !ok {
			break
		}
		out = append(out, parche.triangular(pasos)...)
		copia := *parche
		previo = &copia
	}
	return out, len(out) > 0
}

// leerComponentes saca los números de un color, pasados por /Decode.
func (p parametrosMalla) leerComponentes(r *lectorDeBits) ([]float64, bool) {
	maxComp := math.Pow(2, float64(p.bitsComp)) - 1
	comps := make([]float64, 0, p.comps)
	for i := 0; i < p.comps; i++ {
		b, ok := r.leer(p.bitsComp)
		if !ok {
			return nil, false
		}
		lo, hi := p.decode[4+2*i], p.decode[5+2*i]
		comps = append(comps, lo+float64(b)/maxComp*(hi-lo))
	}
	return comps, true
}

// leerColor saca solo el color de un vértice, sin coordenadas. Los parches los
// traen aparte de los puntos, al contrario que las mallas de triángulos.
func (p parametrosMalla) leerColor(r *lectorDeBits) (string, float64, bool) {
	comps, ok := p.leerComponentes(r)
	if !ok {
		return "", 0, false
	}
	var t float64
	if p.fn != nil {
		t = comps[0]
		comps = p.fn.evaluar(t)
	}
	return p.ec.css(comps), t, true
}

// parcheCoons es un parche listo para triangular: los doce puntos del borde en
// el orden de la especificación y el color de las cuatro esquinas.
type parcheCoons struct {
	// borde son los 12 puntos de control, empezando en la esquina 1 y dando la
	// vuelta (§8.7.4.5.7, figura 46).
	borde [12][2]float64
	// colores son las esquinas 1 a 4, en el mismo sentido que el borde.
	colores [4]string
	t       [4]float64
	fn      *funcionPDF
	ec      *espacioColor
}

// ensamblarParche coloca los puntos y colores nuevos en su sitio, heredando del
// anterior lo que la bandera diga.
//
// LAS BANDERAS SON EL SITIO DONDE ESTO SE ROMPE EN SILENCIO. Cada una dice qué
// BORDE del parche previo se reutiliza como primer borde del nuevo, y por tanto
// qué dos colores se heredan. Equivocarse no da error: encaja los parches por el
// lado equivocado y el degradado sale retorcido.
func ensamblarParche(
	bandera uint64, pts [][2]float64, cols []string, ts []float64,
	fn *funcionPDF, ec *espacioColor, previo *parcheCoons,
) (*parcheCoons, bool) {
	p := &parcheCoons{fn: fn, ec: ec}
	if bandera == 0 || previo == nil {
		if len(pts) < 12 || len(cols) < 4 {
			return nil, false
		}
		copy(p.borde[:], pts[:12])
		copy(p.colores[:], cols[:4])
		copy(p.t[:], ts[:4])
		return p, true
	}
	if len(pts) < 8 || len(cols) < 2 {
		return nil, false
	}

	// El borde heredado según la bandera, con sus dos colores. Los índices salen
	// de la tabla 85 de la especificación.
	var heredado [4][2]float64
	var c1, c2 string
	var t1, t2 float64
	switch bandera {
	case 1:
		heredado = [4][2]float64{previo.borde[3], previo.borde[4], previo.borde[5], previo.borde[6]}
		c1, c2 = previo.colores[1], previo.colores[2]
		t1, t2 = previo.t[1], previo.t[2]
	case 2:
		heredado = [4][2]float64{previo.borde[6], previo.borde[7], previo.borde[8], previo.borde[9]}
		c1, c2 = previo.colores[2], previo.colores[3]
		t1, t2 = previo.t[2], previo.t[3]
	default: // 3
		heredado = [4][2]float64{previo.borde[9], previo.borde[10], previo.borde[11], previo.borde[0]}
		c1, c2 = previo.colores[3], previo.colores[0]
		t1, t2 = previo.t[3], previo.t[0]
	}
	p.borde[0], p.borde[1], p.borde[2], p.borde[3] = heredado[0], heredado[1], heredado[2], heredado[3]
	copy(p.borde[4:], pts[:8])
	p.colores[0], p.colores[1] = c1, c2
	p.colores[2], p.colores[3] = cols[0], cols[1]
	p.t[0], p.t[1] = t1, t2
	p.t[2], p.t[3] = ts[0], ts[1]
	return p, true
}

// triangular evalúa la superficie de Coons en una rejilla y devuelve triángulos.
func (p *parcheCoons) triangular(n int) []trianguloMalla {
	rejilla := make([][]verticeMalla, n+1)
	for i := 0; i <= n; i++ {
		rejilla[i] = make([]verticeMalla, n+1)
		u := float64(i) / float64(n)
		for j := 0; j <= n; j++ {
			v := float64(j) / float64(n)
			x, y := p.superficie(u, v)
			rejilla[i][j] = verticeMalla{x: x, y: y, css: p.colorEn(u, v)}
		}
	}

	out := make([]trianguloMalla, 0, n*n*2)
	for i := range n {
		for j := range n {
			out = append(out,
				trianguloMalla{rejilla[i][j], rejilla[i+1][j], rejilla[i][j+1]},
				trianguloMalla{rejilla[i+1][j], rejilla[i+1][j+1], rejilla[i][j+1]})
		}
	}
	return out
}

// superficie evalúa el parche de Coons en (u,v).
//
// La fórmula (§8.7.4.5.7) es la suma de las dos interpolaciones lineales entre
// bordes opuestos MENOS la interpolación bilineal de las cuatro esquinas. Ese
// último término es el que se resta para no contar dos veces las esquinas; sin
// él la superficie se abomba.
func (p *parcheCoons) superficie(u, v float64) (float64, float64) {
	// Los cuatro bordes como curvas de Bézier cúbicas, en el orden del borde.
	c1 := bezier(p.borde[0], p.borde[1], p.borde[2], p.borde[3], v)   // esquina 1 → 2
	c2 := bezier(p.borde[3], p.borde[4], p.borde[5], p.borde[6], u)   // 2 → 3
	c3 := bezier(p.borde[6], p.borde[7], p.borde[8], p.borde[9], 1-v) // 3 → 4
	c4 := bezier(p.borde[9], p.borde[10], p.borde[11], p.borde[0], 1-u)

	e1, e2, e3, e4 := p.borde[0], p.borde[3], p.borde[6], p.borde[9]
	coord := func(k int) float64 {
		lineal1 := (1-u)*c1[k] + u*c3[k]
		lineal2 := (1-v)*c4[k] + v*c2[k]
		bilineal := (1-u)*(1-v)*e1[k] + (1-u)*v*e2[k] + u*v*e3[k] + u*(1-v)*e4[k]
		return lineal1 + lineal2 - bilineal
	}
	return coord(0), coord(1)
}

// colorEn interpola bilinealmente los cuatro colores de las esquinas, o el
// parámetro escalar t cuando el sombreado lleva /Function (§8.7.4.5.7).
func (p *parcheCoons) colorEn(u, v float64) string {
	if p.fn != nil && p.ec != nil {
		arriba := p.t[0]*(1-v) + p.t[1]*v
		abajo := p.t[3]*(1-v) + p.t[2]*v
		t := arriba*(1-u) + abajo*u
		return p.ec.css(p.fn.evaluar(t))
	}
	arriba := mezclarPeso(p.colores[0], p.colores[1], v)
	abajo := mezclarPeso(p.colores[3], p.colores[2], v)
	return mezclarPeso(arriba, abajo, u)
}

// mezclarPeso interpola dos colores con peso `t` en el segundo.
func mezclarPeso(a, b string, t float64) string {
	ra, ga, ba := desdeCSS(a)
	rb, gb, bb := desdeCSS(b)
	lerp := func(x, y byte) float64 {
		return (float64(x)*(1-t) + float64(y)*t) / 255
	}
	return cssRGB(lerp(ra, rb), lerp(ga, gb), lerp(ba, bb))
}

// bezier evalúa una cúbica en `t`.
func bezier(p0, p1, p2, p3 [2]float64, t float64) [2]float64 {
	s := 1 - t
	a, b, c, d := s*s*s, 3*s*s*t, 3*s*t*t, t*t*t
	return [2]float64{
		a*p0[0] + b*p1[0] + c*p2[0] + d*p3[0],
		a*p0[1] + b*p1[1] + c*p2[1] + d*p3[1],
	}
}
