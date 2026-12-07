// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tablas

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// esquema es la base entera (tablas.go explica cada tabla).
const esquema = `
CREATE TABLE IF NOT EXISTS meta (clave TEXT PRIMARY KEY, valor TEXT NOT NULL);
INSERT OR IGNORE INTO meta (clave, valor) VALUES ('esquema', '1'), ('revision', '0');

-- Cada fila de Bases con su JSON tal cual.
CREATE TABLE IF NOT EXISTS fila (
  clase   TEXT NOT NULL,  -- base, table, field, view, record, comment, file
  id      TEXT NOT NULL,
  estado  TEXT NOT NULL,  -- live o trash (el de su JSON)
  json    TEXT NOT NULL,
  fichero TEXT,           -- la huella del fichero de objetos/ que cita (una ficha de adjunto)
  PRIMARY KEY (clase, id)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS fila_fichero ON fila (fichero) WHERE fichero IS NOT NULL;

-- Los ficheros de objetos/ que había al migrar: son también del almacén de antes, que no
-- se toca hasta que la persona lo borre (antes.go).
CREATE TABLE IF NOT EXISTS de_antes (sha TEXT PRIMARY KEY) WITHOUT ROWID;

-- Los ficheros que han dejado de citarse y aún no se han quitado del disco (objetos.go).
CREATE TABLE IF NOT EXISTS por_borrar (sha TEXT PRIMARY KEY) WITHOUT ROWID;
`

// claveMigrada es la de la marca de la migración en meta (migrar.go).
const claveMigrada = "migrada"

// errSinEsquema: la base existe pero aún no tiene sus tablas (otro proceso la acaba de
// crear y no ha llegado a prepararla).
var errSinEsquema = errors.New("tablas: la base aún no tiene su esquema")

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
