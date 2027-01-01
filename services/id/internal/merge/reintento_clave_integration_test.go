// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"errors"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
)

// carreraEntreGanchoYUpdate monta una base mínima con una tabla de una fila por
// organización (la cuota del Drive es así) y un gancho que la junta. La fila del
// destino «nace» justo después del gancho las primeras `nacimientos` veces: es lo
// que hace el Drive cuando alguien del destino abre su unidad en la ventana entre el
// gancho y el UPDATE. La secuencia no se deshace con el ROLLBACK, así que cuenta los
// intentos de verdad.
func carreraEntreGanchoYUpdate(t *testing.T, nacimientos int) *pgtest.Harness {
	t.Helper()
	h := pgtest.New(t, fstest.MapFS{"migrations/0001_vacia.up.sql": &fstest.MapFile{Data: []byte(`SELECT 1;`)}}, "migrations")
	admin := h.PoolSinRLS(t)
	tablaMovible(t, admin, `CREATE TABLE fusion_cuotas(tenant text PRIMARY KEY, usado bigint NOT NULL)`, "fusion_cuotas")
	if _, err := admin.Exec(t.Context(), `CREATE SEQUENCE fusion_intentos;
	    CREATE FUNCTION `+PrepareFunc+`(source text, target text) RETURNS text LANGUAGE plpgsql AS $f$
	    BEGIN
	      UPDATE fusion_cuotas SET usado = usado + coalesce((SELECT usado FROM fusion_cuotas WHERE tenant = target), 0)
	       WHERE tenant = source;
	      DELETE FROM fusion_cuotas WHERE tenant = target;
	      IF nextval('fusion_intentos') <= `+strconv.Itoa(nacimientos)+` THEN
	        INSERT INTO fusion_cuotas VALUES(target, 0);
	      END IF;
	      RETURN 'cuota del destino juntada en la del origen';
	    END $f$`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(t.Context(), `INSERT INTO fusion_cuotas VALUES($1,10),($2,5)`, origen, destino); err != nil {
		t.Fatal(err)
	}
	return h
}

// D2, segunda revisión: una fila que el servicio crea solo y nace entre el gancho y
// el UPDATE hacía chocar el servicio con 23505, con los anteriores ya confirmados:
// la fusión quedaba a medias. MoveService lo repite y, al repetirlo, el gancho la
// junta.
//
// VISTO EN ROJO (2026-12-07): sin el reintento, MoveService devolvía el 23505 de
// fusion_cuotas_pkey en el primer intento y la cuota seguía en el origen.
func TestUnaFilaQueNaceEntreElGanchoYElUpdateSeJuntaAlRepetir(t *testing.T) {
	t.Parallel()
	h := carreraEntreGanchoYUpdate(t, 1)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("la fila nacida en la ventana debía juntarse al repetir: %v", err)
	}
	var usado, intentos int64
	if err := admin.QueryRow(ctx, `SELECT usado FROM fusion_cuotas WHERE tenant=$1`, destino).Scan(&usado); err != nil || usado != 15 {
		t.Fatalf("la cuota del destino: %d %v (quiero 15: la del origen, 10, más la del destino, 5; el primer intento se deshizo entero)", usado, err)
	}
	if n := cuenta(ctx, t, admin, "fusion_cuotas", origen); n != 0 {
		t.Fatalf("quedan %d cuotas en el origen", n)
	}
	if err := admin.QueryRow(ctx, `SELECT last_value FROM fusion_intentos`).Scan(&intentos); err != nil || intentos != 2 {
		t.Fatalf("intentos: %d %v (quiero 2: el que choca y el que junta)", intentos, err)
	}
	if res.Rows["fusion_cuotas"] != 1 {
		t.Fatalf("resultado del intento bueno: %+v", res)
	}
}

// Y una colisión que no se resuelve sola sale con su 23505, como siempre, después
// de los intentos: el reintento no esconde los choques de verdad ni da vueltas sin
// fin.
func TestUnaClaveQueChocaSiempreFallaTrasTresIntentos(t *testing.T) {
	t.Parallel()
	h := carreraEntreGanchoYUpdate(t, 9)
	ctx := t.Context()
	_, err := MoveService(ctx, h.Pool, origen, destino)
	var dbErr *pgconn.PgError
	if !errors.As(err, &dbErr) || dbErr.Code != "23505" {
		t.Fatalf("debía salir el 23505: %v", err)
	}
	var intentos int64
	if err := h.PoolSinRLS(t).QueryRow(ctx, `SELECT last_value FROM fusion_intentos`).Scan(&intentos); err != nil || intentos != intentosPorServicio {
		t.Fatalf("intentos: %d %v (quiero %d)", intentos, err, intentosPorServicio)
	}
}
