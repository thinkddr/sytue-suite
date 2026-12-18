// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almanaque

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// esquema es la base entera (almanaque.go explica cada tabla).
const esquema = `
CREATE TABLE IF NOT EXISTS meta (clave TEXT PRIMARY KEY, valor TEXT NOT NULL);
INSERT OR IGNORE INTO meta (clave, valor) VALUES ('esquema', '1'), ('revision', '0');

-- Cada fila de Calendar con su JSON tal cual.
CREATE TABLE IF NOT EXISTS fila (
  clase TEXT NOT NULL,   -- calendar, object, event, attendee, reminder, invitation…
  id    TEXT NOT NULL,
  json  TEXT NOT NULL,
  PRIMARY KEY (clase, id)
) WITHOUT ROWID;
`

// claveMigrada es la de la marca de la migración en meta (migrar.go).
const claveMigrada = "migrada"

// errSinEsquema: la base existe pero aún no tiene sus tablas (otro proceso la acaba de
// crear y no ha llegado a prepararla).
var errSinEsquema = errors.New("almanaque: la base aún no tiene su esquema")

// migrada dice si la base ya tiene la marca de la migración (aunque fuera de nada).
func migrada(ctx context.Context, q consulta) (bool, error) {
	var valor string
	err := q.QueryRowContext(ctx, `SELECT valor FROM meta WHERE clave = ?`, claveMigrada).Scan(&valor)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	case err != nil && strings.Contains(err.Error(), "no such table"):
		return false, errSinEsquema
	case err != nil:
		return false, err
	}
	return true, nil
}
