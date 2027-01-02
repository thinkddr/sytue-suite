// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// casoDeDibujo es una capa y sus líneas, que son las mismas en el navegador.
type casoDeDibujo struct {
	Nombre   string     `json:"nombre"`
	Paso     model.Paso `json:"paso"`
	Casillas int        `json:"casillas"`
	Puntos   [][]Punto  `json:"lineas"`
	Borde    [][]Punto  `json:"borde"`
}

func enSeis(lineas [][]Punto) [][]Punto {
	sale := make([][]Punto, len(lineas))
	for i, l := range lineas {
		sale[i] = make([]Punto, len(l))
		for k, p := range l {
			sale[i][k] = Punto{redondo(p[0]), redondo(p[1])}
		}
	}
	return sale
}

func casosDeDibujo() []casoDeDibujo {
	movida := MallaNueva(3, 2)
	movida.Nudos[1].Vista = Cruz{Punto{0.4, 0.1}, [4]Punto{{-0.1, 0.05}, {0.1, 0.1}, {0, -0.1}, {0.05, 0.2}}}
	dos := capa(model.PasoPlanos, map[string]float64{"caras": 2})
	dos.Puntos = []float64{0, 0, 0.5, 0.2, 1, 0, 0, 1, 0.6, 0.8, 1, 1, 0, 0, 0.5, 0, 1, 0, 0, 1, 0.5, 1, 1, 1}
	cuadro := capa(model.PasoProyeccion, map[string]float64{"modo": 0})
	cuadro.Puntos = []float64{0.1, 0.2, 0.9, 0.1, 0.7, 0.8, 0.2, 0.9}
	redonda := func(giro, cabeceo, alabeo, campo float64) model.Paso {
		return capa(model.PasoProyeccion, map[string]float64{"modo": 1, "giro": giro, "cabeceo": cabeceo, "alabeo": alabeo, "campo": campo})
	}
	anclas := capa(model.PasoAnclas, map[string]float64{"fuera": 0})
	anclas.Puntos = []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.5, 0.5, 0.5}
	return []casoDeDibujo{
		{Nombre: "una malla", Paso: movida.En(capa(model.PasoMalla, map[string]float64{})), Casillas: 1},
		{Nombre: "dos planos", Paso: dos, Casillas: 3},
		{Nombre: "sin cuadrícula", Paso: dos, Casillas: 1},
		{Nombre: "un cuadro", Paso: cuadro, Casillas: 4},
		{Nombre: "de frente", Paso: redonda(0, 0, 0, 90)},
		{Nombre: "ladeada", Paso: redonda(40, 30, 20, 70)},
		{Nombre: "donde da la vuelta", Paso: redonda(170, -10, 0, 90)},
		{Nombre: "unas anclas", Paso: anclas},
	}
}

// VISTO EN ROJO (2026-12-29): con las asas de los lados al revés, sin partir donde da la vuelta, y sin
// que el cuadro sea en perspectiva.
func TestElDibujoEsElDelNavegador(t *testing.T) {
	const fichero = "testdata/dibujo.json"
	casos := casosDeDibujo()
	for i := range casos {
		if err := casos[i].Paso.Valida(); err != nil {
			t.Fatalf("%s: %v", casos[i].Nombre, err)
		}
		casos[i].Puntos = enSeis(Lineas(casos[i].Paso, casos[i].Casillas))
		casos[i].Borde = enSeis(Borde(casos[i].Paso))
	}
	if os.Getenv("ACTUALIZAR_DIBUJO") != "" {
		b, err := json.Marshal(casos)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fichero, append(b, '\n'), 0o644); err != nil { //nolint:gosec // G306: es del repositorio
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(fichero)
	if err != nil {
		t.Fatal(err)
	}
	var escritos []casoDeDibujo
	if err := json.Unmarshal(b, &escritos); err != nil {
		t.Fatal(err)
	}
	if len(escritos) != len(casos) {
		t.Fatalf("hay %d casos escritos, y son %d", len(escritos), len(casos))
	}
	for i, c := range casos {
		if !reflect.DeepEqual(c.Puntos, escritos[i].Puntos) || !reflect.DeepEqual(c.Borde, escritos[i].Borde) {
			t.Errorf("%s: las líneas han cambiado; ACTUALIZAR_DIBUJO=1 las escribe", c.Nombre)
		}
	}
}

func TestUnaVistaDeLaOtraClase(t *testing.T) {
	plana := capa(model.PasoProyeccion, map[string]float64{"modo": 0, "estirar": 2, "opacidad": 0.5})
	plana.Puntos = []float64{0.1, 0.2, 0.9, 0.1, 0.7, 0.8, 0.2, 0.9}
	redonda := ConModo(plana, 1)
	if es := (map[string]float64{"modo": 1, "giro": 0, "cabeceo": 0, "alabeo": 0, "campo": 90, "estirar": 2, "opacidad": 0.5}); !reflect.DeepEqual(redonda.Params, es) {
		t.Errorf("la redonda lleva %v", redonda.Params)
	}
	otra := ConModo(redonda, 0)
	if es := []float64{0, 0, 1, 0, 1, 1, 0, 1}; !reflect.DeepEqual(otra.Puntos, es) || len(otra.Params) != 3 {
		t.Errorf("la plana lleva %v y %v", otra.Puntos, otra.Params)
	}
	for _, p := range []model.Paso{redonda, otra} {
		if err := p.Valida(); err != nil {
			t.Error(err)
		}
	}
	if plana.Params["modo"] != 0 || plana.Puntos[0] != 0.1 {
		t.Error("ha tocado la de partida")
	}
}

func TestQueAsasEnsenyaUnNudo(t *testing.T) {
	m := MallaNueva(3, 3)
	for n, son := range map[int][]int{0: {Derecha, Abajo}, 4: {Izquierda, Derecha, Arriba, Abajo}, 5: {Izquierda, Arriba, Abajo}, 7: {Izquierda, Derecha, Arriba}} {
		if hay := m.AsasQueSalen(n); !reflect.DeepEqual(hay, son) {
			t.Errorf("el nudo %d enseña %v, y son %v", n, hay, son)
		}
	}
	m = m.movida([]int{4}, Punto{0, 0.25}, false) // lo que se ve, y no de dónde sale
	cerca(t, "la punta de un asa", m.Nudos[4].Punta(Derecha), Punto{0.5 + 0.5/3, 0.75}, 1e-6)
}

func TestLoQueSeVeDeUnaVistaEsLoQueAbarcaSuContorno(t *testing.T) {
	// Mirando al frente con 90°, el horizonte se ve de 45° a la izquierda a 45° a la derecha.
	p := capa(model.PasoProyeccion, map[string]float64{"modo": 1, "giro": 0, "cabeceo": 0, "alabeo": 0, "campo": 90})
	l := Lineas(p, 1)
	if len(l) != 1 {
		t.Fatalf("son %d líneas", len(l))
	}
	menor, mayor, arriba := 1.0, 0.0, 1.0
	for _, q := range l[0] {
		menor, mayor, arriba = min(menor, q[0]), max(mayor, q[0]), min(arriba, q[1])
	}
	if math.Abs(menor-0.375) > 1e-9 || math.Abs(mayor-0.625) > 1e-9 {
		t.Errorf("abarca de %g a %g", menor, mayor)
	}
	// Y a lo alto, lo que toca a una vista de tres por dos.
	if es := 0.5 - math.Atan(1/1.5)/math.Pi; math.Abs(arriba-es) > 1e-9 {
		t.Errorf("llega arriba a %g y tenía que ser %g", arriba, es)
	}
	a := Punto{0.8, 0.3}
	cerca(t, "a donde mira", Mira(Mirando(p, a).Params), a, 1e-6)
	cerca(t, "de donde no pasa", Mira(Mirando(p, Punto{-2, 7}).Params), Punto{0, 1}, 1e-6)
	if p.Params["giro"] != 0 {
		t.Error("ha tocado la de partida")
	}
}
