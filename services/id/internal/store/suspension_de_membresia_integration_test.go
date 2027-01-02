// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"io/fs"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// La 0138 marca, desde la auditoría, las cuentas que la plataforma tenía bloqueadas antes de
// que existiera la marca: las que siguen suspendidas y cuya última acción de la plataforma
// fue bloquearlas. A quien suspendió su organización, a quien se desbloqueó o reactivó y a
// quien llegó después con el correo de una bloqueada no los toca.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestLa0138MarcaLasCuentasYaBloqueadas(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st, ctx := store.New(h.Pool), context.Background()
	conn, err := pgx.Connect(ctx, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	migrar := func(sentido string) {
		t.Helper()
		b, err := fs.ReadFile(db.Migrations, "migrations/0138_bloqueo_de_plataforma."+sentido+".sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(ctx, string(b)); err != nil {
			t.Fatalf("0138 %s: %v", sentido, err)
		}
	}
	migrar("down")

	base := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	const bloquear, desbloquear = "platform.user.blocked", "platform.user.unblocked"
	casos := []struct {
		nombre, estado string
		acciones       []string // una por hora desde base
		marca          int      // hora de la marca; -1, sin marca
	}{
		{"bloqueada", "suspended", []string{bloquear}, 0},
		{"bloqueada-dos-veces", "suspended", []string{bloquear, desbloquear, bloquear}, 2},
		{"desbloqueada", "suspended", []string{bloquear, desbloquear}, -1},
		{"ya-activa", "active", []string{bloquear}, -1},
		{"por-su-organizacion", "suspended", nil, -1},
		{"llego-despues", "suspended", []string{bloquear}, -1},
		{"reactivada-por-su-organizacion", "suspended", []string{bloquear}, -1},
	}
	ids := map[string]string{}
	for _, c := range casos {
		correo := c.nombre + "@antes-de-la-0138.example"
		ids[c.nombre] = seedUser(ctx, t, st, correo).ID
		if _, err := conn.Exec(ctx, `UPDATE users SET status = $2 WHERE id = $1`, ids[c.nombre], c.estado); err != nil {
			t.Fatal(err)
		}
		for i, accion := range c.acciones {
			if _, err := conn.Exec(ctx, `INSERT INTO audit_log (occurred_at, action, target) VALUES ($1, $2, $3)`,
				base.Add(time.Duration(i)*time.Hour), accion, correo+": soporte: caso 12"); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := conn.Exec(ctx, `INSERT INTO audit_log (occurred_at, action, target) VALUES ($1, 'user.reactivated', $2)`,
		base.Add(time.Hour), ids["reactivada-por-su-organizacion"]); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `UPDATE users SET created_at = $2 WHERE id = $1`,
		ids["llego-despues"], base.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	migrar("up")
	for _, c := range casos {
		var marca *time.Time
		if err := conn.QueryRow(ctx, `SELECT platform_blocked_at FROM users WHERE id = $1`, ids[c.nombre]).Scan(&marca); err != nil {
			t.Fatal(err)
		}
		switch {
		case c.marca < 0 && marca != nil:
			t.Errorf("%s: quedó marcada desde %v", c.nombre, marca)
		case c.marca >= 0 && (marca == nil || !marca.Equal(base.Add(time.Duration(c.marca)*time.Hour))):
			t.Errorf("%s: marca %v; quiero la del último bloqueo", c.nombre, marca)
		}
	}
}
