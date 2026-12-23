// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
)

// casillaParaRedibujar arma un formulario de una página con el widget dado en
// el objeto 4 (/Rect [20 120 80 160], 60 × 40 si no trae otro) y una apariencia
// cian de 60 × 40 en el 5.
func casillaParaRedibujar(t *testing.T, widget string, necesita bool) (*lienzo, pdfDict, []byte) {
	t.Helper()
	marca := ""
	if necesita {
		marca = " /NeedAppearances true"
	}
	if !strings.Contains(widget, "/Rect") {
		widget += " /Rect [20 120 80 160]"
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] /DA (/Helv 0 Tf 0 g)` + marca + ` >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Annots [4 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /F 4 /P 3 0 R /T (c) /DA (/Helv 12 Tf 0 g) ` + widget + ` >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 60 40] /Length 26 >>\nstream\n0 0.8 0.9 rg 0 0 60 40 re f\nendstream",
	}
	datos := pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
	d := reabrir(t, datos)
	ad, _ := d.resolver(pdfRef{Num: 4}).(pdfDict)
	return &lienzo{d: d, fuentes: map[string]*fuentePDF{}}, ad, datos
}

const (
	apCasilla = `/AP << /N << /On 5 0 R /Off 5 0 R >> >>`
	casillaOn = `/FT /Btn /V /On /AS /On ` + apCasilla
	radioOn   = `/FT /Btn /Ff 32768 /V /On /AS /On ` + apCasilla
)

// Con /NeedAppearances, PDFium redibuja las casillas y los botones de opción
// aunque traigan apariencia, desde /MK y con sus trazos fijos. Las cifras son
// las de las apariencias que escribe PDFium al guardar el documento después de
// abrir sus formularios, redondeadas como las escribe numPDF.
//
// VISTO EN ROJO (2026-12-20), invirtiendo a mano cada regla: sin redibujar con
// /NeedAppearances, el cian de siempre; con el símbolo a todo el hueco y no a
// dos tercios, la uve empieza en 19.46; con el punto de un tercio y no de un
// cuarto, en 17.333; sin /Border por delante de /BS, la uve con el borde 1; con
// la sombra del bisel redondo a la mitad, «0 0 0.5 RG»; con la del cuadrado en
// RGB, otro color en CMYK; sin el «k» del /DA, la uve negra.
func TestCasillasRedibujadasComoPDFium(t *testing.T) {
	t.Parallel()
	sombraCMYK := colorDeMK(pdfArray{0.0, 0.0, 0.0, 0.2})
	magenta := colorDeMK(pdfArray{0.0, 1.0, 0.0, 0.0})
	casos := []struct {
		nombre, widget string
		quiere         []string
		noQuiere       []string
	}{
		{
			"uve con fondo", casillaOn + ` /MK << /BG [0.75] >>`,
			[]string{"0.75 0.75 0.75 rg 0 0 60 40 re f", "0 0 0 rg\n21.64 20.76 m\n21.4301 19.9205 22.1901 15.0091 22.4 13.54 c"},
			nil,
		},
		{
			"apagada, solo el recuadro", `/FT /Btn /V /Off /AS /Off /MK << /BC [1 0 0] /BG [0.75] >> ` + apCasilla,
			[]string{"0.75 0.75 0.75 rg 0 0 60 40 re f", "1 0 0 RG 1 w 0.5 0.5 59 39 re S"},
			[]string{" c\n"},
		},
		{"sin /AS está apagada", `/FT /Btn /MK << /BC [1 0 0] >> ` + apCasilla, []string{"1 0 0 RG"}, []string{" c\n"}},
		{"aspa en todo el hueco", casillaOn + ` /MK << /CA (8) >>`, []string{"q 0 0 0 RG 11 39 m 49 1 l 11 1 m 49 39 l S Q"}, nil},
		{"aspa con borde 3", casillaOn + ` /MK << /CA (8) >> /BS << /W 3 >>`, []string{"13 37 m 47 3 l"}, nil},
		{"cuadrado", casillaOn + ` /MK << /CA (n) >>`, []string{"17.333 7.333 25.333 25.333 re"}, nil},
		{"rombo", casillaOn + ` /MK << /CA (u) >>`, []string{"17.333 20 m 30 32.667 l 42.667 20 l 30 7.333 l h"}, nil},
		{"estrella", casillaOn + ` /MK << /CA (H) >>`, []string{"43.319 24.327 m\n16.681 24.327 l\n38.231 8.671 l\n30 34.004 l\n21.769 8.671 l\nh"}, nil},
		{"círculo en una casilla", casillaOn + ` /MK << /CA (l) >>`, []string{"17.3333 20 m\n17.3333 26.9956 23.0044 32.6667 30 32.6667 c"}, nil},
		{"otro carácter es la uve", casillaOn + ` /MK << /CA (q) >>`, []string{"21.64 20.76 m"}, nil},
		{
			"/Border manda sobre /BS", casillaOn + ` /MK << /BC [1 0 0] >> /BS << /W 1 >> /Border [0 0 3]`,
			[]string{"22.52 20.68 m", "3 w"},
			nil,
		},
		{
			"biselado cuenta doble", casillaOn + ` /MK << /BC [1 0 0] /BG [0 0 1] >> /BS << /W 2 /S /B >>`,
			[]string{"22.96 20.64 m", "0 0 0.5 rg 58 38 m"},
			nil,
		},
		{
			"sombra del bisel en CMYK", casillaOn + ` /MK << /BC [1 0 0] /BG [0 0 0 0.4] >> /BS << /W 2 /S /B >>`,
			[]string{sombraCMYK + " rg 58 38 m"},
			nil,
		},
		{
			"a trazos de 3 aunque /D diga otra cosa", casillaOn + ` /MK << /BC [1 0 0] >> /BS << /W 2 /S /D /D [2 1] >>`,
			[]string{"[3] 0 d 1 1 m 1 39 l 59 39 l 59 1 l h S"},
			nil,
		},
		{"color del /DA", strings.Replace(casillaOn, "/FT", "/DA (/ZaDb 0 Tf 1 0 0 rg) /FT", 1), []string{"1 0 0 rg\n21.64 20.76 m"}, nil},
		{"color CMYK del /DA", strings.Replace(casillaOn, "/FT", "/DA (/ZaDb 0 Tf 0 1 0 0 k) /FT", 1), []string{magenta + " rg\n21.64 20.76 m"}, nil},
		{"girada", casillaOn + ` /MK << /R 90 >>`, []string{"11.64 30.76 m"}, nil},

		{"opción: punto de un cuarto", radioOn, []string{"0 0 0 rg\n20.5 20 m\n20.5 25.2467 24.7533 29.5 30 29.5 c"}, []string{"RG"}},
		{
			"opción con fondo y borde", radioOn + ` /MK << /BC [1 0 0] /BG [0.75] >>`,
			[]string{"0.75 0.75 0.75 rg\n11 20 m\n11 30.4934 19.5066 39 30 39 c", "q 1 w 1 0 0 RG\n11.5 20 m"},
			nil,
		},
		{"opción a trazos", radioOn + ` /MK << /BC [1 0 0] >> /BS << /W 2 /S /D >>`, []string{"q 2 w [3 3] 0 d 1 0 0 RG\n12 20 m"}, nil},
		{
			"opción biselada", radioOn + ` /MK << /BC [1 0 0] /BG [0.2 0.1 0.9] >> /BS << /W 2 /S /B >>`,
			[]string{
				"q 2 w 1 0 0 RG\n11 20 m", "q 2 w 1 1 1 RG 0.707107 0.707107 -0.707107 0.707107 30 20 cm\n-17.5 0 m -17.5 9.665 -9.665 17.5 0 17.5 c",
				"q 2 w 0 0 0.65 RG -0.707107 -0.707107 0.707107 -0.707107 30 20 cm", "22 20 m",
			},
			nil,
		},
		{
			"opción hundida", radioOn + ` /MK << /BG [0 0 1] >> /BS << /W 4 /S /I >>`,
			[]string{"q 4 w 0.5 0.5 0.5 RG", "q 4 w 0.75 0.75 0.75 RG", "-16 0 m", "24 20 m"},
			[]string{"q 4 w 1 0 0 RG"},
		},
		{
			"opción con otro símbolo es cuadrada", radioOn + ` /MK << /CA (4) /BC [1 0 0] /BG [0.75] >>`,
			[]string{"0.75 0.75 0.75 rg 0 0 60 40 re f", "21.64 20.76 m"},
			nil,
		},

		{
			"pulsador con apariencia", `/FT /Btn /Ff 65536 /MK << /BG [0.75] /BC [1 0 0] /CA (OK) >> /AP << /N 5 0 R >>`,
			[]string{"0.75 0.75 0.75 rg 0 0 60 40 re f", " Tj"},
			nil,
		},
		{
			"pulsador sin rótulo", `/FT /Btn /Ff 65536 /MK << /BG [0.75] >> /AP << /N 5 0 R >>`,
			[]string{"0.75 0.75 0.75 rg 0 0 60 40 re f"},
			[]string{" Tj"},
		},
		{
			"pulsador con un icono que no se enseña", `/FT /Btn /Ff 65536 /MK << /BG [0.75] /I 5 0 R >> /AP << /N 5 0 R >>`,
			[]string{"0.75 0.75 0.75 rg 0 0 60 40 re f"},
			nil,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			l, ad, _ := casillaParaRedibujar(t, c.widget, true)
			st := l.aparienciaRegenerada(ad)
			if st == nil {
				t.Fatal("sin apariencia regenerada")
			}
			dibujo := string(st.Raw)
			for _, q := range c.quiere {
				if !strings.Contains(dibujo, q) {
					t.Errorf("falta %q en:\n%s", q, dibujo)
				}
			}
			for _, q := range c.noQuiere {
				if strings.Contains(dibujo, q) {
					t.Errorf("sobra %q en:\n%s", q, dibujo)
				}
			}
		})
	}
	t.Run("girada", func(t *testing.T) {
		l, ad, _ := casillaParaRedibujar(t, casillaOn+` /MK << /R 90 >>`, true)
		st := l.aparienciaRegenerada(ad)
		if m := fmt.Sprint(st.Dict["Matrix"]); m != "[0 1 -1 0 60 0]" {
			t.Errorf("/Matrix %s", m)
		}
		if b := fmt.Sprint(st.Dict["BBox"]); b != "[0 0 40 60]" {
			t.Errorf("/BBox %s", b)
		}
	})
}

// Qué se redibuja y en qué estado. Los estados son «Off» y el que no lo es en
// su /AP /N, o «Yes» si no tiene; un /AS que no es ninguno no enseña nada. Sin
// /NeedAppearances solo se dibuja la que no trae /AP. Las firmas y los
// pulsadores con un icono a la vista se quedan con la suya.
//
// VISTO EN ROJO (2026-12-20): con el estado de /V en vez de /AS, «/V /Off /AS
// /On» sale apagada; sin mirar si trae /AP, la que no pide redibujar pierde
// la suya; con «Yes» como único estado, «/Si» no se marca.
func TestCasillasQueSeRedibujan(t *testing.T) {
	t.Parallel()
	casos := []struct {
		nombre, widget string
		necesita       bool
		// marcada: -1 no se redibuja, 0 apagada, 1 marcada.
		marcada int
	}{
		{"su estado del /AP", `/FT /Btn /V /Si /AS /Si /AP << /N << /Si 5 0 R /Off 5 0 R >> >>`, true, 1},
		{"manda /AS y no /V", `/FT /Btn /V /Off /AS /On ` + apCasilla, true, 1},
		{"/AS que no es de su /AP", `/FT /Btn /AS /On /AP << /N << /Off 5 0 R >> /D << /On 5 0 R >> >>`, true, -1},
		{"sin /AP, «Yes»", `/FT /Btn /AS /Yes`, true, 1},
		{"sin /AP, otro nombre no", `/FT /Btn /AS /On`, true, -1},
		{"sin /AP ni /NeedAppearances", `/FT /Btn /AS /Yes`, false, 1},
		{"sin /AP ni /NeedAppearances, apagada", `/FT /Btn /AS /Off /MK << /BG [0.75] >>`, false, 0},
		{"con /AP y sin /NeedAppearances", casillaOn, false, -1},
		{"firma", `/FT /Sig /MK << /BG [0.75] >> /AP << /N 5 0 R >>`, true, -1},
		{"pulsador con un icono a la vista", `/FT /Btn /Ff 65536 /MK << /BG [0.75] /I 5 0 R /TP 1 >> /AP << /N 5 0 R >>`, true, -1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			l, ad, _ := casillaParaRedibujar(t, c.widget, c.necesita)
			st := l.aparienciaRegenerada(ad)
			got := -1
			if st != nil {
				got = 0
				if strings.Contains(string(st.Raw), " c\n") {
					got = 1
				}
			}
			if got != c.marcada {
				t.Errorf("redibujada %d, quería %d", got, c.marcada)
			}
		})
	}
}

// Y al pintar: la casilla cian que pide redibujarse sale con la uve negra de
// PDFium y su fondo gris.
func TestCasillaRedibujadaAlPintar(t *testing.T) {
	t.Parallel()
	_, _, datos := casillaParaRedibujar(t, casillaOn+` /MK << /BG [0.75] >>`, true)
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	gris := color.RGBA{191, 191, 191, 255}
	// (23, 45) es el rincón de arriba a la izquierda; (52, 59), el palo largo
	// de la uve.
	if got := img.RGBAAt(23, 45); !cercaRGBA(got, gris) {
		t.Errorf("fondo %v; quería %v", got, gris)
	}
	if got := img.RGBAAt(52, 59); got.R > 60 || got.G > 60 || got.B > 60 {
		t.Errorf("la uve en (52, 59) es %v; quería negro", got)
	}
}

// Una casilla de formulario se enseña con la apariencia de su estado en /AP /N
// o con la que PDFium redibuja; si no hay ninguna, con la línea fina gris que
// PDFium traza en su /Rect. Aplanar no funde la línea, pero sí lo que FPDFPage_Flatten
// saca de /AP aunque PDFium no lo enseñe. Cada fila es lo que da pypdfium2.
//
// VISTO EN ROJO (2026-12-21), invirtiendo a mano cada regla: con el flujo suelto
// de /N en pantalla, «flujo suelto» sale propia; con el único estado sin /AS,
// «sin /AS» sale propia; sin leer /AS como cadena, «/AS como cadena» sale aviso;
// con la línea también al aplanar, todas las de aviso salen aviso; sin «Off»
// por delante, «sin /AS, Off primero» sale propia; con el último estado y no el
// primero, «sin /AS, el primero» sale nada; redibujando el flujo suelto con
// /NeedAppearances, sale redibujada.
func TestCasillaSinAparienciaTrazaElAviso(t *testing.T) {
	t.Parallel()
	casos := []struct {
		nombre, widget     string
		necesita           bool
		pantalla, aplanado string
	}{
		{"su estado", casillaOn, false, "propia", "propia"},
		{"/AS como cadena", `/FT /Btn /AS (On) ` + apCasilla, false, "propia", "propia"},
		{"pulsador con flujo suelto", `/FT /Btn /Ff 65536 /AP << /N 5 0 R >>`, false, "propia", "propia"},
		{"sin /AP, apagada", `/FT /Btn /AS /Off`, false, "redibujada", "redibujada"},
		{"sin /AP, «Yes»", `/FT /Btn /AS /Yes`, false, "redibujada", "redibujada"},
		{"sin /AP y /AS /OFF", `/FT /Btn /V /1 /AS /OFF`, false, "aviso", "nada"},
		{"/AS que no está en /N", `/FT /Btn /AS /Si ` + apCasilla, false, "aviso", "nada"},
		{"botón de opción", `/FT /Btn /Ff 32768 /AS /Si ` + apCasilla, false, "aviso", "nada"},
		{"/AP vacío", `/FT /Btn /AS /Yes /AP << >>`, false, "aviso", "nada"},
		{"flujo suelto", `/FT /Btn /AS /On /AP << /N 5 0 R >>`, false, "aviso", "propia"},
		{"flujo suelto con /NeedAppearances", `/FT /Btn /AS /Off /AP << /N 5 0 R >>`, true, "aviso", "nada"},
		{"sin /AS", `/FT /Btn /AP << /N << /On 5 0 R >> >>`, false, "aviso", "propia"},
		{"sin /AS, Off primero", `/FT /Btn /AP << /N << /A 5 0 R /Off << /A 1 >> >> >>`, false, "aviso", "nada"},
		{"sin /AS, el primero", `/FT /Btn /AP << /N << /Zz << /A 1 >> /B 5 0 R >> >>`, false, "aviso", "propia"},
	}
	clase := func(st *pdfStream, _ [4]float64, ok bool) string {
		switch {
		case !ok || st == nil:
			return "nada"
		case strings.Contains(string(st.Raw), "0.666667 G"):
			return "aviso"
		case st.sinCifrar:
			return "redibujada"
		}
		return "propia"
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			l, ad, _ := casillaParaRedibujar(t, c.widget, c.necesita)
			if got := clase(l.aparienciaVisible(ad, c.necesita, true)); got != c.pantalla {
				t.Errorf("en pantalla %s, quería %s", got, c.pantalla)
			}
			if got := clase(l.aparienciaVisible(ad, c.necesita, false)); got != c.aplanado {
				t.Errorf("al aplanar %s, quería %s", got, c.aplanado)
			}
		})
	}
}

// La línea de aviso, en píxeles: un píxel de grosor centrado en cada borde de
// /Rect, que con los bordes en el canto de un píxel son dos a medio gris, 212
// —el gris 170 de PDFium a media cobertura—, lo mismo que pypdfium2. Aplanada
// desaparece, y el flujo suelto que no se enseñaba queda fundido en la página.
//
// VISTO EN ROJO (2026-12-21): sin el margen de la forma, el recorte a /BBox se
// comía la mitad de fuera (blanco en la fila 39); aplanando con enPantalla, la
// línea seguía en el documento aplanado.
func TestLineaDeAvisoEnPixeles(t *testing.T) {
	t.Parallel()
	gris := color.RGBA{212, 212, 212, 255}
	blanco := color.RGBA{255, 255, 255, 255}
	cian := color.RGBA{0, 204, 230, 255}
	pintar := func(t *testing.T, datos []byte) *image.RGBA {
		t.Helper()
		d, err := LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	aplanar := func(t *testing.T, datos []byte) []byte {
		t.Helper()
		d, err := LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		plano, err := AplanarFormularioPDF(d)
		if err != nil {
			t.Fatal(err)
		}
		return plano
	}
	// /Rect [20 120 80 160] en una página de 200: de la columna 20 a la 80 y de
	// la fila 40 a la 80.
	_, _, datos := casillaParaRedibujar(t, `/FT /Btn /V /1 /AS /OFF`, false)
	img := pintar(t, datos)
	for _, p := range [][2]int{{50, 39}, {50, 40}, {50, 79}, {50, 80}, {19, 60}, {20, 60}, {79, 60}, {80, 60}} {
		if got := img.RGBAAt(p[0], p[1]); !cercaRGBA(got, gris) {
			t.Errorf("borde (%d, %d) = %v, quería %v", p[0], p[1], got, gris)
		}
	}
	for _, p := range [][2]int{{50, 60}, {50, 38}, {50, 81}, {18, 60}} {
		if got := img.RGBAAt(p[0], p[1]); got != blanco {
			t.Errorf("(%d, %d) = %v, quería blanco", p[0], p[1], got)
		}
	}
	plano := pintar(t, aplanar(t, datos))
	if got := plano.RGBAAt(50, 40); got != blanco {
		t.Errorf("aplanada, el borde sigue con %v", got)
	}

	_, _, datos = casillaParaRedibujar(t, `/FT /Btn /AS /On /AP << /N 5 0 R >>`, false)
	if got := pintar(t, datos).RGBAAt(50, 60); got != blanco {
		t.Errorf("el flujo suelto se enseña: %v", got)
	}
	if got := pintar(t, aplanar(t, datos)).RGBAAt(50, 60); !cercaRGBA(got, cian) {
		t.Errorf("aplanada, dentro %v, quería el cian de su flujo", got)
	}
}

// Sin /AcroForm en el catálogo, PDFium no redibuja ningún widget: ni la casilla
// marcada ni el campo de texto con su valor, que sin /AP no enseñan nada. Con
// /AcroForm, la casilla sale con su fondo.
//
// VISTO EN ROJO (2026-12-21): sin mirar /AcroForm, las dos salían con el fondo
// gris de su /MK.
func TestSinFormularioNoSeRedibuja(t *testing.T) {
	t.Parallel()
	gris := color.RGBA{191, 191, 191, 255}
	casilla := "/Subtype /Widget /FT /Btn /T (C) /Rect [10 10 90 50] /AS /Yes /MK << /BG [0.75] >>"
	texto := "/Subtype /Widget /FT /Tx /T (C) /Rect [10 10 90 50] /V (hola) /DA (/Helv 12 Tf 0 g) /MK << /BG [0.75] >>"
	for _, anot := range []string{casilla, texto} {
		if got := pintarAnotacion(t, "", anot).RGBAAt(20, 70); got != (color.RGBA{255, 255, 255, 255}) {
			t.Errorf("sin /AcroForm: %v en %s", got, anot)
		}
	}
	if got := pintarWidget(t, casilla).RGBAAt(20, 70); !cercaRGBA(got, gris) {
		t.Errorf("con /AcroForm: %v, quería %v", got, gris)
	}
}

// Un widget que trae /AP se enseña aunque ningún campo con nombre lo reclame.
// PDFium solo pinta los controles de su formulario y aquí deja la página en
// blanco: sin /AcroForm (removeAcroform.pdf de iText, ocho widgets con su
// apariencia), fuera de /Fields o en un campo sin /T (removeUnnamedField.pdf).
// Poppler y pdf.js los pintan, y es lo que se hace aquí: la apariencia es el
// contenido, y esconderla es perder lo que el autor dejó en la página.
func TestWidgetFueraDelFormularioSeEnsena(t *testing.T) {
	t.Parallel()
	rojo := color.RGBA{255, 0, 0, 255}
	ap := "<< /Type /XObject /Subtype /Form /BBox [0 0 80 40] /Length 22 >>\nstream\n1 0 0 rg 0 0 80 40 re f\nendstream"
	casos := []struct{ nombre, catalogo, campo string }{
		{"sin /AcroForm", "", "/FT /Tx /T (c)"},
		{"fuera de /Fields", "/AcroForm << /Fields [] >>", "/FT /Tx /T (c)"},
		{"campo sin nombre", "/AcroForm << /Fields [5 0 R] >>", "/FT /Tx"},
		{"sin /FT", "/AcroForm << /Fields [5 0 R] >>", ""},
	}
	for _, c := range casos {
		datos := pdfConCatalogo(t, c.catalogo, "", "/Annots [5 0 R]",
			"<< /Type /Annot /Subtype /Widget "+c.campo+" /Rect [10 10 90 50] /AP << /N 6 0 R >> >>", ap)
		d, err := LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		if got := img.RGBAAt(50, 70); got != rojo {
			t.Errorf("%s: %v, quería el rojo de su /AP", c.nombre, got)
		}
	}
}
