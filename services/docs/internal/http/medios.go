// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// Los medios de una presentación son los audios de su narración (domain.Medio): el contenido
// los cita por la huella de sus bytes y aquí se guardan, con los permisos del documento. Lo que
// se guarda bajo un nombre no cambia nunca, así que no hay editar ni borrar: borrar la voz de
// una diapositiva quita la cita, y el audio se va con el documento, porque deshacer y las
// versiones anteriores la siguen teniendo. El tope por documento es lo que acota lo que queda.

// almacenMedios lo implementa *store.Store (store/medios.go).
type almacenMedios interface {
	MedioDe(ctx context.Context, docID, clave string) (*domain.Blob, error)
	PesoDeMedios(ctx context.Context, docID string) (int64, error)
	RegistrarMedio(ctx context.Context, b domain.Blob, tope int64) error
}

// objetosMedios es lo que se usa de Object Storage (lo cumple *objectstore.Client).
type objetosMedios interface {
	Put(ctx context.Context, t tenancy.Tenant, key string, r io.Reader, size int64, opts objectstore.PutOptions) error
	Get(ctx context.Context, t tenancy.Tenant, key string) (io.ReadCloser, error)
	Copiar(ctx context.Context, t tenancy.Tenant, origen, destino string) error
}

// medios es nil sin Object Storage: el contenido de los documentos sigue funcionando, sin voz.
type medios struct {
	almacen almacenMedios
	objetos objetosMedios
	// cerco impide escribir en el almacén de un documento que ya pasó al privado (s3.go).
	cerco func(ctx context.Context, clave string, escribir func() error) error
}

// claveMedio es la clave S3 (relativa a la organización) de un medio.
func claveMedio(docID, id string) string { return fmt.Sprintf("docs/%s/media/%s", docID, id) }

// guardar sube un medio y lo anota. Primero el objeto y después su fila: una fila sin objeto
// sería una narración que no suena. Uno que no se llega a anotar se va con el documento.
func (m *medios) guardar(ctx context.Context, docID, sub string, md domain.Medio) error {
	t, err := tenancy.From(ctx)
	if err != nil {
		return err
	}
	clave, peso := claveMedio(docID, md.ID), int64(len(md.Data))
	if _, err := m.almacen.MedioDe(ctx, docID, clave); err == nil || !errors.Is(err, domain.ErrNotFound) {
		return err // ya estaba, o no se puede saber
	}
	if ocupado, err := m.almacen.PesoDeMedios(ctx, docID); err != nil {
		return err
	} else if ocupado+peso > domain.MaxMediosDocumento {
		return domain.ErrMediosLlenos
	}
	if err := m.cerco(ctx, clave, func() error {
		return m.objetos.Put(ctx, t, clave, bytes.NewReader(md.Data), peso, objectstore.PutOptions{ContentType: md.Type})
	}); err != nil {
		return err
	}
	return m.almacen.RegistrarMedio(ctx, domain.Blob{
		DocumentID: docID, BlobKey: clave, SizeBytes: peso, ContentType: md.Type, CreatedBy: sub,
	}, domain.MaxMediosDocumento)
}

// leer trae un medio del documento, entero.
func (m *medios) leer(ctx context.Context, docID, id string) (domain.Medio, error) {
	b, rc, err := m.abrir(ctx, docID, id)
	if err != nil {
		return domain.Medio{}, err
	}
	defer rc.Close()
	datos, err := io.ReadAll(io.LimitReader(rc, domain.MaxMedio))
	if err != nil {
		return domain.Medio{}, fmt.Errorf("docs: leer medio: %w", err)
	}
	return domain.Medio{ID: id, Type: b.ContentType, Data: datos}, nil
}

func (m *medios) abrir(ctx context.Context, docID, id string) (*domain.Blob, io.ReadCloser, error) {
	if !domain.IDDeMedio(id) {
		return nil, nil, domain.ErrNotFound
	}
	t, err := tenancy.From(ctx)
	if err != nil {
		return nil, nil, err
	}
	b, err := m.almacen.MedioDe(ctx, docID, claveMedio(docID, id))
	if err != nil {
		return nil, nil, err
	}
	rc, err := m.objetos.Get(ctx, t, b.BlobKey)
	return b, rc, err
}

// copiar lleva a un documento nuevo los medios que cita, del documento del que nace.
func (m *medios) copiar(ctx context.Context, origen, destino, sub string, ids []string) error {
	t, err := tenancy.From(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		b, err := m.almacen.MedioDe(ctx, origen, claveMedio(origen, id))
		if errors.Is(err, domain.ErrNotFound) {
			continue // en el original tampoco sonaba
		}
		if err != nil {
			return err
		}
		clave := claveMedio(destino, id)
		if err := m.cerco(ctx, clave, func() error { return m.objetos.Copiar(ctx, t, b.BlobKey, clave) }); err != nil {
			return err
		}
		if err := m.almacen.RegistrarMedio(ctx, domain.Blob{
			DocumentID: destino, BlobKey: clave, SizeBytes: b.SizeBytes, ContentType: b.ContentType, CreatedBy: sub,
		}, domain.MaxMediosDocumento); err != nil {
			return err
		}
	}
	return nil
}

// cargarMedios pone en el estado los medios del documento que lleva dentro un fichero de ese
// formato. Sin ellos la exportación saldría sin voz.
func (h *Handler) cargarMedios(ctx context.Context, docID string, kind domain.Kind, st *domain.State, f domain.BlobFormat) error {
	if h.medios == nil {
		return nil
	}
	return domain.CargarMedios(kind, st, f, func(id string) (domain.Medio, error) { return h.medios.leer(ctx, docID, id) })
}

// subirMedio guarda un audio en una presentación: POST /api/v1/documents/{id}/media, con los
// bytes en el cuerpo. El tipo se decide por ellos, no por lo que diga la cabecera.
func (h *Handler) subirMedio(w http.ResponseWriter, r *http.Request) {
	subj, ok := subjectFrom(r)
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	doc, _, err := h.svc.Authorize(r.Context(), docID(r), subj, domain.RoleEditor)
	if err != nil {
		fail(w, r, err)
		return
	}
	if doc.Kind != domain.KindPresentation {
		fail(w, r, domain.ErrMedioNoValido)
		return
	}
	if h.medios == nil {
		httpx.Fail(w, r, httpx.ErrUnavailable.WithMessage("Object storage is unavailable."))
		return
	}
	datos, err := io.ReadAll(http.MaxBytesReader(w, r.Body, domain.MaxMedio))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			err = domain.ErrMediosLlenos
		} else {
			err = httpx.ErrBadRequest.WithMessage("The file could not be read.")
		}
		fail(w, r, err)
		return
	}
	md, err := domain.NuevoMedio(datos)
	if err == nil {
		err = h.medios.guardar(r.Context(), doc.ID, subj.Sub, md)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, map[string]any{
		"media": map[string]any{"id": md.ID, "type": md.Type, "size_bytes": len(md.Data)},
	})
}

// getMedio sirve un audio a quien puede ver el documento: GET …/media/{mediaId}. Es contenido
// de quien edita, así que se sirve con el tipo que se comprobó al guardarlo y sin que un
// navegador pueda tomarlo por otra cosa.
func (h *Handler) getMedio(w http.ResponseWriter, r *http.Request) {
	subj, ok := subjectFrom(r)
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if _, _, err := h.svc.Authorize(r.Context(), docID(r), subj, domain.RoleViewer); err != nil {
		fail(w, r, err)
		return
	}
	if h.medios == nil {
		httpx.Fail(w, r, httpx.ErrUnavailable)
		return
	}
	b, rc, err := h.medios.abrir(r.Context(), docID(r), chi.URLParam(r, "mediaId"))
	if err != nil {
		fail(w, r, err)
		return
	}
	defer rc.Close()
	cab := w.Header()
	cab.Set("Content-Type", b.ContentType)
	cab.Set("Content-Length", strconv.FormatInt(b.SizeBytes, 10))
	cab.Set("X-Content-Type-Options", "nosniff")
	cab.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	cab.Set("Cache-Control", "private, max-age=31536000, immutable")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}
