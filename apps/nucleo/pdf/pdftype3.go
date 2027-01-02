// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Fuentes de tipo 3, que son las raras y las que más desconciertan cuando no se
// dibujan.
//
// UNA FUENTE DE TIPO 3 NO TIENE CONTORNOS: cada glifo es un FLUJO DE CONTENIDO
// (§9.6.5). Donde una TrueType guarda curvas, esta guarda «pinta un rectángulo
// aquí y una línea allá», con los mismos operadores que una página. Por eso no se
// puede reemitir como `@font-face` ni sustituir por una familia parecida: no es
// una tipografía, es un programa de dibujo por carácter.
//
// Quién las usa: TeX antiguo con fuentes de mapa de bits, generadores que
// vectorizan símbolos propios, planos de CAD con su simbología, y programas de
// laboratorio que dibujan sus unidades. Aparecen poco, pero cuando aparecen son
// TODO el contenido de la página — un documento con una fórmula en tipo 3 sin
// dibujar no es un documento con un hueco, es una página en blanco.
//
// Antes de esto se reservaba el avance y no se pintaba nada: el texto caía en su
// sitio y no se veía. Ahora se ejecuta el flujo de cada glifo con el mismo
// intérprete que dibuja la página, que es lo que evita tener dos.
package pdf

import (
	"image"
	"math"
)

// maxGlifosTipo3PorCadena acota cuántos glifos se dibujan de una sola cadena.
// Cada uno es un flujo de contenido, así que una línea de mil caracteres son mil
// ejecuciones: hay que poder pintar una fórmula, no un libro entero en tipo 3.
const maxGlifosTipo3PorCadena = 512

// type3 es lo que hace falta para dibujar los glifos de una fuente de tipo 3.
type type3 struct {
	// matriz lleva del espacio del glifo al del texto. NO es 1/1000 como en las
	// demás fuentes: la declara el documento y puede ser cualquier cosa.
	matriz matriz
	// alto es el de su /FontBBox, en unidades del glifo. 0 si no lo dice.
	alto float64
	// bbox es /FontBBox en unidades del glifo, si tiene superficie.
	bbox      [4]float64
	tieneBBox bool
	// procs es el /CharProcs: nombre de glifo → flujo que lo dibuja.
	procs pdfDict
	// codificacion traduce el código del carácter al nombre de su glifo, que es
	// la única vía: en tipo 3 /Encoding /Differences no es un adorno, es
	// obligatorio para poder encontrar el dibujo.
	codificacion map[byte]pdfName
	// recursos son los del glifo. Un glifo puede usar imágenes y otras fuentes.
	recursos pdfDict
	// leidos son los flujos de los glifos ya descomprimidos, hasta
	// maxBytesGlifosLeidos entre todos: un texto en tipo 3 repite los mismos
	// glifos cientos de veces, y cada vez se descomprimía su flujo otra vez.
	leidos      map[pdfName]glifoLeido
	bytesLeidos int
	// cajasD1 guarda la caja declarada por d1 (o /FontBBox) de cada glifo.
	cajasD1 map[pdfName]cajaGlifoType3
}

type cajaGlifoType3 struct {
	caja [4]float64
	ok   bool
}

// glifoLeido es lo que dio descomprimir el flujo de un glifo.
type glifoLeido struct {
	datos []byte
	err   error
}

// maxBytesGlifosLeidos acota lo que se guarda descomprimido de los glifos de una
// fuente de tipo 3 mientras se pinta una página; lo que no cabe se descomprime
// cada vez, como antes.
const maxBytesGlifosLeidos = 8 << 20

// contenido es el flujo descomprimido del glifo `nombre`, que es `flujo`: el
// guardado si ya se leyó.
func (t *type3) contenido(d *PDFDoc, nombre pdfName, flujo *pdfStream) ([]byte, error) {
	if g, ok := t.leidos[nombre]; ok {
		return g.datos, g.err
	}
	datos, err := d.datosParaPintar(flujo)
	if t.bytesLeidos+len(datos) <= maxBytesGlifosLeidos {
		if t.leidos == nil {
			t.leidos = map[pdfName]glifoLeido{}
		}
		t.leidos[nombre] = glifoLeido{datos, err}
		t.bytesLeidos += len(datos)
	}
	return datos, err
}

// leerType3 rellena los datos de la fuente si es de tipo 3; devuelve nil si no.
func (l *lienzo) leerType3(fd pdfDict) *type3 {
	if s, _ := l.d.resolver(fd["Subtype"]).(pdfName); s != "Type3" {
		return nil
	}
	t := &type3{
		// La identidad NO es un valor por defecto razonable aquí —el espacio del
		// glifo suele ser de miles de unidades—, pero es mejor que no pintar: sin
		// /FontMatrix el documento está roto y esto al menos dibuja algo.
		matriz:       matriz{0.001, 0, 0, 0.001, 0, 0},
		codificacion: map[byte]pdfName{},
	}
	if fm, ok := l.d.resolver(fd["FontMatrix"]).(pdfArray); ok && len(fm) >= 6 {
		for i := range 6 {
			t.matriz[i] = comoReal(l.d.resolver(fm[i]))
		}
	}
	if caja, ok := l.d.resolver(fd["FontBBox"]).(pdfArray); ok && len(caja) >= 4 {
		x0, y0 := comoReal(l.d.resolver(caja[0])), comoReal(l.d.resolver(caja[1]))
		x1, y1 := comoReal(l.d.resolver(caja[2])), comoReal(l.d.resolver(caja[3]))
		t.alto = math.Abs(y1 - y0)
		if finitos(x0, y0, x1, y1) && x1 > x0 && y1 > y0 {
			t.bbox, t.tieneBBox = [4]float64{x0, y0, x1, y1}, true
		}
	}
	t.procs, _ = l.d.resolver(fd["CharProcs"]).(pdfDict)
	t.recursos, _ = l.d.resolver(fd["Resources"]).(pdfDict)
	if t.procs == nil {
		return nil // sin dibujos no hay nada que hacer
	}

	l.leerCodificacionType3(fd, t.procs, t.codificacion)
	if len(t.codificacion) == 0 {
		return nil // no hay forma de saber qué dibujo va con qué código
	}
	return t
}

// leerCodificacionType3 carga primero los nombres de la codificación base (si
// existen en /CharProcs) y aplica encima /Differences.
func (l *lienzo) leerCodificacionType3(fd, procs pdfDict, codificacion map[byte]pdfName) {
	var baseEnc pdfName
	var difs pdfArray
	switch v := l.d.resolver(fd["Encoding"]).(type) {
	case pdfName:
		baseEnc = v
	case pdfDict:
		baseEnc, _ = l.d.resolver(v["BaseEncoding"]).(pdfName)
		difs, _ = l.d.resolver(v["Differences"]).(pdfArray)
	default:
		return
	}
	if baseEnc != "" && procs != nil {
		for c := range 256 {
			nom := nombreGlifoCodificacionBase(baseEnc, byte(c))
			if nom != "" && procs[pdfName(nom)] != nil {
				codificacion[byte(c)] = pdfName(nom)
			}
		}
	}
	codigo := 0
	for _, e := range difs {
		switch v := l.d.resolver(e).(type) {
		case int64:
			if v < 0 || v >= 256 {
				codigo = 256
			} else {
				codigo = int(v)
			}
		case float64:
			if v >= 0 && v < 256 {
				codigo = int(v)
			} else {
				codigo = 256
			}
		case pdfName:
			if codigo >= 0 && codigo < 256 {
				codificacion[byte(codigo)] = v
			}
			codigo++
		}
	}
}

// dibujarGlifosType3 pinta uno a uno los glifos de la cadena y devuelve si pintó
// alguno.
//
// El bucle avanza la matriz de texto glifo a glifo, al contrario que el camino
// normal —que emite un `<text>` por cadena—: aquí cada glifo es un dibujo
// independiente y necesita su propia transformación.
func (e *ejecucion) dibujarGlifosType3(f *fuentePDF, codigos pdfString) bool {
	t := f.type3
	if t == nil || e.l.prof > maxProfundidadXObject {
		return false
	}
	// Modo 3 y 7 son invisibles: el avance ya lo hace quien llama, y ejecutar los
	// flujos para no pintar nada sería trabajo tirado.
	if e.estado.modoRender == 3 || e.estado.modoRender == 7 {
		return false
	}

	defer func(finas bool) { e.l.opts.LineasFinas = finas }(e.l.opts.LineasFinas)
	e.l.opts.LineasFinas = false // sus trazos son la letra
	for i, codigo := range codigos {
		if i >= maxGlifosTipo3PorCadena {
			break
		}
		nombre, hay := t.codificacion[codigo]
		if !hay {
			e.avanzarUnGlifo(f, codigo)
			continue
		}
		flujo, ok := e.l.d.resolver(t.procs[nombre]).(*pdfStream)
		if !ok {
			e.avanzarUnGlifo(f, codigo)
			continue
		}
		contenido, err := t.contenido(e.l.d, nombre, flujo)
		if err != nil {
			e.avanzarUnGlifo(f, codigo)
			continue
		}

		// La matriz del glifo: su propio espacio → texto → página. El tamaño de
		// fuente y la escala horizontal entran aquí y no en el avance, porque el
		// dibujo se escala con ellos.
		escala := matriz{e.estado.tamano * e.estado.escalaH, 0, 0, e.estado.tamano, 0, e.estado.subida}
		sub := e.estado
		sub.ctm = t.matriz.por(escala).por(e.tm).por(e.estado.ctm)
		// La fuente NO se hereda: un glifo que use texto declara la suya, y dejar
		// la de tipo 3 puesta abriría una recursión de un glifo dibujándose a sí
		// mismo.
		sub.fuente = nil

		recursos := t.recursos
		if recursos == nil {
			recursos = e.recursos // heredar los de la página, como un formulario
		}
		if e.pintarGlifoType3Cacheado(t, nombre, contenido, recursos, sub) {
			e.avanzarUnGlifo(f, codigo)
			continue
		}
		e.l.prof++
		if e.l.r != nil {
			e.l.r.enGlifoType3++
		}
		e.l.ejecutar(contenido, recursos, sub)
		if e.l.r != nil {
			e.l.r.enGlifoType3--
		}
		e.l.prof--

		e.avanzarUnGlifo(f, codigo)
	}
	// La matriz de texto ya avanzó código a código (incluidos los espacios sin
	// entrada en /CharProcs), así que `mostrar` no debe volver a avanzar `e.tm`.
	return true
}

type claveGlifoType3 struct {
	t          *type3
	nombre     pdfName
	relleno    string
	trazo      string
	grosor     int32
	a, b, c, d int64
	fx, fy     int8
}

type glifoType3Pintado struct {
	img        *image.RGBA
	offX, offY int
}

const (
	maxLadoGlifoType3  = 256
	maxPixelesType3    = 4 << 20
	fasesSubpixelType3 = 8
)

// cajaDeGlifo devuelve la caja en unidades del glifo: la del operador d1 si la
// declara al principio, o /FontBBox si tiene superficie.
func (t *type3) cajaDeGlifo(d *PDFDoc, nombre pdfName, datos []byte) ([4]float64, bool) {
	if c, ok := t.cajasD1[nombre]; ok {
		return c.caja, c.ok
	}
	res := cajaGlifoType3{caja: t.bbox, ok: t.tieneBBox}
	var v []float64
	lx := &pdfLexer{buf: datos}
	for len(v) <= 6 {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) || !empiezaObjeto(lx.buf[lx.pos]) {
			break
		}
		o, err := d.parsearObjeto(lx)
		if err != nil {
			break
		}
		v = append(v, comoReal(o))
	}
	if len(v) == 6 && lx.operador() == "d1" && finitos(v...) && v[4] > v[2] && v[5] > v[3] {
		res = cajaGlifoType3{caja: [4]float64{v[2], v[3], v[4], v[5]}, ok: true}
	}
	if t.cajasD1 == nil {
		t.cajasD1 = map[pdfName]cajaGlifoType3{}
	}
	t.cajasD1[nombre] = res
	return res.caja, res.ok
}

func (e *ejecucion) puedeCachearType3(t *type3, sub estadoG) bool {
	r := e.l.r
	if r == nil || !e.l.soloRaster || r.tintas != nil || r.capta != nil || r.enGlifoType3 > 0 || r.necesitaForma() {
		return false
	}
	if e.l.prof > 0 && t.recursos == nil {
		return false
	}
	return sub.mezcla == "" && sub.mascara == nil && sub.transferencia == nil &&
		sub.patRelleno == nil && sub.patTrazo == nil &&
		!sub.sobreRelleno && !sub.sobreTrazo &&
		sub.alfaRelleno == 1 && sub.alfaTrazo == 1 && sub.modoRender == 0
}

func cajaPixelesGlifoType3(caja [4]float64, m matriz, esc, dx, dy float64, pad int) (minX, minY, w, h int, ok bool) {
	xMin, yMin := math.Inf(1), math.Inf(1)
	xMax, yMax := math.Inf(-1), math.Inf(-1)
	for _, q := range [4][2]float64{{caja[0], caja[1]}, {caja[2], caja[1]}, {caja[2], caja[3]}, {caja[0], caja[3]}} {
		px := (m[0]*q[0]+m[2]*q[1])*esc + dx
		py := (m[1]*q[0]+m[3]*q[1])*esc + dy
		xMin, xMax = min(xMin, px), max(xMax, px)
		yMin, yMax = min(yMin, py), max(yMax, py)
	}
	minX, minY = int(math.Floor(xMin))-pad, int(math.Floor(yMin))-pad
	maxX, maxY := int(math.Ceil(xMax))+pad, int(math.Ceil(yMax))+pad
	w, h = maxX-minX, maxY-minY
	return minX, minY, w, h, w > 0 && h > 0 && w <= maxLadoGlifoType3 && h <= maxLadoGlifoType3
}

// pintarGlifoType3Cacheado pinta un glifo Type 3 reutilizando su mapa de bits
// en la página cuando el estado gráfico es corriente y la caja del glifo cabe
// en el tope. Devuelve false si hay que ejecutarlo directo sobre la página.
func (e *ejecucion) pintarGlifoType3Cacheado(t *type3, nombre pdfName, contenido []byte, recursos pdfDict, sub estadoG) bool {
	if !e.puedeCachearType3(t, sub) {
		return false
	}
	r := e.l.r
	caja, ok := t.cajaDeGlifo(e.l.d, nombre, contenido)
	m, esc := sub.ctm, r.escala
	if !ok || !finitos(m[0], m[1], m[2], m[3], m[4], m[5], esc) || esc <= 0 {
		return false
	}
	txPx, tyPx := m[4]*esc, m[5]*esc
	px0, py0 := math.Floor(txPx), math.Floor(tyPx)
	fx := int8(min(max(int(math.Floor((txPx-px0)*fasesSubpixelType3)), 0), fasesSubpixelType3-1))
	fy := int8(min(max(int(math.Floor((tyPx-py0)*fasesSubpixelType3)), 0), fasesSubpixelType3-1))
	dx, dy := float64(fx)/fasesSubpixelType3, float64(fy)/fasesSubpixelType3

	pad := 2 + int(math.Ceil(sub.grosor*r.factor(m)/2))
	minX, minY, w, h, ok := cajaPixelesGlifoType3(caja, m, esc, dx, dy, pad)
	if !ok {
		return false
	}
	ix0, iy0 := int(px0), int(py0)
	// Si cae entero fuera de la página o del recorte, no hace falta ni pintarlo.
	area := r.pagina
	if sub.recorte != nil {
		area = sub.recorte.area(r.pagina)
	}
	if image.Rect(ix0+minX, iy0+minY, ix0+minX+w, iy0+minY+h).Intersect(area).Empty() {
		return true
	}

	clave := claveGlifoType3{
		t: t, nombre: nombre, relleno: sub.relleno, trazo: sub.trazo,
		grosor: int32(math.Round(sub.grosor * 1000)),
		a:      int64(math.Round(m[0] * esc * 1024)), b: int64(math.Round(m[1] * esc * 1024)),
		c: int64(math.Round(m[2] * esc * 1024)), d: int64(math.Round(m[3] * esc * 1024)),
		fx: fx, fy: fy,
	}
	g, ya := r.glifosType3[clave]
	if !ya {
		g = e.rasterizarGlifoType3(contenido, recursos, sub, minX, minY, w, h, dx, dy)
		if r.pixelesType3+w*h <= maxPixelesType3 {
			if r.glifosType3 == nil {
				r.glifosType3 = map[claveGlifoType3]glifoType3Pintado{}
			}
			r.glifosType3[clave] = g
			r.pixelesType3 += w * h
		}
	}
	pegarGlifoType3(r, g, ix0, iy0, sub.recorte)
	return true
}

func (e *ejecucion) rasterizarGlifoType3(contenido []byte, recursos pdfDict, sub estadoG, minX, minY, w, h int, dx, dy float64) glifoType3Pintado {
	r := e.l.r
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	subR := &rasterizador{dst: img, escala: r.escala, pagina: img.Bounds(), estiroX: r.estiroX, estiroY: r.estiroY, enGlifoType3: 1}
	subG := sub
	subG.recorte = nil
	subG.ctm[4] = (float64(-minX) + dx) / r.escala
	subG.ctm[5] = (float64(-minY) + dy) / r.escala
	e.l.r = subR
	e.l.prof++
	e.l.ejecutar(contenido, recursos, subG)
	e.l.prof--
	e.l.r = r
	return glifoType3Pintado{img: img, offX: minX, offY: minY}
}

func escalarCanal(c, a byte) byte {
	return byte(((uint32(c)*uint32(a) + 127) / 255) & 0xFF)
}

// pegarGlifoType3 compone el mapa de bits premultiplicado del glifo sobre r.dst
// respetando el recorte vigente.
func pegarGlifoType3(r *rasterizador, g glifoType3Pintado, ix0, iy0 int, rc *recorteRaster) {
	ox, oy := ix0+g.offX, iy0+g.offY
	zona := image.Rect(ox, oy, ox+g.img.Rect.Dx(), oy+g.img.Rect.Dy())
	limite := r.pagina
	var mascara *image.Alpha
	if rc != nil {
		limite = rc.area(r.pagina)
		mascara = rc.mask
	}
	zona = zona.Intersect(limite)
	if zona.Empty() {
		return
	}
	r.ensuciar(zona)
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		srcOff := g.img.PixOffset(zona.Min.X-ox, y-oy)
		dstOff := r.dst.PixOffset(zona.Min.X, y)
		var maskOff int
		if mascara != nil {
			maskOff = mascara.PixOffset(zona.Min.X, y)
		}
		for x := 0; x < zona.Dx(); x++ {
			si := srcOff + 4*x
			sa := g.img.Pix[si+3]
			if sa == 0 {
				continue
			}
			sr, sg, sb := g.img.Pix[si], g.img.Pix[si+1], g.img.Pix[si+2]
			if mascara != nil {
				ma := mascara.Pix[maskOff+x]
				if ma == 0 {
					continue
				}
				if ma < 255 {
					sr = escalarCanal(sr, ma)
					sg = escalarCanal(sg, ma)
					sb = escalarCanal(sb, ma)
					sa = escalarCanal(sa, ma)
				}
			}
			di := dstOff + 4*x
			if sa == 255 {
				r.dst.Pix[di], r.dst.Pix[di+1], r.dst.Pix[di+2], r.dst.Pix[di+3] = sr, sg, sb, 255
				continue
			}
			inv := 255 - sa
			r.dst.Pix[di] = sumarSaturado(sr, escalarCanal(r.dst.Pix[di], inv))
			r.dst.Pix[di+1] = sumarSaturado(sg, escalarCanal(r.dst.Pix[di+1], inv))
			r.dst.Pix[di+2] = sumarSaturado(sb, escalarCanal(r.dst.Pix[di+2], inv))
			r.dst.Pix[di+3] = sumarSaturado(sa, escalarCanal(r.dst.Pix[di+3], inv))
		}
	}
}

func nombreGlifoCodificacionBase(base pdfName, c byte) string {
	switch base {
	case "StandardEncoding":
		return nombreEstandarCFF(c)
	case "MacRomanEncoding":
		if c >= 32 && c < 127 {
			return nombreEstandarCFF(c)
		}
		return nombreGlifoPorRuna(charmapMacDecode(c))
	case "WinAnsiEncoding":
		if c == '\'' {
			return "quotesingle"
		}
		if c >= 32 && c < 127 {
			return nombreEstandarCFF(c)
		}
		if wr, ok := winAnsiEspecial[c]; ok {
			return nombreGlifoPorRuna(wr)
		}
		for _, v := range vinetasWinAnsi {
			if c == v {
				return "bullet"
			}
		}
	}
	return ""
}

func nombreEstandarCFF(c byte) string {
	if sid, ok := codificacionEstandarCFF[c]; ok && sid < len(cadenasEstandarCFF) {
		return cadenasEstandarCFF[sid]
	}
	return ""
}

func nombreGlifoPorRuna(r rune) string {
	if r == 0 {
		return ""
	}
	for n, gr := range nombresAcentuados {
		if gr == r {
			return n
		}
	}
	for n, gr := range nombresDeGlifo {
		if gr == r {
			return n
		}
	}
	return ""
}

func charmapMacDecode(c byte) rune {
	for _, r := range textoMacRoman(c) {
		return r
	}
	return 0
}

// avanzarUnGlifo mueve la matriz de texto lo que ocupa UN código.
//
// Está aparte porque el avance tiene que ocurrir tanto si el glifo se pintó como
// si no: un dibujo que falta deja un hueco, no descoloca el resto de la línea.
func (e *ejecucion) avanzarUnGlifo(f *fuentePDF, codigo byte) {
	g := f.glifoDe(uint32(codigo), codigo == 32)
	a := g.ancho/1000*e.estado.tamano + e.estado.espCar
	if g.esEspacioSimple {
		a += e.estado.espPal
	}
	e.tm = matriz{1, 0, 0, 1, a * e.estado.escalaH, 0}.por(e.tm)
}
