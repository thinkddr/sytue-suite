// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// OrdenarDestinos filtra una lista de nombres por lo que se escribe y devuelve sus índices:
// primero los que empiezan por ello y después los que lo llevan dentro, cada grupo en su
// orden. Sin nada escrito, todos. Sin mayúsculas ni tildes, con la regla de la suite.
//
// Casos con la web en testdata/ir-a.json.
func OrdenarDestinos(nombres []string, consulta string) []int {
	q := buscar.Plegar(strings.TrimSpace(consulta))
	empiezan, dentro := []int{}, []int{}
	for i, n := range nombres {
		switch p := buscar.Plegar(strings.TrimSpace(n)); {
		case strings.HasPrefix(p, q):
			empiezan = append(empiezan, i)
		case strings.Contains(p, q):
			dentro = append(dentro, i)
		}
	}
	return append(empiezan, dentro...)
}
