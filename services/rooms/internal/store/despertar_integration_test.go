// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// A quién despierta la app de iOS un mensaje nuevo, contra PostgreSQL real: a quien le
// cambia el contador del widget de Rooms (api.PendientesRooms), que NO es a quien avisa
// el Web Push. Un canal con el nivel por defecto suma todo lo no leído aunque no
// mencione a nadie; con «menciones», solo lo que le menciona (o a todo el canal); y
// silenciado, nada.
package store_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

func TestDespertablesSonLosDelContadorDelWidget(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	ctx := tenantCtx("acme")
	tm, ch := seedTeamChannel(ctx, t, st, "alice", domain.ChannelPublic)
	if err := st.AddTeamMember(ctx, tm.ID, "alice", "bob", "Bob", domain.RoleMember); err != nil {
		t.Fatalf("AddTeamMember bob: %v", err)
	}
	if _, err := st.JoinChannel(ctx, ch.ID, "bob", "Bob"); err != nil {
		t.Fatalf("JoinChannel bob: %v", err)
	}

	despertables := func(menciones []string, todos bool) []string {
		t.Helper()
		q, err := st.DespertablesForMessage(ctx, ch.ID, "alice", menciones, todos)
		if err != nil {
			t.Fatalf("DespertablesForMessage: %v", err)
		}
		return q
	}

	// alice menciona a bob: solo bob, y el autor nunca, aunque se mencione.
	if q := despertables([]string{"bob", "alice"}, false); !slices.Equal(q, []string{"bob"}) {
		t.Fatalf("mención: %v, quiero solo bob", q)
	}
	// Sin mención, en un canal con el nivel por defecto, el contador de bob se mueve:
	// se le despierta, aunque el Web Push no le avise.
	if q := despertables(nil, false); !slices.Equal(q, []string{"bob"}) {
		t.Fatalf("sin mención, nivel por defecto: %v, quiero bob", q)
	}
	if w, _ := st.PushTargetsForMessage(ctx, ch.ID, "alice", nil); len(w) != 0 {
		t.Fatalf("el Web Push sin mención en un canal público avisa a %v", w)
	}

	// Con «menciones», solo lo que le menciona a él o a todo el canal.
	menciones := domain.NotifyLevelMentions
	if _, err := st.SetChannelPref(ctx, ch.ID, "bob", "Bob", nil, nil, &menciones); err != nil {
		t.Fatalf("SetChannelPref mentions: %v", err)
	}
	if q := despertables(nil, false); len(q) != 0 {
		t.Fatalf("«menciones» sin mención: %v, quiero nadie", q)
	}
	if q := despertables([]string{"bob"}, false); !slices.Equal(q, []string{"bob"}) {
		t.Fatalf("«menciones» con @bob: %v, quiero bob", q)
	}
	if q := despertables(nil, true); !slices.Equal(q, []string{"bob"}) {
		t.Fatalf("«menciones» con @channel: %v, quiero bob", q)
	}

	// Silenciado no suma: no se despierta ni con mención.
	none := domain.NotifyLevelNone
	if _, err := st.SetChannelPref(ctx, ch.ID, "bob", "Bob", nil, nil, &none); err != nil {
		t.Fatalf("SetChannelPref none: %v", err)
	}
	if q := despertables([]string{"bob"}, true); len(q) != 0 {
		t.Fatalf("silenciado: %v, quiero nadie", q)
	}
}

// Borrar un mensaje baja el contador del widget de quien no lo había leído, y solo de
// esos: a quien ya lo leyó no le contaba. Con «menciones», solo si le mencionaba; el
// autor, nunca. Visto en rojo quitando la condición de `read_state` (despertaba a carol,
// que ya lo había leído) y la de `deleted_at` (un mensaje vivo despertaba).
func TestDespertablesPorBorradoSonQuienesNoLoHabianLeido(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	ctx := tenantCtx("acme")
	tm, ch := seedTeamChannel(ctx, t, st, "alice", domain.ChannelPublic)
	for _, p := range []string{"bob", "carol", "dani"} {
		if err := st.AddTeamMember(ctx, tm.ID, "alice", p, p, domain.RoleMember); err != nil {
			t.Fatalf("AddTeamMember %s: %v", p, err)
		}
		if _, err := st.JoinChannel(ctx, ch.ID, p, p); err != nil {
			t.Fatalf("JoinChannel %s: %v", p, err)
		}
	}
	menciones := domain.NotifyLevelMentions
	if _, err := st.SetChannelPref(ctx, ch.ID, "dani", "dani", nil, nil, &menciones); err != nil {
		t.Fatalf("SetChannelPref dani: %v", err)
	}
	publicar := func(cuerpo string, mencionados ...string) domain.Message {
		t.Helper()
		m, err := st.CreateMessage(ctx, store.NewMessageRecord{
			ChannelID: ch.ID, AuthorSub: "alice", AuthorName: "Alice", Body: cuerpo, Mentions: mencionados,
		})
		if err != nil {
			t.Fatalf("CreateMessage: %v", err)
		}
		return m
	}
	despertables := func(id uuid.UUID) []string {
		t.Helper()
		q, err := st.DespertablesPorBorrado(ctx, id)
		if err != nil {
			t.Fatalf("DespertablesPorBorrado: %v", err)
		}
		return q
	}

	m := publicar("sin mención")
	// Carol lo lee; bob no; dani, con «menciones», no cuenta lo que no le menciona.
	if err := st.MarkRead(ctx, ch.ID, "carol", &m.ID); err != nil {
		t.Fatalf("MarkRead carol: %v", err)
	}
	// Vivo todavía: nadie (el borrado aún no ha pasado).
	if q := despertables(m.ID); len(q) != 0 {
		t.Errorf("mensaje vivo: %v, quiero nadie", q)
	}
	if _, err := st.DeleteMessage(ctx, m.ID, "alice"); err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	if q := despertables(m.ID); !slices.Equal(q, []string{"bob"}) {
		t.Errorf("borrado sin mención: %v, quiero solo bob", q)
	}

	// Con mención a dani, a dani también le contaba, y va primero.
	m2 := publicar("@dani mira", "dani")
	if _, err := st.DeleteMessage(ctx, m2.ID, "alice"); err != nil {
		t.Fatalf("DeleteMessage m2: %v", err)
	}
	if q := despertables(m2.ID); !slices.Equal(q, []string{"dani", "bob", "carol"}) {
		t.Errorf("borrado con mención: %v, quiero dani, bob y carol", q)
	}
}
