// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
Los adjuntos de una cartera PDF (`/Collection`), por carpetas y con sus columnas: el
`portfolio.ts` de la web, con su misma regla.

El motor los da ya en el orden que pide el documento, cada uno con su carpeta y lo que
dice de él cada columna en un formato neutro: la fecha y la hora como las escribió el
documento, sin zona («2025-03-01T12:00:00»), y los números con punto. Aquí se agrupan
por carpeta —en el orden del árbol, también las vacías— y cada valor se escribe en el
idioma de quien lo lee.
*/

// grupoDeCarpeta son los adjuntos de una carpeta; `carpeta` es su ruta, vacía en la raíz.
type grupoDeCarpeta struct {
	carpeta  string
	adjuntos []Adjunto
}

// porCarpetas es `porCarpetas`: la raíz la primera y, si está vacía, no se da; una
// carpeta vacía sí, que el autor la puso. Un adjunto de una carpeta que la lista no
// tiene va a la raíz. Sin cartera, un grupo.
func porCarpetas(adjuntos []Adjunto, p *Portfolio) []grupoDeCarpeta {
	grupos := []grupoDeCarpeta{{}}
	donde := map[string]int{"": 0}
	if p != nil {
		for _, c := range p.Carpetas {
			if _, ya := donde[c]; !ya {
				donde[c] = len(grupos)
				grupos = append(grupos, grupoDeCarpeta{carpeta: c})
			}
		}
	}
	for _, a := range adjuntos {
		i := donde[a.Carpeta] // la que no está da 0: la raíz
		grupos[i].adjuntos = append(grupos[i].adjuntos, a)
	}
	if len(grupos[0].adjuntos) == 0 {
		return grupos[1:]
	}
	return grupos
}

// enLaFicha son las columnas que la ficha ya enseña: el nombre, la descripción y el
// tamaño.
var enLaFicha = map[string]bool{"nombre": true, "descripcion": true, "tamano": true}

// lineasDeColumnas son las líneas «Columna: valor» de un adjunto, en el orden de las
// columnas.
func lineasDeColumnas(a Adjunto, p *Portfolio, l i18n.Locale) []string {
	if p == nil {
		return nil
	}
	if l == "" {
		// Sin idioma (una pantalla sin montar del todo), el de respaldo: las fechas y los
		// números de `i18n` no tienen formato para «» y saldrían vacíos o sin coma.
		l = i18n.Default
	}
	var out []string
	for _, c := range p.Columnas {
		if v := a.Valores[c.Clave]; v != "" && !enLaFicha[c.Tipo] {
			out = append(out, c.Nombre+": "+valorDeColumna(c, v, l))
		}
	}
	return out
}

var numeroNeutro = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// valorDeColumna escribe un valor en el idioma. Lo que no es del tipo de su columna
// —un texto en una de números— se enseña como lo escribió el autor.
func valorDeColumna(c ColumnaPortfolio, v string, l i18n.Locale) string {
	switch c.Tipo {
	case "fecha", "modificado", "creado":
		// Sin zona: es el día que dice el documento, aquí y en cualquier otra parte.
		if t, err := time.Parse("2006-01-02T15:04:05", v); err == nil {
			return i18n.FormatDate(l, t)
		}
	case "numero", "tamano", "comprimido":
		if !numeroNeutro.MatchString(v) {
			return v
		}
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return v
		}
		if c.Tipo == "numero" {
			return i18n.FormatNumber(l, n)
		}
		return i18n.FormatBytes(l, n)
	}
	return v
}

// esPDF dice si un adjunto es un PDF que se puede abrir aquí: por el tipo que declara
// o por el nombre.
func esPDF(a Adjunto) bool {
	return a.Tipo == "application/pdf" || strings.HasSuffix(strings.ToLower(a.Nombre), ".pdf")
}

// idDeAdjunto es `idDeAdjunto`: el nombre no basta, que dos pueden llamarse igual.
func idDeAdjunto(a Adjunto) string { return fmt.Sprintf("%d:%s", a.Cual, a.Nombre) }

// esInicial es `esInicial`: si es el documento que su cartera abre al empezar.
func esInicial(a Adjunto, p *Portfolio) bool {
	return p != nil && p.Inicial != "" && p.Inicial == a.Nombre && p.InicialCual == a.Cual
}

// camposDeAdjunto son los de `/pdf/attachment`: el nombre y, si hay otro que se
// llame igual, cuál.
func camposDeAdjunto(a Adjunto) map[string]string {
	campos := map[string]string{"nombre": a.Nombre}
	if a.Cual > 0 {
		campos["cual"] = strconv.Itoa(a.Cual)
	}
	return campos
}
