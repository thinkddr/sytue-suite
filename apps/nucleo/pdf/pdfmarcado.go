// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Lo marcado: el texto que se ha resaltado, subrayado o tachado, en una lista para copiarla o
// guardarla aparte del documento.

// TextoMarcado es la lista, ya escrita.
type TextoMarcado struct {
	Cuantos int    `json:"cuantos"`
	Texto   string `json:"texto"`
}

type marcaDeTexto struct {
	AnotacionLeida
	texto string
	vista [4]float64
}

// TextoMarcadoPDF escribe lo marcado en «txt» (o vacío), «csv» o «md».
func TextoMarcadoPDF(doc *PDFDoc, formato, idioma string, o OpcionesResumen) (TextoMarcado, error) {
	marcas := doc.marcasDeTexto()
	r := &resumen{OpcionesResumen: o, doc: doc, rotulos: doc.Rotulos()}
	out := TextoMarcado{Cuantos: len(marcas)}
	var err error
	switch {
	case formato != "" && formato != "txt" && formato != "csv" && formato != "md":
		err = inputError(fmt.Sprintf("%q is not a format: use txt, csv or md.", formato))
	case len(marcas) == 0:
	case formato == "csv":
		var datos []byte
		datos, err = r.marcadoEnHoja(marcas, idioma)
		out.Texto = string(datos)
	default:
		out.Texto = r.marcadoEscrito(marcas, formato == "md")
	}
	return out, err
}

// marcasDeTexto son las del documento, de arriba abajo en cada página.
func (d *PDFDoc) marcasDeTexto() []marcaDeTexto {
	leidas := d.AnotacionesDelDocumento()
	var out []marcaDeTexto
	for i, texto := range d.textosMarcados(leidas) {
		m := marcaDeTexto{AnotacionLeida: leidas[i], texto: texto}
		if !esMarcaDeTexto(m.Tipo) {
			continue
		}
		if m.Grupo && m.RespuestaA != nil { // el tachado de lo que se reemplaza: lo dice el otro
			m.Texto = cmp.Or(m.Texto, leidas[*m.RespuestaA].Texto)
		}
		m.Texto = strings.Join(strings.Fields(m.Texto), " ")
		if m.Texto == texto { // hay visores que copian lo marcado en el comentario
			m.Texto = ""
		}
		if p, err := d.Pagina(m.Pagina); err == nil {
			m.vista = rectEn(matrizBase(p), m.Rect)
		}
		out = append(out, m)
	}
	slices.SortStableFunc(out, func(a, b marcaDeTexto) int {
		return cmp.Or(a.Pagina-b.Pagina, cmp.Compare(a.vista[1], b.vista[1]), cmp.Compare(a.vista[0], b.vista[0]))
	})
	return out
}

// colorDe es su nombre, si lo tiene en la paleta de quien lo pide, o «#ffcc00».
func (r *resumen) colorDe(m marcaDeTexto) string {
	if m.Color == nil {
		return ""
	}
	return r.rotulo(colorHex(*m.Color))
}

func (r *resumen) marcadoEnHoja(marcas []marcaDeTexto, idioma string) ([]byte, error) {
	titulos := []string{"pagina", "texto", "tipo", "color", "autor", "comentario"}
	for i, c := range titulos {
		titulos[i] = r.rotulo("columna-" + c)
	}
	filas := make([][]celdaDeHoja, len(marcas))
	for i, m := range marcas {
		for _, s := range []string{r.rotulos.conNumero(m.Pagina), m.texto, r.rotulo(m.Tipo), r.colorDe(m), m.Autor, m.Texto} {
			filas[i] = append(filas[i], celdaDeHoja{texto: s})
		}
	}
	return hojaCSV(titulos, filas, idioma)
}

// marcadoEscrito va por páginas: cada texto y, debajo, de quién es y lo que dice de él.
func (r *resumen) marcadoEscrito(marcas []marcaDeTexto, md bool) string {
	titulo, pagina, cita, sangria := "", "", "", "  "
	limpio := func(s string) string { return s }
	if md {
		titulo, pagina, cita, sangria, limpio = "# ", "## ", "> ", "\n", enMarkdown
	}
	var b strings.Builder
	b.WriteString(titulo + limpio(r.rotulo("titulo")) + "\n")
	antes := -1
	for _, m := range marcas {
		if m.Pagina != antes {
			b.WriteString("\n" + pagina + limpio(r.nombreDePagina(m.Pagina)) + "\n")
			antes = m.Pagina
		}
		que := r.rotulo(m.Tipo)
		if c := r.colorDe(m); c != "" {
			que += ", " + c
		}
		que += " · " + cmp.Or(m.Autor, r.rotulo("anonimo"))
		if m.Texto != "" {
			que += ": " + m.Texto
		}
		b.WriteString("\n" + cita + limpio(cmp.Or(m.texto, r.rotulo("sintexto"))) + "\n" + sangria + limpio(que) + "\n")
	}
	return b.String()
}

var (
	reMarcasDeMarkdown = regexp.MustCompile("[\\\\`*_\\[\\]<>#|~]")
	// reListaDeMarkdown son los principios de renglón que harían de él una lista o una raya.
	reListaDeMarkdown = regexp.MustCompile(`^(\d*)([-+=.)])`)
)

// enMarkdown deja el texto como texto, sin que nada de él dé formato.
func enMarkdown(s string) string {
	return reListaDeMarkdown.ReplaceAllString(reMarcasDeMarkdown.ReplaceAllString(s, `\$0`), `$1\$2`)
}
