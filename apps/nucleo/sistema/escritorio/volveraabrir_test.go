// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"os"
	"strconv"
	"testing"
	"time"
)

// TestEsperarRelevo: sin relevo, o con uno que no es un proceso, no espera nada, y la variable
// no la heredan los programas que abra la app.
func TestEsperarRelevo(t *testing.T) {
	for _, v := range []string{"", "x", "-1", strconv.Itoa(os.Getpid())} {
		t.Setenv(relevo, v)
		antes := time.Now()
		EsperarRelevo()
		if d := time.Since(antes); d > time.Second {
			t.Errorf("con %q espera %v", v, d)
		}
		if _, hay := os.LookupEnv(relevo); hay {
			t.Errorf("con %q deja la variable puesta", v)
		}
	}
}
