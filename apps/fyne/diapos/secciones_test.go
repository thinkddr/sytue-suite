// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Los casos que exige también la web (`packages/office/test/slides-secciones.test.ts`).
const rutaVectoresSecciones = "../../frontend/packages/office/test/vectores/diapos-secciones.json"

func deTexto(l []string) *Modelo {
	m := &Modelo{}
	for _, x := range l {
		id, seccion, _ := strings.Cut(x, "=")
		m.Diapos = append(m.Diapos, Diapo{ID: id, Seccion: seccion})
	}
	return m
}

func aTexto(m *Modelo) []string {
	out := make([]string, 0, len(m.Diapos))
	for _, d := range m.Diapos {
		if d.Seccion != "" {
			d.ID += "=" + d.Seccion
		}
		out = append(out, d.ID)
	}
	return out
}

func TestLasSeccionesSonLasDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile(rutaVectoresSecciones)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Nombre  string   `json:"nombre"`
			Antes   []string `json:"antes"`
			Op      string   `json:"op"`
			Args    []any    `json:"args"`
			Despues []string `json:"despues"`
		} `json:"casos"`
		Listas []struct {
			Diapos    []string `json:"diapos"`
			Secciones [][]any  `json:"secciones"`
		} `json:"listas"`
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 || len(v.Listas) == 0 {
		t.Fatal("vectores ilegibles o vacíos", err)
	}
	for _, c := range v.Casos {
		m := deTexto(c.Antes)
		n := func(i int) int { return int(c.Args[i].(float64)) }
		switch c.Op {
		case "mover":
			m.Mover(n(0), n(1))
		case "borrar":
			m.Eliminar(n(0))
		case "poner":
			m.PonerSeccion(n(0), c.Args[1].(string), "Pred")
		case "quitar":
			m.QuitarSeccion(n(0))
		case "quitarTodas":
			m.QuitarSecciones()
		case "moverSeccion":
			m.MoverSeccion(n(0), n(1))
		default:
			t.Fatal(c.Op)
		}
		if g := aTexto(m); !slices.Equal(g, c.Despues) {
			t.Errorf("%s: %v, quiero %v", c.Nombre, g, c.Despues)
		}
	}
	for _, l := range v.Listas {
		var g [][]any
		for _, s := range deTexto(l.Diapos).Secciones() {
			g = append(g, []any{s.Nombre, float64(s.Desde), float64(s.N)})
		}
		if a, b := string(jsonDePrueba(g)), string(jsonDePrueba(l.Secciones)); a != b && len(g)+len(l.Secciones) > 0 {
			t.Errorf("%v: %s, quiero %s", l.Diapos, a, b)
		}
	}
}

func jsonDePrueba(v any) []byte { b, _ := json.Marshal(v); return b }

func TestElCarrilPliegaYReordenaPorSecciones(t *testing.T) {
	e, _, w := montar(t, `{"slides":[{"id":"a","boxes":[],"section":"Inicio"},{"id":"b","boxes":[]},{"id":"c","boxes":[],"section":"Datos"},{"id":"d","boxes":[]}]}`)
	if !e.Modelo().Fiel([]byte(e.Serializar())) {
		t.Error("las secciones no vuelven igual")
	}
	cabeceras := func() []*cabeceraSeccion {
		var out []*cabeceraSeccion
		for _, o := range e.carril.pila.Objects {
			if h, ok := o.(*cabeceraSeccion); ok {
				out = append(out, h)
			}
		}
		return out
	}
	hs := cabeceras()
	if len(hs) != 2 || len(miniaturas(w)) != 4 || !strings.HasPrefix(hs[1].AccessibilityLabel(), "Datos, 2. ") {
		t.Fatalf("%d cabeceras y %d miniaturas", len(hs), len(miniaturas(w)))
	}
	guarda(t, "secciones.png", w.Canvas().Capture())

	// Plegar esconde las suyas, también con la activa dentro; ir a una de ellas la despliega.
	test.Tap(hs[0])
	if n := len(miniaturas(w)); n != 2 {
		t.Errorf("plegada, quedan %d miniaturas", n)
	}
	e.Elegir(3)
	e.Elegir(1)
	if n := len(miniaturas(w)); n != 4 {
		t.Errorf("al ir a una plegada hay %d miniaturas", n)
	}

	// Soltar la última sobre la que empieza su sección: pasa a empezarla ella, con la
	// cabecera de por medio contada en la distancia.
	ms := miniaturas(w)
	if hasta := e.carril.destino(ms[3], ms[0].Position().Y-ms[3].Position().Y); hasta != 0 {
		t.Errorf("soltada sobre la primera va a la %d", hasta)
	}
	e.Mover(3, e.carril.destino(ms[3], ms[2].Position().Y-ms[3].Position().Y))
	if g := aTexto(e.Modelo()); !slices.Equal(g, []string{"a=Inicio", "b", "d=Datos", "c"}) {
		t.Errorf("tras soltarla: %v", g)
	}
	e.moverSeccion(2, -1)
	if g := aTexto(e.Modelo()); !slices.Equal(g, []string{"d=Datos", "c", "a=Inicio", "b"}) || e.Activa() != 3 {
		t.Errorf("tras subir la sección: %v, activa %d", g, e.Activa())
	}
	if cabeceras()[0].menu == nil {
		t.Error("la cabecera no tiene menú")
	}
	// En la tira del teléfono, a lo alto de las miniaturas.
	w.Resize(fyne.NewSize(390, 740))
	if h := cabeceras()[1]; !e.carril.tira || h.Size() != fyne.NewSize(anchoSeccionTira, MedidaMiniatura(e.Modelo()).Height) {
		t.Errorf("en la tira (%v) la cabecera mide %v", e.carril.tira, h.Size())
	}
	guarda(t, "secciones-movil.png", w.Canvas().Capture())
}

func TestLasSeccionesNoTocanUnaDiapositivaBloqueada(t *testing.T) {
	antes := deTexto([]string{"a", "b"})
	antes.Proteccion = &Proteccion{Diapos: []string{"a"}}
	despues := antes.clonar()
	despues.PonerSeccion(1, "B", "Pred")
	if CambioProtegido(antes, despues) {
		t.Error("poner una sección cuenta como tocar la bloqueada")
	}
	despues.Diapos[0].Fondo = "#000000"
	if !CambioProtegido(antes, despues) {
		t.Error("cambiarle el fondo no cuenta")
	}
}
