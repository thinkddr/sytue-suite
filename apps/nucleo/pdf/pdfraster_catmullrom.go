// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// CatmullRom en dos pasadas para las imágenes que van rectas en la página.
//
// draw.CatmullRom.Transform de x/image vale para cualquier matriz, y por eso
// calcula para cada píxel de destino los pesos de sus dos ejes y suma todas las
// muestras bajo el núcleo: al reducir una foto a la mitad son unas 81 por
// píxel. Con la imagen recta —sin giro ni sesgo, que es casi siempre— los pesos
// de una columna valen para toda la columna y los de una fila para toda la
// fila, así que se calculan una vez, y la suma se hace primero en horizontal y
// luego en vertical: unas 18 por píxel. Girada un cuarto de vuelta —una página
// con /Rotate 90 o 270, un escaneo apaisado— también: cada columna de destino
// sale de una fila de origen y cada fila, de una columna, y se pinta igual con
// los ejes de destino cambiados. Es la misma cuenta en otro orden, con
// las mismas fórmulas de x/image (dónde cae cada píxel, qué píxeles se pintan,
// el redondeo a 16 bits y la mezcla), y da los mismos bytes: lo comprueba
// TestCatmullRomAlineadoComoXImage, y el corpus frente a PDFium da las mismas
// medidas. Salvo en un caso: si el valor exacto cae justo entre dos niveles de
// 16 bits —un píxel mitad blanco y mitad negro de un escaneo de un bit vale
// 32767,5—, el orden de la suma decide hacia dónde redondea, y puede salir un
// nivel de 255 por encima o por debajo del de x/image.
package pdf

import (
	"image"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// catmullRomAlineado pinta src (sr entero) en dst con la matriz s2d, como
// draw.CatmullRom.Transform con draw.Over y las mismas opciones. Devuelve false,
// sin pintar nada, si la matriz gira (salvo un cuarto de vuelta, con o sin
// espejo) o sesga, si algún eje es nulo, si la imagen no es RGBA, NRGBA,
// YCbCr (un JPEG), gris ni un escaneo de un bit, o si las máscaras no son
// las que pinta el rasterizador (la del recorte, *image.Alpha, y un alfa
// constante, *image.Uniform, sin desplazar): entonces se usa Transform.
func catmullRomAlineado(dst *image.RGBA, s2d f64.Aff3, img image.Image, sr image.Rectangle, opc *draw.Options) bool {
	mascara, alfa, conAlfa, ok := mascarasCatmullRom(opc)
	recta := s2d[1] == 0 && s2d[3] == 0 && s2d[0] != 0 && s2d[4] != 0
	girada := s2d[0] == 0 && s2d[4] == 0 && s2d[1] != 0 && s2d[3] != 0
	if !ok || !lecturaCatmullRom(img) || (!recta && !girada) || !finitos(s2d[:]...) || sr.Empty() ||
		!sr.In(img.Bounds()) {
		return false
	}
	dr := rectTransformado(&s2d, sr)
	adr := dst.Bounds().Intersect(dr)
	if adr.Empty() {
		return true
	}
	d2s := invertirAff(&s2d)
	bias := rectTransformado(&d2s, adr).Min
	bias.X--
	bias.Y--
	d2s[2] -= float64(bias.X)
	d2s[5] -= float64(bias.Y)
	// Cada eje de origen sale de uno de destino: x de x e y de y si va recta, y
	// cambiados si va girada. ex da las columnas de origen y ey, las filas.
	q := draw.CatmullRom
	escalaX, escalaY := max(abs64(d2s[0]), abs64(d2s[1])), max(abs64(d2s[3]), abs64(d2s[4]))
	desdeX, desdeY, ax, ay := adr.Min.X, adr.Min.Y, d2s[0], d2s[4]
	nx, ny := adr.Dx(), adr.Dy()
	if girada {
		desdeX, desdeY, ax, ay = adr.Min.Y, adr.Min.X, d2s[1], d2s[3]
		nx, ny = ny, nx
	}
	ex := ejeCatmullRom(q, desdeX, nx, ax, d2s[2], bias.X, sr.Min.X, sr.Max.X, escalaX)
	ey := ejeCatmullRom(q, desdeY, ny, ay, d2s[5], bias.Y, sr.Min.Y, sr.Max.Y, escalaY)
	c0, c1 := ex.columnas()
	leer, opaca, alfaFijo, fijo := lectorConAlfa(img, c0, c1, alfa, conAlfa)
	p := pasadasCatmullRom{
		dst: dst, leer: leer, fila: make([]uint32, 4*(c1-c0)), c0: c0, mascara: mascara,
		ex: ex, ey: ey, x0: adr.Min.X, y0: adr.Min.Y, y0src: sr.Min.Y, over: !opaca, girada: girada,
	}
	if u, esU := img.(*imagenDeUnBit); esU && !conAlfa {
		p.unBit = u
	}
	if fijo {
		p.alfas = p.pasadaLisa(float64(alfaFijo))
	}
	p.pintar(ay < 0)
	return true
}

// mascarasCatmullRom saca de las opciones la máscara del recorte y el alfa de
// la de origen (el que x/image aplica a cada muestra), y dice si son de las que
// catmullRomAlineado sabe pintar.
func mascarasCatmullRom(opc *draw.Options) (mascara *image.Alpha, alfa uint32, conAlfa, ok bool) {
	alfa = 0xffff
	if opc == nil {
		return nil, alfa, false, true
	}
	if opc.DstMaskP != (image.Point{}) || opc.SrcMaskP != (image.Point{}) {
		return nil, 0, false, false
	}
	if opc.DstMask != nil {
		if mascara, ok = opc.DstMask.(*image.Alpha); !ok {
			return nil, 0, false, false
		}
	}
	if opc.SrcMask != nil {
		u, esU := opc.SrcMask.(*image.Uniform)
		if !esU {
			return nil, 0, false, false
		}
		_, _, _, alfa = u.C.RGBA()
		conAlfa = true
	}
	return mascara, alfa, conAlfa, true
}

// lectorConAlfa es lectorDeFilas con el alfa de la máscara de origen: con
// ella, x/image no pasa a Src aunque la imagen sea opaca, y multiplica cada
// muestra por su alfa. Si la imagen es opaca, fijo dice que todas las muestras
// traen el mismo alfa, alfaFijo: 0xffff, o el de la máscara (0xffff·alfa/0xffff
// es alfa, sin resto).
func lectorConAlfa(img image.Image, c0, c1 int, alfa uint32, conAlfa bool) (leer func(ky int, fila []uint32), opaca bool, alfaFijo uint32, fijo bool) {
	sinAlfa, opaca := lectorDeFilas(img, c0, c1)
	if !conAlfa {
		return sinAlfa, opaca, 0xffff, opaca
	}
	return func(ky int, fila []uint32) {
		sinAlfa(ky, fila)
		for i, v := range fila {
			fila[i] = v * alfa / 0xffff
		}
	}, false, alfa, opaca
}

// lecturaCatmullRom dice si lectorDeFilas sabe leer la imagen.
func lecturaCatmullRom(img image.Image) bool {
	switch img.(type) {
	case *image.RGBA, *image.NRGBA, *image.YCbCr, *image.Gray, *imagenDeUnBit:
		return true
	}
	return false
}

// lectorRGBA es el lector de filas de una RGBA: cada byte en 16 bits.
func lectorRGBA(src *image.RGBA, c0 int) func(ky int, fila []uint32) {
	return func(ky int, fila []uint32) {
		pix := src.Pix[(ky-src.Rect.Min.Y)*src.Stride+(c0-src.Rect.Min.X)*4:]
		for i := range fila {
			fila[i] = uint32(pix[i]) * 0x101
		}
	}
}

// lectorDeFilas da una función que deja en fila las columnas [c0, c1) de una
// fila de la imagen con 16 bits por canal (r, g, b, a), los mismos valores que
// suma x/image en cada muestra, y si la imagen es opaca. Convertir la fila una
// vez cuesta menos que hacerlo en cada muestra del núcleo, que es lo que hace
// x/image con un JPEG.
func lectorDeFilas(img image.Image, c0, c1 int) (leer func(ky int, fila []uint32), opaca bool) {
	switch src := img.(type) {
	case *imagenDeUnBit:
		// Sin expandirla, que son cuatro bytes por píxel. Sus colores son
		// opacos o el transparente de ceros, y en los dos la cuenta de 16 bits
		// es la de NRGBA. Lo que el flujo no trae cuenta como cero.
		var colores [2][4]uint32
		for v, c := range src.colores {
			colores[v] = [4]uint32{uint32(c.R) * 0x101, uint32(c.G) * 0x101, uint32(c.B) * 0x101, uint32(c.A) * 0x101}
		}
		return func(ky int, fila []uint32) {
			base := ky * src.porFila
			for x := c0; x < c1; x++ {
				var v byte
				if i := base + x>>3; i < len(src.datos) {
					v = src.datos[i]
				}
				copy(fila[4*(x-c0):4*(x-c0)+4], colores[v>>(7-x&7)&1][:])
			}
		}, src.opaca()
	case *image.NRGBA:
		if src.Opaque() {
			// Opaca, NRGBA y RGBA son los mismos bytes, y x/image saca de las
			// dos los mismos valores de 16 bits. Sin volver a mirar si es
			// opaca, que es recorrer la imagen entera otra vez.
			return lectorRGBA(&image.RGBA{Pix: src.Pix, Stride: src.Stride, Rect: src.Rect}, c0), true
		}
		// Con transparencia, cada muestra premultiplicada como la premultiplica
		// x/image (y color.NRGBA.RGBA, con el mismo producto): cada canal por
		// el alfa en 16 bits, entre 0xff. Es la imagen con /SMask, que antes iba
		// a Transform.
		return func(ky int, fila []uint32) {
			pix := src.Pix[(ky-src.Rect.Min.Y)*src.Stride+(c0-src.Rect.Min.X)*4:]
			for i := 0; i < len(fila); i += 4 {
				pa := uint32(pix[i+3]) * 0x101
				fila[i] = uint32(pix[i]) * pa / 0xff
				fila[i+1] = uint32(pix[i+1]) * pa / 0xff
				fila[i+2] = uint32(pix[i+2]) * pa / 0xff
				fila[i+3] = pa
			}
		}, false
	case *image.RGBA:
		return lectorRGBA(src, c0), src.Opaque()
	case *image.Gray:
		return func(ky int, fila []uint32) {
			pix := src.Pix[(ky-src.Rect.Min.Y)*src.Stride+(c0-src.Rect.Min.X):]
			for i := range c1 - c0 {
				v := uint32(pix[i]) * 0x101
				fila[4*i], fila[4*i+1], fila[4*i+2], fila[4*i+3] = v, v, v, 0xffff
			}
		}, true
	case *image.YCbCr:
		// Con las cuentas de libjpeg, no con las de color.YCbCr.RGBA: ver
		// pdfjpegcroma.go.
		f := filasDeJPEG(src)
		return func(ky int, fila []uint32) {
			luma, cb, cr := f.planos(c0, c1, ky)
			cb, cr = cb[:len(luma)], cr[:len(luma)]
			for i, y := range luma {
				r, g, b := rgbDeYCC(y, cb[i], cr[i])
				p := fila[4*i : 4*i+4 : 4*i+4]
				p[0], p[1], p[2], p[3] = uint32(r)*0x101, uint32(g)*0x101, uint32(b)*0x101, 0xffff
			}
		}, true
	}
	return nil, false
}

// ejeDeMuestreo son los pesos de un eje: para cada columna (o fila) de
// destino, si se pinta, la primera muestra de origen y los pesos de las que
// siguen, ya divididos por su suma.
type ejeDeMuestreo struct {
	dentro []bool
	ini    []int
	pesos  [][]float64
}

// ejeCatmullRom calcula los pesos de n columnas (o filas) de destino desde la
// `base`, con las cuentas de x/image: centro en el medio del píxel, s = a·f + c
// llevado al origen, el núcleo ensanchado `escala` veces al reducir y recortado
// a [sMin, sMax). Se pinta la que cae dentro de la imagen.
func ejeCatmullRom(q *draw.Kernel, base, n int, a, c float64, bias, sMin, sMax int, escala float64) ejeDeMuestreo {
	mitad, arg := anchoNucleo(q, escala)
	e := ejeDeMuestreo{dentro: make([]bool, n), ini: make([]int, n), pesos: make([][]float64, n)}
	for k := range n {
		f := float64(base+k) + 0.5
		// x/image suma también el término del otro eje, que aquí es ±0 y no
		// cambia nada; y convierte cada producto para que no se fusione en una
		// sola multiplicación-suma, que en arm64 redondea distinto.
		s := float64(a*f) + c
		if v := int(s) + bias; v < sMin || v >= sMax {
			continue
		}
		s += float64(bias)
		s -= 0.5
		i, j := tramoNucleo(s, mitad, sMin, sMax)
		w := make([]float64, j-i)
		pesosNucleo(q, s, arg, i, w)
		e.dentro[k], e.ini[k], e.pesos[k] = true, i, w
	}
	return e
}

// anchoNucleo es la mitad de la anchura del núcleo y la escala de su
// argumento: al reducir `escala` veces se ensancha otro tanto, para que ninguna
// muestra de origen se quede sin leer.
func anchoNucleo(q *draw.Kernel, escala float64) (mitad, arg float64) {
	mitad, arg = q.Support, 1.0
	if escala > 1 {
		mitad *= escala
		arg = 1 / escala
	}
	return mitad, arg
}

// tramoNucleo son las muestras [i, j) bajo el núcleo centrado en s (ya llevado
// al origen y medio píxel atrás), recortadas a [sMin, sMax).
func tramoNucleo(s, mitad float64, sMin, sMax int) (i, j int) {
	i = max(int(math.Floor(s-mitad)), sMin)
	j = min(int(math.Ceil(s+mitad)), sMax)
	return i, max(i, j)
}

// pesosNucleo deja en w los pesos de las muestras desde la i, divididos por su
// suma, con las cuentas de x/image.
func pesosNucleo(q *draw.Kernel, s, arg float64, i int, w []float64) {
	total := 0.0
	for t := range w {
		w[t] = 0
		if u := abs64((s - float64(i+t)) * arg); u < q.Support {
			w[t] = q.At(u)
		}
		total += w[t]
	}
	for t := range w {
		w[t] /= total
	}
}

// columnas es el tramo de muestras que leen las columnas que se pintan.
func (e ejeDeMuestreo) columnas() (c0, c1 int) {
	c0, c1 = math.MaxInt, math.MinInt
	for x, dentro := range e.dentro {
		if dentro {
			c0, c1 = min(c0, e.ini[x]), max(c1, e.ini[x]+len(e.pesos[x]))
		}
	}
	if c1 < c0 {
		return 0, 0
	}
	return c0, c1
}

// pasadasCatmullRom guarda lo de una pintada: la pasada horizontal deja cada
// fila de origen que hace falta reducida al ancho de destino en un anillo de
// filas, y la vertical combina las de cada fila de destino. Con la imagen
// girada, lo que sale de cada fila de origen es una columna de destino.
type pasadasCatmullRom struct {
	dst    *image.RGBA
	leer   func(ky int, fila []uint32)
	fila   []uint32 // la fila de origen que se reduce, desde la columna c0
	c0     int
	ex, ey ejeDeMuestreo
	x0, y0 int // la esquina de lo que se pinta, en el destino
	y0src  int // la primera fila de origen, para el sitio en el anillo
	over   bool
	girada bool // ex recorre las filas de destino y ey, las columnas
	anillo [][]float64
	suma   []float64 // la fila de destino que se combina
	// grises dice de cada fila del anillo si venía gris: R, G y B iguales en
	// cada píxel, con lo que también lo son sus sumas.
	grises []bool
	// unBit es la imagen si es un escaneo de un bit, leído sin alfa constante,
	// y lisos, para cada uno de sus dos colores, la pasada horizontal de cada
	// columna con todas sus muestras de ese color: la misma cuenta, en el mismo
	// orden, que haría reducirFila. En un fax casi todo es papel.
	unBit *imagenDeUnBit
	lisos [2][]float64
	// alfas es, si todas las muestras traen el mismo alfa —una imagen opaca, con
	// o sin el alfa constante de la máscara de origen, que es casi siempre—, la
	// pasada horizontal de ese alfa en cada columna: la suma que haría
	// reducirFila, igual en todas las filas, hecha una vez. En una foto es una
	// de cada cuatro multiplicaciones, y en un gris, la mitad.
	alfas []float64
	// mascara es la del recorte, en las coordenadas del destino; fuera de ella
	// no se pinta, como con image.Alpha.At, que ahí da cero.
	mascara *image.Alpha
}

// pintar recorre las filas de destino en el orden en que avanzan las de
// origen, para que cada fila reducida se calcule una vez y el anillo baste.
func (p *pasadasCatmullRom) pintar(alReves bool) {
	taps := 0
	for _, w := range p.ey.pesos {
		taps = max(taps, len(w))
	}
	p.anillo = make([][]float64, taps+1)
	p.grises = make([]bool, taps+1)
	p.suma = make([]float64, 4*len(p.ex.dentro))
	for i := range p.anillo {
		p.anillo[i] = make([]float64, 4*len(p.ex.dentro))
	}
	if p.unBit != nil {
		for v, c := range p.unBit.colores {
			// Cada canal es la pasada lisa de su valor: las mismas sumas, en el
			// mismo orden, que las cuatro de un píxel a la vez.
			p.lisos[v] = make([]float64, 4*len(p.ex.dentro))
			for k, valor := range [4]uint8{c.R, c.G, c.B, c.A} {
				for x, s := range p.pasadaLisa(float64(uint32(valor) * 0x101)) {
					p.lisos[v][x*4+k] = s
				}
			}
		}
	}
	listas := math.MinInt // las filas de origen desde aquí aún no están en el anillo
	filas := len(p.ey.dentro)
	for k := range filas {
		y := k
		if alReves {
			y = filas - 1 - k
		}
		if !p.ey.dentro[y] {
			continue
		}
		iy, wy := p.ey.ini[y], p.ey.pesos[y]
		for ky := max(listas, iy); ky < iy+len(wy); ky++ {
			p.reducirFila(ky)
			listas = ky + 1
		}
		p.filaDeDestino(y, iy, wy)
	}
}

// pasadaLisa es la pasada horizontal de una fila con todas sus muestras a v, en
// cada columna que se pinta: la suma de v por cada peso, en el orden de
// reducirFila.
func (p *pasadasCatmullRom) pasadaLisa(v float64) []float64 {
	out := make([]float64, len(p.ex.dentro))
	for x, dentro := range p.ex.dentro {
		if !dentro {
			continue
		}
		var s float64
		for _, w := range p.ex.pesos[x] {
			s += float64(v * w)
		}
		out[x] = s
	}
	return out
}

// reducirFila deja en el anillo la fila de origen ky con la pasada horizontal.
//
// Si la fila es gris, R, G y B se suman con los mismos valores y los mismos
// pesos en el mismo orden, y salen iguales: se suma uno y se copia. Es la
// mitad de la cuenta en un escaneo, un JPEG en gris o un fax.
func (p *pasadasCatmullRom) reducirFila(ky int) {
	i := (ky - p.y0src) % len(p.anillo)
	h := p.anillo[i]
	base := 0
	if p.unBit != nil {
		// Una fila de un escaneo entera de un color —papel en blanco— es la
		// pasada lisa de ese color, sin leerla.
		base = ky * p.unBit.porFila
		ancho := len(p.fila) / 4
		if n := p.unBit.unosEntre(base, p.c0, p.c0+ancho); n == 0 || n == ancho {
			v := min(n, 1)
			copy(h, p.lisos[v])
			c := p.unBit.colores[v]
			p.grises[i] = c.R == c.G && c.G == c.B
			return
		}
	}
	p.leer(ky, p.fila)
	gris := filaGris(p.fila)
	p.grises[i] = gris
	for x, dentro := range p.ex.dentro {
		if !dentro {
			continue
		}
		pesos := p.ex.pesos[x]
		if p.unBit != nil {
			// Y una columna cuyas muestras son todas del mismo color, la suya.
			ini := p.ex.ini[x]
			if n := p.unBit.unosEntre(base, ini, ini+len(pesos)); n == 0 || n == len(pesos) {
				copy(h[x*4:x*4+4], p.lisos[min(n, 1)][x*4:x*4+4])
				continue
			}
		}
		pi := (p.ex.ini[x] - p.c0) * 4
		switch {
		case gris && p.alfas != nil:
			var pr float64
			for _, w := range pesos {
				pr += float64(float64(p.fila[pi+0]) * w)
				pi += 4
			}
			h[x*4], h[x*4+1], h[x*4+2], h[x*4+3] = pr, pr, pr, p.alfas[x]
		case gris:
			var pr, pa float64
			for _, w := range pesos {
				pr += float64(float64(p.fila[pi+0]) * w)
				pa += float64(float64(p.fila[pi+3]) * w)
				pi += 4
			}
			h[x*4], h[x*4+1], h[x*4+2], h[x*4+3] = pr, pr, pr, pa
		case p.alfas != nil:
			var pr, pg, pb float64
			for _, w := range pesos {
				pr += float64(float64(p.fila[pi+0]) * w)
				pg += float64(float64(p.fila[pi+1]) * w)
				pb += float64(float64(p.fila[pi+2]) * w)
				pi += 4
			}
			h[x*4], h[x*4+1], h[x*4+2], h[x*4+3] = pr, pg, pb, p.alfas[x]
		default:
			var pr, pg, pb, pa float64
			for _, w := range pesos {
				pr += float64(float64(p.fila[pi+0]) * w)
				pg += float64(float64(p.fila[pi+1]) * w)
				pb += float64(float64(p.fila[pi+2]) * w)
				pa += float64(float64(p.fila[pi+3]) * w)
				pi += 4
			}
			h[x*4], h[x*4+1], h[x*4+2], h[x*4+3] = pr, pg, pb, pa
		}
	}
}

// filaGris dice si en cada píxel (r, g, b, a) de la fila r, g y b son iguales.
func filaGris(fila []uint32) bool {
	for i := 0; i+3 < len(fila); i += 4 {
		if fila[i] != fila[i+1] || fila[i] != fila[i+2] {
			return false
		}
	}
	return true
}

// filaDeDestino combina en vertical las filas reducidas y escribe la fila y,
// o la columna y si la imagen va girada.
func (p *pasadasCatmullRom) filaDeDestino(y, iy int, wy []float64) {
	dst := p.dst
	// (x0, y0) es el primer píxel de la línea y (dx, dy), lo que se avanza.
	x0, y0, dx, dy := p.x0, p.y0+y, 1, 0
	if p.girada {
		x0, y0, dx, dy = p.x0+y, p.y0, 0, 1
	}
	d0 := (y0-dst.Rect.Min.Y)*dst.Stride + (x0-dst.Rect.Min.X)*4
	paso := 4*dx + dst.Stride*dy
	gris := true
	for k := range wy {
		gris = gris && p.grises[(iy+k-p.y0src)%len(p.anillo)]
	}
	// Se suma fila a fila y no columna a columna: las cuentas de cada píxel son las mismas y en el
	// mismo orden, y una fila entera cabe en la caché. Una foto reducida mucho lee decenas.
	suma := p.suma
	clear(suma)
	for k, w := range wy {
		h := p.anillo[(iy+k-p.y0src)%len(p.anillo)][:len(suma)]
		if gris { // lo es también la suma
			for x := 0; x < len(suma); x += 4 {
				suma[x] += float64(h[x] * w)
				suma[x+3] += float64(h[x+3] * w)
			}
			continue
		}
		for x := range suma {
			suma[x] += float64(h[x] * w)
		}
	}
	for x, dentro := range p.ex.dentro {
		if !dentro {
			continue
		}
		s := suma[4*x : 4*x+4 : 4*x+4]
		if gris {
			s[1], s[2] = s[0], s[0]
		}
		p.escribir(d0+x*paso, p.alfaDeMascara(x0+x*dx, y0+x*dy), s[0], s[1], s[2], s[3])
	}
}

// alfaDeMascara es el de la máscara del recorte en (x, y), de 16 bits: cero
// fuera de ella, como image.Alpha.At, y entero sin máscara.
func (p *pasadasCatmullRom) alfaDeMascara(x, y int) uint32 {
	m := p.mascara
	if m == nil {
		return 0xffff
	}
	if !(image.Point{x, y}).In(m.Rect) {
		return 0
	}
	return uint32(m.Pix[m.PixOffset(x, y)]) * 0x101
}

// escribir es el final de x/image: el color no pasa del alfa, se redondea a 16
// bits, se multiplica por la máscara del recorte (ma, de 16 bits) y se mezcla
// sobre el destino si la imagen tiene transparencia o hay máscara.
func (p *pasadasCatmullRom) escribir(d int, ma uint32, pr, pg, pb, pa float64) {
	if pr > pa {
		pr = pa
	}
	if pg > pa {
		pg = pa
	}
	if pb > pa {
		pb = pa
	}
	px := p.dst.Pix[d : d+4 : d+4]
	r, g, b, a := a16(pr), a16(pg), a16(pb), a16(pa)
	if p.mascara != nil {
		r, g, b, a = r*ma/0xffff, g*ma/0xffff, b*ma/0xffff, a*ma/0xffff
	}
	if !p.over && p.mascara == nil {
		px[0], px[1], px[2], px[3] = uint8(r>>8), uint8(g>>8), uint8(b>>8), uint8(a>>8) //nolint:gosec // G115: 16 bits >> 8
		return
	}
	// Lo que queda de debajo es lo que no cubre el alfa ya enmascarado. Con la
	// imagen opaca x/image mezcla con la máscara (Src), y es lo mismo: su alfa
	// sale siempre 0xffff y a, ma.
	resto := (0xffff - a) * 0x101
	px[0] = uint8((uint32(px[0])*resto/0xffff + r) >> 8) //nolint:gosec // G115: mezcla de 16 bits >> 8
	px[1] = uint8((uint32(px[1])*resto/0xffff + g) >> 8) //nolint:gosec // G115: ídem
	px[2] = uint8((uint32(px[2])*resto/0xffff + b) >> 8) //nolint:gosec // G115: ídem
	px[3] = uint8((uint32(px[3])*resto/0xffff + a) >> 8) //nolint:gosec // G115: ídem
}

// a16 redondea a 16 bits como fffftou de x/image.
func a16(f float64) uint32 {
	i := int32(f + 0.5)
	if i > 0xffff {
		return 0xffff
	}
	if i > 0 {
		return uint32(i)
	}
	return 0
}

// abs64 es el abs de x/image: no distingue el cero negativo.
func abs64(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// rectTransformado son los píxeles que toca sr llevado por s2d, como
// transformRect de x/image.
func rectTransformado(s2d *f64.Aff3, sr image.Rectangle) (dr image.Rectangle) {
	esquinas := [...]image.Point{{sr.Min.X, sr.Min.Y}, {sr.Max.X, sr.Min.Y}, {sr.Min.X, sr.Max.Y}, {sr.Max.X, sr.Max.Y}}
	for i, e := range esquinas {
		x, y := float64(e.X), float64(e.Y)
		dx := int(math.Floor(float64(s2d[0]*x) + float64(s2d[1]*y) + s2d[2]))
		dy := int(math.Floor(float64(s2d[3]*x) + float64(s2d[4]*y) + s2d[5]))
		if i == 0 {
			dr = image.Rect(dx, dy, dx+1, dy+1)
			continue
		}
		dr.Min.X, dr.Max.X = min(dr.Min.X, dx), max(dr.Max.X, dx+1)
		dr.Min.Y, dr.Max.Y = min(dr.Min.Y, dy), max(dr.Max.Y, dy+1)
	}
	return dr
}

// invertirAff es la inversa de x/image, con sus mismas operaciones.
func invertirAff(m *f64.Aff3) f64.Aff3 {
	m00 := +m[3*1+1]
	m01 := -m[3*0+1]
	m02 := +float64(m[3*1+2]*m[3*0+1]) - float64(m[3*1+1]*m[3*0+2])
	m10 := -m[3*1+0]
	m11 := +m[3*0+0]
	m12 := +float64(m[3*1+0]*m[3*0+2]) - float64(m[3*1+2]*m[3*0+0])
	det := float64(m00*m11) - float64(m10*m01)
	return f64.Aff3{m00 / det, m01 / det, m02 / det, m10 / det, m11 / det, m12 / det}
}
