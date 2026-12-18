// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// TestElSnapshotDeUnaSeccionLlevaSuProducto: el principal de un binario sigue en
// `<bundle>.json` (lo de hoy no cambia de nombre) y cada sección de un conjunto va en
// `<bundle>.<producto>.json`. Y la inversa devuelve lo mismo que se compuso.
//
// VISTO EN ROJO: con `bundle + ".json"` también para las secciones, las tres filas de
// secciones salen con el fichero del principal (`eu.sytue.one.json` es el del Hub).
func TestElSnapshotDeUnaSeccionLlevaSuProducto(t *testing.T) {
	for _, c := range []struct{ bundle, seccion, quiero string }{
		{"eu.sytue.one", "", "eu.sytue.one.json"},
		{"eu.sytue.notes", "", "eu.sytue.notes.json"},
		{"eu.sytue.one", "notes", "eu.sytue.one.notes.json"},
		{"eu.sytue.one", "docs", "eu.sytue.one.docs.json"},
		{"eu.sytue.mail", "contacts", "eu.sytue.mail.contacts.json"},
	} {
		got, err := FicheroSnapshot(c.bundle, c.seccion)
		if err != nil || got != c.quiero {
			t.Errorf("FicheroSnapshot(%q, %q) = %q, %v; quiero %q", c.bundle, c.seccion, got, err, c.quiero)
			continue
		}
		bundle, seccion, ok := SnapshotDeFichero(got)
		if !ok || bundle != c.bundle || seccion != c.seccion {
			t.Errorf("SnapshotDeFichero(%q) = %q, %q, %v; quiero %q, %q", got, bundle, seccion, ok, c.bundle, c.seccion)
		}
	}
}

// TestElNombreDelSnapshotNoSeComponeConCualquierCosa: el nombre acaba en una ruta de
// disco que también lee la extensión del sistema. Un paquete que no es de la suite, un
// producto que no existe o algo con puntos, barras o mayúsculas no compone nombre, y
// un fichero que no sigue la regla no es de nadie.
func TestElNombreDelSnapshotNoSeComponeConCualquierCosa(t *testing.T) {
	for _, c := range []struct{ bundle, seccion string }{
		{"", "notes"},
		{"eu.sytue.one.notes", ""},
		{"com.ejemplo.app", "notes"},
		{"eu.sytue.one", "inventado"},
		{"eu.sytue.one", "Notes"},
		{"eu.sytue.one", "notes.json"},
		{"eu.sytue.one", "../notes"},
		{"eu.sytue.one", "notes/x"},
	} {
		if got, err := FicheroSnapshot(c.bundle, c.seccion); !errors.Is(err, ErrInvalid) {
			t.Errorf("FicheroSnapshot(%q, %q) = %q, %v; quiero ErrInvalid", c.bundle, c.seccion, got, err)
		}
	}
	for _, nombre := range []string{
		"", "eu.sytue.one", "eu.sytue.one.json.tmp", "eu.sytue.one.inventado.json",
		"eu.sytue.one.notes.docs.json", "com.ejemplo.app.json", ".json", "eu.sytue.one..json",
	} {
		if b, s, ok := SnapshotDeFichero(nombre); ok {
			t.Errorf("SnapshotDeFichero(%q) = %q, %q: no sigue la regla", nombre, b, s)
		}
	}
}

// publicadorDe es un Publicador de la vista `vista` cuya Fuente devuelve `valor`.
func publicadorDe(t *testing.T, reloj *RelojDePrueba, vista func() View, valor int64) *Publicador {
	t.Helper()
	return NuevoPublicador(reloj.Opciones(OpcionesPublicador{
		Vista: vista,
		Fuente: func(context.Context) (Detail, error) {
			return Detail{Counters: []Counter{{Kind: "unread", Value: valor}}}, nil
		},
	}))
}

// TestUnaSeccionPublicaEnSuFicheroYElPrincipalEnElSuyo: en un conjunto (Sytue One con
// Notes de sección) el publicador de la sección escribe `eu.sytue.one.notes.json`, con su
// producto, y el del Hub sigue en `eu.sytue.one.json`. Ninguno pisa al otro.
//
// VISTO EN ROJO: con la vista de la sección escribiendo por `bundle`, las dos rondas
// escriben `eu.sytue.one.json` y ReadSeccion(…, "notes") no encuentra nada.
func TestUnaSeccionPublicaEnSuFicheroYElPrincipalEnElSuyo(t *testing.T) {
	fixture(t)
	reloj := NuevoRelojDePrueba(time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC))
	captura := func() Scope { return Capture(ajustes.Leer().Epoca) }
	hub := publicadorDe(t, reloj, func() View { return NewView("eu.sytue.one", "one", captura()) }, 1)
	notas := publicadorDe(t, reloj, func() View { return NewViewSeccion("eu.sytue.one", "notes", captura()) }, 2)
	ctx := context.Background()
	if err := hub.RefrescarYa(ctx); err != nil {
		t.Fatal(err)
	}
	if err := notas.RefrescarYa(ctx); err != nil {
		t.Fatal(err)
	}
	principal, err := Read("eu.sytue.one")
	if err != nil || principal.Product != "one" || principal.Counters[0].Value != 1 {
		t.Fatalf("el del principal = %+v, %v; quiero el del Hub en eu.sytue.one.json", principal, err)
	}
	seccion, err := ReadSeccion("eu.sytue.one", "notes")
	if err != nil || seccion.Product != "notes" || seccion.Counters[0].Value != 2 {
		t.Fatalf("el de la sección = %+v, %v; quiero el de Notes en eu.sytue.one.notes.json", seccion, err)
	}
	dir, _ := ajustes.Carpeta()
	if _, err := os.Stat(filepath.Join(dir, "widgets", "eu.sytue.one.notes.json")); err != nil {
		t.Fatalf("no está el fichero de la sección: %v", err)
	}
	if _, err := ReadSeccion("eu.sytue.one", "../notes"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("una sección mal formada llegó al disco: %v", err)
	}
}

// TestSalirBorraTambienLosWidgetsDeLasSecciones: el cierre de sesión (Clear, ClearIf)
// borra el snapshot de cada sección de un conjunto, no solo el del principal; si no, el
// widget de Notes de Sytue One seguiría con lo de quien salió. El rechazo de la sesión en
// una sección (ClearSeccionIf) borra solo el de esa sección, y ClearBundleIf solo el del
// principal.
//
// VISTO EN ROJO: con clearSnapshots mirando solo bundlePattern, `eu.sytue.one.notes.json`
// sobrevive a Clear y a ClearIf.
func TestSalirBorraTambienLosWidgetsDeLasSecciones(t *testing.T) {
	scope := fixture(t)
	ctx := context.Background()
	dir, _ := ajustes.Carpeta()
	publicarTodo := func() {
		t.Helper()
		for _, d := range []struct{ bundle, seccion, product string }{
			{"eu.sytue.one", "", "one"},
			{"eu.sytue.one", "notes", "notes"},
			{"eu.sytue.one", "docs", "docs"},
			{"eu.sytue.mail", "", "mail"},
		} {
			if err := publishDetail(ctx, d.bundle, d.seccion, d.product, scope, Detail{}, Vigencia); err != nil {
				t.Fatal(err)
			}
		}
	}
	quedan := func() string {
		t.Helper()
		entradas, _ := os.ReadDir(filepath.Join(dir, "widgets"))
		nombres := make([]string, 0, len(entradas))
		for _, e := range entradas {
			nombres = append(nombres, e.Name())
		}
		return strings.Join(nombres, " ")
	}

	publicarTodo()
	if err := ClearSeccionIf(ctx, "eu.sytue.one", "notes", scope.generation); err != nil {
		t.Fatal(err)
	}
	if got := quedan(); got != "eu.sytue.mail.json eu.sytue.one.docs.json eu.sytue.one.json" {
		t.Fatalf("tras ClearSeccionIf de notes quedan %q", got)
	}
	if err := ClearBundleIf(ctx, "eu.sytue.one", scope.generation); err != nil {
		t.Fatal(err)
	}
	if got := quedan(); got != "eu.sytue.mail.json eu.sytue.one.docs.json" {
		t.Fatalf("ClearBundleIf es el del principal y nada más; quedan %q", got)
	}
	if err := ClearSeccionIf(ctx, "eu.sytue.one", "inventado", scope.generation); !errors.Is(err, ErrInvalid) {
		t.Fatalf("una sección que no es un producto llegó al disco: %v", err)
	}

	for _, c := range []struct {
		nombre string
		borrar func() error
	}{
		{"Clear", func() error { return Clear(ctx) }},
		{"ClearIf", func() error { return ClearIf(ctx, scope.generation) }},
	} {
		publicarTodo()
		if err := c.borrar(); err != nil {
			t.Fatal(err)
		}
		if got := quedan(); got != "" {
			t.Fatalf("%s deja a la vista %q", c.nombre, got)
		}
	}
}
