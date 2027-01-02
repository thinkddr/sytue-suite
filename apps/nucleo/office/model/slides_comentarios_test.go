// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func deDiapo(id string) json.RawMessage {
	raw, _ := json.Marshal(map[string]string{"slide": id, "text": "Diapositiva 9"})
	return raw
}

// TestLosComentariosDeUnaPresentacionVanYVuelven: cada hilo con su diapositiva, sus respuestas, su
// autor y su fecha; el resuelto, donde el formato lo admite.
func TestLosComentariosDeUnaPresentacionVanYVuelven(t *testing.T) {
	t.Parallel()
	uno, dos := "c1", "c3"
	dia := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, time.UTC) }
	cs := []Comment{
		{ID: "c1", AuthorName: "Ana Gil", Body: "¿Y el <total>?\nFalta.", CreatedAt: dia(1, 9), Anchor: deDiapo("b")},
		{ID: "c2", AuthorName: "Luis", Body: "Lo pongo", CreatedAt: dia(2, 9), ParentID: &uno},
		{ID: "c3", AuthorName: "Ana Gil", Body: "Ya está", CreatedAt: dia(3, 9), Anchor: deDiapo("a"), Resolved: true},
		{ID: "c4", AuthorName: "Luis", Body: "Sí", CreatedAt: dia(4, 9), ParentID: &dos},
		{ID: "c5", AuthorSub: "u-9", Body: "Sin sitio", CreatedAt: dia(5, 9), Anchor: deDiapo("borrada")},
		{ID: "c6", AuthorName: "Ana Gil", Body: "Gracias", CreatedAt: dia(6, 9), ParentID: &uno},
	}
	s := stateWithContent(t, "doc:slides", `{"slides":[{"id":"a","boxes":[]},{"id":"b","boxes":[]}]}`)
	type hilo struct {
		diapo, autor, fecha, cuerpo string
		resuelto                    bool
		respuestas                  string
	}
	conHilo := hilo{"s2", "Ana Gil", "2026-12-01T09:00:00Z", "¿Y el <total>?\nFalta.", false, "Luis: Lo pongo|Ana Gil: Gracias|"}
	suelto := hilo{"s1", "u-9", "2026-12-05T09:00:00Z", "Sin sitio", false, ""}
	for f, quiero := range map[BlobFormat][]hilo{
		FormatOOXML: {suelto, conHilo},
		FormatODF:   {{"s1", "Ana Gil", "2026-12-03T09:00:00Z", "Ya está", true, "Luis: Sí|"}, suelto, conHilo},
	} {
		raw, _, ext, err := ExportWithComments(KindPresentation, "p", s, f, cs)
		if err != nil {
			t.Fatal(err)
		}
		if res, err := Import("p."+ext, raw); err != nil || len(res.Comments) != 0 {
			t.Errorf("%s: sin pedirlos salen %d (%v)", ext, len(res.Comments), err)
		}
		res, err := ImportLocalized("p."+ext, raw, true, "es")
		if err != nil {
			t.Fatal(err)
		}
		var hay []hilo
		sitio := map[string]int{}
		for _, c := range res.Comments {
			if c.ParentID == "" {
				if c.Quote != "Diapositiva "+strings.TrimPrefix(c.Slide, "s") {
					t.Errorf("%s: se cita %q", ext, c.Quote)
				}
				sitio[c.ID] = len(hay)
				hay = append(hay, hilo{c.Slide, c.Author, c.Date, c.Body, c.Resolved, ""})
				continue
			}
			hay[sitio[c.ParentID]].respuestas += c.Author + ": " + c.Body + "|"
		}
		if len(hay) != len(quiero) {
			t.Fatalf("%s: %+v", ext, hay)
		}
		for i := range hay {
			if hay[i] != quiero[i] {
				t.Errorf("%s:\n hay     %+v\n quiero  %+v", ext, hay[i], quiero[i])
			}
		}
	}

	// Lo que pide el esquema del .pptx: los índices de cada autor, su último y las relaciones.
	raw, _, _, err := ExportWithComments(KindPresentation, "p", s, FormatOOXML, cs)
	if err != nil {
		t.Fatal(err)
	}
	p := zipParts(t, raw)
	mustContain(t, "autores", p["ppt/commentAuthors.xml"], `<p:cmAuthor id="0" name="u-9" initials="U" lastIdx="1" clrIdx="0"/>`)
	mustContain(t, "autores", p["ppt/commentAuthors.xml"], `<p:cmAuthor id="1" name="Ana Gil" initials="AG" lastIdx="2" clrIdx="1"/>`)
	mustContain(t, "respuesta", p["ppt/comments/comment2.xml"], `<p:cm authorId="2" dt="2026-12-02T09:00:00.000" idx="1">`)
	mustContain(t, "respuesta", p["ppt/comments/comment2.xml"], `<p15:parentCm authorId="1" idx="1"/>`)
	mustContain(t, "relación", p["ppt/slides/_rels/slide2.xml.rels"], relComentariosPptx)
	mustContain(t, "relación", p["ppt/_rels/presentation.xml.rels"], relAutoresPptx)
	mustContain(t, "tipos", p["[Content_Types].xml"], `<Override PartName="/ppt/comments/comment1.xml" ContentType="`+ctComentariosPptx+`"/>`)
	mustContain(t, "tipos", p["[Content_Types].xml"], `<Override PartName="/ppt/commentAuthors.xml" ContentType="`+ctAutoresPptx+`"/>`)

	// Sin comentarios no hay partes de comentarios.
	raw, _, _, err = Export(KindPresentation, "p", s, FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	for nombre := range zipParts(t, raw) {
		if strings.Contains(nombre, "omment") {
			t.Errorf("sobra %s", nombre)
		}
	}
}

// TestLosComentariosModernosDePowerPoint: los de Microsoft 365 ([MS-PPTX] 2.7) y la hora local de los
// de siempre.
func TestLosComentariosModernosDePowerPoint(t *testing.T) {
	t.Parallel()
	const ns = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p188="http://schemas.microsoft.com/office/powerpoint/2018/8/main"`
	s := stateWithContent(t, "doc:slides", `{"slides":[{"id":"a","boxes":[]}]}`)
	raw, _, _, err := ExportWithComments(KindPresentation, "p", s, FormatOOXML, []Comment{{ID: "1", AuthorName: "Ana", Body: "x", CreatedAt: time.Now(), Anchor: deDiapo("a")}})
	if err != nil {
		t.Fatal(err)
	}
	p := zipParts(t, raw)
	cambiar := func(nombre, xml string) { p[nombre] = xmlHeader + xml }
	cambiar("ppt/commentAuthors.xml", `<p188:authorLst `+ns+`><p188:author id="{A}" name="Eva" initials="E"/><p188:author id="{B}" name="Leo" initials="L"/></p188:authorLst>`)
	cambiar("ppt/comments/comment1.xml", `<p188:cmLst `+ns+`><p188:cm id="{1}" authorId="{A}" status="resolved" created="2026-05-06T07:08:09.123">`+
		`<p188:replyLst><p188:reply id="{2}" authorId="{B}" created="2026-05-07T07:08:09.123"><p188:txBody><a:bodyPr/><a:p><a:r><a:t>Hecho</a:t></a:r></a:p></p188:txBody></p188:reply></p188:replyLst>`+
		`<p188:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:t>Cambia </a:t></a:r><a:r><a:t>esto</a:t></a:r></a:p><a:p><a:r><a:t>y esto</a:t></a:r></a:p></p188:txBody></p188:cm></p188:cmLst>`)
	leer := func() []ImportedComment {
		res, err := ImportWithComments("p.pptx", reempaquetar(t, p))
		if err != nil {
			t.Fatal(err)
		}
		return res.Comments
	}
	cs := leer()
	if len(cs) != 2 || cs[0].Text != "Eva, 2026-05-06: Cambia esto\ny esto" || !cs[0].Resolved || cs[0].Slide != "s1" || cs[0].Quote != "Slide 1" ||
		cs[1].Text != "Leo, 2026-05-07: Hecho" || cs[1].ParentID != cs[0].ID || cs[1].Slide != "" {
		t.Errorf("modernos: %+v", cs)
	}

	cambiar("ppt/commentAuthors.xml", `<p:cmAuthorLst `+pptxNS+`><p:cmAuthor id="4" name="Eva" initials="E" lastIdx="9" clrIdx="0"/></p:cmAuthorLst>`)
	hilo := func(padre string) string {
		return `<p:extLst><p:ext uri="{C676402C-5697-4E1C-873F-D02D1690AC5C}"><p15:threadingInfo xmlns:p15="http://schemas.microsoft.com/office/powerpoint/2012/main" timeZoneBias="-120">` + padre + `</p15:threadingInfo></p:ext></p:extLst>`
	}
	cambiar("ppt/comments/comment1.xml", `<p:cmLst `+pptxNS+`>`+
		`<p:cm authorId="4" dt="2026-05-07T00:30:00.000" idx="1"><p:pos x="1" y="1"/><p:text>De madrugada</p:text>`+hilo("")+`</p:cm>`+
		`<p:cm authorId="4" dt="2026-05-07T10:00:00.000" idx="2"><p:pos x="1" y="1"/><p:text>  </p:text>`+hilo(`<p15:parentCm authorId="4" idx="1"/>`)+`</p:cm>`+
		`<p:cm authorId="4" idx="3"><p:pos x="1" y="1"/><p:text>Huérfana</p:text>`+hilo(`<p15:parentCm authorId="7" idx="1"/>`)+`</p:cm></p:cmLst>`)
	cs = leer()
	if len(cs) != 2 || cs[0].Date != "2026-05-06T22:30:00Z" || cs[1].Text != "Eva: Huérfana" || cs[1].ParentID != "" || cs[1].Slide != "s1" {
		t.Errorf("de siempre: %+v", cs)
	}
}
