// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
)

// El borrado definitivo en la bóveda (migración 0056). El servidor no puede saber si lo
// que le piden borrar es de un fichero eliminado: todo va cifrado. Lo que sí garantiza
// es que se borra exactamente lo que se decidió viendo ESTA bóveda (identificador y
// versión), o nada.

// PQVaultErase es lo que un cliente pide borrar del todo, con la bóveda que vio.
type PQVaultErase struct {
	VaultID string               `json:"vault_id"`
	Version int64                `json:"version"`
	Commits []PQVaultEraseCommit `json:"commits"`
	Records []string             `json:"records"`
	Blobs   []string             `json:"blobs"`
	Source  []PQVaultEraseSource `json:"source"`
}

// PQVaultEraseCommit es un registro que se publica en la misma transacción: el commit
// que deja un objeto como eliminado.
type PQVaultEraseCommit struct {
	TransactionID string          `json:"transaction_id"`
	Payload       json.RawMessage `json:"payload"`
}

// PQVaultEraseSource es un elemento de la copia que el servidor congeló al pasar el
// Drive a la bóveda: Kind es "file", "version" o "folder", e ID el que tenía.
type PQVaultEraseSource struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// PQVaultErased es lo que hizo el borrado. Records y Blobs cuentan lo que estaba.
type PQVaultErased struct {
	Version int64           `json:"version"`
	Commits []PQVaultRecord `json:"commits"`
	Records int             `json:"records"`
	Blobs   int             `json:"blobs"`
	// SourceRetained son los elementos de Source que siguen en el servidor.
	SourceRetained int `json:"source_retained"`

	// Trozos marcados, con su clave: quien llama los borra del almacén después de
	// confirmar, y lo que falle lo termina BarrerCifradosBorrados.
	Trozos []domain.CipherBlob `json:"-"`
	// Externos son los objetos de la copia congelada que ya no usa nadie y están en el
	// almacén de terceros, adonde no llega el barrido de huérfanos: los borra quien llama.
	Externos []PurgedBlob `json:"-"`
}

// ErasePQVault borra de verdad en la bóveda, en una transacción con su fila bloqueada:
// publica los commits, borra los registros, marca los trozos y suelta lo que quede de
// la copia congelada. O todo o nada.
//
//   - La bóveda tiene que ser la que vio el cliente. Si no la hay o ha cambiado,
//     ErrPQVaultChanged: se decidió borrar con un catálogo que ya no es este. Por eso
//     repetir una petición cuya respuesta se perdió también da ErrPQVaultChanged.
//   - Con una marca de copia activa, de quien sea, ErrPQVaultCopyInProgress.
//   - Con la persona o su organización en retención legal, ErrLegalHold, aunque solo se
//     pidan registros.
//   - Un registro que esté a la vez entre los que se publican y los que se borran es un
//     error de quien llama (ErrInvalidName): quitaría el commit que acaba de escribir.
//   - Lo que ya no está no es un error.
func (s *Store) ErasePQVault(ctx context.Context, product string, req PQVaultErase) (PQVaultErased, error) {
	owner := OwnerFrom(ctx)
	if !storage.Product(product) || owner == "" {
		return PQVaultErased{}, domain.ErrPermission
	}
	t := tenancy.MustFrom(ctx)
	var out PQVaultErased
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		out = PQVaultErased{Commits: []PQVaultRecord{}}
		current, err := readPQVault(ctx, tx, t.Slug, owner, product, "FOR UPDATE")
		switch {
		case err != nil:
			return err
		case current.VaultID == "" || current.VaultID != req.VaultID || current.Version != req.Version:
			return domain.ErrPQVaultChanged
		case current.Copy != nil && current.Copy.Active:
			return domain.ErrPQVaultCopyInProgress
		}
		if held, err := subjectUnderHoldTx(ctx, tx, t.Slug, owner); err != nil {
			return err
		} else if held {
			return domain.ErrLegalHold
		}
		for _, c := range req.Commits {
			rec, _, err := publicarEnPQVault(ctx, tx, t.Slug, owner, product, req.VaultID, c.TransactionID, c.Payload)
			if err != nil {
				return err
			}
			if slices.Contains(req.Records, rec.EventID) {
				return domain.ErrInvalidName
			}
			out.Commits = append(out.Commits, rec)
		}
		tag, err := tx.Exec(ctx, `DELETE FROM pq_vault_records
			 WHERE tenant=$1 AND owner_sub=$2 AND product=$3 AND vault_id=$4 AND event_id=ANY($5)`,
			t.Slug, owner, product, req.VaultID, req.Records)
		if err != nil {
			return err
		}
		out.Records = int(tag.RowsAffected())
		if out.Trozos, out.Blobs, err = marcarCifradosTx(ctx, tx, t.Slug, owner, product, req.Blobs); err != nil {
			return err
		}
		if product == "drive" && len(req.Source) > 0 {
			if err := borrarDeLaFuente(ctx, tx, t.Slug, owner, req.Source, &out); err != nil {
				return fmt.Errorf("store: borrar de la copia congelada: %w", err)
			}
		}
		out.Version, err = subirVersionPQVault(ctx, tx, t.Slug, owner, product)
		return err
	})
	if err != nil {
		return PQVaultErased{}, err
	}
	return out, nil
}

// borrarDeLaFuente quita de la copia que el servidor congeló lo que se elimina en la
// bóveda, y cuenta en `out` lo que se queda. Con el Drive en la bóveda (frozen o
// private): apunta los elementos en drive_fuente_borrada —su captura deja de retener y
// ya no se leen—, borra sus filas, para que soltar la fuente no los traiga de vuelta,
// libera su cuota y encola sus claves, con las de sus miniaturas, en el barrido de
// huérfanos.
//
// Se queda, y se cuenta: lo que la persona comparte (lo usa alguien más), lo que ha
// cambiado en el servidor desde la captura (en la bóveda nadie ha visto eso), lo que no
// está en la captura vigente, una carpeta en la que aún hay algo y una versión cuyo
// fichero sigue. Con la fuente suelta (legacy) no se toca nada: esas filas son otra vez
// el Drive vivo de la persona.
//
// Las filas de la captura no se borran (son inmutables): se quedan el nombre, el tamaño
// y las fechas, y su recuento, que es el que la importación compara con el recibo.
func borrarDeLaFuente(ctx context.Context, tx pgx.Tx, tenant, owner string, pedidos []PQVaultEraseSource, out *PQVaultErased) error {
	kinds, ids := make([]string, len(pedidos)), make([]string, len(pedidos))
	for i, p := range pedidos {
		kinds[i], ids[i] = p.Kind, p.ID
	}
	state, err := privateStateTx(ctx, tx, tenant, owner)
	if err != nil {
		return err
	}
	if state.Mode != "legacy" {
		// Con la fila de estado en exclusiva nadie suelta la fuente ni escribe en lo
		// personal (la valla la pide en compartido) hasta que esto termine.
		vigente, err := pg.LockPrivateStorageState(ctx, tx, "drive_private_storage_states", tenant, owner)
		if err != nil {
			return err
		}
		if vigente.Mode == "frozen" || vigente.Mode == "private" {
			if err := borrarFicherosDeLaFuente(ctx, tx, tenant, owner, vigente.Epoch, idsDe(pedidos, "file"), out); err != nil {
				return err
			}
			if err := borrarCarpetasDeLaFuente(ctx, tx, tenant, owner, vigente.Epoch, idsDe(pedidos, "folder")); err != nil {
				return err
			}
		}
	}
	return tx.QueryRow(ctx, `
		SELECT count(*) FROM (SELECT DISTINCT * FROM unnest($3::text[],$4::text[])) p(kind,id)
		 WHERE NOT EXISTS (SELECT 1 FROM drive_fuente_borrada x WHERE x.organizacion=$1 AND x.persona=$2 AND x.kind=p.kind AND x.id=p.id)
		   AND (EXISTS (SELECT 1 FROM drive_private_storage_snapshot sn WHERE sn.tenant=$1 AND sn.owner_sub=$2 AND sn.kind=p.kind AND sn.id=p.id)
		     OR EXISTS (SELECT 1 FROM files f WHERE p.kind='file' AND f.tenant=$1 AND f.owner_sub=$2 AND f.id=p.id::uuid)
		     OR EXISTS (SELECT 1 FROM file_versions v JOIN files f ON f.tenant=v.tenant AND f.id=v.file_id
		                 WHERE p.kind='version' AND v.tenant=$1 AND f.owner_sub=$2 AND v.id=p.id::uuid)
		     OR EXISTS (SELECT 1 FROM folders d WHERE p.kind='folder' AND d.tenant=$1 AND d.owner_sub=$2 AND d.id=p.id::uuid))`,
		tenant, owner, kinds, ids).Scan(&out.SourceRetained)
}

func idsDe(pedidos []PQVaultEraseSource, kind string) []string {
	ids := []string{}
	for _, p := range pedidos {
		if p.Kind == kind {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// borrarFicherosDeLaFuente borra los ficheros `ids` de la captura vigente con todas sus
// versiones. Solo los que siguen en el servidor como se capturaron (o que ya no están)
// y no están compartidos.
func borrarFicherosDeLaFuente(ctx context.Context, tx pgx.Tx, tenant, owner, epoch string, ids []string, out *PQVaultErased) error {
	if len(ids) == 0 {
		return nil
	}
	// Con toda la organización a la vista: una fila que el ámbito de la persona no enseña
	// (ya no es suya, o está en un espacio de equipo) no es una fila que falte.
	var borrables []string
	err := conTodaLaOrganizacion(ctx, tx, func() error {
		var e error
		borrables, e = textos(ctx, tx, `
			WITH compartidos AS MATERIALIZED (SELECT c.id FROM drive_private_compartidos($1,$2) c WHERE c.kind='file')
			SELECT sn.id FROM drive_private_storage_snapshot sn
			 CROSS JOIN LATERAL (SELECT convert_from(sn.payload,'UTF8')::jsonb AS p OFFSET 0) j
			  LEFT JOIN files f ON f.tenant=$1 AND f.id=sn.id::uuid
			 WHERE sn.tenant=$1 AND sn.owner_sub=$2 AND sn.epoch=$3::uuid AND sn.kind='file' AND sn.id=ANY($4)
			   AND (f.id IS NULL OR (f.owner_sub=$2 AND f.team_drive_id IS NULL AND f.channel_id IS NULL
			        AND f.checksum IS NOT DISTINCT FROM j.p->>'checksum'
			        AND f.size_bytes IS NOT DISTINCT FROM (j.p->>'size_bytes')::bigint
			        AND f.version IS NOT DISTINCT FROM (j.p->>'version')::integer
			        AND NOT EXISTS (SELECT 1 FROM compartidos c WHERE c.id=f.id)))`, tenant, owner, epoch, ids)
		return e
	})
	if err != nil || len(borrables) == 0 {
		return err
	}
	// Las versiones de esos ficheros según la captura; las demás filas de file_versions
	// se van con su fichero.
	versiones, err := textos(ctx, tx, `
		SELECT sn.id FROM drive_private_storage_snapshot sn
		 WHERE sn.tenant=$1 AND sn.owner_sub=$2 AND sn.epoch=$3::uuid AND sn.kind='version'
		   AND convert_from(sn.payload,'UTF8')::jsonb->>'file_id' = ANY($4)`, tenant, owner, epoch, borrables)
	if err != nil {
		return err
	}
	if err := apuntarFuenteBorrada(ctx, tx, tenant, owner, "file", borrables); err != nil {
		return err
	}
	if err := apuntarFuenteBorrada(ctx, tx, tenant, owner, "version", versiones); err != nil {
		return err
	}
	// Las claves, antes de borrar las filas que las nombran: las de esas filas y las de
	// sus capturas, también las soltadas (el apunte vale para todas).
	claves, err := textos(ctx, tx, `
		SELECT f.storage_key FROM files f WHERE f.tenant=$1 AND f.owner_sub=$2 AND f.id=ANY($3::text[]::uuid[])
		 UNION SELECT v.storage_key FROM file_versions v WHERE v.tenant=$1 AND v.file_id=ANY($3::text[]::uuid[])
		 UNION SELECT b.storage_key FROM drive_private_storage_source_blobs b WHERE b.tenant=$1 AND b.owner_sub=$2
		   AND ((b.kind='file' AND b.id=ANY($3::text[])) OR (b.kind='version' AND b.id=ANY($4::text[])))`, tenant, owner, borrables, versiones)
	if err != nil {
		return err
	}
	miniaturas, err := miniaturasDeLaFuente(ctx, tx, tenant, owner, borrables)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `DELETE FROM files WHERE tenant=$1 AND owner_sub=$2 AND team_drive_id IS NULL AND channel_id IS NULL AND id=ANY($3::text[]::uuid[])
		 RETURNING storage_key,size_bytes`, tenant, owner, borrables)
	if err != nil {
		return err
	}
	var (
		clave           string
		bytes, liberado int64
	)
	if _, err := pgx.ForEachRow(rows, []any{&clave, &bytes}, func() error {
		liberado += bytesEnCuota(clave, bytes)
		return nil
	}); err != nil {
		return err
	}
	if liberado > 0 {
		if err := addUsage(ctx, tx, tenant, -liberado); err != nil {
			return err
		}
	}
	return soltarClavesDeLaFuente(ctx, tx, tenant, owner, append(claves, miniaturas...), out)
}

// miniaturasDeLaFuente son las claves de las miniaturas que el servidor pudo guardar de
// esas imágenes y de sus versiones: son una copia reducida y sin cifrar de lo que se
// elimina. Puede que no exista ninguna; borrar una que no está no es un error.
func miniaturasDeLaFuente(ctx context.Context, tx pgx.Tx, tenant, owner string, ids []string) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT f.id, f.checksum, f.version FROM files f
		 WHERE f.tenant=$1 AND f.owner_sub=$2 AND f.id=ANY($3::text[]::uuid[]) AND f.content_type LIKE 'image/%'
		 UNION SELECT v.file_id, v.checksum, v.version FROM file_versions v
		 WHERE v.tenant=$1 AND v.file_id=ANY($3::text[]::uuid[]) AND v.content_type LIKE 'image/%'`, tenant, owner, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var f domain.File
		err := row.Scan(&f.ID, &f.Checksum, &f.Version)
		return f.ClaveDeMiniatura(), err
	})
}

// borrarCarpetasDeLaFuente borra las carpetas `ids` de la captura vigente en las que ya
// no queda nada, de dentro afuera (borrar una con algo dentro lo arrastraría), y apunta
// también las que ya no estaban. Lo de dentro se mira con toda la organización a la
// vista: en la carpeta de una persona puede haber algo que su ámbito no enseña.
func borrarCarpetasDeLaFuente(ctx context.Context, tx pgx.Tx, tenant, owner, epoch string, ids []string) error {
	for len(ids) > 0 {
		var vacias []string
		if err := conTodaLaOrganizacion(ctx, tx, func() error {
			var e error
			vacias, e = textos(ctx, tx, `
				WITH compartidos AS MATERIALIZED (SELECT c.id FROM drive_private_compartidos($1,$2) c WHERE c.kind='folder')
				SELECT sn.id FROM drive_private_storage_snapshot sn
				  LEFT JOIN folders d ON d.tenant=$1 AND d.id=sn.id::uuid
				 WHERE sn.tenant=$1 AND sn.owner_sub=$2 AND sn.epoch=$3::uuid AND sn.kind='folder' AND sn.id=ANY($4)
				   AND NOT EXISTS (SELECT 1 FROM drive_fuente_borrada x WHERE x.organizacion=$1 AND x.persona=$2 AND x.kind='folder' AND x.id=sn.id)
				   AND (d.id IS NULL OR (d.owner_sub=$2 AND d.team_drive_id IS NULL AND d.channel_id IS NULL AND NOT d.is_root
				        AND NOT EXISTS (SELECT 1 FROM compartidos c WHERE c.id=d.id)
				        AND NOT EXISTS (SELECT 1 FROM folders h WHERE h.tenant=$1 AND h.parent_id=d.id)
				        AND NOT EXISTS (SELECT 1 FROM files f WHERE f.tenant=$1 AND f.folder_id=d.id)))`, tenant, owner, epoch, ids)
			return e
		}); err != nil || len(vacias) == 0 {
			return err
		}
		if err := apuntarFuenteBorrada(ctx, tx, tenant, owner, "folder", vacias); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM folders WHERE tenant=$1 AND owner_sub=$2 AND team_drive_id IS NULL AND channel_id IS NULL AND NOT is_root AND id=ANY($3::text[]::uuid[])`, tenant, owner, vacias); err != nil {
			return err
		}
	}
	return nil
}

// apuntarFuenteBorrada apunta elementos de la captura vigente como eliminados. Va antes
// de tocar sus filas: es lo que deja pasar la valla (drive_private_storage_item_guard).
func apuntarFuenteBorrada(ctx context.Context, tx pgx.Tx, tenant, owner, kind string, ids []string) error {
	_, err := tx.Exec(ctx, `INSERT INTO drive_fuente_borrada (organizacion, persona, kind, id)
		 SELECT $1::text, $2::text, $3::text, x FROM unnest($4::text[]) x ON CONFLICT DO NOTHING`, tenant, owner, kind, ids)
	return err
}

// soltarClavesDeLaFuente encola, con la persona, las claves que ya no usa nadie: el
// barrido de huérfanos vuelve a mirar el uso en todas las organizaciones, la retención
// y dónde está el objeto antes de borrarlo. A las del almacén de terceros no sabe
// llegar, y vuelven en `out` para que las borre quien llama, como al purgar la papelera.
func soltarClavesDeLaFuente(ctx context.Context, tx pgx.Tx, tenant, owner string, claves []string, out *PQVaultErased) error {
	huerfanas, err := huerfanasTrasPurgar(ctx, tx, tenant, claves)
	if err != nil {
		return err
	}
	encolar := []string{}
	for _, clave := range slices.Sorted(maps.Keys(huerfanas)) {
		if EsExterno(clave) {
			out.Externos = append(out.Externos, PurgedBlob{Tenant: tenant, StorageKey: clave, Orphaned: true})
		} else if clave != "" {
			encolar = append(encolar, clave)
		}
	}
	if len(encolar) == 0 {
		return nil
	}
	return conTodaLaOrganizacion(ctx, tx, func() error {
		// En compartido, como todo el que suelta claves (0052).
		if _, err := tx.Exec(ctx, `SELECT drive_blobs_candidatos_al_soltar()`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO blobs_candidatos_personas (storage_key, organizacion, persona)
			 SELECT x, $1::text, $2::text FROM unnest($3::text[]) x ON CONFLICT DO NOTHING`, tenant, owner, encolar); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO blobs_candidatos (storage_key, organizacion)
			 SELECT x, CASE WHEN x LIKE 'shared/%' THEN NULL ELSE $1::text END FROM unnest($2::text[]) x ON CONFLICT DO NOTHING`, tenant, encolar)
		return err
	})
}

func textos(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]string, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
