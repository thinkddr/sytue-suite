// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// reintentarHastaRendirse recorre los reintentos de una fila que falla en
// temporal cada vez, intentándolo justo a su hora: devuelve cuándo se rinde y
// tras cuántos intentos, y la espera más larga entre dos.
func reintentarHastaRendirse(t *testing.T, q *QueueWorker, encolada time.Time) (rinde time.Time, intentos int, esperaMax time.Duration) {
	t.Helper()
	it := domain.OutboundMessage{CreatedAt: encolada}
	ahora := encolada
	for {
		cuando, rendirse := q.siguienteIntento(it, ahora)
		if rendirse {
			return ahora, it.Attempts + 1, esperaMax
		}
		if !cuando.After(ahora) {
			t.Fatalf("intento %d: el siguiente (%v) no va después de este (%v)", it.Attempts+1, cuando, ahora)
		}
		esperaMax = max(esperaMax, cuando.Sub(ahora))
		it.Attempts++
		ahora = cuando
		if it.Attempts > 100_000 {
			t.Fatal("no se rinde nunca")
		}
	}
}

// Un aplazamiento temporal (4xx) se reintenta hasta el plazo, cinco días desde
// que se encoló, como un MTA de fuera (RFC 5321 §4.5.4.1), y no un número fijo
// de intentos. Es lo que necesita el correo interno: nuestro MX aplaza (450
// 4.2.1) a quien tiene que pasar a la bóveda, y el aviso que recibe esa persona
// le dice que tiene unos días.
//
// VISTO EN ROJO (2026-12-06), con la regla de antes a mano (rendirse al octavo
// intento): rebota a 1h5m0.263773373s de encolarse, tras 8 intentos; quiero justo
// al vencer el plazo, 120h0m0s.
func TestUnAplazamientoSeReintentaHastaElPlazo(t *testing.T) {
	const base = 30 * time.Second
	q := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: base})
	encolada := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)

	rinde, intentos, esperaMax := reintentarHastaRendirse(t, q, encolada)
	if got := rinde.Sub(encolada); got != PlazoDeReintentos {
		t.Fatalf("rebota a %v de encolarse, tras %d intentos; quiero justo al vencer el plazo, %v", got, intentos, PlazoDeReintentos)
	}
	// El backoff sigue siendo el de siempre, con su tope (base*64 + el jitter).
	if tope := base<<6 + base; esperaMax > tope {
		t.Fatalf("la espera más larga entre dos intentos es %v; el tope es %v", esperaMax, tope)
	}

	// Con otro plazo configurado (QUEUE_RETRY_WINDOW), ese.
	q = NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: base, RetryWindow: 2 * time.Hour})
	if rinde, intentos, _ := reintentarHastaRendirse(t, q, encolada); rinde.Sub(encolada) != 2*time.Hour {
		t.Fatalf("con plazo de 2h rebota a %v, tras %d intentos", rinde.Sub(encolada), intentos)
	}
}

// Quien fijó QUEUE_MAX_ATTEMPTS lo conserva: rebota lo que llegue antes, el tope
// o el plazo. Pero si el tope corta antes que el plazo, el worker lo dice al
// arrancar, porque con el 8 de antes vuelve el rebote a la hora y media.
//
// VISTO EN ROJO (2026-12-06), quitando a mano el tope de siguienteIntento: con
// QUEUE_MAX_ATTEMPTS=8 rebota tras 230 intentos; quiero 8. Y dando la vuelta a
// la condición del aviso: un tope que corta antes que el plazo no se avisa al
// arrancar.
func TestUnTopeDeIntentosFijadoSeRespetaYSeAvisa(t *testing.T) {
	var registro bytes.Buffer
	q := NewQueueWorker(nil, nil, nil, slog.New(slog.NewTextHandler(&registro, nil)),
		QueueConfig{BaseBackoff: 30 * time.Second, MaxAttempts: 8})
	encolada := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)

	if _, intentos, _ := reintentarHastaRendirse(t, q, encolada); intentos != 8 {
		t.Fatalf("con QUEUE_MAX_ATTEMPTS=8 rebota tras %d intentos; quiero 8", intentos)
	}
	if !strings.Contains(registro.String(), "QUEUE_MAX_ATTEMPTS corta los reintentos") {
		t.Fatalf("un tope que corta antes que el plazo no se avisa al arrancar:\n%s", registro.String())
	}

	// Un tope que no corta antes que el plazo no merece aviso.
	registro.Reset()
	NewQueueWorker(nil, nil, nil, slog.New(slog.NewTextHandler(&registro, nil)),
		QueueConfig{BaseBackoff: 30 * time.Second, MaxAttempts: 100_000})
	if registro.Len() != 0 {
		t.Fatalf("aviso sin motivo:\n%s", registro.String())
	}
}
