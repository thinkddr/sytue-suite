// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"encoding/json"
	"encoding/xml"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const vectores = "../../../frontend/packages/office/test/vectores/docus-ecuaciones.json"

// casoLatex es una ecuación como la guarda el documento y todo lo que sale de ella: lo mismo aquí y en
// la web.
type casoLatex struct {
	Latex    string `json:"latex"`
	Canonico string `json:"canonico"`
	Lineal   string `json:"lineal"`
	Raro     string `json:"raro,omitempty"`
	MathML   string `json:"mathml"`
	Aparte   string `json:"aparte,omitempty"` // el MathML en su propio renglón, si es otro
}

var muestras = []string{
	`E=mc^2`, `x_1^2 + x_2`, `\frac{a+b}{2}`, `\frac12`, `x^12`, `x^{n+1}`, `f'(x)`, `f''^2`,
	`\sqrt{x}`, `\sqrt[3]{x+1}`, `\sum_{i=1}^{n} a_i^2 = 3`, `\int_0^1 x^2 \, dx`, `\iint_D f`,
	`\lim_{x \to 0} \frac{\sin x}{x} = 1`, `\log_2 8`, `\alpha\beta \Gamma \varepsilon \phi`,
	`a \leq b \ne c \in \mathbb{R}`, `\left( \frac{a}{b} \right)`, `\left\{ x \mid x > 0 \right\}`, `\left. f \right|`,
	`\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, `\begin{matrix} 1 & 2 \\ 3 \end{matrix}`,
	`f(x) = \begin{cases} 1 & \text{si } x > 0 \\ 0 & \text{si no} \end{cases}`,
	`\begin{aligned} a &= b + c \\ &= d \end{aligned}`, `\binom{n}{k}`, `\vec{v} \cdot \hat{u}`, `\overline{AB} \underline{x}`,
	`\overbrace{a+b}^{n} \underbrace{c}_{2}`, `\mathrm{d}x \, \operatorname{rot} F`, `\mathbf{v} \mathcal{L} \mathfrak{g}`,
	`|x| \quad \|v\|`, `50\% \$ \{1\}`, `∑_i √2 ≤ π`, `a−b*c·d`, `{a+b}^2`, `-x + (-y)`, `3.14 1,5`,
	`\dfrac{dy}{dx} + \displaystyle \sum x`, `\hbar \partial_t \psi`, `\max(a,b)`,
	``, `\frac{a`, `a}b`, `\noexiste x`, `x^`, `^2`, `\left( x`, `a & b`, `\operatorname{sg}^2 x`, `\sqrt[3{x}`, `\begin{nada} a \end{nada}`, `\`,
	`<b>&"</b>`, `ñ \text{año & medio}`,
}

// casoPieza es lo que deja pulsar una plantilla o un símbolo.
type casoPieza struct {
	Antes   string `json:"antes,omitempty"`
	Elegido string `json:"elegido,omitempty"`
	Pieza   string `json:"pieza"`
	Texto   string `json:"texto"`
	Hueco   int    `json:"hueco"`
}

var piezas = []casoPieza{
	{Pieza: `\frac{□}{□}`},
	{Elegido: "a+b", Pieza: `\frac{□}{□}`},
	{Elegido: "□", Pieza: `\pi `},
	{Elegido: "□", Pieza: `□^{□}`},
	{Elegido: "ñ√", Pieza: `□_{□}^{□}`},
	{Antes: "x", Pieza: `□^{□}`},
	{Antes: "a+", Pieza: `□^{□}`},
	{Antes: "a ", Pieza: `□_{□}`},
	{Antes: `\frac{`, Pieza: `□^{□}`},
	{Antes: "x)", Pieza: `□_{□}^{□}`},
	{Antes: "x", Pieza: `\alpha `},
	{Elegido: "$&", Pieza: `\sqrt{□}`},
}

func TestLeerSegunLosVectores(t *testing.T) {
	calcular := func(latex string) casoLatex {
		n, raro := Leer(latex)
		c := casoLatex{Latex: latex, Canonico: n.LaTeX(), Lineal: n.Lineal(), Raro: raro, MathML: MathML(latex, false)}
		if a := MathML(latex, true); strings.Replace(a, `"block"`, `"inline"`, 1) != c.MathML {
			c.Aparte = a
		}
		return c
	}
	if os.Getenv("SYTUE_ACTUALIZAR") != "" {
		out := make([]casoLatex, 0, len(muestras))
		for _, m := range muestras {
			out = append(out, calcular(m))
		}
		var b strings.Builder
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		e.SetIndent("", "  ")
		for i, p := range piezas {
			piezas[i].Texto, piezas[i].Hueco = Pieza(p.Antes, p.Elegido, p.Pieza)
		}
		if err := e.Encode(map[string]any{"casos": out, "piezas": piezas}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.FromSlash(vectores), []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	datos, err := os.ReadFile(filepath.FromSlash(vectores))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos  []casoLatex `json:"casos"`
		Piezas []casoPieza `json:"piezas"`
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) != len(muestras) || len(v.Piezas) != len(piezas) {
		t.Fatalf("%d casos y %d piezas, esperaba %d y %d", len(v.Casos), len(v.Piezas), len(muestras), len(piezas))
	}
	for _, p := range v.Piezas {
		if texto, hueco := Pieza(p.Antes, p.Elegido, p.Pieza); texto != p.Texto || hueco != p.Hueco {
			t.Errorf("%+v: %q %d", p, texto, hueco)
		}
	}
	for _, c := range v.Casos {
		if es := calcular(c.Latex); es != c {
			t.Errorf("%q\n es %+v\n no %+v", c.Latex, es, c)
		}
	}
}

// Lo que se escribe se vuelve a leer igual: por LaTeX, por MathML sin su anotación y por OMML.
func TestIdaYVuelta(t *testing.T) {
	for _, m := range muestras {
		n, raro := Leer(m)
		canonico := n.LaTeX()
		if otra, r := Leer(canonico); r != "" && raro == "" || otra.LaTeX() != canonico {
			t.Errorf("LaTeX %q: %q → %q (%s)", m, canonico, otra.LaTeX(), r)
		}
		if raro != "" || strings.Contains(m, `\,`) || strings.Contains(m, "quad") {
			continue
		}
		mml := MathML(m, true)
		if i := strings.Index(mml, "<annotation"); i > 0 {
			mml = mml[:i] + "</semantics></math>"
		}
		if v, aparte, err := DeMathML(strings.NewReader(mml)); err != nil || !aparte || v != canonico {
			t.Errorf("MathML %q: %q → %q %v\n%s", m, canonico, v, err, mml)
		}
		if v := porOMML(t, m); v != canonico {
			t.Errorf("OMML %q: %q → %q\n%s", m, canonico, v, OMML(m, "", ""))
		}
	}
}

func porOMML(t *testing.T, latex string) string {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(`<x xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math" xmlns:w="w">` + OMML(latex, "", "") + `</x>`))
	for {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "oMath" {
			return DeOMML(dec, se).Latex[0]
		}
	}
}

// Una maqueta tiene medidas de fiar: nada se sale de su caja.
func TestMaquetarCabeEnSuCaja(t *testing.T) {
	for _, m := range muestras {
		n, _ := Leer(m)
		for _, aparte := range []bool{false, true} {
			c := n.Maquetar(aparte)
			if c.Ancho <= 0 || c.Sube+c.Baja <= 0 {
				t.Errorf("%q: caja vacía %+v", m, c)
			}
			for _, tr := range c.trazos {
				for _, p := range tr.puntos {
					if p.x < -0.01 || p.x > c.Ancho+0.05 || -p.y > c.Sube+0.05 || p.y > c.Baja+0.05 {
						t.Errorf("%q: el trazo %v se sale de %.2f × (%.2f, %.2f)", m, p, c.Ancho, c.Sube, c.Baja)
					}
				}
			}
		}
	}
	alta, _ := Leer(`\frac{a}{b}`)
	if en, ap := alta.Maquetar(false), alta.Maquetar(true); ap.Sube <= en.Sube {
		t.Errorf("la fracción en línea (%.2f) no es más baja que aparte (%.2f)", en.Sube, ap.Sube)
	}
}

// SYTUE_CAPTURA_ECUACIONES=<png> pinta las muestras para mirarlas.
func TestCapturaEcuaciones(t *testing.T) {
	ruta := os.Getenv("SYTUE_CAPTURA_ECUACIONES")
	if ruta == "" {
		t.Skip("sin SYTUE_CAPTURA_ECUACIONES")
	}
	const px = 34.0
	lienzo := image.NewNRGBA(image.Rect(0, 0, 1500, 2100))
	draw.Draw(lienzo, lienzo.Rect, image.White, image.Point{}, draw.Src)
	y := [2]float64{20, 20}
	for i, m := range muestras {
		n, _ := Leer(m)
		c := n.Maquetar(true)
		w, h := int(c.Ancho*px), int((c.Sube+c.Baja)*px)
		im := c.Pintar(w, h, color.Black)
		k := i % 2
		draw.Draw(lienzo, im.Rect.Add(image.Pt(20+k*750, int(y[k]))), im, image.Point{}, draw.Over)
		y[k] += float64(h) + 18
	}
	f, err := os.Create(ruta) //nolint:gosec // la ruta la da quien lanza la prueba
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, lienzo); err != nil {
		t.Fatal(err)
	}
}
