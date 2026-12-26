// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image/color"
	"strconv"
	"testing"
)

// El recuadro de un enlace sin /AP se pinta si lo pide /Border o /BS: con su
// /C y su grosor, en negro si no dice color, y nada con /Border [0 0 0] o /C [].
// Sin /Border ni /BS no hay recuadro, como en pdf.js (issue6179_reduced.pdf) y
// PDFium, aunque traiga /C. Antes no se pintaba nunca, y un documento de LaTeX
// salía sin los recuadros de sus referencias. El /F 4 importa: con /F, un
// enlace se saltaba entero, apariencia incluida. Un grosor de más de medio
// /Rect se queda en 1 punto (bug1552113.pdf): si no, rellena el enlace.
func TestRecuadroDeEnlaceSinApariencia(t *testing.T) {
	rojo := color.RGBA{255, 0, 0, 255}
	negro := color.RGBA{0, 0, 0, 255}
	blanco := color.RGBA{255, 255, 255, 255}
	casos := []struct {
		nombre, anot     string
		izquierda, abajo color.RGBA // (11, 50) y (50, 89): el lado izquierdo y el de abajo
	}{
		{"hyperref", "/Border [0 0 2] /C [1 0 0] /F 4", rojo, rojo},
		{"/Border [0 0 1] sin /C: negro", "/Border [0 0 1]", negro, negro},
		{"sin /Border ni /BS: nada", "", blanco, blanco},
		{"solo /C: nada", "/C [1 0 0]", blanco, blanco},
		{"/Border [0 0 0]", "/Border [0 0 0] /C [1 0 0]", blanco, blanco},
		{"/C vacío", "/Border [0 0 2] /C []", blanco, blanco},
		{"/BS manda sobre /Border", "/Border [0 0 0] /BS << /W 2 >> /C [1 0 0]", rojo, rojo},
		{"más grueso que medio /Rect: 1 pt", "/Border [0 0 112] /C [1 0 0]", rojo, rojo},
		{"subrayado", "/BS << /W 2 /S /U >> /C [1 0 0]", blanco, rojo},
		{"oculto", "/Border [0 0 2] /C [1 0 0] /F 6", blanco, blanco},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]",
				"<< /Type /Annot /Subtype /Link /Rect [10 10 90 90] "+c.anot+
					" /A << /S /URI /URI (https://example.org) >> >>"))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if p := img.RGBAAt(10, 50); !cercaRGBA(p, c.izquierda) {
				t.Errorf("lado izquierdo: %v, se esperaba %v", p, c.izquierda)
			}
			if p := img.RGBAAt(50, 89); !cercaRGBA(p, c.abajo) {
				t.Errorf("lado de abajo: %v, se esperaba %v", p, c.abajo)
			}
			if p := img.RGBAAt(50, 50); !cercaRGBA(p, blanco) {
				t.Errorf("el enlace se rellenó: %v", p)
			}
		})
	}
}

// Un enlace que trae su apariencia la pinta, como cualquier otra anotación.
func TestEnlaceConAparienciaSePinta(t *testing.T) {
	ap := "0 0 1 rg 0 0 80 80 re f"
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]",
		"<< /Type /Annot /Subtype /Link /Rect [10 10 90 90] /Border [0 0 0] /F 4 /AP << /N 6 0 R >> >>",
		"<< /Type /XObject /Subtype /Form /BBox [0 0 80 80] /Length "+strconv.Itoa(len(ap))+" >>\nstream\n"+ap+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{0, 0, 255, 255}) {
		t.Errorf("la apariencia del enlace no se pintó: %v", p)
	}
}
