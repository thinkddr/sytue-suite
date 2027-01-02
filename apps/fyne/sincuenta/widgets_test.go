// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sincuenta

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/biblioteca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// conPaquete es la app de pruebas con el identificador de una de verdad.
type conPaquete struct{ fyne.App }

func (conPaquete) Metadata() fyne.AppMetadata { return fyne.AppMetadata{ID: "eu.sytue.docus"} }

// TestLaAppSinCuentaPublicaSuWidget: de la fachada de una app a lo que lee el widget del
// sistema, sin sesión ninguna; en el fichero del binario la principal y, si va dentro de otra,
// en el de su sección. Al cerrarse la app lo publicado se queda.
//
// VISTO EN ROJO (2026-12-29): sin AbrirEquipo no se publica nada.
func TestLaAppSinCuentaPublicaSuWidget(t *testing.T) {
	t.Cleanup(widgets.SimularLector(true))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := ajustes.PonerModo(ajustes.ModoEquipo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(espacio.Incrustar())
	bib, err := biblioteca.Abrir(t.TempDir(), "docs", biblioteca.Persona{})
	if err != nil {
		t.Fatal(err)
	}
	docs, err := api.NewPrivateDocs().WithPrivateData(bib)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := docs.Create(t.Context(), api.DocText, "Carta"); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	for _, c := range []struct{ principal, seccion string }{{"", ""}, {"docs", ""}, {"one", "docs"}} {
		principal = c.principal
		t.Cleanup(func() { principal = "" })
		l, err := local.Abrir(conPaquete{app}, "docs")
		if err != nil {
			t.Fatal(err)
		}
		publicarWidget(l, nil, docs)
		var s widgets.Snapshot
		for range 100 {
			if s, err = widgets.ReadSeccion("eu.sytue.docus", c.seccion); err == nil {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if err != nil || len(s.Items) != 1 || s.Items[0].Title != "Carta" || !s.SoloConLaApp {
			t.Errorf("%+v: %+v, %v", c, s, err)
		}
		l.Cerrar()
		if _, err := widgets.ReadSeccion("eu.sytue.docus", c.seccion); err != nil {
			t.Errorf("al cerrar la app se va lo publicado: %v", err)
		}
	}
}
