// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// TestSMIMEUnCertificadoPorDireccion: la principal y cada alias tienen su propio
// certificado S/MIME. Con uno por cuenta, lo que salía de un alias iba sin firmar
// —con el de la principal, el cliente de quien lo recibe avisa de que no coincide
// con el remitente— y meter los alias en un mismo certificado se los enseñaría a
// cualquiera que reciba un correo firmado.
//
// Borrar un alias se lleva su certificado: la dirección puede acabar en otra
// cuenta, y la clave de una dirección que ya no es tuya no se guarda.
//
// Lee la tabla con SQL y no con IdentityOf para compilar también contra el
// esquema de antes, que es contra el que se vio en rojo; la lectura con
// IdentityOf llegó con el cambio.
//
// VISTO EN ROJO con uno por cuenta (run 47567776875): «certificados de Ada:
// map[ventas@sytue.eu:de ventas], quiero uno por dirección»; «tras renovar el del
// alias: map[ventas@sytue.eu:de ventas, renovado]»; y «tras borrar el alias quedan
// map[ventas@sytue.eu:de ventas, renovado], quiero solo el de la principal».
func TestSMIMEUnCertificadoPorDireccion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	ada := seedAccount(ctx, t, st, "ada@sytue.eu")
	ventas, err := st.CreateAlias(ctx, ada.ID, "ventas@sytue.eu")
	if err != nil {
		t.Fatalf("CreateAlias: %v", err)
	}

	certificados := func() map[string]string {
		t.Helper()
		out := map[string]string{}
		err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT address, cert_pem FROM smime_identities WHERE account_id = $1`, ada.ID)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var d, c string
				if err := rows.Scan(&d, &c); err != nil {
					return err
				}
				out[d] = c
			}
			return rows.Err()
		})
		if err != nil {
			t.Fatalf("leer smime_identities: %v", err)
		}
		return out
	}
	guardar := func(direccion, cert string) {
		t.Helper()
		caduca := time.Now().Add(365 * 24 * time.Hour)
		if err := st.SaveIdentity(ctx, ada.ID, "acme", direccion, cert, "clave sellada", caduca); err != nil {
			t.Fatalf("SaveIdentity(%q): %v", direccion, err)
		}
	}

	guardar("ada@sytue.eu", "de ada")
	guardar("ventas@sytue.eu", "de ventas")
	if got := certificados(); len(got) != 2 || got["ada@sytue.eu"] != "de ada" || got["ventas@sytue.eu"] != "de ventas" {
		t.Errorf("certificados de Ada: %v, quiero uno por dirección", got)
	}

	// Se lee por dirección y en cualquier caja: el lower() de la consulta no depende
	// de que quien llama la haya normalizado.
	if cert, _, err := st.IdentityOf(ctx, ada.ID, "Ventas@Sytue.eu"); err != nil || cert != "de ventas" {
		t.Errorf("IdentityOf(Ventas@Sytue.eu) = %q, %v", cert, err)
	}

	// Renovar el de una dirección no toca el de la otra.
	guardar("ventas@sytue.eu", "de ventas, renovado")
	if got := certificados(); got["ada@sytue.eu"] != "de ada" || got["ventas@sytue.eu"] != "de ventas, renovado" {
		t.Errorf("tras renovar el del alias: %v", got)
	}

	if err := st.DeleteAlias(ctx, ada.ID, ventas.ID); err != nil {
		t.Fatalf("DeleteAlias: %v", err)
	}
	if got := certificados(); len(got) != 1 || got["ada@sytue.eu"] != "de ada" {
		t.Errorf("tras borrar el alias quedan %v, quiero solo el de la principal", got)
	}
}
