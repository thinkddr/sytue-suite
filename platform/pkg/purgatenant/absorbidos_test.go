// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package purgatenant

import (
	"context"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// apuntado es un almacén que solo apunta lo que se le pide borrar.
type apuntado struct{ prefijos, claves []string }

func (a *apuntado) BorrarTenant(context.Context, tenancy.Tenant) (int, error) { return 0, nil }

func (a *apuntado) BorrarPrefijo(_ context.Context, p string) (int, error) {
	a.prefijos = append(a.prefijos, p)
	return 1, nil
}

func (a *apuntado) BorrarClave(_ context.Context, k string) error {
	a.claves = append(a.claves, k)
	return nil
}

// UN NOMBRE ABSORBIDO SE LLEVA TAMBIÉN SUS PREFIJOS DE FUERA (tanda 11, O6). La
// orden de un tenant que absorbió otro por una fusión trae `tenants/<nombre>/`; en
// Cloud las copias de sus Postgres viven en `backups/<nombre>/`, fuera de ese
// prefijo, y se quedaban. Solo con un slug válido distinto del propio, y solo si el
// servicio lo declara: un prefijo cualquiera acabado en «/» (las webs de Pages) no
// es un nombre, y Drive y Mail no lo declaran.
//
// VISTO EN ROJO (2026-12-14): sin la expansión, `backups/vieja/` no se borraba; sin
// tenancy.ValidSlug en absorbidoDe, «tenants/../» borraba `backups/../` y
// «tenants/a/b/», `backups/a/b/`.
func TestElNombreAbsorbidoSeLlevaSusPrefijosDeFuera(t *testing.T) {
	orden := pg.PurgaDeObjetos{Slug: "acme", Claves: []string{
		"tenants/vieja/", "tenants/acme/", "tenants/../", "tenants/a/b/", "shared/sitios/x/", "build-logs/b.log",
	}}
	backups := func(nombre string) []string { return []string{"backups/" + nombre + "/"} }

	a := &apuntado{}
	if _, err := (Trabajador{Almacen: a, PrefijosDeAbsorbido: backups}).cumplir(context.Background(), orden); err != nil {
		t.Fatal(err)
	}
	want := []string{"tenants/vieja/", "backups/vieja/", "tenants/acme/", "tenants/../", "tenants/a/b/", "shared/sitios/x/"}
	if !slices.Equal(a.prefijos, want) {
		t.Fatalf("prefijos borrados %q, quiero %q", a.prefijos, want)
	}
	if !slices.Equal(a.claves, []string{"build-logs/b.log"}) {
		t.Fatalf("claves borradas %q", a.claves)
	}

	sin := &apuntado{}
	if _, err := (Trabajador{Almacen: sin}).cumplir(context.Background(), orden); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(sin.prefijos, "backups/vieja/") {
		t.Fatalf("un servicio que no declara PrefijosDeAbsorbido borró %q", sin.prefijos)
	}
}
