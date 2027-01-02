// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// PDFSelloDelServicio es la autoridad de sellado del DESPLIEGUE para una firma hecha en
// el dispositivo: la app conectada con el Drive en la bóveda firma en local, y la
// autoridad (su URL, sus credenciales, sus anclas) solo la conoce el servicio de Docs.
// Es la misma puerta que usa la web (`GET`/`POST /api/v1/pdf/timestamp`, ADR 0086):
// solo viaja el SHA-256 del valor de la firma, que no dice nada del documento.
//
// Antes el nativo con la bóveda firmaba siempre sin sello (B-B): la firma dejaba de
// poder validarse en cuanto caducaba el certificado.
type PDFSelloDelServicio struct{ c *Client }

// NewPDFSelloDelServicio crea el cliente sobre la raíz del servicio de Docs.
func NewPDFSelloDelServicio(docs string, s Session, h *http.Client) *PDFSelloDelServicio {
	return &PDFSelloDelServicio{c: New(docs+"/api/v1", s, h)}
}

// Autoridad es el nombre de la autoridad del despliegue, o "" si no tiene o no se ha
// podido saber: entonces la firma sale sin sello, y se dice ANTES de firmar.
func (s *PDFSelloDelServicio) Autoridad(ctx context.Context) string {
	if s == nil {
		return ""
	}
	r, err := JSON[struct {
		Disponible bool   `json:"disponible"`
		Autoridad  string `json:"autoridad"`
	}](ctx, s.c, Request{Path: "/pdf/timestamp"})
	if err != nil || !r.Disponible {
		return ""
	}
	return r.Autoridad
}

// Sellar pide el token del resumen de la firma y comprueba que sella ESE resumen. El
// servicio ya lo comprobó con la autoridad, pero entre medias hay red: un token de otra
// huella daría una firma con un sello que el primer validador rechaza.
func (s *PDFSelloDelServicio) Sellar(ctx context.Context, resumen []byte) ([]byte, error) {
	if s == nil {
		return nil, localpdf.ErrSelloNoConfigurado
	}
	if len(resumen) != sha256.Size {
		return nil, errors.New("api: el resumen para sellar debe ser SHA-256")
	}
	r, err := PostJSON[struct {
		Token []byte `json:"token"`
	}](ctx, s.c, "/pdf/timestamp", map[string][]byte{"resumen": resumen})
	if err != nil {
		return nil, fmt.Errorf("api: el servicio no ha dado el sello: %w", err)
	}
	if err := localpdf.ComprobarSello(r.Token, resumen); err != nil {
		return nil, err
	}
	return r.Token, nil
}

// SelloDelServicio es la autoridad del despliegue con que se sella lo que se firma en el
// dispositivo (el Drive en la bóveda), o nil: firma el servicio, o la edición local.
func (p *PDF) SelloDelServicio() *PDFSelloDelServicio { return p.confLocal().Servicio }

// selloParaFirmar es con qué se sella una firma hecha en el dispositivo: la autoridad
// que eligió la persona (Sytue Office, P-05) o, sin ella, la del despliegue por el
// servicio de Docs (la app conectada con la bóveda). Nil: sin sello.
func (p *PDF) selloParaFirmar(ctx context.Context) func([]byte) ([]byte, error) {
	if o := p.selloLocal(); o.URL != "" {
		return func(resumen []byte) ([]byte, error) { return localpdf.PedirSello(ctx, resumen, o) }
	}
	if s := p.confLocal().Servicio; s != nil {
		return func(resumen []byte) ([]byte, error) { return s.Sellar(ctx, resumen) }
	}
	return nil
}
