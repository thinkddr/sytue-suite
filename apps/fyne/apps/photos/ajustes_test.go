// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/historia"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// casosDe lee los casos que comparten la web y esta app.
func casosDe(t *testing.T, fichero string, en any) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + fichero)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, en); err != nil {
		t.Fatal(err)
	}
}

// recetaDe escribe una receta como en los casos: «tipo:valor».
func recetaDe(pasos []string) api.Receta {
	r := api.RecetaVacia()
	for _, p := range pasos {
		tipo, texto, _ := strings.Cut(p, ":")
		v, _ := strconv.ParseFloat(texto, 64)
		nombre := "valor"
		if tipo == api.PasoGiro || tipo == api.PasoEnderezar {
			nombre = "grados"
		}
		r.Pasos = append(r.Pasos, api.PasoReceta{Tipo: tipo, Params: map[string]float64{nombre: v}})
	}
	return r
}

type casosDeEdicion struct {
	Filtros   map[string][4]float64 `json:"filtros"`
	Historial []struct {
		Nombre      string   `json:"nombre"`
		Pasos       []string `json:"pasos"`
		Ordenes     []string `json:"ordenes"`
		Quedan      []string `json:"quedan"`
		Deshacibles int      `json:"deshacibles"`
		Rehacibles  int      `json:"rehacibles"`
	} `json:"historial"`
	Pegar []struct {
		Nombre  string   `json:"nombre"`
		Destino []string `json:"destino"`
		Copiada []string `json:"copiada"`
		Todo    bool     `json:"todo"`
		Queda   []string `json:"queda"`
	} `json:"pegar"`
	Lote []struct {
		Nombre string   `json:"nombre"`
		Actual []string `json:"actual"`
		Previo *struct {
			Base     []string `json:"base"`
			Objetivo []string `json:"objetivo"`
		} `json:"previo"`
		Queda *[]string `json:"queda"`
	} `json:"lote"`
}

// TestLosFiltrosSonLosDeLaWeb: los mismos valores, y pulsar el puesto lo quita sin
// llevarse la geometría.
func TestLosFiltrosSonLosDeLaWeb(t *testing.T) {
	var casos casosDeEdicion
	casosDe(t, "edicion.json", &casos)
	if len(casos.Filtros) != len(Filtros) {
		t.Fatalf("la web tiene %d filtros y aquí hay %d", len(casos.Filtros), len(Filtros))
	}
	for _, f := range Filtros {
		if casos.Filtros[f.ID] != f.Valores {
			t.Errorf("%s: %v y en la web %v", f.ID, f.Valores, casos.Filtros[f.ID])
		}
		base := recetaDe([]string{"giro:90", "exposicion:2"})
		con := conFiltro(base, f)
		if !f.puesto(con) {
			t.Errorf("%s: no queda puesto: %v", f.ID, con.Pasos)
		}
		if sin := conFiltro(con, f); !sin.Igual(recetaDe([]string{"giro:90"})) {
			t.Errorf("%s: quitarlo deja %v", f.ID, sin.Pasos)
		}
	}
}

// hechos es cuántos cambios se pueden deshacer.
func (h historial) hechos() int {
	return slices.IndexFunc(h.todo.Linea(), func(m historia.Momento) bool { return m.ID == h.todo.Ahora() })
}

// TestDeshacerYRehacer pasa los casos del historial, que son los de la web.
func TestDeshacerYRehacer(t *testing.T) {
	var casos casosDeEdicion
	casosDe(t, "edicion.json", &casos)
	for _, c := range casos.Historial {
		h := historialDe(recetaDe(c.Pasos))
		for _, o := range c.Ordenes {
			tipo, valor, _ := strings.Cut(o, ":")
			v, _ := strconv.ParseFloat(valor, 64)
			switch tipo {
			case "deshacer":
				h = h.deshacer()
			case "rehacer":
				h = h.rehacer()
			case "restablecer":
				h = h.restablecer()
			case "ir":
				h = h.con(h.todo.IrA(int(v)))
			case "otro":
				h = h.con(h.todo.OtroFuturo(int(v)))
			case api.PasoEnderezar:
				h = h.editar(conGrados(h.receta, v), "")
			default:
				h = h.editar(conValor(h.receta, tipo, v), "")
			}
		}
		n, son := h.hechos(), len(h.todo.Linea())
		if !h.receta.Igual(recetaDe(c.Quedan)) || n != c.Deshacibles || son-1-n != c.Rehacibles {
			t.Errorf("%s: quedan %v, %d por deshacer y %d por rehacer", c.Nombre, h.receta.Pasos, n, son-1-n)
		}
		if h.deshacible() != (c.Deshacibles > 0) || h.rehacible() != (c.Rehacibles > 0) {
			t.Errorf("%s: dice que se puede deshacer %v y rehacer %v", c.Nombre, h.deshacible(), h.rehacible())
		}
	}
}

// TestPegarAjustes y sus casos: por defecto, ni recorte ni giro.
func TestPegarAjustes(t *testing.T) {
	var casos casosDeEdicion
	casosDe(t, "edicion.json", &casos)
	for _, c := range casos.Pegar {
		if r := pegarAjustes(recetaDe(c.Destino), recetaDe(c.Copiada), c.Todo); !r.Igual(recetaDe(c.Queda)) {
			t.Errorf("%s: queda %v", c.Nombre, r.Pasos)
		}
	}
}

// TestRepetirUnLoteNoGiraDosVeces: qué hay que guardar en cada foto al reintentar.
func TestRepetirUnLoteNoGiraDosVeces(t *testing.T) {
	var casos casosDeEdicion
	casosDe(t, "edicion.json", &casos)
	for _, c := range casos.Lote {
		var previo *intento
		if c.Previo != nil {
			previo = &intento{base: recetaDe(c.Previo.Base), objetivo: recetaDe(c.Previo.Objetivo)}
		}
		i := recetaPendiente(recetaDe(c.Actual), girada, previo)
		switch {
		case c.Queda == nil && i != nil:
			t.Errorf("%s: ya estaba y se vuelve a guardar %v", c.Nombre, i.objetivo.Pasos)
		case c.Queda != nil && (i == nil || !i.objetivo.Igual(recetaDe(*c.Queda))):
			t.Errorf("%s: se guarda %v", c.Nombre, i)
		}
	}
}

// recetario es un servicio de recetas en memoria. `pierde` guarda la receta pero pierde
// la respuesta, como un corte de red a la vuelta.
type recetario struct {
	mu      sync.Mutex
	recetas map[string]api.Receta
	pierde  map[string]bool
}

var errCorte = errors.New("corte de red")

func (s *recetario) LeerReceta(_ context.Context, id string) (api.Receta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.recetas[id]
	if !ok {
		return api.RecetaVacia(), nil
	}
	return r.Clonar(), nil
}

func (s *recetario) GuardarReceta(_ context.Context, id string, r api.Receta) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recetas[id] = r.Clonar()
	if s.pierde[id] {
		delete(s.pierde, id)
		return "", errCorte
	}
	return r.Huella(), nil
}

// TestElLoteDeRecetasSeRepiteYSeDeshace: girar tres, con la respuesta de una perdida;
// repetir solo la que falló la deja a 90° y no a 180, y deshacer las devuelve a las tres
// salvo la que alguien editó después.
func TestElLoteDeRecetasSeRepiteYSeDeshace(t *testing.T) {
	s := &recetario{recetas: map[string]api.Receta{}, pierde: map[string]bool{"b": true}}
	var l recetasEnLote
	aplicar := func(ids []string) (hechas []recetaCambiada, fallidas []string) {
		var h hechasDeReceta
		_, fallidas = ui.EnTandas(ids, func(id string) error {
			c, err := l.una(t.Context(), s, "girar", id, girada)
			h.poner(c)
			return err
		}, ui.EnParalelo)
		return h.lista, fallidas
	}
	hechas, fallidas := aplicar([]string{"a", "b", "c"})
	if len(hechas) != 2 || !slices.Equal(fallidas, []string{"b"}) {
		t.Fatalf("hechas %d, fallidas %v", len(hechas), fallidas)
	}
	otra, fallidas := aplicar(fallidas)
	if len(otra) != 1 || len(fallidas) != 0 {
		t.Fatalf("el reintento: hechas %d, fallidas %v", len(otra), fallidas)
	}
	if una := recetaDe([]string{"giro:90"}); !s.recetas["b"].Igual(una) {
		t.Fatalf("repetir ha girado dos veces: %v", s.recetas["b"].Pasos)
	}
	if !otra[0].giro() {
		t.Error("no dice que se han cambiado el ancho y el alto")
	}
	hechas = append(hechas, otra...)
	s.recetas["c"] = conValor(s.recetas["c"], api.PasoExposicion, 1)
	devueltas, malas := deshacerRecetas(t.Context(), s, hechas)
	if len(devueltas) != 2 || malas != 1 || len(s.recetas["a"].Pasos)+len(s.recetas["b"].Pasos) != 0 {
		t.Errorf("deshacer devuelve %d, falla %d y deja %v", len(devueltas), malas, s.recetas)
	}
	if len(s.recetas["c"].Pasos) != 2 {
		t.Error("deshacer se ha llevado una edición posterior")
	}
	// Tras salir de la selección, girar es un giro nuevo.
	l.olvidar()
	aplicar([]string{"c"})
	if len(s.recetas["c"].Pasos) != 3 {
		t.Errorf("un giro nuevo deja %v", s.recetas["c"].Pasos)
	}
}

// TestEnderezarMideLoMismoQueLaWeb: el tamaño que queda en cada caso compartido, y a 0
// grados la misma imagen, píxel a píxel.
func TestEnderezarMideLoMismoQueLaWeb(t *testing.T) {
	var casos []struct {
		Ancho, Alto int
		Grados      float64
		Queda       [2]int
	}
	casosDe(t, "enderezar.json", &casos)
	for _, c := range casos {
		src := image.NewNRGBA(image.Rect(0, 0, c.Ancho, c.Alto))
		for i := range src.Pix {
			src.Pix[i] = uint8(i)
		}
		r := api.Receta{Version: 1, Pasos: []api.PasoReceta{{Tipo: api.PasoEnderezar, Params: map[string]float64{"grados": c.Grados}}}}
		m := fuenteDe(src, r, render.Previa{})
		if m.Rect.Dx() != c.Queda[0] || m.Rect.Dy() != c.Queda[1] {
			t.Errorf("%d×%d a %v° da %v y toca %v", c.Ancho, c.Alto, c.Grados, m.Rect.Size(), c.Queda)
		}
		if c.Grados == 0 && !slices.Equal(m.Pix, src.Pix) {
			t.Error("enderezar 0° ha cambiado la foto")
		}
	}
}
