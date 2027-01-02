// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

const movidaDeAda = `data-author="Ada" data-author-id="Ada" data-ts="1759700000000"`

// resolverUna acepta o rechaza solo la marca de ese ordinal.
func resolverUna(s string, i int, aceptar bool) string {
	raiz := raizCruda(s)
	ResolverMarca(Marcas(raiz)[i], aceptar)
	return pintado(raiz)
}

// TestDocxLoMovido: lo que ha cambiado de sitio viaja a Word como su w:moveFrom y su w:moveTo, con el mismo
// nombre, y vuelve; aceptar una mitad acepta la otra.
func TestDocxLoMovido(t *testing.T) {
	t.Parallel()
	nodo := func(tipo, id string) string {
		return ` data-track-nodo="` + tipo + `" ` + movidaDeAda + ` data-track-movido="` + id + `" data-track-color="5"`
	}
	texto := func(tipo, id, dentro string) string {
		return "<" + tipo + ` data-track="" ` + movidaDeAda + ` data-track-movido="` + id + `" style="--sytue-track:var(--sytue-avatar-5)">` + dentro + "</" + tipo + ">"
	}
	for nombre, c := range map[string]struct {
		html, aceptado, rechazado string
		quiero                    []string
	}{
		"dos párrafos seguidos": {
			html: "<p" + nodo("del", "m1") + ">Uno que se va</p><p" + nodo("del", "m1") + ">Dos <b>que</b> se va</p><p>Fijo</p>" +
				"<p" + nodo("ins", "m1") + ">Uno que se va</p><p" + nodo("ins", "m1") + ">Dos <b>que</b> se va</p>",
			aceptado:  "<p>Fijo</p><p>Uno que se va</p><p>Dos <b>que</b> se va</p>",
			rechazado: "<p>Uno que se va</p><p>Dos <b>que</b> se va</p><p>Fijo</p>",
			quiero:    []string{`w:name="m1"/>`, `w:name="m1_2"/>`, `<w:moveFrom w:id=`, `<w:moveTo w:id=`, "</w:p><w:moveFromRangeEnd "},
		},
		"una frase": {
			html:      "<p>" + texto("del", "m1", "La frase. ") + "Fijo. " + texto("ins", "m1", "La frase. ") + "</p>",
			aceptado:  "<p>Fijo. La frase. </p>",
			rechazado: "<p>La frase. Fijo. </p>",
			quiero:    []string{`<w:moveFrom w:id=`, `<w:t xml:space="preserve">La frase. </w:t></w:r></w:moveFrom><w:moveFromRangeEnd `},
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			data := exportarDocumento(t, c.html, FormatOOXML)
			docx := zipParts(t, data)["word/document.xml"]
			tieneTodo(t, docx, c.quiero...)
			for _, no := range []string{"delText", "<w:ins ", "<w:del "} {
				if strings.Contains(docx, no) {
					t.Errorf("sobra %s en\n%s", no, docx)
				}
			}
			res, err := Import("a.docx", data)
			if err != nil {
				t.Fatal(err)
			}
			vuelto := res.Content
			if n := len(Marcas(raizCruda(vuelto))); n != len(Marcas(raizCruda(c.html))) {
				t.Errorf("vuelven %d marcas:\n%s", n, vuelto)
			}
			for i := range Marcas(raizCruda(vuelto)) {
				if got := enUnaLinea(resolverUna(vuelto, i, true)); got != c.aceptado {
					t.Errorf("aceptar la %d da\n%s\ny no\n%s", i, got, c.aceptado)
				}
				if got := enUnaLinea(resolverUna(vuelto, i, false)); got != c.rechazado {
					t.Errorf("rechazar la %d da\n%s\ny no\n%s", i, got, c.rechazado)
				}
			}
		})
	}
}

// enUnaLinea deja lo importado como lo escribe el editor.
func enUnaLinea(s string) string {
	if i := strings.Index(s, "</div>"); strings.HasPrefix(s, "<div data-sytue-page") {
		s = s[i+len("</div>"):]
	}
	return strings.NewReplacer("\n", "", "<strong>", "<b>", "</strong>", "</b>").Replace(s)
}

// TestDocxLoMovidoDeWord: como lo escribe Word, con el nombre del rango entre los párrafos. Sin leer sus
// elementos, el texto se perdía al abrirlo.
func TestDocxLoMovidoDeWord(t *testing.T) {
	t.Parallel()
	const (
		ada = `w:author="Ada" w:date="2025-10-05T21:33:20Z"`
		mv  = `<w:p><w:pPr><w:rPr><w:%[1]s w:id="2" ` + ada + `/></w:rPr></w:pPr><w:%[1]sRangeStart w:id="3" ` + ada + ` w:name="move42"/><w:%[1]s w:id="4" ` + ada + `><w:r><w:t>Se va entero</w:t></w:r></w:%[1]s></w:p><w:%[1]sRangeEnd w:id="3"/>`
	)
	res, err := Import("a.docx", docxDeCuerpo(t,
		strings.ReplaceAll(mv, "%[1]s", "moveFrom")+`<w:p><w:r><w:t>Fijo</w:t></w:r></w:p>`+strings.ReplaceAll(mv, "%[1]s", "moveTo")+
			`<w:p><w:r><w:t xml:space="preserve">Y </w:t></w:r><w:moveTo w:id="9" `+ada+`><w:r><w:t>sin rango</w:t></w:r></w:moveTo></w:p>`))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(res.Content, `data-track-movido="move42"`); n != 2 {
		t.Fatalf("%d mitades en\n%s", n, res.Content)
	}
	for aceptar, quiero := range map[bool]string{true: "<p>Fijo</p><p>Se va entero</p>", false: "<p>Se va entero</p><p>Fijo</p>"} {
		if got := enUnaLinea(resolverUna(res.Content, 0, aceptar)); !strings.HasPrefix(got, quiero) || !strings.Contains(got, "sin rango") {
			t.Errorf("%v da\n%s", aceptar, got)
		}
	}
}
