// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"bytes"
	"context"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

// equipo es un llavero con su propio almacén sellado sobre la bóveda de una cuenta.
type equipo struct {
	*LlavesCuaderno
	aperturas int
}

func nuevosEquipos(t *testing.T, claves ...[]byte) []*equipo {
	t.Helper()
	scope := storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "notes"}
	_, drive, _ := pqvaulttest.New(t, scope)
	out := make([]*equipo, len(claves))
	for i, desbloqueo := range claves {
		dir, e := t.TempDir(), &equipo{}
		e.LlavesCuaderno = &LlavesCuaderno{
			scope: scope,
			abrirAlmacen: func() (*offline.Store, error) {
				return offline.OpenDerivedContext(t.Context(), dir, func(string) ([]byte, error) { return bytes.Repeat([]byte{9}, 32), nil })
			},
			boveda: func(ctx context.Context, crear bool) (*pqvault.Vault, error) {
				e.aperturas++
				cfg := pqvault.Config{Scope: scope, Server: drive, UnlockKey: desbloqueo}
				if crear {
					return pqvault.Open(ctx, cfg)
				}
				return AbrirBovedaExistenteSoloLectura(ctx, cfg)
			},
		}
		out[i] = e
	}
	return out
}

// TestUnCuadernoSeAbreUnaVezParaTodosLosEquipos: la contraseña se escribe en uno; ese
// equipo ya no toca la red, y el otro la trae de la bóveda una vez. «Bloquear ahora» solo
// cierra donde se pulsa, y manda hasta que se vuelve a escribir.
func TestUnCuadernoSeAbreUnaVezParaTodosLosEquipos(t *testing.T) {
	c, clave, err := api.NuevoCifradoNotas("contraseña larga de prueba")
	if err != nil {
		t.Fatal(err)
	}
	desbloqueo := bytes.Repeat([]byte{1}, recoverywrap.UnlockKeyLen)
	equipos := nuevosEquipos(t, desbloqueo, desbloqueo, nil)
	uno, otro, sinClave := equipos[0], equipos[1], equipos[2]
	ctx := t.Context()

	if k, cerrado := uno.DelEquipo(ctx, "c1", c); k != nil || cerrado {
		t.Fatal("el equipo ya sabía la clave")
	}
	if uno.DeLaCuenta(ctx, "c1", c) != nil {
		t.Fatal("la cuenta ya sabía la clave")
	}
	uno.Guardar(ctx, "c1", c, clave)
	uno.aperturas = 0
	if k, _ := uno.DelEquipo(ctx, "c1", c); !bytes.Equal(k, clave) || uno.aperturas != 0 {
		t.Fatalf("en el mismo equipo: %x tras %d aperturas de la bóveda", k, uno.aperturas)
	}

	if k := otro.DeLaCuenta(ctx, "c1", c); !bytes.Equal(k, clave) {
		t.Fatalf("en el otro equipo: %x", k)
	}
	if k, _ := otro.DelEquipo(ctx, "c1", c); !bytes.Equal(k, clave) {
		t.Fatal("lo que llega de la cuenta no se queda en el equipo")
	}

	uno.Cerrar(ctx, "c1", c)
	if k, cerrado := uno.DelEquipo(ctx, "c1", c); k != nil || !cerrado {
		t.Fatal("bloqueado aquí, el equipo sigue dando la clave")
	}
	if k, _ := otro.DelEquipo(ctx, "c1", c); k == nil {
		t.Fatal("bloquearlo en un equipo lo ha cerrado en el otro")
	}
	uno.Guardar(ctx, "c1", c, clave)
	if k, cerrado := uno.DelEquipo(ctx, "c1", c); k == nil || cerrado {
		t.Fatal("al escribir la contraseña otra vez sigue bloqueado")
	}

	// Sin clave de desbloqueo (una cuenta del SSO sin passkey) vale para este equipo.
	sinClave.Guardar(ctx, "c1", c, clave)
	if k, _ := sinClave.DelEquipo(ctx, "c1", c); k == nil {
		t.Fatal("sin clave de desbloqueo, el equipo no la recuerda")
	}

	// Una clave que no abre el cuaderno no se guarda ni se entrega.
	mala := bytes.Repeat([]byte{3}, 32)
	uno.Guardar(ctx, "c2", c, mala)
	if k, _ := uno.DelEquipo(ctx, "c2", c); k != nil {
		t.Fatal("se ha guardado una clave que no abre")
	}
}
