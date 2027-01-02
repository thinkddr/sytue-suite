// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

// Drive nativo, al abrir, pide a la vez la carpeta, la cuota, los favoritos, el almacén
// externo, las nubes y la importación: seis lecturas del mismo repositorio, y con ellas
// del historial y de los registros de la bóveda, mientras otra cosa publica. Con el
// detector de carreras, nada de lo que guarda la bóveda en memoria puede tocarse sin su
// cerrojo: en una app, eso es `fatal error: concurrent map writes`, que no se recupera.
func TestLaBovedaAguantaLecturasYEscriturasALaVez(t *testing.T) {
	t.Parallel()
	_, cfg := newFake(t, testScope)
	vault, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)

	refs := publicar(t, vault, 0, 120)
	// Contenido pequeño (lo que el espejo retiene) y grande (lo que no).
	for i := range 40 {
		tam := 200
		if i%4 == 0 {
			tam = 6 << 10
		}
		contenido := record(testScope, fmt.Sprintf("file_%d", i), "rev_1", fmt.Appendf(nil, `{"d":"%s"}`, strings.Repeat("a", tam)))
		contenido.Role = "content"
		ref, err := vault.Put(t.Context(), fmt.Sprintf("txn_c_%d", i), contenido)
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, ref)
	}

	var wg sync.WaitGroup
	errores := make(chan error, 64)
	for g := range 8 {
		wg.Go(func() {
			for vuelta := range 3 {
				// Un recorrido entero del historial, como el del catálogo.
				cursor := ""
				for {
					page, err := vault.indices(t.Context(), cursor, 50)
					if err != nil {
						errores <- err
						return
					}
					if page.Next == "" {
						break
					}
					cursor = page.Next
				}
				// Lecturas sueltas de lo publicado.
				for i := g; i < len(refs); i += 7 {
					if _, err := vault.Read(t.Context(), refs[i]); err != nil {
						errores <- err
						return
					}
				}
				// Y una publicación nueva mientras los demás leen.
				nuevo := record(testScope, fmt.Sprintf("nuevo_%d_%d", g, vuelta), "rev_1", []byte(`{"x":1}`))
				nuevo.Role = "index"
				if _, err := vault.Put(t.Context(), fmt.Sprintf("txn_n_%d_%d", g, vuelta), nuevo); err != nil {
					errores <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errores)
	for err := range errores {
		t.Fatal(err)
	}
}
