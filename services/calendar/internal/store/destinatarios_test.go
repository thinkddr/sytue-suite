// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"slices"
	"testing"
)

func TestDestinatarios(t *testing.T) {
	r := DueReminder{OwnerSub: "dueño"}
	descartado := DueReminder{OwnerSub: "dueño", Descartado: true}
	otros := []string{"ana", "email:bea@ex.com"}
	for nombre, c := range map[string]struct {
		r             DueReminder
		otros, faltan []string
		quiero        []string
	}{
		"sin compartir":                        {r, nil, nil, []string{"dueño"}},
		"compartido":                           {r, otros, nil, []string{"dueño", "ana", "email:bea@ex.com"}},
		"el dueño lo descartó, los demás no":   {descartado, otros, nil, otros},
		"descartado y sin compartir":           {descartado, nil, nil, nil},
		"dos permisos de la misma persona":     {r, []string{"ana", "ana"}, nil, []string{"dueño", "ana"}},
		"solo a quien le falta":                {r, otros, []string{"ana"}, []string{"ana"}},
		"a quien le falta ya no lo ve":         {r, nil, []string{"ana"}, nil},
		"nadie pendiente":                      {r, otros, []string{}, nil},
		"le falta al dueño, que lo ha quitado": {descartado, otros, []string{"dueño"}, nil},
	} {
		if got := destinatarios(c.r, c.otros, c.faltan); !slices.Equal(got, c.quiero) {
			t.Errorf("%s: %v, quiero %v", nombre, got, c.quiero)
		}
	}
}
