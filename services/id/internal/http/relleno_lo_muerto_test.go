// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// El relleno de lo muerto pasa por todas las cuentas que no vuelven, de página en
// página con el id de la última como cursor, y no por otras aunque la consulta
// las devuelva: la regla es la de merge.DecidirPurgaDeLoMuerto.
//
// VISTO EN ROJO (2026-12-13): sin el filtro de cuentaQueNoVuelve, la cuenta 03 (ni
// baja propia ni supresión) también se recorría; con el cursor en la primera de la
// página en vez de en la última, la segunda página volvía a empezar por la 02.
func TestElRellenoRecorreSoloLasCuentasQueNoVuelven(t *testing.T) {
	cuentas := []store.CuentaQueNoVuelve{
		{ID: "01", BajaPropia: true},
		{ID: "02", Supresion: true},
		{ID: "03"},
		{ID: "04", BajaPropia: true, Purgada: true},
		{ID: "05", Supresion: true, Purgada: true},
	}
	var cursores []string
	listar := func(_ context.Context, despues string, lote int) ([]store.CuentaQueNoVuelve, error) {
		cursores = append(cursores, despues)
		if len(cursores) > 10 {
			return nil, errors.New("el cursor no avanza")
		}
		var pagina []store.CuentaQueNoVuelve
		for _, c := range cuentas {
			if c.ID > despues && len(pagina) < lote {
				pagina = append(pagina, c)
			}
		}
		return pagina, nil
	}
	var vistas []string
	personas, err := recorrerCuentasQueNoVuelven(context.Background(), listar, 2, func(id string) {
		vistas = append(vistas, id)
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"01", "02", "04", "05"}; !slices.Equal(vistas, want) || personas != len(want) {
		t.Fatalf("recorridas %v (%d personas), quería %v", vistas, personas, want)
	}
	if want := []string{"", "02", "04"}; !slices.Equal(cursores, want) {
		t.Fatalf("cursores %q, quería %q", cursores, want)
	}

	caida := errors.New("base caída")
	if _, err := recorrerCuentasQueNoVuelven(context.Background(), func(context.Context, string, int) ([]store.CuentaQueNoVuelve, error) {
		return nil, caida
	}, 2, func(string) {}); !errors.Is(err, caida) {
		t.Fatalf("un fallo al leer las cuentas se perdía: %v", err)
	}
}

// Una base caída se intenta abrir una vez en todo el relleno, no una por cada
// cuenta que no vuelve, y su fallo sigue saliendo en cada una de ellas para que
// quien opera sepa que tiene que repetirlo. Las que no existen tampoco se reabren.
//
// VISTO EN ROJO (2026-12-13): sin recordar el fallo en basesAbiertas, con tres
// cuentas el Hub caído se intentaba abrir tres veces.
func TestElRellenoNoReabreUnaBaseCaida(t *testing.T) {
	intentos := map[string]int{}
	caida := errors.New("el hub no contesta")
	s := &Server{log: slog.New(slog.DiscardHandler), basesDeServicio: func(_ context.Context, base string) (pg.Database, func(), error) {
		intentos[base]++
		if base == "hub" {
			return nil, nil, caida
		}
		return nil, nil, &pgconn.PgError{Code: "3D000"}
	}}
	listar := func(context.Context, string, int) ([]store.CuentaQueNoVuelve, error) {
		return []store.CuentaQueNoVuelve{{ID: "01", BajaPropia: true}, {ID: "02", Supresion: true}, {ID: "03", BajaPropia: true, Purgada: true}}, nil
	}
	res, err := s.rellenarLoMuerto(t.Context(), listar, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Personas != 3 {
		t.Fatalf("personas: %d; quiero 3", res.Personas)
	}
	for base, n := range intentos {
		if n != 1 {
			t.Errorf("%s se intentó abrir %d veces; quiero 1", base, n)
		}
	}
	if len(res.Fallos) != 3 {
		t.Fatalf("el fallo del hub tenía que salir en cada cuenta: %v", res.Fallos)
	}
	for _, f := range res.Fallos {
		if !errors.Is(f, caida) {
			t.Errorf("fallo inesperado: %v", f)
		}
	}
}
