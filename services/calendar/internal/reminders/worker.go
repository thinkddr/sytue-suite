// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package reminders implementa el worker de avisos de Sytue Calendar: drena
// periódicamente la cola calendar_reminders (disparos de VALARM ya precalculados
// por el store) y publica un evento de dominio `calendar.reminder.due` en el
// outbox (bus) por cada recordatorio vencido. Con la transacción ya confirmada entrega el
// aviso al Hub, que lo reparte a la campana y a los sistemas; si el Hub no contesta, el
// recordatorio vuelve a la cola y sale en el ciclo siguiente, hasta plazoDeEntrega.
package reminders

import (
	"context"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/validation"
	"git.sytue.eu/sytue/one/services/calendar/internal/store"
)

// channel y eventType identifican el aviso publicado (mismo canal lógico que el
// resto de eventos de Calendar).
const (
	channel events.Channel = "calendar"
	// eventType es el 2.º arg (string) de events.NewEvent, no un canal.
	eventType = "calendar.reminder.due"
)

// batchSize acota cuántos recordatorios se reclaman por transacción.
const batchSize = 200

const (
	// plazoDeEntrega es hasta cuándo se insiste con un aviso que el Hub no recoge: pasada
	// una hora, «empieza en 15 minutos» ya no le sirve a nadie.
	plazoDeEntrega = time.Hour
	// entreRepasos es cada cuánto se buscan series que se hayan quedado sin su siguiente
	// aviso (store.RepasarSeries), además de al arrancar.
	entreRepasos = 24 * time.Hour
)

// cola es lo que el worker necesita del store.
type cola interface {
	ClaimDueReminders(ctx context.Context, now time.Time, limit int, publish func(context.Context, pg.Querier, store.DueReminder) error) (int, error)
	DevolverRecordatorios(ctx context.Context, l []store.DueReminder) error
	RepasarSeries(ctx context.Context, now time.Time) (int, error)
}

// Worker drena la cola de recordatorios cada `interval`.
type Worker struct {
	store       cola
	interval    time.Duration
	hubNotifier *hubnotify.Client
	publicURL   string
}

// NewWorker construye el worker. Un interval <= 0 se normaliza a 1 minuto.
func NewWorker(st cola, interval time.Duration, notifier *hubnotify.Client, publicURL string) *Worker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Worker{
		store:       st,
		interval:    interval,
		hubNotifier: notifier,
		publicURL:   publicURL,
	}
}

// Run bloquea drenando la cola cada `interval` hasta que el contexto se cancele.
// El primer drenaje es inmediato (recupera lo vencido durante una caída).
func (w *Worker) Run(ctx context.Context) error {
	log.From(ctx).Info("worker de recordatorios iniciado", "interval", w.interval.String())
	w.drain(ctx)
	w.repasar(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	repaso := time.NewTicker(entreRepasos)
	defer repaso.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			w.drain(ctx)
		case <-repaso.C:
			w.repasar(ctx)
		}
	}
}

func (w *Worker) repasar(ctx context.Context) {
	n, err := w.store.RepasarSeries(ctx, time.Now())
	if err != nil {
		log.From(ctx).Warn("repasar las series sin aviso", "error", err)
		return
	}
	log.From(ctx).Info("series sin aviso repasadas", "series", n)
}

// drain reclama y publica lotes hasta vaciar los recordatorios vencidos.
func (w *Worker) drain(ctx context.Context) {
	for {
		var vencidos []store.DueReminder
		n, err := w.store.ClaimDueReminders(ctx, time.Now(), batchSize, func(ctx context.Context, q pg.Querier, r store.DueReminder) error {
			vencidos = append(vencidos, r)
			return w.publish(ctx, q, r)
		})
		if err != nil {
			log.From(ctx).Warn("drenaje de recordatorios falló", "error", err)
			return
		}
		if !w.entregar(ctx, vencidos) || n < batchSize {
			return // vaciado, o el Hub no contesta: se sigue en el próximo ciclo
		}
	}
}

// entregar manda al Hub lo ya marcado como disparado y devuelve a la cola lo que no ha
// llegado y todavía le sirve a alguien. Falso si hay que esperar al próximo ciclo.
func (w *Worker) entregar(ctx context.Context, vencidos []store.DueReminder) bool {
	if w.hubNotifier == nil {
		return true
	}
	var avisos []hubnotify.Notification
	var de []store.DueReminder
	for _, r := range vencidos {
		for _, para := range r.Para {
			n := Aviso(w.publicURL, r)
			n.Subject = para
			avisos, de = append(avisos, n), append(de, r)
		}
	}
	pendientes := w.hubNotifier.EntregarTodos(ctx, avisos)
	if len(pendientes) == 0 {
		return true
	}
	limite := time.Now().Add(-plazoDeEntrega)
	// Cada recordatorio vuelve una vez y con quienes faltan: a los que ya lo tienen no se
	// les repite. Los pendientes vienen en orden, así que los de uno van seguidos.
	var vuelven []store.DueReminder
	perdidos := 0
	for _, i := range pendientes {
		r := de[i]
		if !r.TriggerAt.After(limite) {
			perdidos++
			continue
		}
		if u := len(vuelven) - 1; u >= 0 && vuelven[u].ID == r.ID {
			vuelven[u].Para = append(vuelven[u].Para, avisos[i].Subject)
			continue
		}
		r.Para = []string{avisos[i].Subject}
		vuelven = append(vuelven, r)
	}
	if perdidos > 0 {
		log.From(ctx).Error("avisos perdidos: el Hub no los ha recogido a tiempo", "avisos", perdidos)
	}
	if len(vuelven) > 0 {
		// Aunque el servicio se esté apagando: es justo entonces cuando se perderían.
		ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancelar()
		if err := w.store.DevolverRecordatorios(ctx, vuelven); err != nil {
			log.From(ctx).Error("recordatorios sin entregar que no han vuelto a la cola", "error", err, "recordatorios", len(vuelven))
		}
	}
	return false
}

// publish escribe el aviso en el outbox usando la MISMA tx que marca el
// recordatorio como disparado (at-least-once: el aviso solo viaja si la tx hace
// commit). Uno por recordatorio, a nombre del dueño: ni el que él ya descartó, ni la copia
// de otra persona.
func (w *Worker) publish(ctx context.Context, q pg.Querier, r store.DueReminder) error {
	if r.Descartado || r.Copia {
		return nil
	}
	ev, err := events.NewEvent(channel, eventType, r.Tenant, map[string]any{
		"reminder_id": r.ID,
		"owner_sub":   r.OwnerSub,
		"event_id":    r.EventID,
		"uid":         r.UID,
		"summary":     r.Summary,
		"dtstart":     r.DTStart,
		"trigger_at":  r.TriggerAt,
		"action":      r.Action,
	})
	if err != nil {
		return err
	}
	return events.Publish(ctx, q, ev)
}

// maxLugar es cuánto del lugar viaja en el aviso: cabe una dirección entera, y no las
// instrucciones para llegar que algunos calendarios meten ahí.
const maxLugar = 120

// Aviso es el del Hub para un recordatorio vencido, dirigido a su dueño: a los demás que
// ven el calendario les va el mismo con su destinatario (entregar). La hora NO va escrita: aquí solo se
// sabe en UTC, y un «10:00» de otra zona es peor que ninguno. Viaja en `start` y cada
// cliente la pone en la suya; con `all_day` solo cuenta su fecha. Es la de la repetición
// que avisa, no la de la serie. `at` es cuándo tocaba: con el evento y el inicio
// identifica el aviso, para que el dispositivo que ya lo tenía programado no lo enseñe
// dos veces.
func Aviso(publicURL string, r store.DueReminder) hubnotify.Notification {
	title := "Recordatorio: " + r.Summary
	if strings.TrimSpace(r.Summary) == "" {
		title = "Recordatorio de evento"
	}
	params := map[string]string{
		"title": r.Summary,
		"start": r.DTStart.UTC().Format(time.RFC3339),
		"at":    r.TriggerAt.UTC().Format(time.RFC3339),
	}
	if r.AllDay {
		params["all_day"] = "1"
	}
	if lugar := strings.TrimSpace(r.Location); lugar != "" {
		params["location"] = validation.TruncateRunes(lugar, maxLugar)
	}
	return hubnotify.Notification{
		Tenant:  r.Tenant,
		Subject: r.OwnerSub,
		Source:  "calendar",
		Type:    eventType,
		Level:   "info",
		Title:   title,
		URL:     hubnotify.EnlaceEvento(publicURL, r.Tenant, r.EventID.String()),
		Params:  params,
	}
}
