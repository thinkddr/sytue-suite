// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"math"
	"math/rand/v2"
	"strconv"
	"testing"
)

// Los perfiles de los PDF de verdad (FOGRA, SWOP, Adobe RGB…) no se pueden
// versionar con sus licencias, así que estas pruebas arman los suyos: pocos
// bytes, con lo justo para que cada camino del intérprete tenga algo que leer.

type etiquetaDePrueba struct {
	sig   string
	datos []byte
}

// perfilDePrueba arma un perfil ICC: la cabecera, la tabla de etiquetas y los
// datos de cada una alineados a cuatro bytes a partir de `desde` (o justo
// después de la tabla, si es antes).
func perfilDePrueba(espacio, pcs string, desde int, etiquetas ...etiquetaDePrueba) []byte {
	b := make([]byte, 128, 4096)
	b[8], b[9] = 2, 0x10
	copy(b[12:], "mntr")
	copy(b[16:], espacio)
	copy(b[20:], pcs)
	copy(b[36:], "acsp")
	copy(b[68:], xyzDePrueba(0.9642, 1, 0.8249)[8:])
	b = binary.BigEndian.AppendUint32(b, uint32(len(etiquetas)))
	off := max(desde, 132+12*len(etiquetas))
	var datos []byte
	for _, e := range etiquetas {
		b = append(b, e.sig...)
		b = binary.BigEndian.AppendUint32(b, uint32(off+len(datos)))
		b = binary.BigEndian.AppendUint32(b, uint32(len(e.datos)))
		datos = append(datos, e.datos...)
		for len(datos)%4 != 0 {
			datos = append(datos, 0)
		}
	}
	b = append(b, make([]byte, off-len(b))...)
	b = append(b, datos...)
	binary.BigEndian.PutUint32(b, uint32(len(b)))
	return b
}

func s15DePrueba(v float64) []byte {
	return binary.BigEndian.AppendUint32(nil, uint32(int32(math.Round(v*65536))))
}

func xyzDePrueba(x, y, z float64) []byte {
	b := append([]byte("XYZ "), 0, 0, 0, 0)
	for _, v := range [3]float64{x, y, z} {
		b = append(b, s15DePrueba(v)...)
	}
	return b
}

// gammaDePrueba es una curva `curv` de una sola potencia.
func gammaDePrueba(g float64) []byte {
	b := append([]byte("curv"), 0, 0, 0, 0, 0, 0, 0, 1)
	return binary.BigEndian.AppendUint16(b, uint16(math.Round(g*256)))
}

// curvaIdentidadICC es una curva `curv` vacía: la identidad.
var curvaIdentidadICC = append([]byte("curv"), make([]byte, 8)...)

// tablaDePrueba es una curva `curv` muestreada.
func tablaDePrueba(f func(float64) float64, n int) []byte {
	b := binary.BigEndian.AppendUint32(append([]byte("curv"), 0, 0, 0, 0), uint32(n))
	for i := range n {
		b = binary.BigEndian.AppendUint16(b, uint16(math.Round(f(float64(i)/float64(n-1))*65535)))
	}
	return b
}

// rgbDePrueba es un perfil RGB de matriz y curvas con los primarios de sRGB
// (ya adaptados a D50) y la curva dada en los tres canales.
func rgbDePrueba(curva []byte) []byte {
	return perfilDePrueba("RGB ", "XYZ ", 0,
		etiquetaDePrueba{"rXYZ", xyzDePrueba(0.4361, 0.2225, 0.0139)},
		etiquetaDePrueba{"gXYZ", xyzDePrueba(0.3851, 0.7169, 0.0971)},
		etiquetaDePrueba{"bXYZ", xyzDePrueba(0.1431, 0.0606, 0.7141)},
		etiquetaDePrueba{"rTRC", curva}, etiquetaDePrueba{"gTRC", curva}, etiquetaDePrueba{"bTRC", curva})
}

// labDePruebaCMYK da el Lab de cada esquina del perfil CMYK de prueba: cada
// tinta oscurece, el negro casi del todo y sin color, y el magenta tira al rojo.
func labDePruebaCMYK(c, m, y, k float64) (l, a, b float64) {
	l = 100 * (1 - 0.3*c) * (1 - 0.3*m) * (1 - 0.1*y) * (1 - 0.8*k)
	return l, (60*m - 30*c) * (1 - k), (70*y - 40*c) * (1 - k)
}

// cmykDePrueba es un perfil CMYK → Lab con una tabla lut16 (`mft2`) de dos
// puntos por tinta. Su negro, con las cuatro tintas, tiene L* 8,8.
func cmykDePrueba() []byte {
	t := append([]byte("mft2"), 0, 0, 0, 0, 4, 3, 2, 0)
	for i := range 9 {
		v := 0.0
		if i%4 == 0 {
			v = 1
		}
		t = append(t, s15DePrueba(v)...)
	}
	t = binary.BigEndian.AppendUint16(t, 2)
	t = binary.BigEndian.AppendUint16(t, 2)
	identidad := func(n int) {
		for range n {
			t = binary.BigEndian.AppendUint16(t, 0)
			t = binary.BigEndian.AppendUint16(t, 0xFFFF)
		}
	}
	identidad(4)
	for i := range 16 {
		l, a, b := labDePruebaCMYK(float64(i>>3&1), float64(i>>2&1), float64(i>>1&1), float64(i&1))
		t = binary.BigEndian.AppendUint16(t, uint16(math.Round(l*0xFF00/100)))
		t = binary.BigEndian.AppendUint16(t, uint16(math.Round((a+128)*256)))
		t = binary.BigEndian.AppendUint16(t, uint16(math.Round((b+128)*256)))
	}
	identidad(3)
	return perfilDePrueba("CMYK", "Lab ", 0, etiquetaDePrueba{"A2B0", t})
}

// pintarICC pinta un recuadro con `componentes sc` en [/ICCBased perfil] y devuelve
// el píxel del centro.
func pintarICC(t *testing.T, perfil []byte, n int, componentes string) color.RGBA {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, "/C0 cs "+componentes+" sc 0 0 100 100 re f",
		"/Resources << /ColorSpace << /C0 [/ICCBased 5 0 R] >> >>",
		"<< /N "+strconv.Itoa(n)+" /Length "+strconv.Itoa(len(perfil))+" >>\nstream\n"+string(perfil)+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img.RGBAAt(50, 50)
}

// grisSRGB es el gris sRGB de una luminancia lineal y.
func grisSRGB(y float64) uint8 {
	v := 12.92 * y
	if y > 0.0031308 {
		v = 1.055*math.Pow(y, 1/2.4) - 0.055
	}
	return uint8(math.Round(255 * min(max(v, 0), 1)))
}

// Un RGB con curva de gamma 1,8 —la de Apple RGB— no es sRGB: su gris medio es
// más claro. PDFium pasa el color por el perfil; leído como DeviceRGB, salía el
// 128 de siempre.
func TestICCMatrizYCurvasRGB(t *testing.T) {
	perfil := rgbDePrueba(gammaDePrueba(1.8))
	g := grisSRGB(math.Pow(0.5, 1.8))
	if p := pintarICC(t, perfil, 3, "0.5 0.5 0.5"); !cercaRGBA(p, color.RGBA{g, g, g, 255}) {
		t.Errorf("gris medio en gamma 1,8: %v, se esperaba %d", p, g)
	}
	if p := pintarICC(t, perfil, 3, "1 0 0"); !cercaRGBA(p, color.RGBA{255, 0, 0, 255}) {
		t.Errorf("rojo puro: %v", p)
	}
}

// Los colorantes de un perfil real, guardados en s15Fixed16, no suman D50 justo, y
// su blanco se queda un pelo por debajo de 255. PDFium redondea lo que sale del
// perfil y lo da en 255; truncándolo, el fondo de los campos de texto de pdf.js
// (annotation-tx.pdf) salía (255, 255, 254).
func TestICCBlancoCortoSaleBlanco(t *testing.T) {
	perfil := perfilDePrueba("RGB ", "XYZ ", 0,
		etiquetaDePrueba{"rXYZ", xyzDePrueba(0.4361, 0.2225, 0.0139)},
		etiquetaDePrueba{"gXYZ", xyzDePrueba(0.3851, 0.7169, 0.0971)},
		etiquetaDePrueba{"bXYZ", xyzDePrueba(0.1431, 0.0606, 0.7138)},
		etiquetaDePrueba{"rTRC", curvaIdentidadICC},
		etiquetaDePrueba{"gTRC", curvaIdentidadICC},
		etiquetaDePrueba{"bTRC", curvaIdentidadICC})
	if p := pintarICC(t, perfil, 3, "1 1 1"); p != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("blanco: %v", p)
	}
}

// PDFium trunca el color del relleno a 8 bits antes de pasarlo por el perfil:
// 0,25 entra como 63/255. Con una curva que se hunde justo en 0,25 —como la de la
// copia del sRGB de HP con los 0x0D cambiados por 0x0A— el hundimiento no se ve.
func TestICCRellenoEntraEnOchoBits(t *testing.T) {
	curva := tablaDePrueba(func(v float64) float64 {
		if math.Abs(v-0.25) < 0.0015 {
			return v / 2
		}
		return v
	}, 1024)
	g := grisSRGB(63.0 / 255)
	if p := pintarICC(t, rgbDePrueba(curva), 3, "0.25 0.25 0.25"); !cercaRGBA(p, color.RGBA{g, g, g, 255}) {
		t.Errorf("0,25: %v, se esperaba %d", p, g)
	}
}

// En un gris de perfil, kTRC lleva el valor a luminancia: con una curva de
// ganancia de punto los medios tonos salen más oscuros.
func TestICCGrisConCurva(t *testing.T) {
	perfil := perfilDePrueba("GRAY", "XYZ ", 0, etiquetaDePrueba{"kTRC", tablaDePrueba(func(v float64) float64 {
		return v * v * v
	}, 256)})
	g := grisSRGB(0.125)
	if p := pintarICC(t, perfil, 1, "0.5"); !cercaRGBA(p, color.RGBA{g, g, g, 255}) {
		t.Errorf("gris medio: %v, se esperaba %d", p, g)
	}
}

// Un CMYK de imprenta pasa por su tabla A2B a Lab, y su negro, que en papel es
// un gris muy oscuro, se lleva al negro de la pantalla (compensación del punto
// negro): es lo que hace PDFium. El resto se estira en proporción.
func TestICCCMYKConTablaYNegroCompensado(t *testing.T) {
	perfil := cmykDePrueba()
	yDeL := func(l float64) float64 {
		f := (l + 16) / 116
		return f * f * f
	}
	lNegro, _, _ := labDePruebaCMYK(1, 1, 1, 1)
	yNegro := yDeL(lNegro)
	lMedio, _, _ := labDePruebaCMYK(0, 0, 0, 0.5)
	medio := grisSRGB((yDeL(lMedio) - yNegro) / (1 - yNegro))
	casos := []struct {
		color string
		rgb   color.RGBA
	}{
		{"0 0 0 0", color.RGBA{255, 255, 255, 255}},
		{"1 1 1 1", color.RGBA{0, 0, 0, 255}},
		{"0 0 0 0.5", color.RGBA{medio, medio, medio, 255}},
	}
	for _, c := range casos {
		if p := pintarICC(t, perfil, 4, c.color); !cercaRGBA(p, c.rgb) {
			t.Errorf("%s: %v, se esperaba %v", c.color, p, c.rgb)
		}
	}
	if p := pintarICC(t, perfil, 4, "0 1 0 0"); p.R <= p.B || p.B <= p.G {
		t.Errorf("magenta: %v, se esperaba un rojo púrpura", p)
	}
}

// Entre los puntos de la tabla se interpola por tetraedros, como PDFium: en el
// centro de un cubo cuya única esquina oscura es el negro, la tetraédrica da la
// media del negro y el blanco (L* 50), y la trilineal, la de las ocho esquinas
// (L* 87,5), que es casi blanco.
func TestICCTablaTetraedrica(t *testing.T) {
	t2 := append([]byte("mft2"), 0, 0, 0, 0, 3, 3, 2, 0)
	for i := range 9 {
		v := 0.0
		if i%4 == 0 {
			v = 1
		}
		t2 = append(t2, s15DePrueba(v)...)
	}
	t2 = binary.BigEndian.AppendUint16(t2, 2)
	t2 = binary.BigEndian.AppendUint16(t2, 2)
	for range 3 {
		t2 = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(t2, 0), 0xFFFF)
	}
	for i := range 8 {
		l := uint16(0xFF00)
		if i == 0 {
			l = 0
		}
		t2 = binary.BigEndian.AppendUint16(t2, l)
		t2 = binary.BigEndian.AppendUint16(t2, 0x8000)
		t2 = binary.BigEndian.AppendUint16(t2, 0x8000)
	}
	for range 3 {
		t2 = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(t2, 0), 0xFFFF)
	}
	perfil := perfilDePrueba("RGB ", "Lab ", 0, etiquetaDePrueba{"A2B0", t2})
	f := 66.0 / 116
	g := grisSRGB(f * f * f)
	if p := pintarICC(t, perfil, 3, "0.5 0.5 0.5"); !cercaRGBA(p, color.RGBA{g, g, g, 255}) {
		t.Errorf("centro del cubo: %v, se esperaba L* 50 (%d)", p, g)
	}
}

// Una imagen en el mismo espacio sale del mismo color que un relleno.
func TestICCImagenCMYK(t *testing.T) {
	perfil := cmykDePrueba()
	muestras := bytes.Repeat([]byte{0, 0, 0, 128}, 4)
	d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
		"/Resources << /XObject << /Im0 6 0 R >> >>",
		"<< /N 4 /Length "+strconv.Itoa(len(perfil))+" >>\nstream\n"+string(perfil)+"\nendstream",
		"<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace [/ICCBased 5 0 R] "+
			"/BitsPerComponent 8 /Length 16 >>\nstream\n"+string(muestras)+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p, q := img.RGBAAt(50, 50), pintarICC(t, perfil, 4, "0 0 0 0.50196"); !cercaRGBA(p, q) {
		t.Errorf("imagen: %v, relleno: %v", p, q)
	}
}

// El sRGB de HP —3144 bytes con su descripción en el byte 400— PDFium lo pinta
// como DeviceRGB sin leerlo, y así salen bien las copias dañadas que circulan.
// Con un byte de más ya es otro perfil y se aplica lo que diga.
func TestICCSRGBDeHPSeLeeComoDispositivo(t *testing.T) {
	hp := perfilDePrueba("RGB ", "XYZ ", 600,
		etiquetaDePrueba{"rXYZ", xyzDePrueba(0.4361, 0.2225, 0.0139)},
		etiquetaDePrueba{"gXYZ", xyzDePrueba(0.3851, 0.7169, 0.0971)},
		etiquetaDePrueba{"bXYZ", xyzDePrueba(0.1431, 0.0606, 0.7141)},
		etiquetaDePrueba{"rTRC", curvaIdentidadICC},
		etiquetaDePrueba{"gTRC", curvaIdentidadICC},
		etiquetaDePrueba{"bTRC", curvaIdentidadICC})
	hp = append(hp, make([]byte, 3144-len(hp))...)
	copy(hp[400:], "sRGB IEC61966-2.1")
	if p := pintarICC(t, hp, 3, "0.5 0.5 0.5"); !cercaRGBA(p, color.RGBA{128, 128, 128, 255}) {
		t.Errorf("sRGB de HP: %v, se esperaba DeviceRGB", p)
	}
	g := grisSRGB(0.5)
	if p := pintarICC(t, append(hp, '\n'), 3, "0.5 0.5 0.5"); !cercaRGBA(p, color.RGBA{g, g, g, 255}) {
		t.Errorf("con un byte de más: %v, se esperaba la curva lineal (%d)", p, g)
	}
}

// En un lutAtoB, lo que sale de la matriz no se recorta: un perfil de rango
// extendido (como e-sRGB) pone los primarios por debajo de cero en los otros
// canales, y recortado en el PCS el rojo se mezclaba con los demás.
func TestICCLutAtoBNoRecortaLaMatriz(t *testing.T) {
	// Cada canal es 2v − 0,5 en luz lineal, llevado a XYZ con los primarios de
	// sRGB y codificado en u1Fixed15.
	const u = 65535.0 / 32768
	prim := [9]float64{0.4361, 0.3851, 0.1431, 0.2225, 0.7169, 0.0606, 0.0139, 0.0971, 0.7141}
	t2 := append([]byte("mAB "), 0, 0, 0, 0, 3, 3, 0, 0)
	identidad := curvaIdentidadICC
	offB, offMat, offM := 32, 32+36, 32+36+48
	for _, o := range []int{offB, offMat, offM, 0, 0} {
		t2 = binary.BigEndian.AppendUint32(t2, uint32(o))
	}
	for range 3 {
		t2 = append(t2, identidad...)
	}
	for _, v := range prim {
		t2 = append(t2, s15DePrueba(2*v/u)...)
	}
	for f := range 3 {
		t2 = append(t2, s15DePrueba(-0.5*(prim[3*f]+prim[3*f+1]+prim[3*f+2])/u)...)
	}
	for range 3 {
		t2 = append(t2, identidad...)
	}
	perfil := perfilDePrueba("RGB ", "XYZ ", 0, etiquetaDePrueba{"A2B0", t2})
	if p := pintarICC(t, perfil, 3, "0.75 0 0"); !cercaRGBA(p, color.RGBA{255, 0, 0, 255}) {
		t.Errorf("rojo de rango extendido: %v, se esperaba (255, 0, 0)", p)
	}
	g := grisSRGB(0.5)
	if p := pintarICC(t, perfil, 3, "0.5 0.5 0.5"); !cercaRGBA(p, color.RGBA{g, g, g, 255}) {
		t.Errorf("gris: %v, se esperaba %d", p, g)
	}
}

// pintarPuntos pinta una página y devuelve el color de cada punto pedido.
func pintarPuntos(t *testing.T, pdf []byte, puntos ...[2]int) []color.RGBA {
	t.Helper()
	d, err := LeerPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]color.RGBA, len(puntos))
	for i, pt := range puntos {
		out[i] = img.RGBAAt(pt[0], pt[1])
	}
	return out
}

// xobjetoFormDePrueba es un XObject de formulario con su diccionario y su contenido.
func xobjetoFormDePrueba(dict, contenido string) string {
	return "<< /Type /XObject /Subtype /Form " + dict + " /Length " + strconv.Itoa(len(contenido)) +
		" >>\nstream\n" + contenido + "\nendstream"
}

// /DefaultCMYK calibra lo que se pinta tras `/DeviceCMYK cs`, no lo que se pinta
// con `k`, ni la base de un Indexed: así lo hace PDFium. Antes no se miraba, y el
// 50 % de negro de un PDF/A salía del color de dispositivo en los tres.
func TestDefaultCMYKEnCsYNoEnK(t *testing.T) {
	perfil := cmykDePrueba()
	p := pintarPuntos(t, pdfConContenido(t,
		"/DeviceCMYK cs 0 0 0 0.5 sc 0 0 33 100 re f "+
			"0 0 0 0.5 k 33 0 33 100 re f /I0 cs 0 sc 66 0 34 100 re f",
		"/Resources << /ColorSpace << /DefaultCMYK [/ICCBased 5 0 R] "+
			"/I0 [/Indexed /DeviceCMYK 0 <00000080>] >> >>",
		"<< /N 4 /Length "+strconv.Itoa(len(perfil))+" >>\nstream\n"+string(perfil)+"\nendstream"),
		[2]int{16, 50}, [2]int{50, 50}, [2]int{83, 50})
	calibrado := pintarICC(t, perfil, 4, "0 0 0 0.5")
	disp := pintarPuntos(t, pdfConContenido(t, "0 0 0 0.5 k 0 0 100 100 re f", ""), [2]int{50, 50})[0]
	if cercaRGBA(calibrado, disp) {
		t.Fatalf("el perfil de prueba no distingue: %v", calibrado)
	}
	if !cercaRGBA(p[0], calibrado) {
		t.Errorf("cs: %v, se esperaba el del perfil %v", p[0], calibrado)
	}
	if !cercaRGBA(p[1], disp) || !cercaRGBA(p[2], disp) {
		t.Errorf("k: %v, Indexed: %v; se esperaba el de dispositivo %v", p[1], p[2], disp)
	}
}

// /DefaultRGB también vale para las imágenes en DeviceRGB, en línea o no, y
// llega a un formulario que no lo declara, como en PDFium.
func TestDefaultRGBEnImagenes(t *testing.T) {
	perfil := rgbDePrueba(gammaDePrueba(1.8))
	gris := string(bytes.Repeat([]byte{128}, 12))
	p := pintarPuntos(t, pdfConContenido(t,
		"/Fm0 Do q 33 0 0 100 33 0 cm /Im0 Do Q "+
			"q 34 0 0 100 66 0 cm BI /W 2 /H 2 /CS /RGB /BPC 8 ID "+gris+" EI Q",
		"/Resources << /ColorSpace << /DefaultRGB [/ICCBased 5 0 R] >> "+
			"/XObject << /Im0 6 0 R /Fm0 7 0 R >> >>",
		"<< /N 3 /Length "+strconv.Itoa(len(perfil))+" >>\nstream\n"+string(perfil)+"\nendstream",
		"<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB "+
			"/BitsPerComponent 8 /Length 12 >>\nstream\n"+gris+"\nendstream",
		xobjetoFormDePrueba("/BBox [0 0 33 100] /Resources << /XObject << /Im0 6 0 R >> >>",
			"q 33 0 0 100 0 0 cm /Im0 Do Q")),
		[2]int{16, 50}, [2]int{50, 50}, [2]int{83, 50})
	g := grisSRGB(math.Pow(128.0/255, 1.8))
	for i, nombre := range []string{"en el formulario", "en la página", "en línea"} {
		if !cercaRGBA(p[i], color.RGBA{g, g, g, 255}) {
			t.Errorf("imagen %s: %v, se esperaba %d", nombre, p[i], g)
		}
	}
}

// Un /DefaultGray indexado convierte las muestras de una imagen en DeviceGray en
// índices, como en PDFium: 0 es el primer color de la tabla y 1, el segundo.
func TestDefaultGrayIndexado(t *testing.T) {
	p := pintarPuntos(t, pdfConContenido(t,
		"q 100 0 0 100 0 0 cm BI /W 2 /H 1 /CS /G /BPC 8 ID \x00\x01 EI Q",
		"/Resources << /ColorSpace << /DefaultGray [/Indexed /DeviceRGB 1 <FF00000000FF>] >> >>"),
		[2]int{25, 50}, [2]int{75, 50})
	if !cercaRGBA(p[0], color.RGBA{255, 0, 0, 255}) || !cercaRGBA(p[1], color.RGBA{0, 0, 255, 255}) {
		t.Errorf("índice 0: %v, índice 1: %v; se esperaba rojo y azul", p[0], p[1])
	}
}

// La imagen de una página sin /Default… se guarda en la caché, y la misma
// imagen dibujada luego por un formulario que sí lo declara no la reutiliza. Aquí
// manda §8.6.5.6, que dice «los recursos en vigor»: PDFium busca el /Default de
// una imagen XObject en los de la página y la dejaría sin calibrar.
func TestDefaultRGBNoSeCuelaPorLaCache(t *testing.T) {
	perfil := rgbDePrueba(gammaDePrueba(1.8))
	gris := string(bytes.Repeat([]byte{128}, 12))
	p := pintarPuntos(t, pdfConContenido(t, "q 50 0 0 100 0 0 cm /Im0 Do Q /Fm0 Do",
		"/Resources << /XObject << /Im0 6 0 R /Fm0 7 0 R >> >>",
		"<< /N 3 /Length "+strconv.Itoa(len(perfil))+" >>\nstream\n"+string(perfil)+"\nendstream",
		"<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB "+
			"/BitsPerComponent 8 /Length 12 >>\nstream\n"+gris+"\nendstream",
		xobjetoFormDePrueba("/BBox [0 0 100 100] /Resources << "+
			"/ColorSpace << /DefaultRGB [/ICCBased 5 0 R] >> /XObject << /Im0 6 0 R >> >>",
			"q 50 0 0 100 50 0 cm /Im0 Do Q")),
		[2]int{25, 50}, [2]int{75, 50})
	g := grisSRGB(math.Pow(128.0/255, 1.8))
	if !cercaRGBA(p[0], color.RGBA{128, 128, 128, 255}) || !cercaRGBA(p[1], color.RGBA{g, g, g, 255}) {
		t.Errorf("página: %v (se esperaba 128); formulario: %v (se esperaba %d)", p[0], p[1], g)
	}
}

// Un perfil que no se entiende deja el espacio como estaba: el de dispositivo
// de /N componentes.
func TestICCIlegibleSeQuedaEnElDeDispositivo(t *testing.T) {
	if p := pintarICC(t, []byte("esto no es un perfil"), 1, "0.5"); !cercaRGBA(p, color.RGBA{128, 128, 128, 255}) {
		t.Errorf("gris: %v", p)
	}
}

// Ningún perfil roto o truncado tumba el intérprete.
func TestICCPerfilesRotosNoRompen(t *testing.T) {
	sanos := [][]byte{
		rgbDePrueba(gammaDePrueba(1.8)),
		rgbDePrueba(tablaDePrueba(math.Sqrt, 64)),
		cmykDePrueba(),
		perfilDePrueba("GRAY", "XYZ ", 0, etiquetaDePrueba{
			"kTRC",
			append(append([]byte("para"), 0, 0, 0, 0, 0, 0, 0, 0), s15DePrueba(2.2)...),
		}),
	}
	azar := rand.New(rand.NewPCG(1, 2))
	for _, sano := range sanos {
		n := componentesDeEspacioICC(string(sano[16:20]))
		if leerPerfilICC(sano, n) == nil {
			t.Fatalf("no se lee el perfil sano de %d componentes", n)
		}
		for corte := 0; corte < len(sano); corte += 7 {
			_ = leerPerfilICC(sano[:corte], n)
		}
		// Un CMYK precalcula su rejilla al leerse, y eso cuesta 20 ms.
		vueltas := 1000
		if n == 4 {
			vueltas = 50
		}
		for range vueltas {
			roto := bytes.Clone(sano)
			for range 1 + azar.IntN(4) {
				roto[128+azar.IntN(len(roto)-128)] = byte(azar.IntN(256))
			}
			if p := leerPerfilICC(roto, n); p != nil {
				_, _, _ = p.srgb([]float64{azar.Float64(), azar.Float64(), azar.Float64(), azar.Float64()})
				_, _, _ = p.srgb([]float64{math.NaN(), -1, 2, math.Inf(1)})
			}
		}
	}
}
