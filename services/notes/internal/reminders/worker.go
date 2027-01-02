// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package reminders es el worker de recordatorios de Sytue Notepads: cada `interval`
// vacía la cola de lo vencido (el store la reclama con FOR UPDATE SKIP LOCKED en todas
// las organizaciones) y avisa a cada persona en el Hub con el enlace a su nota. Tiene
// la forma del de Calendar (`services/calendar/internal/reminders`).
//
// El aviso llega a la campana y, en el teléfono, por el flujo del Hub mientras la app
// está abierta: no hay alarma del sistema, y la interfaz no la promete.
package reminders

import (
	"context"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/notes/internal/store"
)

// Lote es cuántos se reclaman por transacción.
const Lote = 200

// Tipos de aviso: con título, y sin él (nota cifrada o sin título), que no puede decir
// de qué nota se trata. Los dos tienen su `notifications.kind.*` en el catálogo común.
const (
	TipoAviso       = "notes.reminder.due"
	TipoAvisoSinNom = "notes.reminder.untitled"
)

// Reclamador es lo que el worker necesita del store.
type Reclamador interface {
	ReclamarRecordatorios(ctx context.Context, ahora time.Time, limite int, avisar func(store.RecordatorioVencido)) (int, error)
}

// Worker vacía la cola cada `interval`.
type Worker struct {
	st        Reclamador
	interval  time.Duration
	hub       *hubnotify.Client
	publicURL string
	ahora     func() time.Time
	// pendientes son los avisos que el Hub no aceptó: se reintentan en cada ciclo.
	//
	// ponytail: en memoria. Reclamarlo ya reprograma lo que repite, así que devolverlo a
	// la cola pediría otra columna; si el proceso muere con el Hub caído, se pierden.
	pendientes []store.RecordatorioVencido
}

// margenAtrasado es hasta cuándo se reintenta un aviso: más tarde ya no recuerda nada.
const margenAtrasado = time.Hour

// NewWorker construye el worker. Un interval <= 0 se normaliza a un minuto.
func NewWorker(st Reclamador, interval time.Duration, hub *hubnotify.Client, publicURL string) *Worker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Worker{
		st: st, interval: interval, hub: hub, publicURL: publicURL,
		ahora: time.Now,
	}
}

// Run vacía la cola cada `interval` hasta que se cancele el contexto. El primer ciclo
// es inmediato: lo vencido durante una caída se avisa al arrancar.
func (w *Worker) Run(ctx context.Context) error {
	log.From(ctx).Info("worker de recordatorios de notas iniciado", "interval", w.interval.String())
	w.Vaciar(ctx)
	tic := time.NewTicker(w.interval)
	defer tic.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tic.C:
			w.Vaciar(ctx)
		}
	}
}

// Vaciar reclama lotes hasta que no quede nada vencido, y reintenta lo que el Hub no
// aceptó en el ciclo anterior.
//
// Se avisa DESPUÉS de confirmar la transacción: con el envío dentro, un Hub lento la
// alargaba y una que no confirmaba había avisado ya de algo que volvía a salir.
func (w *Worker) Vaciar(ctx context.Context) {
	previos := w.pendientes
	w.pendientes = nil
	w.entregar(ctx, previos)
	for {
		var lote []store.RecordatorioVencido
		n, err := w.st.ReclamarRecordatorios(ctx, w.ahora(), Lote, func(v store.RecordatorioVencido) { lote = append(lote, v) })
		if err != nil {
			log.From(ctx).Warn("vaciar recordatorios de notas", "error", err)
			return
		}
		w.entregar(ctx, lote)
		if n < Lote {
			return
		}
	}
}

// Aviso es el aviso de un recordatorio vencido. La hora viaja en `start` y no escrita:
// aquí solo se sabe en UTC, y cada cliente la pone en su zona.
func Aviso(publicURL string, v store.RecordatorioVencido) hubnotify.Notification {
	n := hubnotify.Notification{
		Tenant: v.Tenant, Subject: v.OwnerSub, Source: "notes", Type: TipoAvisoSinNom, Level: "info",
		// El respaldo de quien no tenga la clave en su catálogo.
		Title:  "Recordatorio de nota",
		URL:    hubnotify.EnlaceNota(publicURL, v.Tenant, v.NotebookID.String(), v.NoteID.String()),
		Params: map[string]string{"start": v.DueAt.UTC().Format(time.RFC3339)},
	}
	// Quien la lee solo porque se la compartieron no ve su cuaderno: se abre en
	// «Compartido conmigo».
	if v.SoloCompartida {
		n.URL = hubnotify.EnlaceNotaCompartida(publicURL, v.Tenant, v.NoteID.String())
	}
	if v.Title != "" {
		n.Type, n.Title = TipoAviso, hubnotify.RecortarTitulo("Recordatorio: "+v.Title)
		n.Params["title"] = hubnotify.RecortarTitulo(v.Title)
	}
	return n
}

// entregar manda los avisos al Hub y deja en pendientes los que no han llegado y aún
// tienen margen.
func (w *Worker) entregar(ctx context.Context, lote []store.RecordatorioVencido) {
	lote = slices.DeleteFunc(lote, func(v store.RecordatorioVencido) bool { return v.OwnerSub == "" })
	if w.hub == nil || len(lote) == 0 {
		return
	}
	avisos := make([]hubnotify.Notification, len(lote))
	for i, v := range lote {
		avisos[i] = Aviso(w.publicURL, v)
	}
	perdidos := 0
	for _, i := range w.hub.EntregarTodos(ctx, avisos) {
		if w.ahora().Sub(lote[i].DueAt) < margenAtrasado {
			w.pendientes = append(w.pendientes, lote[i])
		} else {
			perdidos++
		}
	}
	if perdidos > 0 {
		log.From(ctx).Warn("recordatorios de notas sin entregar al Hub", "perdidos", perdidos)
	}
}
