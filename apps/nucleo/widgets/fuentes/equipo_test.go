// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// salasDeEquipo son unas notas de Rooms y una cuenta de mensajería.
type salasDeEquipo struct{}

func (salasDeEquipo) Teams(context.Context) ([]api.RoomsTeam, error) {
	return []api.RoomsTeam{{ID: "local"}}, nil
}

func (salasDeEquipo) Channels(context.Context, string) ([]api.RoomsChannel, error) {
	return []api.RoomsChannel{
		{ID: "notas|1", Kind: "private", Name: "ideas", NotifyLevel: "all"},
		{ID: "slack|2", Kind: "private", Name: "despidos", NotifyLevel: "all"},
		{ID: "slack|3", Kind: "direct", Name: "Ana", NotifyLevel: "all"},
		{ID: "slack|4", Kind: "public", Name: "general", NotifyLevel: "all"},
	}, nil
}

func (salasDeEquipo) ExternalChannels(context.Context) ([]api.RoomsChannel, []api.RoomsUnread, error) {
	return nil, nil, nil
}

func (salasDeEquipo) Unread(context.Context, string) ([]api.RoomsUnread, error) {
	return []api.RoomsUnread{{ChannelID: "slack|4", Unread: 2}}, nil
}
func (salasDeEquipo) EsNota(canal string) bool { return canal == "notas|1" }

// Sin cuenta, Rooms enseña los canales públicos y las notas de la persona. Ni un canal
// privado de su trabajo ni con quién habla salen en la pantalla de inicio.
func TestRoomsSinCuentaEnsenaLasNotasYNoLosPrivadosDeUnaCuenta(t *testing.T) {
	f, ok := DeEquipo("rooms", Comunes{}, salasDeEquipo{}, "")
	if !ok {
		t.Fatal("sin fuente")
	}
	d, err := f(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Items) != 2 || d.Items[0].Title != "#general" || d.Items[1].Title != "#ideas" || d.Counters[0].Value != 2 {
		t.Fatalf("rooms sin cuenta: %+v", d)
	}
}

// One junta lo de hoy de los almacenes; sin Mail en el equipo no dice «0 sin leer», y si no
// se pueden leer conserva lo publicado.
func TestOneSinCuentaJuntaLoDeHoy(t *testing.T) {
	ahora := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	c := Comunes{Ahora: func() time.Time { return ahora }, Zona: func() *time.Location { return time.UTC }}
	hoy := Hoy{
		Eventos: []api.EventoDeHoy{
			{Resumen: "Cena", Inicio: ahora.Add(10 * time.Hour), Fin: ahora.Add(12 * time.Hour)},
			{Resumen: "Dentista", Inicio: ahora.Add(time.Hour), Fin: ahora.Add(2 * time.Hour), Lugar: "Centro"},
		},
		Recientes: []api.HubHit{{Source: "docs", Title: "Carta", Timestamp: &ahora}},
	}
	leer := func(got time.Time) (Hoy, error) {
		if !got.Equal(ahora) {
			t.Errorf("lee las %v", got)
		}
		return hoy, nil
	}
	d, err := HoyDeEquipo(c, leer)(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Counters) != 1 || d.Counters[0].Kind != "events" || d.Counters[0].Value != 2 || !d.SoloConLaApp {
		t.Errorf("sin Mail: %+v", d)
	}
	if len(d.Items) != 3 || d.Items[0].Title != "Dentista" || d.Items[0].Route != "/agenda?date=2026-12-29" || d.Items[2].Badge != "Docus" {
		t.Errorf("las filas: %+v", d.Items)
	}
	var sinLeer int64
	hoy.SinLeer = &sinLeer
	if d, _ := HoyDeEquipo(c, leer)(t.Context()); d.Counters[0].Kind != "unread" {
		t.Errorf("con Mail: %+v", d.Counters)
	}
	if d, err := HoyDeEquipo(c, func(time.Time) (Hoy, error) { return Hoy{}, errors.New("disco") })(t.Context()); err == nil || d.SoloConLaApp {
		t.Errorf("un fallo se publica: %+v, %v", d, err)
	}
}

func TestDeEquipoNoAdmiteLaFachadaDeOtroProducto(t *testing.T) {
	if f, ok := DeEquipo("mail", Comunes{}, api.NewPrivateDocs(), ""); ok || f != nil {
		t.Error("Mail lee de Docus")
	}
	if f, ok := DeEquipo("docs", Comunes{}, nil, ""); ok || f != nil {
		t.Error("una fuente sin datos")
	}
}
