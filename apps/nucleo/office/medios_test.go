// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package office_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// TestElAlmacenPrivadoGuardaLaNarracion: el audio se vuelve a leer, solo desde su documento, y va
// dentro del .pptx.
func TestElAlmacenPrivadoGuardaLaNarracion(t *testing.T) {
	rec, err := almacen.Abrir(context.Background(), t.TempDir(), "slides", "@yo:sytue.test")
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Cerrar()
	repo, err := office.New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	ctx := t.Context()
	if err := almacen.Preparar(ctx, repo); err != nil {
		t.Fatal(err)
	}
	docs, err := api.NewPrivateDocs().WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	d, err := docs.Create(ctx, api.DocSlides, "Charla")
	if err != nil {
		t.Fatal(err)
	}
	voz, err := model.NuevoMedio([]byte("\x00\x00\x00\x20ftypM4A \x00\x00\x00\x00voz"))
	if err != nil {
		t.Fatal(err)
	}
	if !docs.GuardaMedios() {
		t.Fatal("los guarda y no lo dice")
	}
	for range 2 { // la segunda vez ya está
		if err := docs.SubirMedios(ctx, d.ID, []model.Medio{voz}); err != nil {
			t.Fatal(err)
		}
	}
	if m, err := docs.Medio(ctx, d.ID, voz.ID); err != nil || !bytes.Equal(m.Data, voz.Data) || m.Type != "audio/mp4" {
		t.Errorf("leída %+v %v", m, err)
	}
	otro, err := docs.Create(ctx, api.DocSlides, "Otra")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := docs.Medio(ctx, otro.ID, voz.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("se oye desde otro documento: %v", err)
	}
	contenido := `{"slides":[{"id":"a","boxes":[],"narration":{"media":"` + voz.ID + `","type":"audio/mp4","ms":1500}}]}`
	if _, err := docs.SaveContent(ctx, d.ID, "doc:slides", contenido, api.DocDot{Actor: "yo", Counter: 1}, 1, false); err != nil {
		t.Fatal(err)
	}
	datos, err := docs.Export(ctx, d.ID, "ooxml")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := zr.Open("ppt/media/media1.m4a")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if got, _ := io.ReadAll(f); !bytes.Equal(got, voz.Data) {
		t.Errorf("en el .pptx: %q", got)
	}
}
