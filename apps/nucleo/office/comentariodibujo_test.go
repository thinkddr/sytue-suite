// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package office_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
)

// TestElAlmacenPrivadoGuardaElComentarioDeUnDibujo: lo escrito se vuelve a leer con su ancla, y un
// almacén que no los sabe guardar lo dice en vez de perderlos.
func TestElAlmacenPrivadoGuardaElComentarioDeUnDibujo(t *testing.T) {
	rec, err := almacen.Abrir(context.Background(), t.TempDir(), "docs", "@yo:sytue.test")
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
	d, err := docs.Create(ctx, api.DocText, "Plano")
	if err != nil {
		t.Fatal(err)
	}
	if !docs.GuardaComentariosDeDibujos() {
		t.Fatal("el almacén los guarda y no lo dice")
	}
	for _, a := range []api.AnclaDibujo{api.AnclaDeForma("dib-1", "n1", "Rombo 1"), api.AnclaDePunto("dib-1", 12.3, 40)} {
		c, err := docs.CreateDrawingComment(ctx, d.ID, "Más grande", a)
		if err != nil {
			t.Fatal(err)
		}
		todos, err := docs.Comments(ctx, d.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range todos {
			if leida, ok := x.AnclaDibujo(); x.ID == c.ID && ok && x.Body == "Más grande" && reflect.DeepEqual(leida, a) {
				c.ID = ""
			}
		}
		if c.ID != "" {
			t.Errorf("%+v no se ha guardado: %+v", a, todos)
		}
	}

	sin, err := api.NewPrivateDocs().WithPrivateData(struct{ api.DocsData }{repo})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sin.CreateDrawingComment(ctx, d.ID, "x", api.AnclaDeForma("dib-1", "n1", "")); sin.GuardaComentariosDeDibujos() || !errors.Is(err, api.ErrPrivateDataOnly) {
		t.Errorf("sin saber guardarlos: %v", err)
	}
}
