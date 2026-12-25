// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de la salida PNG. Lo que hay que demostrar aquí es UNA cosa y es la
// razón de existir del fichero: que el TEXTO sale pintado. Todo lo demás —el
// papel, las rayas, los recuadros— ya salía en SVG; lo que no salía en un cliente
// sin motor de SVG con texto eran las letras.
//
// Se cuentan píxeles, no cadenas: un PNG no se puede comprobar con `Contains`, y
// describir de memoria lo que uno cree que pintó es como se da por bueno un
// lienzo en blanco.
package pdf

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// pintados cuenta los píxeles que NO son el blanco del papel.
func pintados(t *testing.T, datos []byte) (int, image.Rectangle) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("el PNG no se decodifica: %v", err)
	}
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r < 0xf000 || g < 0xf000 || bl < 0xf000 {
				n++
			}
		}
	}
	return n, b
}

func rasterizar(t *testing.T, datos []byte, opts OpcionesRender) []byte {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	salida, err := d.RenderizarPaginaPNG(0, opts)
	if err != nil {
		t.Fatalf("RenderizarPaginaPNG: %v", err)
	}
	return salida
}

// TestElPNGDeUnaPaginaSiTraeSuTexto es el guardián del encargo: el SVG de esta
// misma página lleva el texto en un `<text>`, que en Fyne no pinta ni un píxel.
func TestElPNGDeUnaPaginaSiTraeSuTexto(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("Hola mundo", "F1", 24)
	conTexto, _ := pintados(t, rasterizar(t, w.Bytes(), OpcionesRender{}))

	vacio := pdfsimple.Nuevo()
	sinTexto, _ := pintados(t, rasterizar(t, vacio.Bytes(), OpcionesRender{}))

	if sinTexto != 0 {
		t.Fatalf("una página vacía pinta %d píxeles y debería pintar 0", sinTexto)
	}
	// Diez letras a 24 pt son varios cientos de píxeles con tinta; el número
	// exacto depende de la cara de reserva, así que se exige el orden de magnitud.
	if conTexto < 200 {
		t.Fatalf("el texto pintó %d píxeles: eso no es una línea de texto", conTexto)
	}
}

// TestElPNGMideLaPaginaEnPixeles comprueba el encuadre: la escala es la única
// forma que tiene el cliente de pedir nitidez, y equivocarla desplaza todo.
func TestElPNGMideLaPaginaEnPixeles(t *testing.T) {
	doc := pdfConContenido(t, "", "") // MediaBox 100×100
	_, b1 := pintados(t, rasterizar(t, doc, OpcionesRender{Escala: 1}))
	_, b2 := pintados(t, rasterizar(t, doc, OpcionesRender{Escala: 2}))
	if b1.Dx() != 100 || b1.Dy() != 100 {
		t.Errorf("a ×1 la página mide %v y debería medir 100×100", b1.Size())
	}
	if b2.Dx() != 200 || b2.Dy() != 200 {
		t.Errorf("a ×2 la página mide %v y debería medir 200×200", b2.Size())
	}
}

// TestElPNGRellenaYRecorta cubre las dos piezas de las que cuelga todo lo demás:
// el relleno de un camino y el recorte que lo acota.
func TestElPNGRellenaYRecorta(t *testing.T) {
	// Un cuadrado de 40×40 en negro: 1600 píxeles exactos a ×1.
	lleno, _ := pintados(t, rasterizar(t,
		pdfConContenido(t, "0 0 0 rg 10 10 40 40 re f", ""), OpcionesRender{}))
	if lleno < 1500 || lleno > 1700 {
		t.Errorf("un cuadrado de 40×40 pintó %d píxeles, se esperaban ~1600", lleno)
	}

	// El mismo cuadrado recortado a la mitad izquierda: la mitad de píxeles.
	medio, _ := pintados(t, rasterizar(t,
		pdfConContenido(t, "0 0 0 rg 10 10 20 40 re W n 10 10 40 40 re f", ""), OpcionesRender{}))
	if medio < 700 || medio > 900 {
		t.Errorf("recortado pintó %d píxeles, se esperaban ~800", medio)
	}
	if medio >= lleno {
		t.Errorf("el recorte no recortó nada: %d contra %d", medio, lleno)
	}
}

// TestElPNGPintaDesdeLaEsquina: una figura que empieza en (0,0) hace que `vector`
// tome un camino rápido que copia la máscara sin mirar su stride. Con una máscara
// que no era contigua, la figura salía cizallada por toda la anchura de la hoja.
func TestElPNGPintaDesdeLaEsquina(t *testing.T) {
	datos := rasterizar(t, pdfConContenido(t, "0 0 0 rg 0 50 50 50 re f", ""), OpcionesRender{})
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	oscuro := func(x, y int) bool { r, _, _, _ := img.At(x, y).RGBA(); return r < 0x8000 }
	if !oscuro(40, 40) {
		t.Error("el interior del cuadrado de la esquina salió en blanco")
	}
	if oscuro(90, 10) || oscuro(10, 90) {
		t.Error("el cuadrado de la esquina pintó fuera de sí mismo")
	}
}

// TestElPNGTrazaLineas: un trazo no es un relleno, y una tabla sin bordes es
// exactamente el aspecto que tiene un rasterizador al que le falta el trazado.
func TestElPNGTrazaLineas(t *testing.T) {
	n, _ := pintados(t, rasterizar(t,
		pdfConContenido(t, "0 0 0 RG 2 w 10 50 m 90 50 l S", ""), OpcionesRender{}))
	// 80 puntos de largo por 2 de grosor = ~160 píxeles.
	if n < 120 || n > 260 {
		t.Errorf("la línea pintó %d píxeles, se esperaban ~160", n)
	}
}

// TestTieneCmapUnicode distingue las dos familias de tablas `cmap`: por carácter
// y por código. Equivocarse deja sin letras un subconjunto que renumera los
// códigos, que es lo que hacía un formulario de CUPS.
func TestTieneCmapUnicode(t *testing.T) {
	if !tieneCmapUnicode(goregular.TTF) {
		t.Error("Go Regular trae (3,1) y no se reconoce")
	}
	// Una tabla sola, «cmap», con una única subtabla (3,0) de símbolos.
	f := make([]byte, 12+16+4+8)
	f[5] = 1 // numTables
	copy(f[12:], "cmap")
	f[12+8+3] = 28 // offset de la tabla
	f[28+3] = 1    // una subtabla
	f[28+4+1] = 3  // plataforma Windows, codificación 0 = símbolos
	if tieneCmapUnicode(f) {
		t.Error("una (3,0) de símbolos no es una tabla por carácter")
	}
	if tieneCmapMacRoman(f) {
		t.Error("una (3,0) de símbolos no es Macintosh Roman")
	}
	// La (1,0) no es Unicode, pero sfnt la consulta por carácter. Es la que
	// deja Word al incrustar un subconjunto de Calibri en un PDF simple.
	f[28+4], f[28+4+1] = 0, 1
	if !tieneCmapMacRoman(f) {
		t.Error("una (1,0) de Macintosh Roman no se reconoce")
	}
}

// TestElPNGNoSeComeLaMemoria: el tope se comprueba ANTES de reservar nada.
func TestElPNGNoSeComeLaMemoria(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", ""))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	// 100×100 puntos a ×16 son 1600×1600: cabe. A ×16 sobre una página enorme, no.
	if _, err := d.RenderizarPaginaPNG(0, OpcionesRender{Escala: 16}); err != nil {
		t.Errorf("una página de 1600×1600 debería caber: %v", err)
	}
	if _, err := nuevoRasterizador(5000, 5000, 4); err == nil {
		t.Error("una página de 20000×20000 debería rechazarse antes de reservar")
	}
}

// Una imagen diminuta ampliada más de ×3 se pinta con sus píxeles, como en
// Poppler: un código QR o de barras guardado a un píxel por módulo no puede
// salir como un degradado. Con /Interpolate true, o ampliada poco, se suaviza.
func TestImagenAmpliadaSeVeNitida(t *testing.T) {
	gris := "/Width 2 /Height 2 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /ASCIIHexDecode"
	img := pintarPaginaRGBA(t,
		"q 40 0 0 40 0 60 cm /A Do Q q 40 0 0 40 50 60 cm /B Do Q "+
			"q 1 0 0 rg 40 0 0 40 0 10 cm /M Do Q q 5 0 0 5 60 10 cm /A Do Q",
		"<< /XObject << /A 5 0 R /B 6 0 R /M 7 0 R >> >>",
		flujoPrueba("/Type /XObject /Subtype /Image "+gris, "00ffff00>"),
		flujoPrueba("/Type /XObject /Subtype /Image /Interpolate true "+gris, "00ffff00>"),
		flujoPrueba("/Type /XObject /Subtype /Image /Width 2 /Height 2 /ImageMask true "+
			"/BitsPerComponent 1 /Filter /ASCIIHexDecode", "4080>"))
	// Sin /Interpolate: a un píxel del borde entre muestras, ya el color de la otra.
	cercaDe(t, img, 18, 10, 0, 0, 0, "imagen ×20, antes del borde")
	cercaDe(t, img, 21, 10, 255, 255, 255, "imagen ×20, después del borde")
	cercaDe(t, img, 18, 60, 255, 0, 0, "máscara ×20, antes del borde")
	cercaDe(t, img, 21, 60, 255, 255, 255, "máscara ×20, después del borde")
	// Con /Interpolate el borde es un degradado.
	if c := img.RGBAAt(71, 10); c.R < 40 || c.R > 215 {
		t.Errorf("con /Interpolate el borde no se suaviza: %v", c)
	}
	// A ×2,5 se suaviza también sin /Interpolate.
	if c := img.RGBAAt(62, 88); c.R < 40 || c.R > 215 {
		t.Errorf("a ×2,5 el borde no se suaviza: %v", c)
	}
}

// Una imagen ampliada con /Interpolate no se sale de sus colores: entre dos
// muestras, un degradado; hasta el centro de las del borde, liso. Es lo que pinta
// PDFium con los 2 × 2 píxeles de xnview-colorspace.pdf (de las pruebas de
// LibreOffice) estirados a toda la página. CatmullRom se pasaba: 220 donde la
// imagen dice 195, y un 4 % de la página a más de 40 niveles de PDFium.
//
// VISTO EN ROJO: sin la rama bilineal de imagen(), la esquina sale a 250.
func TestImagenAmpliadaNoSeSaleDeSusColores(t *testing.T) {
	img := pintarPaginaRGBA(t, "q 100 0 0 100 0 0 cm /A Do Q", "<< /XObject << /A 5 0 R >> >>",
		flujoPrueba("/Type /XObject /Subtype /Image /Interpolate true /Width 2 /Height 2 "+
			"/ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /ASCIIHexDecode", "c30000c3>"))
	for y := range 100 {
		for x := range 100 {
			if c := img.RGBAAt(x, y); c.R > 0xc3+1 {
				t.Fatalf("(%d,%d) = %d, por encima del 195 más claro de la imagen", x, y, c.R)
			}
		}
	}
	cercaDe(t, img, 1, 1, 0xc3, 0xc3, 0xc3, "esquina, liso hasta el centro de la muestra")
	cercaDe(t, img, 24, 24, 0xc3, 0xc3, 0xc3, "centro de la muestra")
	cercaDe(t, img, 50, 25, 0x61, 0x61, 0x61, "entre dos muestras, la media")
}

// Con una CTM que estira distinto en cada eje, el grosor de la línea se deforma
// con ella: la pluma es redonda en el espacio de usuario, no en pantalla
// (§8.5.3.1). Una línea de 20 bajo «1 0 0 0.1 cm» mide 20 píxeles de ancho si
// va en vertical y 2 de alto si va en horizontal; con una sola escala para
// todo (la media geométrica, ~6,3) salían las dos igual de gruesas, y en
// issue6769.pdf de pdf.js una banda en diagonal acababa en puntas rectas en vez
// de horizontales.
func TestTrazoConCTMDeformadaDeformaElGrosor(t *testing.T) {
	medir := func(contenido string, horizontal bool) int {
		t.Helper()
		img, err := png.Decode(bytes.NewReader(rasterizar(t, pdfConContenido(t, contenido, ""), OpcionesRender{})))
		if err != nil {
			t.Fatalf("el PNG no se decodifica: %v", err)
		}
		n := 0
		for i := 0; i < 100; i++ {
			x, y := i, 50 // de lado a lado por la fila del medio
			if horizontal {
				x, y = 50, i // de arriba abajo por la columna del medio
			}
			if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
				n++
			}
		}
		return n
	}
	if n := medir("0 0 0 RG 1 0 0 0.1 0 0 cm 20 w 50 100 m 50 900 l S", false); n < 19 || n > 21 {
		t.Errorf("la línea vertical mide %d píxeles de ancho; quería 20", n)
	}
	if n := medir("0 0 0 RG 1 0 0 0.1 0 0 cm 20 w 10 500 m 90 500 l S", true); n < 1 || n > 3 {
		t.Errorf("la línea horizontal mide %d píxeles de alto; quería 2", n)
	}
}

// Un contorno que ya ha vuelto a donde empezó cuando se cierra tiene la esquina del final como
// las demás: el punto repetido no la deja sin unir.
func TestElTrazoQueVuelveAlPrincipioTieneSusCuatroEsquinas(t *testing.T) {
	for nombre, contenido := range map[string]string{
		"vuelve y se cierra": "0 0 0 RG 6 w 80 20 m 80 80 l 20 80 l 20 20 l 80 20 l h S",
		"se cierra":          "0 0 0 RG 6 w 80 20 m 80 80 l 20 80 l 20 20 l h S",
		"con uno repetido":   "0 0 0 RG 6 w 80 20 m 80 80 l 80 80 l 20 80 l 20 20 l 20 20 l h S",
	} {
		img, err := png.Decode(bytes.NewReader(rasterizar(t, pdfConContenido(t, contenido, ""), OpcionesRender{})))
		if err != nil {
			t.Fatalf("el PNG no se decodifica: %v", err)
		}
		for _, p := range [][2]int{{81, 81}, {18, 81}, {18, 18}, {81, 18}} {
			if r, _, _, _ := img.At(p[0], p[1]).RGBA(); r > 0x4000 {
				t.Errorf("%s: la esquina %v no está pintada (%#x)", nombre, p, r)
			}
		}
	}
}

// Lo trasladado a −3,4·10³⁸ queda fuera de la página y no se ve. El punto ya
// en píxeles no cabía en un float32 ni en un int, la caja de lo que había que
// pintar daba la vuelta y el rectángulo llenaba la página entera
// (`TWG test suite A019-pdfa2-pass-b.pdf` de veraPDF).
func TestLoTrasladadoMuyLejosNoSeVe(t *testing.T) {
	const lejos = "-340290000000000000000000000000000000000.0"
	for nombre, contenido := range map[string]string{
		"relleno": "q 1 0 0 1 " + lejos + " 0 cm 1 0 0 rg 0 0 100 100 re f Q",
		"pariamp": "q 1 0 0 1 " + lejos + " 0 cm 1 0 0 rg 0 0 100 100 re f* Q",
		"trazo":   "q 1 0 0 1 " + lejos + " 0 cm 1 0 0 RG 20 w 0 0 m 100 100 l S Q",
		"texto":   "BT /F1 40 Tf 1 0 0 rg 1 0 0 1 " + lejos + " 20 Tm (MMMM) Tj ET",
	} {
		t.Run(nombre, func(t *testing.T) {
			pdf := pdfConContenido(t, contenido,
				`/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>`)
			if n, b := pintados(t, rasterizar(t, pdf, OpcionesRender{Escala: 1})); n > 0 {
				t.Errorf("pintó %d de %d píxeles con todo fuera de la página", n, b.Dx()*b.Dy())
			}
		})
	}
}
