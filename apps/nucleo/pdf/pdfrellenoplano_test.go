// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"regexp"
	"strings"
	"testing"
)

// Un rectángulo de alto o ancho cero que se rellena no cubre área, pero
// Acrobat, Foxit y PDFium pintan cada píxel que toca: la tabla de issue4260 de
// pdf.js está hecha así, y aquí salía solo el marco. Se pinta de un píxel.
func TestRellenoDeRectanguloPlano(t *testing.T) {
	t.Parallel()
	raw := rasterizar(t, pdfConContenido(t, "0 0 0 rg 10 50.3 80 0 re f 50.3 10 0 80 re f", ""),
		OpcionesRender{Escala: 1})
	if n := oscuros(t, raw, image.Rect(10, 48, 90, 52)); n < 70 || n > 2*80 {
		t.Errorf("la raya horizontal tiene %d píxeles oscuros; quería una fila de unos 80", n)
	}
	if n := oscuros(t, raw, image.Rect(48, 10, 52, 90)); n < 70 || n > 2*80 {
		t.Errorf("la raya vertical tiene %d píxeles oscuros; quería una columna de unos 80", n)
	}
	// Un punto (los dos lados a cero) no es una raya: no se pinta.
	raw = rasterizar(t, pdfConContenido(t, "0 0 0 rg 50 50 0 0 re f", ""), OpcionesRender{Escala: 1})
	if n := oscuros(t, raw, image.Rect(0, 0, 100, 100)); n != 0 {
		t.Errorf("un rectángulo sin lados pinta %d píxeles", n)
	}
}

// El SVG pinta lo mismo con un pelo de trazo del color del relleno, que es lo
// único que un navegador dibuja de una figura sin área.
func TestRellenoDeRectanguloPlanoEnSVG(t *testing.T) {
	t.Parallel()
	// Los puntos por píxel los dice quien enseña la página: ver claseDeTrazo.
	pelo := regexp.MustCompile(`fill="none" stroke="#ff0000" stroke-width="[01]" class="sypdf-[0-9a-f]+-p1-f1"`)
	for _, c := range []struct {
		nombre, contenido string
		pelo              bool
	}{
		{"alto cero", "1 0 0 rg 10 50 80 0 re f", true},
		{"ancho cero", "1 0 0 rg 50 10 0 80 re f", true},
		{"con transparencia", "/G gs 1 0 0 rg 10 50 80 0 re f", true},
		{"fino", "1 0 0 rg 10 50 80 1 re f", true},
		{"con área", "1 0 0 rg 10 50 80 2 re f", false},
		{"punto", "1 0 0 rg 50 50 0 0 re f", true},
		{"dos rectángulos", "1 0 0 rg 10 50 80 0 re 10 60 80 0 re f", false},
		{"rectángulo tras una línea", "1 0 0 rg 0 0 m 5 5 l 10 50 80 0 re f", false},
		{"subcamino tras el rectángulo", "1 0 0 rg 10 50 80 0 re 0 0 m f", true},
		{"línea tras el rectángulo", "1 0 0 rg 10 50 80 0 re 5 5 l f", false},
		{"curva tras el rectángulo", "1 0 0 rg 10 50 80 0 re 1 1 2 2 5 5 c f", false},
		{"trazado", "1 0 0 RG 10 50 80 0 re S", false},
		// Con trazo ya hay quien pinte la raya, y dos `stroke` en un elemento no
		// son XML.
		{"rellenado y trazado", "1 0 0 rg 10 50 80 0 re B", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			svg := renderizar(t, pdfConContenido(t, c.contenido,
				`/Resources << /ExtGState << /G << /ca 0.5 >> >> >>`))
			if pelo.MatchString(svg) != c.pelo {
				t.Errorf("pelo de trazo: %v; quería %v\n%s", !c.pelo, c.pelo, primerasLineas(svg))
			}
			if c.nombre == "con transparencia" && !strings.Contains(svg, `stroke-opacity="0.5"`) {
				t.Errorf("el pelo no lleva la transparencia del relleno\n%s", primerasLineas(svg))
			}
		})
	}
}
