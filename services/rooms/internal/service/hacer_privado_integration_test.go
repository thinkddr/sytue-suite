// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package service

import (
	"context"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/config"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// TestHacerPrivadoAvisaUnaSolaVez: pasar un canal a privado publica el evento que
// avisa a la sala y vuelve a autorizar sus suscripciones; repetirlo sobre un canal
// que ya es privado contesta lo mismo sin volver a avisar, para que un doble clic o
// dos admins a la vez no repitan el aviso en los clientes.
func TestHacerPrivadoAvisaUnaSolaVez(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	pub := &capturePub{}
	svc := New(config.Config{MaxMessageBytes: 4096, MessagePageSize: 50}, st, pub, nil)
	ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Subject: "alice", Tenant: "acme"})
	teams, err := svc.EnsureDefaultTeams(ctx, "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	ch, err := svc.CreateChannel(ctx, CreateChannelInput{TeamID: teams[0].ID, Name: "Proyecto", Kind: domain.ChannelPublic, Creator: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	pub.types = nil
	for range 2 {
		got, err := svc.MakeChannelPrivate(ctx, ch.ID, "alice")
		if err != nil || got.Kind != domain.ChannelPrivate {
			t.Fatalf("MakeChannelPrivate: kind=%q err=%v", got.Kind, err)
		}
	}
	avisos := 0
	for _, typ := range pub.types {
		if typ == EventChannelMadePrivate {
			avisos++
		}
	}
	if avisos != 1 {
		t.Fatalf("eventos %v: quiero un solo %s", pub.types, EventChannelMadePrivate)
	}
}
