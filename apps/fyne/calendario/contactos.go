// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Libreta es de donde salen las sugerencias del campo de invitados: Sytue Contacts
// (`api.Contacts`). Solo se busca; ni invitar ni escribir en ella.
type Libreta interface {
	Search(ctx context.Context, q string, limite int) ([]api.Contact, error)
}

// esperaLibreta es lo que se espera sin teclear antes de preguntar (`CampoInvitado.tsx`).
const esperaLibreta = 200 * time.Millisecond

// sugerenciasDe es una entrada por dirección, la principal de cada contacto primero y sin
// repetir, como el redactor de Mail.
func sugerenciasDe(cs []api.Contact) []SugerenciaInvitado {
	var out []SugerenciaInvitado
	visto := map[string]bool{}
	for _, c := range cs {
		correos := slices.Clone(c.Emails)
		slices.SortStableFunc(correos, func(a, b api.ContactEmail) int {
			switch {
			case a.IsPrimary == b.IsPrimary:
				return 0
			case a.IsPrimary:
				return -1
			}
			return 1
		})
		for _, e := range correos {
			correo := strings.ToLower(strings.TrimSpace(e.Email))
			if correo == "" || visto[correo] {
				continue
			}
			visto[correo] = true
			out = append(out, SugerenciaInvitado{Nombre: strings.TrimSpace(c.FormattedName), Correo: strings.TrimSpace(e.Email)})
		}
	}
	return out
}
