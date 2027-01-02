// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
)

// serviceGetter carga un servicio gestionado bajo RLS del tenant en contexto. Lo
// satisface *store.Store; en tests, un fake.
type serviceGetter interface {
	GetService(ctx context.Context, id uuid.UUID) (domain.ManagedService, error)
}

// Orders cumple lo que alguien pidió y no queda escrito en ninguna tabla: copiar o
// restaurar una base, ejecutar una tarea, retirar el certificado de un dominio o
// reiniciar en rodaje una app (service.OrderEvents).
//
// Van por el outbox y no por el NOTIFY que despierta al reconciliador: ese se pierde si el
// controlador se está reiniciando, y aquí no hay barrido que lo recupere. La copia que
// alguien pidió antes de tocar algo no se hacía, y en la pantalla constaba como pedida.
type Orders struct {
	Services    serviceGetter
	Platform    Platform
	Provisioner ServiceProvisioner
}

// orderMaxAge es lo que espera una orden a que el controlador vuelva. Más tarde ya no es
// lo que se pidió: una base restaurada dos horas después se lleva por delante esas horas.
const orderMaxAge = 15 * time.Minute

// Handle es el events.Handler de las órdenes. Un error devuelto se reintenta.
func (o Orders) Handle(ctx context.Context, ev events.Event) error {
	l := log.From(ctx).With("type", ev.Type, "tenant", ev.Tenant, "event_id", ev.ID)
	var in struct {
		Hostname     string    `json:"hostname"`
		ServiceID    uuid.UUID `json:"service_id"`
		Backup       string    `json:"backup"`
		DeploymentID uuid.UUID `json:"deployment_id"`
	}
	if err := json.Unmarshal(ev.Payload, &in); err != nil {
		l.Error("orden ilegible", "error", err)
		return nil
	}
	if ev.Type == service.EventDomainRemoved { // no caduca: el certificado sobra igual mañana
		if in.Hostname == "" {
			return nil
		}
		return o.Platform.RemoveDomainTLS(ctx, ev.Tenant, in.Hostname)
	}
	if age := time.Since(ev.CreatedAt); age > orderMaxAge {
		l.Error("orden caducada: no se ejecuta", "age", age.String(), "service_id", in.ServiceID, "deployment_id", in.DeploymentID)
		return nil
	}
	if ev.Type == service.EventAppRestart {
		if in.DeploymentID == uuid.Nil {
			l.Warn("orden de reinicio sin deployment_id")
			return nil
		}
		t, err := tenancy.New(ev.Tenant)
		if err != nil {
			l.Error("orden con tenant inválido", "error", err)
			return nil
		}
		return o.Platform.RestartApp(ctx, t.Namespace(), in.DeploymentID.String())
	}
	err := o.run(ctx, ev, in.ServiceID, in.Backup)
	// Repetir estas dos no las arregla, y una restauración que esperara a que acabase la
	// que ya está en marcha borraría lo escrito entre una y otra.
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrInvalidInput) {
		l.Warn("orden rechazada", "error", err, "service_id", in.ServiceID)
		return nil
	}
	return err
}

// run resuelve el servicio bajo el tenant DEL EVENTO (RLS: el id de otra organización da
// ErrNotFound en vez de disparar sobre su servicio) y ejecuta la orden.
func (o Orders) run(ctx context.Context, ev events.Event, id uuid.UUID, backup string) error {
	t, err := tenancy.New(ev.Tenant)
	if err != nil {
		return err
	}
	ctx = tenancy.Into(ctx, t)
	svc, err := o.Services.GetService(ctx, id)
	if err != nil {
		return err
	}
	if ev.Type == service.EventServiceRun { // qué tareas se pueden ejecutar lo dice quien sabe qué clonar
		return o.Provisioner.RunServiceNow(ctx, svc)
	}
	if svc.Kind != domain.ServicePostgres {
		return fmt.Errorf("%w: las copias son de una base de datos, no de %s", domain.ErrInvalidInput, svc.Kind)
	}
	switch ev.Type {
	case service.EventServiceRestore:
		return o.Provisioner.RestorePostgres(ctx, svc, backup)
	case service.EventServiceBackup:
		return o.Provisioner.BackupPostgresNow(ctx, svc)
	default:
		return fmt.Errorf("%w: %s no es una orden", domain.ErrInvalidInput, ev.Type)
	}
}
