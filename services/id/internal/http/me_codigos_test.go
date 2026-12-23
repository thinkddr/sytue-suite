// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// TestCodigosQueQuedanEnMe: el recuento va solo cuando se sabe. Un cero inventado —sin
// segundo paso, o con la consulta caída— haría que «Mi cuenta» alarmara a quien tiene los
// diez códigos guardados.
func TestCodigosQueQuedanEnMe(t *testing.T) {
	casos := []struct {
		nombre      string
		segundoPaso bool
		quedan      int
		err         error
		quiero      any // nil: el campo no va
		cuenta      bool
	}{
		{"los diez", true, 10, nil, 10, true},
		{"gastados todos, y contados", true, 0, nil, 0, true},
		{"no se pudieron contar", true, 0, errors.New("base caída"), nil, true},
		{"sin segundo paso ni se pregunta", false, 7, nil, nil, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			out := map[string]any{"id": "u"}
			contado := false
			yo := domain.User{ID: "u", MFAEnabled: c.segundoPaso}
			ponerCodigosQueQuedan(t.Context(), out, yo, func(_ context.Context, id string) (int, error) {
				contado = true
				// Los de la propia persona, no los de otra.
				if id != "u" {
					t.Errorf("cuenta los de %q", id)
				}
				return c.quedan, c.err
			})
			if v := out["recovery_codes_left"]; v != c.quiero {
				t.Errorf("recovery_codes_left = %v, quiero %v", v, c.quiero)
			}
			if _, va := out["recovery_codes_left"]; va != (c.quiero != nil) {
				t.Errorf("el campo va = %v", va)
			}
			if contado != c.cuenta {
				t.Errorf("contado = %v, quiero %v", contado, c.cuenta)
			}
			// Solo el número: ni los códigos ni su resumen.
			if len(out) > 2 {
				t.Errorf("sobran campos: %v", out)
			}
		})
	}
}
