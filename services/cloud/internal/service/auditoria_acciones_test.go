// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// CLOUD-14: lo que cambia qué se ejecuta o quién entra deja rastro en la
// auditoría, sin el valor de los secretos.
func TestAccionesQueDejanRastro(t *testing.T) {
	fs := &fakeStore{}
	s := newTestService(fs, nil)
	ctx := tenantCtx(t)
	pid := uuid.New()

	if _, err := s.SetEnv(ctx, SetEnvInput{ProjectID: pid, Key: "API_KEY", Value: "muy-secreto", IsSecret: true}); err != nil {
		t.Fatalf("SetEnv: %v", err)
	}
	if err := s.DeleteEnv(ctx, uuid.New()); err != nil {
		t.Fatalf("DeleteEnv: %v", err)
	}
	cmd := "make release"
	if _, err := s.UpdateProject(ctx, pid, store.UpdateProjectRecord{ReleaseCommand: &cmd}); err != nil {
		t.Fatalf("UpdateProject: %v", err)
	}
	if _, err := s.AddDomain(ctx, pid, "tienda.example.eu"); err != nil {
		t.Fatalf("AddDomain: %v", err)
	}
	pol, err := s.CreateAlertPolicy(ctx, CreateAlertPolicyInput{Event: domain.AlertEventDeployFailed, ChannelURL: "https://avisos.example.eu/muy-secreto"})
	if err != nil {
		t.Fatalf("CreateAlertPolicy: %v", err)
	}
	apagada := false
	if _, err := s.UpdateAlertPolicy(ctx, pol.ID, store.UpdateAlertPolicyRecord{Enabled: &apagada}); err != nil {
		t.Fatalf("UpdateAlertPolicy: %v", err)
	}
	aviso := "https://avisos.example.eu/muy-secreto"
	if _, err := s.UpdateOrg(ctx, nil, &aviso); err != nil {
		t.Fatalf("UpdateOrg: %v", err)
	}
	s.AuditExec(ctx, pid, uuid.New(), -1)
	s.AuditExec(ctx, pid, uuid.New(), 90*time.Second)

	acciones := make([]string, 0, len(fs.audited))
	for _, a := range fs.audited {
		acciones = append(acciones, a.Action)
		if strings.Contains(fmt.Sprint(a.Detail), "muy-secreto") {
			t.Fatalf("el valor del secreto llegó a la auditoría: %+v", a)
		}
	}
	got := strings.Join(acciones, ",")
	for _, want := range []string{
		"env.set", "env.delete", "project.update", "domain.add", "exec.open", "exec.close",
		"alert.create", "alert.update", "org.update",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en la auditoría: %s", want, got)
		}
	}
}

// Lo borrado ya no se puede buscar por su id: la auditoría dice qué era. Y un límite de gasto,
// cuánto.
func TestLoBorradoDejaSuNombre(t *testing.T) {
	fs := &fakeStore{
		project: domain.Project{Slug: "tienda"},
		env:     domain.EnvVar{Key: "API_URL", Scope: domain.ScopePreview},
		apiTok:  domain.APIToken{Name: "ci"},
		svc:     domain.ManagedService{Kind: domain.ServicePostgres, Name: "principal"},
	}
	s := newTestService(fs, nil)
	ctx := tenantCtx(t)
	limite := 50.0
	for _, err := range []error{
		s.DeleteProject(ctx, uuid.New()), s.DeleteEnv(ctx, uuid.New()), s.RevokeAPIToken(ctx, uuid.New()), s.DeleteService(ctx, uuid.New()),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SetSpendLimit(ctx, &limite); err != nil {
		t.Fatal(err)
	}
	dicho := map[string]string{}
	for _, a := range fs.audited {
		dicho[a.Action] = fmt.Sprint(a.Resource, a.Detail)
	}
	for accion, quiero := range map[string]string{
		"project.delete": "tienda", "env.delete": "API_URL", "token.revoke": "ci", "service.delete": "principal",
		"billing.set_spend_limit": "50.00 EUR",
	} {
		if !strings.Contains(dicho[accion], quiero) {
			t.Errorf("%s = %q; falta %q", accion, dicho[accion], quiero)
		}
	}
}
