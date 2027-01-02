// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los SVG que se ven en la web —el del propio HTML y el de una `data:`— se pintan como imágenes,
// con lo que digan que miden; los remotos y los de una parte siguen siendo lo que eran.
//
// VISTO EN ROJO: un `<svg>` se tiraba con todo y el `src` con un SVG dejaba la imagen fuera.
func TestLosSVGSePintanEnPantalla(t *testing.T) {
	const dibujo = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h9v9"/></svg>`
	b64 := base64.StdEncoding.EncodeToString([]byte(dibujo))
	dato := regexp.MustCompile(`data:[^"&]+`)
	for _, c := range [][2]string{
		{`<svg width="24" height="24" viewBox="0 0 10 10" style="color:red"><path d="M0 0h9v9"/></svg>`, `<img src="·" alt="" style="height: 24px; min-width: 0; width: 24px; color: red">`},
		{`<svg viewBox="0 0 10 10" aria-label="Un aspa"></svg>`, `<img src="·" alt="Un aspa" style="min-width: 0; width: 100%">`},
		{`<svg viewBox="0 0 10 10" height="3em" style="display:none"></svg>`, ``},
		{`<svg viewBox="0 0 10 10" width="50%" style="height:20px"></svg>`, `<img src="·" alt="" style="min-width: 0; width: 50%; height: 20px">`},
		{`<svg width="9" viewBox="0 0 10 10" style="min-width:9px"></svg>`, `<img src="·" alt="" style="width: 9px; min-width: 9px">`},
		{`<img width="30" src="data:image/svg+xml;base64,` + b64 + `">`, `<img src="·" width="30">`},
		{`<img src="data:image/svg+xml;utf8,` + strings.ReplaceAll(dibujo, `"`, `'`) + `">`, `<img src="·" style="width: 100%">`},
		{
			`<div style="background:url(&quot;data:image/svg+xml,%3Csvg width='9' height='9'%3E%3C/svg%3E&quot;) red">a</div>`,
			`<div style="background: url(&#34;·&#34;) red">a</div>`,
		},
		{`<img src="data:text/html,<svg></svg>">`, ``},
	} {
		sale := sanearParaPantalla(c[0], medioLectura{ancho: 600})
		if es := dato.ReplaceAllString(sale, "·"); es != c[1] {
			t.Errorf("%s\n  da  %s\n  y es %s", c[0], es, c[1])
		}
		for _, src := range dato.FindAllString(sale, -1) {
			if datos, _, ok := svgDeDatos(src); !ok || !strings.Contains(string(datos), "<svg") {
				t.Errorf("%s: el dibujo queda en %q", c[0], datos)
			}
		}
	}
	for _, sucio := range []string{`<svg><script>alert(1)</script></svg>`, `<img src="data:image/svg+xml;base64,` + b64 + `">`} {
		if es := SanearHTMLLectura(sucio); strings.Contains(es, "svg") || strings.Contains(es, "alert") {
			t.Errorf("en el papel queda %s", es)
		}
	}
}

// El del propio HTML hereda el color de su texto; el de un `<img>` es otro documento, y no.
func TestElSVGDelCorreoLlegaALaPantalla(t *testing.T) {
	b, _ := buzonDePrueba(t, &servicioFalso{})
	b.ConFormato()
	m := MensajeDe(api.MailMessage{ID: "m1", From: "boletin@example.org"})
	sale := sanearParaPantalla(`<svg width="8" height="8"><path fill="currentColor" d="M0 0h8v8H0z"/></svg>`, medioLectura{ancho: 600})
	src := regexp.MustCompile(`data:[^"]+`).FindString(sale)
	im, ok := b.imagenDe(m, src, false).(*notes.SVG)
	if !ok || im.Bounds().Dx() != 8 {
		t.Fatalf("no sale: %v", im)
	}
	if otra := b.imagenDe(m, src, false); otra != im {
		t.Error("se lee en cada pintado")
	}
	if b.imagenDe(m, "data:image/svg+xml;base64,YWJj", false) != nil {
		t.Error("uno que no lo es da imagen")
	}
}
