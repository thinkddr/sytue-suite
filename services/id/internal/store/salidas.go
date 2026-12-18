// SPDX-License-Identifier: Apache-2.0

package store

import (
	"context"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// CUÁNDO SE QUITÓ A ALGUIEN DE UNA ORGANIZACIÓN (D6, ventana de gracia; migración
// 0133).
//
// La suelta automática de lo congelado de un ex miembro con la cuenta viva espera
// merge.GraciaExMiembro desde que se le quitó, para que un error al quitar a alguien
// se arregle volviéndole a invitar sin que pierda nada. Quitar una membresía borra su
// fila, así que la fecha se guarda aparte, en la MISMA sentencia que la borra: una
// vía que quitara membresías sin anotarlas dejaría a esas personas sin gracia en
// cuanto pasaran 30 días desde la migración. Por eso todo borrado de `memberships`
// pasa por quitarMembresias, salvo el de la purga de una cuenta borrada
// (PurgarCuentaPropia), que borra también sus salidas: una cuenta borrada no vuelve,
// la gracia no le sirve, y la purga está para romper el vínculo entre la persona y
// sus organizaciones, no para anotarlo otra vez.

// quitarMembresias borra las membresías que cumplen `donde` (una condición fija de
// quien llama, con sus argumentos) y anota la salida de cada una que existía. Si ya
// había una salida anotada (no debería: darle membresía la borra), gana la nueva:
// la gracia se cuenta desde la última vez que se le quitó.
func quitarMembresias(ctx context.Context, q pg.Querier, donde string, args ...any) error {
	_, err := q.Exec(ctx, `WITH salen AS (DELETE FROM memberships WHERE `+donde+` RETURNING org_id, user_id)
		INSERT INTO membership_departures (org_id, user_id) SELECT org_id, user_id FROM salen
		ON CONFLICT (org_id, user_id) DO UPDATE SET removed_at = EXCLUDED.removed_at`, args...)
	return err
}

// olvidarSalida borra la salida anotada de `userID` en `orgID`: ha vuelto a ser
// miembro, y si se le vuelve a quitar la gracia empieza de cero.
func olvidarSalida(ctx context.Context, q pg.Querier, orgID, userID string) error {
	_, err := q.Exec(ctx, `DELETE FROM membership_departures WHERE org_id=$1 AND user_id=$2`, orgID, userID)
	return err
}
