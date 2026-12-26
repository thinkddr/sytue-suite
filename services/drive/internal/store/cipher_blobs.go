// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
)

func (s *Store) CipherBlob(ctx context.Context, product, id string) (domain.CipherBlob, error) {
	var blob domain.CipherBlob
	if !storage.Product(product) || !storage.BlobID(id) || OwnerFrom(ctx) == "" {
		return blob, domain.ErrNotFound
	}
	t := tenancy.MustFrom(ctx)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id,product,size_bytes,sha256,storage_key,owner_sub FROM cipher_blobs WHERE tenant=$1 AND owner_sub=$2 AND product=$3 AND id=$4 AND deleted_at IS NULL`, t.Slug, OwnerFrom(ctx), product, id).Scan(&blob.ID, &blob.Product, &blob.SizeBytes, &blob.SHA256, &blob.StorageKey, &blob.OwnerSub)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return blob, domain.ErrNotFound
	}
	return blob, err
}

func (s *Store) CreateCipherBlob(ctx context.Context, blob domain.CipherBlob) (domain.CipherBlob, error) {
	if !blob.Valid(blob.Product, blob.ID) || blob.StorageKey == "" || blob.OwnerSub == "" || blob.OwnerSub != OwnerFrom(ctx) {
		return domain.CipherBlob{}, domain.ErrPermission
	}
	t := tenancy.MustFrom(ctx)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO cipher_blobs(tenant,owner_sub,product,id,storage_key,size_bytes,sha256) VALUES($1,$2,$3,$4,$5,$6,$7)`, t.Slug, blob.OwnerSub, blob.Product, blob.ID, blob.StorageKey, blob.SizeBytes, blob.SHA256)
		if err != nil {
			return err
		}
		var reserved int64
		var charged bool
		if err := tx.QueryRow(ctx, `DELETE FROM subidas_pendientes WHERE tenant=$1 AND storage_key=$2 AND caduca_en>now() AND NOT finalizada RETURNING size_bytes,con_cuota`, t.Slug, blob.StorageKey).Scan(&reserved, &charged); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrConflict
			}
			return err
		}
		if reserved != blob.SizeBytes || charged == EsExterno(blob.StorageKey) {
			return domain.ErrPermission
		}
		return reserveQuota(ctx, tx, t.Slug, bytesEnCuota(blob.StorageKey, blob.SizeBytes))
	})
	if uniqueViolation(err) {
		return domain.CipherBlob{}, domain.ErrConflict
	}
	return blob, err
}

func (s *Store) DeleteCipherBlob(ctx context.Context, product, id string) (domain.CipherBlob, error) {
	var blob domain.CipherBlob
	if !storage.Product(product) || !storage.BlobID(id) || OwnerFrom(ctx) == "" {
		return blob, domain.ErrNotFound
	}
	t := tenancy.MustFrom(ctx)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		blobs, _, err := marcarCifradosTx(ctx, tx, t.Slug, OwnerFrom(ctx), product, []string{id})
		if err != nil {
			return err
		}
		if len(blobs) == 0 {
			return domain.ErrNotFound
		}
		blob = blobs[0]
		held, err := subjectUnderHoldTx(ctx, tx, t.Slug, blob.OwnerSub)
		if err != nil {
			return err
		}
		if held {
			return domain.ErrLegalHold
		}
		return nil
	})
	return blob, err
}

// marcarCifradosTx marca para borrar los trozos `ids` de una persona y los devuelve
// con su clave, también los que ya estaban marcados (su baja física se reintenta).
// `nuevos` son los que no lo estaban. Los que no existen no salen. La retención legal
// la mira quien llama, en la misma transacción.
func marcarCifradosTx(ctx context.Context, tx pgx.Tx, tenant, owner, product string, ids []string) (blobs []domain.CipherBlob, nuevos int, err error) {
	// now() es la hora de la transacción: solo la lleva lo que marca esta sentencia.
	rows, err := tx.Query(ctx, `UPDATE cipher_blobs SET deleted_at=COALESCE(deleted_at,now())
		 WHERE tenant=$1 AND owner_sub=$2 AND product=$3 AND id=ANY($4)
		 RETURNING id,product,size_bytes,sha256,storage_key,owner_sub,deleted_at=now()`, tenant, owner, product, ids)
	if err != nil {
		return nil, 0, err
	}
	blobs, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.CipherBlob, error) {
		var (
			b     domain.CipherBlob
			nuevo bool
		)
		err := row.Scan(&b.ID, &b.Product, &b.SizeBytes, &b.SHA256, &b.StorageKey, &b.OwnerSub, &nuevo)
		if nuevo {
			nuevos++
		}
		return b, err
	})
	return blobs, nuevos, err
}

// CompleteCipherBlobDelete releases quota only after the provider confirmed the
// physical delete. The tombstone retains its routing reference across retries.
func (s *Store) CompleteCipherBlobDelete(ctx context.Context, blob domain.CipherBlob) error {
	n, err := s.CompleteCipherBlobsDelete(ctx, blob.Product, []domain.CipherBlob{blob})
	if err == nil && n == 0 {
		return domain.ErrNotFound
	}
	return err
}

// CompleteCipherBlobsDelete es CompleteCipherBlobDelete para varios trozos de un
// producto a la vez, en una transacción. Dice cuántos quitó: el que otro (un reintento
// o el barrido) ya quitó no cuenta, y su cuota no se libera dos veces.
func (s *Store) CompleteCipherBlobsDelete(ctx context.Context, product string, blobs []domain.CipherBlob) (int, error) {
	owner := OwnerFrom(ctx)
	if owner == "" || slices.ContainsFunc(blobs, func(b domain.CipherBlob) bool { return b.OwnerSub != owner || b.Product != product }) {
		return 0, domain.ErrPermission
	}
	t := tenancy.MustFrom(ctx)
	var n int
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		n, err = completarCifradosTx(ctx, tx, t.Slug, owner, product, blobs)
		return err
	})
	return n, err
}

// completarCifradosTx quita las filas de trozos ya borrados del almacén y libera su
// cuota. Exige que sigan marcados y con la misma clave: una fila viva no se toca.
func completarCifradosTx(ctx context.Context, tx pgx.Tx, tenant, owner, product string, blobs []domain.CipherBlob) (int, error) {
	ids, claves := make([]string, len(blobs)), make([]string, len(blobs))
	for i, b := range blobs {
		ids[i], claves[i] = b.ID, b.StorageKey
	}
	rows, err := tx.Query(ctx, `DELETE FROM cipher_blobs c USING unnest($4::text[],$5::text[]) AS x(id,storage_key)
		 WHERE c.tenant=$1 AND c.owner_sub=$2 AND c.product=$3 AND c.id=x.id AND c.storage_key=x.storage_key AND c.deleted_at IS NOT NULL
		 RETURNING c.storage_key,c.size_bytes`, tenant, owner, product, ids, claves)
	if err != nil {
		return 0, err
	}
	var (
		n        int
		liberado int64
		clave    string
		bytes    int64
	)
	if _, err := pgx.ForEachRow(rows, []any{&clave, &bytes}, func() error {
		n++
		liberado += bytesEnCuota(clave, bytes)
		return nil
	}); err != nil || liberado == 0 {
		return n, err
	}
	return n, addUsage(ctx, tx, tenant, -liberado)
}

// CifradoBorrado es un trozo marcado cuya baja física no terminó, con la organización
// en la que está hoy su fila.
type CifradoBorrado struct {
	Organizacion string
	Blob         domain.CipherBlob
	marcado      time.Time
}

// ResultadoDeCifrados es lo que hizo una pasada de BarrerCifradosBorrados.
type ResultadoDeCifrados struct {
	// Borrados: trozos quitados del almacén y de la cuota.
	Borrados int
	// Esperando: los de alguien en retención legal o de una organización a mitad de
	// una fusión. Se vuelven a mirar en la ronda siguiente.
	Esperando int
	// Fallidos: el almacén no los borró. También se reintentan.
	Fallidos int
}

// BarrerCifradosBorrados termina la baja de los trozos marcados antes de `antesDe`:
// los que la petición que los marcó no llegó a borrar del almacén. `borrar` quita el
// objeto de debajo de `organizacion`; que ya no esté no es un error, y si contesta que
// lo alcanza una retención que esta base no conoce —la de Mail—, o que no se sabe, el
// trozo espera como los demás.
//
// No va por la cola de huérfanos (PurgarBlobsCandidatos): esa cola solo borra claves
// que ninguna fila nombra, y aquí la fila marcada es justo lo que guarda la clave y la
// cuota hasta que el objeto se va; tampoco llega al almacén de terceros (ext/). Lo que
// sí es igual es cuándo se espera: con una retención legal activa sobre la persona o su
// organización, y con una fusión en curso.
//
// Cada trozo va en su transacción de mantenimiento, con su fila bloqueada (SKIP
// LOCKED reparte entre réplicas). Recorre todos los marcados de `limite` en `limite`,
// así los que esperan no tapan a los demás; una página entera de fallos corta la ronda:
// el almacén no contesta.
func (s *Store) BarrerCifradosBorrados(ctx context.Context, antesDe time.Time, limite int, borrar func(ctx context.Context, organizacion string, c CifradoBorrado) error) (ResultadoDeCifrados, error) {
	var (
		r     ResultadoDeCifrados
		desde CifradoBorrado
	)
	if limite < 1 {
		return r, errors.New("store: el barrido de trozos necesita un límite positivo")
	}
	for {
		var pagina []CifradoBorrado
		if err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			var err error
			pagina, err = listarCifradosBorrados(ctx, tx, antesDe, desde, limite)
			return err
		}); err != nil {
			return r, err
		}
		fallidos := r.Fallidos
		for _, c := range pagina {
			if ctx.Err() != nil {
				return r, nil //nolint:nilerr // apagado ordenado: lo que falta, en la ronda siguiente
			}
			if err := s.barrerCifrado(ctx, c, borrar, &r); err != nil {
				return r, err
			}
		}
		if len(pagina) < limite || r.Fallidos-fallidos == len(pagina) {
			return r, nil
		}
		desde = pagina[len(pagina)-1]
	}
}

// listarCifradosBorrados lee, sin bloquearlos, los trozos marcados antes de `antesDe`
// de todas las organizaciones, los más antiguos primero, a partir de `desde`.
func listarCifradosBorrados(ctx context.Context, tx pgx.Tx, antesDe time.Time, desde CifradoBorrado, limite int) ([]CifradoBorrado, error) {
	rows, err := tx.Query(ctx, `SELECT tenant,id,product,size_bytes,sha256,storage_key,owner_sub,deleted_at FROM cipher_blobs
		 WHERE deleted_at IS NOT NULL AND deleted_at < $1
		   AND (deleted_at,tenant,owner_sub,product,id) > ($2,$3,$4,$5,$6)
		 ORDER BY deleted_at,tenant,owner_sub,product,id LIMIT $7`,
		antesDe, desde.marcado, desde.Organizacion, desde.Blob.OwnerSub, desde.Blob.Product, desde.Blob.ID, limite)
	if err != nil {
		return nil, fmt.Errorf("store: trozos marcados: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (CifradoBorrado, error) {
		var c CifradoBorrado
		err := row.Scan(&c.Organizacion, &c.Blob.ID, &c.Blob.Product, &c.Blob.SizeBytes, &c.Blob.SHA256, &c.Blob.StorageKey, &c.Blob.OwnerSub, &c.marcado)
		return c, err
	})
}

// barrerCifrado termina la baja de un trozo, o lo deja para otra ronda.
func (s *Store) barrerCifrado(ctx context.Context, c CifradoBorrado, borrar func(ctx context.Context, organizacion string, c CifradoBorrado) error, r *ResultadoDeCifrados) error {
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var sigue bool
		err := tx.QueryRow(ctx, `SELECT true FROM cipher_blobs
			 WHERE tenant=$1 AND owner_sub=$2 AND product=$3 AND id=$4 AND storage_key=$5 AND deleted_at IS NOT NULL
			 FOR UPDATE SKIP LOCKED`, c.Organizacion, c.Blob.OwnerSub, c.Blob.Product, c.Blob.ID, c.Blob.StorageKey).Scan(&sigue)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // ya lo terminó otro, o lo está haciendo
		}
		if err != nil {
			return fmt.Errorf("store: bloquear el trozo marcado: %w", err)
		}
		q := consultaEn(ctx, tx)
		nombres, espera, err := q.sucesores(c.Organizacion)
		if err == nil && !espera {
			espera, err = q.retenidaEn(nombres, c.Blob.OwnerSub)
		}
		if err != nil {
			return fmt.Errorf("store: retención del trozo marcado: %w", err)
		}
		if espera {
			r.Esperando++
			return nil
		}
		// Una fusión mueve la fila y no el objeto, que sigue bajo el nombre con el que
		// se subió. La clave lleva un identificador al azar propio, así que se borra bajo
		// cada nombre que la organización ha tenido sin poder dar con el objeto de otro.
		// Lo del almacén de terceros no lleva nombre: está donde esté conectado hoy.
		donde := []string{c.Organizacion}
		if !EsExterno(c.Blob.StorageKey) {
			var anteriores []string
			if err := tx.QueryRow(ctx, `SELECT drive_nombres_anteriores($1)`, c.Organizacion).Scan(&anteriores); err != nil {
				return fmt.Errorf("store: nombres anteriores: %w", err)
			}
			donde = append(donde, anteriores...)
		}
		for _, org := range donde {
			if err := borrar(ctx, org, c); err != nil {
				if errors.Is(err, domain.ErrLegalHold) || errors.Is(err, domain.ErrRetencionDesconocida) {
					r.Esperando++
					return nil //nolint:nilerr // espera, como con una retención de esta base
				}
				r.Fallidos++
				return nil //nolint:nilerr // la marca se queda: lo intentará la ronda siguiente, y los demás siguen
			}
		}
		n, err := completarCifradosTx(ctx, tx, c.Organizacion, c.Blob.OwnerSub, c.Blob.Product, []domain.CipherBlob{c.Blob})
		r.Borrados += n
		return err
	})
}
