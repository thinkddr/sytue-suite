// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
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
	marcas := slices.DeleteFunc(doc.marcasDeTexto(), func(m marcaDeTexto) bool { return !o.entra(m.Pagina) })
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
		if m.Grupo { // el tachado de lo que se reemplaza: lo dice el otro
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

// ComentariosEnHojaPDF escribe todos los comentarios en una hoja (CSV), en el orden y con el
// número del resumen: cada uno en su fila y, debajo, lo que le contestan.
func ComentariosEnHojaPDF(doc *PDFDoc, idioma string, o OpcionesResumen) (TextoMarcado, error) {
	comentarios := o.comentarios(doc)
	if len(comentarios) == 0 {
		return TextoMarcado{}, nil
	}
	r := &resumen{OpcionesResumen: o, doc: doc, rotulos: doc.Rotulos()}
	var filas [][]string
	for _, c := range comentarios {
		estado := ""
		if c.Estado != "None" {
			estado = r.rotulo(c.Estado)
		}
		numero, pagina := strconv.Itoa(c.numero), r.rotulos.conNumero(c.Pagina)
		filas = append(filas, []string{numero, pagina, r.rotulo(c.Tipo), c.Autor, fechaEscrita(c.fecha), estado, r.colorDe(c.AnotacionLeida), c.marcado, c.Texto})
		for _, x := range c.respuestas {
			f, _ := leerFechaPDF(x.Fecha)
			filas = append(filas, []string{numero, pagina, r.rotulo("respuesta"), x.Autor, fechaEscrita(f), "", "", "", x.Texto})
		}
	}
	datos, err := r.enHoja([]string{"numero", "pagina", "tipo", "autor", "fecha", "estado", "color", "texto", "comentario"}, filas, idioma)
	return TextoMarcado{Cuantos: len(comentarios), Texto: string(datos)}, err
}

// colorDe es su nombre, si lo tiene en la paleta de quien lo pide, o «#ffcc00».
func (r *resumen) colorDe(a AnotacionLeida) string {
	if a.Color == nil {
		return ""
	}
	return r.rotulo(colorHex(*a.Color))
}

func (r *resumen) marcadoEnHoja(marcas []marcaDeTexto, idioma string) ([]byte, error) {
	filas := make([][]string, len(marcas))
	for i, m := range marcas {
		filas[i] = []string{r.rotulos.conNumero(m.Pagina), m.texto, r.rotulo(m.Tipo), r.colorDe(m.AnotacionLeida), m.Autor, m.Texto}
	}
	return r.enHoja([]string{"pagina", "texto", "tipo", "color", "autor", "comentario"}, filas, idioma)
}

func (r *resumen) enHoja(columnas []string, filas [][]string, idioma string) ([]byte, error) {
	titulos := make([]string, len(columnas))
	for i, c := range columnas {
		titulos[i] = r.rotulo("columna-" + c)
	}
	celdas := make([][]celdaDeHoja, len(filas))
	for i, fila := range filas {
		for j, s := range fila {
			celdas[i] = append(celdas[i], celdaDeHoja{texto: s, esNumero: columnas[j] == "numero"})
		}
	}
	return hojaCSV(titulos, celdas, idioma)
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
		if c := r.colorDe(m.AnotacionLeida); c != "" {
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
	reMarcasDeMarkdown = expresion.Perezosa("[\\\\`*_\\[\\]<>#|~]")
	// reListaDeMarkdown son los principios de renglón que harían de él una lista o una raya.
	reListaDeMarkdown = expresion.Perezosa(`^(\d*)([-+=.)])`)
)

// enMarkdown deja el texto como texto, sin que nada de él dé formato.
func enMarkdown(s string) string {
	return reListaDeMarkdown.ReplaceAllString(reMarcasDeMarkdown.ReplaceAllString(s, `\$0`), `$1\$2`)
}
