// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// conTresCapas es una página de 200×200 con las capas Rojo (5), Verde (6) y Azul (7, apagada);
// los objetos que se añaden empiezan en el 8.
func conTresCapas(t *testing.T, contenido, recursos, pagina string, objetos ...string) *PDFDoc {
	t.Helper()
	conDirectoriosFuentes(t)
	return reabrir(t, tresCapas(t, "/Order [5 0 R 6 0 R 7 0 R] /OFF [7 0 R]", contenido, recursos, pagina, objetos...))
}

func tresCapas(t *testing.T, config, contenido, recursos, pagina string, objetos ...string) []byte {
	t.Helper()
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R 6 0 R 7 0 R] /D << " + config + " >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << " + recursos + " >> " + pagina + " >>",
		flujoPDF("", []byte(contenido)),
		"<< /Type /OCG /Name (Rojo) >>", "<< /Type /OCG /Name (Verde) >>", "<< /Type /OCG /Name (Azul) >>",
	}, objetos...)
	return pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs)
}

const lasTres = "/Properties << /R 5 0 R /V 6 0 R /A 7 0 R >>"

func nombresDeCapas(d *PDFDoc) string {
	capas := d.CapasDelDocumento()
	out := make([]string, 0, len(capas))
	for _, c := range capas {
		s := strings.Repeat(">", c.Nivel) + c.Nombre
		if c.Grupo != "" {
			s = c.Grupo + "/" + s
		}
		if !c.Visible {
			s += "-"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func releido(t *testing.T, datos []byte, err error) *PDFDoc {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, datos)
}

func sePintaIgual(t *testing.T, que string, a, b *image.RGBA) {
	t.Helper()
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Errorf("%s: cambian %d píxeles", que, pixelesDistintos(a, b))
	}
}

// Lo que queda de una condición vale lo mismo que la de antes, estén como estén las otras capas.
func TestLaCondicionQueQuedaAlQuitarCapas(t *testing.T) {
	condiciones := make([]string, 0, 24)
	condiciones = append(condiciones,
		"5 0 R", "6 0 R",
		"<< /Type /OCMD /OCGs 5 0 R >>", "<< /Type /OCMD /OCGs [] >>", "<< /Type /OCMD /OCGs [] /VE [/Not 5 0 R 6 0 R] >>")
	for _, p := range []string{"", "/P /AnyOn", "/P /AllOn", "/P /AnyOff", "/P /AllOff"} {
		condiciones = append(condiciones, "<< /Type /OCMD "+p+" /OCGs [5 0 R 6 0 R 7 0 R] >>", "<< /Type /OCMD "+p+" /OCGs [5 0 R 6 0 R] >>")
	}
	for _, ve := range []string{
		"[/Not 5 0 R]", "[/And 5 0 R 6 0 R]", "[/Or 5 0 R 6 0 R]", "[/And 5 0 R [/Not 6 0 R] 7 0 R]", "[/Or [/And 5 0 R 6 0 R] [/Not [/Or 6 0 R 7 0 R]]]",
		"[/Not [/And 5 0 R 5 0 R]]", "[/Not 5 0 R 6 0 R]", // la segunda no es válida: decide la lista
	} {
		condiciones = append(condiciones, "<< /Type /OCMD /P /AllOff /OCGs [6 0 R 7 0 R] /VE "+ve+" >>")
	}
	d := conTresCapas(t, "", "", "", condiciones...)
	capas := []int{5, 6, 7}
	for k, texto := range condiciones {
		oc := pdfObj(pdfRef{Num: 8 + k})
		if k < 2 {
			oc = pdfRef{Num: 5 + k}
		}
		for reparto := range 27 { // cada capa se queda, se ve siempre o no se ve nunca
			c := nuevoCambioDeCapas(d)
			for i, n := 0, reparto; i < 3; i, n = i+1, n/3 {
				if n%3 > 0 {
					c.fijas[capas[i]] = n%3 == 1
				}
			}
			suerte := c.suerte(oc)
			for estados := range 8 {
				apagadas := map[int]bool{}
				for i, n := range capas {
					visible, fija := c.fijas[n]
					if fija && !visible || !fija && estados>>i&1 == 1 {
						apagadas[n] = true
					}
				}
				l := &lienzo{d: d, ocgApagados: apagadas}
				quiero := !l.ocOculto(oc)
				var sale bool
				switch suerte {
				case capaSiempre:
					sale = true
				case capaNunca:
				case capaComoEstaba:
					dict, _ := d.resolver(oc).(pdfDict)
					queda := oc
					if otra, hay := c.otros[identidadDe(dict)]; hay {
						queda = otra
						dict = otra
					}
					if s := string(serializarObjetoPDF(dict)); slices.ContainsFunc(capas, func(n int) bool {
						_, fija := c.fijas[n]
						return fija && strings.Contains(s, strconv.Itoa(n)+" 0 R")
					}) {
						t.Fatalf("%s con %v: sigue nombrando una que se va: %s", texto, c.fijas, s)
					}
					sale = !l.ocOculto(queda)
				}
				if sale != quiero {
					t.Fatalf("%s con %v fijas y %v apagadas: se ve %v y tenía que ser %v (suerte %d)", texto, c.fijas, apagadas, sale, quiero, suerte)
				}
			}
		}
	}
}

// Qué queda de cada contenido al borrar la capa Rojo.
func TestLoQueQuedaDeUnContenidoSinSuCapa(t *testing.T) {
	const letra = lasTres + " /Font << /F1 8 0 R /F2 11 0 R >> /XObject << /X 9 0 R /Y 10 0 R /I 13 0 R >> /ColorSpace << /C [/CalGray << /WhitePoint [1 1 1] >>] >>"
	for _, c := range []struct{ que, contenido, queda string }{
		{"un trazado", "/OC /R BDC 1 0 0 rg 0 0 9 9 re f EMC 5 5 9 9 re f", "1 0 0 rg 5 5 9 9 re f"},
		{"dentro de q…Q, ni el color", "/OC /R BDC q 1 0 0 rg 0 0 9 9 re f Q EMC 5 5 9 9 re f", "5 5 9 9 re f"},
		{"un q que se cierra fuera", "q /OC /R BDC q 1 w Q 2 w Q 3 w 1 1 m 2 2 l S EMC 4 w", "q 2 w Q 3 w 4 w"},
		{"otra capa se queda", "/OC /V BDC 1 w EMC /OC /R BDC 0 0 1 1 re f EMC", "/OC /V BDC 1 w EMC"},
		{"una marca dentro", "/OC /R BDC /P <</MCID 0>> BDC 0 0 1 1 re f EMC /X Do /P MP EMC 9 w", "9 w"},
		{"la capa dentro de una marca", "/P <</MCID 0>> BDC 1 w /OC /R BDC 0 0 1 1 re f EMC EMC", "/P <</MCID 0>> BDC 1 w EMC"},
		{"el recorte sigue", "/OC /R BDC 0 0 9 9 re W f 1 1 m 2 2 l S EMC 5 5 9 9 re f", "0 0 9 9 re W n 5 5 9 9 re f"},
		{"un trazado que empezó antes", "0 0 9 9 re /OC /R BDC 1 1 1 1 re f EMC 7 w", "0 0 9 9 re 1 1 1 1 re n 7 w"},
		{"un trazado que acaba detrás", "/OC /R BDC 0 0 9 9 re EMC f", "0 0 9 9 re f"},
		{"un texto entero", "/OC /R BDC BT /F1 10 Tf 3 Tc 5 6 Td 0 -12 TD (a) Tj 1 0 0 1 3 3 Tm T* (b) ' [(c) 5] TJ ET EMC 1 w", "3 Tc 12 TL 1 w"},
		{"la letra que sigue en uso", "/OC /R BDC BT /F1 10 Tf /F1 11 Tf (a) Tj ET EMC q /F1 9 Tf (b) Tj Q BT (A) Tj ET", "/F1 11 Tf q /F1 9 Tf (b) Tj Q BT (A) Tj ET"},
		{"la que se usa dentro de un q…Q", "/OC /R BDC /F1 10 Tf EMC q BT (A) Tj ET Q /F1 9 Tf", "/F1 10 Tf q BT (A) Tj ET Q /F1 9 Tf"},
		{"la que se acaba con su q", "q /OC /R BDC /F1 10 Tf EMC Q BT (A) Tj ET", "q Q BT (A) Tj ET"},
		{"la que hereda un formulario", "/OC /R BDC /F1 10 Tf EMC /X Do", "/F1 10 Tf /X Do"},
		{"las comillas fijan los espacios", "/OC /R BDC BT 2 3 (a) \" ET EMC 1 w", "2 Tw 3 Tc 1 w"},
		{"en mitad de una línea", "BT /F1 10 Tf (A) Tj /OC /R BDC (AA) Tj EMC (A) Tj ET", "BT /F1 10 Tf (A) Tj [-1200.00] TJ (A) Tj ET"},
		{"con ajustes", "BT /F1 10 Tf /OC /R BDC [(A) 100 (A) -50] TJ EMC (A) Tj ET", "BT /F1 10 Tf [-1150.00] TJ (A) Tj ET"},
		{"con espacios y escala", "BT /F1 10 Tf 1 Tc 200 Tz q 5 Tc Q /OC /R BDC (AA) Tj EMC (A) Tj ET", "BT /F1 10 Tf 1 Tc 200 Tz q 5 Tc Q [-1400.00] TJ (A) Tj ET"},
		{"las comillas en mitad", "BT /F1 10 Tf /OC /R BDC 0 1 (A) \" 0 -5 Td (A) ' EMC (A) Tj ET", "BT /F1 10 Tf 0 Tw 1 Tc T* [-700.00] TJ 0 -5 Td T* [-700.00] TJ (A) Tj ET"},
		{"un ET que cierra uno de fuera", "BT /F1 1 Tf /OC /R BDC (A) Tj ET 0 0 1 1 re f EMC 1 w", "BT /F1 1 Tf [-600.00] TJ ET 1 w"},
		{"un BT que se cierra fuera", "/OC /R BDC BT 1 1 Td EMC (A) Tj ET", "BT 1 1 Td (A) Tj ET"},
		{"imágenes, degradados y formularios", "/OC /R BDC BI /W 1 /H 1 /BPC 8 /CS /G ID x EI /X Do /S sh EMC /Y Do", "/Y Do"},
		{"sin cerrar, hasta el final", "1 w /OC /R BDC 0 0 1 1 re f q 2 w", "1 w q 2 w"},
		{"sin cerrar y con lo de detrás ilegible", "1 w /OC /R BDC 0 0 1 1 re f BI /W 1 ID 0 0 5 5 re f", "1 w"},
		{"un objeto que es de la capa", "/Y Do 3 w /Z Do", "3 w /Z Do"},
		{"el recorte par", "/OC /R BDC 0 0 9 9 re W* f EMC 1 w", "0 0 9 9 re W* n 1 w"},
		{"la letra que solo mide el hueco", "BT /OC /R BDC /F1 10 Tf (A) Tj EMC /F1 12 Tf (A) Tj ET", "BT /F1 10 Tf [-600.00] TJ /F1 12 Tf (A) Tj ET"},
		{"la letra y un q…Q que no escribe", "/OC /R BDC /F1 10 Tf EMC q 1 w Q 2 w", "q 1 w Q 2 w"},
		{"la letra y una imagen", "/OC /R BDC /F1 10 Tf EMC /I Do /NoEsta Do", "/I Do /NoEsta Do"},
		{"un texto entero y otro que sigue fuera", "/OC /R BDC BT 1 1 Td (a) Tj ET BT 2 2 Td EMC (A) Tj ET", "BT 2 2 Td (A) Tj ET"},
		{"un salto con interlineado que sigue", "BT /F1 10 Tf /OC /R BDC 0 -12 TD EMC (A) Tj ET", "BT /F1 10 Tf 0 -12 TD (A) Tj ET"},
		{"nada que saltar", "BT /F1 0 Tf /OC /R BDC (A) Tj EMC /F1 9 Tf /OC /R BDC () Tj EMC (A) Tj ET", "BT /F1 0 Tf /F1 9 Tf (A) Tj ET"},
		{"los espacios que dejaron unas comillas", "BT /F1 10 Tf 0 1 (A) \" /OC /R BDC (A) Tj EMC (A) Tj ET", "BT /F1 10 Tf 0 1 (A) \" [-700.00] TJ (A) Tj ET"},
		{"en vertical", "BT /F2 10 Tf 50 Tz /OC /R BDC <00010002> Tj EMC <0001> Tj ET", "BT /F2 10 Tf 50 Tz [2000.00] TJ <0001> Tj ET"},
		{"las marcas de lo que se queda", "/P <</MCID 0>> BDC 1 w EMC /OC /V BDC 0 0 1 1 re f EMC /OC /R BDC 1 w EMC", "/P <</MCID 0>> BDC 1 w EMC /OC /V BDC 0 0 1 1 re f EMC 1 w"},
	} {
		d := conTresCapas(t, c.contenido, letra, "",
			"<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>",
			flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 9 9]", []byte("0 0 1 1 re f")),
			flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 9 9] /OC 5 0 R", []byte("0 0 1 1 re f")),
			"<< /Type /Font /Subtype /Type0 /BaseFont /Vertical /Encoding /Identity-V /DescendantFonts [12 0 R] >>",
			"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Vertical /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 1000 >>",
			// Una imagen no es un contenido: que no se lea no estorba.
			flujoPDF("/Subtype /Image /Width 1 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceGray /Filter /FlateDecode", []byte("no es flate")))
		if c.que == "imágenes, degradados y formularios" {
			d = conTresCapas(t, c.contenido, letra, "", "null", flujoPDF("/Subtype /Form /BBox [0 0 9 9]", nil), flujoPDF("/Subtype /Form /BBox [0 0 9 9]", nil))
		}
		datos, err := BorrarCapasPDF(d, []int{5})
		s := releido(t, datos, err)
		if queda := strings.Join(strings.Fields(contenidoDeLaPrimera(t, s)), " "); queda != c.queda {
			t.Errorf("%s:\n queda %s\nquería %s", c.que, queda, c.queda)
		}
		if n := nombresDeCapas(s); n != "Verde Azul-" {
			t.Errorf("%s: capas %s", c.que, n)
		}
	}
}

const muchasCapas = `0.9 g 0 0 200 200 re f
/OC /R BDC 1 0 0 rg 10 10 60 60 re f EMC 20 80 30 30 re f
/OC /V BDC q 0 1 0 rg 1 0 0 1 20 20 cm 10 10 60 60 re f Q /OC /R BDC 0 0 1 RG 5 w 100 10 m 180 90 l S EMC EMC
BT /F1 18 Tf 10 150 Td 0 g (Uno ) Tj /OC /R BDC (dos ) Tj EMC (tres ) Tj /OC /A BDC (cuatro ) Tj EMC (cinco) Tj ET
/OC /C BDC 0 0.5 0.5 rg 120 120 40 40 re f EMC
/OC /D BDC 0.5 0 0.5 rg 160 120 30 40 re f EMC
/X Do /Y Do /OC /A BDC 0.2 0.2 0.2 rg 90 90 50 50 re f EMC 5 100 9 9 re f`

func docMuchasCapas(t *testing.T) *PDFDoc {
	return conTresCapas(t, muchasCapas,
		"/Properties << /R 5 0 R /V 6 0 R /A 7 0 R /C 8 0 R /D 9 0 R >> /Font << /F1 10 0 R >> /XObject << /X 11 0 R /Y 12 0 R >>",
		"/Annots [13 0 R 14 0 R]",
		"<< /Type /OCMD /P /AllOn /OCGs [5 0 R 6 0 R] >>",
		"<< /Type /OCMD /VE [/Or [/Not 5 0 R] 7 0 R] /OCGs [6 0 R] >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		// Sin /Resources: las capas las nombra la página.
		flujoPDF("/Subtype /Form /BBox [0 0 200 200]", []byte("/OC /R BDC 1 1 0 rg 100 170 20 20 re f EMC 0 1 1 rg 130 170 20 20 re f")),
		flujoPDF("/Subtype /Form /BBox [0 0 200 200] /OC 8 0 R", []byte("1 0 1 rg 160 170 20 20 re f")),
		"<< /Type /Annot /Subtype /Square /Rect [2 2 30 30] /C [1 0 0] /OC 5 0 R /AP << /N 15 0 R >> >>",
		"<< /Type /Annot /Subtype /Square /Rect [40 2 70 30] /C [1 0 0] /OC 7 0 R /AP << /N 15 0 R >> >>",
		flujoPDF("/Subtype /Form /BBox [0 0 28 28]", []byte("0.3 g 3 3 20 20 re f")))
}

// Borrar una capa se ve como apagarla; aplanar no cambia lo que se ve; y juntar, como tener las
// dos como la que queda.
func TestCambiarLasCapasSeVeComoToca(t *testing.T) {
	combinaciones := [][]int{{}, {5}, {6}, {7}, {5, 6}, {5, 7}, {6, 7}, {5, 6, 7}}
	for _, visibles := range combinaciones {
		datos, err := CambiarCapasPDF(docMuchasCapas(t), visibles)
		d := releido(t, datos, err)
		plano, err := AplanarCapasPDF(d)
		p := releido(t, plano, err)
		sePintaIgual(t, fmt.Sprintf("aplanado con %v", visibles), pintada(t, d, 0), pintada(t, p, 0))
		if p.catalogo()["OCProperties"] != nil || bytes.Contains(plano, []byte("/OCG")) || bytes.Contains(plano, []byte("/OC ")) {
			t.Errorf("aplanado con %v: quedan capas", visibles)
		}
		for _, fuera := range combinaciones[1:] {
			apagada := slices.DeleteFunc(slices.Clone(visibles), func(n int) bool { return slices.Contains(fuera, n) })
			como, err := CambiarCapasPDF(docMuchasCapas(t), apagada)
			c := releido(t, como, err)
			sin, err := BorrarCapasPDF(d, fuera)
			s := releido(t, sin, err)
			sePintaIgual(t, fmt.Sprintf("sin %v, con %v", fuera, visibles), pintada(t, c, 0), pintada(t, s, 0))
			if n := len(s.CapasDelDocumento()); n != 3-len(fuera) {
				t.Errorf("sin %v quedan %d capas", fuera, n)
			}
		}
		// Todo lo de la 5 pasa a la 6: se ve lo que diga la 6.
		juntas := slices.DeleteFunc(slices.Clone(visibles), func(n int) bool { return n == 5 })
		if slices.Contains(visibles, 6) {
			juntas = append(juntas, 5)
		}
		como, err := CambiarCapasPDF(docMuchasCapas(t), juntas)
		c := releido(t, como, err)
		una, err := JuntarCapasPDF(d, []int{5, 6}, 6)
		j := releido(t, una, err)
		sePintaIgual(t, fmt.Sprintf("juntas con %v", visibles), pintada(t, c, 0), pintada(t, j, 0))
		if n := strings.ReplaceAll(nombresDeCapas(j), "-", ""); n != "Verde Azul" {
			t.Errorf("juntas quedan %s", n)
		}
	}
}

// Al aplanar se quitan las marcas de las capas y ninguna otra: con las del texto se irían sus
// etiquetas de accesibilidad.
func TestAplanarDejaLasOtrasMarcas(t *testing.T) {
	d := conTresCapas(t, "/P <</MCID 0>> BDC /OC /R BDC 1 w EMC EMC /Artifact BMC 2 w EMC /OC /A BDC 0 0 1 1 re f EMC /Span /R BDC 3 w EMC", lasTres, "")
	datos, err := AplanarCapasPDF(d)
	s := releido(t, datos, err)
	const quiero = "/P <</MCID 0>> BDC 1 w EMC /Artifact BMC 2 w EMC /Span /R BDC 3 w EMC"
	if queda := strings.Join(strings.Fields(contenidoDeLaPrimera(t, s)), " "); queda != quiero {
		t.Errorf("queda %s", queda)
	}
}

// Lo de una capa puede estar en cualquier cosa que se dibuje, no solo en la página. Cada una dice
// qué capa es con sus propios recursos, y si no los trae, con los de la página.
func TestLoDeUnaCapaDentroDeLoQueSeDibuja(t *testing.T) {
	const suyos = "/Resources << /Properties << /R 6 0 R /Q 5 0 R >> >>"
	marcado := func(cual, que string) []byte { return []byte("/OC /" + cual + " BDC (" + que + ") Tj EMC 1 w") }
	d := conTresCapas(t, "/OC /R BDC q /C cs 1 sc 0 0 1 1 re f /D cs 0 0 1 1 re f Q EMC BI /W 1 /H 1 /BPC 8 /CS /C ID x EI",
		lasTres+" /Pattern << /P1 8 0 R >> /ExtGState << /G1 << /SMask << /S /Alpha /G 9 0 R >> >> >> /Font << /T1 10 0 R /T2 11 0 R >> /XObject << /F 14 0 R /I 15 0 R >>"+
			" /ColorSpace << /C [/Indexed /DeviceGray 0 <00>] /D [/Indexed /DeviceRGB 0 <000000>] >>",
		"/Annots [16 0 R 17 0 R]",
		flujoPDF("/PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 9 9] /XStep 9 /YStep 9 "+suyos, append(marcado("Q", "secreto1"), marcado("R", " visto1")...)),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Group << /S /Transparency >> "+suyos, append(marcado("Q", "secreto2"), marcado("R", " visto2")...)),
		"<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [1 0 0 1 0 0] /CharProcs << /a 12 0 R >> "+suyos+" >>",
		"<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [1 0 0 1 0 0] /CharProcs << /a 13 0 R >> >>",
		flujoPDF(suyos, append(marcado("Q", "secreto3"), marcado("R", " visto3")...)),
		flujoPDF("", append(marcado("R", "secreto4"), marcado("V", " visto4")...)),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Resources << /Properties << /R 6 0 R >> /XObject << /H 18 0 R >> >>", []byte("/H Do")),
		flujoPDF("/Subtype /Image /Width 1 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceGray /Filter /FlateDecode", []byte("no es flate")),
		"<< /Type /Annot /Subtype /Stamp /Rect [0 0 9 9] /AP << /N 19 0 R >> >>",
		"<< /Type /Annot /Subtype /Widget /FT /Btn /Rect [0 0 9 9] /AS /Si /AP << /N << /Si 20 0 R /Off 21 0 R >> >> >>",
		// Sin recursos suyos, los de la página y no los de quien lo dibuja.
		flujoPDF("/Subtype /Form /BBox [0 0 9 9]", append(marcado("R", "secreto5"), marcado("V", " visto5")...)),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] "+suyos, append(marcado("Q", "secreto6"), marcado("R", " visto6")...)),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] "+suyos, append(marcado("Q", "secreto7"), marcado("R", " visto7")...)),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] "+suyos, append(marcado("Q", "secreto8"), marcado("R", " visto8")...)))
	datos, err := BorrarCapasPDF(d, []int{5})
	s := releido(t, datos, err)
	todo := string(datos)
	for num := range s.xref {
		if st, ok := s.resolver(pdfRef{Num: num}).(*pdfStream); ok {
			claro, _ := s.datosDeFlujo(st)
			todo += string(claro)
		}
	}
	for i := 1; i <= 8; i++ {
		if n := strconv.Itoa(i); strings.Contains(todo, "secreto"+n) || !strings.Contains(todo, "visto"+n) {
			t.Errorf("el %d: queda el secreto (%v) o falta lo demás", i, strings.Contains(todo, "secreto"+n))
		}
	}
	r, _ := s.resolver(s.paginas[0].dict["Resources"]).(pdfDict)
	if cs, _ := s.resolver(r["ColorSpace"]).(pdfDict); cs["C"] == nil || cs["D"] != nil {
		t.Errorf("el color de la imagen en línea y el que ya no usa nadie: %v", cs)
	}
}

// En vertical, lo que una capa apagada o quitada se salta va hacia abajo.
func TestUnaCapaEnMitadDeUnTextoVertical(t *testing.T) {
	const contenido = "BT /F2 20 Tf 100 180 Td (ab) Tj /OC /R BDC (cd) Tj EMC (ef) Tj ET"
	objetos := []string{
		"<< /Type /Font /Subtype /Type0 /BaseFont /MSung-Light /Encoding /ETen-B5-V /DescendantFonts [9 0 R] >>",
		"<< /Type /Font /Subtype /CIDFontType0 /BaseFont /MSung-Light /CIDSystemInfo << /Registry (Adobe) /Ordering (CNS1) /Supplement 0 >> /DW 1000 >>",
	}
	const recursos = lasTres + " /Font << /F2 8 0 R >>"
	d := conTresCapas(t, contenido, recursos, "", objetos...)
	datos, err := CambiarCapasPDF(d, []int{6, 7})
	apagada := releido(t, datos, err)
	datos, err = BorrarCapasPDF(d, []int{5})
	borrada := releido(t, datos, err)
	salto := conTresCapas(t, "BT /F2 20 Tf 100 180 Td (ab) Tj 0 -40 Td 0 -40 Td (ef) Tj ET", recursos, "", objetos...)
	quiero := pintada(t, salto, 0)
	sePintaIgual(t, "apagada", quiero, pintada(t, apagada, 0))
	sePintaIgual(t, "borrada", quiero, pintada(t, borrada, 0))
	if pixelesDistintos(quiero, pintada(t, d, 0)) == 0 {
		t.Error("con la capa encendida se ve lo mismo: la prueba no mira nada")
	}
}

// Lo que se quita sale del fichero, con los recursos que solo usaba él.
func TestLoBorradoConSuCapaNoSeQuedaEnElFichero(t *testing.T) {
	d := conTresCapas(t,
		"/OC /R BDC BT /F1 9 Tf (secreto) Tj ET /X Do /Com Do /GS gs /P1 scn EMC BT /F2 9 Tf (abierto) Tj ET /Com Do /Fm Do",
		"/Properties << /R 5 0 R /V 6 0 R >> /Font << /F1 8 0 R /F2 9 0 R >> /XObject << /X 10 0 R /Com 11 0 R /Fm 12 0 R /Suelto 13 0 R >> /ExtGState << /GS 14 0 R >>", "",
		"<< /Type /Font /Subtype /Type1 /BaseFont /SoloDeLaCapa >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Marca (EquisSecreta)", []byte("0 0 1 1 re f")),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Marca (Compartido)", []byte("0 0 1 1 re f")),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Marca (Formulario) /Resources << /Properties << /Q 5 0 R >> /XObject << /Z 15 0 R /W 16 0 R >> >>", []byte("/OC /Q BDC (otrosecreto) Tj /Z Do EMC /W Do")),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Marca (Suelto) /Resources << /Properties << /Q 5 0 R >> >>", []byte("/OC /Q BDC (tercersecreto) Tj EMC 3 w")),
		"<< /Type /ExtGState /LW 7 >>",
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Marca (ZetaSecreta)", []byte("0 0 1 1 re f")),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Marca (Doble)", []byte("0 0 1 1 re f")))
	datos, err := BorrarCapasPDF(d, []int{5})
	s := releido(t, datos, err)
	todo := string(datos)
	for num := range s.xref {
		if st, ok := s.resolver(pdfRef{Num: num}).(*pdfStream); ok {
			claro, _ := s.datosDeFlujo(st)
			todo += string(claro)
		}
	}
	for _, x := range []string{"secreto", "SoloDeLaCapa", "EquisSecreta", "ZetaSecreta", "Rojo"} {
		if strings.Contains(todo, x) {
			t.Errorf("sigue en el fichero: %s", x)
		}
	}
	for _, x := range []string{"abierto", "Helvetica", "Compartido", "Formulario", "Doble", "Suelto", "3 w", "Verde", "/LW 7"} {
		if !strings.Contains(todo, x) {
			t.Errorf("se ha perdido: %s", x)
		}
	}
}

// Un recurso que comparten dos páginas solo se va si no lo usa ninguna, y los del formulario se
// quedan siempre: los nombra cada campo.
func TestLosRecursosQueOtroUsaSeQuedan(t *testing.T) {
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [] /DR << /Font 9 0 R >> >> /OCProperties << /OCGs [5 0 R] /D << >> >> >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 99 99] /Resources << /Properties << /R 5 0 R >> /XObject 8 0 R /Font 9 0 R >> >>",
		"<< /Type /Page /Parent 2 0 R /Contents 6 0 R >>",
		"<< /Type /Page /Parent 2 0 R /Contents 7 0 R >>",
		"<< /Type /OCG /Name (Rojo) >>",
		flujoPDF("", []byte("/OC /R BDC /X Do /Y Do /F1 9 Tf EMC")),
		flujoPDF("", []byte("/Y Do")),
		"<< /X 10 0 R /Y 11 0 R >>",
		"<< /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >>",
		flujoPDF("/Subtype /Form /BBox [0 0 9 9]", nil),
		flujoPDF("/Subtype /Form /BBox [0 0 9 9]", nil),
	}
	datos, err := BorrarCapasPDF(reabrir(t, pdfMinimo(t, "<< /Size 12 /Root 1 0 R >>", objs)), []int{5})
	d := releido(t, datos, err)
	r, _ := d.resolver(d.paginas[1].dict["Resources"]).(pdfDict)
	x, _ := d.resolver(r["XObject"]).(pdfDict)
	f, _ := d.resolver(r["Font"]).(pdfDict)
	if x["X"] != nil || x["Y"] == nil || f["F1"] == nil || d.capas() != nil {
		t.Errorf("recursos %v %v, capas %v", x, f, d.capas())
	}
}

func TestLoQueSeBorraConUnaCapaFueraDelContenido(t *testing.T) {
	// La marca 0 se queda sin nada que pintar, y la 1 también está fuera de la capa.
	d := conTresCapas(t, "/P <</MCID 0>> BDC 1 w /OC /R BDC 0 0 1 1 re f EMC 2 w EMC /OC /R BDC /P <</MCID 1>> BDC 1 1 1 1 re f EMC EMC /P <</MCID 1>> BDC 0 0 1 1 re f EMC /OC /R BDC /P <</MCID 2>> BDC 1 1 1 1 re f EMC EMC /P <</MCID 3>> BDC /OC /R BDC 0 0 1 1 re f EMC 0 0 1 1 re f EMC",
		lasTres, "/StructParents 0 /Annots [8 0 R 9 0 R 10 0 R 11 0 R]",
		"<< /Type /Annot /Subtype /Text /Rect [0 0 9 9] /Contents (notasecreta) /OC 5 0 R /Popup 9 0 R >>",
		"<< /Type /Annot /Subtype /Popup /Rect [0 0 9 9] /Parent 8 0 R >>",
		"<< /Type /Annot /Subtype /Text /Rect [0 0 9 9] /Contents (respuesta) /IRT 8 0 R /RT /Group >>",
		"<< /Type /Annot /Subtype /Text /Rect [0 0 9 9] /Contents (otranota) /OC 6 0 R >>",
		"<< /Type /StructTreeRoot /K [13 0 R 14 0 R 15 0 R 16 0 R] /ParentTree << /Nums [0 [13 0 R 14 0 R 15 0 R 16 0 R]] >> >>",
		"<< /S /P /P 12 0 R /Pg 3 0 R /K 0 /ActualText (primeroculto) >>",
		"<< /S /P /P 12 0 R /Pg 3 0 R /K 1 /ActualText (segundovisto) >>",
		"<< /S /P /P 12 0 R /Pg 3 0 R /K << /Type /MCR /MCID 2 >> /ActualText (terceroculto) >>",
		"<< /S /P /P 12 0 R /Pg 3 0 R /K 3 /ActualText (cuartovisto) >>")
	raiz := d.catalogo()
	raiz["StructTreeRoot"] = pdfRef{Num: 12}
	datos, err := BorrarCapasPDF(d, []int{5})
	s := releido(t, datos, err)
	for _, x := range []string{"notasecreta", "respuesta", "primeroculto", "terceroculto"} {
		if bytes.Contains(datos, []byte(x)) {
			t.Errorf("sigue en el fichero: %s", x)
		}
	}
	if a := anotacionesDe(s); len(a) != 1 || !bytes.Contains(datos, []byte("otranota")) {
		t.Errorf("anotaciones: %v", a)
	}
	arbol := s.arbolDeEtiquetas()
	var padres []string
	s.recorrerArbol(arbol["ParentTree"], "Nums", func(_, v pdfObj) {
		lista, _ := s.resolver(v).(pdfArray)
		for _, x := range lista {
			e, _ := s.resolver(x).(pdfDict)
			txt, _ := e["ActualText"].(pdfString)
			padres = append(padres, string(txt))
		}
	})
	if quiero := []string{"", "segundovisto", "", "cuartovisto"}; !slices.Equal(padres, quiero) {
		t.Errorf("padres de cada marca: %q", padres)
	}
	if k, _ := s.resolver(arbol["K"]).(pdfArray); len(k) != 2 {
		t.Errorf("quedan %d etiquetas", len(k))
	}
}

func TestLaListaDeCapas(t *testing.T) {
	const anidada = "/Order [6 0 R [5 0 R] [(Grupo) 7 0 R]]"
	for _, c := range []struct{ que, config, antes, sinRojo, sinVerde, sinAzul, abajo string }{
		{"seguidas", "/Order [7 0 R 5 0 R 6 0 R]", "Azul Rojo Verde", "Azul Verde", "Azul Rojo", "Rojo Verde", "Azul Verde Rojo"},
		{"sin lista", "", "Rojo Verde Azul", "Verde Azul", "Rojo Azul", "Rojo Verde", "Verde Rojo Azul"},
		{"una sin poner", "/Order [6 0 R 5 0 R]", "Verde Rojo Azul", "Verde Azul", "Rojo Azul", "Verde Rojo", "Verde Azul Rojo"},
		{"anidada", anidada, "Verde >Rojo Grupo/Azul", "Verde Grupo/Azul", "Rojo Grupo/Azul", "Verde >Rojo", "no"},
		{"con lo suyo colgando", "/Order [5 0 R [6 0 R] 7 0 R]", "Rojo >Verde Azul", "Verde Azul", "Rojo Azul", "Rojo >Verde", "Azul Rojo >Verde"},
		{"dentro de un título", "/Order [[(Uno) 5 0 R 6 0 R] 7 0 R]", "Uno/Rojo Uno/Verde Azul", "Uno/Verde Azul", "Uno/Rojo Azul", "Uno/Rojo Uno/Verde", "Uno/Verde Uno/Rojo Azul"},
	} {
		d := reabrir(t, tresCapas(t, c.config, "", lasTres, ""))
		if n := nombresDeCapas(d); n != c.antes {
			t.Errorf("%s: %s", c.que, n)
		}
		for i, quiero := range []string{c.sinRojo, c.sinVerde, c.sinAzul} {
			datos, err := BorrarCapasPDF(d, []int{5 + i})
			if n := nombresDeCapas(releido(t, datos, err)); n != quiero {
				t.Errorf("%s sin la %d: %s, quería %s", c.que, 5+i, n, quiero)
			}
		}
		for _, x := range d.CapasDelDocumento() {
			_, sube := MoverCapaPDF(d, x.ID, -1)
			_, baja := MoverCapaPDF(d, x.ID, 1)
			if x.Sube != (sube == nil) || x.Baja != (baja == nil) {
				t.Errorf("%s: %s dice que sube %v y baja %v, y no es así", c.que, x.Nombre, x.Sube, x.Baja)
			}
		}
		datos, err := MoverCapaPDF(d, 5, 1)
		if err != nil {
			if c.abajo != "no" {
				t.Errorf("%s: %v", c.que, err)
			}
			continue
		}
		m := reabrir(t, datos)
		if n := nombresDeCapas(m); n != c.abajo || !bytes.HasPrefix(datos, d.buf) {
			t.Errorf("%s, bajada: %s, quería %s", c.que, n, c.abajo)
		}
		if datos, err = MoverCapaPDF(m, 5, -1); err != nil || nombresDeCapas(reabrir(t, datos)) != c.antes {
			t.Errorf("%s, subida otra vez: %v", c.que, err)
		}
	}
	d := reabrir(t, tresCapas(t, "/Order [[(Uno) 5 0 R 6 0 R] 7 0 R]", "", lasTres, ""))
	if _, err := MoverCapaPDF(d, 5, -1); err == nil {
		t.Error("la primera de un grupo ha pasado por delante de su título")
	}
}

// Lo que colgaba de una capa que se va se queda en su sitio, y un título sin capas se va.
func TestElOrdenAlQuitarUnaCapa(t *testing.T) {
	for _, c := range []struct{ orden, queda string }{
		{"[7 0 R 5 0 R [6 0 R]]", "[A V]"},
		{"[7 0 R 5 0 R [(Uno) 6 0 R]]", "[A [(Uno) V]]"},
		{"[7 0 R [(Uno) 5 0 R] 6 0 R]", "[A V]"},
		{"[7 0 R [5 0 R] 6 0 R]", "[A V]"},
		{"[7 0 R 5 0 R [6 0 R] [(Dos) 6 0 R]]", "[A V [(Dos) V]]"},
		{"[5 0 R [7 0 R [6 0 R]]]", "[A [V]]"},
	} {
		datos, err := BorrarCapasPDF(reabrir(t, tresCapas(t, "/Order "+c.orden, "", lasTres, "")), []int{5})
		s := releido(t, datos, err)
		def, _ := s.resolver(s.capas()["D"]).(pdfDict)
		sale := strings.Join(strings.Fields(string(serializarObjetoPDF(def["Order"]))), " ")
		for _, x := range s.CapasDelDocumento() {
			sale = strings.ReplaceAll(sale, strconv.Itoa(x.ID)+" 0 R", x.Nombre[:1])
		}
		if sale != c.queda {
			t.Errorf("%s: %s, quería %s", c.orden, sale, c.queda)
		}
	}
}

// Al juntar, la que queda no se apropia de lo que decían las listas de la otra.
func TestLaQueQuedaAlJuntarSigueComoEstaba(t *testing.T) {
	const listas = "/OFF [5 0 R] /ON [5 0 R 7 0 R] /Locked [5 0 R] /RBGroups [[5 0 R 7 0 R]] /AS [<< /Event /Print /Category [/Print] /OCGs [5 0 R 7 0 R] >>]"
	doc := tresCapas(t, listas, "", lasTres, "")
	doc = bytes.Replace(doc, []byte("/OCProperties << "), []byte("/OCProperties << /Configs [<< "+listas+" >>] "), 1)
	datos, err := JuntarCapasPDF(reabrir(t, doc), []int{5}, 6)
	s := releido(t, datos, err)
	def, _ := s.resolver(s.capas()["D"]).(pdfDict)
	configs := arrayResuelto(s, s.capas()["Configs"])
	if len(configs) != 1 {
		t.Fatalf("configuraciones: %v", configs)
	}
	otra, _ := s.resolver(configs[0]).(pdfDict)
	var azul string
	for _, x := range s.CapasDelDocumento() {
		if x.Nombre == "Azul" {
			azul = strconv.Itoa(x.ID) + " 0 R"
		}
	}
	for que, conf := range map[string]pdfDict{"la de siempre": def, "la otra": otra} {
		for k, quiero := range map[pdfName]string{
			"OFF": "[]", "ON": "[" + azul + "]", "Locked": "[]", "RBGroups": "[[" + azul + "]]",
			"AS": "[<</Category [/Print] /Event /Print /OCGs [" + azul + "]>>]",
		} {
			if sale := strings.Join(strings.Fields(string(serializarObjetoPDF(conf[k]))), ""); sale != strings.ReplaceAll(quiero, " ", "") {
				t.Errorf("%s, /%s: %s, quería %s", que, k, sale, quiero)
			}
		}
	}
}

// Sobre un documento firmado se pregunta antes, y dicho que sí, se hace.
func TestLasCapasDeUnDocumentoFirmado(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	doc := tresCapas(t, "/Order [5 0 R 6 0 R 7 0 R]", "/OC /R BDC 0 0 1 1 re f EMC", lasTres, "")
	firmado, err := FirmarIncrementalPDF(reabrir(t, doc), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	for que, hacer := range map[string]func(*PDFDoc) ([]byte, error){
		"borrar":  func(d *PDFDoc) ([]byte, error) { return BorrarCapasPDF(d, []int{5}) },
		"juntar":  func(d *PDFDoc) ([]byte, error) { return JuntarCapasPDF(d, []int{5}, 6) },
		"aplanar": AplanarCapasPDF,
	} {
		if out, err := hacer(reabrir(t, firmado)); !errors.Is(err, ErrInvalidaFirmas) || out != nil {
			t.Errorf("%s: no pregunta (%v)", que, err)
		}
		d := reabrir(t, firmado)
		d.PermitirInvalidarFirmas()
		if out, err := hacer(d); err != nil || len(reabrir(t, out).CapasDelDocumento()) == 3 {
			t.Errorf("%s: dicho que sí, %v", que, err)
		}
	}
	// Cambiarle el nombre va anexado: la firma vale, y solo una certificación pregunta.
	out, err := RenombrarCapaPDF(reabrir(t, firmado), 5, "Otra")
	if err != nil {
		t.Fatal(err)
	}
	conservaLaFirma(t, "renombrar", firmado, out)
	certificado, err := FirmarIncrementalPDF(reabrir(t, doc), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana", Bloquear: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RenombrarCapaPDF(reabrir(t, certificado), 5, "Otra"); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("tras una certificación no pregunta: %v", err)
	}
}

func TestLasOtrasListasDeCapas(t *testing.T) {
	d := reabrir(t, tresCapas(t, "/ON [5 0 R] /OFF [5 0 R 7 0 R] /Locked [5 0 R 6 0 R] /RBGroups [[5 0 R 6 0 R] [5 0 R]] /AS [<< /Event /Print /Category [/Print] /OCGs [5 0 R 6 0 R] >>]", "", lasTres, ""))
	if c := d.CapasDelDocumento(); !c[0].Bloqueada || !c[1].Bloqueada || c[2].Bloqueada {
		t.Errorf("bloqueadas: %+v", c)
	}
	datos, err := BorrarCapasPDF(d, []int{5})
	s := releido(t, datos, err)
	def, _ := s.resolver(s.capas()["D"]).(pdfDict)
	num := func(nombre string) string {
		for _, c := range s.CapasDelDocumento() {
			if c.Nombre == nombre {
				return strconv.Itoa(c.ID) + " 0 R"
			}
		}
		return ""
	}
	verde, azul := num("Verde"), num("Azul")
	for k, quiero := range map[pdfName]string{
		"ON": "[]", "OFF": "[" + azul + "]", "Locked": "[" + verde + "]", "RBGroups": "[[" + verde + "]]",
		"AS": "[<</Category [/Print] /Event /Print /OCGs [" + verde + "]>>]",
	} {
		if sale := strings.Join(strings.Fields(string(serializarObjetoPDF(def[k]))), " "); strings.ReplaceAll(sale, " ", "") != strings.ReplaceAll(quiero, " ", "") {
			t.Errorf("/%s: %s, quería %s", k, sale, quiero)
		}
	}
	// Una acción que las enciende y apaga no puede nombrar dos veces la que queda.
	d = conTresCapas(t, "", lasTres, "/AA << /O << /S /SetOCGState /State [/Toggle 5 0 R 6 0 R /ON 7 0 R 6 0 R] >> >>")
	datos, err = JuntarCapasPDF(d, []int{5}, 6)
	s = releido(t, datos, err)
	verde, azul = num("Verde"), num("Azul")
	aa, _ := s.resolver(s.paginas[0].dict["AA"]).(pdfDict)
	accion, _ := s.resolver(aa["O"]).(pdfDict)
	if sale := string(serializarObjetoPDF(accion["State"])); strings.Join(strings.Fields(sale), " ") != "[/Toggle "+verde+" /ON "+azul+" "+verde+"]" {
		t.Errorf("la acción: %s (verde %s, azul %s)", sale, verde, azul)
	}
}

// El documento abierto no cambia al sacar de él otro: el dispositivo sigue con el mismo.
func TestCambiarLasCapasNoTocaElDocumentoAbierto(t *testing.T) {
	const listas = "/ON [5 0 R] /OFF [7 0 R] /Locked [5 0 R 6 0 R] /RBGroups [[5 0 R 6 0 R]] /Order [6 0 R [5 0 R 7 0 R]] " +
		"/AS [<< /Event /Print /Category [/Print] /OCGs [5 0 R 6 0 R] >>]"
	doc := tresCapas(t, listas, "/P << /MCID 0 >> BDC /OC /R BDC 0 0 9 9 re f EMC EMC /OC /V BDC /P << /MCID 1 >> BDC 9 9 9 9 re f EMC EMC", lasTres,
		"/StructParents 0 /Annots [9 0 R 10 0 R]",
		"<< /Type /StructTreeRoot /K [11 0 R 12 0 R] /ParentTree << /Nums [0 [11 0 R 12 0 R]] >> >>",
		"<< /Type /Annot /Subtype /Square /Rect [2 2 30 30] /OC 5 0 R >>",
		"<< /Type /Annot /Subtype /Square /Rect [40 2 70 30] /OC 7 0 R >>",
		"<< /S /P /P 8 0 R /Pg 3 0 R /K 0 >>", "<< /S /P /P 8 0 R /Pg 3 0 R /K 1 >>")
	doc = bytes.Replace(doc, []byte("/OCProperties << "), []byte("/StructTreeRoot 8 0 R /OCProperties << /Configs [<< "+listas+" >>] "), 1)
	d := reabrir(t, doc)
	todo := func() string {
		var sb strings.Builder
		for num := 1; num <= 12; num++ {
			o := d.resolver(pdfRef{Num: num})
			if f, ok := o.(*pdfStream); ok {
				o = f.Dict
			}
			fmt.Fprintf(&sb, "%d %s\n", num, serializarObjetoPDF(o))
		}
		return sb.String()
	}
	marca := func(capa string) ([]byte, error) {
		return ApplyLayerOperation("marca-agua", d, map[string]string{"texto": "BORRADOR", "capa": capa}, nil)
	}
	antes := todo()
	for que, hacer := range map[string]func() ([]byte, error){
		"borrar":     func() ([]byte, error) { return BorrarCapasPDF(d, []int{5}) },
		"juntar":     func() ([]byte, error) { return JuntarCapasPDF(d, []int{5}, 6) },
		"aplanar":    func() ([]byte, error) { return AplanarCapasPDF(d) },
		"renombrar":  func() ([]byte, error) { return RenombrarCapaPDF(d, 5, "Otra") },
		"mover":      func() ([]byte, error) { return MoverCapaPDF(d, 7, -1) },
		"encender":   func() ([]byte, error) { return CambiarCapasPDF(d, []int{7}) },
		"como capa":  func() ([]byte, error) { return marca("Verde") },
		"capa nueva": func() ([]byte, error) { return marca("Otra") },
	} {
		datos, err := hacer()
		releido(t, datos, err)
		if todo() != antes {
			t.Fatalf("%s ha tocado el documento:\n%s\nera\n%s", que, todo(), antes)
		}
	}
}

// Listas mal hechas: la misma capa dos veces, dos grupos seguidos detrás de una, un grupo dentro
// de una lista suelta, y una lista que se contiene a sí misma.
func TestLasListasDeCapasRaras(t *testing.T) {
	for _, c := range []struct{ orden, antes, sinRojo string }{
		{"[5 0 R 6 0 R 5 0 R 7 0 R 6 0 R]", "Rojo Verde Azul", "Verde Azul"},
		{"[5 0 R [6 0 R] [7 0 R]]", "Rojo >Verde Azul", "Verde Azul"},
		{"[[5 0 R] [6 0 R 7 0 R]]", "Rojo Verde Azul", "Verde Azul"},
		{"[5 0 R 8 0 R]", "Rojo >Verde Azul", "Verde Azul"},
	} {
		d := reabrir(t, tresCapas(t, "/Order "+c.orden, "", lasTres, "", "[6 0 R 8 0 R]"))
		if n := nombresDeCapas(d); n != c.antes {
			t.Errorf("%s: %s, quería %s", c.orden, n, c.antes)
		}
		datos, err := BorrarCapasPDF(d, []int{5})
		if n := nombresDeCapas(releido(t, datos, err)); n != c.sinRojo {
			t.Errorf("%s sin la roja: %s, quería %s", c.orden, n, c.sinRojo)
		}
		if datos, err = MoverCapaPDF(d, 6, 1); err == nil {
			reabrir(t, datos)
		}
	}
}

func TestRenombrarUnaCapa(t *testing.T) {
	d := conTresCapas(t, "", lasTres, "")
	datos, err := RenombrarCapaPDF(d, 6, " Instalación ⚡ ")
	if n := nombresDeCapas(releido(t, datos, err)); n != "Rojo Instalación ⚡ Azul-" || !bytes.HasPrefix(datos, d.buf) {
		t.Errorf("capas: %s", n)
	}
}

func TestLoQueNoSePuedeHacerConLasCapas(t *testing.T) {
	d := conTresCapas(t, "", lasTres, "")
	sin := reabrir(t, pdfDe200(t, "", "", ""))
	for que, hacer := range map[string]func() ([]byte, error){
		"borrar ninguna":       func() ([]byte, error) { return BorrarCapasPDF(d, nil) },
		"borrar lo que no es":  func() ([]byte, error) { return BorrarCapasPDF(d, []int{4}) },
		"juntar una":           func() ([]byte, error) { return JuntarCapasPDF(d, []int{5}, 5) },
		"juntar con otra cosa": func() ([]byte, error) { return JuntarCapasPDF(d, []int{5}, 4) },
		"sin nombre":           func() ([]byte, error) { return RenombrarCapaPDF(d, 5, " ") },
		"en su sitio":          func() ([]byte, error) { return MoverCapaPDF(d, 5, 0) },
		"aplanar sin capas":    func() ([]byte, error) { return AplanarCapasPDF(sin) },
	} {
		if out, err := hacer(); err == nil || out != nil {
			t.Errorf("%s: se ha hecho", que)
		} else if _, mala := errors.AsType[*InputError](err); !mala {
			t.Errorf("%s: %v", que, err)
		}
	}
	roto := conTresCapas(t, "/X Do", lasTres+" /XObject << /X 8 0 R >>", "", flujoPDF("/Subtype /Form /BBox [0 0 9 9] /Filter /FlateDecode", []byte("no es flate")))
	if _, err := BorrarCapasPDF(roto, []int{5}); !errors.Is(err, errCapasIlegibles) {
		t.Errorf("con un contenido ilegible: %v", err)
	}
}

func TestLaOperacionDeCapas(t *testing.T) {
	for cambio, quiero := range map[string]string{
		`{"hacer":"borrar","capas":[5,7]}`:                     "Verde",
		`{"hacer":"juntar","capas":[5,6],"con":5}`:             "Rojo Azul-",
		`{"hacer":"aplanar"}`:                                  "",
		`{"hacer":"renombrar","capas":[7],"nombre":"Violeta"}`: "Rojo Verde Violeta-",
		`{"hacer":"mover","capas":[5],"pasos":2}`:              "Verde Azul- Rojo",
	} {
		d := conTresCapas(t, "/OC /R BDC 1 w EMC", lasTres, "")
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "capas", "cambio": cambio}})
		if n := nombresDeCapas(releido(t, r.Data, err)); n != quiero {
			t.Errorf("%s: quedan %q, quería %q", cambio, n, quiero)
		}
	}
	for _, mal := range []string{`{`, `{"hacer":"pintar"}`, `{"hacer":"mover","capas":[5,6],"pasos":1}`, `{"hacer":"renombrar","nombre":"x"}`} {
		r, err := ApplyEditOperation(conTresCapas(t, "", lasTres, ""), EditOperationInput{Fields: map[string]string{"op": "capas", "cambio": mal}})
		if _, mala := errors.AsType[*InputError](err); !mala || r.Data != nil {
			t.Errorf("%s: %v", mal, err)
		}
	}
}
