// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// TintasDeLaPagina es PaginaEnTintas como viaja a las pantallas: ellas quitan y ponen planchas,
// marcan lo que se pasa de tinta y dicen cuánta hay en un punto sin volver a preguntar.
type TintasDeLaPagina struct {
	Ancho int `json:"ancho"`
	Alto  int `json:"alto"`
	// Lado y Papel son LadoDePapel y PaginaEnTintas.Papel.
	Lado   int             `json:"lado"`
	Papel  []byte          `json:"papel"`
	Tope   float64         `json:"tope"`
	Tintas []TintaQueViaja `json:"tintas"`
}

// TintaQueViaja es una plancha.
type TintaQueViaja struct {
	Nombre  string `json:"nombre"`
	Directa bool   `json:"directa"`
	// Pasos es su color de pantalla, tres bytes por paso, de no haber a haberla toda.
	Pasos []byte `json:"pasos"`
	// Plano es PlanchaDeTinta.Puntos, en zlib.
	Plano []byte `json:"plano"`
}

// Viajera la deja lista para mandarla.
func (p *PaginaEnTintas) Viajera() TintasDeLaPagina {
	out := TintasDeLaPagina{Ancho: p.Ancho, Alto: p.Alto, Lado: LadoDePapel, Papel: p.Papel, Tope: p.Tope}
	for _, t := range p.Planchas {
		pasos := make([]byte, 0, 3*len(t.Pasos))
		for _, c := range t.Pasos {
			pasos = append(pasos, c[:]...)
		}
		out.Tintas = append(out.Tintas, TintaQueViaja{Nombre: t.Nombre, Directa: t.Directa, Pasos: pasos, Plano: comprimirFlate(t.Puntos)})
	}
	return out
}

var errTintasIncompletas = errors.New("the inks of the page are incomplete")

// Pagina deshace Viajera.
func (v TintasDeLaPagina) Pagina() (*PaginaEnTintas, error) {
	if v.Ancho < 1 || v.Alto < 1 || v.Ancho > maxPuntosEnTintas || v.Alto > 2*maxPuntosEnTintas/v.Ancho ||
		v.Lado != LadoDePapel || len(v.Papel) != 3*LadoDePapel*LadoDePapel*LadoDePapel*LadoDePapel ||
		len(v.Tintas) < primeraDirecta || len(v.Tintas) > primeraDirecta+maxTintasDirectas {
		return nil, errTintasIncompletas
	}
	p := &PaginaEnTintas{Ancho: v.Ancho, Alto: v.Alto, Papel: v.Papel, Tope: v.Tope}
	for _, t := range v.Tintas {
		puntos := make([]byte, v.Ancho*v.Alto)
		z, err := zlib.NewReader(bytes.NewReader(t.Plano))
		if err != nil || len(t.Pasos) != 3*pasosDeTinta {
			return nil, errTintasIncompletas
		}
		if _, err := io.ReadFull(z, puntos); err != nil {
			return nil, errTintasIncompletas
		}
		pl := PlanchaDeTinta{Nombre: t.Nombre, Directa: t.Directa, Puntos: puntos}
		for k := 0; k < len(t.Pasos); k += 3 {
			pl.Pasos = append(pl.Pasos, [3]byte(t.Pasos[k:k+3]))
		}
		p.Planchas = append(p.Planchas, pl)
	}
	return p, nil
}

// tintasDesdeCampos separa la «pagina» a la «escala» que se diga, para la «condicion» o el
// «perfil» (ICC en base64), con lo que sale en el papel según «anotaciones», y sin hacer la
// sobreimpresión si «sobreimpresion» es "0".
func tintasDesdeCampos(doc *PDFDoc, fields map[string]string) (TintasDeLaPagina, error) {
	var v TintasDeLaPagina
	pagina, err := ParseOptionalInteger(fields["pagina"], 1, doc.NumPaginas())
	if err != nil {
		return v, err
	}
	o := OpcionesDeTintas{Condicion: strings.TrimSpace(fields["condicion"]), SinSobreimprimir: fields["sobreimpresion"] == "0"}
	if s := strings.TrimSpace(fields["escala"]); s != "" {
		if o.Escala, err = strconv.ParseFloat(s, 64); err != nil || !(o.Escala > 0) || math.IsInf(o.Escala, 0) {
			return v, inputError(fmt.Sprintf("%q is not a valid scale.", s))
		}
	}
	if s := fields["perfil"]; s != "" {
		if o.Perfil, err = base64.StdEncoding.DecodeString(s); err != nil {
			return v, errPerfilDeImprenta
		}
	}
	if o.Ver, err = leerQueSeImprime(fields["anotaciones"]); err != nil {
		return v, err
	}
	p, err := SepararTintasPDF(doc, pagina-1, o)
	if err != nil {
		return v, err
	}
	return p.Viajera(), nil
}
