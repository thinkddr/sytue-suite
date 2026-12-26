// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Perfiles ICC (/ICCBased, §8.6.5.5).
//
// Antes el perfil no se leía: se pintaba con el /Alternate, o con el espacio de
// dispositivo de tantos componentes como /N. Es lo que hace un visor sin gestión
// de color, y PDFium —el motor de Foxit— no es uno de ellos: pasa cada color por
// su perfil a sRGB. Medido desde fuera con una rejilla de recuadros, un 25 % de
// negro con el perfil Coated FOGRA27 le sale (208, 209, 210) y en DeviceCMYK
// (199, 200, 202); un azul al 25 % en Apple RGB, (3, 4, 79), y no el 64 de leerlo
// como sRGB; y el gris «Dot Gain 20%» oscurece los medios tonos.
//
// Aquí se interpretan los perfiles que llevan los PDF de verdad, de dispositivo a
// PCS: los de matriz y curvas (RGB con rXYZ/gXYZ/bXYZ y sus TRC, gris con kTRC) y
// los de tablas (A2B en lut8, lut16 y lutAtoB), con curvas `curv` y `para`. Del
// PCS —Lab o XYZ con blanco D50— se pasa a sRGB con la misma matriz que Lab. Lo
// que no se entiende se queda como antes, en el /Alternate.
package pdf

import (
	"encoding/binary"
	"math"
)

// perfilICC es un perfil ya leído, listo para convertir colores a sRGB.
type perfilICC struct {
	n int
	// Matriz y curvas: trc lleva cada componente a luz lineal y matriz, de ahí
	// a XYZ D50. En gris hay una sola curva y la matriz es el blanco D50.
	trc    []curva
	matriz [9]float64
	// lut es la tabla A2B, si el perfil es de tablas.
	lut *lutICC
	// negro es la luminancia del negro del perfil, que la compensación del
	// punto negro lleva al negro del sRGB (`compensarNegro`).
	negro float64
	// rejilla es, con cuatro componentes, el sRGB ya calculado en
	// ladoRejillaICC⁴ muestras: evaluar la tabla del perfil en cada píxel de una
	// foto CMYK costaría lo que cuesta la foto entera.
	rejilla []byte
}

// ladoRejillaICC es el número de muestras por tinta de la rejilla de un perfil
// CMYK: 17⁴ colores, 250 KB.
const ladoRejillaICC = 17

// pcsICC dice cómo vienen codificados los tres valores que da una tabla A2B.
type pcsICC int

const (
	pcsXYZ   pcsICC = iota // u1Fixed15 de 16 bits
	pcsLab8                // lut8: L 0…255 → 0…100, a y b con 128 de cero
	pcsLabV2               // lut16: L 0…0xFF00 → 0…100 (la codificación antigua)
	pcsLabV4               // lutAtoB: L 0…0xFFFF → 0…100
)

// lutICC es una tabla A2B: curvas de entrada, tabla multidimensional, y en
// lutAtoB además curvas M y matriz, y por último curvas de salida.
type lutICC struct {
	ent     int
	curvasA []curva // nil donde es la identidad
	puntos  []int   // muestras por dimensión de la tabla; nil si no hay tabla
	pasos   []int   // salto en `tabla` por dimensión
	tabla   []float32
	curvasM []curva
	matriz  *[12]float64 // 3×3 por filas y el desplazamiento
	curvasB []curva
	codigo  pcsICC
}

// leerPerfilICC interpreta un perfil para un espacio de n componentes, o da nil
// si no lo entiende.
func leerPerfilICC(b []byte, n int) *perfilICC {
	if len(b) < 132 || string(b[36:40]) != "acsp" {
		return nil
	}
	var lab bool
	switch string(b[20:24]) {
	case "Lab ":
		lab = true
	case "XYZ ":
	default:
		return nil
	}
	if componentesDeEspacioICC(string(b[16:20])) != n {
		return nil
	}
	p := &perfilICC{n: n}
	if lut := leerTablaA2B(b, n, lab); lut != nil {
		p.lut = lut
	} else if lab || !p.leerMatrizYCurvas(b) {
		return nil
	}
	p.negro = p.puntoNegro()
	if n == 4 {
		p.precalcularRejilla()
	}
	return p
}

// maxNegroICC es la luminancia de L* = 50: un «negro» más claro que eso no es
// negro, y compensarlo aclararía la imagen entera.
const maxNegroICC = 0.18418651851244416

// puntoNegro es la luminancia del color más oscuro del perfil —todas las
// tintas en CMYK, cero en RGB y gris— tomada como gris neutro y acotada al
// gris medio.
//
// PDFium compensa el punto negro: lleva el negro del perfil al del sRGB y
// estira lo demás en proporción, y por eso el negro de un perfil de papel sale
// negro y no gris oscuro. Medido: el gris «ISO Coated v2 GREY 1c» tiene su
// negro en L* 17 y PDFium lo pinta (0, 0, 0); sin compensar salía (43, 43, 43),
// y de media cada gris se iba ocho niveles. Con compensación, menos de uno.
func (p *perfilICC) puntoNegro() float64 {
	c := make([]float64, p.n)
	if p.n == 4 {
		for i := range c {
			c[i] = 1
		}
	}
	y := p.pcs(c)[1]
	if !(y > 0) {
		return 0
	}
	return min(y, maxNegroICC)
}

// compensarNegro aplica la compensación del punto negro (ISO 18619) hacia un
// destino cuyo negro es el cero: cada componente se estira desde el negro del
// perfil, tomado como gris neutro, hasta el blanco D50.
func (p *perfilICC) compensarNegro(x [3]float64) [3]float64 {
	if p.negro == 0 {
		return x
	}
	for k := range 3 {
		x[k] = (x[k] - p.negro*blancoD50[k]) / (1 - p.negro)
	}
	return x
}

// componentesDeEspacioICC es el número de componentes de la firma de espacio de
// color de la cabecera, o 0 si no es uno de los que se pintan.
func componentesDeEspacioICC(sig string) int {
	switch sig {
	case "GRAY":
		return 1
	case "RGB ":
		return 3
	case "CMYK":
		return 4
	}
	return 0
}

// etiquetaICC devuelve los bytes de la etiqueta `sig`.
func etiquetaICC(b []byte, sig string) []byte {
	if len(b) < 132 {
		return nil
	}
	n := binary.BigEndian.Uint32(b[128:])
	for e := b[132:]; n > 0 && len(e) >= 12; e, n = e[12:], n-1 {
		if string(e[:4]) != sig {
			continue
		}
		off, tam := binary.BigEndian.Uint32(e[4:]), binary.BigEndian.Uint32(e[8:])
		if uint64(off)+uint64(tam) > uint64(len(b)) || tam < 12 {
			return nil
		}
		return b[off : off+tam]
	}
	return nil
}

// leerMatrizYCurvas lee un perfil de matriz y curvas: kTRC en gris, y en RGB
// los tres colorantes con sus curvas.
func (p *perfilICC) leerMatrizYCurvas(b []byte) bool {
	if p.n == 1 {
		c, _, ok := leerCurvaICC(etiquetaICC(b, "kTRC"))
		if !ok {
			return false
		}
		p.trc = []curva{c}
		p.matriz = [9]float64{blancoD50[0], 0, 0, 0, blancoD50[1], 0, 0, 0, blancoD50[2]}
		return true
	}
	if p.n != 3 {
		return false
	}
	p.trc = make([]curva, 3)
	for k, pre := range [3]string{"r", "g", "b"} {
		xyz := etiquetaICC(b, pre+"XYZ")
		if len(xyz) < 20 || string(xyz[:4]) != "XYZ " {
			return false
		}
		for f := range 3 {
			p.matriz[f*3+k] = s15Fixed16(xyz[8+4*f:])
		}
		c, _, ok := leerCurvaICC(etiquetaICC(b, pre+"TRC"))
		if !ok {
			return false
		}
		p.trc[k] = c
	}
	return true
}

// s15Fixed16 lee un número con signo de 16 bits enteros y 16 de fracción.
func s15Fixed16(b []byte) float64 {
	v := float64(binary.BigEndian.Uint32(b))
	if v >= 1<<31 {
		v -= 1 << 32
	}
	return v / 65536
}

// leerCurvaICC lee una curva `curv` o `para` y dice cuántos bytes ocupa. La
// curva es nil si es la identidad.
func leerCurvaICC(t []byte) (curva, int, bool) {
	if len(t) < 12 {
		return nil, 0, false
	}
	switch string(t[:4]) {
	case "curv":
		n := binary.BigEndian.Uint32(t[8:])
		switch {
		case n == 0:
			return nil, 12, true
		case n == 1:
			if len(t) < 14 {
				return nil, 0, false
			}
			g := float64(binary.BigEndian.Uint16(t[12:])) / 256
			if g == 1 || g == 0 {
				return nil, 14, true
			}
			return tabular(func(v float64) float64 { return math.Pow(v, g) }), 14, true
		case uint64(n)*2+12 > uint64(len(t)):
			return nil, 0, false
		}
		e := make([]float64, n)
		for i := range e {
			e[i] = float64(binary.BigEndian.Uint16(t[12+2*i:])) / 65535
		}
		return tabular(func(v float64) float64 { return interpolarTabla(e, v) }), 12 + 2*int(n), true
	case "para":
		tipo := int(binary.BigEndian.Uint16(t[8:]))
		cuantos := [...]int{1, 3, 4, 5, 7}
		if tipo >= len(cuantos) || len(t) < 12+4*cuantos[tipo] {
			return nil, 0, false
		}
		var q [7]float64
		for i := range cuantos[tipo] {
			q[i] = s15Fixed16(t[12+4*i:])
		}
		return tabular(func(v float64) float64 { return acotarICC(curvaParametrica(tipo, q, v)) }), 12 + 4*cuantos[tipo], true
	}
	return nil, 0, false
}

// curvaParametrica evalúa una curva `para` de tipo 0 a 4, con los parámetros
// g, a, b, c, d, e y f en ese orden.
func curvaParametrica(tipo int, q [7]float64, x float64) float64 {
	g, a, b, c, d, e, f := q[0], q[1], q[2], q[3], q[4], q[5], q[6]
	pot := func(base float64) float64 {
		if base <= 0 {
			return 0
		}
		return math.Pow(base, g)
	}
	switch tipo {
	case 0:
		return pot(x)
	case 1:
		if a != 0 && x >= -b/a {
			return pot(a*x + b)
		}
		return 0
	case 2:
		if a != 0 && x >= -b/a {
			return pot(a*x+b) + c
		}
		return c
	case 3:
		if x >= d {
			return pot(a*x + b)
		}
		return c * x
	default:
		if x >= d {
			return pot(a*x+b) + e
		}
		return c*x + f
	}
}

// acotarICC deja un valor en [0, 1]; un NaN, en 0.
func acotarICC(v float64) float64 {
	if !(v > 0) {
		return 0
	}
	return min(v, 1)
}

// interpolarTabla evalúa en v ∈ [0, 1] la curva dada por muestras equiespaciadas.
func interpolarTabla(e []float64, v float64) float64 {
	if len(e) == 1 {
		return e[0]
	}
	x := acotarICC(v) * float64(len(e)-1)
	i := min(int(x), len(e)-2)
	return e[i] + (x-float64(i))*(e[i+1]-e[i])
}

// maxMuestrasTablaICC acota la tabla multidimensional: los perfiles de imprenta
// más grandes llevan 33³ o 17⁴ por 3, y el tope deja de sobra para ellos.
const maxMuestrasTablaICC = 1 << 21

// leerTablaA2B lee la tabla perceptual, A2B0. Es la que usa PDFium aunque el
// contenido pida otra intención con `ri` o con /RI, y aunque la cabecera del
// perfil diga otra: medido, la colorimétrica relativa de FOGRA27 sale igual que
// la perceptual, y e-sRGB, que pide la colorimétrica, sale con la A2B0.
func leerTablaA2B(b []byte, n int, lab bool) *lutICC {
	t := etiquetaICC(b, "A2B0")
	if len(t) < 12 || int(t[8]) != n || t[9] != 3 {
		return nil
	}
	switch string(t[:4]) {
	case "mft1":
		return leerLut8o16(t, n, 3, lab, false)
	case "mft2":
		return leerLut8o16(t, n, 3, lab, true)
	case "mAB ":
		return leerLutAtoB(t, n, lab)
	}
	return nil
}

// leerLut8o16 lee un lut8Type (`mft1`) o un lut16Type (`mft2`). Su matriz solo
// se aplica cuando la entrada es XYZ, que en una A2B no ocurre. Da sal valores: tres
// en una A2B y las cuatro tintas en una B2A.
func leerLut8o16(t []byte, n, sal int, lab, dieciseis bool) *lutICC {
	g := int(t[10])
	if len(t) < 52 || g < 2 {
		return nil
	}
	puntos := make([]int, n)
	for i := range puntos {
		puntos[i] = g
	}
	muestras := muestrasDeRejilla(puntos, sal)
	if muestras == 0 {
		return nil
	}
	l := &lutICC{ent: n, codigo: pcsXYZ}
	entradas, salidas, ancho, off := 256, 256, 1, 48
	if dieciseis {
		entradas, salidas = int(binary.BigEndian.Uint16(t[48:])), int(binary.BigEndian.Uint16(t[50:]))
		ancho, off = 2, 52
		if entradas < 2 || salidas < 2 {
			return nil
		}
	}
	if len(t) < off+ancho*(n*entradas+muestras+sal*salidas) {
		return nil
	}
	valor := func(o int) float64 {
		if dieciseis {
			return float64(binary.BigEndian.Uint16(t[o:])) / 65535
		}
		return float64(t[o]) / 255
	}
	curvas := func(cuantas, largo int) []curva {
		out := make([]curva, cuantas)
		for k := range out {
			e := make([]float64, largo)
			identidad := true
			for i := range e {
				e[i] = valor(off + ancho*(k*largo+i))
				identidad = identidad && math.Abs(e[i]-float64(i)/float64(largo-1)) < 1e-5
			}
			if !identidad {
				out[k] = tabular(func(v float64) float64 { return interpolarTabla(e, v) })
			}
		}
		off += ancho * cuantas * largo
		return out
	}
	l.curvasA = curvas(n, entradas)
	l.puntos, l.pasos = puntos, pasosDeRejilla(puntos, sal)
	l.tabla = make([]float32, muestras)
	for i := range l.tabla {
		l.tabla[i] = float32(valor(off + ancho*i))
	}
	off += ancho * muestras
	l.curvasB = curvas(sal, salidas)
	switch {
	case lab && dieciseis:
		l.codigo = pcsLabV2
	case lab:
		l.codigo = pcsLab8
	}
	return l
}

// leerLutAtoB lee un lutAtoBType (`mAB `): curvas A, tabla, curvas M, matriz y
// curvas B, cada pieza opcional salvo las B.
func leerLutAtoB(t []byte, n int, lab bool) *lutICC {
	if len(t) < 32 {
		return nil
	}
	desp := func(i int) int { return int(binary.BigEndian.Uint32(t[12+4*i:])) }
	offB, offMat, offM, offTabla, offA := desp(0), desp(1), desp(2), desp(3), desp(4)
	l := &lutICC{ent: n, codigo: pcsXYZ}
	if lab {
		l.codigo = pcsLabV4
	}
	var ok bool
	if l.curvasB, ok = curvasSeguidas(t, offB, 3); !ok || offB == 0 {
		return nil
	}
	if offA != 0 {
		if l.curvasA, ok = curvasSeguidas(t, offA, n); !ok {
			return nil
		}
	}
	if offM != 0 {
		if l.curvasM, ok = curvasSeguidas(t, offM, 3); !ok {
			return nil
		}
	}
	if offMat != 0 {
		if offMat > len(t)-48 || offMat < 0 {
			return nil
		}
		l.matriz = new([12]float64)
		for i := range l.matriz {
			l.matriz[i] = s15Fixed16(t[offMat+4*i:])
		}
	}
	if offTabla == 0 {
		// Sin tabla, la entrada pasa tal cual a las curvas siguientes.
		if n != 3 {
			return nil
		}
		return l
	}
	if !l.leerTablaAtoB(t, offTabla) {
		return nil
	}
	return l
}

// leerTablaAtoB lee la tabla de un lutAtoBType: los puntos de cada dimensión,
// la precisión (uno o dos bytes) y las muestras.
func (l *lutICC) leerTablaAtoB(t []byte, off int) bool {
	if off < 0 || off > len(t)-20 {
		return false
	}
	puntos := make([]int, l.ent)
	for i := range puntos {
		puntos[i] = int(t[off+i])
		if puntos[i] < 2 {
			return false
		}
	}
	muestras := muestrasDeRejilla(puntos, 3)
	ancho := int(t[off+16])
	if muestras == 0 || (ancho != 1 && ancho != 2) || len(t)-off-20 < ancho*muestras {
		return false
	}
	l.puntos, l.pasos = puntos, pasosDeRejilla(puntos, 3)
	l.tabla = make([]float32, muestras)
	for i := range l.tabla {
		o := off + 20 + ancho*i
		if ancho == 2 {
			l.tabla[i] = float32(binary.BigEndian.Uint16(t[o:])) / 65535
		} else {
			l.tabla[i] = float32(t[o]) / 255
		}
	}
	return true
}

// curvasSeguidas lee `cuantas` curvas una detrás de otra desde `off`, cada una
// alineada a cuatro bytes.
func curvasSeguidas(t []byte, off, cuantas int) ([]curva, bool) {
	out := make([]curva, cuantas)
	for k := range out {
		if off < 0 || off >= len(t) {
			return nil, false
		}
		c, tam, ok := leerCurvaICC(t[off:])
		if !ok {
			return nil, false
		}
		out[k] = c
		off += (tam + 3) &^ 3
	}
	return out, true
}

// muestrasDeRejilla es el número de valores de una tabla de esos puntos por
// dimensión y `sal` salidas, o 0 si pasa del tope.
func muestrasDeRejilla(puntos []int, sal int) int {
	m := sal
	for _, p := range puntos {
		m *= p
		if m > maxMuestrasTablaICC {
			return 0
		}
	}
	return m
}

// pasosDeRejilla da el salto de cada dimensión en la tabla: la primera entrada
// es la que cambia más despacio.
func pasosDeRejilla(puntos []int, sal int) []int {
	pasos := make([]int, len(puntos))
	s := sal
	for i := len(puntos) - 1; i >= 0; i-- {
		pasos[i] = s
		s *= puntos[i]
	}
	return pasos
}

// pcs evalúa la tabla y da el color en el PCS: XYZ con blanco D50.
func (l *lutICC) pcs(c []float64) [3]float64 {
	var x [8]float64
	for i := range l.ent {
		x[i] = aplicarCurva(l.curvasA, i, acotarICC(valorEn(c, i)))
	}
	var v [3]float64
	if l.tabla != nil {
		v = l.interpolar(x[:l.ent])
	} else {
		v = [3]float64{x[0], x[1], x[2]}
	}
	for k := range 3 {
		v[k] = aplicarCurva(l.curvasM, k, v[k])
	}
	// Lo que sale de la matriz no se acota: si las curvas B son la identidad,
	// un valor negativo llega tal cual al sRGB y allí se recorta canal a canal.
	// Es lo que hace e-sRGB, cuyo negro está en 0,375 y sus primarios llenos
	// valen menos que cero en los otros dos canales: acotado aquí, un rojo al
	// 75 % salía negro, y en PDFium es (192, 0, 0).
	if m := l.matriz; m != nil {
		v = [3]float64{
			m[0]*v[0] + m[1]*v[1] + m[2]*v[2] + m[9],
			m[3]*v[0] + m[4]*v[1] + m[5]*v[2] + m[10],
			m[6]*v[0] + m[7]*v[1] + m[8]*v[2] + m[11],
		}
	}
	for k := range 3 {
		v[k] = aplicarCurva(l.curvasB, k, v[k])
	}
	switch l.codigo {
	case pcsLab8, pcsLabV4:
		return xyzDesdeLab(v[0]*100, v[1]*255-128, v[2]*255-128)
	case pcsLabV2:
		return xyzDesdeLab(v[0]*65535/65280*100, v[1]*65535/256-128, v[2]*65535/256-128)
	case pcsXYZ:
	}
	const u1Fixed15 = 65535.0 / 32768
	return [3]float64{v[0] * u1Fixed15, v[1] * u1Fixed15, v[2] * u1Fixed15}
}

// aplicarCurva pasa v por la curva i de la lista, si la hay y no es la
// identidad.
func aplicarCurva(curvas []curva, i int, v float64) float64 {
	if i < len(curvas) && curvas[i] != nil {
		return curvas[i].en(v)
	}
	return v
}

// interpolar evalúa la tabla en x (cada componente en [0, 1]). Con tres
// entradas, tetraédrica: de la esquina de abajo a la de arriba de la celda por
// el camino que marcan las fracciones de mayor a menor, que usa cuatro muestras
// y no ocho y no ablanda los grises como la trilineal. Con más, lineal en la
// primera entre dos evaluaciones del resto; con una o dos, lineal y bilineal.
// Es lo que da los colores de PDFium en las tablas de pocos puntos: con la
// cuadrilineal, el perfil CMYK de seis puntos por tinta se iba once niveles.
func (l *lutICC) interpolar(x []float64) [3]float64 {
	var celda [8]int
	var f [8]float64
	for i, v := range x {
		p := v * float64(l.puntos[i]-1)
		k := min(int(p), l.puntos[i]-2)
		celda[i], f[i] = k, p-float64(k)
	}
	base := 0
	for i := range x {
		base += celda[i] * l.pasos[i]
	}
	return l.interpolarDesde(base, 0, f[:len(x)])
}

// interpolarDesde interpola en las dimensiones d… de la celda que empieza en el
// índice `base` de la tabla.
func (l *lutICC) interpolarDesde(base, d int, f []float64) [3]float64 {
	switch len(f) - d {
	case 1:
		return l.mezclar(l.muestra(base), l.muestra(base+l.pasos[d]), f[d])
	case 2:
		a := l.mezclar(l.muestra(base), l.muestra(base+l.pasos[d+1]), f[d+1])
		b := l.mezclar(l.muestra(base+l.pasos[d]), l.muestra(base+l.pasos[d]+l.pasos[d+1]), f[d+1])
		return l.mezclar(a, b, f[d])
	case 3:
		return l.tetraedrica(base, l.pasos[d:d+3], f[d:d+3])
	}
	a := l.interpolarDesde(base, d+1, f)
	if f[d] == 0 {
		return a
	}
	return l.mezclar(a, l.interpolarDesde(base+l.pasos[d], d+1, f), f[d])
}

// tetraedrica interpola en un cubo de la tabla: se ordenan las tres fracciones
// de mayor a menor y se va de esquina en esquina sumando una dimensión cada vez.
func (l *lutICC) tetraedrica(base int, pasos []int, f []float64) [3]float64 {
	orden := [3]int{0, 1, 2}
	if f[orden[0]] < f[orden[1]] {
		orden[0], orden[1] = orden[1], orden[0]
	}
	if f[orden[1]] < f[orden[2]] {
		orden[1], orden[2] = orden[2], orden[1]
	}
	if f[orden[0]] < f[orden[1]] {
		orden[0], orden[1] = orden[1], orden[0]
	}
	out := l.muestra(base)
	previa := out
	o := base
	for _, d := range orden {
		o += pasos[d]
		sig := l.muestra(o)
		for k := range 3 {
			out[k] += f[d] * (sig[k] - previa[k])
		}
		previa = sig
	}
	return out
}

func (l *lutICC) muestra(o int) [3]float64 {
	return [3]float64{float64(l.tabla[o]), float64(l.tabla[o+1]), float64(l.tabla[o+2])}
}

func (l *lutICC) mezclar(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1]), a[2] + t*(b[2]-a[2])}
}

// xyz da el color en XYZ con blanco D50, ya con el negro compensado.
func (p *perfilICC) xyz(c []float64) [3]float64 {
	return p.compensarNegro(p.pcs(c))
}

// pcs da el color en el PCS del perfil, pasado a XYZ con blanco D50.
func (p *perfilICC) pcs(c []float64) [3]float64 {
	if p.lut != nil {
		return p.lut.pcs(c)
	}
	var lin [3]float64
	for k, t := range p.trc {
		v := acotarICC(valorEn(c, k))
		if t != nil {
			v = t.en(v)
		}
		lin[k] = v
	}
	if p.n == 1 {
		lin[1], lin[2] = lin[0], lin[0]
	}
	m := &p.matriz
	return [3]float64{
		m[0]*lin[0] + m[1]*lin[1] + m[2]*lin[2],
		m[3]*lin[0] + m[4]*lin[1] + m[5]*lin[2],
		m[6]*lin[0] + m[7]*lin[1] + m[8]*lin[2],
	}
}

// srgb da el color en sRGB, cada componente en [0, 1].
func (p *perfilICC) srgb(c []float64) (r, g, b float64) {
	if p.rejilla != nil {
		return interpolarRejilla4(p.rejilla, ladoRejillaICC, valorEn(c, 0), valorEn(c, 1), valorEn(c, 2), valorEn(c, 3))
	}
	x := p.xyz(c)
	return srgbDesdeXYZD50(x[0], x[1], x[2])
}

// css es el color de relleno o de trazo, de srgbTruncado.
func (p *perfilICC) css(c []float64) string {
	return cssRGB(p.srgbTruncado(c))
}

// srgbTruncado es el color de relleno o de trazo. PDFium trunca cada componente a 8 bits
// antes de pasarlo por el perfil y redondea lo que sale; las imágenes ya llegan
// en 8 bits. Medido con rejillas de dieciséis perfiles RGB y gris, así queda a
// 0,2 niveles de media o menos en quince (sin truncar la entrada, de 0,35 a 0,9)
// y e-sRGB pasa de 1,7 a 1,2; con siete CMYK, FOGRA27 de 0,55 a 0,44 y
// Allgemeines de 0,68 a 0,38. Truncar
// lo que sale, que era la primera explicación, dejaba el blanco de los perfiles
// reales en 254, porque sus colorantes, en s15Fixed16, no suman D50 exacto. Y
// explica la copia del sRGB de HP con cada 0x0D cambiado por 0x0A que circula
// en PDF/A: su curva baja de golpe en x = 0,25, que en 8 bits no se toca nunca.
func (p *perfilICC) srgbTruncado(c []float64) (r, g, b float64) {
	var buf [4]float64
	q := buf[:0]
	for _, v := range c {
		q = append(q, math.Floor(acotarICC(v)*255+1e-6)/255)
	}
	return p.srgb(q)
}

// precalcularRejilla llena la rejilla de un perfil de cuatro componentes.
func (p *perfilICC) precalcularRejilla() {
	const l = ladoRejillaICC
	rejilla := make([]byte, 0, 3*l*l*l*l)
	var c [4]float64
	for i := range l * l * l * l {
		for k, q := 3, i; k >= 0; k-- {
			c[k] = float64(q%l) / (l - 1)
			q /= l
		}
		x := p.xyz(c[:])
		r, g, b := srgbDesdeXYZD50(x[0], x[1], x[2])
		rejilla = append(rejilla, byteDe(r), byteDe(g), byteDe(b))
	}
	p.rejilla = rejilla
}

// espacioICC es el espacio de un [/ICCBased flujo]: el del perfil si se
// entiende, y si no, como antes, el /Alternate o el de dispositivo de /N
// componentes. Es lo mismo que hace PDFium con un perfil que no puede usar: uno
// que dice ser Lab con tres componentes, o cuyo espacio no existe, sale igual
// que en DeviceRGB.
func (l *lienzo) espacioICC(st *pdfStream, prof int) *espacioColor {
	if ec, ok := l.d.espaciosICC[st]; ok {
		return ec
	}
	ec := l.leerEspacioICC(st, prof)
	if l.d.espaciosICC == nil {
		l.d.espaciosICC = map[*pdfStream]*espacioColor{}
	}
	l.d.espaciosICC[st] = ec
	return ec
}

func (l *lienzo) leerEspacioICC(st *pdfStream, prof int) *espacioColor {
	nPDF, _ := comoEntero(l.d.resolver(st.Dict["N"]))
	n := componentesICC(nPDF)
	if n > 0 {
		if datos, err := l.d.datosDeFlujo(st); err == nil {
			if n == 3 && esSRGBDeHP(datos) {
				return espacioRGB
			}
			if p := leerPerfilICC(datos, n); p != nil {
				switch {
				case p.equivaleADispositivo() && n == 3:
					return espacioRGB
				case p.equivaleADispositivo() && n == 1:
					return espacioGris
				}
				return &espacioColor{clase: "ICC", n: n, icc: p}
			}
		}
	}
	if alt, ok := st.Dict["Alternate"]; ok {
		return l.espacio(alt, prof+1)
	}
	switch n {
	case 1:
		return espacioGris
	case 4:
		return espacioCMYK
	}
	return espacioRGB
}

// componentesICC da los componentes de un /N que se sabe pintar —1, 3 o 4— y
// 0 para cualquier otro. Devuelve la constante, no el número leído: de él salen
// el tamaño de cada tabla del perfil y el de los colores del espacio, y así
// ningún número del fichero llega a un make (lo vigila CodeQL).
func componentesICC(n int64) int {
	switch n {
	case 1:
		return 1
	case 3:
		return 3
	case 4:
		return 4
	}
	return 0
}

// esSRGBDeHP reconoce el perfil sRGB de HP y sus copias, el más corriente en
// los PDF: 3144 bytes con su descripción en el byte 400. PDFium lo pinta como
// DeviceRGB sin mirar lo que lleva dentro, y medido desde fuera es justo eso lo
// que mira: con la curva cambiada a lineal sigue saliendo DeviceRGB, y con un
// byte de más al final, o sin la descripción, ya se aplica el perfil. Importa
// porque hay copias dañadas: en una de veraPDF un salto de línea mal convertido
// cambió una muestra de la curva, y leída así un azul al 25 % salía cinco
// niveles más oscuro.
func esSRGBDeHP(b []byte) bool {
	const desc = "sRGB IEC61966-2.1"
	return len(b) == 3144 && string(b[400:400+len(desc)]) == desc
}

// equivaleADispositivo dice si el perfil pinta, con dos niveles de margen, lo
// mismo que el espacio de dispositivo de sus componentes: el sRGB en RGB, y en
// gris el valor tal cual. Casi la mitad de los perfiles de los PDF son sRGB, y
// leídos como DeviceRGB un JPEG se sirve sin decodificar y una página no paga
// la conversión. El margen es el redondeo: PDFium, con un sRGB que no es el de
// HP, se separa un nivel de DeviceRGB, y nosotros otro de PDFium. CMYK nunca:
// ningún perfil de imprenta da el CMYK de dispositivo.
func (p *perfilICC) equivaleADispositivo() bool {
	if p.n == 4 {
		return false
	}
	const pasos = 8
	c := make([]float64, p.n)
	total := 1
	for range p.n {
		total *= pasos + 1
	}
	for i := range total {
		q := i
		for k := range c {
			c[k] = float64(q%(pasos+1)) / pasos
			q /= pasos + 1
		}
		r, g, b := p.srgb(c)
		for k, v := range [3]float64{r, g, b} {
			esperado := c[min(k, p.n-1)]
			if d := int(byteDe(v)) - int(byteDe(esperado)); d > 2 || d < -2 {
				return false
			}
		}
	}
	return true
}
