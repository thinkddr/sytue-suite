// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// adminMayManage: matriz de las dos invariantes (no sobre uno mismo; a un owner
// solo lo toca otro owner). Cualquier bloqueo debe ser 403.
func TestAdminMayManage(t *testing.T) {
	const caller = "11111111-1111-1111-1111-111111111111"
	const other = "22222222-2222-2222-2222-222222222222"

	cases := []struct {
		name        string
		callerID    string
		targetID    string
		callerRoles []string
		targetRole  domain.Role
		wantErr     bool
	}{
		{"sobre-uno-mismo", caller, caller, []string{"owner"}, domain.RoleMember, true},
		{"admin-no-toca-owner", caller, other, []string{"admin"}, domain.RoleOwner, true},
		{"owner-si-toca-owner", caller, other, []string{"owner"}, domain.RoleOwner, false},
		{"admin-toca-admin", caller, other, []string{"admin"}, domain.RoleAdmin, false},
		{"admin-toca-member", caller, other, []string{"admin"}, domain.RoleMember, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := adminMayManage(c.callerID, c.targetID, c.callerRoles, c.targetRole)
			if c.wantErr {
				if e == nil {
					t.Fatal("quiero bloqueo, obtuve nil")
				}
				if e.Status != http.StatusForbidden {
					t.Fatalf("status = %d, quiero 403", e.Status)
				}
				return
			}
			if e != nil {
				t.Fatalf("quiero permitir, obtuve %v", e)
			}
		})
	}
}

// bdConBloqueada es lo justo de la base para reactivar a quien bloqueó la plataforma: es
// miembro, ninguna sentencia toca su cuenta y tiene la marca. Escribir fuera de la
// transacción (la auditoría, la membresía) revienta.
type bdConBloqueada struct {
	pg.Database
}

func (b bdConBloqueada) InTx(_ context.Context, fn func(pgx.Tx) error) error {
	return fn(txConBloqueada{})
}

func (bdConBloqueada) QueryRow(context.Context, string, ...any) pgx.Row { return filaConMarca(false) }

type txConBloqueada struct{ pgx.Tx }

func (txConBloqueada) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("UPDATE 0"), nil
}

func (txConBloqueada) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	return filaConMarca(strings.Contains(sql, "platform_blocked_at IS NOT NULL"))
}

type filaConMarca bool

func (f filaConMarca) Scan(dest ...any) error {
	if b, ok := dest[0].(*bool); ok {
		*b = bool(f)
	}
	return nil
}

// Quien administra una organización no levanta un bloqueo de la plataforma, ni de uno en uno
// ni en un lote, y se le dice por qué.
//
// VISTO EN ROJO (2026-12-22): sin distinguirlo, «reactivar: 500 …internal…» y «en un lote:
// "error"».
func TestReactivarAQuienBloqueoLaPlataformaDicePorQueNo(t *testing.T) {
	const ana = "22222222-2222-2222-2222-222222222222"
	org := domain.Organization{ID: "33333333-3333-3333-3333-333333333333", Slug: "acme"}
	s := &Server{store: store.New(nil).WithDatabase(bdConBloqueada{})}
	ctx := context.WithValue(context.Background(), claveOrgActiva{}, org)
	ctx = context.WithValue(ctx, ctxKeyClaims{}, tokenClaims{Subject: "11111111-1111-1111-1111-111111111111", Tenant: org.Slug})
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/"+ana, http.NoBody)

	rutas := chi.NewRouter()
	rutas.Post("/{id}", s.handleAdminReactivateUser)
	rr := httptest.NewRecorder()
	rutas.ServeHTTP(rr, r)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"platform_blocked"`) {
		t.Errorf("reactivar: %d %s; quiero 409 platform_blocked", rr.Code, rr.Body)
	}
	if got := s.bulkUno(r, org, "11111111-1111-1111-1111-111111111111", []string{"admin"}, ana, "reactivate", ""); got.OK || got.Code != "platform_blocked" {
		t.Errorf("en un lote: %+v; quiero platform_blocked", got)
	}
}
