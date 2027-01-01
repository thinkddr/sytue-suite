// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

const rutaVectoresComparar = "../../../frontend/packages/office/test/vectores/docus-comparar.json"

var autorPrueba = AutorDeMarcas{Nombre: "Ana", ID: "ana", TS: 1_700_000_000_000}

// vectoresComparar son los que recorre también `docs-comparar.test.ts`: la web no compara, pero
// lista y resuelve las marcas.
type vectoresComparar struct {
	Version int    `json:"version"`
	Nota    string `json:"nota"`
	Casos   []struct {
		Nombre            string   `json:"nombre"`
		Original          string   `json:"original"`
		Nuevo             string   `json:"nuevo"`
		SinFormato        bool     `json:"sinFormato"`        //nolint:tagliatelle // el nombre lo comparte la web
		AbiertoEsOriginal bool     `json:"abiertoEsOriginal"` //nolint:tagliatelle // ídem
		Sale              string   `json:"sale"`
		Cambios           []string `json:"cambios"`
	} `json:"casos"`
}

func resolverTodas(s string, aceptar bool) string {
	raiz := raizCruda(s)
	for _, m := range Marcas(raiz) {
		ResolverMarca(m, aceptar)
	}
	return pintado(raiz)
}

// raizCruda es el árbol sin resolver lo pendiente (raizDe lo acepta).
func raizCruda(s string) *html.Node {
	raiz := BloqueDe("<div>"+s+"</div>", nil)
	return raiz
}

func pintado(raiz *html.Node) string {
	var b strings.Builder
	for n := raiz.FirstChild; n != nil; n = n.NextSibling {
		_ = html.Render(&b, n)
	}
	return b.String()
}

func TestCompararSegunLosVectores(t *testing.T) {
	t.Parallel()
	datos, err := os.ReadFile(rutaVectoresComparar)
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresComparar
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	escribir := os.Getenv("SYTUE_ACTUALIZAR") == "1" // y después, leer el diff del JSON
	for i, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			sale, n := CompararHTML(c.Original, c.Nuevo, OpcionesComparar{
				Autor: autorPrueba, Formato: !c.SinFormato, AbiertoEsOriginal: c.AbiertoEsOriginal, Dueno: true,
			})
			clases := make([]string, 0, n)
			for _, m := range Marcas(raizCruda(sale)) {
				clases = append(clases, string(ClaseDeMarca(m)))
			}
			if escribir {
				v.Casos[i].Sale, v.Casos[i].Cambios = sale, clases
				c = v.Casos[i]
			}
			if sale != c.Sale {
				t.Errorf("sale\n%s\ny se esperaba\n%s", sale, c.Sale)
			}
			if n != len(c.Cambios) || !slices.Equal(clases, c.Cambios) {
				t.Errorf("%d cambios %q, y se esperaban %q", n, clases, c.Cambios)
			}
			if c.SinFormato {
				return
			}
			if got := resolverTodas(sale, true); got != c.Nuevo {
				t.Errorf("aceptarlo todo da\n%s\ny no el nuevo\n%s", got, c.Nuevo)
			}
			if got := resolverTodas(sale, false); got != c.Original {
				t.Errorf("rechazarlo todo da\n%s\ny no el original\n%s", got, c.Original)
			}
		})
	}
	if !escribir {
		return
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rutaVectoresComparar, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

// igualDeContenido compara dos documentos por lo que dicen y cómo se ven, palabra a palabra.
func igualDeContenido(a, b string) error {
	var pinta func(n *html.Node, out *strings.Builder)
	pinta = func(n *html.Node, out *strings.Builder) {
		for _, u := range unidades(n) {
			if u.n != nil && !deTexto(u.n) && !deUnaPieza(u.n) {
				out.WriteString(cascara(u.n) + "{")
				pinta(u.n, out)
				out.WriteString("}")
				continue
			}
			nodos := u.tira
			if u.n != nil {
				out.WriteString(cascara(u.n))
				nodos = []*html.Node{u.n}
			}
			for _, p := range palabrasEn(nodos) {
				fmt.Fprintf(out, "|%s~%s", p.clave, p.forma)
			}
			out.WriteString("\n")
		}
	}
	var x, y strings.Builder
	pinta(raizCruda(a), &x)
	pinta(raizCruda(b), &y)
	if x.String() != y.String() {
		return fmt.Errorf("\n%s\nno es\n%s", x.String(), y.String())
	}
	return nil
}

// Con documentos cualesquiera: aceptar todos los cambios da el nuevo y rechazarlos, el original.
func TestCompararVaYVuelveConCualquierDocumento(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(7, 11)) //nolint:gosec // G404: una semilla fija, para poder repetirlo
	palabras := strings.Fields("la casa roja tiene un tejado de pizarra y dos chimeneas, que echan humo en invierno.")
	frase := func() string {
		var b strings.Builder
		for i := range 1 + r.IntN(12) {
			if i > 0 {
				b.WriteString(" ")
			}
			p := palabras[r.IntN(len(palabras))]
			switch r.IntN(12) {
			case 0:
				p = "<b>" + p + "</b>"
			case 1:
				p = `<i><span style="color: #ff0000">` + p + "</span></i>"
			case 2:
				p += `<img src="data:image/png;base64,AAAA" alt="` + p + `"/>`
			case 3:
				p += "<br/>" + p
			}
			b.WriteString(p)
		}
		return b.String()
	}
	var bloque func(hondo int) string
	bloque = func(hondo int) string {
		switch k := r.IntN(9); {
		case k == 0:
			return "<h2>" + frase() + "</h2>"
		case k == 1:
			return `<p style="text-align: center">` + frase() + "</p>"
		case k == 2 && hondo < 2:
			var b strings.Builder
			for range 1 + r.IntN(4) {
				b.WriteString("<li>" + frase())
				if r.IntN(4) == 0 {
					b.WriteString("<ul><li>" + frase() + "</li></ul>")
				}
				b.WriteString("</li>")
			}
			return "<ol>" + b.String() + "</ol>"
		case k == 3 && hondo == 0:
			var b strings.Builder
			for range 1 + r.IntN(3) {
				b.WriteString("<tr><td>" + frase() + "</td><td>" + bloque(1) + "</td></tr>")
			}
			return "<table><tbody>" + b.String() + "</tbody></table>"
		case k == 4:
			return "<hr/>"
		}
		return "<p>" + frase() + "</p>"
	}
	for vuelta := range 400 {
		a := make([]string, 1+r.IntN(8))
		for i := range a {
			a[i] = bloque(0)
		}
		var b []string
		for _, x := range a { // el nuevo es el original tocado
			switch r.IntN(6) {
			case 0: // se quita
			case 1:
				b = append(b, x, bloque(0))
			case 2:
				b = append(b, strings.Replace(x, " de ", " con ", 1))
			case 3:
				b = append(b, strings.NewReplacer("<p>", `<p style="text-align: right">`, "<b>", "<u>", "</b>", "</u>").Replace(x))
			case 4:
				b = append(b, bloque(0))
			default:
				b = append(b, x)
			}
		}
		antes, ahora := strings.Join(a, ""), strings.Join(b, "")
		sale, n := CompararHTML(antes, ahora, OpcionesComparar{Autor: autorPrueba, Formato: true, AbiertoEsOriginal: vuelta%2 == 0, Dueno: true})
		if err := igualDeContenido(resolverTodas(sale, true), ahora); err != nil {
			t.Fatalf("vuelta %d, aceptar todo: %v\nde %s\na %s\nsale %s", vuelta, err, antes, ahora, sale)
		}
		if err := igualDeContenido(resolverTodas(sale, false), antes); err != nil {
			t.Fatalf("vuelta %d, rechazar todo: %v\nde %s\na %s\nsale %s", vuelta, err, antes, ahora, sale)
		}
		if (n == 0) != (igualDeContenido(antes, ahora) == nil) {
			t.Fatalf("vuelta %d: %d cambios entre\n%s\ny\n%s", vuelta, n, antes, ahora)
		}
	}
}

// Quien no puede cambiar una sección protegida la conserva como está; el dueño la compara por dentro.
func TestCompararRespetaLasSeccionesProtegidas(t *testing.T) {
	t.Parallel()
	seccion := func(texto string) string {
		return `<section data-sytue-seccion="firmas" data-sytue-puede="ana"><p>` + texto + `</p></section>`
	}
	original, nuevo := "<p>Hola a todos</p>"+seccion("Firma la directora"), "<p>Hola a todas</p>"+seccion("Firma el director")
	for quien, dentro := range map[string]bool{"ana": true, "luis": false, "": true} {
		sale, n := CompararHTML(original, nuevo, OpcionesComparar{Autor: autorPrueba, Formato: true, Dueno: quien == "", Quien: Subject{Sub: quien}})
		if (n > 2) != dentro || strings.Contains(sale, seccion("Firma el director")) == dentro {
			t.Errorf("%q: %d cambios en %s", quien, n, sale)
		}
	}
	// La que solo está en el otro documento entra como texto corriente, y la que solo está en el
	// abierto no se marca borrada si no es del dueño.
	sale, _ := CompararHTML(seccion("Firma"), "<p>Otra cosa distinta</p>", OpcionesComparar{Autor: autorPrueba, Quien: Subject{Sub: "luis"}, AbiertoEsOriginal: true})
	if !strings.Contains(sale, seccion("Firma")) {
		t.Errorf("la sección ajena se ha tocado: %s", sale)
	}
	sale, _ = CompararHTML(seccion("Firma"), "<p>Otra cosa distinta</p>", OpcionesComparar{Autor: autorPrueba, Dueno: true})
	if strings.Contains(sale, atrSeccion) {
		t.Errorf("entra una sección del otro documento: %s", sale)
	}
}

// Los cambios que ya había se dan por aceptados, y el papel no se compara.
func TestCompararLoPendienteYElPapel(t *testing.T) {
	t.Parallel()
	papel := `<div data-sytue-page="" data-width="794" data-height="1123"></div>`
	sale, n := CompararHTML(
		`<p>Precio <ins data-track="" data-author="Eva">fijo</ins><del data-track="" data-author="Eva">libre <b>hoy</b></del></p>`,
		papel+`<p>Precio fijo</p>`, OpcionesComparar{Autor: autorPrueba, Formato: true, Dueno: true})
	if n != 0 || sale != papel+"<p>Precio fijo</p>" {
		t.Errorf("%d cambios en %s", n, sale)
	}
}

// El número que enseña un campo de página es el de cuando se paginó: que sea otro no es un cambio.
func TestCompararNoMiraElNumeroDePagina(t *testing.T) {
	t.Parallel()
	pie := func(numero string) string {
		return "<p>Hola</p>" + regionHTML(clPie, varNormal, false, `Página <span data-page-field="" style="white-space:nowrap">`+numero+`</span>`)
	}
	if sale, n := CompararHTML(pie("1 de 3"), pie("1 de 9"), OpcionesComparar{Autor: autorPrueba, Formato: true, Dueno: true}); n != 0 || !strings.Contains(sale, ">1 de 9<") {
		t.Errorf("%d cambios en %s", n, sale)
	}
}

// Las secciones con papel propio se emparejan por orden: su papel no se compara —vale lo del documento
// abierto, como con el de siempre—, sus encabezados y sus pies sí, y una que está en un solo lado va marcada
// con lo suyo, para que al rechazarla no deje sus encabezados en la de antes.
func TestCompararLasHojas(t *testing.T) {
	t.Parallel()
	marca := func(ancho float64) string {
		return marcaHoja(saltoPagina, papelDePrueba(ancho, 794, [4]float64{}), -1)
	}
	r := regionHTML
	pie, otroPie := r(clPie, varNormal, false, "pie"), r(clPie, varNormal, false, "otro")
	for nombre, c := range map[string]struct {
		original, nuevo string
		abierto         bool
		cambios         int
		aceptado        string // si no es el nuevo
		rechazado       string // si no es el original
	}{
		"otro papel no es un cambio, y otro pie sí": {
			original: `<p>uno</p>` + marca(1123) + pie + `<p>dos</p>`, nuevo: `<p>uno</p>` + marca(900) + otroPie + `<p>dos hoy</p>`, cambios: 3,
			rechazado: `<p>uno</p>` + marca(900) + pie + `<p>dos</p>`,
		},
		"y en el papel manda el abierto": {
			original: `<p>uno</p>` + marca(1123) + pie + `<p>dos</p>`, nuevo: `<p>uno</p>` + marca(900) + `<p>dos hoy</p>`, abierto: true, cambios: 2,
			aceptado: `<p>uno</p>` + marca(1123) + `<p>dos hoy</p>`,
		},
		"el pie que estrena una sección": {
			original: `<p>uno</p>` + marca(1123) + `<p>dos</p>`, nuevo: `<p>uno</p>` + marca(1123) + pie + `<p>dos</p>`, abierto: true, cambios: 1,
		},
		"una sección nueva, con su pie": {
			original: `<p>uno</p>` + marca(1123) + `<p>dos</p>`, nuevo: `<p>uno</p>` + marca(900) + pie + `<p>tres</p>` + marca(1123) + `<p>dos</p>`, cambios: 3,
			rechazado: `<p>uno</p>` + marca(1123) + `<p>dos</p>`,
		},
		"una sección menos, y el pie de la primera sigue siendo suyo": {
			original: pie + `<p>uno</p>` + marca(1123) + otroPie + `<p>dos</p>`, nuevo: `<p>uno</p>` + pie, cambios: 3,
			aceptado: pie + `<p>uno</p>`,
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			sale, n := CompararHTML(c.original, c.nuevo, OpcionesComparar{Autor: autorPrueba, Formato: true, AbiertoEsOriginal: c.abierto, Dueno: true})
			if n != c.cambios {
				t.Errorf("%d cambios, quería %d: %s", n, c.cambios, sale)
			}
			if got, quiero := resolverTodas(sale, true), cmpOr(c.aceptado, c.nuevo); escritas(got) != escritas(quiero) {
				t.Errorf("aceptado\n%s\nquería\n%s", escritas(got), escritas(quiero))
			}
			if got, quiero := resolverTodas(sale, false), cmpOr(c.rechazado, c.original); escritas(got) != escritas(quiero) {
				t.Errorf("rechazado\n%s\nquería\n%s", escritas(got), escritas(quiero))
			}
		})
	}
}
