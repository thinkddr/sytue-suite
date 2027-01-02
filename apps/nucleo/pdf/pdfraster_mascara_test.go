// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image/color"
	"strconv"
	"strings"
	"testing"
)

// Una máscara suave del estado gráfico recorta lo que se pinta después: un
// rectángulo rojo que cubre la página solo se ve donde la máscara vale 1. Sin
// ella salía entero, como un rectángulo opaco donde había un desvanecido o una
// sombra (`perf_transparency_soft_masks.pdf` de pdf.js). Fuera de lo que /G
// pinta, la luminosidad es la de /BC y el alfa es 0, los dos pasados por /TR
// (§11.6.5.2); /BC no cuenta con /Alpha (`smask_alpha_bc.pdf`).
func TestMascaraSuaveDelEstadoGrafico(t *testing.T) {
	rojo := color.RGBA{255, 0, 0, 255}
	blanco := color.RGBA{255, 255, 255, 255}
	casos := []struct {
		nombre, mascara, g string
		izquierda, derecha color.RGBA
	}{
		{"luminosidad", "/S /Luminosity", "1 g 0 0 50 100 re f", rojo, blanco},
		{"luminosidad con /BC", "/S /Luminosity /BC [1]", "0 g 0 0 50 100 re f", blanco, rojo},
		{"alfa: /BC no cuenta", "/S /Alpha /BC [1]", "0 g 0 0 50 100 re f", rojo, blanco},
		{
			"alfa con /TR", "/S /Alpha /TR << /FunctionType 2 /Domain [0 1] /N 1 /C0 [0.5] /C1 [1] >>",
			"0 g 0 0 50 100 re f", rojo,
			color.RGBA{255, 127, 127, 255},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, err := LeerPDF(pdfConContenido(t, "/GS gs 1 0 0 rg 0 0 100 100 re f",
				`/Resources << /ExtGState << /GS << /SMask << `+c.mascara+` /G 5 0 R >> >> >> >>`,
				"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] "+
					"/Group << /S /Transparency /CS /DeviceGray >> /Length "+strconv.Itoa(len(c.g))+
					" >>\nstream\n"+c.g+"\nendstream"))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if p := img.RGBAAt(25, 50); !cercaRGBA(p, c.izquierda) {
				t.Errorf("mitad izquierda: %v, se esperaba %v", p, c.izquierda)
			}
			if p := img.RGBAAt(75, 50); !cercaRGBA(p, c.derecha) {
				t.Errorf("mitad derecha: %v, se esperaba %v", p, c.derecha)
			}
		})
	}
}

// /SMask /None quita la máscara: lo de después se pinta entero.
func TestMascaraSuaveSeQuitaConNone(t *testing.T) {
	g := "1 g 0 0 50 100 re f"
	d, err := LeerPDF(pdfConContenido(t, "/GS gs /GN gs 1 0 0 rg 0 0 100 100 re f",
		`/Resources << /ExtGState << /GS << /SMask << /S /Luminosity /G 5 0 R >> >> /GN << /SMask /None >> >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency >> /Length "+
			strconv.Itoa(len(g))+" >>\nstream\n"+g+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(75, 50); !cercaRGBA(p, color.RGBA{255, 0, 0, 255}) {
		t.Errorf("con /SMask /None sigue enmascarado: %v", p)
	}
}

// Un grupo que no pinta nada también da una máscara: toda del valor del fondo, pasado por /TR.
// Los recortes de Skia (el PDF que guarda Chrome) traen máscaras de alfa al revés, y una vacía lo
// tapaba todo. Los valores son los de PDFium.
func TestMascaraSuaveDeGrupoVacio(t *testing.T) {
	const alReves = " /TR << /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >>"
	for _, c := range []struct {
		mascara, cs string
		seVe        bool
	}{
		{"/S /Alpha", "/DeviceGray", false},
		{"/S /Alpha" + alReves, "/DeviceGray", true},
		{"/S /Luminosity", "/DeviceGray", false},
		{"/S /Luminosity", "/DeviceCMYK", false},
		{"/S /Luminosity" + alReves, "/DeviceGray", true},
		{"/S /Luminosity /BC [1 1 1]", "/DeviceRGB", true},
		{"/S /Luminosity /BC [1 1 1]" + alReves, "/DeviceRGB", false},
	} {
		for _, dibuja := range []string{"0 0 100 100 re f", "/Fm Do"} {
			d := conMascaraSuave(t, c.mascara, c.cs, "q Q", "/GS gs 1 0 0 rg "+dibuja, "")
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			espera := color.RGBA{255, 255, 255, 255}
			if c.seVe {
				espera = color.RGBA{255, 0, 0, 255}
			}
			if p := img.RGBAAt(50, 50); !cercaRGBA(p, espera) {
				t.Errorf("%s %s, %s: %v", c.mascara, c.cs, dibuja, p)
			}
		}
	}
}

// La máscara de una imagen va en lugar de la del estado gráfico, no encima (`issue14200.pdf`, una
// foto con las dos: la del estado, de un grupo vacío, la tapaba entera). Una de recorte (/Mask) no
// la quita, y lo que se pinta después la vuelve a llevar.
func TestLaMascaraDeLaImagenVaEnLugarDeLaDelEstado(t *testing.T) {
	rojo, rosa, blanco := color.RGBA{255, 0, 0, 255}, color.RGBA{255, 127, 127, 255}, color.RGBA{255, 255, 255, 255}
	for _, c := range []struct {
		de       string
		izq, der color.RGBA
	}{
		{"/SMask 8 0 R", rosa, rosa},
		{"/Mask 9 0 R", rojo, blanco},
		{"", rojo, blanco},
	} {
		d := conMascaraSuave(t, "/S /Luminosity", "/DeviceGray", "1 g 0 0 50 100 re f",
			"/GS gs 100 0 0 50 0 50 cm /Im Do 1 0 0 rg 0 -1 1 0.9 re f", c.de)
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		if a, b := img.RGBAAt(25, 25), img.RGBAAt(75, 25); !cercaRGBA(a, c.izq) || !cercaRGBA(b, c.der) {
			t.Errorf("con %q la imagen sale %v y %v", c.de, a, b)
		}
		if a, b := img.RGBAAt(25, 80), img.RGBAAt(75, 80); !cercaRGBA(a, rojo) || !cercaRGBA(b, blanco) {
			t.Errorf("con %q lo de después sale %v y %v", c.de, a, b)
		}
	}
}

// La máscara se calcula solo donde deja ver el recorte, y sirve para otro que quepa en él. En uno
// más ancho, o en otra parte de la página, hay que rehacerla.
func TestLaMascaraSuaveValeEnOtroRecorte(t *testing.T) {
	const pinta = "/GS gs 1 0 0 rg 0 0 100 100 re f "
	for _, c := range []string{
		"q 0 0 30 30 re W n " + pinta + "Q q 60 60 30 30 re W n " + pinta + "Q",
		"q 0 0 30 30 re W n " + pinta + "Q " + pinta,
		"q 5 5 90 90 re W n q 10 10 20 20 re W n " + pinta + "Q " + pinta + "q 40 40 9 9 re W n " + pinta + "Q Q",
		"q 200 200 9 9 re W n " + pinta + "Q " + pinta,
	} {
		d := conMascaraSuave(t, "/S /Luminosity", "/DeviceGray", "1 g 20 0 50 100 re f", c, "")
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		// Sin máscara, y a mano en los mismos sitios: lo que deja ver va de 20 a 70.
		sin := conMascaraSuave(t, "/S /Luminosity", "/DeviceGray", "", strings.ReplaceAll(c, pinta, "1 0 0 rg 20 0 50 100 re f "), "")
		espera, err := sin.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(img.Pix, espera.Pix) {
			t.Error(c)
		}
	}
}

// conMascaraSuave es una página de 100 × 100 con /GS (la máscara suave cuyo grupo pinta grupo),
// la imagen roja /Im, con lo que diga imagen, y el formulario /Fm, un grupo de transparencia que
// pinta la página de rojo.
func conMascaraSuave(t *testing.T, mascara, cs, grupo, contenido, imagen string) *PDFDoc {
	t.Helper()
	flujo := func(dic, datos string) string {
		return "<< " + dic + " /Length " + strconv.Itoa(len(datos)) + " >>\nstream\n" + datos + "\nendstream"
	}
	const de1 = "/Type /XObject /Subtype /Image /Width 1 /Height 1 "
	d, err := LeerPDF(pdfConContenido(t, contenido,
		"/Resources << /XObject << /Im 6 0 R /Fm 7 0 R >> /ExtGState << /GS << /SMask << "+mascara+" /G 5 0 R >> >> >> >>",
		flujo("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /CS "+cs+" >>", grupo),
		flujo(de1+"/BitsPerComponent 8 /ColorSpace /DeviceRGB "+imagen, "\xff\x00\x00"),
		flujo("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency >>", "1 0 0 rg 0 0 100 100 re f"),
		flujo(de1+"/BitsPerComponent 8 /ColorSpace /DeviceGray", "\x80"),
		flujo(de1+"/BitsPerComponent 1 /ImageMask true", "\x00")))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Una imagen de estarcido pintada con un patrón de mosaico deja ver el patrón
// donde la máscara pinta, no negro (issue13561_reduced.pdf: el diagrama es una
// imagen dentro del patrón y salía como manchas negras).
func TestEstarcidoConMosaicoPintaElPatron(t *testing.T) {
	celda := "1 0 0 rg 0 0 10 10 re f"
	mascara := strings.Repeat("\x00", 8) // 8×8 a 1 bit: todo ceros, todo pinta
	d, err := LeerPDF(pdfConContenido(t, "/Pattern cs /P0 scn 100 0 0 100 0 0 cm /Im0 Do",
		`/Resources << /Pattern << /P0 5 0 R >> /XObject << /Im0 6 0 R >> >>`,
		"<< /Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 10 10] /XStep 10 /YStep 10 "+
			"/Resources << >> /Length "+strconv.Itoa(len(celda))+" >>\nstream\n"+celda+"\nendstream",
		"<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ImageMask true /BitsPerComponent 1 /Length "+
			strconv.Itoa(len(mascara))+" >>\nstream\n"+mascara+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{255, 0, 0, 255}) {
		t.Errorf("el estarcido no pinta el mosaico: %v", p)
	}
}

// Una imagen de estarcido pintada con un degradado lleva el degradado: de un
// color liso se lee sin expandir, como un fax, y de un degradado no, porque
// cada píxel que pinta es de su color. Aquí, de rojo a azul de izquierda a
// derecha.
func TestEstarcidoConDegradadoPintaElDegradado(t *testing.T) {
	mascara := strings.Repeat("\x00", 8) // 8×8 a 1 bit: todo ceros, todo pinta
	d, err := LeerPDF(pdfConContenido(t, "/Pattern cs /P0 scn 100 0 0 100 0 0 cm /Im0 Do",
		`/Resources << /Pattern << /P0 5 0 R >> /XObject << /Im0 6 0 R >> >>`,
		"<< /Type /Pattern /PatternType 2 /Shading << /ShadingType 2 /ColorSpace /DeviceRGB "+
			"/Coords [0 0 100 0] /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> "+
			"/Extend [true true] >> >>",
		"<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ImageMask true /BitsPerComponent 1 /Length "+
			strconv.Itoa(len(mascara))+" >>\nstream\n"+mascara+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if izq, der := img.RGBAAt(10, 50), img.RGBAAt(90, 50); izq.R < 200 || izq.B > 55 || der.B < 200 || der.R > 55 {
		t.Errorf("el estarcido no lleva el degradado: %v a la izquierda y %v a la derecha", izq, der)
	}
}

// Dos /SMask con el mismo /G y distinto /BC o /TR son dos máscaras: la caché
// no puede dar la primera para la segunda. /G solo pinta una esquina, así que
// en el centro la máscara es la luminosidad del fondo, pasada por /TR.
func TestMascarasConElMismoGrupoYOtroFondo(t *testing.T) {
	g := "1 g 0 0 5 5 re f"
	grupo := "<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] " +
		"/Group << /S /Transparency /CS /DeviceGray >> /Length " + strconv.Itoa(len(g)) + " >>\nstream\n" + g + "\nendstream"
	invertir := "<< /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >>"
	for _, caso := range []struct {
		nombre, segundo string
	}{
		{"bc", "/SMask << /S /Luminosity /G 5 0 R /BC [1] >>"},
		{"tr", "/SMask << /S /Luminosity /G 5 0 R /BC [0] /TR 6 0 R >>"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			d, err := LeerPDF(pdfConContenido(t,
				"q /A gs 0 0 1 rg 20 20 60 60 re f Q q /B gs 1 0 0 rg 20 20 60 60 re f Q",
				`/Resources << /ExtGState << /A << /SMask << /S /Luminosity /G 5 0 R /BC [0] >> >> /B << `+caso.segundo+` >> >> >>`,
				grupo, invertir))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{255, 0, 0, 255}) {
				t.Errorf("la segunda máscara reutilizó la primera y ocultó el rojo: %v", p)
			}
		})
	}
}

// Un JPEG 2000 con canal de opacidad propio (/SMaskInData 1) sustituye a la máscara
// suave del estado gráfico (§11.6.5.3), igual que /SMask; sin /SMaskInData, la máscara
// del estado sigue recortando la imagen.
func TestJPXConAlfaSustituyeMascaraDelEstado(t *testing.T) {
	jp2 := envolverJP2(fixtureJPX(t, "rgba.j2k"), cajaColr(16))
	blanco := color.RGBA{255, 255, 255, 255}
	g := "1 g 0 0 50 100 re f"
	grupo := "<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /CS /DeviceGray >> /Length " +
		strconv.Itoa(len(g)) + " >>\nstream\n" + g + "\nendstream"
	for _, c := range []struct {
		nombre, extra string
		derVisible    bool
	}{
		{"con SMaskInData 1 sustituye la del estado", "/SMaskInData 1", true},
		{"sin SMaskInData la del estado sigue recortando", "", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			im := "<< /Type /XObject /Subtype /Image /Width 21 /Height 15 " + c.extra +
				" /Filter /JPXDecode /Length " + strconv.Itoa(len(jp2)) + " >>\nstream\n" + string(jp2) + "\nendstream"
			d, err := LeerPDF(pdfConContenido(t, "/GS gs q 100 0 0 50 0 50 cm /Im Do Q 1 0 0 rg 0 0 100 40 re f",
				`/Resources << /ExtGState << /GS << /SMask << /S /Luminosity /G 5 0 R >> >> >> /XObject << /Im 6 0 R >> >>`,
				grupo, im))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			// En la mitad derecha (x=75, y=25), la máscara del estado vale 0 (oculta).
			p := img.RGBAAt(75, 25)
			if c.derVisible && p == blanco {
				t.Errorf("con %s la mitad derecha quedó oculta por la máscara del estado: %v", c.nombre, p)
			}
			if !c.derVisible && !cercaRGBA(p, blanco) {
				t.Errorf("con %s la mitad derecha no se ocultó: %v", c.nombre, p)
			}
			// Lo que se pinta después vuelve a llevar la máscara del estado.
			if a, b := img.RGBAAt(25, 80), img.RGBAAt(75, 80); !cercaRGBA(a, color.RGBA{255, 0, 0, 255}) || !cercaRGBA(b, blanco) {
				t.Errorf("tras la imagen la máscara del estado falló: izq=%v der=%v", a, b)
			}
		})
	}
}
