// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// MaxSelectedPages bounds page expansion for device and HTTP requests.
const (
	MaxSelectedPages = 10000
	// MaxInputFiles bounds a single PDF combination request.
	MaxInputFiles = 64
)

const faltanLasPaginas = `Give the pages, for example "1,3,5-8".`

// InputError describes an invalid PDF operation selected by its caller.
type InputError struct {
	Message string
	// Code and Params, when the screen can say more than «bad request».
	Code   string
	Params map[string]string
}

func (e *InputError) Error() string   { return e.Message }
func inputError(message string) error { return &InputError{Message: message} }

// ParsePageSelection preserves ordering and repeated pages in a 1-based selection.
func ParsePageSelection(spec string, total int) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, inputError(faltanLasPaginas)
	}
	var out []int
	for trozo := range strings.SplitSeq(spec, ",") {
		trozo = strings.TrimSpace(trozo)
		if trozo == "" {
			continue
		}
		desde, hasta, err := parsePageRange(trozo)
		if err != nil {
			return nil, err
		}
		if desde < 1 || desde > total || hasta < 1 || hasta > total {
			return nil, &InputError{
				Code: "pdf_page_missing", Params: map[string]string{"total": strconv.Itoa(total)},
				Message: fmt.Sprintf("Page %s does not exist: the document has %d.", trozo, total),
			}
		}
		paso := 1
		if hasta < desde {
			paso = -1 // «8-5» es válido y significa esas páginas al revés
		}
		for p := desde; ; p += paso {
			out = append(out, p-1) // a 0-based, en un solo sitio
			if len(out) > MaxSelectedPages {
				return nil, inputError(fmt.Sprintf(
					"Too many pages in a single request (maximum %d).", MaxSelectedPages,
				))
			}
			if p == hasta {
				break
			}
		}
	}
	if len(out) == 0 {
		return nil, inputError(faltanLasPaginas)
	}
	return out, nil
}

// parsePageRange entiende «5» y «5-8». Devuelve ambos extremos 1-based.
func parsePageRange(trozo string) (int, int, error) {
	malo := inputError(fmt.Sprintf(
		"%q could not be understood. Use numbers and ranges, for example \"1,3,5-8\".", trozo,
	))

	if i := strings.IndexByte(trozo, '-'); i > 0 { // > 0: un «-» inicial sería negativo
		a, err1 := strconv.Atoi(strings.TrimSpace(trozo[:i]))
		b, err2 := strconv.Atoi(strings.TrimSpace(trozo[i+1:]))
		if err1 != nil || err2 != nil {
			return 0, 0, malo
		}
		return a, b, nil
	}
	n, err := strconv.Atoi(trozo)
	if err != nil {
		return 0, 0, malo
	}
	return n, n, nil
}

// ParsePageRotation validates a page rotation. PDF only accepts multiples of 90 in
// /Rotate, y aceptar 45 escribiría un fichero que los visores ignoran.
func ParsePageRotation(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, inputError("The rotation is missing: 90, 180, 270 or -90.")
	}
	g, err := strconv.Atoi(s)
	if err != nil || g%90 != 0 {
		return 0, inputError("The rotation must be a multiple of 90 degrees.")
	}
	return ((g % 360) + 360) % 360, nil
}

// ParseOptionalInteger reads a 1-based field with a default and an upper bound.
func ParseOptionalInteger(s string, defaultValue, maximum int) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return defaultValue, nil
	}
	value, err := strconv.Atoi(s)
	if err != nil || value < 1 || value > maximum {
		return 0, inputError(fmt.Sprintf("%q is not valid: a number between 1 and %d is expected.", s, maximum))
	}
	return value, nil
}

// Lo que puede ir detrás de las páginas, tras dos puntos, para quedarse con parte de ellas:
// «1-20:pares», «:apaisadas». La hoja apaisada lo es como se ve, ya girada.
const (
	SoloPares      = "pares"
	SoloImpares    = "impares"
	SoloApaisadas  = "apaisadas"
	SoloVerticales = "verticales"
)

// PaginasPedidas son las de `spec` desde cero (PaginasDe).
func (d *PDFDoc) PaginasPedidas(spec string) ([]int, error) {
	return PaginasDe(spec, d.NumPaginas(), func(i int) bool { return d.paginas[i].Ancho > d.paginas[i].Alto })
}

// PaginasDe son las de `spec` desde cero, en su orden: «1,3,5-8», o todas si no dice cuáles, y de
// ellas solo las que diga lo que lleve tras los dos puntos. Sin `apaisada` no se sabe cómo son, y
// quedarse con las apaisadas o las verticales no quita ninguna.
func PaginasDe(spec string, total int, apaisada func(i int) bool) ([]int, error) {
	cuales, solo, filtra := strings.Cut(spec, ":")
	paginas := make([]int, total)
	for i := range paginas {
		paginas[i] = i
	}
	if strings.TrimSpace(cuales) != "" {
		var err error
		if paginas, err = ParsePageSelection(cuales, total); err != nil {
			return nil, err
		}
	}
	if !filtra {
		return paginas, nil
	}
	var fuera func(i int) bool
	switch strings.TrimSpace(solo) {
	case SoloPares:
		fuera = func(i int) bool { return i%2 == 0 }
	case SoloImpares:
		fuera = func(i int) bool { return i%2 == 1 }
	case SoloApaisadas:
		fuera = func(i int) bool { return apaisada != nil && !apaisada(i) }
	case SoloVerticales:
		fuera = func(i int) bool { return apaisada != nil && apaisada(i) }
	default:
		return nil, inputError(fmt.Sprintf("%q does not say which pages: use pares, impares, apaisadas or verticales.", solo))
	}
	if paginas = slices.DeleteFunc(paginas, fuera); len(paginas) == 0 {
		return nil, &InputError{Code: "pdf_pages_none", Message: "None of those pages are like that."}
	}
	return paginas, nil
}
