package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Encaje al píxel como PDFium, medido en caja negra contra pypdfium2: los
// rellenos de rectángulo salen nítidos, los recortes `re W n` se redondean hacia
// fuera, las celdas de un mosaico se estampan en píxeles enteros y la página
// llena el mapa de bits entero.

var (
	negro  = color.RGBA{0, 0, 0, 255}
	blanco = color.RGBA{255, 255, 255, 255}
	// oscuro no es un color: pide solo que el píxel sea más negro que blanco (un
	// borde suavizado).
	oscuro = color.RGBA{}
)

func pintarConEscala(t *testing.T, datos []byte, escala float64) *image.RGBA {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: escala})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

type pixelEsperado struct {
	x, y int
	c    color.RGBA
}

func comprobarPixeles(t *testing.T, img *image.RGBA, ps []pixelEsperado) {
	t.Helper()
	for _, p := range ps {
		got := img.RGBAAt(p.x, p.y)
		if p.c == oscuro {
			if got.R >= 128 {
				t.Errorf("(%d, %d) = %v, se esperaba oscuro", p.x, p.y, got)
			}
			continue
		}
		if got != p.c {
			t.Errorf("(%d, %d) = %v, se esperaba %v", p.x, p.y, got, p.c)
		}
	}
}

// Un rectángulo de 5,4 × 5,4 px sale de 6 × 6 nítidos, centrados en él; uno que
// empieza a medio píxel cae hacia abajo (de 20,5 a 50,5, del 20 al 49); uno de
// 0,4 px de alto, de una fila entera, y uno de 7,00005 px, de 8.
func TestRectanguloEncajadoAlPixel(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, cont string
		escala       float64
		ps           []pixelEsperado
	}{
		{"fraccionario", "10.3 10.3 5.4 5.4 re f", 1, []pixelEsperado{
			{10, 85, negro},
			{15, 85, negro},
			{9, 85, blanco},
			{16, 85, blanco},
			{12, 84, negro},
			{12, 89, negro},
			{12, 83, blanco},
			{12, 90, blanco},
		}},
		{"medio píxel", "20.5 40 30 10 re f", 1, []pixelEsperado{
			{20, 55, negro}, {49, 55, negro}, {19, 55, blanco}, {50, 55, blanco},
		}},
		{"filete fino", "10 30.3 50 0.4 re f", 1, []pixelEsperado{
			{30, 69, negro}, {30, 68, blanco}, {30, 70, blanco},
		}},
		{"sin perdonar el techo", "10 10 4.6667 10 re f", 1.5, []pixelEsperado{
			{15, 130, negro}, {22, 130, negro}, {14, 130, blanco}, {23, 130, blanco},
		}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			img := pintarConEscala(t, pdfConContenido(t, "0 0 0 rg "+c.cont, ""), c.escala)
			comprobarPixeles(t, img, c.ps)
		})
	}
}

// Un recorte de 10,5 a 30,5 deja pintar del 10 al 30, los dos píxeles que toca a
// medias enteros, y no del 11 al 30 redondeando cada borde.
func TestRecorteRectoHaciaFuera(t *testing.T) {
	t.Parallel()
	img := pintarConEscala(t, pdfConContenido(t, "10.5 10.5 20 20 re W n 0 0 0 rg 0 0 100 100 re f", ""), 1)
	comprobarPixeles(t, img, []pixelEsperado{
		{10, 80, negro},
		{30, 80, negro},
		{9, 80, blanco},
		{31, 80, blanco},
		{20, 69, negro},
		{20, 89, negro},
		{20, 68, blanco},
		{20, 90, blanco},
	})
}

// Un trazado sin área recorta TODO hasta su Q: un «m» suelto, dos, «m h», con
// W o con W*, igual que una línea o un «re» plano. Así PDFium y Poppler
// (medido en caja negra); aquí un «m» suelto no recortaba nada y se pintaba la
// página entera. Un «W n» sin ningún trazado no recorta, ni un «m» suelto sin W.
func TestRecorteSinAreaNoDejaPintarNada(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		recorte string
		pinta   bool
	}{
		{"0 0 m W n", false},
		{"50 50 m W* n", false},
		{"10 10 m 90 90 m W n", false},
		{"50 50 m h W n", false},
		{"10 10 m 90 90 l W n", false},
		{"10 50 80 0 re W n", false},
		{"W n", true},
		{"50 50 m n", true},
	} {
		img := pintarConEscala(t, pdfConContenido(t,
			"q "+c.recorte+" 1 0 0 rg 0 0 100 100 re f Q 0 0 1 rg 0 0 10 10 re f", ""), 1)
		if rojo := img.RGBAAt(50, 30) == (color.RGBA{255, 0, 0, 255}); rojo != c.pinta {
			t.Errorf("«%s»: (50,30) = %v; quería rojo %v", c.recorte, img.RGBAAt(50, 30), c.pinta)
		}
		if azul := img.RGBAAt(5, 95); azul != (color.RGBA{0, 0, 255, 255}) {
			t.Errorf("«%s»: tras el Q, (5,95) = %v; quería el azul", c.recorte, azul)
		}
	}
}

// Un rectángulo escrito a mano pinta lo mismo que `re`, de recorte y de
// relleno, como en PDFium (medido en caja negra: los mismos bytes en las
// cinco formas). Con cuatro `l` y `h` llegaba con un sexto punto, no se
// reconocía y salía con los bordes suavizados.
func TestRectanguloCerradoAManoComoRe(t *testing.T) {
	t.Parallel()
	const x0, y0, x1, y1 = "10.37", "20.81", "70.53", "61.22"
	esquinas := x0 + " " + y0 + " m " + x1 + " " + y0 + " l " + x1 + " " + y1 + " l " + x0 + " " + y1 + " l "
	formas := map[string]string{
		"tres l y h":       esquinas + "h",
		"cuatro l":         esquinas + x0 + " " + y0 + " l",
		"cuatro l y h":     esquinas + x0 + " " + y0 + " l h",
		"cuatro l y dos h": esquinas + x0 + " " + y0 + " l h h",
	}
	for _, uso := range []struct{ nombre, antes, despues string }{
		{"recorte", "", " W n 1 0 0 rg 0 0 100 100 re f"},
		{"relleno", "1 0 0 rg ", " f"},
	} {
		re := pintarConEscala(t, pdfConContenido(t, uso.antes+x0+" "+y0+" 60.16 40.41 re"+uso.despues, ""), 1.5)
		for nombre, camino := range formas {
			img := pintarConEscala(t, pdfConContenido(t, uso.antes+camino+uso.despues, ""), 1.5)
			if !bytes.Equal(img.Pix, re.Pix) {
				t.Errorf("%s con %s: no pinta lo mismo que re", uso.nombre, nombre)
			}
		}
	}
}

// Celdas de 10,05 pt a escala 1 con un punto negro en su origen: con la /BBox
// igual al paso, PDFium las pone cada 11 px y no cada 10,05, así que la quinta
// empieza en el 44 y no en el 40. Con otra /BBox, cada una donde cae.
func TestMosaicoEnPixelesEnteros(t *testing.T) {
	t.Parallel()
	celda := "0 0 0 rg 0 0 1 1 re f"
	for _, c := range []struct {
		nombre, bbox string
		ps           []pixelEsperado
	}{
		{"caja igual al paso", "[0 0 10.05 10.05]", []pixelEsperado{
			{0, 99, negro}, {11, 99, negro}, {44, 99, negro}, {40, 99, blanco}, {0, 88, negro},
		}},
		{"caja mayor", "[0 0 20 20]", []pixelEsperado{
			{40, 99, oscuro}, {44, 99, blanco},
		}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			pat := fmt.Sprintf("<< /Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox %s "+
				"/XStep 10.05 /YStep 10.05 /Resources << >> /Length %d >>\nstream\n%s\nendstream", c.bbox, len(celda), celda)
			img := pintarConEscala(t, pdfConContenido(t, "/Pattern cs /P0 scn 0 0 100 100 re f",
				"/Resources << /Pattern << /P0 5 0 R >> >>", pat), 1)
			comprobarPixeles(t, img, c.ps)
		})
	}
}

// Un mosaico derecho se pinta como en PDFium: su /BBox llena un mapa de bits de
// ⌈ancho⌉ × ⌈alto⌉ píxeles, que se estampa en píxeles enteros, salvo que no quepa
// en lo que se rellena. Cada caso es una sonda medida en caja negra contra PDFium
// a ×1,5, con los píxeles que la distinguen de la regla que falla.
func TestMosaicoEstampadoComoPDFium(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, bbox, pasos, matriz, celda, relleno string
		ps                                          []pixelEsperado
	}{
		// La caja, de 13,5 px de alto, llena 14: la marca de abajo baja una fila y
		// la de arriba no. Y la celda se ancla en el origen del patrón (fila 150),
		// no en su esquina de arriba (136,5, que redondeada sería la 137).
		{
			"caja igual al paso", "[0 0 7.13 9]", "7.13 9", "1 0 0 1 0 0",
			"0 1 1 1 re f 3 7 1 1 re f", "0 0 100 100 re f",
			[]pixelEsperado{
				{0, 147, negro},
				{0, 146, blanco},
				{0, 133, negro},
				{0, 132, blanco},
				{4, 137, negro},
				{4, 136, blanco},
				{4, 124, negro},
				{4, 125, blanco},
			},
		},
		// 5 pt son 7,5 px de caja y 8 de mapa: la raya que la llena tiene 8 filas
		// y no 7.
		{
			"caja más baja que el paso", "[0 0 7.13 5]", "7.13 7.13", "1 0 0 1 0 0",
			"0 0 1 50 re f", "0 0 100 100 re f",
			[]pixelEsperado{
				{0, 139, negro}, {0, 140, blanco}, {0, 142, blanco}, {0, 143, negro},
			},
		},
		// La quinta celda empieza en 40,499996 en float32 (40,5 en float64).
		{
			"posición en float32", "[0 0 6.7 5]", "6.7 6.7", "1 0 0 1 0.2 0.2",
			"0 0 1 1 re f 5 5.2 1 1 re f", "0 0 100 100 re f",
			[]pixelEsperado{
				{40, 8, negro}, {42, 8, blanco}, {40, 10, blanco},
			},
		},
		// Una celda que acaba en 59,54 no entra en un relleno que empieza en 60,
		// aunque estampada en la 55 con 6 filas de alto lo tocaría.
		{
			"celda fuera por su caja exacta", "[0.54 0.86 18.8 4.2]", "14.837 3.919", "1 0 0 1 0.485 0.659",
			"0.540 0.860 1.055 0.334 re f 0.8 0 0 rg 1.540 1.860 0.917 0.900 re f", "10 10 60 50 re f",
			[]pixelEsperado{{24, 60, blanco}, {24, 65, negro}},
		},
		// Con la caja igual al paso, las celdas avanzan 4 px y no 3,015: lejos del
		// origen, las que tocan el relleno son otras que las exactas.
		{
			"celdas de la rejilla estampada", "[0 0 2.01 2.01]", "2.01 2.01", "1 0 0 1 0 0",
			"0 0 1 1 re f", "10 60 80 30 re f",
			[]pixelEsperado{
				{16, 56, negro}, {16, 36, negro}, {16, 58, blanco},
			},
		},
		// Una celda cuya caja exacta acaba justo donde empieza el relleno (en 105)
		// entra, y su fila de abajo, estampada en 92 con 14 de alto, se ve.
		{
			"celda que toca el relleno", "[0 0 9 9]", "15 15", "1 0 0 1 0 0",
			"0 0 5 5 re f", "10 10 80 20 re f",
			[]pixelEsperado{
				{25, 105, negro}, {25, 106, blanco}, {25, 120, negro},
			},
		},
		// Un mapa de bits de 150 px no cabe en un relleno de 75: la celda se pinta
		// sobre la página, y el cuadrado en 112,5 empieza en el 112 (estampado,
		// en el 113), con la columna entera aunque la /BBox empiece en medio.
		{
			"celda mayor que el relleno", "[0 0 100 100]", "15 15", "1 0 0 1 0 0",
			"0 0 5 5 re f", "50 50 50 50 re f",
			[]pixelEsperado{
				{112, 33, negro},
				{111, 33, blanco},
				{119, 33, negro},
				{120, 33, blanco},
				{92, 7, negro},
				{92, 6, blanco},
			},
		},
		// Y así aunque sean más de 16 filas de celdas.
		{
			"muchas celdas mayores que el relleno", "[0 0 60 60]", "5 5", "1 0 0 1 0 0",
			"0 0 2 2 re f", "50 0 50 100 re f",
			[]pixelEsperado{
				{82, 5, negro},
				{84, 5, negro},
				{85, 5, blanco},
				{81, 5, blanco},
				{82, 4, negro},
				{82, 3, blanco},
				{82, 7, blanco},
			},
		},
		// Rellenar con un patrón es recortar: el rectángulo va hacia fuera
		// (de 133,35 a la fila 133), no se encaja como uno liso (que acaba en la 132).
		{
			"relleno hacia fuera", "[0 0 6.7 6.7]", "6.7 6.7", "1 0 0 1 0 0",
			"0 0 6.7 6.7 re f", "23.4 11.1 50 50 re f",
			[]pixelEsperado{
				{60, 133, negro},
				{60, 134, blanco},
				{110, 100, negro},
				{111, 100, blanco},
				{35, 100, negro},
				{34, 100, blanco},
				{60, 58, negro},
				{60, 57, blanco},
			},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			celda := "0 0 0 rg " + c.celda
			pat := fmt.Sprintf("<< /Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox %s "+
				"/XStep %s /YStep %s /Matrix [%s] /Resources << >> /Length %d >>\nstream\n%s\nendstream",
				c.bbox, strings.Fields(c.pasos)[0], strings.Fields(c.pasos)[1], c.matriz, len(celda), celda)
			img := pintarConEscala(t, pdfConContenido(t, "/Pattern cs /P0 scn "+c.relleno,
				"/Resources << /Pattern << /P0 5 0 R >> >>", pat), 1.5)
			comprobarPixeles(t, img, c.ps)
		})
	}
}

// Una página de 100 pt a ×1,005 no tiene 100,5 px sino 101: la página se estira
// hasta llenarlos, como en PDFium, y lo que llega al borde llega al último píxel
// en vez de dejar media columna con el papel. La figura no es un `re`, que se
// encajaría al píxel de todos modos.
func TestPaginaEstiradaAlMapaDeBits(t *testing.T) {
	t.Parallel()
	img := pintarConEscala(t, pdfConContenido(t, "0 0 0 rg 0 0 m 100 0 l 100 100 l 0 100 l 0 50 l h f", ""), 1.005)
	if b := img.Bounds(); b.Dx() != 101 || b.Dy() != 101 {
		t.Fatalf("mapa de %v, se esperaba 101 × 101", b)
	}
	comprobarPixeles(t, img, []pixelEsperado{{100, 50, negro}, {50, 100, negro}, {100, 100, negro}})
}
