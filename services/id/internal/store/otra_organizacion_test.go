// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// txConRLS hace lo que la migración 0127 con las membresías de alguien que está en dos
// organizaciones: con el ámbito de una puesto, la de la otra no se ve.
type txConRLS struct {
	pg.Querier
	ambito Ambito
}

func (t *txConRLS) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if !strings.Contains(sql, "set_config('app.org_id'") {
		panic("sentencia inesperada: " + sql)
	}
	t.ambito = Ambito{OrgID: args[0].(string), Tenant: args[1].(string), UserID: args[2].(string)}
	return pgconn.NewCommandTag("SELECT 1"), nil
}

func (t *txConRLS) QueryRow(context.Context, string, ...any) pgx.Row {
	return filaFalsa{t.ambito.OrgID == ""}
}

// La baja de Sytue Admin va confinada a la organización activa (confinarAOrgActiva) y el
// DELETE de SCIM no: las dos tienen que ver que la persona está en otra, y lo que venga
// después en la transacción, seguir con el ámbito de su petición.
//
// VISTO EN ROJO (2026-12-22): sin quitar el ámbito de la organización al preguntar,
// «confinada: no ve la otra organización», y la baja habría cerrado la cuenta entera.
func TestLaOtraOrganizacionSeVeDesdeUnaPeticionConfinada(t *testing.T) {
	const org, ana = "6f1c9b8e-1d2a-4c3b-9e8f-7a6b5c4d3e2f", "0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b"
	for nombre, ctx := range map[string]context.Context{
		"confinada":  ConAmbitoDeOrganizacion(context.Background(), org, "acme"),
		"sin ámbito": context.Background(),
	} {
		antes, _ := AmbitoDe(ctx)
		tx := &txConRLS{ambito: antes}
		otra, err := (&Store{}).TieneOtraOrganizacion(ctx, tx, ana, org)
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if !otra {
			t.Errorf("%s: no ve la otra organización", nombre)
		}
		if tx.ambito != antes {
			t.Errorf("%s: la transacción sigue con %+v; quiero el ámbito de la petición, %+v", nombre, tx.ambito, antes)
		}
	}
}
