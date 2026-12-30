// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"fmt"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

type recursosDePrueba struct{}

func (recursosDePrueba) Estado(r, s float64) string { return fmt.Sprintf("/G%g-%g gs", r, s) }
func (recursosDePrueba) Sombreado(string) string    { return "D0" }

// TestElSVGPasaAOperadoresDePDF: los elementos que escribe este paquete, con su relleno, su trazo y
// sus opacidades, y con el grupo que los traslada.
func TestElSVGPasaAOperadoresDePDF(t *testing.T) {
	const degradado = "linear:30:#2563EB@0,#7C3AED@100"
	for _, c := range []struct{ svg, quiero string }{
		{
			`<svg><g transform="translate(3 4)" stroke="#FF0000" stroke-opacity="0.5" fill="none"><line x1="1" y1="2" x2="3" y2="4" stroke-linecap="round"/></g></svg>`,
			"q\n1 0 0 1 3 4 cm\nq /G1-0.5 gs\n1.000 0.000 0.000 RG 1 w 1 J\n1 2 m\n3 4 l\nS Q\nQ\n",
		},
		{
			`<svg><polygon points="0,0 10,0 5,8" fill="#0000FF" stroke="#00FF00" stroke-width="2" stroke-dasharray="4 3" stroke-linejoin="round"/></svg>`,
			"q /G1-1 gs\n0.000 0.000 1.000 rg\n0.000 1.000 0.000 RG 2 w 1 j [4 3] 0 d\n0 0 m\n10 0 l\n5 8 l\nh\nB Q\n",
		},
		{`<svg><rect x="1" y="2" width="3" height="4" fill="#FFFFFF" fill-opacity="0.08"/></svg>`, "q /G0.08-1 gs\n1.000 1.000 1.000 rg\n1 2 3 4 re\nf Q\n"},
		{`<svg><path d="M1 2V5H7" fill="none" stroke="#000000"/></svg>`, "q /G1-1 gs\n0.000 0.000 0.000 RG 1 w\n1 2 m\n1 5 l\n7 5 l\nS Q\n"},
		{`<svg><circle cx="5" cy="5" r="2" fill="none" stroke="none"/></svg>`, ""},
		{
			`<svg>` + escena.DefsDegradado(degradado) + `<rect x="1" y="2" width="30" height="40" fill="` + escena.PinturaDe(degradado) + `" stroke="#000000"/></svg>`,
			"q /G1-1 gs\n1 2 30 40 re\nW n\n30 0 0 40 1 2 cm\n/D0 sh\nQ\nq /G1-1 gs\n0.000 0.000 0.000 RG 1 w\n1 2 30 40 re\nS Q\n",
		},
	} {
		if got := PDF([]byte(c.svg), recursosDePrueba{}); got != c.quiero {
			t.Errorf("%s\n sale  %q\n quiero %q", c.svg, got, c.quiero)
		}
	}
}

// TestLasPuntasSonLasDeLaWeb: los mismos trazados que `FormaSvg` (slides-lienzo.test.tsx).
func TestLasPuntasSonLasDeLaWeb(t *testing.T) {
	const inicio, fin = `d="M14 43L2 50L14 57"`, `d="M186 43L198 50L186 57"`
	for _, c := range []struct {
		f                    Forma
		alPrincipio, alFinal bool
	}{
		{Forma{Forma: "line"}, false, false},
		{Forma{Forma: "arrow"}, false, true},
		{Forma{Forma: "line", PuntaInicio: true}, true, false},
		{Forma{Forma: "arrow", PuntaInicio: true}, true, true},
		{Forma{Forma: "rect", PuntaInicio: true}, false, false},
	} {
		svg := string(c.f.SVG(200, 100))
		if strings.Contains(svg, inicio) != c.alPrincipio || strings.Contains(svg, fin) != c.alFinal {
			t.Errorf("%+v: %s", c.f, svg)
		}
	}
}

// TestTodasLasFormasSalenEnPDF: ninguna se queda sin trazado.
func TestTodasLasFormasSalenEnPDF(t *testing.T) {
	for _, forma := range []string{"rect", "ellipse", "line", "arrow", "triangle", "diamond", "pentagon", "hexagon", "star", "cylinder", "callout"} {
		ops := PDF(Forma{Forma: forma}.SVG(200, 100), recursosDePrueba{})
		if !strings.Contains(ops, " m\n") && !strings.Contains(ops, " re\n") || strings.Contains(ops, "NaN") {
			t.Errorf("%s: %q", forma, ops)
		}
	}
}
