// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
)

// buzonConRotos tiene un mensaje, una carpeta, una etiqueta y una regla buenos, y nueve cosas
// que no se pueden leer, cada una por lo suyo.
func buzonConRotos(t *testing.T) (*fixture, string) {
	t.Helper()
	f := setup(t, true)
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	for _, id := range []string{"bueno", "perdido", "danado", "partido", "rajado"} {
		if err := f.recibir(t, id, "inbox", "From: ana@example.eu", "Subject: "+id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.repo.CreateLabel(t.Context(), "Casa", "blue"); err != nil {
		t.Fatal(err)
	}
	f.regla(t, api.MailFilter{Name: "facturas", MatchSubject: "factura", MoveTo: facturas})
	f.crypto.seed(t, "message", "raro", "esto no es un mensaje")
	f.crypto.seed(t, "mailbox", "rara", "esto no es una carpeta")
	f.crypto.seed(t, "label", "rara", map[string]any{"id": "otra", "name": "Rara"})
	f.crypto.seed(t, "filter", "rara", []int{1})
	f.crypto.seed(t, "a/b", "x", map[string]any{})
	// Dos dispositivos cambiaron estos dos a la vez, y lo que escribió uno no se puede leer:
	// no se enseña lo del otro como si fuera todo.
	antes, _ := f.cabeza(t, "message", "partido")
	f.bifurcar(t, "message", "partido", map[string]any{"subject": "a medias"})
	f.crypto.seed(t, "message", "partido", "roto", antes)
	antes, raw := f.cabeza(t, "message", "rajado")
	f.crypto.seed(t, "message", "rajado", "roto", antes)
	f.crypto.seed(t, "message", "rajado", json.RawMessage(raw), antes)
	f.repo.Close()
	f.repo = otroDispositivo(t, f)
	f.crypto.alLeer = func(l lecturaFixture) error {
		switch l.Objeto {
		case objectID("message", "perdido"):
			return &api.Error{Status: http.StatusNotFound}
		case objectID("message", "danado"):
			return pqc.ErrEnvelope
		}
		return nil
	}
	return f, facturas
}

func nombresDe[T any](valores []T, nombre func(T) string) []string {
	out := make([]string, 0, len(valores))
	for _, valor := range valores {
		out = append(out, nombre(valor))
	}
	slices.Sort(out)
	return out
}

// VISTO EN ROJO (2026-12-24), con cualquiera de los nueve por separado: «mail: invalid private
// mailbox record» al listar las carpetas, y ni un mensaje en pantalla.
func TestLoQueNoSePuedeLeerSeApartaYElRestoAbre(t *testing.T) {
	t.Parallel()
	f, facturas := buzonConRotos(t)
	ctx := t.Context()
	carpetas, err := f.repo.Mailboxes(ctx)
	if err != nil {
		t.Fatal("el buzón no abre:", err)
	}
	if n := nombresDe(carpetas, func(b api.Mailbox) string { return b.Name }); !slices.Contains(n, "Facturas") || slices.Contains(n, "") {
		t.Fatalf("carpetas: %q", n)
	}
	mensajes, _, err := f.repo.Messages(ctx, "inbox", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if n := nombresDe(mensajes, func(m api.MailMessage) string { return m.ID }); !slices.Contains(n, "bueno") || slices.Contains(n, "perdido") || slices.Contains(n, "danado") || slices.Contains(n, "partido") || slices.Contains(n, "rajado") {
		t.Fatalf("mensajes: %q", n)
	}
	if hallados, err := f.repo.Search(ctx, "bueno", 0, 10); err != nil || len(hallados) != 1 {
		t.Fatal("buscar:", hallados, err)
	}
	if etiquetas, err := f.repo.Labels(ctx); err != nil || len(etiquetas) != 1 {
		t.Fatal("etiquetas:", etiquetas, err)
	}
	if reglas, err := f.repo.Filters(ctx); err != nil || len(reglas) != 1 {
		t.Fatal("reglas:", reglas, err)
	}
	if _, err := f.repo.Changes(ctx, "de antes"); err != nil {
		t.Fatal("cambios:", err)
	}
	if n, err := f.repo.Ilegibles(ctx); err != nil || n != 9 {
		t.Fatalf("dice que no se pueden leer %d de 9: %v", n, err)
	}

	// Y se sigue trabajando: recibir (con su regla), marcar, crear una carpeta y borrar otra.
	escritos := len(f.crypto.records)
	if err := f.recibir(t, "nuevo", "inbox", "From: ana@example.eu", "Subject: Factura"); err != nil {
		t.Fatal("no se recibe:", err)
	}
	if m := f.mensaje(t, "nuevo"); m.MailboxID != facturas {
		t.Fatalf("la regla buena no se aplicó: %+v", m)
	}
	if err := f.repo.SetFlagMany(ctx, []string{"bueno"}, api.MailFlagSeen, true); err != nil {
		t.Fatal(err)
	}
	viajes := f.carpeta(t, "Viajes")
	if rechazo, err := f.repo.DeleteMailbox(ctx, viajes); err != nil || rechazo != "" {
		t.Fatal(rechazo, err)
	}
	if len(f.crypto.records) <= escritos {
		t.Fatal("no se escribió nada")
	}

	// Nada se escribió encima de lo que no se puede leer: una versión que lo entienda lo verá.
	s, err := storage.LoadAtomicCatalog(ctx, f.crypto, testScope)
	if err != nil {
		t.Fatal(err)
	}
	for objeto, quiero := range map[string]int{objectID("message", "raro"): 1, objectID("message", "perdido"): 1, objectID("message", "danado"): 1, objectID("message", "partido"): 2, objectID("message", "rajado"): 2, objectID("mailbox", "rara"): 1, objectID("label", "rara"): 1, objectID("filter", "rara"): 1, objectID("a/b", "x"): 1} {
		if cabezas := heads(s, objeto); len(cabezas) != quiero || cabezas[0].Commit.State != "live" {
			t.Errorf("%s quedó con %d cabezas, eran %d", objeto, len(cabezas), quiero)
		}
	}
}

// Sin red no se aparta nada: un buzón a medias que dice estar entero es peor que uno que no abre.
func TestNoPoderLeerAhoraNoApartaNada(t *testing.T) {
	t.Parallel()
	f, _ := buzonConRotos(t)
	sinRed := errors.New("sin red")
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Objeto == objectID("message", "bueno") {
			return sinRed
		}
		return nil
	}
	if _, err := f.repo.Mailboxes(t.Context()); !errors.Is(err, sinRed) {
		t.Fatal("sin red parece que está todo:", err)
	}
	if n, err := f.repo.Ilegibles(t.Context()); !errors.Is(err, sinRed) {
		t.Fatal(n, err)
	}
	f.crypto.alLeer = nil
	if m := f.mensaje(t, "bueno"); m.Subject != "bueno" {
		t.Fatalf("%+v", m)
	}
}

// Si la que no se puede leer es la de enviados no se crea otra; si es cualquier otra, se
// envía.
func TestEnviarConUnaCarpetaIlegible(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	asegurar := func() error {
		return f.repo.run(t.Context(), true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
			_, err := f.repo.ensureOutboundMailboxes(ctx, s)
			return err
		})
	}
	f.crypto.seed(t, "mailbox", "rara", "esto no es una carpeta")
	if err := asegurar(); err != nil {
		t.Fatal("una carpeta cualquiera no deja enviar:", err)
	}
	f.crypto.perderContenido(t, "mailbox", "sent")
	f.repo.documentos.vaciar()
	puestos := f.crypto.puts
	if err := asegurar(); !errors.Is(err, ErrRecord) || f.crypto.puts != puestos {
		t.Fatalf("con la de enviados sin leer: %v, y se escribieron %d", err, f.crypto.puts-puestos)
	}
}
