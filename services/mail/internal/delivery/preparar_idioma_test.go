// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// cuentaUnica es el store de prepare: una sola cuenta, que existe ya o se aprovisiona
// en el primer envío, y los idiomas que se apuntan en ella.
type cuentaUnica struct {
	idiomasGuardados
	cuenta store.ResolvedAddress
	existe bool
}

func (c *cuentaUnica) LookupAddress(_ context.Context, addr string) (store.ResolvedAddress, error) {
	if !c.existe || !strings.EqualFold(addr, c.cuenta.Address) {
		return store.ResolvedAddress{}, domain.ErrNoSuchUser
	}
	return c.cuenta, nil
}

func (c *cuentaUnica) EnsureAccount(_ context.Context, subject, address, _ string, _ int64) (domain.Account, error) {
	if c.existe {
		return domain.Account{}, errors.New("prepare aprovisionó una cuenta que ya existía")
	}
	c.existe = true
	return domain.Account{ID: c.cuenta.AccountID, Subject: subject, Address: address}, nil
}

// prepare —por donde pasan el envío inmediato, el programado, el SMTP y los
// automáticos— apunta en la cuenta el idioma de quien envía, que es en el que
// saldrán los avisos de la cola (ADR 0087, D22). La regla de cuándo apuntarlo tiene
// su prueba (TestElEnvioApuntaElIdiomaSoloEnLaCuentaDeQuienEnvia); esta es la de que
// prepare la llame, con la cuenta ya resuelta, también en el primer envío por SMTP,
// que la aprovisiona.
//
// VISTO EN ROJO (2026-12-14), quitando a mano `out.recordarIdioma(ctx, resolved)` de
// prepare: «prepare no apuntó el idioma de quien envía: map[]», en los dos casos.
func TestPrepararApuntaElIdiomaDeQuienEnvia(t *testing.T) {
	for _, existe := range []bool{true, false} {
		nombre := "cuenta que ya existe"
		if !existe {
			nombre = "primer envío, que aprovisiona la cuenta"
		}
		t.Run(nombre, func(t *testing.T) {
			ana := store.ResolvedAddress{AccountID: uuid.New(), Subject: "sub-ana", Address: "ana@acme.sytue.eu", Locale: "es"}
			cuentas := &cuentaUnica{idiomasGuardados: idiomasGuardados{}, cuenta: ana, existe: existe}
			alm := &almBlobMemoria{}
			out := &Outbound{cuentas: cuentas, blobs: alm, maxBytes: 1 << 20, quotaBytes: DefaultQuotaBytes}
			ctx := tenancy.Into(authn.Into(context.Background(), authn.Claims{Subject: "sub-ana", Locale: "de"}), tenancy.Tenant{Slug: "acme"})

			p, err := out.prepare(ctx, SubmitMessage{
				Subject: "sub-ana", From: ana.Address, Recipients: []string{"bob@example.com"},
				Body: strings.NewReader("From: ana@acme.sytue.eu\r\nTo: bob@example.com\r\nSubject: Hola\r\n\r\nhola\r\n"),
			})
			if err != nil {
				t.Fatalf("prepare: %v", err)
			}
			if p.accountID != ana.AccountID || len(alm.cuerpo) == 0 {
				t.Fatalf("prepare no resolvió la cuenta o no subió el .eml: %+v", p)
			}
			if got := cuentas.idiomasGuardados[ana.AccountID]; got != "de" {
				t.Fatalf("prepare no apuntó el idioma de quien envía: %v", cuentas.idiomasGuardados)
			}
		})
	}
}
