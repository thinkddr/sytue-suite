// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"fmt"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

// registrosDeMedida es una bóveda de tamaño corriente: 1500 revisiones de índice y otros
// tantos contenidos pequeños.
const registrosDeMedida = 1500

func bovedaDeMedida(b *testing.B) Config {
	b.Helper()
	_, drive, account := pqvaulttest.New(b, testScope)
	cfg := withKey(Config{Scope: testScope, Server: drive, Registry: account}, unlockKey(1))
	vault, err := Open(b.Context(), cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer vault.Close()
	for i := range registrosDeMedida {
		for _, role := range []string{"content", "index"} {
			r := record(testScope, fmt.Sprintf("o_%d", i), "rev_1", fmt.Appendf(nil, `{"d":"%s"}`, strings.Repeat("a", 700)))
			r.Role = role
			if _, err := vault.Put(b.Context(), fmt.Sprintf("txn_%s_%d", role, i), r); err != nil {
				b.Fatal(err)
			}
		}
	}
	return cfg
}

func recorrerTodo(b *testing.B, vault *Vault) {
	b.Helper()
	cursor, vistos := "", 0
	for {
		page, err := vault.indices(b.Context(), cursor, 100)
		if err != nil {
			b.Fatal(err)
		}
		vistos += len(page.Entries)
		if page.Next == "" {
			break
		}
		cursor = page.Next
	}
	if vistos != registrosDeMedida {
		b.Fatalf("vistos %d", vistos)
	}
}

// Lo que cuesta abrir la bóveda y recorrerla entera la primera vez en el dispositivo.
func BenchmarkAperturaEnFrio(b *testing.B) {
	cfg := bovedaDeMedida(b)
	for b.Loop() {
		vault, err := Open(b.Context(), cfg)
		if err != nil {
			b.Fatal(err)
		}
		recorrerTodo(b, vault)
		vault.Close()
	}
}

// Y lo que cuesta las demás veces, con lo guardado en el dispositivo.
func BenchmarkAperturaConEspejo(b *testing.B) {
	cfg := bovedaDeMedida(b)
	cfg.Espejo = b.TempDir()
	primera, err := Open(b.Context(), cfg)
	if err != nil {
		b.Fatal(err)
	}
	recorrerTodo(b, primera)
	primera.guardarEspejo()
	primera.Close()
	for b.Loop() {
		vault, err := Open(b.Context(), cfg)
		if err != nil {
			b.Fatal(err)
		}
		recorrerTodo(b, vault)
		vault.Close()
	}
}
