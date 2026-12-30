// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

// deLaHoja es el libro de una hoja con esas claves (un objeto JSON), y las que se añadan.
func deLaHoja(claves json.RawMessage, mas string) string {
	return `{"active":0,"sheets":[{"name":"H",` + mas + strings.TrimPrefix(strings.TrimSpace(string(claves)), "{") + `]}`
}

// guardada son las claves de la primera hoja tal como se guarda.
func guardada(t *testing.T, lz *Lienzo) map[string]json.RawMessage {
	t.Helper()
	var m struct {
		Sheets []map[string]json.RawMessage `json:"sheets"`
	}
	if err := json.Unmarshal([]byte(lz.Serializar()), &m); err != nil {
		t.Fatal(err)
	}
	return m.Sheets[0]
}

// TestLaMarcaCierraLaNativaSinActualizar: la hoja que lleva un campo que la versión anterior
// borraría se guarda con una clave que aquella no conoce —y por eso la abre en solo
// lectura—; la que no lleva ninguno, con las de siempre.
func TestLaMarcaCierraLaNativaSinActualizar(t *testing.T) {
	v := leerFunciones(t).Formas
	anterior := map[string]bool{}
	for _, k := range v.NativaAnterior {
		anterior[k] = true
	}
	if len(v.Casos) < 13 || len(anterior) != 28 {
		t.Fatalf("%d casos y %d claves", len(v.Casos), len(anterior))
	}
	for _, x := range v.Casos {
		h := guardada(t, conLibro(t, deLaHoja(x.Hoja, "")))
		if laAbre := soloClaves(h, anterior); laAbre != (x.Sale == 0) {
			t.Errorf("%s: la nativa anterior la abre para escribir: %v", x.Nota, laAbre)
		}
		if marca := string(h["forma"]); marca != map[int]string{0: "", 2: "2", 3: "3", 4: "4"}[x.Sale] {
			t.Errorf("%s: forma %q, quiere %d", x.Nota, marca, x.Sale)
		}
	}
	// Sin nada nuevo, byte a byte lo que se escribía.
	const deSiempre = `{"active":0,"sheets":[{"id":"h1","name":"Hoja1","cells":{"A1":"1","B2":"\u003cb\u003e=A1*2\u003c/b\u003e"},` +
		`"styles":{"A1":{"fill":"#FEF08A"}},"freeze":{"cols":0,"rows":1},"merges":["A3:B3"]}]}`
	if g := conLibro(t, deSiempre).Serializar(); g != deSiempre {
		t.Errorf("sale\n %s\ny era\n %s", g, deSiempre)
	}
}

func TestLaMarcaSeVaConElUltimoCampo(t *testing.T) {
	for _, x := range leerFunciones(t).Formas.Quitar {
		lz := conLibro(t, deLaHoja(x.Hoja, `"forma":2,`))
		hay := func(cuando string, quiere bool) {
			t.Helper()
			if _, ok := guardada(t, lz)["forma"]; ok != quiere {
				t.Errorf("%s, %s: con marca %v", x.Nota, cuando, ok)
			}
		}
		hay("al abrir", true)
		marcar(t, lz, x.Celda)
		lz.Mandar(editor.Comando(x.Cmd), x.Valor)
		hay("al quitarlo", false)
		lz.Deshacer(false)
		hay("al deshacer", true)
		lz.Deshacer(true)
		hay("al rehacer", false)
	}
}

// TestUnaFormaMasNuevaSeAbreEnSoloLectura: es lo que hará esta versión cuando otra suba el
// número. Lo que no es un número tampoco se sabe qué quiere decir.
func TestUnaFormaMasNuevaSeAbreEnSoloLectura(t *testing.T) {
	for forma, abre := range map[string]bool{
		`1`: true, `2`: true, `2.0`: true, `3`: true, `4`: true, `4.0`: true,
		`5`: false, `4.5`: false, `"3"`: false, `true`: false, `null`: false, `[3]`: false,
	} {
		lz := lienzoTraducido(t)
		if g := lz.Cargar(deLaHoja(json.RawMessage(`{"cells":{"A1":"1"}}`), `"forma":`+forma+`,`)); g != abre {
			t.Errorf("forma %s: se abre para escribir %v", forma, g)
		}
		if lz.Libro.HTML(0, 0) != "1" {
			t.Errorf("forma %s: no se ve la hoja", forma)
		}
	}
}
