// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// BORRAR EN ROOMS LO DE LAS CUENTAS PURGADAS ANTES DE D1 — operación de una vez.
//
//	id matrix-delete-purged
//
// Desde D1 (2026-12-07) la purga de una baja pide a Rooms, en la misma
// transacción que anonimiza la ficha, que borre lo que custodia de la persona: su
// clave de recuperación de Matrix y sus envoltorios. Las cuentas purgadas antes
// solo mandaron «suspended», y Rooms solo los borra con «deleted»: siguen allí.
// Esto encola el «deleted» que les falta (store.EncolarBorradoMatrixDePurgadas) y
// el repartidor del servidor lo entrega.
//
// Subcomando y no un paso más del barrido de cuentas borradas, por tres motivos.
// El conjunto está cerrado: desde D1 ninguna purga se queda sin su borrado, así
// que un paso permanente sería una consulta cada diez minutos, para siempre, para
// algo que se hace una vez. Lo que dice «ya lo tiene» es la fila del outbox, y el
// outbox poda lo entregado a la semana (CleanupExpired): en el barrido, cada cuenta
// purgada —de antes y de después de D1— volvería a mandarse cada semana. Y
// evitarlo pediría una columna nueva en users, una migración para un trabajo de
// una vez. Como rename-org, lo lanza quien opera, ve cuántas encoló y lo puede
// repetir sin daño.
//
// Solo necesita SYTUE_ID_DATABASE_DSN, como rename-org. No hace falta Rooms para
// encolar: si no está configurado ahora, lo encolado sale cuando el servidor
// arranque con él.
func runMatrixBorrarPurgadas(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "uso: id matrix-delete-purged (sin argumentos)")
		return 2
	}
	dsn := os.Getenv("SYTUE_ID_DATABASE_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "falta SYTUE_ID_DATABASE_DSN")
		return 2
	}
	ctx := context.Background()
	pool, err := pg.Connect(ctx, pg.Config{DSN: dsn, MaxConns: 2})
	if err != nil {
		fmt.Fprintf(os.Stderr, "conexión: %v\n", err)
		return 1
	}
	defer pool.Close()
	return borrarEnRoomsLasPurgadas(ctx, store.New(pool), os.Getenv("SYTUE_ID_MATRIX_LIFECYCLE_SECRET") != "")
}

// borrarEnRoomsLasPurgadas es el subcomando sin la conexión, para las pruebas.
//
// El store va sin guardián a propósito: con él, hayOutboxMatrix daría el outbox
// por hecho aunque el servidor no lo hubiera creado nunca, y encolar fallaría.
// Sin él, lo que decide es si existe events_outbox, que existe desde que Rooms se
// configuró alguna vez: si nunca lo estuvo, Rooms no custodia nada de nadie.
func borrarEnRoomsLasPurgadas(ctx context.Context, st *store.Store, conRooms bool) int {
	n, err := st.EncolarBorradoMatrixDePurgadas(ctx, 500)
	switch {
	case errors.Is(err, store.ErrSinOutboxMatrix):
		fmt.Println("esta instalación nunca ha entregado a Rooms (no existe events_outbox): no hay nada que borrar allí")
		return 0
	case err != nil:
		fmt.Fprintf(os.Stderr, "encolado el borrado en Rooms de %d cuentas purgadas antes del fallo: %v\nrepetirlo es seguro: sigue por las que faltan\n", n, err)
		return 1
	}
	fmt.Printf("encolado el borrado en Rooms de %d cuentas purgadas\n", n)
	if n > 0 && !conRooms {
		fmt.Println("aviso: SYTUE_ID_MATRIX_LIFECYCLE_SECRET no está en este entorno; lo encolado sale cuando el servidor arranque con Rooms configurado")
	}
	return 0
}
