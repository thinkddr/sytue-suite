// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
)

// fakeGetter simula el store: registra bajo qué tenant se resolvió el servicio
// (para probar el aislamiento) y devuelve el servicio/err configurados.
type fakeGetter struct {
	svc       domain.ManagedService
	err       error
	gotTenant string
	gotID     uuid.UUID
}

func (f *fakeGetter) GetService(ctx context.Context, id uuid.UUID) (domain.ManagedService, error) {
	f.gotTenant = tenancy.MustFrom(ctx).Slug
	f.gotID = id
	return f.svc, f.err
}

// restoreRecorder es un ServiceProvisioner fake: apunta lo que se le pide.
type restoreRecorder struct {
	did string
	err error
}

func (r *restoreRecorder) Provision(context.Context, domain.ManagedService) (ProvisionResult, error) {
	return ProvisionResult{}, nil
}
func (r *restoreRecorder) Deprovision(context.Context, domain.ManagedService) error { return nil }

func (r *restoreRecorder) RestorePostgres(_ context.Context, _ domain.ManagedService, backup string) error {
	r.did += "restore " + backup
	return r.err
}

func (r *restoreRecorder) RunServiceNow(context.Context, domain.ManagedService) error {
	r.did += "run"
	return r.err
}

func (r *restoreRecorder) BackupPostgresNow(context.Context, domain.ManagedService) error {
	r.did += "backup"
	return r.err
}

// certRecorder es la plataforma de Orders: apunta certificados retirados y apps reiniciadas.
type certRecorder struct {
	Platform
	did string
	err error
}

func (c *certRecorder) RemoveDomainTLS(_ context.Context, tenant, hostname string) error {
	c.did += tenant + "/" + hostname
	return nil
}

func (c *certRecorder) RestartApp(_ context.Context, namespace, deploymentID string) error {
	c.did += "restart " + namespace + "/" + deploymentID
	return c.err
}

func TestLasOrdenesSeCumplen(t *testing.T) {
	id, depID := uuid.New(), uuid.New()
	pg, tarea := domain.ServicePostgres, domain.ServiceCron
	for nombre, c := range map[string]struct {
		tipo    string
		tenant  string
		edad    time.Duration
		kind    domain.ServiceKind
		payload map[string]any
		getErr  error
		runErr  error
		platErr error
		quiero  string // lo que se ejecuta
		falla   bool   // y por tanto se reintenta
	}{
		"restaurar":                       {tipo: service.EventServiceRestore, kind: pg, quiero: "restore x.sql.gz"},
		"copiar":                          {tipo: service.EventServiceBackup, kind: pg, quiero: "backup"},
		"ejecutar":                        {tipo: service.EventServiceRun, kind: tarea, quiero: "run"},
		"dominio":                         {tipo: service.EventDomainRemoved, edad: 48 * time.Hour, quiero: "acme/www.acme.test"},
		"reiniciar app":                   {tipo: service.EventAppRestart, quiero: "restart tenant-acme/" + depID.String()},
		"reiniciar app tarde":             {tipo: service.EventAppRestart, edad: time.Hour},
		"reiniciar app sin deployment_id": {tipo: service.EventAppRestart, payload: map[string]any{}},
		"reiniciar app tenant inválido":   {tipo: service.EventAppRestart, tenant: "NO VALE!"},
		"reiniciar app fallo del clúster": {tipo: service.EventAppRestart, platErr: errors.New("timeout"), quiero: "restart tenant-acme/" + depID.String(), falla: true},
		"restaurar lo que no es una base": {tipo: service.EventServiceRestore, kind: domain.ServiceStorage},
		"copiar lo que no es una base":    {tipo: service.EventServiceBackup, kind: domain.ServiceStorage},
		"servicio de otra organización":   {tipo: service.EventServiceRestore, getErr: domain.ErrNotFound, falla: true},
		"el clúster no contesta":          {tipo: service.EventServiceBackup, kind: pg, runErr: errors.New("timeout"), quiero: "backup", falla: true},
		// La que está en marcha es la que vale: la segunda, al acabar aquella, borraría lo
		// escrito entre las dos.
		"ya hay una restauración": {tipo: service.EventServiceRestore, kind: pg, runErr: domain.ErrConflict, quiero: "restore x.sql.gz"},
		"restaurar tarde":         {tipo: service.EventServiceRestore, edad: time.Hour, kind: pg},
	} {
		t.Run(nombre, func(t *testing.T) {
			tenant := c.tenant
			if tenant == "" {
				tenant = "acme"
			}
			body := c.payload
			if body == nil {
				body = map[string]any{"service_id": id, "backup": "x.sql.gz", "hostname": "www.acme.test", "deployment_id": depID}
			}
			getter := &fakeGetter{svc: domain.ManagedService{ID: id, Tenant: tenant, Kind: c.kind}, err: c.getErr}
			rec, plat := &restoreRecorder{err: c.runErr}, &certRecorder{err: c.platErr}
			payload, _ := json.Marshal(body)
			err := Orders{Services: getter, Platform: plat, Provisioner: rec}.Handle(t.Context(), events.Event{
				Type: c.tipo, Tenant: tenant, Payload: payload, CreatedAt: time.Now().Add(-c.edad),
			})
			if (err != nil) != c.falla {
				t.Errorf("error = %v", err)
			}
			if got := rec.did + plat.did; got != c.quiero {
				t.Errorf("ha hecho %q, quiero %q", got, c.quiero)
			}
			// Se resuelve bajo el tenant DEL EVENTO, nunca sobre el servicio de otro.
			if c.quiero != "" && plat.did == "" && (getter.gotTenant != tenant || getter.gotID != id) {
				t.Errorf("GetService con %q, %v", getter.gotTenant, getter.gotID)
			}
			// Las órdenes de plataforma (dominio, reinicio) no consultan servicios gestionados.
			if plat.did != "" && getter.gotID != uuid.Nil {
				t.Errorf("no debía llamar a GetService, got %v", getter.gotID)
			}
		})
	}
}

// Lo que ve quien pidió el servicio es el motivo, sin la traza de un pánico ni direcciones
// de dentro del clúster.
func TestServiceFault(t *testing.T) {
	t.Parallel()
	for want, in := range map[string]error{
		"tamaño inválido": errors.New("tamaño inválido\ngoroutine 1 [running]"),
		"la plataforma no responde ahora mismo; se vuelve a intentar": fmt.Errorf("aplicar: %w",
			&net.OpError{Op: "dial", Net: "tcp", Err: errors.New("10.32.0.1:443: refused")}),
	} {
		if got := serviceFault(in); got != want {
			t.Errorf("serviceFault(%v) = %q; quiero %q", in, got, want)
		}
	}
}
