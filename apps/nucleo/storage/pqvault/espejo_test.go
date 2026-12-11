// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// servidorContado cuenta lo que la bóveda pide al servidor: las páginas del historial
// (con su cursor) y los registros sueltos.
type servidorContado struct {
	Server
	paginas []string
	sueltos int
}

func (s *servidorContado) PQVaultRecords(ctx context.Context, scope storage.Scope, vault, cursor string, limit int) (api.PQVaultRecordPage, error) {
	s.paginas = append(s.paginas, cursor)
	return s.Server.PQVaultRecords(ctx, scope, vault, cursor, limit)
}

func (s *servidorContado) PQVaultRecord(ctx context.Context, scope storage.Scope, vault, event string) (api.PQVaultRecord, error) {
	s.sueltos++
	return s.Server.PQVaultRecord(ctx, scope, vault, event)
}

func abrirContada(t *testing.T) (*Vault, *servidorContado, Config) {
	t.Helper()
	_, cfg := newFake(t, testScope)
	contado := &servidorContado{Server: cfg.Server}
	cfg.Server = contado
	vault, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)
	return vault, contado, cfg
}

func publicar(t *testing.T, vault *Vault, desde, cuantos int) []storage.Reference {
	t.Helper()
	refs := make([]storage.Reference, 0, cuantos)
	for i := desde; i < desde+cuantos; i++ {
		ref, err := vault.Put(t.Context(), fmt.Sprintf("txn_%d", i), record(testScope, fmt.Sprintf("contact_%d", i), "rev_1", fmt.Appendf(nil, `{"n":%d}`, i)))
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, ref)
	}
	return refs
}

// recorrer es un recorrido entero del historial, como el del catálogo en cada operación.
func recorrer(t *testing.T, vault *Vault, limite int) []string {
	t.Helper()
	var vistos []string
	cursor := ""
	for {
		page, err := vault.History(t.Context(), cursor, limite)
		if err != nil {
			t.Fatal(err)
		}
		if page.Scanned < len(page.Entries) {
			t.Fatalf("recorridos %d, entregados %d", page.Scanned, len(page.Entries))
		}
		for _, entry := range page.Entries {
			vistos = append(vistos, entry.Record.ObjectID)
		}
		if page.Next == "" {
			return vistos
		}
		if page.Next == cursor {
			t.Fatal("el cursor no avanza")
		}
		cursor = page.Next
	}
}

// Las apps nativas también recorren el historial entero de su bóveda en cada
// operación, y la bóveda lo pedía al servidor y lo descifraba cada vez. Lo ya visto no
// cambia nunca: el segundo recorrido cuesta una petición (la cabeza).
func TestElSegundoRecorridoSoloPideLaCabeza(t *testing.T) {
	vault, servidor, _ := abrirContada(t)
	publicar(t, vault, 0, 250)
	servidor.paginas, servidor.sueltos = nil, 0
	primero := recorrer(t, vault, 100)
	if len(primero) != 250 || primero[0] != "contact_249" || primero[249] != "contact_0" {
		t.Fatalf("primer recorrido: %d registros, %q … %q", len(primero), primero[0], primero[len(primero)-1])
	}
	if len(servidor.paginas) != 3 {
		t.Fatalf("el primer recorrido pidió %d páginas", len(servidor.paginas))
	}
	servidor.paginas, servidor.sueltos = nil, 0
	if segundo := recorrer(t, vault, 100); !slices.Equal(segundo, primero) {
		t.Fatal("el segundo recorrido no devuelve lo mismo")
	}
	if !slices.Equal(servidor.paginas, []string{""}) || servidor.sueltos != 0 {
		t.Fatalf("el segundo recorrido pidió %q y %d sueltos", servidor.paginas, servidor.sueltos)
	}
}

func TestLoPublicadoDespuesEntraPorArribaConUnaPeticion(t *testing.T) {
	vault, servidor, _ := abrirContada(t)
	publicar(t, vault, 0, 120)
	recorrer(t, vault, 100)
	publicar(t, vault, 120, 3)
	servidor.paginas, servidor.sueltos = nil, 0
	despues := recorrer(t, vault, 100)
	if len(despues) != 123 || despues[0] != "contact_122" || despues[3] != "contact_119" {
		t.Fatalf("tras publicar: %d registros, empieza por %q", len(despues), despues[0])
	}
	if !slices.Equal(servidor.paginas, []string{""}) {
		t.Fatalf("pidió %q", servidor.paginas)
	}
}

// Las páginas que sirve el espejo son las del servidor: mismo corte y mismo cursor.
func TestElEspejoSirveLasMismasPaginasQueElServidor(t *testing.T) {
	vault, _, cfg := abrirContada(t)
	publicar(t, vault, 0, 45)
	// Otra bóveda abierta sobre el mismo servidor, sin espejo que valga: la referencia.
	for _, limite := range []int{1, 7, 45, 46, 100} {
		cursor := ""
		for {
			delServidor, err := cfg.Server.PQVaultRecords(t.Context(), testScope, vault.vaultID, cursor, limite)
			if err != nil {
				t.Fatal(err)
			}
			servida, err := vault.History(t.Context(), cursor, limite)
			if err != nil {
				t.Fatal(err)
			}
			if servida.Scanned != len(delServidor.Entries) || servida.Next != delServidor.NextCursor {
				t.Fatalf("límite %d, cursor %q: recorridos %d y siguiente %q; el servidor da %d y %q", limite, cursor, servida.Scanned, servida.Next, len(delServidor.Entries), delServidor.NextCursor)
			}
			for i, entry := range servida.Entries {
				if entry.Reference.EventID != delServidor.Entries[i].EventID || entry.Reference.RoomID != vault.vaultID {
					t.Fatalf("límite %d: la entrada %d no es la del servidor", limite, i)
				}
			}
			if delServidor.NextCursor == "" {
				break
			}
			cursor = delServidor.NextCursor
		}
	}
}

func TestUnRegistroYaVistoSeLeeSinIrAlServidor(t *testing.T) {
	vault, servidor, _ := abrirContada(t)
	refs := publicar(t, vault, 0, 30)
	recorrer(t, vault, 100)
	servidor.paginas, servidor.sueltos = nil, 0
	for i, ref := range refs {
		got, err := vault.Read(t.Context(), ref)
		if err != nil || got.ObjectID != fmt.Sprintf("contact_%d", i) || string(got.Payload) != fmt.Sprintf(`{"n":%d}`, i) {
			t.Fatalf("registro %d: %+v %v", i, got, err)
		}
		// Quien lo recibe lo borra al acabar: no puede borrar lo guardado.
		clear(got.Payload)
	}
	again, err := vault.Read(t.Context(), refs[7])
	if err != nil || string(again.Payload) != `{"n":7}` {
		t.Fatalf("la copia entregada compartía memoria con el espejo: %q %v", again.Payload, err)
	}
	if servidor.sueltos != 0 || len(servidor.paginas) != 0 {
		t.Fatalf("leer lo ya visto pidió %d sueltos y %d páginas", servidor.sueltos, len(servidor.paginas))
	}
}

// Publicar sigue releyendo del servidor lo aceptado (es su comprobación), y lo releído
// no se descifra otra vez al recorrer.
func TestPublicarSigueComprobandoContraElServidor(t *testing.T) {
	vault, servidor, _ := abrirContada(t)
	recorrer(t, vault, 100)
	servidor.paginas, servidor.sueltos = nil, 0
	publicar(t, vault, 0, 5)
	if servidor.sueltos != 5 {
		t.Fatalf("publicar 5 registros releyó %d del servidor", servidor.sueltos)
	}
	servidor.sueltos = 0
	if vistos := recorrer(t, vault, 100); len(vistos) != 5 {
		t.Fatalf("tras publicar se ven %d", len(vistos))
	}
	if servidor.sueltos != 0 {
		t.Fatalf("recorrer pidió %d sueltos", servidor.sueltos)
	}
}

func TestCerradaNoSirveNadaDelEspejo(t *testing.T) {
	vault, _, _ := abrirContada(t)
	refs := publicar(t, vault, 0, 3)
	recorrer(t, vault, 100)
	vault.Close()
	if _, err := vault.Read(t.Context(), refs[0]); !errors.Is(err, ErrClosed) {
		t.Fatalf("leer con la bóveda cerrada: %v", err)
	}
	if _, err := vault.History(t.Context(), "", 100); !errors.Is(err, ErrClosed) {
		t.Fatalf("recorrer con la bóveda cerrada: %v", err)
	}
	vault.espejo.mu.Lock()
	defer vault.espejo.mu.Unlock()
	if len(vault.espejo.tramo) != 0 || len(vault.espejo.porID) != 0 || len(vault.espejo.sueltos) != 0 {
		t.Fatal("cerrar no vació el espejo")
	}
}

// Un límite o un cursor que el espejo no entiende van tal cual al servidor.
func TestUnLimiteFueraDeRangoLoDecideElServidor(t *testing.T) {
	vault, servidor, _ := abrirContada(t)
	publicar(t, vault, 0, 3)
	servidor.paginas = nil
	if _, err := vault.History(t.Context(), "no-es-un-cursor", 100); err == nil {
		// El servidor de pruebas lo tolera; lo que importa es que se le preguntó.
		_ = err
	}
	if !slices.Equal(servidor.paginas, []string{"no-es-un-cursor"}) {
		t.Fatalf("el cursor raro no fue al servidor: %q", servidor.paginas)
	}
}
