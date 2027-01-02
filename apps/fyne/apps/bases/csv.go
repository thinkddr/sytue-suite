// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// Añadir las filas de un CSV a una tabla que ya existe (`lib/csv.ts`): leerlo, emparejar
// sus columnas con los campos y convertir cada valor como si se pegara (`valorPegado`).
// Crear una tabla nueva desde un CSV lo hace el servicio; esto no, porque no tiene esa
// operación: cada fila es un alta.

// maxFilasAnadidas es cuántas filas se añaden como mucho de una vez: cada una es una petición.
const maxFilasAnadidas = 2000

type hojaCsv struct {
	cabecera []string
	filas    [][]string
}

// leerCsv lee un CSV con fila de cabecera (RFC 4180): comillas dobles, saltos dentro de
// comillas y separador coma, punto y coma o tabulador, el que más salga en la primera
// línea. `ok` falso si no tiene cabecera o deja unas comillas sin cerrar. Las filas vacías
// se saltan. No es `encoding/csv`: ese no deja unas comillas sueltas dentro de una celda,
// que las hojas de cálculo escriben, y las dos plataformas tienen que leer lo mismo.
func leerCsv(texto string) (hojaCsv, bool) {
	s := strings.TrimPrefix(texto, "\uFEFF")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	cantidades := map[rune]int{}
	dentro := false
	for _, c := range strings.TrimLeft(s, " \n") {
		if c == '"' {
			dentro = !dentro
		}
		if dentro {
			continue
		}
		if c == '\n' {
			break
		}
		if c == ',' || c == ';' || c == '\t' {
			cantidades[c]++
		}
	}
	separador := ','
	for _, x := range ";\t" {
		if cantidades[x] > cantidades[separador] {
			separador = x
		}
	}
	filas := leerFilasDelimitadas(s, separador)
	filas = slices.DeleteFunc(filas, func(f []string) bool {
		return !slices.ContainsFunc(f, func(x string) bool { return strings.TrimSpace(x) != "" })
	})
	if len(filas) == 0 {
		return hojaCsv{}, false
	}
	cabecera := make([]string, len(filas[0]))
	for i, x := range filas[0] {
		cabecera[i] = strings.TrimSpace(x)
	}
	return hojaCsv{cabecera, filas[1:]}, true
}

// Se conservan las filas vacías para no desplazar las celdas al pegar.
func leerFilasDelimitadas(s string, separador rune) [][]string {
	filas := [][]string{nil}
	var celda strings.Builder
	entreComillas, comilla := false, false
	cerrar := func() {
		filas[len(filas)-1] = append(filas[len(filas)-1], celda.String())
		celda.Reset()
	}
	for _, c := range s {
		// comilla: la anterior fue una comilla dentro de comillas, que cierra salvo que
		// venga otra detrás («""» es una comilla escrita).
		if comilla {
			comilla = false
			if c == '"' {
				celda.WriteRune(c)
				continue
			}
			entreComillas = false
		}
		switch {
		case entreComillas && c == '"':
			comilla = true
		case entreComillas:
			celda.WriteRune(c)
		case c == '"' && celda.Len() == 0:
			entreComillas = true
		case c == separador:
			cerrar()
		case c == '\n':
			cerrar()
			filas = append(filas, nil)
		default:
			celda.WriteRune(c)
		}
	}
	if entreComillas && !comilla {
		return nil
	}
	cerrar()
	return filas
}

// camposDeCsv son los que se pueden rellenar desde un CSV: ni enlaces, ni fórmulas, ni adjuntos.
func camposDeCsv(campos []api.BasesField) []api.BasesField {
	var out []api.BasesField
	for _, c := range campos {
		if admiteDefecto(c) {
			out = append(out, c)
		}
	}
	return out
}

// emparejar es la columna que va a cada campo (por id), por nombre sin mirar tildes ni
// mayúsculas. Una columna va a un solo campo.
func emparejar(campos []api.BasesField, cabecera []string) map[string]int {
	out := map[string]int{}
	indices := map[string][]int{}
	for i, titulo := range cabecera {
		clave := buscar.Plegar(strings.TrimSpace(titulo))
		indices[clave] = append(indices[clave], i)
	}
	for _, c := range camposDeCsv(campos) {
		clave := buscar.Plegar(strings.TrimSpace(c.Name))
		if grupo := indices[clave]; len(grupo) > 0 {
			out[c.ID] = grupo[0]
			indices[clave] = grupo[1:]
		}
	}
	return out
}

// registrosDeCsv son los registros que salen del CSV con esas parejas. Un valor que no
// encaja en su campo se deja vacío y se cuenta; una fila que se queda sin ningún valor no
// se añade.
func registrosDeCsv(campos []api.BasesField, parejas map[string]int, filas [][]string) (nuevos []map[string]any, saltados int) {
	activos := camposDeCsv(campos)
	for _, fila := range filas {
		datos := map[string]any{}
		for _, c := range activos {
			i, hay := parejas[c.ID]
			if !hay || i >= len(fila) || strings.TrimSpace(fila[i]) == "" {
				continue
			}
			if v, vale := valorPegado(c, fila[i]); !vale {
				saltados++
			} else if v != nil {
				datos[c.ID] = v
			}
		}
		if len(datos) > 0 {
			nuevos = append(nuevos, datos)
		}
	}
	return nuevos, saltados
}
