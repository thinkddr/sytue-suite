// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package office

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// Los audios de la narración de una presentación ([model.Medio]) son filas `blob` del documento.
// Los que vinieron del servicio al pasar al almacén privado llevan sus bytes aparte (`blob_key`);
// los que se guardan aquí, dentro de la fila, y su id dice de qué documento y de qué audio son.

var _ api.DocsMedios = (*Repository)(nil)

// maxMedioPrivado es lo que cabe en una fila, que va en JSON y por tanto en base64.
const maxMedioPrivado = (records.MaxEntityJSON - 4<<10) / 4 * 3

type storedBlob struct {
	ID          string    `json:"id"`
	DocumentID  string    `json:"document_id"`
	Tenant      string    `json:"tenant"`
	Format      string    `json:"format"`
	BlobKey     string    `json:"blob_key,omitempty"`
	Seq         int64     `json:"seq"`
	SizeBytes   int64     `json:"size_bytes"`
	ContentType string    `json:"content_type"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	Data        []byte    `json:"data,omitempty"`
}

// enLaFila dice si es un medio con sus bytes dentro: no hay otro objeto que buscar.
func (b storedBlob) enLaFila() bool {
	return b.Format == string(model.FormatMedia) && b.BlobKey == "" && len(b.Data) > 0 && int64(len(b.Data)) == b.SizeBytes
}

func claveMedio(docID, medio string) string { return "docs/" + docID + "/media/" + medio }

// GuardarMedio guarda un audio en el documento id.
func (r *Repository) GuardarMedio(ctx context.Context, id string, m model.Medio) error {
	m, err := model.NuevoMedio(m.Data)
	if err != nil {
		return err
	}
	if len(m.Data) > maxMedioPrivado {
		return model.ErrMediosLlenos
	}
	if _, _, _, err := r.readDocumentRow(ctx, id); err != nil {
		return err
	}
	if _, err := r.LeerMedio(ctx, id, m.ID); err == nil || !errors.Is(err, model.ErrNotFound) {
		return err
	}
	ocupado := int64(0)
	if err := r.mediosDe(ctx, id, func(_ string, b storedBlob) (bool, error) {
		ocupado += b.SizeBytes
		return false, nil
	}); err != nil {
		return err
	}
	if ocupado+int64(len(m.Data)) > model.MaxMediosDocumento {
		return model.ErrMediosLlenos
	}
	fila := storedBlob{
		ID: claveMedio(id, m.ID), DocumentID: id, Tenant: r.scope.Tenant, Format: string(model.FormatMedia),
		SizeBytes: int64(len(m.Data)), ContentType: m.Type, CreatedBy: r.scope.Subject, CreatedAt: time.Now().UTC(), Data: m.Data,
	}
	objID, err := idSourceObjectID("blob", fila.ID)
	if err != nil {
		return err
	}
	raw, err := r.core.Mutate(ctx, "media-write", struct{ ID string }{fila.ID}, func(context.Context) (string, string, string, []byte, error) {
		encoded, err := json.Marshal(fila)
		return "blob", objID, "live", encoded, err
	})
	clear(raw)
	return err
}

// LeerMedio trae un audio del documento id.
func (r *Repository) LeerMedio(ctx context.Context, id, medio string) (model.Medio, error) {
	if !model.IDDeMedio(medio) {
		return model.Medio{}, model.ErrNotFound
	}
	clave := claveMedio(id, medio)
	objID, err := idSourceObjectID("blob", clave)
	if err != nil {
		return model.Medio{}, err
	}
	raw, err := r.core.ReadRaw(ctx, "blob", objID)
	if err == nil {
		defer clear(raw)
		var b storedBlob
		if err := json.Unmarshal(raw, &b); err != nil {
			return model.Medio{}, err
		}
		return model.NuevoMedio(b.Data)
	}
	if !errors.Is(err, records.ErrNotFound) {
		return model.Medio{}, err
	}
	out, err := model.Medio{}, model.ErrNotFound
	if errFilas := r.mediosDe(ctx, id, func(objID string, b storedBlob) (bool, error) {
		if b.BlobKey != clave {
			return false, nil
		}
		out, err = r.medioAparte(ctx, objID)
		return true, nil
	}); errFilas != nil {
		return model.Medio{}, errFilas
	}
	return out, err
}

// medioAparte lee los bytes que una fila tiene aparte.
func (r *Repository) medioAparte(ctx context.Context, objID string) (model.Medio, error) {
	binID, err := model.BinarySourceID("blob", objID)
	if err != nil {
		return model.Medio{}, err
	}
	var buf bytes.Buffer
	if _, err := r.core.ReadBinary(ctx, model.BinarySourceKind, binID, &buf); err != nil {
		return model.Medio{}, err
	}
	return model.NuevoMedio(buf.Bytes())
}

// mediosDe recorre las filas de los medios del documento id hasta que `ver` diga que ya está.
func (r *Repository) mediosDe(ctx context.Context, id string, ver func(objID string, b storedBlob) (bool, error)) error {
	versiones, err := r.core.Selected("blob")
	if err != nil {
		return err
	}
	for _, v := range versiones {
		if v.Commit.State != "live" {
			continue
		}
		raw, err := r.core.ReadJSON(ctx, v)
		if err != nil {
			return err
		}
		var b storedBlob
		err = json.Unmarshal(raw, &b)
		clear(raw)
		if err != nil {
			return err
		}
		if b.DocumentID != id || b.Format != string(model.FormatMedia) {
			continue
		}
		if fin, err := ver(v.ObjectID, b); err != nil || fin {
			return err
		}
	}
	return nil
}

// cargarMedios pone en el estado los medios que lleva dentro un fichero de ese formato.
func (r *Repository) cargarMedios(ctx context.Context, id string, kind model.Kind, state *model.State, f model.BlobFormat) error {
	return model.CargarMedios(kind, state, f, func(medio string) (model.Medio, error) { return r.LeerMedio(ctx, id, medio) })
}
