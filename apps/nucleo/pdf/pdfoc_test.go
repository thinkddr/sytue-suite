// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"testing"
)

func flujoPrueba(dict, contenido string) string {
	return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(contenido), contenido)
}

// El contenido opcional se respeta donde lo pone la norma (§8.11): en un `BDC`,
// en una imagen o un formulario con /OC y en una anotación con /OC. Un OCMD
// decide con /VE si lo trae y si no con /OCGs y su política /P (AnyOn por
// omisión). Antes /OC solo se miraba en `BDC`, y un OCMD se daba por apagado en
// cuanto uno de sus grupos lo estaba: un logotipo de Illustrator en una capa
// oculta tapaba la página (issue12007_reduced.pdf de pdf.js).
func TestContenidoOpcional(t *testing.T) {
	const oculta, visible = "7 0 R", "6 0 R"
	contenido := "/F1 Do q 20 0 0 50 20 50 cm /I1 Do Q " +
		"/OC /M1 BDC 1 0 0 rg 40 50 20 50 re f EMC " +
		"/OC /M2 BDC 1 0 0 rg 60 50 20 50 re f EMC " +
		"/OC /M3 BDC 1 0 0 rg 80 50 20 50 re f EMC"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R 7 0 R] /D << /OFF [7 0 R] >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R " +
			"/Resources << /XObject << /F1 8 0 R /I1 9 0 R >> /Properties << /M1 10 0 R /M2 11 0 R /M3 12 0 R >> >> " +
			"/Annots [13 0 R 14 0 R] >>",
		flujoPrueba("", contenido),
		"<< >>",
		"<< /Type /OCG /Name (Visible) >>",
		"<< /Type /OCG /Name (Oculta) >>",
		flujoPrueba("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /OC "+oculta, "1 0 0 rg 0 50 20 50 re f"),
		flujoPrueba("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB "+
			"/BitsPerComponent 8 /Filter /ASCIIHexDecode /OC "+oculta, "ff0000>"),
		"<< /Type /OCMD /OCGs [6 0 R 7 0 R] >>",
		"<< /Type /OCMD /OCGs [6 0 R 7 0 R] /P /AllOn >>",
		// /P /AllOff lo ocultaría (6 está encendido); /VE manda y lo enseña.
		"<< /Type /OCMD /OCGs 6 0 R /P /AllOff /VE [/Not 7 0 R] >>",
		"<< /Type /Annot /Subtype /Square /Rect [0 0 50 50] /OC " + oculta + " /AP << /N 15 0 R >> >>",
		"<< /Type /Annot /Subtype /Square /Rect [50 0 100 50] /OC " + visible + " /AP << /N 15 0 R >> >>",
		flujoPrueba("/Type /XObject /Subtype /Form /BBox [0 0 50 50]", "1 0 0 rg 0 0 50 50 re f"),
	}
	d, err := LeerPDF(pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	cercaDe(t, img, 10, 25, 255, 255, 255, "formulario con /OC apagado")
	cercaDe(t, img, 30, 25, 255, 255, 255, "imagen con /OC apagado")
	cercaDe(t, img, 50, 25, 255, 0, 0, "OCMD AnyOn con un grupo encendido")
	cercaDe(t, img, 70, 25, 255, 255, 255, "OCMD AllOn con un grupo apagado")
	cercaDe(t, img, 90, 25, 255, 0, 0, "OCMD con /VE [/Not apagado]")
	cercaDe(t, img, 25, 75, 255, 255, 255, "anotación con /OC apagado")
	cercaDe(t, img, 75, 75, 255, 0, 0, "anotación con /OC encendido")
}

// Sin /OCProperties en el catálogo no hay contenido opcional: un /OC suelto no
// oculta nada.
func TestContenidoOpcionalSinOCProperties(t *testing.T) {
	img := pintarPaginaRGBA(t, "/F1 Do", "<< /XObject << /F1 6 0 R >> >>",
		"<< /Type /OCMD /OCGs [7 0 R] /P /AllOff >>",
		flujoPrueba("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /OC 5 0 R", "1 0 0 rg 0 0 100 100 re f"),
		"<< /Type /OCG /Name (Suelta) >>")
	cercaDe(t, img, 50, 50, 255, 0, 0, "formulario con /OC sin /OCProperties")
}

// /AS en la configuración aplica el estado de /Usage al abrir (§8.11.4.4): con
// el evento /View y la categoría /View, cada grupo de la lista toma su
// /ViewState, aunque /OFF diga otra cosa. Es lo de las capas «solo para
// imprimir» de InDesign. Sin /AS, o con otro evento, /Usage no cambia nada:
// así lo dice la norma y lo hace Poppler. PDFium aplica /ViewState siempre (en
// los casos sin /AS se aparta). El panel de capas dice lo mismo que se pinta,
// /BaseState incluido.
func TestCapasConEstadoAutomatico(t *testing.T) {
	const (
		vistaOFF = "/Usage << /View << /ViewState /OFF >> >>"
		vistaON  = "/Usage << /View << /ViewState /ON >> >>"
		asVista  = "/AS [<< /Event /View /Category [/View] /OCGs [5 0 R] >>]"
		asPrint  = "/AS [<< /Event /Print /Category [/Print] /OCGs [5 0 R] >>]"
	)
	for _, c := range []struct {
		que, d, usage string
		visible       bool
	}{
		{"/AS de vista con /ViewState /OFF", asVista, vistaOFF, false},
		{"/AS de vista con /ViewState /ON gana a /OFF", "/OFF [5 0 R] " + asVista, vistaON, true},
		{"sin /AS, /ViewState /OFF no cuenta", "", vistaOFF, true},
		{"sin /AS, /ViewState /ON no enciende lo de /OFF", "/OFF [5 0 R]", vistaON, false},
		{"/AS solo de impresión", asPrint, vistaOFF, true},
		{"/AS de impresión con la categoría /View", "/AS [<< /Event /Print /Category [/View] /OCGs [5 0 R] >>]", vistaOFF, true},
		{"/AS de vista sin la categoría /View", "/AS [<< /Event /View /Category [/Zoom] /OCGs [5 0 R] >>]", vistaOFF, true},
		{"/BaseState /OFF", "/BaseState /OFF", "", false},
	} {
		t.Run(c.que, func(t *testing.T) {
			objs := []string{
				"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R] /D << " + c.d + " >> >> >>",
				"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
				"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R " +
					"/Resources << /Properties << /L 5 0 R >> >> >>",
				flujoPrueba("", "/OC /L BDC 1 0 0 rg 0 0 100 100 re f EMC"),
				"<< /Type /OCG /Name (Capa) " + c.usage + " >>",
			}
			d, err := LeerPDF(pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if c.visible {
				cercaDe(t, img, 50, 50, 255, 0, 0, c.que)
			} else {
				cercaDe(t, img, 50, 50, 255, 255, 255, c.que)
			}
			capas := d.CapasDelDocumento()
			if len(capas) != 1 || capas[0].Visible != c.visible {
				t.Errorf("%s: el panel de capas dice %+v; se pinta visible=%v", c.que, capas, c.visible)
			}
		})
	}
}
