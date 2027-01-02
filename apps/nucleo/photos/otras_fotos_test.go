// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/photos"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/contrato"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	photorender "git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Una foto borrada para siempre no vuelve a verse en las que la llevaban, aunque su original
// siga en alguna parte (en la carpeta de donde se enlazó, o en el almacén hasta compactarlo).
//
// VISTO EN ROJO (2026-12-28) sin mirar PurgedAt, y sin mirar si es un vídeo.
func TestLoBorradoParaSiempreNoSeVeEnOtraFoto(t *testing.T) {
	t.Parallel()
	fondo, otra, ahora := contrato.JPEG(20, 20, 30), contrato.JPEG(20, 20, 250), time.Now()
	for _, c := range []struct {
		que  string
		fila model.AssetRow
		esta bool
	}{
		{"la que está", model.AssetRow{MediaType: "image/jpeg"}, true},
		{"en la papelera", model.AssetRow{MediaType: "image/jpeg", DeletedAt: &ahora}, true},
		{"borrada para siempre", model.AssetRow{MediaType: "image/jpeg", DeletedAt: &ahora, PurgedAt: &ahora}, false},
		{"un vídeo", model.AssetRow{MediaType: "video/mp4"}, false},
	} {
		ctx := photos.ConOtrasFotos(t.Context(), func(context.Context, string) (model.AssetRow, func(context.Context) ([]byte, error), error) {
			return c.fila, func(context.Context) ([]byte, error) { return bytes.Clone(otra), nil }, nil
		})
		var out bytes.Buffer
		if err := photorender.Exportar(ctx, &out, func(context.Context) ([]byte, error) { return bytes.Clone(fondo), nil }, model.OrientacionDe(1), model.Receta{Version: 1, Pasos: []model.Paso{{
			Tipo: model.PasoImagen, Foto: "x", Params: map[string]float64{"x": 0.5, "y": 0.5, "ancho": 1},
		}}}, "png"); err != nil {
			t.Fatal(c.que, err)
		}
		img, err := png.Decode(&out)
		if err != nil {
			t.Fatal(err)
		}
		if r, _, _, _ := img.At(10, 10).RGBA(); (r>>8 > 200) != c.esta || img.Bounds() != image.Rect(0, 0, 20, 20) {
			t.Errorf("%s: sale %d", c.que, r>>8)
		}
	}
}
