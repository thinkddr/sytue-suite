// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"encoding/json"
	"slices"
)

// El objetivo de palabras de cada documento (`recuerdos.ts`). Es de quien escribe, no del
// documento: dos personas que coeditan no comparten meta. Vive en el almacén por persona.

// ObjetivoMaximo es el tope de palabras de un objetivo.
const ObjetivoMaximo = 1_000_000

const (
	claveObjetivos  = "sytue-docus-objetivos"
	topeDeObjetivos = 50 // los últimos documentos, para que no crezca sin fin
)

type objetivo struct {
	documento string
	palabras  int
}

// objetivos son los guardados, `[[documento, palabras], …]`, tolerando lo que no lo sea.
func objetivos() []objetivo {
	var filas [][]any
	if Personal == nil || json.Unmarshal([]byte(Personal.Leer(claveObjetivos)), &filas) != nil {
		return nil
	}
	var out []objetivo
	for _, f := range filas {
		if len(f) != 2 {
			continue
		}
		d, esTexto := f[0].(string)
		n, esNumero := f[1].(float64)
		if esTexto && esNumero && n > 0 && n == float64(int(n)) {
			out = append(out, objetivo{d, int(n)})
		}
	}
	return out
}

// ObjetivoDe es el de un documento; 0 si no tiene.
func ObjetivoDe(documento string) int {
	for _, o := range objetivos() {
		if o.documento == documento {
			return o.palabras
		}
	}
	return 0
}

// FijarObjetivo lo pone; 0 lo quita.
func FijarObjetivo(documento string, palabras int) {
	if Personal == nil || documento == "" {
		return
	}
	lista := slices.DeleteFunc(objetivos(), func(o objetivo) bool { return o.documento == documento })
	if palabras = min(max(palabras, 0), ObjetivoMaximo); palabras > 0 {
		lista = append([]objetivo{{documento, palabras}}, lista...)
	}
	filas := make([][2]any, 0, len(lista))
	for _, o := range lista[:min(len(lista), topeDeObjetivos)] {
		filas = append(filas, [2]any{o.documento, o.palabras})
	}
	if datos, err := json.Marshal(filas); err == nil {
		Personal.Poner(claveObjetivos, string(datos))
	}
}
