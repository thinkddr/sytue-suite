// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// VISTO EN ROJO (2026-12-29) sin escribirlos al exportar, y sin quitar los que ya había en un PNG.
func TestLosPuntosPorPulgadaVanEnElFichero(t *testing.T) {
	t.Parallel()
	raw := enPNG(t, lisa(20, 10, 200, 100, 50, 255))
	exporta := func(formato string, ppp float64) []byte {
		var out bytes.Buffer
		r := domain.Receta{Version: 1}
		if ppp > 0 {
			r.Pasos = []domain.Paso{{Tipo: domain.PasoTamanyo, Params: numeros{"ancho": 1, "alto": 1, "modo": 0, "ppp": ppp}}}
		}
		if err := Exportar(t.Context(), &out, func(context.Context) ([]byte, error) { return bytes.Clone(raw), nil }, 1, r, formato); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	for _, formato := range []string{"jpeg", "png"} {
		antes, con := exporta(formato, 0), exporta(formato, 300)
		a, _, err := image.Decode(bytes.NewReader(antes))
		if err != nil {
			t.Fatal(err)
		}
		b, _, err := image.Decode(bytes.NewReader(con))
		if err != nil {
			t.Fatalf("%s: %v", formato, err)
		}
		if !bytes.Equal(NRGBA(a).Pix, NRGBA(b).Pix) {
			t.Errorf("%s: cambian los píxeles", formato)
		}
		if bytes.Equal(antes, con) || !bytes.Equal(ConPPP(antes, 0), antes) {
			t.Errorf("%s: se escriben cuando no toca, o no se escriben", formato)
		}
		if otra := ConPPP(con, 150); len(otra) != len(con) {
			t.Errorf("%s: al volver a ponerlos no se cambian los que había", formato)
		} else if _, _, err := image.Decode(bytes.NewReader(otra)); err != nil {
			t.Errorf("%s: %v", formato, err)
		}
	}
	j := exporta("jpeg", 300)
	if !bytes.Equal(j[6:11], []byte("JFIF\x00")) || j[13] != 1 || binary.BigEndian.Uint16(j[14:]) != 300 || binary.BigEndian.Uint16(j[16:]) != 300 {
		t.Errorf("la cabecera: % x", j[:20])
	}
	p := exporta("png", 300)
	i := bytes.Index(p, []byte("pHYs"))
	if i < 0 || binary.BigEndian.Uint32(p[i+4:]) != 11811 || p[i+12] != 1 {
		t.Errorf("el trozo: %d", i)
	}
	if raro := []byte("GIF89a"); !bytes.Equal(ConPPP(raro, 300), raro) {
		t.Error("toca lo que no conoce")
	}
}
