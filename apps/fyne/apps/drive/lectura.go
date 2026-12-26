// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/bases/dominio"
	"git.sytue.eu/sytue/one/apps/nucleo/ia"
)

// # Markdown con formato y CSV como tabla (`lib/lectura.ts`)
//
// El fichero lo pudo escribir cualquiera: de aquí salen bloques de tipos cerrados y celdas
// de texto, nunca algo que se ejecute. Un enlace o una imagen se escriben con su dirección
// al lado y no se cargan: abrir un fichero no puede avisar a nadie. Los casos, los de la
// web en `testdata/mejoras.json`.

// BloqueMd es un bloque de un Markdown. Tipo: h1, h2, h3, p, cita, li, codigo o raya.
type BloqueMd struct {
	Tipo   string
	Trozos []ia.Trozo
	// Marca (solo en `li`) es «•», «3.», «☐» o «☑»; Nivel, cuánto va sangrado.
	Marca string
	Nivel int
	Texto string // solo en `codigo`
}

const (
	// topeBloques son los que se pintan: un fichero de un megabyte de «#» no cuelga la vista.
	topeBloques = 5000
	// topeLinea: un renglón más largo se enseña sin formato.
	topeLinea = 4000
	// bajo sustituye al guion bajo de «snake_case»: dentro de una palabra no es cursiva.
	bajo = "\uE000"
)

var (
	mdTitulo = regexp.MustCompile(`^ {0,3}(#{1,6})\s+(.*?)\s*#*$`)
	mdLista  = regexp.MustCompile(`^(\s*)([-*+]|\d{1,9}[.)])\s+(?:\[([ xX])\]\s+)?(.*)$`)
	mdCita   = regexp.MustCompile(`^ {0,3}>\s?(.*)$`)
	mdRaya   = regexp.MustCompile(`^ {0,3}(?:(?:-\s*){3,}|(?:\*\s*){3,}|(?:_\s*){3,})$`)
	mdValla  = regexp.MustCompile("^ {0,3}(```|~~~)")
	mdEnlace = regexp.MustCompile(`(!?)\[([^\]]*)\]\(\s*<?([^()\s>]+)>?[^()]*\)`)
	mdCodigo = regexp.MustCompile("`([^`]+)`")
)

func trozosMd(texto string) []ia.Trozo {
	if utf8.RuneCountInString(texto) > topeLinea {
		return []ia.Trozo{{Texto: texto}}
	}
	plano := mdEnlace.ReplaceAllStringFunc(texto, func(s string) string {
		m := mdEnlace.FindStringSubmatch(s)
		rotulo, destino := m[2], m[3]
		switch {
		case m[1] != "" && rotulo != "":
			return rotulo
		case m[1] != "" || rotulo == "" || rotulo == destino:
			return destino
		}
		return rotulo + " (" + destino + ")"
	})
	plano = protegerBajos(mdCodigo.ReplaceAllString(plano, "$1"))
	trozos := ia.TrozosDe(plano)
	for i := range trozos {
		trozos[i].Texto = strings.ReplaceAll(trozos[i].Texto, bajo, "_")
	}
	return trozos
}

// protegerBajos cambia por `bajo` los guiones bajos entre dos letras o cifras.
func protegerBajos(s string) string {
	palabra := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }
	rs := []rune(s)
	var b strings.Builder
	for i, r := range rs {
		if r == '_' && i > 0 && i+1 < len(rs) && palabra(rs[i-1]) && palabra(rs[i+1]) {
			b.WriteString(bajo)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// lectorMd va juntando los bloques.
type lectorMd struct {
	out     []BloqueMd
	parrafo []string
	codigo  []string
	valla   string // la que abrió el bloque de código; vacía, fuera de uno
}

func (l *lectorMd) cerrar() {
	if len(l.parrafo) > 0 {
		l.out = append(l.out, BloqueMd{Tipo: "p", Trozos: trozosMd(strings.Join(l.parrafo, " "))})
	}
	l.parrafo = nil
}

func (l *lectorMd) bloque(b BloqueMd) {
	l.cerrar()
	l.out = append(l.out, b)
}

func (l *lectorMd) cerrarCodigo() {
	l.out = append(l.out, BloqueMd{Tipo: "codigo", Texto: strings.Join(l.codigo, "\n")})
	l.codigo, l.valla = nil, ""
}

func (l *lectorMd) linea(s string) {
	if l.valla != "" {
		if strings.HasPrefix(strings.TrimSpace(s), l.valla) {
			l.cerrarCodigo()
			return
		}
		l.codigo = append(l.codigo, s)
		return
	}
	if m := mdValla.FindStringSubmatch(s); m != nil {
		l.cerrar()
		l.valla = m[1]
		return
	}
	switch {
	case strings.TrimSpace(s) == "":
		l.cerrar()
	case utf8.RuneCountInString(s) > topeLinea:
		l.parrafo = append(l.parrafo, strings.TrimSpace(s))
	case mdRaya.MatchString(s):
		l.bloque(BloqueMd{Tipo: "raya"})
	case mdTitulo.MatchString(s):
		m := mdTitulo.FindStringSubmatch(s)
		l.bloque(BloqueMd{Tipo: []string{"h1", "h2", "h3"}[min(len(m[1]), 3)-1], Trozos: trozosMd(m[2])})
	case mdLista.MatchString(s):
		m := mdLista.FindStringSubmatch(s)
		marca := "•"
		switch {
		case m[3] == " ":
			marca = "☐"
		case m[3] != "":
			marca = "☑"
		case m[2][0] >= '0' && m[2][0] <= '9':
			marca = m[2][:len(m[2])-1] + "."
		}
		nivel := utf8.RuneCountInString(strings.ReplaceAll(m[1], "\t", "    ")) / 2
		l.bloque(BloqueMd{Tipo: "li", Marca: marca, Nivel: min(nivel, 5), Trozos: trozosMd(m[4])})
	case mdCita.MatchString(s):
		l.bloque(BloqueMd{Tipo: "cita", Trozos: trozosMd(mdCita.FindStringSubmatch(s)[1])})
	default:
		l.parrafo = append(l.parrafo, strings.TrimSpace(s))
	}
}

// normalizar quita la marca de orden de bytes y deja los saltos de línea en «\n».
func normalizar(texto string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.TrimPrefix(texto, "\ufeff"), "\r\n", "\n"), "\r", "\n")
}

// LeerMarkdown son los bloques de un Markdown.
func LeerMarkdown(texto string) []BloqueMd {
	var l lectorMd
	for s := range strings.SplitSeq(normalizar(texto), "\n") {
		if len(l.out) >= topeBloques {
			break
		}
		l.linea(s)
	}
	l.cerrar()
	if l.valla != "" { // una valla sin cerrar llega hasta el final
		l.cerrarCodigo()
	}
	return l.out
}

// Lo que se enseña de una tabla.
const (
	topeFilas    = 500
	topeColumnas = 50
)

// LeerTabla parte un CSV (RFC 4180) en filas: comillas dobles, saltos dentro de las
// comillas y separador coma, punto y coma, tabulador o barra, el que más salga en la primera
// línea. Unas comillas sin cerrar llegan hasta el final en vez de dar error: esto es para
// mirar. `recortada` dice que había más de lo que se enseña.
func LeerTabla(texto string) (filas [][]string, recortada bool) {
	s := normalizar(texto)
	primera, _, _ := strings.Cut(s, "\n")
	separador := ','
	for _, r := range ";\t|" {
		if strings.Count(primera, string(r)) > strings.Count(primera, string(separador)) {
			separador = r
		}
	}
	var fila []string
	var celda strings.Builder
	dentro := false
	cerrarCelda := func() {
		if len(fila) < topeColumnas {
			fila = append(fila, celda.String())
		} else {
			recortada = true
		}
		celda.Reset()
	}
	cerrarFila := func() {
		cerrarCelda()
		if strings.TrimSpace(strings.Join(fila, "")) != "" {
			filas = append(filas, fila)
		}
		fila = nil
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if len(filas) >= topeFilas {
			return filas, true
		}
		switch c := rs[i]; {
		case dentro && c == '"' && i+1 < len(rs) && rs[i+1] == '"':
			celda.WriteRune('"')
			i++
		case dentro && c == '"':
			dentro = false
		case dentro:
			celda.WriteRune(c)
		case c == '"' && celda.Len() == 0:
			dentro = true
		case c == separador:
			cerrarCelda()
		case c == '\n':
			cerrarFila()
		default:
			celda.WriteRune(c)
		}
	}
	if celda.Len() > 0 || len(fila) > 0 {
		cerrarFila()
	}
	return filas, recortada
}

// FormaTexto es cómo estaba escrito un fichero: al guardarlo vuelve a quedar igual.
type FormaTexto struct{ BOM, CRLF bool }

var errNoUTF8 = errors.New("drive: el fichero no es UTF-8")

// LeerTexto da el texto de un fichero para editarlo. Con error si no es UTF-8: guardarlo lo
// estropearía.
func LeerTexto(datos []byte) (string, FormaTexto, error) {
	if !utf8.Valid(datos) {
		return "", FormaTexto{}, errNoUTF8
	}
	s, bom := strings.CutPrefix(string(datos), "\ufeff")
	forma := FormaTexto{BOM: bom, CRLF: strings.Contains(s, "\r\n")}
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s), forma, nil
}

// CerrarTexto lo deja como estaba escrito.
func CerrarTexto(texto string, f FormaTexto) string {
	if f.CRLF {
		texto = strings.ReplaceAll(texto, "\n", "\r\n")
	}
	if f.BOM {
		texto = "\ufeff" + texto
	}
	return texto
}

// EscribirTabla son las filas como CSV, con la marca de orden de bytes que Excel necesita
// para los acentos. El nombre de un fichero lo pudo poner otro: CeldaCSV evita que una hoja
// de cálculo tome el que empieza por «=» por una fórmula.
func EscribirTabla(filas [][]string) string {
	var b strings.Builder
	b.WriteString("\ufeff")
	for _, f := range filas {
		for i, x := range f {
			if i > 0 {
				b.WriteByte(',')
			}
			x = dominio.CeldaCSV(x)
			if strings.ContainsAny(x, "\",\r\n") {
				x = `"` + strings.ReplaceAll(x, `"`, `""`) + `"`
			}
			b.WriteString(x)
		}
		b.WriteString("\r\n")
	}
	return b.String()
}
