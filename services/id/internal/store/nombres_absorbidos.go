// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// maxAbsorbidas acota la cadena de fusiones que se sigue (A en B, B en C…), como
// pg.maxSucesores: una más larga no es de verdad.
const maxAbsorbidas = 32

// NombresAbsorbidos son los nombres bajo los que pueden quedar objetos de la
// organización `orgID` que no llevan su slug de hoy: el de cada organización que se
// fusionó en ella, directa o indirectamente (organizations.merged_into_org_id con
// status 'merged', que se escribe al final de la fusión, cuando todos los servicios
// ya se movieron y se verificaron), y cada slug que ella o esas organizaciones
// retiraron al renombrarse (org_slug_claims.retired, que no se vuelve a dar). Las
// fusiones y los renombrados mueven filas, no objetos.
//
// La purga los pasa a las bases que no tienen admisión de ámbito (Cloud, Pages):
// las que la tienen saben lo suyo y no se fían de esto (pg.PurgarTenantConAbsorbidos).
//
// En la duda no se borra: un nombre que hoy es el slug de otra organización (que
// no sea esta ni una absorbida) no sale.
func (s *Store) NombresAbsorbidos(ctx context.Context, orgID string) ([]string, error) {
	rows, err := s.DB().Query(ctx, `
		WITH RECURSIVE absorbidas (id, profundidad) AS (
		    SELECT o.id, 1 FROM organizations o
		     WHERE o.merged_into_org_id = $1::uuid AND o.status = 'merged'
		    UNION
		    SELECT o.id, a.profundidad + 1 FROM organizations o
		      JOIN absorbidas a ON o.merged_into_org_id = a.id
		     WHERE o.status = 'merged' AND a.profundidad < $2
		), ids AS (
		    SELECT DISTINCT id FROM absorbidas
		), nombres AS (
		    SELECT o.slug AS nombre FROM organizations o JOIN ids ON ids.id = o.id
		    UNION
		    SELECT c.slug FROM org_slug_claims c
		     WHERE c.retired AND (c.org_id = $1::uuid OR c.org_id IN (SELECT id FROM ids))
		)
		SELECT n.nombre FROM nombres n
		 WHERE NOT EXISTS (
		    SELECT 1 FROM organizations x
		     WHERE x.slug = n.nombre AND x.id <> $1::uuid AND x.id NOT IN (SELECT id FROM ids))
		 ORDER BY 1`, orgID, maxAbsorbidas)
	if err != nil {
		return nil, errf("NombresAbsorbidos", err)
	}
	nombres, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return nombres, errf("NombresAbsorbidos.rows", err)
}
