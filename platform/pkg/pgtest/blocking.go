// SPDX-License-Identifier: Apache-2.0
package pgtest

import (
	"context"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// WaitBlocked espera a que la sesión `blocked` quede esperando un cerrojo que
// retiene `blocker`, mirando el grafo de cerrojos real de PostgreSQL: un sleep o
// una gorrutina que quizá no ha corrido todavía no demuestran que un guardián de
// concurrencia haya bloqueado. Falla el test si vence ctx.
//
// Hubo otra igual, WaitForBlockingPID (locks.go): la misma consulta y el mismo
// bucle con otro nombre, otro intervalo y otro mensaje. Quien la usaba llama a
// esta, que hace lo mismo.
func WaitBlocked(ctx context.Context, t testing.TB, q pg.Querier, blocked, blocker int32) {
	t.Helper()
	if _, err := esperarCerrojo(ctx, q, nil,
		`SELECT $1::integer=ANY(pg_blocking_pids($2::integer))`, blocker, blocked); err != nil {
		t.Fatal("expected PostgreSQL lock dependency was not observed: ", err)
	}
}

// EsperarBloqueadaPor es WaitBlocked para cuando solo se conoce quién retiene el
// cerrojo: espera a que alguna sesión quede esperando uno de `blocker` y devuelve
// su pid. Sirve cuando la sesión que se bloquea es la de un método que toma su
// conexión del pool sin exponerla, como los del store de un servicio; con su pid,
// WaitBlocked o esta misma pueden seguir la cadena. Falla el test si vence ctx.
func EsperarBloqueadaPor(ctx context.Context, t testing.TB, q pg.Querier, blocker int32) int32 {
	t.Helper()
	const bloqueada = `FROM pg_stat_activity WHERE $1::integer=ANY(pg_blocking_pids(pid))`
	if _, err := esperarCerrojo(ctx, q, nil, `SELECT EXISTS(SELECT 1 `+bloqueada+`)`, blocker); err != nil {
		t.Fatal("expected a session waiting on a lock of ", blocker, ": ", err)
	}
	var pid int32
	if err := q.QueryRow(ctx, `SELECT pid `+bloqueada+` ORDER BY pid LIMIT 1`, blocker).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	return pid
}

// EsperarUnBloqueo es WaitBlocked para cuando no se conocen los pid: espera a
// que alguna sesión de la base de q quede esperando un cerrojo que retiene otra.
// Sirve desde un gancho que no recibe la conexión, como el guardián de acceso
// externo de Sytue ID, que corre con la transacción de un pool a medias.
//
// Vuelve con true al verlo, con false si antes se cierra parar (nil: no se
// para), y con error si vence ctx. No llama a t.Fatal porque suele correr fuera
// de la gorrutina del test.
func EsperarUnBloqueo(ctx context.Context, q pg.Querier, parar <-chan struct{}) (bool, error) {
	return esperarCerrojo(ctx, q, parar, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity
		WHERE datname=current_database() AND cardinality(pg_blocking_pids(pid))>0)`)
}

// esperarCerrojo repite una consulta que devuelve un booleano hasta que da true
// (vuelve con true), se cierra parar (con false; nil no se cierra nunca) o vence
// ctx (con su error). Es el bucle de las dos esperas de arriba.
func esperarCerrojo(ctx context.Context, q pg.Querier, parar <-chan struct{}, consulta string, args ...any) (bool, error) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var visto bool
		if err := q.QueryRow(ctx, consulta, args...).Scan(&visto); err != nil {
			return false, err
		}
		if visto {
			return true, nil
		}
		select {
		case <-ticker.C:
		case <-parar:
			return false, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}
