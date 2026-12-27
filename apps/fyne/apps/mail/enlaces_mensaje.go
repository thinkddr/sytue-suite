// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

const (
	topeEnlaces     = 100
	topeTextoEnlace = 120
)

// EnlaceDelCorreo es un enlace de un mensaje: lo que dice, a dónde va, de quién es esa
// máquina y la misma dirección sin los parámetros de seguimiento.
type EnlaceDelCorreo struct {
	Texto   string `json:"texto"`
	URL     string `json:"url"`
	Dominio string `json:"dominio"`
	Limpia  string `json:"limpia"`
}

var (
	enlaceEnTexto = expresion.Perezosa(`(?i)https?://[^\s\p{Zs}<>"']+`)
	// parametrosDeSeguimiento, además de los `utm_`.
	parametrosDeSeguimiento = strings.Fields("fbclid gclid dclid msclkid yclid igshid mc_cid mc_eid " +
		"mkt_tok vero_id _hsenc _hsmi oly_anon_id oly_enc_id")
)

// EnlacesDelCorreo son los enlaces a la web de un mensaje, en orden y sin repetir. Se leen
// del HTML ORIGINAL: el que se pinta ya no trae los que el saneado ha quitado. Sin HTML, las
// direcciones escritas en el texto.
//
// Casos con la web en testdata/enlaces-del-correo.json.
func EnlacesDelCorreo(original, texto string) []EnlaceDelCorreo {
	out := []EnlaceDelCorreo{}
	poner := func(dice, href string) {
		href = strings.TrimSpace(href)
		dominio := maquinaDelDestino(href)
		if dominio == "" || len(out) == topeEnlaces ||
			slices.ContainsFunc(out, func(e EnlaceDelCorreo) bool { return e.URL == href }) {
			return
		}
		r := []rune(unEspacio(dice))
		out = append(out, EnlaceDelCorreo{
			Texto: string(r[:min(len(r), topeTextoEnlace)]), URL: href, Dominio: dominio, Limpia: SinSeguimiento(href),
		})
	}
	if strings.TrimSpace(original) == "" {
		for _, u := range enlaceEnTexto.FindAllString(texto[:min(len(texto), topeHTMLRevisado)], -1) {
			poner("", strings.TrimRight(u, ".,;:!?)"))
		}
		return out
	}
	doc, err := html.Parse(strings.NewReader(original[:min(len(original), topeHTMLRevisado)]))
	if err != nil {
		return out
	}
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "a" {
			if href, hay := atributoDe(n, "href"); hay {
				poner(textoDelNodo(n), href)
			}
		}
	}
	return out
}

// SinSeguimiento quita de una dirección los parámetros con los que se sabe quién pulsó. Va
// sobre el texto y no por `url.Parse`: recodificar lo demás cambia direcciones firmadas.
func SinSeguimiento(direccion string) string {
	resto, ancla, conAncla := strings.Cut(direccion, "#")
	base, consulta, hay := strings.Cut(resto, "?")
	if !hay {
		return direccion
	}
	partes := strings.Split(consulta, "&")
	quedan := slices.DeleteFunc(slices.Clone(partes), func(p string) bool {
		nombre, _, _ := strings.Cut(p, "=")
		nombre = strings.ToLower(nombre)
		return strings.HasPrefix(nombre, "utm_") || slices.Contains(parametrosDeSeguimiento, nombre)
	})
	if len(quedan) == len(partes) {
		return direccion
	}
	if len(quedan) > 0 {
		base += "?" + strings.Join(quedan, "&")
	}
	if conAncla {
		base += "#" + ancla
	}
	return base
}
