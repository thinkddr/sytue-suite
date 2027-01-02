// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package camino

import (
	"strings"
	"testing"
)

func TestLosTrazadosPasanAPDF(t *testing.T) {
	for _, c := range []struct{ d, sale string }{
		{"M10 20L30 40Z", "10 20 m|30 40 l|h"},
		{"M 10 20 L 30 40", "10 20 m|30 40 l"},
		{"M2.5 6h7", "2.5 6 m|9.5 6 l"},
		{"M3 3l6 6M9 3l-6 6", "3 3 m|9 9 l|9 3 m|3 9 l"},
		{"M2.5 6.3 5 8.8 9.5 3.5", "2.5 6.3 m|5 8.8 l|9.5 3.5 l"},
		{"M2.5 3h7v6.5h-7Z M4 1.5V4", "2.5 3 m|9.5 3 l|9.5 9.5 l|2.5 9.5 l|h|4 1.5 m|4 4 l"},
		{"M0 0Q3 3 6 0", "0 0 m|2 2 4 2 6 0 c"},
		{"M10 0A10 10 0 0 1 0 10", "10 0 m|10 5.523 5.523 10 0 10 c"},
		{"M1 1a0 5 0 0 1 2 2", "1 1 m|3 3 l"},
		{"M1-1.5.5.25", "1 -1.5 m|0.5 0.25 l"},
		{"M1 1 X 5 5 L 2 2", "1 1 m"}, // lo que no se entiende acaba el trazado
		{"M1 1L", "1 1 m"},
		{"", ""},
	} {
		if got := strings.Join(PDF(c.d), "|"); got != c.sale {
			t.Errorf("PDF(%q) = %s, quiere %s", c.d, got, c.sale)
		}
	}
}
