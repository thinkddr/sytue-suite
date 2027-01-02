// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// Los medios de un documento (la narración de una presentación) son filas de `doc_blobs` con
// el formato `media`. Su clave lleva la huella del contenido, así que hay UNA por medio.

// MedioDe es el medio de un documento que está bajo esa clave.
func (s *Store) MedioDe(ctx context.Context, docID, clave string) (*domain.Blob, error) {
	b := domain.Blob{DocumentID: docID, Format: domain.FormatMedia, BlobKey: clave}
	err := s.tenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT b.id, b.size_bytes, b.content_type, b.created_by, b.created_at
			FROM doc_blobs b JOIN documents d ON d.id = b.document_id AND d.deleted_at IS NULL
			WHERE b.document_id = $1 AND b.format = 'media' AND b.blob_key = $2
			LIMIT 1`, docID, clave).
			Scan(&b.ID, &b.SizeBytes, &b.ContentType, &b.CreatedBy, &b.CreatedAt)
	})
	if isNoRows(err) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: leer medio: %w", err)
	}
	return &b, nil
}

// PesoDeMedios es lo que ocupan los medios de un documento.
func (s *Store) PesoDeMedios(ctx context.Context, docID string) (int64, error) {
	var peso int64
	err := s.tenantTx(ctx, func(tx pgx.Tx) error {
		return pesoDeMedios(ctx, tx, docID, &peso)
	})
	if err != nil {
		return 0, fmt.Errorf("store: peso de los medios: %w", err)
	}
	return peso, nil
}

func pesoDeMedios(ctx context.Context, tx pgx.Tx, docID string, peso *int64) error {
	return tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(size_bytes), 0)::bigint FROM doc_blobs
		WHERE document_id = $1 AND format = 'media'`, docID).Scan(peso)
}

// RegistrarMedio anota un medio ya subido. Uno que ya estaba se queda como estaba; uno que
// haría pasar de `tope` lo que ocupan los del documento no se anota (domain.ErrMediosLlenos).
// El documento se bloquea entretanto: dos subidas a la vez no se cuelan juntas.
func (s *Store) RegistrarMedio(ctx context.Context, b domain.Blob, tope int64) error {
	t, err := tenancy.From(ctx)
	if err != nil {
		return err
	}
	err = s.tenantTx(ctx, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `
			SELECT id FROM documents WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, b.DocumentID).Scan(&id)
		if isNoRows(err) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		var esta bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM doc_blobs WHERE document_id = $1 AND format = 'media' AND blob_key = $2)`,
			b.DocumentID, b.BlobKey).Scan(&esta); err != nil || esta {
			return err
		}
		var peso int64
		if err := pesoDeMedios(ctx, tx, b.DocumentID, &peso); err != nil {
			return err
		}
		if peso+b.SizeBytes > tope {
			return domain.ErrMediosLlenos
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO doc_blobs (document_id, tenant, format, blob_key, seq, size_bytes, content_type, created_by)
			VALUES ($1, $2, 'media', $3, 0, $4, $5, $6)`,
			b.DocumentID, t.Slug, b.BlobKey, b.SizeBytes, b.ContentType, b.CreatedBy)
		return err
	})
	if err != nil {
		return fmt.Errorf("store: registrar medio: %w", err)
	}
	return nil
}
