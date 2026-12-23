// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package scim

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

const correoReal = "ana@casa.example"

// bdDeEstado es lo justo de la base para seguir a SCIM sin PostgreSQL: si la persona está en
// otra organización, qué correo y qué estado se escriben en su cuenta, qué se hace con la
// membresía y qué queda en la auditoría.
type bdDeEstado struct {
	pg.Database
	otra  bool
	pasos []string
}

func (b *bdDeEstado) InTx(_ context.Context, fn func(pgx.Tx) error) error {
	return fn(&txDeEstado{bd: b})
}

// Exec es la auditoría, fuera de la transacción.
func (b *bdDeEstado) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	b.pasos = append(b.pasos, args[2].(string))
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (b *bdDeEstado) QueryRow(context.Context, string, ...any) pgx.Row { return filaDeEstado{} }

func (b *bdDeEstado) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return sinFilas{}, nil
}

type txDeEstado struct {
	pgx.Tx
	bd *bdDeEstado
}

func (t *txDeEstado) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	switch {
	case strings.Contains(sql, "SET suspended_at = now()"):
		t.bd.pasos = append(t.bd.pasos, "suspender aquí")
	case strings.Contains(sql, "SET suspended_at = NULL"):
		t.bd.pasos = append(t.bd.pasos, "reactivar aquí")
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t *txDeEstado) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, "UPDATE users SET") {
		t.bd.pasos = append(t.bd.pasos, fmt.Sprintf("cuenta %q %q", args[1], args[8]))
	}
	return filaDeEstado{otra: t.bd.otra && strings.Contains(sql, "m.org_id <> $2")}
}

func (t *txDeEstado) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return sinFilas{}, nil
}

type filaDeEstado struct{ otra bool }

// Scan contesta la pregunta de la otra organización y, si es la ficha, su correo de verdad.
func (f filaDeEstado) Scan(dest ...any) error {
	if b, ok := dest[0].(*bool); ok {
		*b = f.otra
	}
	if len(dest) > 1 {
		if s, ok := dest[1].(*string); ok {
			*s = correoReal
		}
	}
	return nil
}

type sinFilas struct{ pgx.Rows }

func (sinFilas) Next() bool { return false }
func (sinFilas) Close()     {}
func (sinFilas) Err() error { return nil }

// El directorio de una organización manda en la cuenta entera —su estado y su correo de
// acceso— solo si la persona no está en ningún otro sitio. Lo que no puede cambiar no es un
// error: el PUT que trae el correo trae también la baja, y tiene que aplicarse. Y lo que no
// dice no se escribe: escribir lo que se leyó antes deshacía el bloqueo que se cruzara.
//
// VISTO EN ROJO (2026-12-22): vaciando solo el estado, «el correo y la baja de quien está en
// otra: [cuenta "otra@fuera.example" "" …]; quiero [cuenta "" "" scim…]»; sin exigir que se
// pida suspender, «un cambio de puesto de quien está en otra» la suspendía aquí; y dejando la
// regla solo para suspender, activar a quien está en otra escribía «active» en su cuenta.
func TestElDirectorioSoloMandaEnSuOrganizacion(t *testing.T) {
	const (
		puesto   = `{"Operations":[{"op":"replace","path":"title","value":"Directora"}]}`
		activar  = `{"Operations":[{"op":"replace","path":"active","value":true}]}`
		suspende = `{"Operations":[{"op":"replace","path":"active","value":"False"}]}`
		correo   = `{"Operations":[{"op":"replace","path":"userName","value":"otra@fuera.example"}]}`
		correos  = `{"Operations":[{"op":"replace","path":"emails[type eq \"work\"].value","value":"otra@fuera.example"}]}`
		baja     = `{"userName":"otra@fuera.example","active":false}`
		mismo    = `{"userName":"Ana@Casa.example","active":true}`
	)
	for _, c := range []struct {
		nombre, metodo, cuerpo string
		otra                   bool
		pasos                  []string
	}{
		{"un cambio de puesto", http.MethodPatch, puesto, false, []string{`cuenta "" ""`}},
		{"un cambio de puesto de quien está en otra", http.MethodPatch, puesto, true, []string{`cuenta "" ""`}},
		{"suspender", http.MethodPatch, suspende, false, []string{`cuenta "" "suspended"`}},
		{"suspender a quien está en otra", http.MethodPatch, suspende, true, []string{`cuenta "" ""`, "suspender aquí", "scim.member.suspended"}},
		{"activar", http.MethodPatch, activar, false, []string{`cuenta "" "active"`, "reactivar aquí", "scim.member.reactivated"}},
		{"activar a quien está en otra", http.MethodPatch, activar, true, []string{`cuenta "" ""`, "reactivar aquí", "scim.member.reactivated"}},
		{"el correo", http.MethodPatch, correo, false, []string{`cuenta "otra@fuera.example" ""`}},
		{"el correo de quien está en otra", http.MethodPatch, correo, true, []string{`cuenta "" ""`, "scim.member.email_ignored"}},
		{"la lista de correos no es el de acceso", http.MethodPatch, correos, false, []string{`cuenta "" ""`}},
		{"el correo y la baja de quien está en otra", http.MethodPut, baja, true, []string{`cuenta "" ""`, "suspender aquí", "scim.member.email_ignored", "scim.member.suspended"}},
		{"repetir el correo que ya tiene", http.MethodPut, mismo, true, []string{`cuenta "" ""`, "reactivar aquí", "scim.member.reactivated"}},
	} {
		bd := &bdDeEstado{otra: c.otra}
		h := New(store.New(nil).WithDatabase(bd), "https://id.sytue.eu", "")
		rutas := chi.NewRouter()
		rutas.Patch("/{id}", h.PatchUser)
		rutas.Put("/{id}", h.ReplaceUser)
		r := httptest.NewRequest(c.metodo, "/0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b", strings.NewReader(c.cuerpo))
		rr := httptest.NewRecorder()
		rutas.ServeHTTP(rr, r.WithContext(WithOrg(r.Context(), domain.Organization{ID: "6f1c9b8e-1d2a-4c3b-9e8f-7a6b5c4d3e2f"})))

		var out scimUser
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil || rr.Code != http.StatusOK || out.UserName != correoReal {
			t.Errorf("%s: %d %s; quiero 200 y el userName de verdad", c.nombre, rr.Code, rr.Body)
		}
		if !slices.Equal(bd.pasos, c.pasos) {
			t.Errorf("%s: %q; quiero %q", c.nombre, bd.pasos, c.pasos)
		}
	}
}

// Cambiar el `userName` a uno que ya es de otra cuenta es un 409, como al crear: con el 500
// Entra y Okta lo repetían sin fin y nadie veía por qué.
//
// VISTO EN ROJO (2026-12-22): antes de distinguirlo, «status=500; quiero 409».
func TestCambiarElCorreoAUnoOcupadoEsUnConflicto(t *testing.T) {
	rr := httptest.NewRecorder()
	scimErrEscritura(rr, fmt.Errorf("store: UpdateUser: %w", domain.ErrConflict), "error al actualizar usuario")
	if rr.Code != http.StatusConflict {
		t.Fatalf("status=%d; quiero 409", rr.Code)
	}
}
