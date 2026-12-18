// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/services/mail/internal/config"
	"git.sytue.eu/sytue/one/services/mail/internal/delivery"
)

// Cada variable de la cola llega al worker. Leerla y validarla no basta: el
// worker toma su propio defecto para lo que no recibe, y la diferencia no se ve
// hasta que un correo rebota antes (o después) de lo que dice la configuración.
//
// VISTO EN ROJO (2026-12-07), con main.go como estaba: QUEUE_RETRY_WINDOW=48h no
// llega al worker (RetryWindow 0s). Y otra vez sin pasarle las variables nuevas:
// recibe DelayNoticeAfter:0s MaxRecoveries:0 y Hostname vacío.
func TestLaColaRecibeTodaSuConfiguracion(t *testing.T) {
	hub := hubnotify.New("http://hub.invalid", "secreto")
	cfg := config.Config{
		Hostname:              "mx.sytue.eu",
		QueueWorkers:          3,
		QueueRetryWindow:      48 * time.Hour,
		QueueMaxAttempts:      20,
		QueueBaseBackoff:      10 * time.Second,
		QueuePollInterval:     5 * time.Second,
		QueueDelayNoticeAfter: 6 * time.Hour,
		QueueMaxRecoveries:    5,
	}
	quiero := delivery.QueueConfig{
		Workers:          3,
		RetryWindow:      48 * time.Hour,
		MaxAttempts:      20,
		BaseBackoff:      10 * time.Second,
		PollInterval:     5 * time.Second,
		HubNotifier:      hub,
		Hostname:         "mx.sytue.eu",
		DelayNoticeAfter: 6 * time.Hour,
		MaxRecoveries:    5,
	}
	if got := configDeLaCola(cfg, hub); got != quiero {
		t.Fatalf("QUEUE_RETRY_WINDOW=%v no llega al worker tal cual: recibe %+v; quiero %+v", cfg.QueueRetryWindow, got, quiero)
	}
}

// Al pararse, el servicio espera a que la cola termine antes de cerrar la base,
// pero no más que su plazo: una cola que ya terminó no hace esperar, y una que no
// termina no deja el proceso colgado.
//
// VISTO EN ROJO (2026-12-07), con esperarALaCola devolviendo true sin esperar: una
// cola que no ha terminado se da por terminada.
func TestLaParadaEsperaALaColaHastaSuPlazo(t *testing.T) {
	terminada := make(chan struct{})
	close(terminada)
	antes := time.Now()
	if !esperarALaCola(terminada, time.Minute) {
		t.Fatal("una cola que ya terminó no se da por terminada")
	}
	if espera := time.Since(antes); espera > 10*time.Second {
		t.Fatalf("una cola que ya terminó hace esperar %v", espera)
	}

	sigue := make(chan struct{})
	if esperarALaCola(sigue, 20*time.Millisecond) {
		t.Fatal("una cola que no ha terminado se da por terminada")
	}
	// Y un plazo ya vencido no espera nada.
	if esperarALaCola(sigue, -time.Second) {
		t.Fatal("con el plazo vencido, una cola que no ha terminado se da por terminada")
	}
}
