// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

// CLOUD-18: el `state` de la conexión con GitHub lo emite el servidor, vale una vez y solo
// para quien lo pidió, en la organización en la que lo pidió.
func TestEstadoDeInstalacionDeGitHub(t *testing.T) {
	s, fs := conGitHub(t, &githubDePrueba{
		suyas: map[int64]string{999: "acme"}, lee: []string{"acme/web"}, llega: map[string]int64{"acme/web": 999},
	}, "https://github.com/acme/web")
	ctx := tenantCtx(t)
	vuelve := func(state, sub string) error {
		_, err := s.FinishGitHubInstall(ctx, GitHubReturn{State: state, Code: "c"}, sub)
		return err
	}

	state := empezar(t, s)
	if err := vuelve(state, "mallory"); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("otra persona canjea el state: %v", err)
	}
	// Se consumió aunque no valiera: ni la dueña puede reutilizarlo.
	if err := vuelve(state, "ana"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("state reutilizado: %v", err)
	}
	// La misma persona, con la sesión en otra de sus organizaciones.
	otra := tenancy.Into(ctx, tenancy.Tenant{Slug: "otra"})
	if _, err := s.FinishGitHubInstall(otra, GitHubReturn{State: empezar(t, s), Code: "c"}, "ana"); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("state de otra organización: %v", err)
	}
	if err := vuelve(uuid.NewString(), "ana"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("un id de proyecto como state: %v", err)
	}
	if fs.setInstallID != 0 {
		t.Fatalf("se ha ligado la %d", fs.setInstallID)
	}
	if err := vuelve(empezar(t, s), "ana"); err != nil || fs.setInstallID != 999 {
		t.Fatalf("canje legítimo: %v (ligada %d)", err, fs.setInstallID)
	}
}
