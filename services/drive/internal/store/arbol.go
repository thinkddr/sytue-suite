// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
)

// Cerrojos del árbol. Comprobar que la carpeta de destino sigue viva y escribir
// después son dos sentencias: si entre medias otra petición la tira a la papelera, lo
// movido queda VIVO dentro de una carpeta tirada, y no sale ni en el listado ni en la
// papelera (y se purga con ella). Y dos carpetas movidas a la vez, cada una dentro de
// la otra, dejan un ciclo suelto de la raíz. Ninguna de las dos la ve un índice.
//
// Quien cambia la forma del árbol (mover carpetas, tirar, restaurar, purgar) coge el
// cerrojo entero; quien solo pone algo dentro de una carpeta (crear, subir, copiar,
// mover un fichero), el compartido, y no espera a los demás. Es de transacción: se
// suelta solo. Va SIEMPRE antes que la fila de la cuota.
const claveDelArbolSQL = `hashtextextended('drive-arbol|' || $1 || '|' || coalesce(
	nullif(current_setting('app.team_drive', true), ''),
	nullif(current_setting('app.channel', true), ''),
	current_setting('app.owner_sub', true), ''), 0)`

// cambiarArbol coge el cerrojo entero del árbol del ámbito en curso.
func cambiarArbol(ctx context.Context, tx pgx.Tx, tenant string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(`+claveDelArbolSQL+`)`, tenant); err != nil {
		return fmt.Errorf("store: cerrojo del árbol: %w", err)
	}
	return nil
}

// ponerEnArbol coge el cerrojo compartido y comprueba que la carpeta de destino existe
// en el ámbito y está viva. Lo segundo solo vale con lo primero cogido.
func ponerEnArbol(ctx context.Context, tx pgx.Tx, tenant string, carpeta uuid.UUID) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(`+claveDelArbolSQL+`)`, tenant); err != nil {
		return fmt.Errorf("store: cerrojo del árbol: %w", err)
	}
	return carpetaViva(ctx, tx, tenant, carpeta)
}

// carpetaViva devuelve ErrInvalidParent si la carpeta no existe en el ámbito de la
// transacción o está en la papelera.
func carpetaViva(ctx context.Context, tx pgx.Tx, tenant string, id uuid.UUID) error {
	var ok bool
	err := tx.QueryRow(ctx,
		`SELECT true FROM folders WHERE tenant=$1 AND `+ambitoSQL+` AND id=$2 AND deleted_at IS NULL`,
		tenant, id).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrInvalidParent
	}
	return err
}

// dondeRestaurar es la carpeta a la que vuelve algo de la papelera: la suya si sigue
// viva y, si no (la tiraron después, o ya no está), la raíz del ámbito. Restaurar
// dentro de una carpeta tirada lo dejaría sin salir en ningún sitio.
func dondeRestaurar(ctx context.Context, tx pgx.Tx, tenant string, suya *uuid.UUID) (uuid.UUID, error) {
	if suya != nil {
		err := carpetaViva(ctx, tx, tenant, *suya)
		if err == nil {
			return *suya, nil
		}
		if !errors.Is(err, domain.ErrInvalidParent) {
			return uuid.Nil, err
		}
	}
	var raiz uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT id FROM folders WHERE tenant=$1 AND `+ambitoSQL+` AND parent_id IS NULL AND deleted_at IS NULL
		 ORDER BY is_root DESC LIMIT 1`, tenant).Scan(&raiz)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, domain.ErrInvalidParent
	}
	return raiz, err
}

// nombreLibre es `name`, o «name (2)» si en la carpeta ya hay algo vivo de su clase con
// ese nombre (tabla y columna son constantes de quien llama, no entrada).
func nombreLibre(ctx context.Context, tx pgx.Tx, tenant, tabla, columna string, carpeta uuid.UUID, name string) (string, error) {
	return uniqueUploadName(name, func(cand string) (bool, error) {
		var hay bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM `+tabla+` WHERE tenant=$1 AND `+ambitoSQL+` AND `+columna+`=$2
			 AND lower(name)=lower($3) AND deleted_at IS NULL)`,
			tenant, carpeta, cand).Scan(&hay)
		return hay, err
	})
}

// restoreFileTx devuelve un fichero de la papelera a su carpeta, o a la raíz si su
// carpeta ya no está. Si allí hay otro con el mismo nombre, vuelve con uno libre: no
// recuperar un fichero porque hay otro que se llama igual es perderlo.
func restoreFileTx(ctx context.Context, tx pgx.Tx, tenant string, id uuid.UUID) (domain.File, error) {
	if err := cambiarArbol(ctx, tx, tenant); err != nil {
		return domain.File{}, err
	}
	var suya uuid.UUID
	var name string
	if err := tx.QueryRow(ctx,
		`SELECT folder_id, name FROM files WHERE tenant=$1 AND `+ambitoSQL+` AND id=$2 AND deleted_at IS NOT NULL`,
		tenant, id).Scan(&suya, &name); err != nil {
		return domain.File{}, err
	}
	destino, err := dondeRestaurar(ctx, tx, tenant, &suya)
	if err != nil {
		return domain.File{}, err
	}
	if name, err = nombreLibre(ctx, tx, tenant, "files", "folder_id", destino, name); err != nil {
		return domain.File{}, err
	}
	f, err := scanFile(tx.QueryRow(ctx,
		`UPDATE files SET deleted_at=NULL, folder_id=$3, name=$4, updated_at=now()
		 WHERE tenant=$1 AND `+ambitoSQL+` AND id=$2 AND deleted_at IS NOT NULL
		 RETURNING `+fileCols, tenant, id, destino, name), tenant)
	if uniqueViolation(err) {
		return domain.File{}, domain.ErrConflict
	}
	return f, err
}

// restoreFolderTx restaura una carpeta y lo que se tiró CON ella dentro de la tx dada.
// Núcleo compartido por RestoreFolder («Mi unidad») y TeamRestoreFolder (unidad de
// equipo): el ámbito lo impone la RLS del llamador. Devuelve pgx.ErrNoRows si la carpeta
// no está en papelera (el llamante lo traduce a ErrNotFound).
//
// Lo tirado con ella lleva su misma fecha (now() es la de la transacción). Lo que ya
// estaba en la papelera se queda: nadie ha pedido recuperarlo, y si entretanto hubo otro
// con su nombre, revivirlo chocaba con el índice y la carpeta no se podía restaurar.
func restoreFolderTx(ctx context.Context, tx pgx.Tx, tenant string, id uuid.UUID) (domain.Folder, error) {
	if err := cambiarArbol(ctx, tx, tenant); err != nil {
		return domain.Folder{}, err
	}
	var suya *uuid.UUID
	var name string
	var tirada time.Time
	if err := tx.QueryRow(ctx,
		`SELECT parent_id, name, deleted_at FROM folders
		 WHERE tenant=$1 AND `+ambitoSQL+` AND id=$2 AND deleted_at IS NOT NULL AND NOT is_root`,
		tenant, id).Scan(&suya, &name, &tirada); err != nil {
		return domain.Folder{}, err
	}
	destino, err := dondeRestaurar(ctx, tx, tenant, suya)
	if err != nil {
		return domain.Folder{}, err
	}
	if name, err = nombreLibre(ctx, tx, tenant, "folders", "parent_id", destino, name); err != nil {
		return domain.Folder{}, err
	}
	f, err := scanFolder(tx.QueryRow(ctx,
		`UPDATE folders SET deleted_at=NULL, parent_id=$3, name=$4, updated_at=now()
		 WHERE tenant=$1 AND `+ambitoSQL+` AND id=$2 RETURNING `+folderCols, tenant, id, destino, name), tenant)
	if uniqueViolation(err) {
		return domain.Folder{}, domain.ErrConflict
	}
	if err != nil {
		return domain.Folder{}, err
	}
	const sub = `WITH RECURSIVE sub AS (
			SELECT id FROM folders WHERE tenant=$1 AND ` + ambitoSQL + ` AND id=$2
			UNION ALL
			SELECT c.id FROM folders c JOIN sub ON c.parent_id = sub.id WHERE c.tenant=$1
		) `
	if _, err := tx.Exec(ctx, sub+`UPDATE folders SET deleted_at=NULL, updated_at=now()
		WHERE tenant=$1 AND `+ambitoSQL+` AND deleted_at=$3 AND id IN (SELECT id FROM sub)`, tenant, id, tirada); err != nil {
		return domain.Folder{}, fmt.Errorf("store: restaurar subcarpetas: %w", err)
	}
	if _, err := tx.Exec(ctx, sub+`UPDATE files SET deleted_at=NULL, updated_at=now()
		WHERE tenant=$1 AND `+ambitoSQL+` AND deleted_at=$3 AND folder_id IN (SELECT id FROM sub)`, tenant, id, tirada); err != nil {
		return domain.Folder{}, fmt.Errorf("store: restaurar ficheros del subárbol: %w", err)
	}
	return f, nil
}
