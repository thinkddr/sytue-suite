// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

// baseQueRechaza es la base de un servicio cuya transacción de soltar termina con
// `err`, como la deja el COMMIT: sin tocar nada.
type baseQueRechaza struct {
	pg.Database
	err error
}

func (b baseQueRechaza) InTx(context.Context, func(pgx.Tx) error) error { return b.err }

// Soltar desde la consola mientras una fusión tiene cerrada la organización: la
// valla de admisión (PST03 «scope admission closed or retired») lo para al
// confirmar, también sin traducir. No se soltó nada y no es un fallo: el resultado
// es «merging», para que la consola diga que se repita cuando acabe. Cualquier otro
// rechazo sigue siendo «error», y la época que cambió, «stale».
//
// VISTO EN ROJO (2026-12-14): sin el caso de la valla, la fusión salía «error»
// (resultado {Product:docs Result:error Epoch:}).
func TestSoltarDeAdministracionDuranteUnaFusionEsEsperar(t *testing.T) {
	fuente := merge.FuentesRetenidas[1]
	if fuente.Producto != "docs" {
		t.Fatalf("la segunda fuente es %q", fuente.Producto)
	}
	epoca := uuid.New()
	it := itemSoltar{fuente: fuente, epoca: epoca}
	fila := &pg.RetainedPrivateStorage{Epoch: epoca}
	suelta := merge.Suelta{Clases: []merge.ClaseDeFuente{fuente.Clase}}
	s := &Server{log: slog.New(slog.DiscardHandler)}
	valla := &pgconn.PgError{Code: "PST03", Message: "scope admission closed or retired"}
	for _, c := range []struct {
		nombre string
		err    error
		quiero string
	}{
		{"la valla tal cual", valla, "merging"},
		{"la valla al confirmar", fmt.Errorf("commit: %w", valla), "merging"},
		{"la época cambió", fmt.Errorf("soltar: %w", pg.ErrPrivateStorageReleaseStale), "stale"},
		{"otra valla", &pgconn.PgError{Code: "PST03", Message: "private_storage_pair_mismatch"}, "error"},
		{"la red", errors.New("conexión cortada"), "error"},
	} {
		bases := &basesAbiertas{abiertas: map[string]pg.Database{fuente.Base: baseQueRechaza{err: c.err}}}
		res := s.soltarDeAdministracion(t.Context(), bases, it, fila, true, suelta, "acme", "persona-1", "admin-1", time.Now(), nil)
		if res.Result != c.quiero || res.Epoch != "" {
			t.Errorf("%s: resultado %+v; quiero %q", c.nombre, res, c.quiero)
		}
	}
}
