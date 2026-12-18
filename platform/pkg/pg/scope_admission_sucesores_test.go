// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"errors"
	"slices"
	"testing"
)

// La cadena de nombres de una organización: un nombre retirado por una fusión o un
// renombrado pasa al otro nombre de esa fusión, y lo que no se entiende —una fusión
// en curso, un retirado sin destino, una vuelta— se trata como una fusión en curso,
// para que quien pregunta antes de borrar espere.
//
// VISTO EN ROJO (2026-12-13): con seguirSucesores devolviendo solo el slug ante un
// nombre retirado, «renombrada» y «dos veces» daban [acme] y la retención movida al
// nombre nuevo no se habría encontrado.
func TestLosSucesoresDeUnNombre(t *testing.T) {
	for _, c := range []struct {
		nombre   string
		admision map[string]eslabonDeAdmision
		quiere   []string
		enFusion bool
	}{
		{"sin admisión", nil, []string{"acme"}, false},
		{"abierta", map[string]eslabonDeAdmision{"acme": {estado: "open"}}, []string{"acme"}, false},
		{"en una fusión", map[string]eslabonDeAdmision{"acme": {"closed", "source", "beta"}}, []string{"acme"}, true},
		{"destino de una fusión en curso", map[string]eslabonDeAdmision{"acme": {"closed", "target", "beta"}}, []string{"acme"}, true},
		{"renombrada", map[string]eslabonDeAdmision{"acme": {"retired", "source", "acme-sl"}}, []string{"acme", "acme-sl"}, false},
		{"dos veces", map[string]eslabonDeAdmision{
			"acme":    {"retired", "source", "acme-sl"},
			"acme-sl": {"retired", "source", "beta"},
			"beta":    {estado: "open"},
		}, []string{"acme", "acme-sl", "beta"}, false},
		{"y luego en otra fusión", map[string]eslabonDeAdmision{
			"acme": {"retired", "source", "beta"},
			"beta": {"closed", "source", "gamma"},
		}, []string{"acme", "beta"}, true},
		{"retirada sin destino", map[string]eslabonDeAdmision{"acme": {estado: "retired"}}, []string{"acme"}, true},
		{"una vuelta", map[string]eslabonDeAdmision{
			"acme": {"retired", "source", "beta"},
			"beta": {"retired", "source", "acme"},
		}, []string{"acme", "beta"}, true},
	} {
		nombres, enFusion, err := seguirSucesores("acme", func(n string) (eslabonDeAdmision, bool, error) {
			l, hay := c.admision[n]
			return l, hay, nil
		})
		if err != nil || !slices.Equal(nombres, c.quiere) || enFusion != c.enFusion {
			t.Errorf("%s: %v en fusión=%v (%v); quiere %v en fusión=%v", c.nombre, nombres, enFusion, err, c.quiere, c.enFusion)
		}
	}
	larga := map[string]eslabonDeAdmision{}
	for i := range maxSucesores + 5 {
		larga[nombreN(i)] = eslabonDeAdmision{"retired", "source", nombreN(i + 1)}
	}
	if nombres, enFusion, _ := seguirSucesores(nombreN(0), func(n string) (eslabonDeAdmision, bool, error) {
		l, hay := larga[n]
		return l, hay, nil
	}); !enFusion || len(nombres) != maxSucesores {
		t.Errorf("una cadena sin fin: %d nombres, en fusión=%v", len(nombres), enFusion)
	}
	roto := errors.New("roto")
	if _, _, err := seguirSucesores("acme", func(string) (eslabonDeAdmision, bool, error) {
		return eslabonDeAdmision{}, false, roto
	}); !errors.Is(err, roto) {
		t.Errorf("el error de la lectura se perdió: %v", err)
	}
}

func nombreN(i int) string { return "org-" + string(rune('a'+i/26)) + string(rune('a'+i%26)) }
