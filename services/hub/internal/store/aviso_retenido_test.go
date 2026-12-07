// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/hub/internal/domain"
)

// txDeAviso es la transacción de notify.Create vista desde AdmitirAvisoPrivado, con
// la fuente de One de ana congelada. Apunta cada sentencia; lo que no implementa
// revienta (pgx.Tx sin rellenar).
type txDeAviso struct {
	pgx.Tx
	epoch      uuid.UUID
	sentencias []string
	senales    []string
	puntos     int
}

func (t *txDeAviso) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.sentencias = append(t.sentencias, sql)
	if strings.Contains(sql, "pg_notify") && len(args) == 1 {
		payload, _ := args[0].(string)
		t.senales = append(t.senales, payload)
	}
	return pgconn.CommandTag{}, nil
}

func (t *txDeAviso) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	t.sentencias = append(t.sentencias, sql)
	switch {
	case strings.Contains(sql, "FROM hub_private_storage_states"):
		return filaDeAviso(func(dest ...any) error {
			*dest[0].(*string) = "frozen"
			*dest[1].(**uuid.UUID) = &t.epoch
			return nil
		})
	case strings.Contains(sql, "INSERT INTO hub_private_notices"):
		return filaDeAviso(func(dest ...any) error {
			*dest[0].(*time.Time) = time.Now()
			return nil
		})
	}
	return filaDeAviso(func(...any) error { return errors.New("sentencia inesperada: " + sql) })
}

// Begin es el punto de guardado con el que se sellaba el aviso para un aparato.
func (t *txDeAviso) Begin(context.Context) (pgx.Tx, error) {
	t.puntos++
	return nil, errors.New("sin puntos de guardado en la prueba")
}

type filaDeAviso func(...any) error

func (f filaDeAviso) Scan(dest ...any) error { return f(dest...) }

// Con la entrada privada retirada (ADR 0091), un aviso a una fuente congelada se
// queda en la copia del servidor, que es lo que soltar devuelve: no se sella para
// ningún aparato, porque ya no hay quien lo reclame, ni toca la cola de la
// entrada. La campana web recibe igualmente la señal `private_ingress`, sin el
// aviso dentro, para recargar la lista que ya lo incluye.
//
// VISTO EN ROJO (2026-12-06), con cada inversión por separado:
//   - antes del corte: «intentó sellar el aviso para un aparato 1»;
//   - sin la señal: «la campana web no recibe la señal sin datos []».
func TestAvisoRetenidoNoSeSellaYAvisaALaCampana(t *testing.T) {
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	tx := &txDeAviso{epoch: uuid.New()}
	n, retenido, err := AdmitirAvisoPrivado(ctx, tx, "acme", domain.NewNotification{
		Subject: "ana", Source: domain.SourceMail, Type: "mail.deferred", Level: domain.LevelWarning, Title: "Correo aplazado",
	})
	if err != nil || !retenido || n.ID == uuid.Nil || n.Title != "Correo aplazado" {
		t.Fatal("el aviso no se quedó en la copia", n, retenido, err)
	}
	if tx.puntos != 0 {
		t.Fatal("intentó sellar el aviso para un aparato", tx.puntos)
	}
	for _, sql := range tx.sentencias {
		if strings.Contains(sql, "private_ingress_") {
			t.Fatal("tocó la cola de la entrada", sql)
		}
	}
	if len(tx.senales) != 1 || !strings.Contains(tx.senales[0], `"event":"private_ingress"`) || strings.Contains(tx.senales[0], "Correo aplazado") {
		t.Fatal("la campana web no recibe la señal sin datos", tx.senales)
	}
}
