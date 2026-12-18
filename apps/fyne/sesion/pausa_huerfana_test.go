// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Un cierre de sesión que muere entre la pausa (privateShutdown.prepare) y la
// confirmación —la app cerrada a la fuerza porque parecía colgada, o matada por el
// sistema en segundo plano— deja el acceso del dispositivo en pausa, y nada la quita
// después: ningún refresco la toca y solo el abort del propio cierre la levantaba.
// Salir tiene que poder con esa pausa: o termina el cierre o, si no puede (hay trabajo
// pendiente y la persona no lo descarta), su abort la levanta y las apps privadas
// vuelven a abrir.
//
// VISTO EN ROJO (2026-12-06): AutorizarSalida con una pausa huérfana: auth: device work belongs to a previous session.
func TestUnaPausaHuerfanaNoDejaSinSalida(t *testing.T) {
	t.Run("con trabajo pendiente, el intento la levanta", func(t *testing.T) {
		s, work, _ := privateSuiteFixture(t)
		witness, err := s.TestigoTrabajo(t.Context(), work.scope)
		if err != nil {
			t.Fatal(err)
		}
		if err := work.journal.Write("acme\x00ana\x00notes", "notes-private-v1", "snapshot", "unconfirmed"); err != nil {
			t.Fatal(err)
		}
		// El cierre que murió: pausó y no llegó ni a confirmar ni a su abort.
		if err := witness.Pausar(t.Context(), true); err != nil {
			t.Fatal(err)
		}
		captured, err := s.AutorizarSalida()
		if err != nil {
			t.Fatal("AutorizarSalida con una pausa huérfana:", err)
		}
		if err := captured.Cerrar(t.Context(), false); !errors.Is(err, ErrTrabajoPendiente) {
			t.Fatal("el cierre con trabajo pendiente no lo dijo:", err)
		}
		if err := witness.Validar(); err != nil {
			t.Fatal("un cierre que no se hizo deja la pausa huérfana:", err)
		}
		if _, err := s.TestigoTrabajo(t.Context(), work.scope); err != nil {
			t.Fatal("las apps privadas siguen sin poder abrir:", err)
		}
		if count, err := work.journal.CountOwner("acme\x00ana\x00notes", "notes-private-v1"); err != nil || count != 1 {
			t.Fatal("levantar la pausa perdió el trabajo pendiente", count, err)
		}
	})
	t.Run("sin trabajo pendiente, cierra", func(t *testing.T) {
		s, work, _ := privateSuiteFixture(t)
		witness, err := s.TestigoTrabajo(t.Context(), work.scope)
		if err != nil {
			t.Fatal(err)
		}
		if err := witness.Pausar(t.Context(), true); err != nil {
			t.Fatal(err)
		}
		captured, err := s.AutorizarSalida()
		if err != nil {
			t.Fatal("AutorizarSalida con una pausa huérfana:", err)
		}
		if err := captured.Cerrar(t.Context(), false); err != nil {
			t.Fatal("el cierre no terminó:", err)
		}
		if s.Sesion.Subject() != "" {
			t.Fatal("la sesión sigue abierta")
		}
	})
}

// Y sin que nadie pulse Salir: la siguiente app que captura el testigo levanta una
// pausa que ningún cierre vivo tiene, así que la bóveda, Mail o Drive vuelven a abrir
// solos tras un cierre que murió a medias.
//
// VISTO EN ROJO (2026-12-06): una pausa sin cierre vivo deja las apps privadas sin abrir: auth: device work belongs to a previous session.
func TestUnaPausaHuerfanaSeLevantaAlCapturarElTestigo(t *testing.T) {
	s, work, _ := privateSuiteFixture(t)
	witness, err := s.TestigoTrabajo(t.Context(), work.scope)
	if err != nil {
		t.Fatal(err)
	}
	if err := witness.Pausar(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	again, err := s.TestigoTrabajo(t.Context(), work.scope)
	if err != nil {
		t.Fatal("una pausa sin cierre vivo deja las apps privadas sin abrir:", err)
	}
	if again != witness {
		t.Fatal("levantar la pausa cambió la sesión", again, witness)
	}
}

// «Subir y cerrar sesión» con una pausa huérfana. Quien está en una app de la API
// (Notes en `legacy`, Calendar, el Hub) no captura testigo, así que nadie la levantaba
// antes de Salir: AutorizarSalida pasaba (Salir puede con la pausa), pero «Subir»
// enlaza el envío a la sesión privada, que sí la rechaza, y no enviaba nada. El
// diálogo volvía con la misma cifra culpando a Notes, y lo único que hacía algo era
// «Descartar», que borraba notas que el servidor aceptaba.
//
// VISTO EN ROJO (2026-12-06): «Subir» con una pausa huérfana no envía: quedan 1, 0 escrituras.
func TestSubirConUnaPausaHuerfanaEnvia(t *testing.T) {
	s, transport, witness := subidaDeNotepadsEnLegacy(t)
	// El cierre que murió: pausó y no llegó ni a confirmar ni a su abort.
	if err := witness.Pausar(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	captured, err := s.AutorizarSalida()
	if err != nil {
		t.Fatal("AutorizarSalida con una pausa huérfana:", err)
	}
	if quedan := s.SubirNotepadsAutorizado(t.Context(), captured); quedan != 0 || transport.writes == 0 {
		t.Fatalf("«Subir» con una pausa huérfana no envía: quedan %d, %d escrituras", quedan, transport.writes)
	}
}

// Y la guarda de lo anterior: la pausa de un cierre vivo (en este proceso o en otro)
// no se levanta para subir. Ese cierre está vaciando el trabajo del dispositivo para
// confirmar o descartar, y un envío que se le cuele por medio es justo lo que la pausa
// impide.
//
// VISTO EN ROJO (2026-12-06), levantando la pausa sin mirar el cerrojo del cierre: «Subir» envió durante un cierre vivo: quedan 0, 1 escrituras.
func TestSubirNoEnviaDuranteUnCierreVivo(t *testing.T) {
	s, transport, witness := subidaDeNotepadsEnLegacy(t)
	release, err := witness.CerrojoCierre(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)
	if err := witness.Pausar(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	captured, err := s.AutorizarSalida()
	if err != nil {
		t.Fatal("AutorizarSalida durante un cierre vivo:", err)
	}
	if quedan := s.SubirNotepadsAutorizado(t.Context(), captured); quedan == 0 || transport.writes != 0 {
		t.Fatalf("«Subir» envió durante un cierre vivo: quedan %d, %d escrituras", quedan, transport.writes)
	}
	if err := witness.Validar(); err == nil {
		t.Fatal("«Subir» levantó la pausa de un cierre vivo")
	}
}

// subidaDeNotepadsEnLegacy es la sesión privada de ana/acme con un borrador de
// Notepads sin subir y la fuente de Notes en `legacy`, donde «Subir» sí puede enviarlo.
func subidaDeNotepadsEnLegacy(t *testing.T) (*Suite, *privateQueueTransport, auth.TestigoTrabajo) {
	t.Helper()
	s, work, tokens := privateSuiteFixture(t)
	tokens.Access = "synthetic-access"
	tokens.Expiry = time.Now().Add(time.Hour)
	if err := s.Sesion.AdoptarCon(t.Context(), tokens); err != nil {
		t.Fatal(err)
	}
	// Un borrador de Notepads, que «Subir» encola y envía como lo haría Intro.
	if err := work.journal.Write("ana/acme", notas.EspacioBorradores, "book", "sube aunque un cierre muriera a medias"); err != nil {
		t.Fatal(err)
	}
	transport := &privateQueueTransport{state: storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: work.scope, Mode: "legacy"}}}
	previous := api.Transporte
	api.Transporte = transport
	t.Cleanup(func() { api.Transporte = previous })
	witness, err := s.TestigoTrabajo(t.Context(), work.scope)
	if err != nil {
		t.Fatal(err)
	}
	return s, transport, witness
}
