// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// casosDeNudos son lo que tiene que dar cada cuenta aquí y en el navegador. Para rehacerlos:
// `ACTUALIZAR_NUDOS=1 go test -run TestLosNudosALaVista`.
const casosDeNudos = "testdata/nudos.json"

type casoDeNudos struct {
	Que      string       `json:"que"`
	Marco    Punto        `json:"marco"`
	Pasos    []model.Paso `json:"pasos"`
	Elegidos []int        `json:"elegidos,omitempty"`
	Puntos   []Punto      `json:"puntos,omitempty"`
	Cerca    float64      `json:"cerca,omitempty"`
	DeCurvas bool         `json:"decurvas,omitempty"`
	// Ahora son las capas después del cambio, y Base, las de antes del gesto.
	Ahora []model.Paso `json:"ahora,omitempty"`
	Base  []model.Paso `json:"base,omitempty"`
	Sale  any          `json:"sale"`
}

func (c casoDeNudos) hacer() any {
	w, h := c.Marco[0], c.Marco[1]
	v := VistaDe(c.Pasos, w, h)
	switch c.Que {
	case "vista":
		type nudo struct {
			Capa    int   `json:"capa"`
			Cabo    bool  `json:"cabo"`
			P       Punto `json:"p"`
			Antes   Punto `json:"antes"`
			Despues Punto `json:"despues"`
			Clase   int   `json:"clase"`
		}
		nudos := []nudo{}
		for _, x := range v {
			for i, n := range x.Nudos {
				nudos = append(nudos, nudo{x.Capa, v.EsCabo(x.Primero + i), n.P, n.Antes, n.Despues, n.Clase})
			}
		}
		return map[string]any{"nudos": nudos, "asas": append([]AsaALaVista{}, v.Asas(c.Elegidos)...)}
	case "tocar":
		toques := []Toque{}
		for _, p := range c.Puntos {
			toques = append(toques, v.Tocar(p, c.Cerca, c.Elegidos))
		}
		return toques
	case "lazo":
		return append([]int{}, v.EnElLazo(c.Puntos)...)
	case "caja":
		q, hay := v.Caja(c.Elegidos, w, h, c.DeCurvas)
		if !hay {
			return nil
		}
		return q
	case "dentro":
		return ConLoDeDentro(c.Base, c.Pasos, c.Ahora, w, h)
	}
	return nil
}

func TestLosNudosALaVista(t *testing.T) {
	if os.Getenv("ACTUALIZAR_NUDOS") != "" {
		crudo, err := json.Marshal(nuevosCasosDeNudos(t))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(casosDeNudos, append(crudo, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	crudo, err := os.ReadFile(casosDeNudos)
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoDeNudos
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	for i, c := range casos {
		if sale := enJSON(t, c.hacer()); !parecidos(sale, c.Sale) {
			t.Errorf("caso %d, %s: sale %v; se quería %v", i, c.Que, sale, c.Sale)
		}
	}
}

func nuevosCasosDeNudos(t *testing.T) []casoDeNudos {
	m := Punto{marcoW, marcoH}
	onda := Curva{Nudos: []Nudo{
		{P: Punto{50, 100}, Antes: Punto{50, 100}, Despues: Punto{80, 40}},
		suave(Punto{120, 60}, Punto{150, 100}, Punto{180, 140}),
		{P: Punto{250, 100}, Antes: Punto{220, 160}, Despues: Punto{250, 100}},
	}}
	cerrada := Curva{Cerrada: true, Nudos: []Nudo{
		suave(Punto{300, 250}, Punto{300, 200}, Punto{300, 150}),
		{P: Punto{360, 120}, Antes: Punto{360, 120}, Despues: Punto{360, 120}, Clase: model.NudoListo},
		{P: Punto{370, 260}, Antes: Punto{380, 240}, Despues: Punto{340, 280}},
	}}
	capas := []model.Paso{enCapa(t, true, onda, picos(true, Punto{40, 200}, Punto{90, 200}, Punto{90, 260})), figuraEnMarco(model.FiguraElipse, nil), enCapa(t, false, cerrada)}
	casos := []casoDeNudos{
		{Que: "vista", Pasos: capas, Elegidos: []int{0, 4, 6}},
		{Que: "vista", Pasos: capas},
		{Que: "vista", Pasos: capas[1:2]},
		{Que: "tocar", Pasos: capas, Elegidos: []int{1, 7}, Cerca: 6, Puntos: []Punto{
			{51, 98}, {150, 104}, {178, 138}, {122, 60}, {80, 42}, {220, 158}, {252, 103}, {64, 203}, {65, 193}, {66, 231}, {301, 247}, {300, 152}, {340, 279}, {360, 190}, {200, 150}, {0, 0},
		}},
		{Que: "tocar", Pasos: capas, Cerca: 6, Puntos: []Punto{{178, 138}, {122, 60}, {341, 279}}},
		{Que: "lazo", Pasos: capas, Puntos: []Punto{{0, 80}, {170, 80}, {170, 150}, {60, 210}, {0, 220}}},
		{Que: "lazo", Pasos: capas, Puntos: []Punto{{0, 0}, {400, 0}, {400, 300}, {0, 300}}},
		{Que: "caja", Pasos: capas, Elegidos: []int{0, 1}},
		{Que: "caja", Pasos: capas, Elegidos: []int{0, 1}, DeCurvas: true},
		{Que: "caja", Pasos: capas, Elegidos: []int{0, 2}, DeCurvas: true},
		{Que: "caja", Pasos: capas, Elegidos: []int{3, 4, 5}, DeCurvas: true},
		{Que: "caja", Pasos: capas, Elegidos: []int{0, 6, 7, 8}, DeCurvas: true},
		{Que: "caja", Pasos: capas, Elegidos: []int{4}},
	}
	a := figuraEnMarco(model.FiguraRectangulo, Params{"angulo": 30, "estirar": 0.4, "espejoh": 1})
	b := figuraEnMarco(model.FiguraTriangulo, Params{"x": 0.6, "punta": 0.2, "inclinar": 15})
	una := juntadas(t, Junta{Que: "componer", Op: model.JuntaResta}, a, b)[0]
	dos := juntadas(t, Junta{Que: "componer"}, figuraEnMarco(model.FiguraElipse, Params{"y": 0.2}), una)[0]
	con := func(p model.Paso, q Params) model.Paso {
		p.Params = conEstos(p.Params, q)
		return p
	}
	grupo := func(ps ...model.Paso) model.Paso { return model.Paso{Tipo: model.PasoGrupo, Pasos: ps} }
	estrecha := ConSitio(una, conEstos(una.Params, Params{"ancho": 0.0005}), m[0], m[1])
	return conSalidas(slices.Concat(casos, []casoDeNudos{
		{Que: "dentro", Pasos: []model.Paso{a, una}, Ahora: []model.Paso{a, con(una, Params{"x": 0.3, "y": 0.7})}},
		{Que: "dentro", Pasos: []model.Paso{a, una}, Ahora: []model.Paso{a, con(una, Params{"ancho": 0.4, "estirar": 0.3, "angulo": -70, "espejov": 1})}},
		{Que: "dentro", Pasos: []model.Paso{grupo(a, dos)}, Ahora: []model.Paso{grupo(a, con(dos, Params{"ancho": 0.2, "estirar": 1.4, "angulo": 40, "inclinar": 20, "espejoh": 1}))}},
		// Una dentro de otra, movida ella sola.
		{Que: "dentro", Pasos: []model.Paso{dos}, Ahora: []model.Paso{func() model.Paso {
			x := dos
			x.Pasos = []model.Paso{dos.Pasos[0], con(dos.Pasos[1], Params{"x": 0.2})}
			return x
		}()}},
		// Cambiarle el color no mueve nada, y lo que ya viene movido tampoco.
		{Que: "dentro", Pasos: []model.Paso{una}, Ahora: []model.Paso{con(una, Params{"r": 1})}},
		{Que: "dentro", Pasos: []model.Paso{una}, Ahora: []model.Paso{ConSitio(una, conEstos(una.Params, Params{"x": 0.1}), m[0], m[1])}},
		// Al ensanchar la que se había estrechado, lo de dentro sale de cómo era.
		{Que: "dentro", Base: []model.Paso{una}, Pasos: []model.Paso{estrecha}, Ahora: []model.Paso{con(estrecha, una.Params)}},
		// Una copia en otro sitio, de una que sigue en el suyo.
		{Que: "dentro", Pasos: []model.Paso{una, una}, Ahora: []model.Paso{una, con(una, Params{"x": 0.2})}},
	}), m)
}

// conEstos son unos parámetros con otros encima.
func conEstos(q, mas Params) Params {
	sale := Params{}
	for _, x := range []Params{q, mas} {
		for n, v := range x {
			sale[n] = v
		}
	}
	return sale
}

func conSalidas(casos []casoDeNudos, m Punto) []casoDeNudos {
	for i := range casos {
		casos[i].Marco = m
		casos[i].Sale = casos[i].hacer()
	}
	return casos
}

// Lo que se guarda en los casos tiene que ser verdad, y no solo lo mismo en los dos sitios.
func TestLoQueSeToca(t *testing.T) {
	capas := []model.Paso{enCapa(t, true, picos(true, Punto{100, 100}, Punto{200, 100}, Punto{200, 200}, Punto{100, 200}))}
	v := VistaDe(capas, marcoW, marcoH)
	for _, c := range []struct {
		p      Punto
		quiere Toque
	}{
		{Punto{203, 98}, Toque{Que: TocaNudo, Nudo: 1}},
		{Punto{150, 103}, Toque{Que: TocaTramo, Nudo: 0}},
		{Punto{98, 150}, Toque{Que: TocaTramo, Nudo: 3}},
		{Punto{150, 150}, Toque{}},
	} {
		if sale := v.Tocar(c.p, 5, nil); sale != c.quiere {
			t.Errorf("en %v hay %+v; se quería %+v", c.p, sale, c.quiere)
		}
	}
	if q, _ := v.Caja([]int{0, 1, 2, 3}, marcoW, marcoH, false); !parecidos(enJSON(t, q), enJSON(t, Params{"x": 0.375, "y": 0.5, "ancho": 0.25, "estirar": 1})) {
		t.Errorf("la caja es %v", q)
	}
	if cuales := v.EnElLazo([]Punto{{50, 50}, {250, 50}, {250, 150}, {50, 150}}); !slices.Equal(cuales, []int{0, 1}) {
		t.Errorf("rodea %v", cuales)
	}
	if v.Cuantos() != 4 || v.EsCabo(0) {
		t.Errorf("hay %d, y no tienen cabos", v.Cuantos())
	}
	// Lo de dentro de una compuesta va a donde vaya su caja.
	una := juntadas(t, Junta{Que: "componer"}, figuraEnMarco(model.FiguraElipse, nil))[0]
	movida := una
	movida.Params = conEstos(una.Params, Params{"x": 0.75})
	sale := ConLoDeDentro(nil, []model.Paso{una}, []model.Paso{movida}, marcoW, marcoH)
	if x := sale[0].Pasos[0].Params["x"]; x != 0.75 || una.Pasos[0].Params["x"] != 0.5 {
		t.Errorf("lo de dentro está en %v", x)
	}
	c := marco.De(sale[0].Pasos[0].Params, marcoW, marcoH, 1, 1)
	if math.Abs(c.W-100) > 1e-3 || math.Abs(c.H-100) > 1e-3 {
		t.Errorf("y mide %v×%v", c.W, c.H)
	}
}

// Al cambiar lo de dentro, la caja se ciñe a lo que se ve, y lo que no ha cambiado se queda como estaba.
func TestCenyirLasCompuestas(t *testing.T) {
	a, b := figuraEnMarco(model.FiguraElipse, nil), figuraEnMarco(model.FiguraRectangulo, Params{"x": 0.6})
	una := juntadas(t, Junta{Que: "componer"}, a, b)[0]
	girada := ConSitio(una, conEstos(una.Params, Params{"angulo": 90, "tinta": 2, "x0": 0, "y0": 0, "x1": 1, "y1": 1}), marcoW, marcoH)
	for _, p := range []model.Paso{una, girada} {
		grupo := []model.Paso{{Tipo: model.PasoGrupo, Pasos: []model.Paso{p}}, una}
		if sale := Cenyidas(grupo, grupo, marcoW, marcoH); &sale[0] != &grupo[0] {
			t.Error("no había cambiado nada")
		}
		otra := p
		otra.Pasos = []model.Paso{p.Pasos[0], func() model.Paso {
			x := p.Pasos[1]
			x.Params = conEstos(x.Params, Params{"x": 0.7, "y": 0.6})
			return x
		}()}
		sale := Cenyidas(grupo, []model.Paso{{Tipo: model.PasoGrupo, Pasos: []model.Paso{otra}}, una}, marcoW, marcoH)
		q := sale[0].Pasos[0]
		_, c, _ := enElMarco(&q, marcoW, marcoH)
		toda, _ := c.a(EnFigura(marco.De(q.Params, marcoW, marcoH, 1, 1), q.Params)).caja()
		m := marco.De(q.Params, marcoW, marcoH, 1, 1)
		if !casi(toda.Min, Punto{}, 0.01) || !casi(toda.Max, Punto{m.W, m.H}, 0.01) || q.Params["angulo"] != p.Params["angulo"] {
			t.Errorf("ocupa %v de una caja de %v×%v, %v", toda, m.W, m.H, q.Params)
		}
		if p.Params["tinta"] == 2 && !casi(dondeAcaba(&p, "", "1"), dondeAcaba(&q, "", "1"), 0.01) {
			t.Error("el degradado se ha movido")
		}
	}
}
