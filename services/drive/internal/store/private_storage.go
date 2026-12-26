// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
)

type (
	PrivateStorageState = storage.LegacyMigrationState
	PrivateSourceRow    = storage.LegacySourceRow
	PrivateSourceCursor = storage.LegacySourceCursor
	PrivateSourcePage   = storage.LegacySourcePage
)

// PrivateSourceBlob is internal routing. StorageKey never appears in export JSON.
type PrivateSourceBlob struct {
	StorageKey string
	SizeBytes  int64
	Checksum   string
}

func PrivateStorageError(err error) error {
	if failure, ok := errors.AsType[*pgconn.PgError](err); ok && failure.Code == "PST01" {
		return domain.ErrPrivateStorageFrozen
	}
	return err
}

func privateOwner(ctx context.Context) (string, error) {
	tenant, err := tenancy.From(ctx)
	owner := OwnerFrom(ctx)
	if err != nil || !(storage.Scope{Tenant: tenant.Slug, Subject: owner, Product: "drive"}).Valid() {
		return "", domain.ErrPermission
	}
	return owner, nil
}

func privateStateTx(ctx context.Context, tx pgx.Tx, tenant, owner string) (PrivateStorageState, error) {
	value, err := pg.ReadPrivateStorageState(ctx, tx, "drive_private_storage_states", tenant, owner)
	return PrivateStorageState{Scope: storage.Scope{Tenant: tenant, Subject: owner, Product: "drive"}, Mode: value.Mode, Epoch: value.Epoch, StartedAt: value.StartedAt, Rows: value.Rows, Blobs: value.Blobs}, err
}

func (s *Store) PrivateStorageState(ctx context.Context) (PrivateStorageState, error) {
	owner, err := privateOwner(ctx)
	if err != nil {
		return PrivateStorageState{}, err
	}
	var state PrivateStorageState
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		var e error
		state, e = privateStateTx(ctx, tx, tenancy.MustFrom(ctx).Slug, owner)
		return e
	})
	return state, err
}

// BeginPrivateStorageMigration waits for existing legacy writer transactions,
// blocks new ones, and captures the entire personal metadata source atomically.
// Retrying the same epoch returns that immutable snapshot. It removes nothing.
func (s *Store) BeginPrivateStorageMigration(ctx context.Context, epoch uuid.UUID) (PrivateStorageState, error) {
	owner, err := privateOwner(ctx)
	if err != nil {
		return PrivateStorageState{}, err
	}
	if epoch == uuid.Nil {
		return PrivateStorageState{}, domain.ErrPrivateStorageEpoch
	}
	tenant := tenancy.MustFrom(ctx).Slug
	var state PrivateStorageState
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if err := pg.EnsurePrivateStorageState(ctx, tx, "drive_private_storage_states", tenant, owner, nil); err != nil {
			return err
		}
		locked, err := pg.LockPrivateStorageState(ctx, tx, "drive_private_storage_states", tenant, owner)
		if err != nil {
			return err
		}
		mode, previous := locked.Mode, locked.Epoch
		if mode != "legacy" {
			if previous != epoch.String() || mode != "frozen" {
				return domain.ErrPrivateStorageEpoch
			}
		} else if err := capturePrivateSourceTx(ctx, tx, tenant, owner, epoch, s.sinCompartido); err != nil {
			return err
		}
		var e error
		state, e = privateStateTx(ctx, tx, tenant, owner)
		return e
	})
	return state, err
}

// CapturarSinCompartido enciende la fase 2 de D7 (ADR 0091): desde entonces, la
// captura de quien empieza la bóveda deja fuera lo compartido. Se llama una vez al
// arrancar, antes de servir; apagado (lo de siempre), se captura todo lo personal.
//
// Va con un interruptor y no siempre porque lo que no se captura no está en la
// bóveda: solo sigue en el servidor, y quien lo comparte lo ve en «Lo que sigue en el
// servidor» (GET /api/v1/private-storage/server-items). Si una app no tiene esa
// vista, lo que la persona comparte desaparece de su Drive sin explicación. Se
// enciende cuando la tengan todas las que se usan (docs/operations.md).
func (s *Store) CapturarSinCompartido(on bool) { s.sinCompartido = on }

// FueraDeLaCaptura dice si la puerta HTTP debe dejar llegar a la base una escritura
// de quien llama sobre su fichero o carpeta `id` (kind "file" o "folder") aunque su
// Drive esté en la bóveda: solo si el elemento es suyo y personal (no la raíz), su
// estado está congelado o privado, la época vigente se capturó sin lo compartido
// (0054) y el elemento no está en esa captura. Es lo mismo que mira la valla de la
// base, que es quien decide: esto solo evita el 409 de la puerta en lo que la base
// ya deja pasar, para que la dueña pueda renombrar, tirar, restaurar y purgar lo
// que solo vive en el servidor. Cualquier otra cosa, o una duda, es false: la
// puerta sigue cerrada.
func (s *Store) FueraDeLaCaptura(ctx context.Context, kind string, id uuid.UUID) (bool, error) {
	if (kind != "file" && kind != "folder") || id == uuid.Nil {
		return false, nil
	}
	owner, err := privateOwner(ctx)
	if err != nil {
		return false, err
	}
	tenant := tenancy.MustFrom(ctx).Slug
	var fuera bool
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1 FROM drive_private_storage_states s
			    JOIN drive_capturas_sin_compartido m
			      ON m.organizacion = s.tenant AND m.persona = s.owner_sub AND m.epoch = s.epoch
			   WHERE s.tenant = $1 AND s.owner_sub = $2 AND s.mode IN ('frozen', 'private')
			     AND (EXISTS (SELECT 1 FROM files f
			                   WHERE $3 = 'file' AND f.tenant = $1 AND f.id = $4::uuid AND f.owner_sub = $2
			                     AND f.team_drive_id IS NULL AND f.channel_id IS NULL)
			       OR EXISTS (SELECT 1 FROM folders d
			                   WHERE $3 = 'folder' AND d.tenant = $1 AND d.id = $4::uuid AND d.owner_sub = $2
			                     AND d.team_drive_id IS NULL AND d.channel_id IS NULL AND NOT d.is_root))
			     AND NOT EXISTS (SELECT 1 FROM drive_private_storage_snapshot sn
			                      WHERE sn.tenant = $1 AND sn.owner_sub = $2 AND sn.epoch = s.epoch
			                        AND sn.kind = $3 AND sn.id = $4::uuid::text))`,
			tenant, owner, kind, id).Scan(&fuera)
	})
	return fuera, err
}

// capturePrivateSourceTx congela la fuente de Drive de una persona en `legacy`: la
// pasa a building, captura metadatos y rutas de blobs con la época y la deja frozen.
//
// Con sinCompartido (D7, fase 2) no captura lo compartido: lo que la persona
// comparte —un fichero o una carpeta con un share vivo y todo lo que cuelga de ella,
// drive_private_compartidos (0047), la misma definición que la valla— ni lo que le
// comparten —sus peticiones de edición sobre lo ajeno y sus favoritos de lo que no se
// captura—. Lo uno sigue vivo para quien colabora (la valla lo deja pasar) y lo otro
// es de otra persona: congelarlo como suyo en la bóveda daría una copia que ya no
// corresponde a nada. Nada de eso se borra ni se toca: sigue en el servidor, como
// estaba. Lo que queda dentro está cerrado hacia arriba (la carpeta de algo no
// compartido tampoco lo está), así que la importación no encuentra huérfanos.
func capturePrivateSourceTx(ctx context.Context, tx pgx.Tx, tenant, owner string, epoch uuid.UUID, sinCompartido bool) error {
	// Una época ya soltada no se vuelve a usar (pg.PrivateStorageEpochReleased):
	// antes la rechazaba de rebote la clave primaria de sus capturas, con un
	// 23505 crudo, y la fusión ya las borra.
	released, err := pg.PrivateStorageEpochReleased(ctx, tx, "drive_private_storage_states", tenant, owner, epoch)
	if err != nil {
		return err
	}
	if released {
		return domain.ErrPrivateStorageEpoch
	}
	// New accounts may not have opened legacy Drive. Capture its normal
	// personal root in this same transaction, before closing legacy writes.
	if _, err := ensureRootTx(ctx, tx, tenant); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE drive_private_storage_states SET mode='building',epoch=$3,started_at=clock_timestamp() WHERE tenant=$1 AND owner_sub=$2`, tenant, owner, epoch); err != nil {
		return err
	}
	// El apunte de que esta época se captura sin lo compartido (0054), en la misma
	// transacción que sus filas: la valla deja tocar a su dueña lo que se quedó fuera.
	// Sin él, la época cuenta como de la fase 1 y todo lo no compartido se valla.
	if sinCompartido {
		if _, err := tx.Exec(ctx, `INSERT INTO drive_capturas_sin_compartido (organizacion, persona, epoch) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, owner, epoch); err != nil {
			return fmt.Errorf("drive: apuntar la captura sin lo compartido: %w", err)
		}
	}
	metadata, err := tx.Exec(ctx, privateSourceCaptureSQL, tenant, owner, epoch, sinCompartido)
	if err != nil {
		return fmt.Errorf("drive: capture private source: %w", err)
	}
	blobs, err := tx.Exec(ctx, privateBlobCaptureSQL, tenant, owner, epoch, sinCompartido)
	if err != nil {
		return fmt.Errorf("drive: capture private source routing: %w", err)
	}
	_, err = tx.Exec(ctx, `UPDATE drive_private_storage_states SET mode='frozen',source_rows=$4,source_blobs=$5 WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3 AND mode='building'`, tenant, owner, epoch, metadata.RowsAffected(), blobs.RowsAffected())
	return err
}

func privateEpochTx(ctx context.Context, tx pgx.Tx, tenant, owner string, epoch uuid.UUID) error {
	var exists bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM drive_private_storage_states WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3 AND mode='frozen')`, tenant, owner, epoch).Scan(&exists)
	if err != nil {
		return err
	}
	if epoch == uuid.Nil || !exists {
		return domain.ErrPrivateStorageEpoch
	}
	return nil
}

func privateSourceKind(kind string) bool {
	switch kind {
	case "folder", "file", "version", "share", "favorite", "request", "provenance":
		return true
	default:
		return false
	}
}

func (s *Store) PrivateStorageSourcePage(ctx context.Context, epoch uuid.UUID, after PrivateSourceCursor, limit int) (PrivateSourcePage, error) {
	owner, err := privateOwner(ctx)
	if err != nil {
		return PrivateSourcePage{}, err
	}
	if limit < 1 || limit > storage.MaxLegacySourceRows || (after.Kind != "" && !privateSourceKind(after.Kind)) || (after.Kind == "") != (after.ID == "") || len(after.ID) > 2048 {
		return PrivateSourcePage{}, domain.ErrPrivateStorageEpoch
	}
	tenant := tenancy.MustFrom(ctx).Slug
	result := PrivateSourcePage{Scope: storage.Scope{Tenant: tenant, Subject: owner, Product: "drive"}, Epoch: epoch.String(), Rows: []PrivateSourceRow{}}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if err := privateEpochTx(ctx, tx, tenant, owner, epoch); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT kind,id,payload FROM drive_private_storage_snapshot
            WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3 AND (kind,id)>($4,$5)
            ORDER BY kind,id LIMIT $6`, tenant, owner, epoch, after.Kind, after.ID, limit+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var row PrivateSourceRow
			if err := rows.Scan(&row.Kind, &row.ID, &row.Payload); err != nil {
				return err
			}
			result.Rows = append(result.Rows, row)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(result.Rows) > limit {
			result.Rows = result.Rows[:limit]
			last := result.Rows[limit-1]
			result.Next = &PrivateSourceCursor{Kind: last.Kind, ID: last.ID}
		}
		return nil
	})
	return result, err
}

func (s *Store) PrivateStorageSourceBlob(ctx context.Context, epoch uuid.UUID, kind, id string) (PrivateSourceBlob, error) {
	owner, err := privateOwner(ctx)
	if err != nil {
		return PrivateSourceBlob{}, err
	}
	if (kind != "file" && kind != "version") || len(id) > 128 {
		return PrivateSourceBlob{}, domain.ErrNotFound
	}
	tenant := tenancy.MustFrom(ctx).Slug
	var blob PrivateSourceBlob
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if err := privateEpochTx(ctx, tx, tenant, owner, epoch); err != nil {
			return err
		}
		// Lo que la persona eliminó del todo en la bóveda (0056) ya no se lee, aunque el
		// barrido aún no se haya llevado el objeto.
		return tx.QueryRow(ctx, `SELECT storage_key,size_bytes,checksum FROM drive_private_storage_source_blobs WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3 AND kind=$4 AND id=$5
			 AND NOT EXISTS (SELECT 1 FROM drive_fuente_borrada x WHERE x.organizacion=$1 AND x.persona=$2 AND x.kind=$4 AND x.id=$5)`, tenant, owner, epoch, kind, id).Scan(&blob.StorageKey, &blob.SizeBytes, &blob.Checksum)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return PrivateSourceBlob{}, domain.ErrNotFound
	}
	return blob, err
}

// privateSourceCaptureSQL captura la fuente: $1 organización, $2 persona, $3 época y
// $4 si deja fuera lo compartido (capturePrivateSourceTx). Apagado, `compartidos`
// va vacía sin llamar a la función (el filtro solo de parámetros es de una vez) y
// la captura es exactamente la de antes.
const privateSourceCaptureSQL = `WITH compartidos AS MATERIALIZED (
 SELECT c.kind,c.id FROM drive_private_compartidos($1,$2) c WHERE $4::boolean
),own_files AS MATERIALIZED (
 SELECT * FROM files f WHERE f.tenant=$1 AND f.owner_sub=$2 AND f.team_drive_id IS NULL AND f.channel_id IS NULL
  AND NOT EXISTS(SELECT 1 FROM compartidos c WHERE c.kind='file' AND c.id=f.id)
),own_folders AS MATERIALIZED (
 SELECT * FROM folders d WHERE d.tenant=$1 AND d.owner_sub=$2 AND d.team_drive_id IS NULL AND d.channel_id IS NULL
  AND NOT EXISTS(SELECT 1 FROM compartidos c WHERE c.kind='folder' AND c.id=d.id)
),source_rows AS (
 SELECT 'file' AS kind,f.id::text AS id,to_jsonb(f)-'tenant'-'storage_key' AS payload FROM own_files f
 UNION ALL SELECT 'folder',f.id::text,to_jsonb(f)-'tenant' FROM own_folders f
 UNION ALL SELECT 'version',v.id::text,to_jsonb(v)-'tenant'-'storage_key' FROM file_versions v JOIN own_files f ON f.tenant=v.tenant AND f.id=v.file_id
 UNION ALL SELECT 'share',s.id::text,to_jsonb(s)-'tenant' FROM shares s WHERE s.tenant=$1 AND (s.file_id IN(SELECT id FROM own_files) OR s.folder_id IN(SELECT id FROM own_folders))
 UNION ALL SELECT 'favorite',v.id::text,to_jsonb(v)-'tenant' FROM favorites v WHERE v.tenant=$1 AND v.subject=$2
  AND (NOT $4::boolean OR v.file_id IN(SELECT id FROM own_files) OR v.folder_id IN(SELECT id FROM own_folders))
 UNION ALL SELECT 'request',p.recurso::text||':'||encode(convert_to(p.sujeto,'UTF8'),'hex'),to_jsonb(p)-'tenant' FROM drive_peticiones_edicion p WHERE p.tenant=$1 AND ((p.sujeto=$2 AND NOT $4::boolean) OR p.recurso IN(SELECT id FROM own_files) OR p.recurso IN(SELECT id FROM own_folders))
 UNION ALL SELECT 'provenance',p.file_id::text||':'||p.version::text,to_jsonb(p)-'tenant' FROM drive_file_provenance p JOIN own_files f ON f.tenant=p.tenant AND f.id=p.file_id
)
INSERT INTO drive_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
 SELECT $1,$2,$3,kind,id,convert_to(payload::text,'UTF8') FROM source_rows`

// privateBlobCaptureSQL captura las rutas de los blobs. Con $4 (sin lo compartido),
// solo las de lo que la sentencia anterior capturó en esta época: la captura es la
// única definición de qué entra, y cada fila de aquí necesita la suya (la FK hacia
// drive_private_storage_snapshot), así que el inventario de ficheros cuadra con el de
// filas por construcción. Apagado, la de antes.
const privateBlobCaptureSQL = `INSERT INTO drive_private_storage_source_blobs(tenant,owner_sub,epoch,kind,id,storage_key,size_bytes,checksum)
 SELECT $1::text,$2::text,$3::uuid,'file',f.id::text,f.storage_key,f.size_bytes,f.checksum FROM files f WHERE f.tenant=$1 AND f.owner_sub=$2 AND f.team_drive_id IS NULL AND f.channel_id IS NULL
  AND (NOT $4::boolean OR EXISTS(SELECT 1 FROM drive_private_storage_snapshot sn WHERE sn.tenant=$1 AND sn.owner_sub=$2 AND sn.epoch=$3 AND sn.kind='file' AND sn.id=f.id::text))
 UNION ALL SELECT $1::text,$2::text,$3::uuid,'version',v.id::text,v.storage_key,v.size_bytes,v.checksum FROM file_versions v JOIN files f ON f.tenant=v.tenant AND f.id=v.file_id WHERE f.tenant=$1 AND f.owner_sub=$2 AND f.team_drive_id IS NULL AND f.channel_id IS NULL
  AND (NOT $4::boolean OR EXISTS(SELECT 1 FROM drive_private_storage_snapshot sn WHERE sn.tenant=$1 AND sn.owner_sub=$2 AND sn.epoch=$3 AND sn.kind='version' AND sn.id=v.id::text))`
