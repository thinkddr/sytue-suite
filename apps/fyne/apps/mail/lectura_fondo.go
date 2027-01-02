// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// LOS FONDOS CON IMAGEN de un correo recibido. Sus `url(…)` pasan por la misma criba que el
// `src` de una imagen y, como él, no se piden hasta «Mostrar imágenes» (Buzon.imagenDe).

var (
	// conFondoDeAtributo son las etiquetas a las que se les pinta el atributo `background`: en
	// un `<div>` el navegador no le hace caso, y en el `<body>` lo tapa la base de la web
	// (`html,body{background:transparent}`).
	conFondoDeAtributo = conjunto("table", "thead", "tbody", "tfoot", "tr", "td", "th")
	// fondosDeQuitar son los `background` que solo quitan el que hubiera.
	fondosDeQuitar = conjunto("none", "transparent", "initial", "unset", "0", "0 0")
	// direccionEnCSS deja una dirección como puede ir entre comillas en un `url("…")`.
	direccionEnCSS = strings.NewReplacer(`"`, "%22", `\`, "%5C", " ", "%20", "\n", "", "\r", "", "\t", "")
)

// fondoSeguro es un `background` o un `background-image` con lo que el lector sabe pintar:
// colores, degradados y las imágenes que se admiten en un `<img>`. Vacío, si no dice nada que se
// entienda.
func fondoSeguro(prop, valor string) string {
	low := strings.ToLower(strings.TrimSpace(valor))
	if prop == "background" && !strings.Contains(low, "url(") && !strings.Contains(low, "gradient(") {
		if fondosDeQuitar[low] {
			return "none"
		}
		return extraerColorDeFondo(valor)
	}
	var capas []string
	for _, capa := range notes.PartirCSS(valor, ',') {
		var toks []string
		for _, tok := range notes.CamposCSS(capa) {
			if u, ok := notes.URLDeCSS(tok); ok {
				if limpia, segura := imagenDePantalla(u); segura {
					toks = append(toks, `url("`+direccionEnCSS.Replace(limpia)+`")`)
				}
				continue
			}
			if c := normalizarColorHTML(tok); c != tok && prop == "background" {
				tok = c
			}
			if fondoSinPeligro(tok) {
				toks = append(toks, tok)
			}
		}
		if len(toks) == 0 {
			toks = []string{"none"} // una capa que no se admite no corre a las demás
		}
		capas = append(capas, strings.Join(toks, " "))
	}
	return strings.Join(capas, ", ")
}

// fondoSinPeligro dice si una parte de un fondo que no es una dirección se deja pasar: una
// palabra, una medida, un color o un degradado.
func fondoSinPeligro(tok string) bool {
	low := strings.ToLower(tok)
	if strings.ContainsAny(low, `\"'<>;:@`) || strings.Contains(low, "/*") || strings.Contains(low, "url(") {
		return false
	}
	antes, _, funcion := strings.Cut(low, "(")
	if !funcion || strings.HasSuffix(antes, "-gradient") {
		return true
	}
	_, color := tokens.ParseColor(tok)
	return color
}

func esRemota(src string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(src)), "https://")
}

// remotasDeEstilo son las imágenes `https:` de los fondos de un `style` ya saneado.
func remotasDeEstilo(estilo string) []string {
	if !strings.Contains(estilo, "url(") {
		return nil
	}
	var out []string
	for _, d := range notes.PartirCSS(estilo, ';') {
		_, valor, _ := strings.Cut(d, ":")
		for _, capa := range notes.PartirCSS(valor, ',') {
			for _, tok := range notes.CamposCSS(capa) {
				if u, ok := notes.URLDeCSS(tok); ok && esRemota(u) && !slices.Contains(out, u) {
					out = append(out, u)
				}
			}
		}
	}
	return out
}
