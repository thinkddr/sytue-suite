// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Color, funciones y sombreados para el render de PDF a SVG.
//
// Un PDF no dice «rojo»: dice «0.9 0.1 0.1 en el espacio que declaré hace tres
// operadores», y ese espacio puede ser una tabla indexada, una tinta plana con
// una función de conversión detrás, o un perfil ICC incrustado. Aquí se traduce
// todo eso a los seis dígitos hexadecimales que entiende CSS.
//
// Las funciones (§7.10) hacen falta para dos cosas: convertir tintas planas a un
// color que se pueda pintar, y sacar las paradas de un degradado. Se implementan
// los tipos 0 (muestreada), 2 (exponencial) y 3 (cosida); el tipo 4 —una
// calculadora PostScript— se aproxima por sus extremos, que para un degradado da
// la dirección correcta aunque no el punto medio exacto.
package pdf

import (
	"math"
	"strconv"
	"strings"
)

// --- Espacios de color -------------------------------------------------------

type espacioColor struct {
	clase  string // Gray | RGB | CMYK | Indexed | Sep | Lab | Pattern
	n      int    // número de componentes de entrada
	base   *espacioColor
	tabla  []byte // paleta de Indexed, ya en componentes del espacio base
	maxIdx int
	fn     *funcionPDF // transformación de tinta de Separation/DeviceN
}

var (
	espacioGris    = &espacioColor{clase: "Gray", n: 1}
	espacioRGB     = &espacioColor{clase: "RGB", n: 3}
	espacioCMYK    = &espacioColor{clase: "CMYK", n: 4}
	espacioPatron  = &espacioColor{clase: "Pattern", n: 1}
	espacioDefecto = espacioGris
)

// inicial es el color que toma el espacio al seleccionarlo (§8.6.8): negro en
// todos los de dispositivo, que es lo que espera quien dibuja sin fijar color.
func (ec *espacioColor) inicial() string {
	if ec == nil {
		return "#000000"
	}
	if ec.clase == "Pattern" {
		return "none"
	}
	return "#000000"
}

func (ec *espacioColor) componentes() int {
	if ec == nil {
		return 1
	}
	return ec.n
}

// css convierte los componentes al color CSS del espacio.
func (ec *espacioColor) css(c []float64) string {
	if ec == nil {
		return cssGris(valorEn(c, 0))
	}
	switch ec.clase {
	case "RGB":
		return cssRGB(valorEn(c, 0), valorEn(c, 1), valorEn(c, 2))
	case "CMYK":
		return cssCMYK(valorEn(c, 0), valorEn(c, 1), valorEn(c, 2), valorEn(c, 3))
	case "Lab":
		return cssLab(valorEn(c, 0), valorEn(c, 1), valorEn(c, 2))
	case "Indexed":
		return ec.cssIndexado(int(valorEn(c, 0) + 0.5))
	case "Sep":
		if ec.fn != nil {
			return ec.base.css(ec.fn.evaluarVarias(c))
		}
		// Sin función que la convierta, una tinta al 100 % es negro y al 0 %
		// blanco: es la interpretación que menos sorprende.
		return cssGris(1 - valorEn(c, 0))
	case "Pattern":
		return "#808080"
	default:
		return cssGris(valorEn(c, 0))
	}
}

func (ec *espacioColor) cssIndexado(i int) string {
	base := ec.base
	if base == nil {
		base = espacioRGB
	}
	nb := base.componentes()
	if i < 0 {
		i = 0
	}
	if i > ec.maxIdx {
		i = ec.maxIdx
	}
	off := i * nb
	if off+nb > len(ec.tabla) {
		return "#000000"
	}
	comp := make([]float64, nb)
	for j := 0; j < nb; j++ {
		comp[j] = float64(ec.tabla[off+j]) / 255
	}
	if base.clase == "Lab" {
		// En Lab la tabla NO es 0-1: L va de 0 a 100 y a/b de -128 a 127.
		comp[0] *= 100
		comp[1] = comp[1]*255 - 128
		comp[2] = comp[2]*255 - 128
	}
	return base.css(comp)
}

func valorEn(c []float64, i int) float64 {
	if i < len(c) {
		return c[i]
	}
	return 0
}

func cssGris(g float64) string {
	v := byteDe(g)
	return "#" + hex2(v) + hex2(v) + hex2(v)
}

func cssRGB(r, g, b float64) string {
	return "#" + hex2(byteDe(r)) + hex2(byteDe(g)) + hex2(byteDe(b))
}

// cssCMYK usa la conversión naíf (§10.4.2.3). No es colorimétrica —para eso
// haría falta el perfil de salida— pero es la que aplican todos los visores y
// la que el diseñador vio al exportar.
func cssCMYK(c, m, y, k float64) string {
	return cssRGB((1-acotar01(c))*(1-acotar01(k)),
		(1-acotar01(m))*(1-acotar01(k)),
		(1-acotar01(y))*(1-acotar01(k)))
}

// cssLab pasa de CIE L*a*b* (D50) a sRGB.
func cssLab(l, a, b float64) string {
	fy := (l + 16) / 116
	fx := fy + a/500
	fz := fy - b/200
	g := func(t float64) float64 {
		if t > 6.0/29 {
			return t * t * t
		}
		return 3 * (6.0 / 29) * (6.0 / 29) * (t - 4.0/29)
	}
	// Blanco de referencia D50, que es el que fija la especificación para PDF.
	x, y, z := 0.9642*g(fx), 1.0*g(fy), 0.8249*g(fz)
	lr := 3.1338561*x - 1.6168667*y - 0.4906146*z
	lg := -0.9787684*x + 1.9161415*y + 0.0334540*z
	lb := 0.0719453*x - 0.2289914*y + 1.4052427*z
	gamma := func(v float64) float64 {
		if v <= 0.0031308 {
			return 12.92 * v
		}
		return 1.055*math.Pow(math.Max(v, 0), 1/2.4) - 0.055
	}
	return cssRGB(gamma(lr), gamma(lg), gamma(lb))
}

func byteDe(v float64) byte {
	x := int(math.Round(acotar01(v) * 255))
	return byte(x & 0xFF)
}

func hex2(v byte) string {
	const d = "0123456789abcdef"
	return string([]byte{d[v>>4], d[v&0x0f]})
}

// espacioPorNombre resuelve el operando de `cs`/`CS`: o es uno de los nombres de
// dispositivo, o es la clave de un recurso /ColorSpace.
func (l *lienzo) espacioPorNombre(nombre pdfName, recursos pdfDict) *espacioColor {
	switch nombre {
	case "DeviceGray", "G", "CalGray":
		return espacioGris
	case "DeviceRGB", "RGB", "CalRGB":
		return espacioRGB
	case "DeviceCMYK", "CMYK":
		return espacioCMYK
	case "Pattern":
		return espacioPatron
	}
	if recursos != nil {
		if cat, ok := l.d.resolver(recursos["ColorSpace"]).(pdfDict); ok {
			if v, ok := cat[nombre]; ok {
				return l.espacio(v, 0)
			}
		}
	}
	return espacioDefecto
}

// espacio interpreta la definición de un espacio de color, que puede ser un
// nombre o un array con su familia en la primera posición.
// las once que existen no se simplifican, se enumeran.
//
//nolint:gocognit,gocyclo // Un espacio de color de PDF es una familia por rama (§8.6):
func (l *lienzo) espacio(o pdfObj, prof int) *espacioColor {
	if prof > 8 {
		return espacioDefecto
	}
	switch v := l.d.resolver(o).(type) {
	case pdfName:
		return l.espacioPorNombre(v, nil)
	case pdfArray:
		if len(v) == 0 {
			return espacioDefecto
		}
		familia, _ := l.d.resolver(v[0]).(pdfName)
		switch familia {
		case "ICCBased":
			// El perfil ICC no se interpreta: se usa el espacio alternativo, y si
			// no lo declara, el que corresponda al número de componentes. Es lo que
			// hace cualquier visor sin gestión de color, y acierta salvo en tintas
			// muy separadas del sRGB.
			if len(v) >= 2 {
				if st, ok := l.d.resolver(v[1]).(*pdfStream); ok {
					if alt, ok := st.Dict["Alternate"]; ok {
						return l.espacio(alt, prof+1)
					}
					if n, ok := comoEntero(l.d.resolver(st.Dict["N"])); ok {
						switch n {
						case 1:
							return espacioGris
						case 4:
							return espacioCMYK
						}
					}
				}
			}
			return espacioRGB
		case "CalRGB":
			return espacioRGB
		case "CalGray":
			return espacioGris
		case "Lab":
			return &espacioColor{clase: "Lab", n: 3}
		case "Indexed", "I":
			return l.espacioIndexado(v, prof)
		case "Separation":
			ec := &espacioColor{clase: "Sep", n: 1, base: espacioGris}
			if len(v) >= 3 {
				ec.base = l.espacio(v[2], prof+1)
			}
			if len(v) >= 4 {
				ec.fn = l.funcion(v[3], 0)
			}
			return ec
		case "DeviceN":
			ec := &espacioColor{clase: "Sep", n: 1, base: espacioGris}
			if nombres, ok := l.d.resolver(v[1]).(pdfArray); ok {
				ec.n = len(nombres)
			}
			if len(v) >= 3 {
				ec.base = l.espacio(v[2], prof+1)
			}
			if len(v) >= 4 {
				ec.fn = l.funcion(v[3], 0)
			}
			return ec
		case "Pattern":
			if len(v) >= 2 {
				return &espacioColor{clase: "Pattern", n: 1, base: l.espacio(v[1], prof+1)}
			}
			return espacioPatron
		case "DeviceGray":
			return espacioGris
		case "DeviceRGB":
			return espacioRGB
		case "DeviceCMYK":
			return espacioCMYK
		}
	}
	return espacioDefecto
}

func (l *lienzo) espacioIndexado(v pdfArray, prof int) *espacioColor {
	ec := &espacioColor{clase: "Indexed", n: 1, base: espacioRGB}
	if len(v) >= 2 {
		ec.base = l.espacio(v[1], prof+1)
	}
	if len(v) >= 3 {
		if hv, ok := comoEntero(l.d.resolver(v[2])); ok {
			ec.maxIdx = int(hv)
		}
	}
	if len(v) >= 4 {
		switch t := l.d.resolver(v[3]).(type) {
		case pdfString:
			ec.tabla = []byte(t)
		case *pdfStream:
			if b, err := l.d.datosDeFlujo(t); err == nil {
				ec.tabla = b
			}
		}
	}
	return ec
}

// color aplica `sc`/`scn`/`SC`/`SCN`. Con un espacio de patrón, el último
// operando es el NOMBRE del patrón y los anteriores (si es un mosaico no
// coloreado, PaintType 2) son los componentes del espacio subyacente (§8.7.3.3).
func (e *ejecucion) color(ops []pdfObj, trazo bool) {
	ec := e.estado.csRelleno
	if trazo {
		ec = e.estado.csTrazo
	}
	if ec != nil && ec.clase == "Pattern" {
		if len(ops) > 0 {
			if nom, ok := e.l.d.resolver(ops[len(ops)-1]).(pdfName); ok {
				e.aplicarPatron(nom, trazo, e.colorBasePatron(ec, ops[:len(ops)-1]))
			}
		}
		return
	}
	comps := make([]float64, 0, len(ops))
	for _, o := range ops {
		comps = append(comps, comoReal(e.l.d.resolver(o)))
	}
	css := ec.css(comps)
	if trazo {
		e.estado.trazo, e.estado.patTrazo = css, nil
	} else {
		e.estado.relleno, e.estado.patRelleno = css, nil
	}
}

func (e *ejecucion) colorBasePatron(ec *espacioColor, ops []pdfObj) string {
	base := ec.base
	if base == nil {
		if len(ops) == 0 {
			return "#000000"
		}
		base = espacioGris
	}
	nComp := base.componentes()
	if len(ops) < nComp {
		return base.inicial()
	}
	comps := make([]float64, nComp)
	inicio := len(ops) - nComp
	for i := 0; i < nComp; i++ {
		comps[i] = comoReal(e.l.d.resolver(ops[inicio+i]))
	}
	return base.css(comps)
}

// --- Funciones ---------------------------------------------------------------

type funcionPDF struct {
	tipo     int
	dominio  []float64
	rango    []float64
	c0, c1   []float64
	exp      float64
	trozos   []*funcionPDF
	limites  []float64
	codifica []float64
	muestras []byte
	tamano   []int
	bps      int
	decodif  []float64
	nSalida  int
	psTokens []tokenPS
}

// funcion interpreta un diccionario o flujo de función. Un array de funciones
// (una por componente de salida) se envuelve en una función compuesta.
// uno; el anidamiento es el del formato.
//
//nolint:gocognit,gocyclo // Cuatro tipos de función (§7.10) con campos distintos cada
func (l *lienzo) funcion(o pdfObj, prof int) *funcionPDF {
	if prof > 8 {
		return nil
	}
	res := l.d.resolver(o)
	if arr, ok := res.(pdfArray); ok {
		// Array de N funciones de 1 salida cada una: se representa como tipo -1,
		// que `evaluar` y `evaluarVarias` tratan como concatenación.
		f := &funcionPDF{tipo: -1, dominio: []float64{0, 1}}
		for _, e := range arr {
			if sub := l.funcion(e, prof+1); sub != nil {
				if len(f.trozos) == 0 && len(sub.dominio) >= 2 {
					f.dominio = sub.dominio
				}
				f.trozos = append(f.trozos, sub)
			}
		}
		f.nSalida = len(f.trozos)
		return f
	}

	var dict pdfDict
	var st *pdfStream
	switch v := res.(type) {
	case pdfDict:
		dict = v
	case *pdfStream:
		dict, st = v.Dict, v
	default:
		return nil
	}

	f := &funcionPDF{exp: 1}
	if v, ok := comoEntero(l.d.resolver(dict["FunctionType"])); ok {
		f.tipo = int(v)
	}
	f.dominio = l.reales(dict["Domain"])
	f.rango = l.reales(dict["Range"])
	if len(f.dominio) < 2 {
		f.dominio = []float64{0, 1}
	}

	switch f.tipo {
	case 2:
		f.c0 = l.reales(dict["C0"])
		f.c1 = l.reales(dict["C1"])
		if len(f.c0) == 0 {
			f.c0 = []float64{0}
		}
		if len(f.c1) == 0 {
			f.c1 = []float64{1}
		}
		if v, ok := dict["N"]; ok {
			f.exp = comoReal(l.d.resolver(v))
		}
		f.nSalida = len(f.c0)
	case 3:
		if arr, ok := l.d.resolver(dict["Functions"]).(pdfArray); ok {
			for _, e := range arr {
				f.trozos = append(f.trozos, l.funcion(e, prof+1))
			}
		}
		f.limites = l.reales(dict["Bounds"])
		f.codifica = l.reales(dict["Encode"])
		if len(f.trozos) > 0 && f.trozos[0] != nil {
			f.nSalida = f.trozos[0].nSalida
		}
	case 0:
		if st == nil {
			return nil
		}
		datos, err := l.d.datosDeFlujo(st)
		if err != nil {
			return nil
		}
		f.muestras = datos
		for _, v := range l.reales(dict["Size"]) {
			f.tamano = append(f.tamano, int(v))
		}
		f.bps = 8
		if v, ok := comoEntero(l.d.resolver(dict["BitsPerSample"])); ok {
			f.bps = int(v)
		}
		f.codifica = l.reales(dict["Encode"])
		f.decodif = l.reales(dict["Decode"])
		f.nSalida = len(f.rango) / 2
	case 4:
		if st != nil {
			if datos, err := l.d.datosDeFlujo(st); err == nil {
				f.psTokens = tokenizarPS(datos)
			}
		}
		f.nSalida = len(f.rango) / 2
	}
	if f.nSalida == 0 {
		f.nSalida = 1
	}
	return f
}

func (l *lienzo) reales(o pdfObj) []float64 {
	arr, ok := l.d.resolver(o).(pdfArray)
	if !ok {
		return nil
	}
	out := make([]float64, 0, len(arr))
	for _, e := range arr {
		out = append(out, comoReal(l.d.resolver(e)))
	}
	return out
}

// evaluar aplica la función a una entrada escalar, que es el caso de los
// degradados y de las tintas planas de un solo componente.
func (f *funcionPDF) evaluar(x float64) []float64 {
	if f == nil {
		return []float64{0}
	}
	d0, d1 := f.dominio[0], f.dominio[1]
	if x < math.Min(d0, d1) {
		x = math.Min(d0, d1)
	}
	if x > math.Max(d0, d1) {
		x = math.Max(d0, d1)
	}

	switch f.tipo {
	case -1: // array de funciones: una salida por cada una
		out := make([]float64, 0, len(f.trozos))
		for _, sub := range f.trozos {
			v := sub.evaluar(x)
			if len(v) > 0 {
				out = append(out, v[0])
			} else {
				out = append(out, 0)
			}
		}
		return out
	case 2:
		t := math.Pow(normalizar(x, d0, d1), f.exp)
		n := len(f.c0)
		if len(f.c1) < n {
			n = len(f.c1)
		}
		out := make([]float64, n)
		for i := 0; i < n; i++ {
			out[i] = f.c0[i] + t*(f.c1[i]-f.c0[i])
		}
		return out
	case 3:
		return f.evaluarCosida(x, d0, d1)
	case 0:
		return f.evaluarMuestreada(x, d0, d1)
	case 4:
		if len(f.psTokens) > 0 {
			return f.evaluarPS([]float64{x})
		}
		out := make([]float64, f.nSalida)
		t := normalizar(x, d0, d1)
		for i := 0; i < f.nSalida && 2*i+1 < len(f.rango); i++ {
			out[i] = f.rango[2*i] + t*(f.rango[2*i+1]-f.rango[2*i])
		}
		return out
	}
	return []float64{0}
}

// evaluarVarias aplica la función a una entrada de varios componentes (DeviceN,
// sombreados de función de dos variables y calculadoras PostScript).
func (f *funcionPDF) evaluarVarias(c []float64) []float64 {
	if f == nil || len(c) == 0 {
		return []float64{0}
	}
	if len(c) == 1 && f.tipo != 4 {
		return f.evaluar(c[0])
	}
	entradas := make([]float64, len(c))
	for i, x := range c {
		if 2*i+1 < len(f.dominio) {
			d0, d1 := f.dominio[2*i], f.dominio[2*i+1]
			x = math.Max(math.Min(d0, d1), math.Min(math.Max(d0, d1), x))
		}
		entradas[i] = x
	}
	switch f.tipo {
	case -1:
		out := make([]float64, 0, len(f.trozos))
		for _, sub := range f.trozos {
			v := sub.evaluarVarias(entradas)
			if len(v) > 0 {
				out = append(out, v[0])
			} else {
				out = append(out, 0)
			}
		}
		return out
	case 0:
		if len(f.tamano) >= 2 && len(entradas) >= 2 {
			return f.evaluarMuestreada2D(entradas[0], entradas[1])
		}
		return f.evaluar(entradas[0])
	case 4:
		if len(f.psTokens) > 0 {
			return f.evaluarPS(entradas)
		}
	}
	return f.evaluar(entradas[0])
}

func (f *funcionPDF) evaluarCosida(x, d0, d1 float64) []float64 {
	if len(f.trozos) == 0 {
		return []float64{0}
	}
	k := 0
	for k < len(f.limites) && x >= f.limites[k] {
		k++
	}
	if k >= len(f.trozos) {
		k = len(f.trozos) - 1
	}
	bajo := d0
	if k > 0 {
		bajo = f.limites[k-1]
	}
	alto := d1
	if k < len(f.limites) {
		alto = f.limites[k]
	}
	e0, e1 := 0.0, 1.0
	if 2*k+1 < len(f.codifica) {
		e0, e1 = f.codifica[2*k], f.codifica[2*k+1]
	}
	t := e0 + normalizar(x, bajo, alto)*(e1-e0)
	if f.trozos[k] == nil {
		return []float64{0}
	}
	return f.trozos[k].evaluar(t)
}

// evaluarMuestreada lee la tabla de una función de tipo 0 interpolando
// linealmente entre las dos muestras vecinas. Solo se implementa una entrada:
// una función muestreada de dos entradas es un sombreado de malla, y esos no se
// pintan aquí.
func (f *funcionPDF) evaluarMuestreada(x, d0, d1 float64) []float64 {
	if len(f.tamano) == 0 || f.tamano[0] < 1 || f.nSalida == 0 {
		return []float64{0}
	}
	tam := f.tamano[0]
	e0, e1 := 0.0, float64(tam-1)
	if len(f.codifica) >= 2 {
		e0, e1 = f.codifica[0], f.codifica[1]
	}
	pos := e0 + normalizar(x, d0, d1)*(e1-e0)
	pos = math.Max(0, math.Min(float64(tam-1), pos))
	i0 := int(math.Floor(pos))
	i1 := i0 + 1
	if i1 > tam-1 {
		i1 = tam - 1
	}
	frac := pos - float64(i0)

	maxVal := float64(uint64(1)<<uint(f.bps) - 1)
	out := make([]float64, f.nSalida)
	for j := 0; j < f.nSalida; j++ {
		v0 := float64(f.muestra(i0*f.nSalida+j)) / maxVal
		v1 := float64(f.muestra(i1*f.nSalida+j)) / maxVal
		v := v0 + frac*(v1-v0)
		// /Decode, si está, reescala; si no, se usa /Range.
		lo, hi := 0.0, 1.0
		switch {
		case 2*j+1 < len(f.decodif):
			lo, hi = f.decodif[2*j], f.decodif[2*j+1]
		case 2*j+1 < len(f.rango):
			lo, hi = f.rango[2*j], f.rango[2*j+1]
		}
		out[j] = lo + v*(hi-lo)
	}
	return out
}

func (f *funcionPDF) evaluarMuestreada2D(x0, x1 float64) []float64 {
	if len(f.tamano) < 2 || f.tamano[0] < 1 || f.tamano[1] < 1 || f.nSalida == 0 {
		return []float64{0}
	}
	indice := func(k int, x float64) (int, int, float64) {
		tam := f.tamano[k]
		d0, d1 := 0.0, 1.0
		if 2*k+1 < len(f.dominio) {
			d0, d1 = f.dominio[2*k], f.dominio[2*k+1]
		}
		e0, e1 := 0.0, float64(tam-1)
		if 2*k+1 < len(f.codifica) {
			e0, e1 = f.codifica[2*k], f.codifica[2*k+1]
		}
		pos := e0 + normalizar(x, d0, d1)*(e1-e0)
		pos = math.Max(0, math.Min(float64(tam-1), pos))
		i0 := int(math.Floor(pos))
		i1 := min(i0+1, tam-1)
		return i0, i1, pos - float64(i0)
	}
	i0, i1, tx := indice(0, x0)
	j0, j1, ty := indice(1, x1)
	tam0 := f.tamano[0]
	maxVal := float64(uint64(1)<<uint(f.bps) - 1)
	out := make([]float64, f.nSalida)
	for c := 0; c < f.nSalida; c++ {
		m00 := float64(f.muestra((j0*tam0+i0)*f.nSalida+c)) / maxVal
		m10 := float64(f.muestra((j0*tam0+i1)*f.nSalida+c)) / maxVal
		m01 := float64(f.muestra((j1*tam0+i0)*f.nSalida+c)) / maxVal
		m11 := float64(f.muestra((j1*tam0+i1)*f.nSalida+c)) / maxVal
		v0 := m00 + tx*(m10-m00)
		v1 := m01 + tx*(m11-m01)
		v := v0 + ty*(v1-v0)
		lo, hi := 0.0, 1.0
		switch {
		case 2*c+1 < len(f.decodif):
			lo, hi = f.decodif[2*c], f.decodif[2*c+1]
		case 2*c+1 < len(f.rango):
			lo, hi = f.rango[2*c], f.rango[2*c+1]
		}
		out[c] = lo + v*(hi-lo)
	}
	return out
}

// --- Calculadora PostScript (FunctionType 4, §7.10.5) ------------------------

type tokenPS struct {
	op     string
	num    float64
	esNum  bool
	esInt  bool
	bloque []tokenPS
}

type valorPS struct {
	num    float64
	esInt  bool
	esBool bool
	bloque []tokenPS
}

func tokenizarPS(src []byte) []tokenPS {
	tokens, _ := leerBloquePS(src, 0)
	if len(tokens) == 1 && tokens[0].bloque != nil {
		return tokens[0].bloque
	}
	return tokens
}

func leerBloquePS(src []byte, pos int) ([]tokenPS, int) {
	var out []tokenPS
	for pos < len(src) {
		pos = saltarEspaciosYComentariosPS(src, pos)
		if pos >= len(src) {
			break
		}
		if src[pos] == '{' {
			var sub []tokenPS
			sub, pos = leerBloquePS(src, pos+1)
			out = append(out, tokenPS{bloque: sub})
			continue
		}
		if src[pos] == '}' {
			return out, pos + 1
		}
		ini := pos
		for pos < len(src) && !esDelimitadorPS(src[pos]) {
			pos++
		}
		pal := string(src[ini:pos])
		if v, err := strconv.ParseInt(pal, 10, 64); err == nil {
			out = append(out, tokenPS{num: float64(v), esNum: true, esInt: true})
		} else if v, err := strconv.ParseFloat(pal, 64); err == nil {
			out = append(out, tokenPS{num: v, esNum: true})
		} else {
			out = append(out, tokenPS{op: pal})
		}
	}
	return out, pos
}

func saltarEspaciosYComentariosPS(src []byte, pos int) int {
	for pos < len(src) {
		if esEspacioPDF(src[pos]) {
			pos++
			continue
		}
		if src[pos] == '%' {
			for pos < len(src) && src[pos] != '\n' && src[pos] != '\r' {
				pos++
			}
			continue
		}
		break
	}
	return pos
}

func esDelimitadorPS(b byte) bool {
	return esEspacioPDF(b) || b == '{' || b == '}' || b == '%'
}

func (f *funcionPDF) evaluarPS(entradas []float64) []float64 {
	pila := make([]valorPS, 0, len(entradas)+8)
	for _, x := range entradas {
		pila = append(pila, valorPS{num: x})
	}
	pasos := 0
	pila = ejecutarPS(f.psTokens, pila, &pasos)
	out := make([]float64, f.nSalida)
	base := max(len(pila)-f.nSalida, 0)
	for i := 0; i < f.nSalida; i++ {
		var v float64
		if base+i < len(pila) {
			v = pila[base+i].num
		}
		if 2*i+1 < len(f.rango) {
			d0, d1 := f.rango[2*i], f.rango[2*i+1]
			v = math.Max(math.Min(d0, d1), math.Min(math.Max(d0, d1), v))
		}
		out[i] = v
	}
	return out
}

// psSmallInteger checks both conversion steps: a finite float to int64, then a
// signed integer to the native index width. The interpreter stack has 1024 slots.
func psSmallInteger(raw float64) (int, bool) {
	if math.IsNaN(raw) || raw < -1024 || raw > 1024 {
		return 0, false
	}
	value := int64(raw)
	if value < -1024 || value > 1024 {
		return 0, false
	}
	return int(value), true
}

//nolint:gocognit,gocyclo // Conjunto fijo de operadores de la tabla 42 de PDF (§7.10.5).
func ejecutarPS(tokens []tokenPS, pila []valorPS, pasos *int) []valorPS {
	pop := func() valorPS {
		if len(pila) == 0 {
			return valorPS{}
		}
		v := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		return v
	}
	push := func(v float64) {
		if len(pila) < 1024 {
			pila = append(pila, valorPS{num: v})
		}
	}
	pushNum := func(v float64, esInt bool) {
		if len(pila) < 1024 {
			pila = append(pila, valorPS{num: v, esInt: esInt})
		}
	}
	pushBool := func(b bool) {
		v := 0.0
		if b {
			v = 1
		}
		if len(pila) < 1024 {
			pila = append(pila, valorPS{num: v, esBool: true})
		}
	}
	for _, tk := range tokens {
		*pasos++
		if *pasos > 4096 {
			return pila
		}
		if tk.esNum {
			pushNum(tk.num, tk.esInt)
			continue
		}
		if tk.bloque != nil {
			if len(pila) < 1024 {
				pila = append(pila, valorPS{bloque: tk.bloque})
			}
			continue
		}
		switch tk.op {
		case "true":
			pushBool(true)
		case "false":
			pushBool(false)
		case "add":
			b, a := pop(), pop()
			pushNum(a.num+b.num, a.esInt && b.esInt)
		case "sub":
			b, a := pop(), pop()
			pushNum(a.num-b.num, a.esInt && b.esInt)
		case "mul":
			b, a := pop(), pop()
			pushNum(a.num*b.num, a.esInt && b.esInt)
		case "div":
			b, a := pop().num, pop().num
			if b != 0 {
				push(a / b)
			} else {
				push(0)
			}
		case "idiv":
			b, a := pop(), pop()
			if !a.esInt || !b.esInt || int64(b.num) == 0 {
				return nil
			}
			pushNum(float64(int64(a.num)/int64(b.num)), true)
		case "mod":
			b, a := pop(), pop()
			if !a.esInt || !b.esInt || int64(b.num) == 0 {
				return nil
			}
			pushNum(float64(int64(a.num)%int64(b.num)), true)
		case "neg":
			a := pop()
			pushNum(-a.num, a.esInt)
		case "abs":
			a := pop()
			pushNum(math.Abs(a.num), a.esInt)
		case "ceiling":
			a := pop()
			pushNum(math.Ceil(a.num), a.esInt)
		case "floor":
			a := pop()
			pushNum(math.Floor(a.num), a.esInt)
		case "round":
			a := pop()
			pushNum(math.Floor(a.num+0.5), a.esInt)
		case "truncate":
			a := pop()
			pushNum(math.Trunc(a.num), a.esInt)
		case "cvi":
			pushNum(math.Trunc(pop().num), true)
		case "cvr":
			push(pop().num)
		case "sqrt":
			push(math.Sqrt(math.Max(pop().num, 0)))
		case "sin":
			push(math.Sin(pop().num * math.Pi / 180))
		case "cos":
			push(math.Cos(pop().num * math.Pi / 180))
		case "atan":
			den, num := pop().num, pop().num
			ang := math.Atan2(num, den) * 180 / math.Pi
			if ang < 0 {
				ang += 360
			}
			push(ang)
		case "exp":
			b, a := pop().num, pop().num
			push(math.Pow(a, b))
		case "ln":
			push(math.Log(math.Max(pop().num, 1e-30)))
		case "log":
			push(math.Log10(math.Max(pop().num, 1e-30)))
		case "eq":
			b, a := pop(), pop()
			pushBool(math.Abs(a.num-b.num) < 1e-9)
		case "ne":
			b, a := pop(), pop()
			pushBool(math.Abs(a.num-b.num) >= 1e-9)
		case "gt":
			b, a := pop().num, pop().num
			pushBool(a > b)
		case "ge":
			b, a := pop().num, pop().num
			pushBool(a >= b)
		case "lt":
			b, a := pop().num, pop().num
			pushBool(a < b)
		case "le":
			b, a := pop().num, pop().num
			pushBool(a <= b)
		case "and":
			b, a := pop(), pop()
			if a.esBool || b.esBool {
				pushBool(a.num != 0 && b.num != 0)
			} else {
				push(float64(int64(a.num) & int64(b.num)))
			}
		case "or":
			b, a := pop(), pop()
			if a.esBool || b.esBool {
				pushBool(a.num != 0 || b.num != 0)
			} else {
				push(float64(int64(a.num) | int64(b.num)))
			}
		case "xor":
			b, a := pop(), pop()
			if a.esBool || b.esBool {
				pushBool((a.num != 0) != (b.num != 0))
			} else {
				push(float64(int64(a.num) ^ int64(b.num)))
			}
		case "not":
			a := pop()
			if a.esBool {
				pushBool(a.num == 0)
			} else {
				push(float64(^int64(a.num)))
			}
		case "bitshift":
			rawShift, v := pop().num, int64(pop().num)
			sh, ok := psSmallInteger(rawShift)
			if !ok {
				push(0)
				continue
			}
			switch {
			case sh >= 0 && sh < 64:
				push(float64(v << sh))
			case sh < 0 && sh > -64:
				push(float64(uint64(v) >> -sh)) //nolint:gosec // G115: desplazamiento lógico de PostScript
			default:
				push(0)
			}
		case "if":
			proc, cond := pop(), pop()
			if cond.num != 0 && proc.bloque != nil {
				pila = ejecutarPS(proc.bloque, pila, pasos)
			}
		case "ifelse":
			falso, cierto, cond := pop(), pop(), pop()
			if cond.num != 0 && cierto.bloque != nil {
				pila = ejecutarPS(cierto.bloque, pila, pasos)
			} else if cond.num == 0 && falso.bloque != nil {
				pila = ejecutarPS(falso.bloque, pila, pasos)
			}
		case "pop":
			_ = pop()
		case "exch":
			if len(pila) >= 2 {
				n := len(pila)
				pila[n-1], pila[n-2] = pila[n-2], pila[n-1]
			}
		case "dup":
			if len(pila) >= 1 && len(pila) < 1024 {
				pila = append(pila, pila[len(pila)-1])
			}
		case "copy":
			n, ok := psSmallInteger(pop().num)
			if ok && n > 0 && n <= len(pila) && len(pila)+n <= 1024 {
				pila = append(pila, pila[len(pila)-n:]...)
			}
		case "index":
			n, ok := psSmallInteger(pop().num)
			if ok && n >= 0 && n < len(pila) && len(pila) < 1024 {
				pila = append(pila, pila[len(pila)-1-n])
			}
		case "roll":
			rawJ, rawN := pop().num, pop().num
			n, ok := psSmallInteger(rawN)
			if ok && n > 0 && n <= len(pila) && !math.IsNaN(rawJ) && !math.IsInf(rawJ, 0) {
				// Reduce before conversion and subtraction: k-MinInt can overflow.
				rotation := math.Mod(rawJ, float64(n))
				j, ok := psSmallInteger(rotation)
				if !ok {
					continue
				}
				ini := len(pila) - n
				viejo := append([]valorPS(nil), pila[ini:]...)
				for k := 0; k < n; k++ {
					pila[ini+k] = viejo[((k-j)%n+n)%n]
				}
			}
		}
	}
	return pila
}

// muestra lee la muestra número i respetando /BitsPerSample, que puede no ser
// múltiplo de 8 (1, 2, 4, 12 y 24 son legales).
func (f *funcionPDF) muestra(i int) uint64 {
	bitIni := i * f.bps
	var v uint64
	for b := 0; b < f.bps; b++ {
		idx := (bitIni + b) / 8
		if idx >= len(f.muestras) {
			return v << uint(f.bps-b)
		}
		bit := (f.muestras[idx] >> uint(7-(bitIni+b)%8)) & 1
		v = v<<1 | uint64(bit)
	}
	return v
}

func normalizar(x, a, b float64) float64 {
	if math.Abs(b-a) < 1e-12 {
		return 0
	}
	return (x - a) / (b - a)
}

// --- Sombreados --------------------------------------------------------------

// sombrear ejecuta `sh`: pinta el sombreado sobre TODO el área de recorte
// vigente. Como el recorte ya es un <g clip-path>, basta con un rectángulo
// enorme dentro de él.
func (e *ejecucion) sombrear(nombre pdfName) {
	if e.ocgOculto > 0 {
		return
	}
	sh := e.l.d.resolver(e.recursoDe("Shading", nombre))

	// Una MALLA no es un servidor de pintura: son triángulos. Se dibujan aquí
	// mismo y el recorte vigente —que ya es un <g clip-path>— los acota, que es
	// exactamente lo que `sh` quiere decir.
	if tris, ok := e.l.mallaDeSombreado(sh); ok {
		if e.l.r != nil {
			e.l.r.dibujarMalla(tris, e.estado.ctm, e.estado.alfaRelleno, e.estado.recorte)
		}
		e.cerrarTexto()
		// Sin SVG que leer no se escribe: una malla grande son megas de cadena.
		if !e.l.soloRaster {
			e.l.dibujarMalla(tris, e.estado.ctm, &e.l.sb)
		}
		return
	}

	if e.l.r != nil {
		if g := e.l.degradadoDe(sh, e.estado.ctm, false); g != nil {
			e.l.r.rellenarAreaCon(e.estado.recorte, g.conAlfa(e.estado.alfaRelleno))
		} else if medio := e.l.colorMedioDeSombreado(sh); medio != "" {
			e.l.r.rellenarArea(e.estado.recorte, colorRaster(medio, e.estado.alfaRelleno))
		}
	}

	id, ok := e.l.gradiente(sh, e.estado.ctm)
	if !ok {
		return
	}
	// El rectángulo va en coordenadas del SVG ya transformadas (identidad), no
	// en las del usuario: así cubre el recorte entero sea cual sea la CTM.
	e.l.escribir(`<rect x="-100000" y="-100000" width="200000" height="200000" fill="url(#` + id + `)"`)
	if e.estado.alfaRelleno < 1 {
		e.l.escribir(` fill-opacity="` + num(e.estado.alfaRelleno) + `"`)
	}
	e.l.escribir("/>\n")
}

// patronPDF describe un patrón activo (mosaico tipo 1 o sombreado tipo 2) en el
// estado gráfico. En SVG, `patternUnits="userSpaceOnUse"` y `gradientUnits` se
// evalúan en el espacio local del elemento que los referencia (DESPUÉS de su
// `transform`), así que la matriz de servidor de pintura depende de `elemM` y se
// cachea por matriz de elemento para no duplicar `<defs>`.
type patronPDF struct {
	tipo      int
	paintType int
	mp        matriz
	st        *pdfStream
	sh        pdfObj
	bbox      [4]float64
	ancho     float64
	alto      float64
	colorBase string
	aprox     string
	deg       *degradadoRaster
	malla     []trianguloMalla
	ids       map[matriz]string
}

// idPara devuelve el id del `<pattern>` o `<linearGradient>` ajustado al
// espacio local `elemM` del elemento SVG que lo usa (`mp = tSVG · elemM`).
func (p *patronPDF) idPara(l *lienzo, elemM matriz) string {
	if p == nil || l.soloRaster {
		return ""
	}
	if id, ok := p.ids[elemM]; ok {
		return id
	}
	tSVG := p.mp
	if inv, ok := elemM.inversa(); ok {
		tSVG = p.mp.por(inv)
	}
	var id string
	var ok bool
	switch p.tipo {
	case 1:
		id, ok = l.mosaicoPatron(p, tSVG)
	case 2:
		if len(p.malla) > 0 {
			id, ok = l.mallaComoPatron(p.malla, tSVG)
		} else {
			id, ok = l.gradiente(p.sh, tSVG)
		}
	}
	if !ok {
		return ""
	}
	if p.ids == nil {
		p.ids = map[matriz]string{}
	}
	p.ids[elemM] = id
	return id
}

// aplicarPatron resuelve `scn /P1` con espacio /Pattern: un sombreado (tipo 2) o
// un mosaico (tipo 1).
func (e *ejecucion) aplicarPatron(nombre pdfName, trazo bool, colorBase string) {
	obj := e.l.d.resolver(e.recursoDe("Pattern", nombre))
	var dict pdfDict
	var st *pdfStream
	switch v := obj.(type) {
	case pdfDict:
		dict = v
	case *pdfStream:
		dict, st = v.Dict, v
	default:
		return
	}

	m := identidad
	if arr, ok := e.l.d.resolver(dict["Matrix"]).(pdfArray); ok && len(arr) >= 6 {
		for i := 0; i < 6; i++ {
			m[i] = comoReal(e.l.d.resolver(arr[i]))
		}
	}
	// La matriz del patrón se aplica sobre el espacio inicial del contexto padre,
	// NO sobre la CTM vigente: un patrón no se mueve con lo que se pinta (§8.7.2).
	mp := m.por(e.pila[0].ctm)
	tipo, _ := comoInt(e.l.d.resolver(dict["PatternType"]))

	var pat *patronPDF
	switch tipo {
	case 1:
		pat = e.l.construirPatronMosaico(st, mp, colorBase)
	case 2:
		pat = e.l.construirPatronSombreado(dict["Shading"], mp)
	}
	if pat == nil {
		return
	}
	if trazo {
		e.estado.patTrazo = pat
	} else {
		e.estado.patRelleno = pat
	}
}

func (l *lienzo) construirPatronMosaico(st *pdfStream, mp matriz, colorBase string) *patronPDF {
	if st == nil || l.prof > maxProfundidadXObject {
		return nil
	}
	caja, tiene := l.rectangulo(st.Dict["BBox"])
	if !tiene {
		return nil
	}
	paso := func(clave pdfName, alt float64) float64 {
		if v, ok := st.Dict[clave]; ok {
			if x := math.Abs(comoReal(l.d.resolver(v))); x > 1e-6 {
				return x
			}
		}
		return alt
	}
	ancho := paso("XStep", caja[2]-caja[0])
	alto := paso("YStep", caja[3]-caja[1])
	if ancho <= 0 || alto <= 0 || ancho > 1e5 || alto > 1e5 {
		return nil
	}
	paintType, ok := comoInt(l.d.resolver(st.Dict["PaintType"]))
	if !ok {
		paintType = 1
	}
	return &patronPDF{
		tipo:      1,
		paintType: paintType,
		mp:        mp,
		st:        st,
		bbox:      caja,
		ancho:     ancho,
		alto:      alto,
		colorBase: colorBase,
	}
}

func (l *lienzo) construirPatronSombreado(rawSh pdfObj, mp matriz) *patronPDF {
	sh := l.d.resolver(rawSh)
	if tris, hay := l.mallaDeSombreado(sh); hay {
		return &patronPDF{tipo: 2, mp: mp, sh: sh, malla: tris}
	}
	if !l.sombreadoGradienteValido(sh) {
		return nil
	}
	return &patronPDF{
		tipo:  2,
		mp:    mp,
		sh:    sh,
		aprox: l.colorMedioDeSombreado(sh),
		deg:   l.degradadoDe(sh, mp, true),
	}
}

func (l *lienzo) sombreadoGradienteValido(sh pdfObj) bool {
	dict := dictDeSombreado(sh)
	if dict == nil {
		return false
	}
	tipo, _ := comoInt(l.d.resolver(dict["ShadingType"]))
	coords := l.reales(dict["Coords"])
	if tipo == 2 {
		return len(coords) >= 4
	}
	if tipo == 3 {
		return len(coords) >= 6
	}
	return l.funcion(dict["Function"], 0) != nil
}

// colorMedioDeSombreado evalúa la función del sombreado en el centro de su
// dominio. Es la misma degradación que `gradiente` aplica a los tipos que SVG no
// sabe expresar.
func (l *lienzo) colorMedioDeSombreado(sh pdfObj) string {
	var dict pdfDict
	switch v := sh.(type) {
	case pdfDict:
		dict = v
	case *pdfStream:
		dict = v.Dict
	default:
		return ""
	}
	tipo, _ := comoEntero(l.d.resolver(dict["ShadingType"]))
	fn := l.funcion(dict["Function"], 0)
	if fn == nil {
		return ""
	}
	if (tipo == 2 || tipo == 3) && len(fn.dominio) > 2 {
		return ""
	}
	dom := l.reales(dict["Domain"])
	if len(dom) < 2 {
		dom = []float64{0, 1}
	}
	return l.espacio(dict["ColorSpace"], 0).css(fn.evaluar((dom[0] + dom[1]) / 2))
}

// mosaicoPatron traduce un patrón de tipo 1 a <pattern>: se renderiza la celda
// una vez y el navegador la repite. Respeta PaintType 2 (color subyacente),
// recorte a /BBox cuando el paso supera la caja y solape periódico cuando /BBox
// desborda XStep/YStep.
func (l *lienzo) mosaicoPatron(p *patronPDF, m matriz) (string, bool) {
	if p == nil || p.st == nil || l.prof > maxProfundidadXObject {
		return "", false
	}
	contenido, err := l.d.datosDeFlujo(p.st)
	if err != nil {
		return "", false
	}
	sub := &lienzo{
		d:           l.d,
		opts:        l.opts,
		fuentes:     l.fuentes,
		caraCSS:     l.caraCSS,
		ocgApagados: l.ocgApagados,
		prof:        l.prof + 1,
		seq:         l.seq,
		prefijoIDs:  l.prefijoIDs,
	}
	est := estadoInicial(identidad)
	ignorarColor := p.paintType == 2
	if ignorarColor {
		est.relleno = p.colorBase
		est.trazo = p.colorBase
	}
	recursos, _ := l.d.resolver(p.st.Dict["Resources"]).(pdfDict)
	sub.ejecutarModo(contenido, recursos, est, ignorarColor)
	l.seq = sub.seq
	l.defsEscribir(sub.defs.String())

	id := l.id("mos")
	caja, ancho, alto := p.bbox, p.ancho, p.alto
	wBBox, hBBox := caja[2]-caja[0], caja[3]-caja[1]
	var b strings.Builder
	b.WriteString(`<pattern id="` + id + `" patternUnits="userSpaceOnUse" `)
	b.WriteString(`x="` + num(caja[0]) + `" y="` + num(caja[1]) + `" `)
	b.WriteString(`width="` + num(ancho) + `" height="` + num(alto) + `" `)
	b.WriteString(`patternTransform="` + m.svg() + `">`)
	escribirCeldasMosaicoSVG(&b, sub.sb.String(), caja, ancho, alto, wBBox, hBBox)
	b.WriteString("</pattern>")
	l.defsEscribir(b.String())
	return id, true
}

func escribirCeldasMosaicoSVG(
	b *strings.Builder, celda string, caja [4]float64, ancho, alto, wBBox, hBBox float64,
) {
	recortarBBox := ancho > wBBox+1e-6 || alto > hBBox+1e-6
	solapa := wBBox > ancho+1e-6 || hBBox > alto+1e-6
	escribirUna := func(dx, dy float64) {
		if recortarBBox && wBBox > 0 && hBBox > 0 {
			b.WriteString(`<svg x="` + num(dx) + `" y="` + num(dy) +
				`" width="` + num(wBBox) + `" height="` + num(hBBox) + `" overflow="hidden">`)
			b.WriteString(`<g transform="translate(` + num(-caja[0]) + " " + num(-caja[1]) + `)">`)
			b.WriteString(celda)
			b.WriteString("</g></svg>")
			return
		}
		b.WriteString(`<g transform="translate(` + num(dx-caja[0]) + " " + num(dy-caja[1]) + `)">`)
		b.WriteString(celda)
		b.WriteString("</g>")
	}
	if !solapa {
		escribirUna(0, 0)
		return
	}
	nx := min(max(int(math.Ceil(wBBox/ancho))-1, 0), 4)
	ny := min(max(int(math.Ceil(hBBox/alto))-1, 0), 4)
	for jy := -ny; jy <= 0; jy++ {
		for jx := -nx; jx <= 0; jx++ {
			escribirUna(float64(jx)*ancho, float64(jy)*alto)
		}
	}
}

// gradiente traduce un sombreado a <linearGradient> o <radialGradient>. Los
// tipos de malla (4-7) no tienen equivalente en SVG y se resuelven con su color
// medio, que es mejor que un hueco.
func (l *lienzo) gradiente(sh pdfObj, m matriz) (string, bool) {
	var dict pdfDict
	switch v := sh.(type) {
	case pdfDict:
		dict = v
	case *pdfStream:
		dict = v.Dict
	default:
		return "", false
	}

	tipo, _ := comoEntero(l.d.resolver(dict["ShadingType"]))
	ec := l.espacio(dict["ColorSpace"], 0)
	fn := l.funcion(dict["Function"], 0)
	coords := l.reales(dict["Coords"])
	dom := l.reales(dict["Domain"])
	if len(dom) < 2 {
		dom = []float64{0, 1}
	}
	// /Extend no se lee: SVG solo tiene `spreadMethod`, que no distingue los dos
	// extremos, y `pad` es lo que hace un visor de PDF con y sin extensión —el
	// color de la última parada sigue hasta el borde del área de recorte—.

	paradas := l.paradas(fn, ec, dom)
	id := l.id("grad")
	var b strings.Builder

	switch tipo {
	case 2:
		if len(coords) < 4 {
			return "", false
		}
		b.WriteString(`<linearGradient id="` + id + `" gradientUnits="userSpaceOnUse" `)
		b.WriteString(`x1="` + num(coords[0]) + `" y1="` + num(coords[1]) + `" `)
		b.WriteString(`x2="` + num(coords[2]) + `" y2="` + num(coords[3]) + `" `)
		b.WriteString(`gradientTransform="` + m.svg() + `" `)
		b.WriteString(`spreadMethod="pad">`)
		b.WriteString(paradas)
		b.WriteString("</linearGradient>")
	case 3:
		if len(coords) < 6 {
			return "", false
		}
		// SVG solo tiene el círculo exterior y un foco dentro; el interior de PDF
		// se traduce a `fr`, que los navegadores actuales sí respetan.
		b.WriteString(`<radialGradient id="` + id + `" gradientUnits="userSpaceOnUse" `)
		b.WriteString(`fx="` + num(coords[0]) + `" fy="` + num(coords[1]) + `" fr="` + num(coords[2]) + `" `)
		b.WriteString(`cx="` + num(coords[3]) + `" cy="` + num(coords[4]) + `" r="` + num(coords[5]) + `" `)
		b.WriteString(`gradientTransform="` + m.svg() + `" `)
		b.WriteString(`spreadMethod="pad">`)
		b.WriteString(paradas)
		b.WriteString("</radialGradient>")
	default:
		// Un tipo de sombreado que no se reconoce. Las mallas (4-7) NO llegan
		// aquí: las atiende `mallaDeSombreado` antes, en pdfmesh.go.
		medio := ec.css(fn.evaluar((dom[0] + dom[1]) / 2))
		b.WriteString(`<linearGradient id="` + id + `"><stop offset="0" stop-color="` + medio +
			`"/><stop offset="1" stop-color="` + medio + `"/></linearGradient>`)
	}
	l.defsEscribir(b.String())
	return id, true
}

// paradasDeGradiente es cuántas veces se muestrea la función. 32 puntos bastan
// para que un degradado no se vea a bandas y no inflan el SVG.
const paradasDeGradiente = 32

func (l *lienzo) paradas(fn *funcionPDF, ec *espacioColor, dom []float64) string {
	var b strings.Builder
	anterior := ""
	for i := 0; i <= paradasDeGradiente; i++ {
		t := float64(i) / paradasDeGradiente
		css := ec.css(fn.evaluar(dom[0] + t*(dom[1]-dom[0])))
		// Paradas idénticas seguidas no aportan nada; se salta la del medio.
		if css == anterior && i != paradasDeGradiente {
			continue
		}
		anterior = css
		b.WriteString(`<stop offset="` + strconv.FormatFloat(t, 'f', 4, 64) +
			`" stop-color="` + css + `"/>`)
	}
	return b.String()
}
