// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"strings"
	"time"
)

// plazoDeUnPDF es lo que se espera a lo que recorre un documento entero. Con los 30 s de lo
// demás no cabía ni una tanda de OCR (maxPaginasPorOCR, a entre uno y cuatro segundos por
// página), y convertir un libro de cientos de páginas se queda cerca. Por debajo de los
// cinco minutos a los que se rinde quien lo pide.
const plazoDeUnPDF = 4 * time.Minute

// PlazoDe es el plazo de las peticiones que tardan más que las demás; cero, el de siempre.
func PlazoDe(r *http.Request) time.Duration {
	if r.Method != http.MethodPost {
		return 0
	}
	if r.URL.Path == "/api/v1/import" || strings.HasPrefix(r.URL.Path, "/api/v1/pdf/") {
		return plazoDeUnPDF
	}
	return 0
}
