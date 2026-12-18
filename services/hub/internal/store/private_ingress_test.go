// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import "testing"

func TestPuedeSerDuena(t *testing.T) {
	for subject, quiero := range map[string]bool{
		"ana": true, "": false, "email:ana@acme.test": false, string(make([]byte, 1025)): false,
	} {
		if puedeSerDuena(subject) != quiero {
			t.Errorf("puedeSerDuena(%.20q) = %v", subject, !quiero)
		}
	}
}
