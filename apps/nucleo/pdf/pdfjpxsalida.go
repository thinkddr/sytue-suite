// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// De los code-blocks a las muestras que pinta el motor: Tier-1 de cada bloque,
// cuantificación inversa, wavelet, transformada de componentes, nivelado DC,
// submuestreo, paleta y canales del contenedor JP2.
package pdf

import (
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

// opcionesJPX cambian lo que sale, no cómo se decodifica.
type opcionesJPX struct {
	// indices deja los valores tal cual —sin paleta y sin escalar a 8 bits—,
	// que es lo que necesita una imagen cuyo /ColorSpace es /Indexed: ahí cada
	// muestra es una posición en la paleta del PDF, no una intensidad.
	indices bool
	// ocho fuerza 8 bits por muestra, para quien lee con el /BitsPerComponent
	// del diccionario (una máscara suave).
	ocho bool
	// color es cuántos canales de color pide el /ColorSpace del PDF, que manda
	// sobre lo que diga el JP2 (ISO 32000, filtro JPXDecode: «se ignora el espacio del
	// JPEG 2000»). Cero es deducirlo del propio fichero.
	color int
	// alfa pide el canal de opacidad, que solo se usa con /SMaskInData.
	alfa bool
	// maxPixeles cambia el tope a partir del cual se reduce la resolución;
	// cero es maxJPXPixeles.
	maxPixeles int
}

// jpxDecodificada es la imagen lista para el camino normal de muestras crudas.
type jpxDecodificada struct {
	ancho, alto int
	comps, bits int
	muestras    []byte // canales de color entrelazados
	alfa        []byte // opacidad a 8 bits, si el JP2 la declara
	espacio     int    // EnumCS de la caja colr, si la hay
}

// DecodificarJPX convierte un JPEG 2000 en muestras crudas entrelazadas, listas
// para el camino normal de imágenes del motor.
//
// Devuelve las muestras, cuántas componentes de color trae y cuántos bits por
// muestra (8 o 16). Una imagen de más de 16 megapíxeles sale a la resolución
// menor que quepa, así que su tamaño puede no ser el declarado.
func DecodificarJPX(datos []byte) (muestras []byte, comps, bits int, err error) {
	d, err := decodificarJPX(datos, opcionesJPX{})
	if err != nil {
		return nil, 0, 0, err
	}
	return d.muestras, d.comps, d.bits, nil
}

// planoJPX es una componente entera, a la resolución decodificada.
type planoJPX struct {
	x0, y0, ancho, alto int
	v                   []uint16
}

func decodificarJPX(datos []byte, op opcionesJPX) (*jpxDecodificada, error) {
	img, err := LeerCabecerasJPX(datos)
	if err != nil {
		return nil, err
	}
	tope := op.maxPixeles
	if tope <= 0 {
		tope = maxJPXPixeles
	}
	red, err := img.reduccionNecesaria(tope)
	if err != nil {
		return nil, err
	}
	planos := make([]*planoJPX, len(img.comps))
	for c, comp := range img.comps {
		x0 := ceilDivPot(ceilDiv(img.x0, comp.dx), red)
		y0 := ceilDivPot(ceilDiv(img.y0, comp.dy), red)
		x1 := ceilDivPot(ceilDiv(img.xsiz, comp.dx), red)
		y1 := ceilDivPot(ceilDiv(img.ysiz, comp.dy), red)
		planos[c] = &planoJPX{x0: x0, y0: y0, ancho: x1 - x0, alto: y1 - y0}
		planos[c].v = make([]uint16, planos[c].ancho*planos[c].alto)
	}
	decodificados := 0
	for t, tile := range img.tiles {
		if !tile.visto {
			continue
		}
		td, err := img.nuevoTileDec(t, red)
		if err != nil {
			return nil, err
		}
		td.leerPaquetes()
		td.decodificarBloques()
		td.reconstruir()
		td.colocar(planos)
		decodificados++
	}
	if decodificados == 0 {
		return nil, fmt.Errorf("jpx: ningún tile trae datos")
	}
	return img.salida(planos, red, op)
}

// reduccionNecesaria dice cuántos niveles de resolución hay que descartar para
// que la imagen quepa en `tope` píxeles. Se acota por los niveles que tenga
// cada componente de cada tile: no se puede descartar lo que no existe.
func (img *imagenJPX) reduccionNecesaria(tope int) (int, error) {
	red := 0
	for ceilDivPot(img.xsiz, red)-ceilDivPot(img.x0, red) > tope/
		max(1, ceilDivPot(img.ysiz, red)-ceilDivPot(img.y0, red)) {
		red++
	}
	if red == 0 {
		return 0, nil
	}
	for t, tile := range img.tiles {
		td := &tileDec{img: img, tile: tile}
		if !tile.visto {
			continue
		}
		for c := range img.comps {
			if n := td.estiloDe(c).niveles; n < red {
				return 0, fmt.Errorf("jpx: imagen de %d×%d y el tile %d no se puede reducir",
					img.ancho, img.alto, t)
			}
		}
	}
	return red, nil
}

type tareaCB struct {
	tc *tcJPX
	b  *bandaJPX
	bl *bloqueCodigo
}

// decodificarBloques pasa cada code-block por EBCOT y deja sus coeficientes ya
// cuantificados en el búfer del tile-componente, en la disposición de Mallat.
func (td *tileDec) decodificarBloques() {
	var tareas []tareaCB
	for _, tc := range td.tcs {
		tareas = tc.prepararBloques(tareas)
	}
	ejecutarTareasCB(tareas)
}

func (tc *tcJPX) prepararBloques(tareas []tareaCB) []tareaCB {
	final := tc.res[len(tc.res)-1-tc.reduccion]
	tc.anchoBuf, tc.altoBuf = final.x1-final.x0, final.y1-final.y0
	if tc.anchoBuf <= 0 || tc.altoBuf <= 0 {
		return tareas
	}
	n := tc.anchoBuf * tc.altoBuf
	if tc.est.reversible {
		tc.buf32 = make([]int32, n)
	} else {
		tc.bufF = make([]float32, n)
	}
	for r := 0; r < len(tc.res)-tc.reduccion; r++ {
		for _, b := range tc.res[r].bandas {
			if r > 0 {
				b.situar(tc.res[r-1])
			}
			for i := range b.bloques {
				if bl := &b.bloques[i]; bl.incluido && len(bl.segmentos) > 0 {
					tareas = append(tareas, tareaCB{tc: tc, b: b, bl: bl})
				}
			}
		}
	}
	return tareas
}

func ejecutarTareasCB(tareas []tareaCB) {
	trabajadores := min(runtime.GOMAXPROCS(0), len(tareas)/4)
	if trabajadores < 2 {
		var tmp []int32
		var t1 t1JPX
		for _, t := range tareas {
			tmp = t.tc.decodificarBloque(&t1, t.b, t.bl, tmp)
		}
		return
	}
	// Cada code-block escribe en un rectángulo disjunto de su componente.
	var prox atomic.Int64
	var wg sync.WaitGroup
	wg.Add(trabajadores)
	for range trabajadores {
		go func() {
			defer wg.Done()
			var tmp []int32
			var t1 t1JPX
			for {
				i := int(prox.Add(1) - 1)
				if i >= len(tareas) {
					return
				}
				t := tareas[i]
				tmp = t.tc.decodificarBloque(&t1, t.b, t.bl, tmp)
			}
		}()
	}
	wg.Wait()
}

// situar coloca la banda en el búfer de la componente, que va en el orden de
// Mallat: las altas quedan a la derecha o debajo de la resolución anterior.
func (b *bandaJPX) situar(prev *resJPX) {
	if b.tipo == bandaHL || b.tipo == bandaHH {
		b.offX = prev.x1 - prev.x0
	}
	if b.tipo == bandaLH || b.tipo == bandaHH {
		b.offY = prev.y1 - prev.y0
	}
}

// decodificarBloque decodifica un code-block y lo coloca, cuantificado.
func (tc *tcJPX) decodificarBloque(t1 *t1JPX, b *bandaJPX, bl *bloqueCodigo, tmp []int32) []int32 {
	if !bl.incluido || len(bl.segmentos) == 0 {
		return tmp
	}
	ancho, alto := bl.x1-bl.x0, bl.y1-bl.y0
	planos := b.mb + tc.roi - bl.planosCero
	if ancho <= 0 || alto <= 0 || planos <= 0 {
		return tmp
	}
	if cap(tmp) < ancho*alto {
		tmp = make([]int32, ancho*alto)
	}
	tmp = tmp[:ancho*alto]
	clear(tmp)
	t1.decodificar(bl.segmentos, ancho, alto, planos, b.tipo, tc.est.estiloCB, tmp)
	if tc.roi > 0 {
		// Región de interés por desplazamiento máximo (§H.2): lo que pasa del
		// umbral es la región, subida `roi` planos sobre el fondo.
		umbral := int32(1) << uint(tc.roi+1)
		for i, v := range tmp {
			m := v
			if m < 0 {
				m = -m
			}
			if m >= umbral {
				m >>= uint(tc.roi)
				if v < 0 {
					m = -m
				}
				tmp[i] = m
			}
		}
	}
	medio := b.delta / 2
	for y := 0; y < alto; y++ {
		fila := (b.offY+bl.y0-b.y0+y)*tc.anchoBuf + b.offX + bl.x0 - b.x0
		for x := 0; x < ancho; x++ {
			v := tmp[y*ancho+x]
			if tc.buf32 != nil {
				tc.buf32[fila+x] = v / 2
			} else {
				tc.bufF[fila+x] = float32(v) * medio
			}
		}
	}
	return tmp
}

// reconstruir deshace la wavelet de cada componente hasta la resolución pedida.
func (td *tileDec) reconstruir() {
	for _, tc := range td.tcs {
		if tc.anchoBuf <= 0 || tc.altoBuf <= 0 {
			continue
		}
		for r := 1; r < len(tc.res)-tc.reduccion; r++ {
			res, prev := tc.res[r], tc.res[r-1]
			ancho, alto := res.x1-res.x0, res.y1-res.y0
			bx, by := prev.x1-prev.x0, prev.y1-prev.y0
			if tc.buf32 != nil {
				idwtNivel(tc.buf32, tc.anchoBuf, ancho, alto, bx, by, res.x0, res.y0, idwt53Linea)
			} else {
				idwtNivel(tc.bufF, tc.anchoBuf, ancho, alto, bx, by, res.x0, res.y0, idwt97Linea)
			}
		}
	}
}

// colocar aplica la transformada de componentes y el nivelado DC, y copia el
// tile a su sitio en cada plano.
func (td *tileDec) colocar(planos []*planoJPX) {
	if td.mct && len(td.tcs) >= 3 {
		a, b, c := td.tcs[0], td.tcs[1], td.tcs[2]
		switch {
		case !a.mismoTamano(b) || !a.mismoTamano(c):
		case a.buf32 != nil && b.buf32 != nil && c.buf32 != nil:
			rctInversa(a.buf32, b.buf32, c.buf32)
		case a.bufF != nil && b.bufF != nil && c.bufF != nil:
			ictInversa(a.bufF, b.bufF, c.bufF)
		}
	}
	for _, tc := range td.tcs {
		if tc.anchoBuf > 0 && tc.altoBuf > 0 {
			tc.copiarA(planos[tc.c])
		}
	}
}

// mismoTamano dice si dos componentes del tile ocupan lo mismo: la
// transformada de componentes solo se aplica entonces.
func (tc *tcJPX) mismoTamano(o *tcJPX) bool {
	return tc.anchoBuf == o.anchoBuf && tc.altoBuf == o.altoBuf
}

// copiarA nivela, recorta y copia la componente del tile a su plano.
func (tc *tcJPX) copiarA(pl *planoJPX) {
	final := tc.res[len(tc.res)-1-tc.reduccion]
	bits := uint(tc.comp.bits)
	desnivel := int32(1) << (bits - 1)
	tope := int32(1)<<bits - 1
	for y := 0; y < tc.altoBuf; y++ {
		py := final.y0 + y - pl.y0
		if py < 0 || py >= pl.alto {
			continue
		}
		for x := 0; x < tc.anchoBuf; x++ {
			px := final.x0 + x - pl.x0
			if px < 0 || px >= pl.ancho {
				continue
			}
			var v int32
			if tc.buf32 != nil {
				v = tc.buf32[y*tc.anchoBuf+x]
			} else {
				v = int32(math.RoundToEven(float64(tc.bufF[y*tc.anchoBuf+x])))
			}
			// Las muestras sin signo se guardan centradas en cero; las con
			// signo se suben igual para guardarlas sin él.
			v += desnivel
			v = min(max(v, 0), tope)
			pl.v[py*pl.ancho+px] = uint16(v) //nolint:gosec // G115: acotado a [0, 2^16-1] justo arriba
		}
	}
}

// canalJPX es un canal de salida: de qué plano sale y, si va por paleta, qué
// columna.
type canalJPX struct {
	plano   int
	columna int // -1 sin paleta
	bits    int
}

// canales aplica la caja cmap (o la paleta a pelo) y devuelve los canales.
func (img *imagenJPX) canales(op opcionesJPX) []canalJPX {
	j := img.jp2
	var out []canalJPX
	switch {
	case j == nil || op.indices || (j.paleta == nil && len(j.mapa) == 0):
		for c, comp := range img.comps {
			out = append(out, canalJPX{plano: c, columna: -1, bits: comp.bits})
		}
	case len(j.mapa) > 0:
		for _, m := range j.mapa {
			if m.comp >= len(img.comps) {
				continue
			}
			if m.paleta && j.paleta != nil && m.columna < len(j.bitsPaleta) {
				out = append(out, canalJPX{plano: m.comp, columna: m.columna, bits: j.bitsPaleta[m.columna]})
			} else {
				out = append(out, canalJPX{plano: m.comp, columna: -1, bits: img.comps[m.comp].bits})
			}
		}
	default:
		// Paleta sin cmap: todas sus columnas, a partir de la primera componente.
		for k, b := range j.bitsPaleta {
			out = append(out, canalJPX{plano: 0, columna: k, bits: b})
		}
	}
	return out
}

// colorYAlfa reparte los canales según cdef: los de color en el orden de su
// asociación y el primero de opacidad, aparte.
func (img *imagenJPX) colorYAlfa(canales []canalJPX) ([]canalJPX, *canalJPX) {
	if img.jp2 == nil || len(img.jp2.definicion) == 0 {
		return canales, nil
	}
	color := make([]canalJPX, 0, len(canales))
	var alfa *canalJPX
	asoc := make([]int, 0, len(canales))
	for _, d := range img.jp2.definicion {
		if d.canal >= len(canales) {
			continue
		}
		switch d.tipo {
		case 0:
			// Inserción ordenada por asociación; las que no se asocian a nada
			// van al final.
			a := d.asoc
			if a == 0 || a == 0xFFFF {
				a = 1 << 20
			}
			k := len(asoc)
			for k > 0 && asoc[k-1] > a {
				k--
			}
			asoc = append(asoc[:k], append([]int{a}, asoc[k:]...)...)
			color = append(color[:k], append([]canalJPX{canales[d.canal]}, color[k:]...)...)
		case 1, 2:
			if alfa == nil {
				c := canales[d.canal]
				alfa = &c
			}
		}
	}
	if len(color) == 0 {
		return canales, nil
	}
	return color, alfa
}

// elegirCanales decide cuáles son de color y cuál de opacidad.
//
// Sin cdef, el JP2 no dice qué es cada canal y se deduce como lo hacen los
// visores: dos canales son gris y opacidad, y cuatro en sRGB son RGB y
// opacidad. Con un /ColorSpace en el PDF, sus componentes son los primeros
// canales —un DeviceN de cinco tintas son cinco canales de color, no RGB y
// sobras— y el siguiente, si se pide, la opacidad.
func (img *imagenJPX) elegirCanales(canales []canalJPX, op opcionesJPX) ([]canalJPX, *canalJPX) {
	color, alfa := img.colorYAlfa(canales)
	n := op.color
	if n > len(color) {
		// El PDF pide más canales de los que hay: no cuadra, y manda el fichero.
		n = 0
	}
	if n == 0 && len(color) == len(canales) {
		n = img.coloresPorDefecto(len(color))
	}
	if n > 0 && len(color) > n {
		if alfa == nil {
			a := color[n]
			alfa = &a
		}
		color = color[:n]
	}
	if !op.alfa {
		alfa = nil
	}
	return color, alfa
}

// coloresPorDefecto deduce cuántos canales son de color cuando nadie lo dice.
func (img *imagenJPX) coloresPorDefecto(n int) int {
	espacio := 0
	if img.jp2 != nil {
		espacio = img.jp2.espacio
	}
	switch {
	case n == 2:
		return 1
	case n == 4 && (espacio == 16 || espacio == 18):
		return 3
	case n >= 5 && espacio == 12:
		return 4
	case n >= 5:
		return 3
	}
	return n
}

// salida junta los planos en muestras entrelazadas.
func (img *imagenJPX) salida(planos []*planoJPX, red int, op opcionesJPX) (*jpxDecodificada, error) {
	ox, oy := ceilDivPot(img.x0, red), ceilDivPot(img.y0, red)
	ancho := ceilDivPot(img.xsiz, red) - ox
	alto := ceilDivPot(img.ysiz, red) - oy
	color, alfa := img.elegirCanales(img.canales(op), op)
	if len(color) == 0 || ancho <= 0 || alto <= 0 {
		return nil, fmt.Errorf("jpx: no salió ningún píxel")
	}
	d := &jpxDecodificada{ancho: ancho, alto: alto, comps: len(color)}
	if img.jp2 != nil {
		d.espacio = img.jp2.espacio
	}
	maxBits := 0
	for _, c := range color {
		maxBits = max(maxBits, c.bits)
	}
	d.bits = 8
	if maxBits > 8 && !op.indices && !op.ocho {
		d.bits = 16
	}
	porMuestra := d.bits / 8
	d.muestras = make([]byte, ancho*alto*len(color)*porMuestra)
	for k, c := range color {
		img.volcar(d.muestras, k, len(color), porMuestra, c, planos, ancho, alto, op)
	}
	if alfa != nil {
		d.alfa = make([]byte, ancho*alto)
		img.volcar(d.alfa, 0, 1, 1, *alfa, planos, ancho, alto, opcionesJPX{ocho: true})
	}
	if img.esSYCC(color) && !op.indices {
		syccARGB(d.muestras, len(color), porMuestra)
	}
	return d, nil
}

// esSYCC dice si las muestras están en sYCC y hay que pasarlas a RGB: porque la
// caja colr lo declara, o porque un codestream sin espacio declarado trae tres
// componentes con la croma submuestreada, que es como se reconoce un YCbCr. Es
// la misma deducción que hacen OpenJPEG y los visores que lo usan; sin ella, la
// imagen sale en verde y negro.
func (img *imagenJPX) esSYCC(color []canalJPX) bool {
	if len(color) < 3 {
		return false
	}
	if img.jp2 != nil && (img.jp2.espacio != 0 || img.jp2.icc != nil) {
		return img.jp2.espacio == 18
	}
	if len(color) != 3 || len(img.comps) != 3 {
		return false
	}
	c0, c1 := img.comps[0], img.comps[1]
	return c0.dx == c0.dy && c1.dx != 1
}

// volcar escribe el canal c en la posición k de cada píxel, escalado a la
// profundidad de salida. Una componente submuestreada se repite: la muestra x
// cubre los píxeles de x·dx a (x+1)·dx, contados desde el origen de la imagen.
func (img *imagenJPX) volcar(dst []byte, k, n, porMuestra int, c canalJPX, planos []*planoJPX,
	ancho, alto int, op opcionesJPX,
) {
	pl := planos[c.plano]
	comp := img.comps[c.plano]
	if pl.ancho <= 0 || pl.alto <= 0 {
		return
	}
	var paleta [][]int32
	if c.columna >= 0 {
		paleta = img.jp2.paleta
	}
	tope := uint32(1)<<uint(c.bits) - 1
	salidaMax := uint32(1)<<uint(8*porMuestra) - 1
	for y := 0; y < alto; y++ {
		sy := min(y/comp.dy, pl.alto-1)
		for x := 0; x < ancho; x++ {
			sx := min(x/comp.dx, pl.ancho-1)
			v := uint32(pl.v[sy*pl.ancho+sx])
			if paleta != nil {
				v = uint32(paleta[min(int(v), len(paleta)-1)][c.columna]) //nolint:gosec // G115: valores de paleta de hasta 16 bits sin signo
			}
			switch {
			case op.indices:
				v = min(v, 255)
			case tope != salidaMax:
				v = (v*salidaMax + tope/2) / tope
			}
			i := (y*ancho+x)*n + k
			if porMuestra == 1 {
				dst[i] = byte(v)
			} else {
				binary.BigEndian.PutUint16(dst[i*2:], uint16(v))
			}
		}
	}
}

// syccARGB pasa de sYCC a RGB (IEC 61966-2-1 anexo G) cuando el contenedor
// declara ese espacio y no hubo transformada de componentes que lo deshiciera.
func syccARGB(m []byte, n, porMuestra int) {
	tope := float64(int(1)<<uint(8*porMuestra) - 1)
	medio := (tope + 1) / 2
	leer := func(i int) float64 {
		if porMuestra == 1 {
			return float64(m[i])
		}
		return float64(binary.BigEndian.Uint16(m[i*2:]))
	}
	escribir := func(i int, v float64) {
		v = math.Round(min(max(v, 0), tope))
		if porMuestra == 1 {
			m[i] = byte(v)
		} else {
			binary.BigEndian.PutUint16(m[i*2:], uint16(v))
		}
	}
	for p := 0; p+n <= len(m)/porMuestra; p += n {
		y, cb, cr := leer(p), leer(p+1)-medio, leer(p+2)-medio
		escribir(p, y+1.402*cr)
		escribir(p+1, y-0.344136*cb-0.714136*cr)
		escribir(p+2, y+1.772*cb)
	}
}
