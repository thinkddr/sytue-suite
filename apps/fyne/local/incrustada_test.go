// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"errors"
	"net/url"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

type conID struct {
	fyne.App
	id string
}

func (a conID) UniqueID() string { return a.id }

func (a conID) Metadata() fyne.AppMetadata { return fyne.AppMetadata{ID: a.id} }

// TestUnaAppDeSiempreSinCuenta (ADR 0116): entiende los enlaces de SU esquema, los de la
// suite; se llama como siempre; y comparte copia única con su par de Sytue Office, porque
// abren los mismos almacenes y no admiten dos escritores.
func TestUnaAppDeSiempreSinCuenta(t *testing.T) {
	a := test.NewTempApp(t)
	casos := []struct{ producto, id, copia string }{
		{"docs", "eu.sytue.docus", "eu.sytue.office.docus"},
		{"one", "eu.sytue.one", "eu.sytue.office.hub"},
		{"notes", "eu.sytue.notes", "eu.sytue.office.notes"},
	}
	recibido := func(l *App, enlace string) (clase, id string) {
		l.AlAbrirElemento(func(c, i string) { clase, id = c, i })
		u, _ := url.Parse(enlace)
		l.recibir(u)
		return clase, id
	}

	// Fuera de ese modo, los de la suite no son suyos.
	if _, id := recibido(&App{A: a, Producto: "notes", arrancada: true}, "sytue-notes:/abrir?clase=nota&id=7"); id != "" {
		t.Error("Sytue Office atiende un enlace de la edición conectada")
	}

	t.Cleanup(espacio.Incrustar())
	for _, c := range casos {
		l := &App{A: conID{a, c.id}, Producto: c.producto}
		if got := l.idDeCopia(); got != c.copia {
			t.Errorf("%s: copia única %q; quiero %q", c.producto, got, c.copia)
		}
	}
	for _, enlace := range []string{"sytue-notes:/abrir?clase=nota&id=7", "sytueoffice-notes:/abrir?clase=nota&id=7"} {
		if clase, id := recibido(&App{A: a, Producto: "notes", arrancada: true}, enlace); clase != "nota" || id != "7" {
			t.Errorf("%s: llega clase %q, id %q", enlace, clase, id)
		}
	}
	if got := rotuloDe(iconos.Notes); got != iconos.Notes.Nombre() {
		t.Errorf("en su barra se llama %q", got)
	}
}

// TestAbrirSigueExigiendoLaEtiqueta: un binario conectado solo abre la cáscara si ha dicho
// que trabaja sin cuenta (D-02).
func TestAbrirSigueExigiendoLaEtiqueta(t *testing.T) {
	if escritorio.EdicionLocal {
		t.Skip("con la etiqueta de la edición, Abrir no la echa en falta")
	}
	if _, err := Abrir(test.NewTempApp(t), "docs"); !errors.Is(err, ErrSinEtiqueta) {
		t.Errorf("Abrir sin etiqueta ni Incrustar: %v", err)
	}
}
