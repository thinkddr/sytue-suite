// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
)

// Contabilidad de los blobs COMPARTIDOS (migración 0017). Las tres operaciones
// van sin tenant: `blob_refs` no tiene columna de organización. Desde el
// 2026-10-16 el `hash` de las filas nuevas es `<organización>/<sha256>` y su
// clave lleva la organización (blobs.Clave): solo se comparte dentro de ella.
// Las de antes, con el hash a secas, pueden estar referenciadas desde varias.

// ReservarBlobCompartido anota que un mensaje con ese hash va a existir bajo
// `key`. Devuelve si ya había fila (otro buzón de la organización ya lo trajo)
// y si su objeto está subido entero. Quien la crea es quien sube.
func (s *Store) ReservarBlobCompartido(ctx context.Context, hash, key string, size int64) (exists, ready bool, err error) {
	err = s.pool.InTx(ctx, func(tx pgx.Tx) error { exists, ready, err = reserveSharedBlobTx(ctx, tx, hash, key, size); return err })
	return exists, ready, err
}

func reserveSharedBlobTx(ctx context.Context, tx pgx.Tx, hash, key string, size int64) (bool, bool, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO blob_refs(hash,key,size_bytes) VALUES($1,$2,$3) ON CONFLICT(hash) DO NOTHING`, hash, key, size)
	if err != nil {
		return false, false, fmt.Errorf("store: reservar blob: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return false, false, nil
	}
	var ready bool
	err = tx.QueryRow(ctx, `SELECT listo FROM blob_refs WHERE hash=$1`, hash).Scan(&ready)
	return true, ready, err
}

// MarcarBlobListo confirms the complete uploaded object in its caller transaction.
func (s *Store) MarcarBlobListo(ctx context.Context, hash string) error {
	return s.pool.InTx(ctx, func(tx pgx.Tx) error { return markSharedBlobReadyTx(ctx, tx, hash) })
}

func markSharedBlobReadyTx(ctx context.Context, tx pgx.Tx, hash string) error {
	_, err := tx.Exec(ctx, `UPDATE blob_refs SET listo=true WHERE hash=$1`, hash)
	return err
}

// LiberarBlobCompartido preserves blobs already referenced by another mailbox.
func (s *Store) LiberarBlobCompartido(ctx context.Context, hash string) error {
	return s.pool.InTx(ctx, func(tx pgx.Tx) error { return releaseSharedBlobTx(ctx, tx, hash) })
}

func releaseSharedBlobTx(ctx context.Context, tx pgx.Tx, hash string) error {
	_, err := tx.Exec(ctx, `DELETE FROM blob_refs WHERE hash=$1 AND refs=0 AND NOT listo`, hash)
	return err
}

// BlobCompartido dice si una clave de mensaje vive en el espacio compartido.
func BlobCompartido(key string) bool {
	return strings.HasPrefix(key, objectstore.PrefijoCompartido)
}

// sumarReferencia cuenta una fila más apuntando al blob compartido. Va en la
// MISMA transacción que el insert del mensaje: si el insert no entra, tampoco
// la referencia.
func sumarReferencia(ctx context.Context, tx pgx.Tx, key string) error {
	if !BlobCompartido(key) {
		return nil
	}
	tag, err := tx.Exec(ctx, `UPDATE blob_refs SET refs = refs + 1 WHERE key = $1`, key)
	if err != nil {
		return fmt.Errorf("store: sumar referencia: %w", err)
	}
	if tag.RowsAffected() == 0 {
		// Una fila de mensaje que apunta a un blob sin contabilidad sería un
		// objeto que nadie borra nunca: mejor no insertar el mensaje.
		return fmt.Errorf("store: blob compartido %q sin reserva", key)
	}
	return nil
}

// sumarReferenciaDeCopia cuenta la referencia de una copia (IMAP COPY) a un .eml
// compartido, en la misma transacción que la inserta. Sin ella, cada copia dejaba
// el contador una unidad por debajo de los mensajes que lo usan, y purgar el
// original con su copia podía dejarlo en cero con el mensaje de otra persona
// apuntando aún al objeto.
//
// A diferencia de sumarReferencia, si no hay fila en blob_refs la copia entra
// igual: el original ya apunta a ese objeto sin contabilidad, la copia no lo
// empeora, y sin fila nadie lo borra por contador (en la duda, se queda). Negarse
// rompería IMAP COPY de ese mensaje.
func sumarReferenciaDeCopia(ctx context.Context, tx pgx.Tx, key string) error {
	if !BlobCompartido(key) {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE blob_refs SET refs = refs + 1 WHERE key = $1`, key); err != nil {
		return fmt.Errorf("store: sumar referencia de la copia: %w", err)
	}
	return nil
}

// claveASoltar es una clave de los mensajes purgados y cuántos de ellos la usaban.
type claveASoltar struct {
	clave string
	veces int
}

// clavesASoltar agrupa las claves de los mensajes purgados: cada clave una sola
// vez, con cuántos mensajes la usaban, y en orden. Un .eml compartido cuenta una
// referencia por mensaje (como resta la purga del tenant, 0041): dos copias del
// mismo boletín purgadas juntas son dos. Las copias IMAP de antes del 2026-12-14 no
// sumaron la suya (sumarReferenciaDeCopia), así que restar una por mensaje puede
// llevar a cero un .eml que otro mensaje usa: por eso un cero no se borra aquí
// (soltarCompartida). Y el orden es el de los cerrojos de blob_refs que toma
// también el disparador de la captura (0048): siempre el mismo, sin interbloqueos.
func clavesASoltar(claves []string) []claveASoltar {
	veces := map[string]int{}
	for _, k := range claves {
		if k != "" {
			veces[k]++
		}
	}
	out := make([]claveASoltar, 0, len(veces))
	for k, n := range veces {
		out = append(out, claveASoltar{clave: k, veces: n})
	}
	slices.SortFunc(out, func(a, b claveASoltar) int { return strings.Compare(a.clave, b.clave) })
	return out
}

// soltarBlobs resta las referencias de los .eml compartidos de mensajes ya
// borrados y dice cuáles de sus claves PROPIAS del tenant (anteriores a la
// deduplicación) se pueden borrar de S3: las que ninguna otra fila de la
// organización —una copia entre buzones comparte clave— referencia.
//
// Las compartidas nunca se devuelven: la que se queda en cero va a la cola del
// trabajador de Mail (soltarCompartida), que cuenta los mensajes de todas las
// organizaciones antes de borrarla. Quien purga solo ve los de la suya.
//
// Lo que retiene la captura del almacenamiento privado de alguien no se suelta: su
// objeto tiene que seguir ahí. De una compartida, la referencia que no se resta se
// anota como pendiente (blob_refs_retenidas) y la resta el disparador de la captura
// cuando la última que la retiene se borra (0048). Una propia que ya no usa nadie
// de la organización se anota en mail_claves_propias_retenidas
// (mail_clave_propia_retenida, 0050), y el trabajador de Mail la borra cuando
// ninguna captura la retenga: antes se olvidaba, y su objeto se quedaba en el
// almacén después de borrar la captura.
func soltarBlobs(ctx context.Context, tx pgx.Tx, claves []string) ([]string, error) {
	var huerfanas []string
	for _, c := range clavesASoltar(claves) {
		if BlobCompartido(c.clave) {
			if err := soltarCompartida(ctx, tx, c); err != nil {
				return nil, err
			}
			continue
		}
		// Primero si alguien la usa: anotar como retenida una clave que otra fila
		// de la organización sigue usando solo daría trabajo al trabajador.
		var referenciada bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE blob_key = $1)`, c.clave).Scan(&referenciada); err != nil {
			return nil, fmt.Errorf("store: comprobar referencia: %w", err)
		}
		if referenciada {
			continue
		}
		var retenida bool
		if err := tx.QueryRow(ctx, `SELECT mail_clave_propia_retenida($1)`, c.clave).Scan(&retenida); err != nil {
			return nil, fmt.Errorf("store: anotar clave propia retenida: %w", err)
		}
		if !retenida {
			huerfanas = append(huerfanas, c.clave)
		}
	}
	return huerfanas, nil
}

// soltarCompartida resta las referencias de un .eml compartido. Bloquea antes su
// fila de blob_refs, y solo después mira si la captura la retiene: el disparador de
// la captura toma ese mismo cerrojo antes de leer lo pendiente, así que una baja
// pendiente nunca se queda sin nadie que la reste.
//
// Si el contador llega a cero, la fila se queda en cero y la clave va a la cola del
// trabajador (mail_blob_compartido_sin_referencias, 0048): un cero puede ir corto
// —una copia IMAP de antes del 2026-12-14 no sumaba— y otro mensaje, de esta
// organización o de otra, seguir usando el objeto. El trabajador los cuenta todos,
// con la fila bloqueada, antes de borrar; un mensaje nuevo con el mismo contenido,
// mientras, encuentra la fila y suma.
func soltarCompartida(ctx context.Context, tx pgx.Tx, c claveASoltar) error {
	var refs int
	err := tx.QueryRow(ctx, `SELECT refs FROM blob_refs WHERE key = $1 FOR UPDATE`, c.clave).Scan(&refs)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // sin contabilidad: no se toca, lo mirará el barrido de huérfanos
	}
	if err != nil {
		return fmt.Errorf("store: bloquear blob: %w", err)
	}
	var retained bool
	if err := tx.QueryRow(ctx, `SELECT mail_private_storage_retains_blob($1)`, c.clave).Scan(&retained); err != nil {
		return err
	}
	if retained {
		if _, err := tx.Exec(ctx, `INSERT INTO blob_refs_retenidas (key, bajas) VALUES ($1, $2)
			ON CONFLICT (key) DO UPDATE SET bajas = blob_refs_retenidas.bajas + excluded.bajas`, c.clave, c.veces); err != nil {
			return fmt.Errorf("store: anotar baja retenida: %w", err)
		}
		return nil
	}
	if err := tx.QueryRow(ctx, `
		UPDATE blob_refs SET refs = GREATEST(refs - $2, 0) WHERE key = $1 RETURNING refs`, c.clave, c.veces).Scan(&refs); err != nil {
		return fmt.Errorf("store: restar referencia: %w", err)
	}
	if refs > 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `SELECT mail_blob_compartido_sin_referencias($1)`, c.clave); err != nil {
		return fmt.Errorf("store: encolar blob sin referencias: %w", err)
	}
	return nil
}
