// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// mejorDeGrupo es la foto con la que conviene quedarse de un grupo de repetidas: la
// favorita; si no, la de más píxeles, la que más pesa, la que trae la fecha de captura, la
// que se hizo antes y, a igualdad de todo, la de id menor. La web elige igual
// (`lib/mejorRepetida.ts`), con los mismos casos (`testdata/mejor-repetida.json`).
func mejorDeGrupo(fotos []api.Photo) string {
	if len(fotos) == 0 {
		return ""
	}
	si := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	return slices.MinFunc(fotos, func(a, b api.Photo) int {
		return cmp.Or(
			si(b.Favorite)-si(a.Favorite),
			cmp.Compare(b.Width*b.Height, a.Width*a.Height),
			cmp.Compare(b.SizeBytes, a.SizeBytes),
			si(b.TakenFromEXIF)-si(a.TakenFromEXIF),
			a.TakenAt.Compare(b.TakenAt),
			strings.Compare(a.ID, b.ID),
		)
	}).ID
}
