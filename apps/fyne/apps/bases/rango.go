// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"regexp"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// El rango de celdas marcado con Mayús+flechas (o Mayús+clic): qué abarca, el texto con el
// que se copia —el mismo que `pegar` sabe pegar—, rellenar hacia abajo y vaciar. Espejo de
// `lib/rango.ts`.

// rango es un rectángulo de celdas, las dos esquinas incluidas.
type rango struct{ desde, hasta celda }

// cambioDeFila son los valores nuevos de un registro, por campo.
type cambioDeFila struct {
	registro api.BasesRecord
	datos    map[string]any
}

// rangoEntre es el rectángulo entre dos celdas, da igual cuál sea cuál.
func rangoEntre(a, b celda) rango {
	return rango{
		celda{min(a.fila, b.fila), min(a.col, b.col)},
		celda{max(a.fila, b.fila), max(a.col, b.col)},
	}
}

// celdas es cuántas abarca.
func (r rango) celdas() int {
	return (r.hasta.fila - r.desde.fila + 1) * (r.hasta.col - r.desde.col + 1)
}

var saltosDeCelda = regexp.MustCompile(`[\t\r\n]+`)

// textoDeRango es el rango como lo copia una hoja de cálculo: tabuladores entre columnas y
// saltos entre filas. Un salto o un tabulador DENTRO de una celda se cambia por un espacio:
// partiría el bloque al pegarlo.
func textoDeRango(r rango, textoDe func(celda) string) string {
	filas := make([]string, 0, r.hasta.fila-r.desde.fila+1)
	for fila := r.desde.fila; fila <= r.hasta.fila; fila++ {
		celdas := make([]string, 0, r.hasta.col-r.desde.col+1)
		for col := r.desde.col; col <= r.hasta.col; col++ {
			celdas = append(celdas, saltosDeCelda.ReplaceAllString(textoDe(celda{fila, col}), " "))
		}
		filas = append(filas, strings.Join(celdas, "\t"))
	}
	return strings.Join(filas, "\n")
}

// planDeRelleno es rellenar hacia abajo: la primera fila del rango se copia en las demás;
// con una sola fila, se copia en ella la de encima (como Ctrl+D en una hoja). Los enlaces,
// las fórmulas y los adjuntos no se rellenan, y una celda que ya vale eso no se vuelve a
// escribir.
func planDeRelleno(campos []api.BasesField, registros []api.BasesRecord, r rango) []cambioDeFila {
	origen := r.desde.fila
	if r.desde.fila == r.hasta.fila {
		origen--
	} else {
		r.desde.fila++
	}
	if origen < 0 || origen >= len(registros) {
		return nil
	}
	return porFilas(campos, registros, r, func(c api.BasesField) any { return registros[origen].Data[c.ID] })
}

// planDeVaciado es vaciar las celdas del rango que se pueden escribir y tienen algo.
func planDeVaciado(campos []api.BasesField, registros []api.BasesRecord, r rango) []cambioDeFila {
	return porFilas(campos, registros, r, func(api.BasesField) any { return nil })
}

func porFilas(campos []api.BasesField, registros []api.BasesRecord, r rango, valor func(api.BasesField) any) []cambioDeFila {
	var out []cambioDeFila
	for fila := r.desde.fila; fila <= min(r.hasta.fila, len(registros)-1); fila++ {
		datos := map[string]any{}
		for col := r.desde.col; col <= min(r.hasta.col, len(campos)-1); col++ {
			c := campos[col]
			if v := valor(c); admiteDefecto(c) && textoDeValor(registros[fila].Data[c.ID]) != textoDeValor(v) {
				datos[c.ID] = v
			}
		}
		if len(datos) > 0 {
			out = append(out, cambioDeFila{registros[fila], datos})
		}
	}
	return out
}
