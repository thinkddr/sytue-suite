// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"encoding/json"
	"slices"
	"time"
)

// «Ver después»: la cola de cada persona en este dispositivo. Son solo ids, en orden de
// llegada: el título y el póster se piden, y así un vídeo borrado o al que ya no se tiene
// acceso desaparece sin dejar rastro. Es la pareja de lib/despues.ts, con los mismos
// casos (testdata/despues.json).

const (
	// DespuesMax son los que caben.
	DespuesMax = 50
	// CuentaAtras es lo que se espera antes de pasar al siguiente, con «Cancelar» a la vista.
	CuentaAtras = 8 * time.Second
)

// LeerDespues es la cola guardada, sin basura ni repetidos.
func LeerDespues(crudo string) []string {
	var ids, out []string
	if json.Unmarshal([]byte(crudo), &ids) != nil {
		return nil
	}
	for _, id := range ids {
		if id != "" && !slices.Contains(out, id) && len(out) < DespuesMax {
			out = append(out, id)
		}
	}
	return out
}

// AlternarDespues es la cola con ese vídeo al final, o sin él si ya estaba.
func AlternarDespues(cola []string, id string) []string {
	if slices.Contains(cola, id) {
		return sinID(cola, id)
	}
	if len(cola) >= DespuesMax {
		return cola
	}
	return append(slices.Clone(cola), id)
}

func sinID(cola []string, id string) []string {
	return slices.DeleteFunc(slices.Clone(cola), func(x string) bool { return x == id })
}

// TrasAcabar es, al acabar un vídeo, la cola sin él y cuál va después: el que lo seguía o,
// si no estaba en la cola, el primero. "" si no queda ninguno.
func TrasAcabar(cola []string, id string) (resto []string, siguiente string) {
	i := max(slices.Index(cola, id), 0)
	resto = sinID(cola, id)
	switch {
	case len(resto) == 0:
		return resto, ""
	case i < len(resto):
		return resto, resto[i]
	default:
		return resto, resto[0]
	}
}

// despues es la cola de quien está dentro.
func (a *App) despues() []string { return LeerDespues(a.leerDe(claveDespues)) }
