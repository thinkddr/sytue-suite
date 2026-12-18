// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

// savepoints cuenta los SAVEPOINT de una transacción falsa: cuántos se abren y
// cuántos se confirman.
type savepoints struct{ abiertos, confirmados int }

// txAnidada es una transacción falsa que solo sabe abrir, confirmar y deshacer
// SAVEPOINT; el resto de pgx.Tx (nil) haría saltar un pánico.
type txAnidada struct {
	pgx.Tx
	sp      *savepoints
	cerrada bool
}

func (t *txAnidada) Begin(context.Context) (pgx.Tx, error) {
	t.sp.abiertos++
	return &txAnidada{sp: t.sp}, nil
}

func (t *txAnidada) Commit(context.Context) error {
	if !t.cerrada {
		t.cerrada = true
		t.sp.confirmados++
	}
	return nil
}

func (t *txAnidada) Rollback(context.Context) error {
	t.cerrada = true
	return nil
}

var errPersona = errors.New("esta persona falla")

// recorridoDePrueba recorre `todas` en páginas de `pagina`; `falla` es la persona
// cuya operación falla. Devuelve lo anotado.
func recorridoDePrueba(t *testing.T, todas []string, pagina int, falla string) (map[string]error, []string, *savepoints) {
	t.Helper()
	anotadas := map[string]error{}
	var fallos []string
	sp := &savepoints{}
	recorridoEnPurga[int]{
		listar: func(_ context.Context, _ pgx.Tx, despues string, n int) ([]string, error) {
			var out []string
			for _, o := range todas {
				if o > despues && len(out) < n {
					out = append(out, o)
				}
			}
			return out, nil
		},
		una: func(_ context.Context, _ pgx.Tx, owner string) (int, error) {
			if owner == falla {
				return 0, errPersona
			}
			return 1, nil
		},
		anotar: func(owner string, filas int, err error) {
			if _, repetida := anotadas[owner]; repetida {
				t.Errorf("%s anotada dos veces", owner)
			}
			if err == nil && filas != 1 {
				t.Errorf("%s: %d filas", owner, filas)
			}
			anotadas[owner] = err
		},
		fallo:  func(err error) { fallos = append(fallos, err.Error()) },
		pagina: pagina,
	}.recorrer(t.Context(), &txAnidada{sp: sp})
	return anotadas, fallos, sp
}

// Dentro de la purga de un tenant, cada persona de la fuente se trata aunque haya
// más que una página, y sin fallos va una subtransacción por página y no una por
// persona (más de 64 desbordan la caché de subtransacciones de la instancia).
//
// VISTO EN ROJO (2026-12-13): parando tras la primera página, «c», «d» y «e» no se
// trataban; y mandando cada página persona a persona, se abrían 9 y no 4.
func TestLaPurgaRecorreTodasLasPaginas(t *testing.T) {
	todas := []string{"a", "b", "c", "d", "e"}
	anotadas, fallos, sp := recorridoDePrueba(t, todas, 2, "")
	if len(fallos) > 0 {
		t.Fatalf("fallos: %v", fallos)
	}
	for _, o := range todas {
		if err, ok := anotadas[o]; !ok || err != nil {
			t.Errorf("%s: %v %v", o, ok, err)
		}
	}
	// La fuente y tres páginas (2 + 2 + 1).
	if sp.abiertos != 4 {
		t.Errorf("%d SAVEPOINT; quiero 4", sp.abiertos)
	}
}

// Si alguien falla, su página se repite persona a persona: lo suyo se anota como
// fallo y lo de las demás se hace igual, una sola vez.
//
// VISTO EN ROJO (2026-12-13): deshaciendo la página entera sin repetirla, «c» y
// «d» no se anotaban y lo de «d» se perdía.
func TestQuienFallaNoSeLlevaASuPagina(t *testing.T) {
	todas := []string{"a", "b", "c", "d", "e"}
	anotadas, fallos, _ := recorridoDePrueba(t, todas, 2, "c")
	if len(fallos) > 0 {
		t.Fatalf("fallos: %v", fallos)
	}
	for _, o := range todas {
		err, ok := anotadas[o]
		switch {
		case !ok:
			t.Errorf("%s no se anotó", o)
		case o == "c" && !errors.Is(err, errPersona):
			t.Errorf("c: %v", err)
		case o != "c" && err != nil:
			t.Errorf("%s: %v", o, err)
		}
	}
	if got := slices.Sorted(maps.Keys(anotadas)); !slices.Equal(got, todas) {
		t.Errorf("anotadas %v", got)
	}
}
