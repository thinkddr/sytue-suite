// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// calendarioAbierto es el repositorio de Calendar de una cuenta en Matrix, con un evento.
type calendarioAbierto struct {
	api.CalendarData
	resumen string
}

func (calendarioAbierto) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "ana", Product: "calendar"}
}

func (calendarioAbierto) List(context.Context) ([]api.Calendar, error) {
	return []api.Calendar{{ID: "personal"}}, nil
}

func (c calendarioAbierto) Instances(_ context.Context, _ string, desde, _ time.Time) ([]api.Instance, error) {
	return []api.Instance{{Event: api.Event{ID: "e", Summary: c.resumen}, Start: desde, End: desde.Add(time.Hour)}}, nil
}

func abierto(t *testing.T, resumen string) *api.Calendars {
	t.Helper()
	c, err := api.NewCalendars("http://127.0.0.1:9", nil, nil).WithPrivateData(calendarioAbierto{resumen: resumen})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestLaAgendaDeOneEsLaDelCalendarioQueAbre: la tarjeta «Hoy» lee el calendario que One
// abre (por la API o, con la cuenta en Matrix, su repositorio), no uno fijo del servidor,
// que con la cuenta en Matrix enseñaba lo congelado. Hasta que lo abre, la agenda espera
// (no dice «no disponible» en el primer segundo); si no llega, no está disponible.
//
// VISTO EN ROJO con la agenda sin esperar al calendario («al abrirse el calendario:
// {Eventos:[] …}») y con quitar() quitando también el más nuevo («tras cambiar de
// cuenta: … el calendario de la cuenta no está abierto»).
func TestLaAgendaDeOneEsLaDelCalendarioQueAbre(t *testing.T) {
	a := NuevaAgendaDeLaSuite(nil)
	desde := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	hasta := desde.Add(24 * time.Hour)

	corto, parar := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer parar()
	if _, err := a.Dias(corto, desde, hasta, 6); !errors.Is(err, ErrSinCalendario) {
		t.Fatalf("sin calendario: %v", err)
	}

	// Una lectura en curso espera a que se abra.
	listo := make(chan api.AgendaDeHoy, 1)
	go func() {
		ctx, parar := context.WithTimeout(context.Background(), 2*time.Second)
		defer parar()
		hoy, _ := a.Dias(ctx, desde, hasta, 6)
		listo <- hoy
	}()
	time.Sleep(20 * time.Millisecond)
	quitar := a.PonerCalendario(abierto(t, "Revisión"))
	select {
	case hoy := <-listo:
		if len(hoy.Eventos) != 1 || hoy.Eventos[0].Resumen != "Revisión" {
			t.Fatalf("al abrirse el calendario: %+v", hoy)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("la agenda no se enteró de que se abrió el calendario")
	}

	// Otra cuenta abre el suyo; quitar el de antes no quita el nuevo.
	quitarOtro := a.PonerCalendario(abierto(t, "Otra cuenta"))
	quitar()
	breve, pararBreve := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer pararBreve()
	if hoy, err := a.Dias(breve, desde, hasta, 6); err != nil || len(hoy.Eventos) != 1 || hoy.Eventos[0].Resumen != "Otra cuenta" {
		t.Fatalf("tras cambiar de cuenta: %+v, %v", hoy, err)
	}
	quitarOtro()
	corto2, parar2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer parar2()
	if _, err := a.Dias(corto2, desde, hasta, 6); !errors.Is(err, ErrSinCalendario) {
		t.Fatalf("cerrado el calendario: %v", err)
	}
}
