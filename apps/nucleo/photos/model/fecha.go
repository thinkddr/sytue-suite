// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"fmt"
	"strings"
	"time"
)

// LimiteDeFecha convierte `desde` —`2019`, `2019-07` o `2019-07-14`— en el primer
// instante del periodo siguiente, en UTC como la fecha guardada: la página empieza por
// la foto más reciente de ese periodo (`cursorDeFecha` del servicio).
func LimiteDeFecha(desde string) (time.Time, error) {
	desde = strings.TrimSpace(desde)
	var (
		t   time.Time
		err error
	)
	switch len(desde) {
	case 4:
		t, err = time.Parse("2006", desde)
		t = t.AddDate(1, 0, 0)
	case 7:
		t, err = time.Parse("2006-01", desde)
		t = t.AddDate(0, 1, 0)
	case 10:
		t, err = time.Parse("2006-01-02", desde)
		t = t.AddDate(0, 0, 1)
	default:
		return time.Time{}, fmt.Errorf("%w: fecha %q, se espera AAAA, AAAA-MM o AAAA-MM-DD", ErrInvalidInput, desde)
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: fecha %q ilegible", ErrInvalidInput, desde)
	}
	return t, nil
}
