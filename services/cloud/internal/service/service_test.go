// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cloud/internal/config"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
)

func TestDeploymentURL(t *testing.T) {
	s := &Service{cfg: config.Config{
		AppsDomain:    "apps.sytue.eu",
		PreviewDomain: "preview.sytue.eu",
	}}
	proj := domain.Project{Slug: "mi-app"}

	if got := s.DeploymentURL(proj, domain.TargetProduction, nil); got != "https://mi-app.apps.sytue.eu" {
		t.Fatalf("URL producción: %q", got)
	}
	pr := 12
	if got := s.DeploymentURL(proj, domain.TargetPreview, &pr); got != "https://mi-app-pr-12.preview.sytue.eu" {
		t.Fatalf("URL preview: %q", got)
	}
	// Preview sin número de PR cae a la URL de producción (defensa).
	if got := s.DeploymentURL(proj, domain.TargetPreview, nil); got != "https://mi-app.apps.sytue.eu" {
		t.Fatalf("URL preview sin PR: %q", got)
	}
}

// TestCancelarDejaRastro: quién paró un despliegue se ve en la auditoría, y uno que no se
// pudo cancelar no se apunta. Que pare también su compilación lo prueba el almacén, que
// es quien hace las dos cosas a la vez.
func TestCancelarDejaRastro(t *testing.T) {
	st := &fakeStore{}
	s := newTestService(st, nil)
	id := uuid.New()
	if err := s.CancelDeployment(tenantCtx(t), id); err != nil {
		t.Fatalf("cancelar: %v", err)
	}
	if len(st.audited) != 1 || st.audited[0].Action != "deploy.cancel" || st.audited[0].Resource != id.String() {
		t.Errorf("auditoría = %+v", st.audited)
	}
	st.cancelErr = domain.ErrInvalidState
	if err := s.CancelDeployment(tenantCtx(t), id); !errors.Is(err, domain.ErrInvalidState) || len(st.audited) != 1 {
		t.Errorf("uno ya terminado: %v, %d apuntes", err, len(st.audited))
	}
}
