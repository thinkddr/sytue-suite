// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

func TestCitaEnJS(t *testing.T) {
	for _, c := range []struct {
		js, nombre string
		quiero     bool
	}{
		{`AFSimple_Calculate("SUM", new Array("iva"));`, "iva", true},
		{`getField('iva').value`, "iva", true},
		{`iva + "iva"`, "iva", true}, // la primera aparición no va citada
		{`"aa"`, "a", false},
		{`"a.b"`, "a", false},
		{`'iva"`, "iva", false},
		{`iva`, "iva", false},
		{`"iva`, "iva", false},
		{`""`, "", false},
		{`"it's"`, "it's", true},
		{``, "iva", false},
	} {
		if v := citaEnJS(c.js, c.nombre); v != c.quiero {
			t.Errorf("citaEnJS(%q, %q) = %v", c.js, c.nombre, v)
		}
		// Lo mismo que buscar el literal entero, que es lo que hacía antes.
		antes := c.nombre != "" && (strings.Contains(c.js, `"`+c.nombre+`"`) || strings.Contains(c.js, `'`+c.nombre+`'`))
		if antes != c.quiero {
			t.Errorf("%q en %q: antes daba %v", c.nombre, c.js, antes)
		}
	}
}
