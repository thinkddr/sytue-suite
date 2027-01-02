// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// LOS #HASHTAGS DE UNA NOTA, PULSABLES AL PINTARLA: el espejo de `conHashtags` de la web
// (client/hashtags.ts). Quién es hashtag lo decide el servicio (`domain.Hashtags`): esto
// es la misma regla para pintar, y nada de lo que hace se guarda. Pulsar uno abre «Buscar
// notas» con `#palabra`, como en la web.

// reHashtag es `#` que empieza palabra y va seguido de letra: ni `texto#ancla`, ni
// `/#ancla`, ni `#1`, ni `&#39;`, ni el `##` de un título de Markdown.
var reHashtag = expresion.Perezosa(`(^|[^\p{L}\p{N}_&/#])#(\p{L}[\p{L}\p{N}_-]*)`)

// reColorHex es un `#ff0000`, que no es un hashtag aunque lo parezca.
var reColorHex = expresion.Perezosa(`^[0-9a-fA-F]{6}$`)

// etiquetaDe es la etiqueta sin el guion de cola, o "" si es un color o no cabe.
func etiquetaDe(cruda string) string {
	tag := strings.TrimRight(cruda, "-_")
	if len([]rune(tag)) > 64 || reColorHex.MatchString(tag) && strings.ContainsAny(tag, "0123456789") {
		return ""
	}
	return tag
}

// hrefHashtag es el enlace que lleva un hashtag pintado: `#palabra`, como en la web.
func hrefHashtag(tag string) string { return "#" + tag }

// hashtagDe dice si un enlace es el de un hashtag pintado, y cuál.
func hashtagDe(href string) (string, bool) {
	tag, ok := strings.CutPrefix(href, "#")
	return tag, ok && tag != "" && etiquetaDe(tag) == tag && reHashtag.MatchString(href)
}

// conHashtags es una COPIA del documento con cada hashtag de su texto en un tramo con su
// enlace; el original no se toca, porque es el que se edita y se guarda. Dentro de un
// enlace, de `code` o de un bloque de código no se toca: ahí un `#` es de una URL o de un
// trozo de código. Los bloques siguen en sus índices (lo usa el plegado de las listas).
func conHashtags(d *Documento) *Documento {
	if d == nil || !hayHashtag(d) {
		return d
	}
	// Compartir el mapa de desplegables abiertos al leer: si `alternadas` nace aquí en
	// `d`, alternar un desplegable sobre la copia con hashtags sobrevive al siguiente
	// repintado de la tarjeta.
	if d.alternadas == nil {
		d.alternadas = map[*Caja]bool{}
	}
	copia := *d
	copia.Bloques = slices.Clone(d.Bloques)
	for i, b := range copia.Bloques {
		if b.Tipo == Codigo || b.Tipo == BloqueOpaco {
			continue
		}
		var tramos []Tramo
		for _, t := range b.Tramos {
			tramos = append(tramos, partirHashtags(t)...)
		}
		copia.Bloques[i].Tramos = tramos
	}
	return &copia
}

// hayHashtag dice si algún bloque lleva uno: sin ninguno no hace falta copiar nada.
func hayHashtag(d *Documento) bool {
	for _, b := range d.Bloques {
		if reHashtag.MatchString(b.Texto()) {
			return true
		}
	}
	return false
}

// partirHashtags parte un tramo de texto en el texto de alrededor y sus hashtags.
func partirHashtags(t Tramo) []Tramo {
	if t.Enlace != "" || t.Imagen != nil || t.Salto || slices.Contains(t.Marcas, "code") {
		return []Tramo{t}
	}
	var out []Tramo
	resto, desde := t.Texto, 0
	for _, m := range reHashtag.FindAllStringSubmatchIndex(resto, -1) {
		// m[4]:m[5] es la palabra tras `#`; el `#` está justo antes.
		tag := etiquetaDe(resto[m[4]:m[5]])
		if tag == "" {
			continue
		}
		almohadilla := m[4] - 1
		if almohadilla > desde {
			antes := t
			antes.Texto = resto[desde:almohadilla]
			out = append(out, antes)
		}
		h := t
		h.Texto, h.Enlace = "#"+tag, hrefHashtag(tag)
		out = append(out, h)
		desde = m[4] + len(tag)
	}
	if desde == 0 {
		return []Tramo{t}
	}
	if desde < len(resto) {
		despues := t
		despues.Texto = resto[desde:]
		out = append(out, despues)
	}
	return out
}

// hashtagsDe son los de unas notas, contados como el servicio: cuántas notas llevan cada uno, sin
// distinguir mayúsculas ni tildes, y del más usado al menos. Lo de un bloque de código no cuenta.
func hashtagsDe(notas []Nota) []api.Hashtag {
	var out []api.Hashtag
	donde := map[string]int{}
	for _, n := range notas {
		if n.Doc == nil {
			continue
		}
		textos := []string{n.Titulo}
		for _, b := range n.Doc.leidos() {
			if b.Tipo != Codigo {
				textos = append(textos, b.Texto())
			}
		}
		vistos := map[string]bool{}
		for _, tag := range model.Hashtags(strings.Join(textos, "\n")) {
			k := buscar.Plegar(tag)
			if vistos[k] {
				continue
			}
			vistos[k] = true
			if i, ya := donde[k]; ya {
				out[i].Count++
				continue
			}
			donde[k] = len(out)
			out = append(out, api.Hashtag{Tag: tag, Count: 1})
		}
	}
	porUso(out)
	return out
}

func porUso(hs []api.Hashtag) {
	slices.SortStableFunc(hs, func(a, b api.Hashtag) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Tag, b.Tag))
	})
}

// hashtagsDelEditor son los que ofrece «#» al escribir (comandos.go): los de este cuaderno, que
// valen también sin red, y los de todos, que se piden una vez al abrir el editor. En uno cifrado,
// solo los suyos: salen de lo descifrado y no se guardan en ninguna parte.
func (p *Pantalla) hashtagsDelEditor() func(listo func()) []api.Hashtag {
	todos := hashtagsDe(p.notas)
	var avisar func()
	if !p.activo.Cifrado && p.svc != nil && p.hayRed() {
		p.iniciar(func() {
			ctx, cancelar := p.ctx()
			defer cancelar()
			remotos, err := p.svc.Hashtags(ctx)
			if err != nil {
				return // quedan los del cuaderno
			}
			p.enHilo(func() {
				tienen := map[string]bool{}
				for _, h := range remotos {
					tienen[buscar.Plegar(h.Tag)] = true
				}
				for _, h := range todos {
					if !tienen[buscar.Plegar(h.Tag)] {
						remotos = append(remotos, h)
					}
				}
				porUso(remotos)
				todos = remotos
				llamar0(avisar)
			})
		})
	}
	return func(listo func()) []api.Hashtag {
		avisar = listo
		return todos
	}
}
