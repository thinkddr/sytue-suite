// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los rótulos de las páginas (ISO 32000-2 §12.4.2, /PageLabels): el prólogo va de la i a la
// xii, el cuerpo empieza en el 1 y el anexo es A-1. Es el número impreso en el papel, y el
// que se cita; el de orden solo lo sabe el fichero.
package pdf

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

const (
	// maxPrefijoDeRotulo acota lo que se repite en cada página: el fichero puede traer
	// cualquier cosa. Los planos ponen ahí el título de la lámina.
	maxPrefijoDeRotulo = 200
	// maxPrimerRotulo es el mayor número por el que se deja empezar un tramo.
	maxPrimerRotulo = 999_999
	// Más allá, en romanos y en letras serían cientos de caracteres por página: la cifra.
	maxRotuloRomano   = 9999
	maxRotuloEnLetras = 26 * 26
)

// TramoDeRotulos es una serie de páginas numeradas seguidas.
type TramoDeRotulos struct {
	// Desde es la página donde empieza, contada desde 1.
	Desde int `json:"desde"`
	// Estilo es «D» (1, 2, 3), «R» (I, II), «r» (i, ii), «A» (A…Z, AA, BB), «a», o vacío:
	// solo el prefijo.
	Estilo  string `json:"estilo"`
	Prefijo string `json:"prefijo"`
	// Primero es el número de su primera página.
	Primero int `json:"primero"`
}

// UnmarshalJSON: sin «primero», empieza por el 1.
func (t *TramoDeRotulos) UnmarshalJSON(datos []byte) error {
	type llano TramoDeRotulos
	x := llano{Primero: 1}
	d := json.NewDecoder(bytes.NewReader(datos))
	d.DisallowUnknownFields()
	if err := d.Decode(&x); err != nil {
		return err
	}
	*t = TramoDeRotulos(x)
	return nil
}

// RotulosDelDocumento son los tramos de un documento y cómo queda cada página.
type RotulosDelDocumento struct {
	Tramos  []TramoDeRotulos `json:"tramos"`
	Paginas []string         `json:"paginas"`
}

// Rotulos dice cómo se llaman las páginas; nil si el documento no lo dice.
func (d *PDFDoc) Rotulos() *RotulosDelDocumento {
	r := &RotulosDelDocumento{}
	for _, t := range d.tramosDeRotulos() {
		if t.desde >= d.NumPaginas() {
			break
		}
		x := TramoDeRotulos{Desde: t.desde + 1, Primero: 1}
		if s, _ := d.resolver(t.dict["S"]).(pdfName); esEstiloDeRotulo(string(s)) {
			x.Estilo = string(s)
		}
		if p, ok := d.resolver(t.dict["P"]).(pdfString); ok {
			x.Prefijo = prefijoLimpio(decodificarTextoPDF(p))
		}
		if n, ok := comoInt(d.resolver(t.dict["St"])); ok {
			x.Primero = n
		}
		// Dos para la misma página: vale el último, como en PDFium.
		if n := len(r.Tramos); n > 0 && r.Tramos[n-1].Desde == x.Desde {
			r.Tramos = r.Tramos[:n-1]
		}
		r.Tramos = append(r.Tramos, x)
	}
	if len(r.Tramos) == 0 {
		return nil
	}
	r.Paginas = make([]string, 0, d.NumPaginas())
	// Lo que hay antes del primer tramo se cuenta 1, 2, 3.
	t := TramoDeRotulos{Desde: 1, Estilo: "D", Primero: 1}
	quedan := r.Tramos
	for pagina := 1; pagina <= d.NumPaginas(); pagina++ {
		if len(quedan) > 0 && quedan[0].Desde == pagina {
			t, quedan = quedan[0], quedan[1:]
		}
		r.Paginas = append(r.Paginas, t.rotulo(pagina))
	}
	return r
}

func esEstiloDeRotulo(s string) bool {
	return slices.Contains([]string{"D", "R", "r", "A", "a"}, s)
}

func (t TramoDeRotulos) rotulo(pagina int) string {
	n := t.Primero + pagina - t.Desde
	switch t.Estilo {
	case "D":
		return t.Prefijo + strconv.Itoa(n)
	case "R":
		return t.Prefijo + strings.ToUpper(rotuloRomano(n))
	case "r":
		return t.Prefijo + rotuloRomano(n)
	case "A":
		return t.Prefijo + rotuloEnLetras(n)
	case "a":
		return t.Prefijo + strings.ToLower(rotuloEnLetras(n))
	default:
		return t.Prefijo
	}
}

// rotuloRomano: el 0 y los negativos no se escriben, y a partir de 4000 se repite la m.
func rotuloRomano(n int) string {
	switch {
	case n < 1:
		return ""
	case n > maxRotuloRomano:
		return strconv.Itoa(n)
	case n%1000 == 0:
		return strings.Repeat("m", n/1000)
	default:
		return strings.Repeat("m", n/1000) + numeracion.Romano(n%1000)
	}
}

// rotuloEnLetras: A…Z, AA, BB…ZZ, AAA. No es la cuenta de una hoja de cálculo.
func rotuloEnLetras(n int) string {
	switch {
	case n < 1:
		return ""
	case n > maxRotuloEnLetras:
		return strconv.Itoa(n)
	default:
		return strings.Repeat(string(rune('A'+(n-1)%26)), (n-1)/26+1)
	}
}

// prefijoLimpio quita saltos y controles y lo acota. Los espacios se quedan: en
// «Lámina 3» el de en medio es del prefijo.
func prefijoLimpio(s string) string {
	r := []rune(strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return ' '
		case r < 0x20 || r == 0x7f:
			return -1
		default:
			return r
		}
	}, s))
	return string(r[:min(len(r), maxPrefijoDeRotulo)])
}

// EscribirRotulosPDF cambia cómo se llaman las páginas. Sin tramos, o con uno solo que
// cuenta 1, 2, 3 desde la primera, se quitan los rótulos. Va anexado.
func EscribirRotulosPDF(doc *PDFDoc, tramos []TramoDeRotulos) ([]byte, error) {
	if doc == nil {
		return nil, fmt.Errorf("%w: no hay fichero de partida", ErrNoIncremental)
	}
	nums, err := rotulosAEscribir(tramos, doc.NumPaginas())
	if err != nil {
		return nil, err
	}
	if doc, err = doc.paraAnexar(); err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) {
		return d.anexarRotulos(nums)
	})
}

func (d *PDFDoc) anexarRotulos(nums pdfArray) ([]byte, error) {
	if d.conservaFirmas() {
		if err := admiteAnexo(d, anexoOtro); err != nil {
			return nil, err
		}
	}
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	ref, ok := d.trailer["Root"].(pdfRef)
	raiz, esDict := d.resolver(ref).(pdfDict)
	if !ok || !esDict {
		return nil, fmt.Errorf("%w: el /Root no es una referencia", ErrInvalidaFirmas)
	}
	catalogo := copiaLlana(raiz)
	delete(catalogo, "PageLabels")
	if len(nums) > 0 {
		catalogo["PageLabels"] = pdfDict{"Nums": nums}
	}
	return anexar(d, e, map[int]objetoSalida{ref.Num: {valor: catalogo}})
}

// rotulosAEscribir comprueba los tramos y los pone en orden de página.
func rotulosAEscribir(tramos []TramoDeRotulos, paginas int) (pdfArray, error) {
	tramos = slices.Clone(tramos)
	slices.SortFunc(tramos, func(a, b TramoDeRotulos) int { return cmp.Compare(a.Desde, b.Desde) })
	// «1, 2, 3…» desde la primera es lo que se ve sin rótulos.
	if len(tramos) == 1 && tramos[0] == (TramoDeRotulos{Desde: 1, Estilo: "D", Primero: 1}) {
		return nil, nil
	}
	var nums pdfArray
	for i, t := range tramos {
		switch {
		case t.Desde < 1 || t.Desde > paginas:
			return nil, inputError(fmt.Sprintf("Page %d does not exist: the document has %d.", t.Desde, paginas))
		case i > 0 && t.Desde == tramos[i-1].Desde:
			return nil, inputError(fmt.Sprintf("Two numbering ranges start on page %d.", t.Desde))
		case t.Estilo != "" && !esEstiloDeRotulo(t.Estilo):
			return nil, inputError(fmt.Sprintf("%q is not a numbering style. Use D, R, r, A, a or nothing.", t.Estilo))
		case t.Primero < 0 || t.Primero > maxPrimerRotulo:
			return nil, inputError(fmt.Sprintf("Numbering starts between 0 and %d.", maxPrimerRotulo))
		}
		// La norma pide que la primera página tenga tramo.
		if i == 0 && t.Desde > 1 {
			nums = append(nums, int64(0), pdfDict{"S": pdfName("D")})
		}
		dict := pdfDict{}
		if t.Estilo != "" {
			dict["S"] = pdfName(t.Estilo)
		}
		if p := prefijoLimpio(t.Prefijo); p != "" {
			dict["P"] = cadenaDeTexto(p)
		}
		if t.Primero != 1 {
			dict["St"] = int64(t.Primero)
		}
		nums = append(nums, int64(t.Desde-1), dict)
	}
	return nums, nil
}
