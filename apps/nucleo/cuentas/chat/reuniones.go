// SPDX-License-Identifier: Apache-2.0

package chat

import (
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

var (
	zoomRuta      = expresion.Perezosa("^/(?:[jsw]/[0-9]+|my/[A-Za-z0-9._-]+|wc/(?:join/[0-9]+|[0-9]+/join))/?$")
	zoomInvitado  = expresion.Perezosa("^/j/[0-9]+/?$")
	meetRuta      = expresion.Perezosa("^/[a-z]{3}-[a-z]{4}-[a-z]{3}/?$")
	teamsRuta     = expresion.Perezosa("^/(?:meet/[^/]+|(?:l/)?meetup-join/[^/]+(?:/0)?)/?$")
	slackRuta     = expresion.Perezosa("^/huddle/[ET][A-Z0-9]+/[CDG][A-Z0-9]+/?$")
	webexRuta     = expresion.Perezosa("/(?:meet/|join/|j[.]php)")
	enlaceEnTexto = expresion.Perezosa("(?i)https://[^\\s<>|\"'\\x{00a0}]+")
)

// ProveedorReunion se usa en los mensajes, el campo de invitación y al leer
// los enlaces que Graph esconde tras un «Unirse». Nunca consulta el destino.
func ProveedorReunion(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") || strings.ContainsAny(raw, "\\ \t\r\n") {
		return ""
	}
	return proveedorEnRuta(strings.ToLower(u.Hostname()), u.EscapedPath())
}

func proveedorEnRuta(h, ruta string) string {
	switch {
	case h == "zoom.us" || strings.HasSuffix(h, ".zoom.us") || h == "zoom.com" || strings.HasSuffix(h, ".zoom.com"):
		if zoomRuta.MatchString(ruta) {
			return "zoom"
		}
	case h == "app.slack.com" && slackRuta.MatchString(ruta):
		return "slack"
	case h == "meet.google.com" && meetRuta.MatchString(ruta):
		return "meet"
	case h == "teams.microsoft.com" || h == "teams.live.com" || h == "teams.cloud.microsoft":
		if teamsRuta.MatchString(ruta) {
			return "teams"
		}
	case h == "webex.com" || strings.HasSuffix(h, ".webex.com"):
		if webexRuta.MatchString(ruta) {
			return "webex"
		}
	}
	return ""
}

// EnlaceZoom acepta solo la URL pública de participantes de la API. El
// enlace de anfitrión (/s/..., zak) nunca se copia, guarda ni comparte.
func EnlaceZoom(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || ProveedorReunion(raw) != "zoom" || !zoomInvitado.MatchString(u.EscapedPath()) || u.Fragment != "" {
		return "", ErrEnlace
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", ErrEnlace
	}
	for key := range q {
		if strings.EqualFold(key, "zak") {
			return "", ErrEnlace
		}
	}
	return u.String(), nil
}

// Invitaciones reconoce texto de correo, Markdown y el formato <URL|título>
// de Slack. No se descodifica la consulta: contiene la clave de acceso.
func Invitaciones(texto string) []string {
	var out []string
	for _, raw := range enlaceEnTexto.FindAllString(texto, 64) {
		enlace := strings.ReplaceAll(strings.TrimRight(raw, ".,;:!?)]}»”"), "&amp;", "&")
		if ProveedorReunion(enlace) != "" && !slices.Contains(out, enlace) {
			out = append(out, enlace)
			if len(out) == 4 {
				break
			}
		}
	}
	return out
}

func textoConInvitaciones(texto, marcado string) string {
	if !strings.Contains(strings.ToLower(marcado), "href") {
		return texto
	}
	z := html.NewTokenizer(strings.NewReader(marcado))
	for n := 0; n < 4; {
		switch z.Next() {
		case html.ErrorToken:
			return texto
		case html.TextToken, html.EndTagToken, html.SelfClosingTagToken, html.CommentToken, html.DoctypeToken:
			continue
		case html.StartTagToken:
			tag, mas := z.TagName()
			if string(tag) != "a" {
				continue
			}
			for mas {
				k, v, sigue := z.TagAttr()
				mas = sigue
				if string(k) != "href" {
					continue
				}
				href := strings.TrimSpace(string(v))
				if ProveedorReunion(href) != "" && !strings.Contains(texto, href) {
					texto = strings.TrimSpace(texto + "\n" + href)
					n++
				}
				break
			}
		}
	}
	return texto
}
