// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// Tests de integración de pasar un canal público a privado (MakeChannelPrivate)
// contra PostgreSQL real (pgtest): quién puede, qué pierde quien no es miembro, qué
// conservan los miembros, cómo queda la sala de Matrix y qué canales no se tocan.
package store_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// TestHacerPrivadoDejaFueraAQuienNoEsMiembro: alice (admin del canal) lo pasa a
// privado; bob, que se había unido, lo sigue viendo y escribiendo; carla, que solo lo
// leía por ser del equipo, deja de verlo, de encontrarlo en «explorar» y de poder
// unirse, y sale de la sala de Matrix. Un fallo de Matrix deshace la conversión.
func TestHacerPrivadoDejaFueraAQuienNoEsMiembro(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	ctx := tenantCtx("acme")

	tm, ch := seedTeamChannel(ctx, t, st, "alice", domain.ChannelPublic)
	if err := st.AddTeamMember(ctx, tm.ID, "alice", "bob", "Bob", domain.RoleMember); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTeamMember(ctx, tm.ID, "alice", "carla", "Carla", domain.RoleMember); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTeamMember(ctx, tm.ID, "alice", "dani", "Dani", domain.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := st.JoinChannel(ctx, ch.ID, "bob", "Bob"); err != nil {
		t.Fatal(err)
	}
	room := bindMatrix(ctx, t, st, ch.ID, "alice")
	gate := &matrixGate{}
	st.SetMatrixGate(gate)

	// Un miembro raso no decide. Quien no está en el canal tampoco, aunque administre
	// el equipo: decidiría a ciegas sobre una conversación que no sigue.
	for _, quien := range []string{"bob", "carla", "dani"} {
		if _, _, err := st.MakeChannelPrivate(ctx, ch.ID, quien); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("%s lo pasa a privado: err=%v, quiero ErrForbidden", quien, err)
		}
	}
	if len(gate.rooms) != 0 {
		t.Fatal("una conversión denegada llegó a Matrix")
	}

	// Si Matrix no puede echar a nadie, el canal sigue público: no hay un estado en
	// el que la suite diga «privado» y la sala siga abierta al equipo.
	gate.err = domain.ErrMatrixUnavailable
	if _, _, err := st.MakeChannelPrivate(ctx, ch.ID, "alice"); !errors.Is(err, domain.ErrMatrixUnavailable) {
		t.Fatalf("con Matrix caído: err=%v, quiero ErrMatrixUnavailable", err)
	}
	if got, err := st.GetChannel(ctx, ch.ID, "carla"); err != nil || got.Kind != domain.ChannelPublic {
		t.Fatalf("la conversión no se deshizo: kind=%q err=%v", got.Kind, err)
	}
	gate.err = nil

	got, cambiado, err := st.MakeChannelPrivate(ctx, ch.ID, "alice")
	if err != nil || !cambiado || got.Kind != domain.ChannelPrivate {
		t.Fatalf("MakeChannelPrivate: kind=%q cambiado=%v err=%v", got.Kind, cambiado, err)
	}
	last := len(gate.rooms) - 1
	if gate.rooms[last] != room || gate.readOnly[last] || gate.invite[last] {
		t.Fatalf("la sala no se reconcilió como un canal vivo: %+v", gate)
	}
	if m := gate.members[last]; !slices.Contains(m, "alice") || !slices.Contains(m, "bob") || slices.Contains(m, "carla") || slices.Contains(m, "dani") {
		t.Fatalf("la sala de Matrix se queda con %v; quiero solo a los miembros del canal", m)
	}

	if _, err := st.GetChannel(ctx, ch.ID, "bob"); err != nil {
		t.Fatalf("bob es miembro y lo pierde: %v", err)
	}
	if !enLista(t, mustList(ctx, t, st, tm.ID, "bob"), ch.ID.String()) {
		t.Fatal("el canal desaparece de la barra de un miembro")
	}
	if _, err := st.GetChannel(ctx, ch.ID, "carla"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("carla sigue leyéndolo: err=%v, quiero ErrForbidden", err)
	}
	if _, err := st.JoinChannel(ctx, ch.ID, "carla", "Carla"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("carla puede unirse a un privado: err=%v", err)
	}
	joinable, err := st.ListJoinableChannels(ctx, tm.ID, "carla", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if enLista(t, joinable, ch.ID.String()) {
		t.Fatal("el canal privado sigue en «explorar» para quien no es miembro")
	}

	// Ya es privado: pedirlo otra vez no es un error ni vuelve a Matrix.
	n := len(gate.rooms)
	if _, cambiado, err := st.MakeChannelPrivate(ctx, ch.ID, "alice"); err != nil || cambiado {
		t.Fatalf("segunda vez: cambiado=%v err=%v", cambiado, err)
	}
	if len(gate.rooms) != n {
		t.Fatal("repetir la conversión volvió a reconciliar la sala")
	}
}

// TestHacerPrivadoNoTocaPorDefectoNiDirectos: los canales por defecto del equipo
// siguen públicos (todo el que llega entra en ellos), un directo ya es de dos y un
// canal que no existe es un 404.
func TestHacerPrivadoNoTocaPorDefectoNiDirectos(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	ctx := tenantCtx("acme")

	tm, _ := seedTeamChannel(ctx, t, st, "alice", domain.ChannelPublic)
	if err := st.AddTeamMember(ctx, tm.ID, "alice", "bob", "Bob", domain.RoleMember); err != nil {
		t.Fatal(err)
	}
	var general domain.Channel
	for _, c := range mustList(ctx, t, st, tm.ID, "alice") {
		if c.Slug == "general" {
			general = c
		}
	}
	if general.ID == uuid.Nil {
		t.Fatal("el equipo no tiene #general")
	}
	if _, _, err := st.MakeChannelPrivate(ctx, general.ID, "alice"); !errors.Is(err, domain.ErrDefaultChannel) || !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("#general a privado: err=%v, quiero ErrDefaultChannel", err)
	}
	dm, err := st.OpenDirect(ctx, tm.ID, "alice", "bob")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MakeChannelPrivate(ctx, dm.ID, "alice"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("un directo a privado: err=%v, quiero ErrForbidden", err)
	}
	if _, _, err := st.MakeChannelPrivate(ctx, uuid.New(), "alice"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("canal inexistente: err=%v, quiero ErrNotFound", err)
	}
}
