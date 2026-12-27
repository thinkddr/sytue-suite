// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package htmltext

import (
	"net/url"
	"strings"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los enlaces que se pueden abrir desde un documento: `http`, `https` y `mailto`. Un
// `javascript:` o un `file:` que llegue de un fichero importado o de un coeditor no se
// convierte nunca en algo que se pulsa. Lo usan las celdas de Calcus, los objetos de Diapos
// y la importación y exportación de presentaciones. Es `editor/enlace-seguro.ts` y
// `slides/estilo.ts` de la web.

// reEsquema es el esquema escrito al principio («https:»). Sin él no hay enlace: un
// «www.example.org» o cualquier texto con un punto se queda en texto.
var reEsquema = expresion.Perezosa(`^([A-Za-z][A-Za-z0-9+.-]*):`)

// HrefSeguro es el enlace que se puede abrir para un texto, o "" si no es uno permitido:
// esquema http, https o mailto escrito, sin espacios dentro (lo que separa una URL de una
// frase que empieza por «http»), con máquina si es web y con destinatario si es correo.
func HrefSeguro(texto string) string {
	t := strings.TrimSpace(texto)
	if t == "" || strings.ContainsFunc(t, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return ""
	}
	m := reEsquema.FindStringSubmatch(t)
	if m == nil {
		return ""
	}
	u, err := url.Parse(t)
	if err != nil {
		return ""
	}
	switch strings.ToLower(m[1]) {
	case "http", "https":
		if u.Hostname() == "" {
			return ""
		}
	case "mailto":
		if u.Opaque == "" {
			return ""
		}
	default:
		return ""
	}
	return u.String()
}

// maxEnlaceWeb es el techo del enlace de un objeto (`ENLACE_MAX`), en unidades UTF-16.
const maxEnlaceWeb = 2000

var (
	reWeb           = expresion.Perezosa(`(?i)^(?:https?://[^/?#]|mailto:[^?])`)
	reCorreoEscrito = expresion.Perezosa(`^[^\s@/:?#]+@[^\s@/:?#]+\.[^\s@/:?#]+$`)
	reSitioEscrito  = expresion.Perezosa(`^[^\s@/:?#]+\.[^\s@/:?#.]{2,}(?::\d+)?(?:[/?#]\S*)?$`)
)

// EnlaceWeb es `enlaceWeb` de la web: el enlace que se puede guardar en un objeto y abrir,
// tal como está escrito, o "" si no vale. Exige las barras de una web (`https:algo` no es
// nada) y no admite espacios, caracteres de control ni la barra invertida.
func EnlaceWeb(texto string) string {
	if len(utf16.Encode([]rune(texto))) > maxEnlaceWeb {
		return ""
	}
	t := strings.TrimSpace(texto)
	if strings.ContainsAny(t, "\\") || reNoEnlazable.MatchString(t) || !reWeb.MatchString(t) || HrefSeguro(t) == "" {
		return ""
	}
	return t
}

// reNoEnlazable es lo que no puede ir dentro de un enlace: blancos de Unicode y controles.
var reNoEnlazable = expresion.Perezosa(`[ \x00-\x1f\x7f\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`)

// EnlaceEscrito es `enlaceEscrito` de la web, lo que teclea una persona: con esquema, tal
// cual; una dirección de correo, `mailto:`; un dominio, `https://`. Lo demás, "".
func EnlaceEscrito(texto string) string {
	t := strings.TrimSpace(texto)
	switch {
	case reCorreoEscrito.MatchString(t):
		return EnlaceWeb("mailto:" + t)
	case reSitioEscrito.MatchString(t):
		return EnlaceWeb("https://" + t)
	}
	return EnlaceWeb(t)
}

// RotuloEnlace es lo que se enseña de un enlace: la máquina de una web (sin «www.») o la
// dirección de un correo.
func RotuloEnlace(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	if u.Scheme == "mailto" {
		if para, err := url.PathUnescape(u.Opaque); err == nil {
			return para
		}
		return u.Opaque
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}
