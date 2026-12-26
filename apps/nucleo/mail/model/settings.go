// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package model contains Mail domain values shared by the service and private clients.
package model

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

var ErrInvalidFilter = errors.New("mail: regla de filtrado inválida")

// Filter is the complete service rule. Tenant and AccountID remain owner scoped,
// and never enter its public JSON representation.
type Filter struct {
	ID           uuid.UUID  `json:"id"`
	Tenant       string     `json:"-"`
	AccountID    uuid.UUID  `json:"-"`
	Name         string     `json:"name"`
	Enabled      bool       `json:"enabled"`
	Priority     int        `json:"priority"`
	MatchFrom    string     `json:"match_from,omitempty"`
	MatchSubject string     `json:"match_subject,omitempty"`
	MoveTo       *uuid.UUID `json:"move_to,omitempty"`
	MarkRead     bool       `json:"mark_read"`
	MarkFlagged  bool       `json:"mark_flagged"`
}

func (f Filter) HasCondition() bool {
	return strings.TrimSpace(f.MatchFrom) != "" || strings.TrimSpace(f.MatchSubject) != ""
}

func (f Filter) HasAction() bool {
	return f.MoveTo != nil || f.MarkRead || f.MarkFlagged
}

func (f Filter) Validate() error {
	if !f.HasCondition() || !f.HasAction() || len(f.Name) > 255 {
		return ErrInvalidFilter
	}
	return nil
}

// Matches dice si el remitente (dirección o nombre) y el asunto cumplen las
// condiciones: todas las que no estén vacías, por subcadena, sin mayúsculas ni acentos.
// Sin ninguna condición, no casa con nada (una regla así no debe existir). Es la misma
// en el servicio, al entregar, y en la bóveda, donde las aplica el dispositivo.
func (f Filter) Matches(from, fromName, subject string) bool {
	if !f.HasCondition() {
		return false
	}
	if s := strings.TrimSpace(f.MatchFrom); s != "" && !buscar.Contiene(from, s) && !buscar.Contiene(fromName, s) {
		return false
	}
	s := strings.TrimSpace(f.MatchSubject)
	return s == "" || buscar.Contiene(subject, s)
}

// Vacation retains the full server value, including its update timestamp.
// Saving this value alone does not execute or authorize an automatic reply.
type Vacation struct {
	// PrivateRevision is a native optimistic concurrency token, never server JSON.
	PrivateRevision string     `json:"-"`
	Enabled         bool       `json:"enabled"`
	Subject         string     `json:"subject"`
	Body            string     `json:"body"`
	StartsAt        *time.Time `json:"starts_at,omitempty"`
	EndsAt          *time.Time `json:"ends_at,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (v Vacation) ActiveAt(t time.Time) bool {
	return v.Enabled && (v.StartsAt == nil || !t.Before(*v.StartsAt)) && (v.EndsAt == nil || !t.After(*v.EndsAt))
}
