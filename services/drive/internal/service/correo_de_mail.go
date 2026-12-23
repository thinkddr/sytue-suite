// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// El correo de una persona vive en su bóveda de Drive, pero una retención legal sobre él
// se puede poner solo en Mail. Lo que borra de esa bóveda —/erase, un trozo suelto o el
// vaciado— pregunta antes a Mail; y Mail, antes de retirar su copia antigua, pregunta
// aquí cómo está la bóveda (EstadoParaMail).

// productoCorreo es la bóveda del correo.
const productoCorreo = "mail"

// RetencionesDeMail pregunta a Sytue Mail por `POST /internal/legal-hold`.
type RetencionesDeMail struct {
	url, secreto string
	http         *http.Client
}

// NuevasRetencionesDeMail devuelve nil sin dirección o sin secreto: entonces no se borra
// nada de la bóveda del correo.
func NuevasRetencionesDeMail(base, secreto string) *RetencionesDeMail {
	if base == "" || secreto == "" {
		return nil
	}
	return &RetencionesDeMail{
		url: strings.TrimRight(base, "/") + "/internal/legal-hold", secreto: secreto,
		http: &http.Client{Timeout: 5 * time.Second},
	}
}

// retenido: cualquier cosa que no sea un sí o un no es un error.
func (m *RetencionesDeMail) retenido(ctx context.Context, tenant, subject string) (bool, error) {
	if m == nil {
		return false, fmt.Errorf("falta MAIL_INTERNAL_URL o el secreto interno")
	}
	cuerpo, err := json.Marshal(map[string]string{"tenant": tenant, "subject": subject})
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.url, bytes.NewReader(cuerpo))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.secreto)
	res, err := m.http.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var v struct {
		Held *bool `json:"held"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&v); err != nil || v.Held == nil {
		return false, fmt.Errorf("respuesta incompleta")
	}
	return *v.Held, nil
}

// SetRetencionesDeMail conecta Drive con Mail. Sin ella no se borra nada de esa bóveda.
func (s *Service) SetRetencionesDeMail(m *RetencionesDeMail) { s.mail = m }

// sinRetencionEnMail deja borrar de la bóveda de `product`: siempre si no es la del
// correo, y si lo es, solo si Mail contesta que nada retiene a la persona.
func (s *Service) sinRetencionEnMail(ctx context.Context, product string) error {
	if product != productoCorreo {
		return nil
	}
	t, err := tenancy.From(ctx)
	if err != nil {
		return err
	}
	return s.retencionEnMail(ctx, t.Slug, store.OwnerFrom(ctx))
}

// retencionEnMail: nil solo si Mail contesta que nada retiene a esa persona.
func (s *Service) retencionEnMail(ctx context.Context, tenant, subject string) error {
	retenido, err := s.mail.retenido(ctx, tenant, subject)
	if err != nil {
		log.From(ctx).Warn("drive: no se borra de la bóveda del correo: Mail no dice si hay una retención legal", "error", err)
		return domain.ErrRetencionDesconocida
	}
	if retenido {
		return domain.ErrLegalHold
	}
	return nil
}

// vaciable dice si se puede vaciar la bóveda de `product`. La del correo, solo sin
// ninguna retención, ni de aquí ni de Mail: vaciarla borra todo el correo de la persona,
// y desde que Mail retira su copia no queda otra. Una que aún no existe no borra nada.
func (s *Service) vaciable(ctx context.Context, product string) error {
	if product != productoCorreo {
		return nil
	}
	actual, err := s.pqVault.GetPQVault(ctx, product)
	if err != nil || actual.VaultID == "" {
		return err
	}
	retenido, err := s.store.SujetoRetenido(ctx, store.OwnerFrom(ctx))
	if err != nil {
		return err
	}
	if retenido {
		return domain.ErrLegalHold
	}
	return s.sinRetencionEnMail(ctx, product)
}

// EstadoParaMail es lo que Mail necesita saber de la bóveda del correo antes de retirar
// su copia: cuál es, si alguien está copiando en ella y si una retención de aquí alcanza
// a la persona.
type EstadoParaMail struct {
	VaultID string `json:"vault_id"`
	Copying bool   `json:"copying"`
	Held    bool   `json:"held"`
}

// EstadoParaMail lee la bóveda del correo de `scope`. El contexto lleva ya el tenant y el
// propietario.
func (s *Service) EstadoParaMail(ctx context.Context, scope storage.Scope) (EstadoParaMail, error) {
	if s.pqVault == nil || !scope.Valid() || scope.Product != productoCorreo || store.OwnerFrom(ctx) != scope.Subject {
		return EstadoParaMail{}, domain.ErrPermission
	}
	v, err := s.pqVault.GetPQVault(ctx, productoCorreo)
	if err != nil {
		return EstadoParaMail{}, err
	}
	retenido, err := s.store.SujetoRetenido(ctx, scope.Subject)
	if err != nil {
		return EstadoParaMail{}, err
	}
	return EstadoParaMail{VaultID: v.VaultID, Copying: v.Copy != nil && v.Copy.Active, Held: retenido}, nil
}
