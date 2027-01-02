// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// MailTemplate es una plantilla de respuesta: un texto PLANO con nombre que el redactor
// inserta donde está el cursor.
type MailTemplate = model.ReplyTemplate

// MailTemplates son las plantillas de la cuenta. Es opcional: la cumplen *Mail y el
// repositorio privado, y no el correo local, que no las tiene. Los fallos que se saben
// explicar son model.ErrTemplateExists, ErrTemplateLimit, ErrInvalidTemplate y, con la
// vía del servicio, ErrTemplateGone.
type MailTemplates interface {
	Templates(ctx context.Context) ([]MailTemplate, error)
	// SaveTemplate crea (id vacío) o cambia una plantilla y la devuelve como quedó.
	SaveTemplate(ctx context.Context, id, nombre, cuerpo string) (MailTemplate, error)
	DeleteTemplate(ctx context.Context, id string) error
}

var _ MailTemplates = (*Mail)(nil)

// plantillasPrivadas es la bóveda, si el correo vive en ella: nunca cae al servicio.
func (m *Mail) plantillasPrivadas() (MailTemplates, error) {
	if port, ok := m.data.(MailTemplates); ok {
		return port, nil
	}
	return nil, ErrPrivateMailOperation
}

// Templates son las plantillas de la cuenta, por nombre.
func (m *Mail) Templates(ctx context.Context) ([]MailTemplate, error) {
	if m.data != nil {
		port, err := m.plantillasPrivadas()
		if err != nil {
			return nil, err
		}
		return port.Templates(ctx)
	}
	r, err := JSON[struct {
		Templates []MailTemplate `json:"templates"`
	}](ctx, m.c, Request{Path: "/templates"})
	return r.Templates, err
}

// SaveTemplate crea (id vacío) o cambia una plantilla.
func (m *Mail) SaveTemplate(ctx context.Context, id, nombre, cuerpo string) (MailTemplate, error) {
	if m.data != nil {
		port, err := m.plantillasPrivadas()
		if err != nil {
			return MailTemplate{}, err
		}
		return port.SaveTemplate(ctx, id, nombre, cuerpo)
	}
	metodo, ruta := http.MethodPost, "/templates"
	if id != "" {
		metodo, ruta = http.MethodPut, "/templates/"+url.PathEscape(id)
	}
	r, err := m.peticion(metodo, ruta, map[string]string{"name": nombre, "body": cuerpo})
	if err != nil {
		return MailTemplate{}, err
	}
	guardada, err := JSON[MailTemplate](ctx, m.c, r)
	return guardada, errorDePlantilla(err)
}

// DeleteTemplate borra una plantilla.
func (m *Mail) DeleteTemplate(ctx context.Context, id string) error {
	if m.data != nil {
		port, err := m.plantillasPrivadas()
		if err != nil {
			return err
		}
		return port.DeleteTemplate(ctx, id)
	}
	return errorDePlantilla(m.sinCuerpo(ctx, http.MethodDelete, "/templates/"+url.PathEscape(id), nil))
}

// errorDePlantilla es `motivoDePlantilla` de mailApi.ts: el rechazo del servicio como el
// error que da la bóveda, sin perder el original.
func errorDePlantilla(err error) error {
	var e *Error
	if !errors.As(err, &e) {
		return err
	}
	var motivo error
	switch {
	case e.Code() == "template_exists":
		motivo = model.ErrTemplateExists
	case e.Code() == "template_limit":
		motivo = model.ErrTemplateLimit
	case e.Status == http.StatusBadRequest:
		motivo = model.ErrInvalidTemplate
	case e.Status == http.StatusNotFound:
		motivo = model.ErrTemplateGone
	default:
		return err
	}
	return fmt.Errorf("%w: %w", motivo, err)
}
