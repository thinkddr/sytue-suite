// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"io"
	"net/http"
	"net/url"

	officemodel "git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los medios de una presentación son los audios de su narración ([officemodel.Medio]): el modelo
// los cita por su id y los guarda quien guarda el documento, con sus permisos.

// DocsMedios es lo que cumple además el almacén privado que guarda medios. Va aparte de
// [DocsData] para que quien no los guarde siga cumpliéndola.
type DocsMedios interface {
	GuardarMedio(ctx context.Context, id string, m officemodel.Medio) error
	LeerMedio(ctx context.Context, id, medio string) (officemodel.Medio, error)
}

// GuardaMedios dice si los medios de un documento se pueden guardar y leer con este cliente.
func (d *Docs) GuardaMedios() bool {
	if d == nil {
		return false
	}
	if d.private != nil {
		_, ok := d.private.(DocsMedios)
		return ok
	}
	return !d.privateMode && d.c != nil
}

// SubirMedio guarda un medio en el documento. Guardar otra vez el mismo no hace nada.
func (d *Docs) SubirMedio(ctx context.Context, id string, m officemodel.Medio) error {
	if !d.GuardaMedios() {
		return ErrPrivateDataOnly
	}
	if p, es := d.private.(DocsMedios); es {
		return p.GuardarMedio(ctx, id, m)
	}
	resp, err := d.c.Do(ctx, Request{
		Method: http.MethodPost, Path: "/documents/" + url.PathEscape(id) + "/media", Body: m.Data,
		Header: http.Header{"Content-Type": {"application/octet-stream"}},
	})
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// SubirMedios guarda los de un fichero importado en el documento que se crea con él.
func (d *Docs) SubirMedios(ctx context.Context, id string, medios []officemodel.Medio) error {
	for _, m := range medios {
		if err := d.SubirMedio(ctx, id, m); err != nil {
			return err
		}
	}
	return nil
}

// Medio trae un medio del documento. Lo que llega se comprueba otra vez por su contenido.
func (d *Docs) Medio(ctx context.Context, id, medio string) (officemodel.Medio, error) {
	if !d.GuardaMedios() {
		return officemodel.Medio{}, ErrPrivateDataOnly
	}
	if !officemodel.IDDeMedio(medio) {
		return officemodel.Medio{}, officemodel.ErrNotFound
	}
	if p, es := d.private.(DocsMedios); es {
		return p.LeerMedio(ctx, id, medio)
	}
	resp, err := d.c.Do(ctx, Request{Path: "/documents/" + url.PathEscape(id) + "/media/" + medio})
	if err != nil {
		return officemodel.Medio{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	datos, err := io.ReadAll(io.LimitReader(resp.Body, officemodel.MaxMedio+1))
	if err != nil {
		return officemodel.Medio{}, err
	}
	return officemodel.NuevoMedio(datos)
}
