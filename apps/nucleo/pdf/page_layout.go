// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Las operaciones que recomponen las páginas del documento: ver pdfdisposicion.go.
const (
	// PageInterleave alterna las páginas de dos documentos: los anversos y los reversos
	// de un escáner sin dúplex.
	PageInterleave = "intercalar"
	// PageSplit parte las páginas: en dos las escaneadas a doble página, o en una cuadrícula.
	PageSplit = "partir"
	// PageSheets pone varias páginas en cada hoja, o las ordena para un folleto.
	PageSheets = "varias"
	// PagePoster reparte cada página ampliada en varias hojas.
	PagePoster = "poster"
	// PagePrint saca una copia para el papel, sin lo que no se quiere en él.
	PagePrint = "imprimir"
)

// PageLayoutFields son los campos que lee ApplyPageLayout:
//
//   - intercalar: invertir ("1", el segundo documento va del final al principio).
//   - partir: columnas y filas (dos y una sin decirlo), paginas (vacío, todas; al partir en dos a lo
//     ancho, las apaisadas), corte (por dónde se corta en dos, en tanto por ciento, 50 sin
//     decirlo) y derecha ("1", la mitad derecha va delante).
//   - varias: paginas (vacío, todas), porhoja (2, 4, 6, 8, 9 o 16) y folleto ("1").
//   - poster: paginas, escala (en tanto por ciento, 200 sin decirlo), papel («ancho,alto» en
//     puntos; vacío, el de la página), solape (en puntos), marcas ("1") y rotulo.
//   - imprimir: paginas o marcadores (índices 0-based en preorden, lista «0,2» o JSON «[0,2]»),
//     imagen ("1"/"true", cada página pintada), marcas ("1"/"true", corte y sangrado),
//     sangrado (mm, 0-50) y sobreimpresion ("1"/"true", simula la sobreimpresión CMYK/tintas).
//
// Las tres últimas llevan además anotaciones (QueSeImprime).
var PageLayoutFields = []string{
	"paginas", "invertir", "corte", "columnas", "filas", "derecha", "porhoja", "folleto", "escala", "papel", "solape", "marcas", "rotulo", "anotaciones", "imagen",
	"sangrado", "sobreimpresion", "marcadores",
}

// IsPageLayout dice si `op` es una de esas operaciones.
func IsPageLayout(op string) bool {
	switch op {
	case PageInterleave, PageSplit, PageSheets, PagePoster, PagePrint:
		return true
	}
	return false
}

// campoSi interpreta una casilla booleana de formulario («1» o «true»).
func campoSi(v string) bool {
	s := strings.TrimSpace(v)
	return s == "1" || strings.EqualFold(s, "true")
}

// indicesDeMarcadores lee índices 0-based de marcadores: lista «0,2» o JSON «[0,2]».
func indicesDeMarcadores(raw string) ([]int, error) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "[") {
		var indices []int
		if err := json.Unmarshal([]byte(s), &indices); err != nil {
			return nil, inputError(`"marcadores" must be a list of bookmark indices.`)
		}
		return indices, nil
	}
	return ParseNonNegativeIndices(s)
}

// ApplyPageLayout recompone las páginas de `docs` según `op`.
func ApplyPageLayout(op string, fields map[string]string, docs ...*PDFDoc) ([]byte, error) {
	quiere := 1
	if op == PageInterleave {
		quiere = 2
	}
	if len(docs) != quiere {
		return nil, inputError(fmt.Sprintf("“%s” works on %d files.", op, quiere))
	}
	if err := pageSourcesMayBeRewritten(docs); err != nil {
		return nil, err
	}
	doc, ultimo := docs[0], docs[len(docs)-1]
	elegidas, err := optionalPages(fields["paginas"], doc)
	if err != nil {
		return nil, err
	}
	ver, err := leerQueSeImprime(fields["anotaciones"])
	if err != nil {
		return nil, err
	}
	switch op {
	case PageInterleave:
		return IntercalarPDF(doc, ultimo, fields["invertir"] == "1")
	case PageSplit:
		corte, err := porcentaje(fields["corte"], 50, 10, 90)
		if err != nil {
			return nil, err
		}
		columnas, err := ParseOptionalInteger(fields["columnas"], 2, maxTrozosPorLado)
		if err != nil {
			return nil, err
		}
		filas, err := ParseOptionalInteger(fields["filas"], 1, maxTrozosPorLado)
		if err != nil {
			return nil, err
		}
		return PartirPaginasPDF(doc, elegidas, CorteDePaginas{
			Columnas: columnas, Filas: filas, Corte: corte / 100, Derecha: fields["derecha"] == "1",
		})
	case PageSheets:
		if fields["folleto"] == "1" {
			return FolletoPDF(doc, elegidas, ver)
		}
		n, err := ParseOptionalInteger(fields["porhoja"], 2, 16)
		if err != nil {
			return nil, err
		}
		return VariasPorHojaPDF(doc, elegidas, n, ver)
	case PagePoster:
		o, err := opcionesDePoster(fields)
		if err != nil {
			return nil, err
		}
		o.Paginas, o.Ver = elegidas, ver
		return PosterPDF(doc, o)
	case PagePrint:
		return aplicarImprimir(doc, elegidas, ver, fields)
	}
	return nil, inputError(fmt.Sprintf("Unknown op: %q.", op))
}

func aplicarImprimir(doc *PDFDoc, elegidas []int, ver QueSeImprime, fields map[string]string) ([]byte, error) {
	if raw := strings.TrimSpace(fields["marcadores"]); raw != "" {
		if strings.TrimSpace(fields["paginas"]) != "" {
			return nil, inputError("Specify either paginas or marcadores, not both.")
		}
		indices, err := indicesDeMarcadores(raw)
		if err != nil {
			return nil, err
		}
		if elegidas, err = PaginasDeMarcadores(doc, indices); err != nil {
			return nil, err
		}
	}
	sangrado, err := numeroHasta(fields, "sangrado", maxSangre)
	if err != nil {
		return nil, err
	}
	printOpts := OpcionesImprimir{
		Ver:            ver,
		Marcas:         campoSi(fields["marcas"]),
		Sangrado:       sangrado,
		Sobreimpresion: campoSi(fields["sobreimpresion"]),
	}
	if campoSi(fields["imagen"]) {
		return ComoImagenParaImprimirConOpcionesPDF(doc, elegidas, printOpts)
	}
	return ParaImprimirConOpcionesPDF(doc, elegidas, printOpts)
}

// opcionesDePoster lee las de los campos de una petición.
func opcionesDePoster(fields map[string]string) (OpcionesPoster, error) {
	o := OpcionesPoster{Marcas: fields["marcas"] == "1", Rotulo: fields["rotulo"]}
	escala, err := porcentaje(fields["escala"], 200, 10, 2000)
	if err != nil {
		return o, err
	}
	o.Escala = escala / 100
	if papel := fields["papel"]; papel != "" {
		ancho, alto, _ := strings.Cut(papel, ",")
		for i, lado := range []string{ancho, alto} {
			// De una tarjeta a un A0.
			if o.Papel[i], err = porcentaje(cmp.Or(lado, "?"), 0, 100, 4000); err != nil {
				return o, err
			}
		}
	}
	o.Solape, err = porcentaje(fields["solape"], 0, 0, 100)
	return o, err
}

// porcentaje lee un número con decimales entre dos topes, o el de por defecto.
func porcentaje(s string, porDefecto, minimo, maximo float64) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return porDefecto, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || v < minimo || v > maximo {
		return 0, inputError(fmt.Sprintf("%q is not valid: a number between %g and %g is expected.", s, minimo, maximo))
	}
	return v, nil
}

// extractPages es extraer con un giro por página: «grados» lleva uno para todas, o tantos,
// separados por comas, como páginas se piden. Es lo que deja al organizador reordenar,
// duplicar, quitar y girar en una sola operación.
func extractPages(doc *PDFDoc, indices []int, rotation string) ([]byte, error) {
	if strings.TrimSpace(rotation) == "" {
		return ExtraerPaginasPDF(doc, indices)
	}
	escritos := strings.Split(rotation, ",")
	if len(escritos) != 1 && len(escritos) != len(indices) {
		return nil, inputError("Give one rotation, or one for each page.")
	}
	giros := make([]int, len(indices))
	for k := range giros {
		g, err := ParsePageRotation(escritos[k%len(escritos)])
		if err != nil {
			return nil, err
		}
		giros[k] = g
	}
	return repartirPaginas(doc, indices, repartoExtraer, giros...)
}
