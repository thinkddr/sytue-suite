// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/idna"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// Lo que se mira en el HTML de un correo ANTES de fiarse de él: los enlaces que dicen una
// dirección y llevan a otra, y las imágenes invisibles que solo sirven para saber cuándo se
// abrió. Se mira aquí, en el dispositivo; nada de esto sale.
//
// Gemelo de `apps/frontend/apps/mail/src/lib/revisarHtml.ts`; los casos de los dos, en
// `testdata/revisar-html.json`.

// EnlaceEnganoso es un enlace cuyo texto es una dirección y lleva a OTRA: la máquina que
// se lee y a la que lleva de verdad.
type EnlaceEnganoso struct {
	Dice  string `json:"dice"`
	Lleva string `json:"lleva"`
}

// Revision es lo encontrado en un correo.
type Revision struct {
	Enganosos []EnlaceEnganoso
	// Rastreadores son las imágenes remotas de 1×1 o escondidas: píxeles de seguimiento.
	Rastreadores int
}

const (
	topeEnganosos = 5
	// topeHTMLRevisado: un correo más largo se revisa hasta aquí, que analizarlo entero
	// pararía la ventana.
	topeHTMLRevisado = 2_000_000
)

// direccionWeb es un texto que ES una dirección web, entera: con su esquema o sin él.
var direccionWeb = expresion.Perezosa(`(?i)^(https?://)?((?:[a-z0-9-]+\.)+[a-z]{2,24})(?::\d{1,5})?(?:[/?#]\S*)?$`)

// extensionesDeFichero: «Informe.pdf» o «notas.md» tienen forma de dominio y son nombres de
// fichero, que es lo que ponen Drive y compañía de texto en sus enlaces. Sin esquema ni
// «www.» no cuentan.
var extensionesDeFichero = strings.Fields(
	"pdf doc docx odt rtf txt csv xls xlsx ods ppt pptx odp jpg jpeg png gif webp svg " +
		"heic zip rar gz tar html htm xml json md ics eml js ts css exe dmg apk mov wav")

func sinWWW(maquina string) string {
	return strings.TrimPrefix(strings.ToLower(maquina), "www.")
}

// maquinaDelTexto es la máquina que el texto dice que es, o "" si no es una dirección web.
func maquinaDelTexto(texto string) string {
	m := direccionWeb.FindStringSubmatch(strings.TrimSpace(texto))
	if m == nil {
		return ""
	}
	maquina := strings.ToLower(m[2])
	extension := maquina[strings.LastIndexByte(maquina, '.')+1:]
	if m[1] == "" && !strings.HasPrefix(maquina, "www.") && slices.Contains(extensionesDeFichero, extension) {
		return ""
	}
	return sinWWW(maquina)
}

// maquinaDelDestino es la máquina a la que iría un navegador, o "" si no es una web. No
// sirve `url.Parse`: rechaza lo que un navegador arregla —una «\» por una «/», barras de
// más, tabuladores dentro—, y con esos arreglos es con lo que se disfraza un enlace.
func maquinaDelDestino(href string) string {
	limpio := strings.NewReplacer("\t", "", "\n", "", "\r", "", `\`, "/").Replace(strings.TrimSpace(href))
	esquema, resto, hay := strings.Cut(limpio, ":")
	if !hay || !strings.EqualFold(esquema, "http") && !strings.EqualFold(esquema, "https") {
		return ""
	}
	resto = strings.TrimLeft(resto, "/")
	if i := strings.IndexAny(resto, "/?#"); i >= 0 {
		resto = resto[:i]
	}
	// Lo de antes de la arroba es un usuario: `https://banco.es@malo.example` va a malo.example.
	resto = resto[strings.LastIndexByte(resto, '@')+1:]
	if i := strings.LastIndexByte(resto, ':'); i >= 0 && !strings.HasSuffix(resto, "]") {
		resto = resto[:i]
	}
	if d, err := url.PathUnescape(resto); err == nil {
		resto = d
	}
	if d, err := idna.Lookup.ToASCII(resto); err == nil {
		resto = d
	}
	return sinWWW(resto)
}

// casaDe es el dominio registrable, para tratar igual a `shop.acme.eu` y `acme.eu`.
func casaDe(maquina string) string {
	if d := model.DominioRegistrable(maquina); d != "" {
		return d
	}
	return maquina
}

// minusculo es 0 o 1, con «px» o sin él: lo que mide un píxel de seguimiento.
var minusculo = expresion.Perezosa(`(?i)^\s*[01](?:px)?\s*$`)

func esRastreador(img *html.Node) bool {
	src, _ := atributoDe(img, "src")
	if src = strings.ToLower(strings.TrimSpace(src)); !strings.HasPrefix(src, "https:") && !strings.HasPrefix(src, "http:") {
		return false
	}
	ancho, _ := atributoDe(img, "width")
	alto, _ := atributoDe(img, "height")
	estilo, _ := atributoDe(img, "style")
	for _, d := range analizarDeclaracionesCSS(estilo) {
		switch d.prop {
		case "display":
			if strings.EqualFold(d.val, "none") {
				return true
			}
		case "width":
			ancho = d.val
		case "height":
			alto = d.val
		}
	}
	return minusculo.MatchString(ancho) && minusculo.MatchString(alto)
}

func textoDelNodo(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		b.WriteString(textoDelNodo(h))
	}
	return b.String()
}

// Revisar mira el HTML ORIGINAL del correo y no el saneado, que ya no trae los píxeles.
func Revisar(original string) Revision {
	var r Revision
	doc, err := html.Parse(strings.NewReader(original[:min(len(original), topeHTMLRevisado)]))
	if err != nil {
		return r
	}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "img":
			if esRastreador(n) {
				r.Rastreadores++
			}
		case "a":
			dice := maquinaDelTexto(textoDelNodo(n))
			if dice == "" || len(r.Enganosos) == topeEnganosos {
				continue
			}
			href, _ := atributoDe(n, "href")
			e := EnlaceEnganoso{Dice: dice, Lleva: maquinaDelDestino(href)}
			if e.Lleva != "" && casaDe(dice) != casaDe(e.Lleva) && !slices.Contains(r.Enganosos, e) {
				r.Enganosos = append(r.Enganosos, e)
			}
		}
	}
	return r
}
