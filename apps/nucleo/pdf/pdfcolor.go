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
	_ "embed"
	"math"
	"slices"
	"strconv"
	"strings"
)

// --- Espacios de color -------------------------------------------------------

type espacioColor struct {
	clase  string // Gray | RGB | CMYK | Cal | ICC | Indexed | Sep | Lab | Pattern
	n      int    // número de componentes de entrada
	base   *espacioColor
	tabla  []byte // paleta de Indexed, ya en componentes del espacio base
	maxIdx int
	fn     *funcionPDF // transformación de tinta de Separation/DeviceN
	cal    *calibrado  // CalGray y CalRGB (`pdfcolorcal.go`)
	icc    *perfilICC  // ICCBased con un perfil que se entiende (`pdficc.go`)
	rango  [4]float64  // /Range de un Lab: entre qué valores van a* y b*
	tintas []string    // nombres de un Separation o un DeviceN

	// pasada, si no es nil, es que se pinta en tintas y no para la pantalla, y planchas, a
	// cuáles va cada componente (`pdftintas.go`).
	pasada   *pasadaDeTintas
	planchas []int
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
	if ec.pasada != nil {
		return ec.pasada.gris.css([]float64{0})
	}
	return "#000000"
}

func (ec *espacioColor) componentes() int {
	if ec == nil {
		return 1
	}
	return ec.n
}

// css convierte los componentes al color CSS del espacio, o a lo que se pinta en la tanda de
// tintas.
func (ec *espacioColor) css(c []float64) string {
	if ec != nil && ec.pasada != nil {
		return ec.pasada.css(ec, c)
	}
	return ec.cssDePantalla(c)
}

func (ec *espacioColor) cssDePantalla(c []float64) string {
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
	case "Cal":
		return ec.cal.css(c)
	case "ICC":
		return ec.icc.css(c)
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

// rgb es el color de los componentes en bytes de sRGB. Es lo que piden las
// imágenes, píxel a píxel: los espacios de dispositivo y un perfil ICC se
// calculan sin pasar por la cadena CSS, que en una foto era la mayor parte del
// coste. Da los mismos bytes que css, que también sale de byteDe.
func (ec *espacioColor) rgb(c []float64) (byte, byte, byte) {
	if ec != nil && ec.pasada != nil {
		return ec.pasada.rgb(ec, c)
	}
	return ec.rgbDePantalla(c)
}

func (ec *espacioColor) rgbDePantalla(c []float64) (byte, byte, byte) {
	clase := "Gray"
	if ec != nil {
		clase = ec.clase
	}
	switch clase {
	case "ICC":
		r, g, b := ec.icc.srgb(c)
		return byteDe(r), byteDe(g), byteDe(b)
	case "RGB":
		return byteDe(valorEn(c, 0)), byteDe(valorEn(c, 1)), byteDe(valorEn(c, 2))
	case "CMYK":
		r, g, b := rgbDeCMYK(valorEn(c, 0), valorEn(c, 1), valorEn(c, 2), valorEn(c, 3))
		return byteDe(r), byteDe(g), byteDe(b)
	case "Gray":
		v := byteDe(valorEn(c, 0))
		return v, v, v
	}
	return desdeCSS(ec.cssDePantalla(c))
}

// rgbComoCSS son los bytes del color que da css, sin escribir la cadena: lo que
// piden los degradados en cada muestra, y los de tipo 1 en cada píxel. A
// diferencia de rgb, que es para las muestras de una imagen, un perfil ICC
// trunca antes cada componente a 8 bits, como css.
func (ec *espacioColor) rgbComoCSS(c []float64) (byte, byte, byte) {
	if ec == nil || ec.pasada != nil {
		return ec.rgb(c)
	}
	switch ec.clase {
	case "RGB", "CMYK", "Gray":
		return ec.rgb(c)
	case "ICC":
		r, g, b := ec.icc.srgbTruncado(c)
		return byteDe(r), byteDe(g), byteDe(b)
	case "Sep":
		if ec.fn != nil {
			return ec.base.rgbComoCSS(ec.fn.evaluarVarias(c))
		}
	}
	return desdeCSS(ec.css(c))
}

func (ec *espacioColor) cssIndexado(i int) string {
	comp := ec.deLaPaleta(i)
	if comp == nil {
		return "#000000"
	}
	return ec.base.css(comp)
}

// deLaPaleta son los componentes del color i en el espacio de base, o nil si la tabla no llega.
func (ec *espacioColor) deLaPaleta(i int) []float64 {
	base := ec.base
	nb := base.componentes()
	if i < 0 {
		i = 0
	}
	if i > ec.maxIdx {
		i = ec.maxIdx
	}
	off := i * nb
	if off+nb > len(ec.tabla) {
		return nil
	}
	comp := make([]float64, nb)
	for j := range nb {
		comp[j] = float64(ec.tabla[off+j]) / 255
	}
	if base.clase == "Lab" {
		// En Lab la tabla NO es 0-1: L va de 0 a 100 y a/b por su /Range.
		g := &base.rango
		comp[0] *= 100
		comp[1] = g[0] + comp[1]*(g[1]-g[0])
		comp[2] = g[2] + comp[2]*(g[3]-g[2])
	}
	return comp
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

// cssCMYK pasa un color CMYK de dispositivo a sRGB con rgbDeCMYK.
func cssCMYK(c, m, y, k float64) string {
	return cssRGB(rgbDeCMYK(c, m, y, k))
}

// cmykSRGB es la conversión de CMYK de dispositivo a sRGB de PDFium, el motor
// de Foxit, en una rejilla de 9×9×9×9 tintas (0, 1/8, …, 1): tres bytes por
// muestra, con el índice ((c·9 + m)·9 + y)·9 + k. Se midió desde fuera,
// pintando con pypdfium2 un PDF con un recuadro de cada muestra y leyendo su
// color. Imita la de Acrobat con el perfil SWOP: el cian lleno es
// (0, 174, 239) y no el (0, 255, 255) de neón de la fórmula llana del
// §10.4.2.3, y la curva no es recta (el 75 % de cian ya deja el rojo en 1).
//
//go:embed datos/cmyk-srgb.bin
var cmykSRGB []byte

const ladoCMYK = 9

// rgbDeCMYK convierte CMYK de dispositivo a sRGB interpolando en cmykSRGB entre
// las dieciséis muestras de la celda en que cae el color, componente a
// componente. Entre muestras se separa de PDFium en un nivel o dos casi siempre
// (el 94 % de una rejilla de 17⁴ colores) y en doce como mucho. Antes se
// interpolaba entre las dieciséis esquinas del hipercubo, medidas sobre Poppler:
// las esquinas coincidían, pero un 50 % de cian salía (128, 214, 247) en vez del
// (107, 207, 246) de PDFium y Acrobat, y de media cada color se iba doce niveles.
func rgbDeCMYK(c, m, y, k float64) (r, g, b float64) {
	return interpolarRejilla4(cmykSRGB, ladoCMYK, c, m, y, k)
}

// interpolarRejilla4 interpola en una rejilla de lado⁴ colores sRGB, tres bytes
// por muestra con el índice ((c·lado + m)·lado + y)·lado + k, entre las
// dieciséis muestras de la celda en que cae el color.
func interpolarRejilla4(tabla []byte, lado int, c, m, y, k float64) (r, g, b float64) {
	var celda [4]int
	var f [4]float64
	for i, v := range [4]float64{c, m, y, k} {
		if math.IsNaN(v) {
			v = 0
		}
		p := acotar01(v) * float64(lado-1)
		n := min(int(p), lado-2)
		celda[i], f[i] = n, p-float64(n)
	}
	// Las dieciséis muestras de la celda son ocho parejas que solo difieren en
	// el negro, contiguas en la tabla. Se pliega a la mitad por cada tinta: el
	// negro al leer cada pareja, y luego el amarillo, el magenta y el cian.
	o := 3 * (((celda[0]*lado+celda[1])*lado+celda[2])*lado + celda[3])
	dc, dm, dy := 3*lado*lado*lado, 3*lado*lado, 3*lado
	fy, fm, fc := f[2], f[1], f[0]
	pareja := func(o int) rgbReal { return parejaDeNegro(tabla, o, f[3]) }
	v := mezclaRGB(
		mezclaRGB(
			mezclaRGB(pareja(o), pareja(o+dy), fy),
			mezclaRGB(pareja(o+dm), pareja(o+dm+dy), fy), fm),
		mezclaRGB(
			mezclaRGB(pareja(o+dc), pareja(o+dc+dy), fy),
			mezclaRGB(pareja(o+dc+dm), pareja(o+dc+dm+dy), fy), fm), fc)
	return v.r / 255, v.g / 255, v.b / 255
}

// rgbReal es un color sRGB de 0 a 255 sin redondear.
type rgbReal struct{ r, g, b float64 }

// mezclaRGB da el color en la fracción t del camino entre a y b, componente a
// componente.
func mezclaRGB(a, b rgbReal, t float64) rgbReal {
	return rgbReal{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// parejaDeNegro mezcla en la fracción t la muestra de tabla que empieza en o
// con la siguiente, que es la misma con un paso más de negro.
func parejaDeNegro(tabla []byte, o int, t float64) rgbReal {
	q := tabla[o : o+6 : o+6]
	return mezclaRGB(rgbReal{float64(q[0]), float64(q[1]), float64(q[2])},
		rgbReal{float64(q[3]), float64(q[4]), float64(q[5])}, t)
}

// cssLab pinta un color de un espacio /Lab. PDFium no mira ni su /WhitePoint ni su
// /Range: lo lee siempre con el mismo blanco, casi el D65 de sRGB, y sin adaptarlo.
// Leído con D50 y Bradford, los colores vivos se iban hasta 101 niveles de 255 (medido
// con 648 colores de nueve espacios); así se quedan en 3.
func cssLab(l, a, b float64) string {
	x := relativoDesdeLab(l, a, b)
	m := &aLinealDeLab
	return cssRGB(
		codificarSRGB(m[0]*x[0]+m[1]*x[1]+m[2]*x[2]),
		codificarSRGB(m[3]*x[0]+m[4]*x[1]+m[5]*x[2]),
		codificarSRGB(m[6]*x[0]+m[7]*x[1]+m[8]*x[2]),
	)
}

// aLinealDeLab lleva a sRGB lineal un XYZ relativo al blanco con el que PDFium lee los
// espacios /Lab.
var aLinealDeLab = aLinealSRGB([]float64{0.9505, 1, 1.089}, []float64{0.957, 0, 0, 0, 1, 0, 0, 0, 1.0889})

// xyzDesdeLab pasa de CIE L*a*b* a XYZ, los dos con el blanco D50 que fijan los
// perfiles ICC.
func xyzDesdeLab(l, a, b float64) [3]float64 {
	x := relativoDesdeLab(l, a, b)
	return [3]float64{blancoD50[0] * x[0], blancoD50[1] * x[1], blancoD50[2] * x[2]}
}

// relativoDesdeLab pasa de CIE L*a*b* a un XYZ en el que el blanco es (1, 1, 1).
func relativoDesdeLab(l, a, b float64) [3]float64 {
	fy := (l + 16) / 116
	fx := fy + a/500
	fz := fy - b/200
	g := func(t float64) float64 {
		if t > 6.0/29 {
			return t * t * t
		}
		return 3 * (6.0 / 29) * (6.0 / 29) * (t - 4.0/29)
	}
	return [3]float64{g(fx), g(fy), g(fz)}
}

// srgbDesdeXYZD50 pasa un XYZ con blanco D50 a sRGB, cada componente en [0, 1]:
// la matriz ya lleva la adaptación de Bradford de D50 a D65.
func srgbDesdeXYZD50(x, y, z float64) (r, g, b float64) {
	lr := 3.1338561*x - 1.6168667*y - 0.4906146*z
	lg := -0.9787684*x + 1.9161415*y + 0.0334540*z
	lb := 0.0719453*x - 0.2289914*y + 1.4052427*z
	return codificarSRGB(lr), codificarSRGB(lg), codificarSRGB(lb)
}

// byteDe pasa un componente de [0, 1] a un byte, redondeando la mitad hacia
// arriba. Es int(math.Round(x)) sin math.Round, que fuera de arm64 no es una
// instrucción sino una función, y esto va en cada píxel de una mezcla: para x
// entre 0 y 255 la parte entera y lo que le sobra son exactos, y lo que no es
// un número sigue dando int(NaN), como antes.
//
// La conversión explícita a float64 no sobra: la especificación de Go deja
// fusionar `v*255 - n` en una sola instrucción, y en arm64 el compilador emite
// FNMSUBD, que resta sobre el producto exacto y no sobre el ya redondeado. Con
// v = 2.5/255 el producto redondeado es 2.5 (math.Round da 3), pero el exacto
// queda una pizca por debajo y salía 2. Visto en rojo en los runners arm64 del
// CI (21-12-2026); en amd64 no se fusiona y pasaba.
func byteDe(v float64) byte {
	x := float64(acotar01(v) * 255)
	n := int(x)
	if x-float64(n) >= 0.5 {
		n++
	}
	return byte(n & 0xFF)
}

func hex2(v byte) string {
	const d = "0123456789abcdef"
	return string([]byte{d[v>>4], d[v&0x0f]})
}

// espacioPorNombre resuelve el operando de `cs`/`CS`: o es uno de los nombres de
// dispositivo, o es la clave de un recurso /ColorSpace. Un nombre de dispositivo
// pasa por espacioPorDefecto; dentro de otro espacio (`recursos` nil) no.
func (l *lienzo) espacioPorNombre(nombre pdfName, recursos pdfDict) *espacioColor {
	switch nombre {
	case "DeviceGray", "G", "CalGray":
		return l.espacioPorDefecto(nombre, espacioGris, recursos)
	case "DeviceRGB", "RGB", "CalRGB":
		return l.espacioPorDefecto(nombre, espacioRGB, recursos)
	case "DeviceCMYK", "CMYK":
		return l.espacioPorDefecto(nombre, espacioCMYK, recursos)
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

// espacioDeCS resuelve el operando de `cs`/`CS` y dice si PDFium lo acepta. No
// lo acepta si el nombre no es de dispositivo ni está en el /ColorSpace de los
// recursos, ni si lo que nombra es inválido (espacioInvalido), y entonces el
// operador no cambia nada: medido, `0 1 0 rg /CSX cs 0.2 0.5 0.9 scn` pinta
// (51, 128, 230), porque el espacio sigue siendo RGB. Aquí se leía como gris.
func (l *lienzo) espacioDeCS(nombre pdfName, recursos pdfDict) (*espacioColor, bool) {
	switch nombre {
	case "DeviceGray", "G", "CalGray", "DeviceRGB", "RGB", "CalRGB", "DeviceCMYK", "CMYK", "Pattern":
		return l.enTintas(l.espacioPorNombre(nombre, recursos)), true
	}
	if recursos != nil {
		if cat, ok := l.d.resolver(recursos["ColorSpace"]).(pdfDict); ok {
			if v, ok := cat[nombre]; ok && !l.espacioInvalido(v, 0) {
				return l.espacio(v, 0), true
			}
		}
	}
	return nil, false
}

// espacioInvalido dice si PDFium rechaza el espacio: un /ICCBased sin flujo, o
// con un /N que no es 1, 3 ni 4 aunque traiga /Alternate, un /Lab sin un
// /WhitePoint válido, o un Indexed, Separation o DeviceN que se apoya en uno así. Medido en PDFium: `cs` con uno
// de ellos no hace nada, un sombreado no se pinta y una imagen tampoco. Aquí
// se leían como RGB (o como su /Alternate), y una página que perdió su perfil
// ICC salía en color donde PDFium la deja en gris. espacio() no cambia: un
// grupo de transparencia con un /CS así se pinta igual en PDFium.
func (l *lienzo) espacioInvalido(o pdfObj, prof int) bool {
	v, ok := l.d.resolver(o).(pdfArray)
	if !ok || len(v) == 0 || prof > 8 {
		return false
	}
	familia, _ := l.d.resolver(v[0]).(pdfName)
	switch familia {
	case "ICCBased":
		if len(v) < 2 {
			return true
		}
		st, ok := l.d.resolver(v[1]).(*pdfStream)
		if !ok {
			return true
		}
		n, _ := comoEntero(l.d.resolver(st.Dict["N"]))
		return componentesICC(n) == 0
	case "Lab":
		if len(v) < 2 {
			return true
		}
		dict, _ := l.d.resolver(v[1]).(pdfDict)
		_, valido := l.blancoDeEspacio(dict)
		return !valido
	case "Indexed", "I":
		return len(v) >= 2 && l.espacioInvalido(v[1], prof+1)
	case "Separation", "DeviceN":
		return len(v) >= 3 && l.espacioInvalido(v[2], prof+1)
	}
	return false
}

// claveDePorDefecto es la entrada de /ColorSpace que sustituye a un espacio de
// dispositivo (§8.6.5.6), o "" si el nombre no es de dispositivo.
func claveDePorDefecto(nombre pdfName) pdfName {
	switch nombre {
	case "DeviceGray", "G":
		return "DefaultGray"
	case "DeviceRGB", "RGB":
		return "DefaultRGB"
	case "DeviceCMYK", "CMYK":
		return "DefaultCMYK"
	}
	return ""
}

// espacioPorDefecto aplica /DefaultGray, /DefaultRGB o /DefaultCMYK de los
// recursos al espacio de dispositivo que se nombra. Un PDF/A los usa para
// calibrar lo que se pintó en DeviceCMYK con el perfil de imprenta, y PDFium los
// respeta en `cs` y en las imágenes, no en `k`, `rg` ni `g`, ni dentro de otro
// espacio (la base de un Indexed, la alternativa de un Separation), ni en un
// sombreado: medido, 25 % de negro con un FOGRA27 por /DefaultCMYK sale
// (208, 209, 210) por `cs` y (199, 200, 202) por `k`. Vale cualquiera con los mismos
// componentes, hasta un Indexed, que PDFium también aplica; un Pattern no, que
// en PDFium no pinta nada y aquí deja el de dispositivo.
func (l *lienzo) espacioPorDefecto(nombre pdfName, disp *espacioColor, recursos pdfDict) *espacioColor {
	clave := claveDePorDefecto(nombre)
	if clave == "" || recursos == nil {
		return disp
	}
	cat, ok := l.d.resolver(recursos["ColorSpace"]).(pdfDict)
	if !ok {
		return disp
	}
	v, ok := cat[clave]
	if !ok {
		return disp
	}
	ec := l.espacio(v, 0)
	if ec == nil || ec.n != disp.n || ec.clase == "Pattern" {
		return disp
	}
	return ec
}

// espacio interpreta la definición de un espacio de color, que puede ser un
// nombre o un array con su familia en la primera posición. El de fuera va listo para
// pintar en tintas, si es lo que se hace; los que lleva dentro, no.
func (l *lienzo) espacio(o pdfObj, prof int) *espacioColor {
	ec := l.leerEspacio(o, prof)
	if prof == 0 {
		return l.enTintas(ec)
	}
	return ec
}

// las once que existen no se simplifican, se enumeran.
//
//nolint:gocognit,gocyclo // Un espacio de color de PDF es una familia por rama (§8.6):
func (l *lienzo) leerEspacio(o pdfObj, prof int) *espacioColor {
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
			if len(v) >= 2 {
				if st, ok := l.d.resolver(v[1]).(*pdfStream); ok {
					return l.espacioICC(st, prof)
				}
			}
			return espacioRGB
		case "CalRGB", "CalGray":
			return l.espacioCalibrado(v, familia == "CalGray")
		case "Lab":
			return l.espacioLab(v)
		case "Indexed", "I":
			return l.espacioIndexado(v, prof)
		case "Separation":
			ec := &espacioColor{clase: "Sep", n: 1, base: espacioGris}
			if len(v) >= 2 {
				if n, ok := l.d.resolver(v[1]).(pdfName); ok {
					ec.tintas = []string{string(n)}
				}
			}
			if len(v) >= 3 {
				ec.base = l.espacio(v[2], prof+1)
			}
			if len(v) >= 4 {
				ec.fn = l.funcion(v[3], 0)
			}
			return ec
		case "DeviceN":
			ec := &espacioColor{clase: "Sep", n: 1, base: espacioGris}
			// Un [/DeviceN] sin nombres de tinta es inválido, pero hay que
			// aceptarlo sin leer fuera del array: se queda en una tinta.
			if len(v) >= 2 {
				if nombres, ok := l.d.resolver(v[1]).(pdfArray); ok && len(nombres) > 0 {
					ec.n = len(nombres)
					ec.tintas = l.nombresDeTintas(nombres)
				}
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

// colorTrasCS es el color que queda tras `cs`/`CS`. §8.6.8 dice que el del
// espacio nuevo vuelve a su inicial, negro; PDFium deja el que había hasta el
// siguiente `sc`/`scn`, y lo pintado entre medias sale con él (medido:
// `0 1 0 rg /DeviceGray cs` y un `f` pintan verde, también con Indexed,
// Separation, Lab o un ICC, y lo mismo el texto). Un espacio de patrón no pinta
// nada hasta que `scn` nombra el patrón, y tras un patrón se vuelve al inicial.
// El patrón activo se quita siempre: lo vuelve a poner `scn`.
func colorTrasCS(ec *espacioColor, color string, patron *patronPDF) string {
	if ec.clase == "Pattern" || patron != nil {
		return ec.inicial()
	}
	return color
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
	// Con menos componentes de los que pide el espacio, PDFium no cambia el
	// color (medido con `0.5 scn` en RGB: sigue el verde de antes). Aquí se
	// completaban con ceros y salía granate.
	if len(ops) < ec.componentes() {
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
		base = e.l.enTintas(espacioGris)
	}
	nComp := base.componentes()
	if len(ops) < nComp {
		return base.inicial()
	}
	comps := make([]float64, nComp)
	inicio := len(ops) - nComp
	for i := range nComp {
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
	leidas   []float64 // las primeras muestras, ya leídas: ver leerMuestras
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
		// §7.10.2 admite 1, 2, 4, 8, 12, 16, 24 y 32; fuera de 1..32 la
		// escala de la muestra deja de tener sentido (0 divide entre cero).
		if f.bps < 1 || f.bps > 32 || len(f.tamano) == 0 {
			return nil
		}
		f.codifica = l.reales(dict["Encode"])
		f.decodif = l.reales(dict["Decode"])
		f.nSalida = len(f.rango) / 2
		f.leidas = leerMuestras(f)
	case 4:
		if st != nil {
			if datos, err := l.d.datosDeFlujo(st); err == nil {
				f.psTokens = tokenizarPS(datos)
			}
		}
		// Un operador que no está en la tabla 42 hace inválida la función
		// entera, como en el resto de lectores: no se pinta lo que depende de
		// ella en vez de inventar un color con lo que quede en la pila.
		if !operadoresPSValidos(f.psTokens) {
			return nil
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
		// §7.10.3: y = C0 + x^N·(C1 − C0), con x recortada al dominio pero sin
		// llevarla a [0 1]. Un cosido puede codificar cada tramo en [0 1] dentro
		// de subfunciones de /Domain [0 161] (issue7339_reduced.pdf): al
		// normalizar, cada tramo se quedaba en su C0 y el degradado, en franjas.
		t := math.Pow(x, f.exp)
		if math.IsNaN(t) || math.IsInf(t, 0) {
			t = 0
		}
		n := len(f.c0)
		if len(f.c1) < n {
			n = len(f.c1)
		}
		out := make([]float64, n)
		for i := range n {
			out[i] = f.c0[i] + t*(f.c1[i]-f.c0[i])
		}
		return out
	case 3:
		return f.evaluarCosida(x, d0, d1)
	case 0:
		return f.evaluarMuestreada([]float64{x})
	case 4:
		if f.psTokens != nil {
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
		return f.evaluarMuestreada(entradas)
	case 4:
		if f.psTokens != nil {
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

// maxEntradasInterpoladas es cuántas entradas de una función muestreada se
// interpolan de verdad: son 2^n muestras por evaluación. Un DeviceN admite 32
// tintas; las que pasan de este número toman la muestra más cercana.
const maxEntradasInterpoladas = 8

// evaluarMuestreada lee la tabla de una función de tipo 0 (§7.10.2) con
// interpolación multilineal: para m entradas mezcla las 2^m muestras que rodean
// el punto. Un DeviceN de tres tintas es una tabla de tres entradas, y quedarse
// en dos dejaba la tercera siempre en su primera muestra.
//
// Un dominio de ancho cero (`/Domain [0 0]`, típico de una tinta /None) lleva
// esa entrada al principio de su /Encode sin dividir entre cero.
func (f *funcionPDF) evaluarMuestreada(entradas []float64) []float64 {
	m := len(f.tamano)
	if m == 0 || f.nSalida == 0 {
		return []float64{0}
	}
	// Los índices van en int64: en 32 bits un producto de /Size desborda int.
	var (
		base     int64
		paso     int64 = 1
		pasos    [maxEntradasInterpoladas]int64
		fraccion [maxEntradasInterpoladas]float64
		activas  int
	)
	for k := range m {
		tam := f.tamano[k]
		if tam < 1 {
			return make([]float64, f.nSalida)
		}
		i0, fr := f.posicionMuestra(k, entradas)
		switch {
		case fr == 0 || i0 >= tam-1:
		case activas < maxEntradasInterpoladas:
			pasos[activas], fraccion[activas] = paso, fr
			activas++
		case fr >= 0.5:
			i0++
		}
		base += int64(i0) * paso
		// Una tabla que no cabe en memoria no puede venir en el fichero: se
		// para antes de que el índice desborde.
		if paso > (1<<40)/int64(tam) {
			return make([]float64, f.nSalida)
		}
		paso *= int64(tam)
	}

	maxVal := float64(uint64(1)<<uint(f.bps) - 1)
	out := make([]float64, f.nSalida)
	for esquina := range 1 << activas {
		peso, idx := 1.0, base
		for a := range activas {
			if esquina&(1<<a) != 0 {
				peso *= fraccion[a]
				idx += pasos[a]
			} else {
				peso *= 1 - fraccion[a]
			}
		}
		if peso != 0 {
			f.sumarMuestras(out, idx*int64(f.nSalida), peso, maxVal)
		}
	}
	for j := range out {
		// /Decode, si está, reescala; si no, se usa /Range.
		lo, hi := 0.0, 1.0
		switch {
		case 2*j+1 < len(f.decodif):
			lo, hi = f.decodif[2*j], f.decodif[2*j+1]
		case 2*j+1 < len(f.rango):
			lo, hi = f.rango[2*j], f.rango[2*j+1]
		}
		out[j] = lo + out[j]*(hi-lo)
	}
	return out
}

// sumarMuestras suma a out, con el peso dado, las muestras de una esquina: las
// nSalida que empiezan en ini, de las leídas de antemano si están todas ahí.
func (f *funcionPDF) sumarMuestras(out []float64, ini int64, peso, maxVal float64) {
	if ini >= 0 && ini <= int64(len(f.leidas)-f.nSalida) {
		for j, v := range f.leidas[ini : ini+int64(f.nSalida)] {
			out[j] += peso * v / maxVal
		}
		return
	}
	for j := range f.nSalida {
		out[j] += peso * float64(f.muestra(ini+int64(j))) / maxVal
	}
}

// posicionMuestra lleva la entrada k de su /Domain a su /Encode y devuelve la
// muestra de debajo y cuánto se aleja de ella hacia la siguiente. Una entrada
// que no llega se toma en el principio de su dominio, y una posición que no es
// un número, en la primera muestra: int(NaN) da otro índice en cada máquina, y
// en amd64 uno negativo que muestra no puede leer.
func (f *funcionPDF) posicionMuestra(k int, entradas []float64) (int, float64) {
	tam := f.tamano[k]
	d0, d1 := 0.0, 1.0
	if 2*k+1 < len(f.dominio) {
		d0, d1 = f.dominio[2*k], f.dominio[2*k+1]
	}
	x := d0
	if k < len(entradas) {
		x = max(min(d0, d1), min(max(d0, d1), entradas[k]))
	}
	e0, e1 := 0.0, float64(tam-1)
	if 2*k+1 < len(f.codifica) {
		e0, e1 = f.codifica[2*k], f.codifica[2*k+1]
	}
	pos := e0 + normalizar(x, d0, d1)*(e1-e0)
	pos = max(0, min(float64(tam-1), pos))
	if math.IsNaN(pos) {
		pos = 0
	}
	i0 := int(math.Floor(pos))
	return i0, pos - float64(i0)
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

// operadoresPS son los de la tabla 42 de PDF (§7.10.5): lo único que puede
// aparecer en una función de tipo 4 además de números y bloques `{}`.
var operadoresPS = map[string]bool{
	"abs": true, "add": true, "atan": true, "ceiling": true, "cos": true,
	"cvi": true, "cvr": true, "div": true, "exp": true, "floor": true,
	"idiv": true, "ln": true, "log": true, "mod": true, "mul": true,
	"neg": true, "round": true, "sin": true, "sqrt": true, "sub": true,
	"truncate": true, "and": true, "bitshift": true, "eq": true,
	"false": true, "ge": true, "gt": true, "le": true, "lt": true,
	"ne": true, "not": true, "or": true, "true": true, "xor": true,
	"if": true, "ifelse": true, "copy": true, "dup": true, "exch": true,
	"index": true, "pop": true, "roll": true,
}

// operadoresPSValidos dice si todos los operadores de la función, también los
// de sus bloques, están en la tabla 42.
func operadoresPSValidos(tokens []tokenPS) bool {
	for _, tk := range tokens {
		switch {
		case tk.esNum:
		case tk.bloque != nil:
			if !operadoresPSValidos(tk.bloque) {
				return false
			}
		case !operadoresPS[tk.op]:
			return false
		}
	}
	return true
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
			if sub == nil {
				// `{}` es un bloque vacío, no la ausencia de bloque: la
				// función identidad y `{} if` lo usan.
				sub = []tokenPS{}
			}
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
	// La pila empieza en un array de tamaño fijo, que se queda en la del
	// propio Go: un sombreado de tipo 1 evalúa la función en cada píxel, y
	// reservarla cada vez era casi tanto como interpretarla. Solo se va al
	// montón si el programa apila más de 32 valores.
	var enPila [32]valorPS
	pila := enPila[:0]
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

// rotarPS gira s j posiciones hacia arriba, como `roll` (el elemento k pasa a
// k+j, módulo len(s); j negativo gira hacia abajo), en el sitio y con tres
// inversiones: copiarlos a un slice nuevo era una reserva por cada `roll`, y
// un sombreado evalúa la función en cada píxel.
func rotarPS(s []valorPS, j int) {
	n := len(s)
	if n == 0 {
		return
	}
	j = (j%n + n) % n
	slices.Reverse(s)
	slices.Reverse(s[:j])
	slices.Reverse(s[j:])
}

// enteroPS trunca un operando de `idiv` o `mod` a entero; falso si no es un
// número finito que quepa en uno.
func enteroPS(v float64) (int64, bool) {
	if !(math.Abs(v) < 1<<62) { // también NaN
		return 0, false
	}
	return int64(v), true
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
		case "idiv", "mod":
			// La norma los pide enteros, pero `4 mul floor` da un real, y PDFium
			// (y con él Foxit) y pdf.js truncan en vez de fallar: el tablero de
			// function_based_shading.pdf de pdf.js salía negro, como en Poppler.
			b, a := pop(), pop()
			ia, oka := enteroPS(a.num)
			ib, okb := enteroPS(b.num)
			if !oka || !okb || ib == 0 {
				return nil
			}
			if tk.op == "idiv" {
				pushNum(float64(ia/ib), true)
			} else {
				pushNum(float64(ia%ib), true)
			}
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
				rotarPS(pila[len(pila)-n:], j)
			}
		}
	}
	return pila
}

// maxMuestrasLeidas es cuántas muestras de una función de tipo 0 se leen de
// antemano: 128 KiB, y caben las tablas de un sombreado o de una tinta.
const maxMuestrasLeidas = 1 << 14

// leerMuestras lee de antemano las primeras muestras enteras de la tabla de f,
// hasta maxMuestrasLeidas: un sombreado evalúa la función en cada píxel, y
// leerlas cada vez con muestra era la mitad de pintarlo. Las que no están aquí
// se siguen leyendo con muestra, que es quien da todas.
func leerMuestras(f *funcionPDF) []float64 {
	n := min(int64(len(f.muestras))*8/int64(f.bps), maxMuestrasLeidas)
	leidas := make([]float64, n)
	for i := range leidas {
		leidas[i] = float64(f.muestra(int64(i)))
	}
	return leidas
}

// muestra lee la muestra número i respetando /BitsPerSample, que puede no ser
// múltiplo de 8 (1, 2, 4, 12 y 24 son legales).
func (f *funcionPDF) muestra(i int64) uint64 {
	// En bytes enteros (8, 16, 24 y 32 bits) se leen de una vez: bit a bit,
	// la función de un sombreado de tipo 1 era una quinta parte de pintarlo.
	if f.bps%8 == 0 {
		n := int64(f.bps / 8)
		if ini := i * n; ini >= 0 && ini <= int64(len(f.muestras))-n {
			var v uint64
			for _, b := range f.muestras[ini : ini+n] {
				v = v<<8 | uint64(b)
			}
			return v
		}
	}
	bitIni := i * int64(f.bps)
	var v uint64
	for b := range f.bps {
		bit64 := bitIni + int64(b)
		idx := bit64 / 8
		if idx >= int64(len(f.muestras)) {
			return v << uint(f.bps-b)
		}
		bit := (f.muestras[idx] >> uint(7-bit64%8)) & 1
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
	crudo := e.recursoDe("Shading", nombre)
	sh := e.l.d.resolver(crudo)
	var dictSh pdfDict
	switch v := sh.(type) {
	case *pdfStream:
		dictSh = v.Dict
	case pdfDict:
		dictSh = v
	}
	if e.l.espacioInvalido(dictSh["ColorSpace"], 0) {
		return // PDFium no pinta un sombreado en un espacio inválido
	}

	// Una MALLA no es un servidor de pintura: son triángulos. Se dibujan aquí
	// mismo y el recorte vigente —que ya es un <g clip-path>— los acota, que es
	// exactamente lo que `sh` quiere decir.
	if tris, ok := e.l.mallaDeSombreado(sh); ok {
		if e.l.r != nil {
			e.conMezcla(e.dejaVerSombreado(dictSh), func() { e.l.r.dibujarMalla(tris, e.estado.ctm, e.estado.alfaRelleno, e.estado.recorte) })
		}
		e.cerrarTexto()
		// Sin SVG que leer no se escribe: una malla grande son megas de cadena.
		if !e.l.soloRaster {
			e.l.pedirMapa()
		}
		return
	}

	if e.l.r != nil {
		e.conMezcla(e.dejaVerSombreado(dictSh), func() {
			if g := e.l.degradadoDeRecurso(crudo, sh, e.estado.ctm); g != nil {
				e.l.r.rellenarAreaCon(e.estado.recorte, g.conAlfa(e.estado.alfaRelleno))
			} else if medio := e.l.colorMedioDeSombreado(sh); medio != "" {
				e.l.r.rellenarArea(e.estado.recorte, colorRaster(medio, e.estado.alfaRelleno))
			}
		})
	}

	// En PNG el <linearGradient> no lo lee nadie (`defsEscribir` y `escribir`
	// lo tiran), y montarlo volvía a leer y evaluar la función en cada `sh`.
	if e.l.soloRaster {
		return
	}
	id, ok := e.l.gradiente(sh, e.estado.ctm)
	if !ok {
		return
	}
	// El rectángulo va en coordenadas del SVG ya transformadas (identidad), no
	// en las del usuario: así cubre el recorte entero sea cual sea la CTM.
	alfa := ""
	if e.estado.alfaRelleno < 1 {
		alfa = ` fill-opacity="` + num(e.estado.alfaRelleno) + `"`
	}
	e.l.conModo(e.estado.mezcla, func() {
		e.l.escribir(`<rect x="-100000" y="-100000" width="200000" height="200000" fill="url(#` + id + `)"` + alfa + "/>\n")
	})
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
	ec        *espacioColor // en qué color pinta; solo al separar tintas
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
	if p.tipo == 2 && len(p.malla) == 0 {
		id, ok = l.gradiente(p.sh, tSVG)
	} else {
		// Un mosaico o una malla. El <pattern> de SVG deja ver las juntas de las celdas
		// en unos navegadores y las corre en otros.
		l.pedirMapa()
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
		for i := range 6 {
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
	if e.l.tintas != nil {
		pat.ec = e.espacioDePatron(pat, trazo)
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
	// `spreadMethod` no distingue los dos extremos: `pad` es /Extend [true true]. Con otra
	// cosa, con caja o fondo propios, o con dos círculos que no van uno dentro de otro, la
	// página va pintada.
	if ext, _ := l.d.resolver(dict["Extend"]).(pdfArray); len(ext) != 2 || l.d.resolver(ext[0]) != true || l.d.resolver(ext[1]) != true ||
		dict["BBox"] != nil || dict["Background"] != nil ||
		l.degradadoDe(sh, identidad, false) == nil || // no se pinta, o de un color
		tipo == 3 && len(coords) >= 6 && math.Hypot(coords[3]-coords[0], coords[4]-coords[1])+coords[2] >= coords[5] {
		l.pedirMapa()
	}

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
		l.pedirMapa()
		medio := ec.css(fn.evaluar((dom[0] + dom[1]) / 2))
		b.WriteString(`<linearGradient id="` + id + `"><stop offset="0" stop-color="` + medio +
			`"/><stop offset="1" stop-color="` + medio + `"/></linearGradient>`)
	}
	l.defsEscribir(b.String())
	return id, true
}

// paradasDeGradiente es cuántas veces se muestrea la función. Con 32 bastaba para un
// degradado de un color a otro, pero no para uno a franjas (issue14165.pdf de pdf.js).
const paradasDeGradiente = 256

// paradas son las del degradado en SVG: las muestras de la función menos las que ya da el
// navegador al interpolar entre las que quedan.
func (l *lienzo) paradas(fn *funcionPDF, ec *espacioColor, dom []float64) string {
	var css [paradasDeGradiente + 1]string
	var rgb [paradasDeGradiente + 1][3]float64
	for i := range css {
		css[i] = ec.css(fn.evaluar(dom[0] + float64(i)/paradasDeGradiente*(dom[1]-dom[0])))
		r, g, b := desdeCSS(css[i])
		rgb[i] = [3]float64{float64(r), float64(g), float64(b)}
	}
	// recto dice si entre dos muestras se va en línea recta, con un nivel de margen.
	recto := func(a, b int) bool {
		for i := a + 1; i < b; i++ {
			t := float64(i-a) / float64(b-a)
			for c := range 3 {
				if math.Abs(rgb[a][c]+t*(rgb[b][c]-rgb[a][c])-rgb[i][c]) > 1.01 {
					return false
				}
			}
		}
		return true
	}
	var b strings.Builder
	for i := 0; ; {
		b.WriteString(`<stop offset="` + numDecimales(float64(i)/paradasDeGradiente, 6) + `" stop-color="` + css[i] + `"/>`)
		if i == paradasDeGradiente {
			return b.String()
		}
		k := i + 1
		for k < paradasDeGradiente && recto(i, k+1) {
			k++
		}
		i = k
	}
}
