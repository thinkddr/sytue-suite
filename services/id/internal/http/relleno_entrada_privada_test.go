// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// paginasDe lista `xs` como lo haría la base: las de clave mayor que el cursor, hasta
// `lote`.
func paginasDe[T any](xs []T, clave func(T) string) func(context.Context, string, int) ([]T, error) {
	return func(_ context.Context, despues string, lote int) ([]T, error) {
		var pagina []T
		for _, x := range xs {
			if clave(x) > despues && len(pagina) < lote {
				pagina = append(pagina, x)
			}
		}
		return pagina, nil
	}
}

// El relleno de la entrada privada pasa por cada purga cerrada cuya organización
// sigue teniendo su slug, en cada base con entrada, y por cada cuenta suprimida; y
// por nada más: ni por el slug que se renombró, que hoy podría ser de otra
// organización, ni por las bajas propias, cuya entrada se retiene. En seco no toca
// nada. Lo que conserva una retención legal o la admisión sale como retenido, no
// como fallo.
//
// VISTO EN ROJO (2026-12-14), invirtiendo a mano cada regla: sin mirar SlugVigente,
// «en seco: {… Organizaciones:3 Saltadas:[] …}»; con la regla de lo muerto
// (cuentaQueNoVuelve) en vez de cuentaSuprimida, «en seco: {… Personas:3 …}»; sin el
// `return` del seco, «en seco se tocó [acme/calendar acme/hub globex/calendar
// globex/hub] []»; y sin soloPorRetencionLegal, «retenidas [calendar en globex:
// PTP01] y fallos [… entrada privada de hub en acme: pg: private storage purge under
// legal hold]».
func TestElRellenoDeLaEntradaRecorreSoloLoQueToca(t *testing.T) {
	purgas := paginasDe([]store.PurgaTerminada{
		{OrgID: "01", Slug: "acme", SlugVigente: true},
		{OrgID: "02", Slug: "renombrada"},
		{OrgID: "03", Slug: "globex", SlugVigente: true},
	}, func(p store.PurgaTerminada) string { return p.OrgID })
	cuentas := paginasDe([]store.CuentaQueNoVuelve{
		{ID: "a1", Supresion: true},
		{ID: "a2", BajaPropia: true},
		{ID: "a3", Supresion: true, Purgada: true},
		{ID: "a4"},
	}, func(c store.CuentaQueNoVuelve) string { return c.ID })
	var orgs, personas []string
	hacer := rellenoDeEntrada{
		organizacion: func(_ context.Context, p store.PurgaTerminada, f merge.FuenteRetenida) store.ProgresoServicio {
			orgs = append(orgs, p.Slug+"/"+f.Base)
			switch {
			case p.Slug == "globex" && f.Base == "calendar":
				return store.ProgresoServicio{Retenido: "PTP01"}
			case p.Slug == "globex":
				return store.ProgresoServicio{Error: "sin conexión"}
			}
			return store.ProgresoServicio{Filas: 3}
		},
		persona: func(_ context.Context, id string) error {
			personas = append(personas, id)
			if id == "a3" {
				return errors.Join(fmt.Errorf("entrada privada de hub en acme: %w", pg.ErrPrivateStorageLegalHold))
			}
			return nil
		},
	}
	s := &Server{log: slog.New(slog.DiscardHandler)}

	seco, err := s.rellenarEntradaPrivada(t.Context(), purgas, cuentas, hacer, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(orgs)+len(personas) > 0 {
		t.Fatalf("en seco se tocó %v %v", orgs, personas)
	}
	if seco.Organizaciones != 2 || seco.Personas != 2 || !slices.Equal(seco.Saltadas, []string{"renombrada"}) {
		t.Fatalf("en seco: %+v", seco)
	}

	r, err := s.rellenarEntradaPrivada(t.Context(), purgas, cuentas, hacer, false)
	if err != nil {
		t.Fatal(err)
	}
	quiere := make([]string, 0, 2*len(merge.FuentesConEntradaPrivada()))
	filas := map[string]int{}
	for _, slug := range []string{"acme", "globex"} {
		for _, f := range merge.FuentesConEntradaPrivada() {
			quiere = append(quiere, slug+"/"+f.Base)
			filas[f.Producto] = 3
		}
	}
	if !slices.Equal(orgs, quiere) {
		t.Fatalf("organizaciones recorridas %v; quiere %v", orgs, quiere)
	}
	if !slices.Equal(personas, []string{"a1", "a3"}) {
		t.Fatalf("personas recorridas %v; quiere [a1 a3]", personas)
	}
	if !maps.Equal(r.Filas, filas) || !slices.Equal(r.Saltadas, []string{"renombrada"}) {
		t.Fatalf("filas %v, saltadas %v", r.Filas, r.Saltadas)
	}
	if len(r.Retenidas) != 2 || len(r.Fallos) != 1 || !strings.Contains(r.Fallos[0].Error(), "globex: sin conexión") {
		t.Fatalf("retenidas %v y fallos %v", r.Retenidas, r.Fallos)
	}
}

// baseConPuerta contesta a la pregunta de pg.ComprobarPuertaDeEntradaPrivada.
type baseConPuerta struct {
	pg.Database
	puerta, entrada bool
}

func (b baseConPuerta) QueryRow(context.Context, string, ...any) pgx.Row {
	return filaDePuerta(b)
}

type filaDePuerta baseConPuerta

func (f filaDePuerta) Scan(dest ...any) error {
	*dest[0].(*bool), *dest[1].(*bool) = f.puerta, f.entrada
	return nil
}

// El relleno no empieza si una base con entrada privada no tiene la puerta de su
// purga: la purga de cada organización la contaría como cero y la daría por hecha
// sin haberla visto. Una base que el despliegue no tiene, o una sin entrada, no lo
// impide.
//
// VISTO EN ROJO (2026-12-14): sin anotar la base en `faltan`, «sin la puerta de
// calendar: <nil>».
func TestElRellenoDeLaEntradaExigeLaPuerta(t *testing.T) {
	comprobar := func(bases map[string]pg.Database) error {
		s := &Server{log: slog.New(slog.DiscardHandler), basesDeServicio: func(_ context.Context, base string) (pg.Database, func(), error) {
			if db, ok := bases[base]; ok {
				return db, func() {}, nil
			}
			return nil, nil, &pgconn.PgError{Code: "3D000"}
		}}
		b := s.basesUnaVez()
		defer b.cerrar()
		return comprobarPuertasDeEntrada(t.Context(), b)
	}
	if err := comprobar(map[string]pg.Database{
		"hub": baseConPuerta{puerta: true, entrada: true}, "calendar": baseConPuerta{entrada: true},
	}); err == nil || !strings.Contains(err.Error(), "calendar aún no tiene la puerta") {
		t.Fatalf("sin la puerta de calendar: %v", err)
	}
	if err := comprobar(map[string]pg.Database{
		"hub": baseConPuerta{puerta: true, entrada: true}, "calendar": baseConPuerta{},
	}); err != nil {
		t.Fatalf("una base sin entrada lo impidió: %v", err)
	}
	if err := comprobar(map[string]pg.Database{"calendar": baseConPuerta{puerta: true, entrada: true}}); err != nil {
		t.Fatalf("una base que el despliegue no tiene lo impidió: %v", err)
	}
}
