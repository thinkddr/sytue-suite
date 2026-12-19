// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package log

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type memoriaSink struct {
	mu    sync.Mutex
	lotes [][]Entry
}

func (m *memoriaSink) Write(_ context.Context, batch []Entry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lotes = append(m.lotes, batch)
	return nil
}

func (m *memoriaSink) todas() []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Entry
	for _, l := range m.lotes {
		out = append(out, l...)
	}
	return out
}

// TestCaptureHandlerMultiHandlerYVolcadoPeriodico comprueba que la composición
// con slog.NewMultiHandler propaga atributos/grupos a stdout y al sumidero,
// respeta el nivel del handler interior, filtra info y vuelca al cumplirse el
// intervalo periódico sin esperar tiempo real (testing/synctest).
func TestCaptureHandlerMultiHandlerYVolcadoPeriodico(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var salida bytes.Buffer
		sink := &memoriaSink{}
		ref := &SinkRef{}
		ref.Set(sink)

		base := slog.NewJSONHandler(&salida, &slog.HandlerOptions{Level: slog.LevelInfo})
		h, parar := NewCaptureHandler(base, ref, "drive")
		defer parar(context.Background())

		l := slog.New(h).With("tenant", "acme").WithGroup("http")
		l.Info("peticion normal", "ruta", "/healthz")
		l.Warn("cuota casi llena", "pct", 92)
		l.Error("fallo de disco", "codigo", 507)

		// Antes del intervalo no hay volcado todavía (el lote no llega a loteMax).
		synctest.Wait()
		if got := sink.todas(); len(got) != 0 {
			t.Fatalf("volcado prematuro: %+v", got)
		}

		// Al avanzar el reloj virtual el intervalo de volcado, salen warn y error (no info).
		time.Sleep(intervaloVolcado)
		synctest.Wait()

		got := sink.todas()
		if len(got) != 2 {
			t.Fatalf("capturadas %d entradas, quiero 2: %+v", len(got), got)
		}
		if got[0].Level != "WARN" || got[0].Service != "drive" || got[0].Message != "cuota casi llena" {
			t.Fatalf("primera entrada inesperada: %+v", got[0])
		}
		if got[0].Attrs["tenant"] != "acme" || got[0].Attrs["http.pct"] != "92" {
			t.Fatalf("atributos no propagados: %+v", got[0].Attrs)
		}
		if got[1].Level != "ERROR" || got[1].Message != "fallo de disco" || got[1].Attrs["http.codigo"] != "507" {
			t.Fatalf("segunda entrada inesperada: %+v", got[1])
		}
		// Y stdout recibió las tres líneas, incluida info.
		if n := strings.Count(salida.String(), "\n"); n != 3 {
			t.Fatalf("stdout tiene %d líneas, quiero 3:\n%s", n, salida.String())
		}
	})
}

// TestCaptureHandlerRespetaNivelInterior verifica que si el handler interior
// está en ERROR, los WARN tampoco se capturan al sumidero.
func TestCaptureHandlerRespetaNivelInterior(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var salida bytes.Buffer
		sink := &memoriaSink{}
		ref := &SinkRef{}
		ref.Set(sink)

		base := slog.NewJSONHandler(&salida, &slog.HandlerOptions{Level: slog.LevelError})
		h, parar := NewCaptureHandler(base, ref, "mail")

		l := slog.New(h)
		l.Warn("ignorado")
		l.Error("capturado")

		parar(context.Background())

		got := sink.todas()
		if len(got) != 1 || got[0].Message != "capturado" {
			t.Fatalf("entradas=%+v; quería solo el ERROR", got)
		}
	})
}
