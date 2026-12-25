// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestTextoMarcado(t *testing.T) {
	t.Parallel()
	d := revisadoEntreTres(t)
	rotulos := map[string]string{
		"titulo": "Comentarios de contrato", "pagina": "Página {n}", "anonimo": "Sin firmar", "Highlight": "Resaltado", "StrikeOut": "Tachado",
		"#ffcc00": "Ámbar", "columna-pagina": "Página", "columna-texto": "Texto", "columna-tipo": "Tipo", "columna-color": "Color", "columna-autor": "Autor", "columna-comentario": "Comentario",
	}
	for _, c := range []struct{ formato, idioma, quiero string }{
		{"", "es", "Comentarios de contrato\n\nPágina i (1)\n\nnaturales\n  Resaltado, Ámbar · ana: Son laborables\n\nPágina 1 (2)\n\nplazo\n  Tachado · Sin firmar: nuevo\n"},
		{"md", "es", "# Comentarios de contrato\n\n## Página i (1)\n\n> naturales\n\nResaltado, Ámbar · ana: Son laborables\n\n## Página 1 (2)\n\n> plazo\n\nTachado · Sin firmar: nuevo\n"},
		{"csv", "es", "\ufeffPágina;Texto;Tipo;Color;Autor;Comentario\ni (1);naturales;Resaltado;Ámbar;ana;Son laborables\n1 (2);plazo;Tachado;;;nuevo\n"},
		{"csv", "en", "\ufeffPágina,Texto,Tipo,Color,Autor,Comentario\ni (1),naturales,Resaltado,Ámbar,ana,Son laborables\n1 (2),plazo,Tachado,,,nuevo\n"},
	} {
		m, err := TextoMarcadoPDF(d, c.formato, c.idioma, OpcionesResumen{Rotulos: rotulos})
		if err != nil || m.Cuantos != 2 || m.Texto != c.quiero {
			t.Errorf("%s %s: %d, %v\n%q", c.formato, c.idioma, m.Cuantos, err, m.Texto)
		}
	}
	if _, err := TextoMarcadoPDF(d, "doc", "", OpcionesResumen{}); err == nil {
		t.Error("un formato que no hay no da error")
	}
	if m, err := TextoMarcadoPDF(paginasDePrueba(t, 1), "csv", "", OpcionesResumen{}); err != nil || m != (TextoMarcado{}) {
		t.Errorf("sin nada marcado: %+v %v", m, err)
	}
}

// Sale entero, de arriba abajo y sin repetir en el comentario lo que ya dice; donde no hay texto
// debajo, se dice.
func TestTextoMarcadoEntero(t *testing.T) {
	t.Parallel()
	largo := strings.Repeat("palabra ", 60)
	marca := func(y float64, comentario string) string {
		return fmt.Sprintf("<< /Type /Annot /Subtype /Underline /Rect [0 %g 600 %g] /Contents (%s) /C [1 0 0] /QuadPoints [0 %g 600 %g 0 %g 600 %g] >>", y-3, y+9, comentario, y+9, y+9, y-3, y-3)
	}
	d := hojaDeTexto(t, "BT /F1 2 Tf 20 700 Td ("+largo+") Tj ET "+lineas("F1", 10, 20, 740, 12, "Uno *dos*"), "", "/Annots [9 0 R 10 0 R 11 0 R]",
		marca(700, ""), marca(740, "Uno *dos*"), marca(300, "una\\nfoto"))
	m, err := TextoMarcadoPDF(d, "md", "", OpcionesResumen{})
	quiero := "# Comments\n\n## Page 1\n\n> Uno \\*dos\\*\n\nUnderline, \\#ff0000 · Anonymous\n\n> " + strings.TrimSpace(largo) +
		"\n\nUnderline, \\#ff0000 · Anonymous\n\n> No text\n\nUnderline, \\#ff0000 · Anonymous: una foto\n"
	if err != nil || m.Texto != quiero {
		t.Errorf("%v\n%q", err, m.Texto)
	}
}

func TestEnMarkdown(t *testing.T) {
	t.Parallel()
	for s, quiero := range map[string]string{
		"1. Objeto (a) + b": `1\. Objeto (a) + b`, "- guion": `\- guion`, "3,5 kg": "3,5 kg", "a_b [c]<d>": `a\_b \[c\]\<d\>`, "2) dos": `2\) dos`,
	} {
		if hay := enMarkdown(s); hay != quiero {
			t.Errorf("%q: %q", s, hay)
		}
	}
}

func TestLaOperacionDelTextoMarcado(t *testing.T) {
	t.Parallel()
	d := revisadoEntreTres(t)
	r, err := ApplyToolOperation(d, map[string]string{"op": "texto-marcado", "formato": "csv", "idioma": "de", "rotulos": `{"Highlight":"Markiert"}`})
	var m TextoMarcado
	if err != nil || r.ContentType != "application/json" || r.NewDocument || json.Unmarshal(r.Data, &m) != nil || !strings.Contains(m.Texto, ";Markiert;#ffcc00;") {
		t.Errorf("%v %+v", err, m)
	}
	for _, campos := range []map[string]string{{"rotulos": "{"}, {"paginas": "9"}, {"lista": "comentarios", "paginas": "x"}} {
		campos["op"] = "texto-marcado"
		if _, err := ApplyToolOperation(d, campos); err == nil {
			t.Errorf("%v no da error", campos)
		}
	}
	// Solo unas páginas, y la hoja de todos los comentarios.
	for _, c := range []struct {
		lista, paginas string
		cuantos, filas int
	}{{"", "", 2, 3}, {"", "2", 1, 2}, {"comentarios", "", 4, 7}, {"comentarios", "2", 2, 3}} {
		r, err := ApplyToolOperation(d, map[string]string{"op": "texto-marcado", "formato": "csv", "lista": c.lista, "paginas": c.paginas, "idioma": "es"})
		var m TextoMarcado
		if err != nil || json.Unmarshal(r.Data, &m) != nil || m.Cuantos != c.cuantos || strings.Count(m.Texto, "\n") != c.filas {
			t.Errorf("%+v: %v\n%+v", c, err, m)
		}
	}
}

// Una fila por comentario con el número del resumen, y debajo lo que le contestan.
func TestLosComentariosEnUnaHoja(t *testing.T) {
	t.Parallel()
	d := revisadoEntreTres(t)
	rotulos := map[string]string{"columna-numero": "N.º", "respuesta": "Respuesta", "Accepted": "Aceptado", "#ffcc00": "Ámbar"}
	for pagina, quiero := range []string{
		"1;i (1);Highlight;ana;2026-03-01 10:00;Aceptado;Ámbar;naturales;Son laborables\n" +
			"1;i (1);Respuesta;Luis;2026-03-01 12:00;;;;Lo miro\n1;i (1);Respuesta;ana;;;;;Gracias\n" +
			"2;i (1);Text;Luis;2026-03-02 09:15;;;;Falta la fecha\n",
		"3;1 (2);Square;ana;2026-03-02 08:00;;;;\n4;1 (2);Caret;;;;;plazo;nuevo\n",
	} {
		m, err := ComentariosEnHojaPDF(d, "es", OpcionesResumen{Paginas: []int{pagina}, Rotulos: rotulos})
		if quiero = "\ufeffN.º;Page;Type;Author;Date;Status;Colour;Marked text;Comment\n" + quiero; err != nil || m.Texto != quiero {
			t.Errorf("%v\n%q", err, m.Texto)
		}
	}
	if m, err := ComentariosEnHojaPDF(paginasDePrueba(t, 1), "es", OpcionesResumen{}); err != nil || m != (TextoMarcado{}) {
		t.Errorf("sin comentarios: %+v %v", m, err)
	}
}
