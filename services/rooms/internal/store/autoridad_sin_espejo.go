// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// La autoridad del correo no depende del espejo de Matrix (ADR 0087).
//
// Rooms guarda un espejo del ciclo de vida de cada cuenta (matrix_identity_access
// y matrix_tenant_access) para gobernar Matrix: una baja se aplica siempre, y una
// reactivación solo cuando Synapse confirma que devolvió el acceso. Así que el
// espejo puede seguir denegado con la cuenta ya activa en Sytue ID: es un
// sobrebloqueo seguro para Matrix.
//
// La lectura de la autoridad del correo pasaba por ese espejo. Denegado,
// contestaba 403; el cliente se quedaba en la duda y la cuenta, sin salida: ni la
// bóveda (que no es Matrix) ni el traspaso (que se registra en esa misma lectura).
//
// En los productos que reciben por la bóveda, y con el registro de claves de
// Sytue ID, el espejo ya no corta:
//
//   - la lectura de la autoridad (MatrixStorageAuthority),
//   - el registro del traspaso (registrarTraspaso), y
//   - la base sobre la que se verifican las pruebas de la bóveda (baseDeBoveda).
//
// Lo que guarda la puerta es la comprobación EN VIVO contra Sytue ID que el
// servicio hace antes de llegar aquí (matrixNativeActor: cuenta activa y miembro
// de una organización activa). Una cuenta suspendida o expulsada sigue fuera, y si
// Sytue ID no contesta no hay respuesta. Lo de Matrix (sus pruebas, recibos,
// raíces y vallas) sigue pasando por el espejo: vigila a sus dispositivos.
//
// La decisión con el espejo denegado es la de siempre: la bóveda si es suya o
// hubo traspaso; si no, la de Matrix tal cual (es suya y pública, y con ella el
// cliente ofrece pasar a la bóveda); y si no hay ninguna, una cuenta nueva.

// bovedaSinEspejo dice si en este producto lo que no es de Matrix se lee sin el
// espejo: solo donde la entrada puede anclarse en la bóveda y hay registro de
// claves que lo diga.
func (s *Store) bovedaSinEspejo(product string) bool {
	return s.clavesBoveda != nil && productosConEntradaDeBoveda[product]
}

// conAutoridad abre la transacción de la autoridad de un ámbito: la de
// mantenimiento, la puerta del espejo de Matrix y la guarda de una fusión en
// curso. Con `espejoOpcional`, un espejo denegado no corta, en la MISMA
// transacción (una petición, una transacción); la guarda de la fusión, sí.
func (s *Store) conAutoridad(ctx context.Context, subject, product string, espejoOpcional bool, fn func(context.Context, pgx.Tx, storage.Scope) error) error {
	scope, err := cutoverScope(ctx, subject, product)
	if err != nil {
		return err
	}
	return s.enMantenimientoDe(ctx, func(tx pgx.Tx, _ string) error {
		dentro := func(ctx context.Context) error {
			var merge string
			if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.merge',true),'')`).Scan(&merge); err != nil {
				return err
			}
			if merge != "" && merge != "off" && merge != "false" && merge != "0" {
				return domain.ErrForbidden
			}
			if _, err := tx.Exec(ctx, `SELECT set_config('app.matrix_authority_owner',$1,true),set_config('app.matrix_authority_product',$2,true)`, scope.Subject, scope.Product); err != nil {
				return err
			}
			return fn(ctx, tx, scope)
		}
		conTx := matrixContext(ctx, tx)
		entro := false
		err := s.WithMatrixIdentity(conTx, subject, func(ctx context.Context) error {
			entro = true
			return dentro(ctx)
		})
		if !entro && espejoOpcional && errors.Is(err, domain.ErrMatrixIdentityDenied) {
			// El espejo de Matrix la deniega, y esto no es de Matrix (arriba).
			return dentro(conTx)
		}
		return err
	})
}

// lecturaAutoridad es lo que se lee de un ámbito para decidir su autoridad.
type lecturaAutoridad struct {
	scope    storage.Scope // vacío si la transacción no llegó a leer
	matrix   matrixproof.Authority
	traspaso estadoTraspaso
}

// leerAutoridad lee la autoridad de Matrix del ámbito y, con el registro de
// claves, su traspaso. El error es el de matrixAuthorityTx (ErrRootEnrollment: no
// hay autoridad de Matrix) o el de la puerta.
func (s *Store) leerAutoridad(ctx context.Context, subject, product string) (lecturaAutoridad, error) {
	espejoOpcional := s.bovedaSinEspejo(product)
	if s.lecturaAutoridad != nil {
		return s.lecturaAutoridad(ctx, subject, product, espejoOpcional)
	}
	var out lecturaAutoridad
	err := s.conAutoridad(ctx, subject, product, espejoOpcional, func(ctx context.Context, tx pgx.Tx, current storage.Scope) error {
		var (
			updatedAt time.Time
			err       error
		)
		out.scope = current
		out.matrix, updatedAt, err = readMatrixAuthorityTx(ctx, tx, current, false)
		if err != nil || s.clavesBoveda == nil {
			return err
		}
		out.traspaso, err = traspasoConFechaTx(ctx, tx, current, updatedAt)
		return err
	})
	return out, err
}
