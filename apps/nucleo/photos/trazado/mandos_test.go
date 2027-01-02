// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// casosDeMandos son lo que tiene que dar cada cuenta aquí y en el navegador. Para rehacerlos:
// `ACTUALIZAR_MANDOS=1 go test -run TestLosMandos`.
const casosDeMandos = "testdata/mandos.json"

type casoDeMandos struct {
	Que     string         `json:"que"`
	Paso    *model.Paso    `json:"paso,omitempty"`
	Marco   *Punto         `json:"marco,omitempty"`
	P       string         `json:"p,omitempty"`
	Medida  string         `json:"medida,omitempty"`
	V       float64        `json:"v,omitempty"`
	Nuevos  Params         `json:"nuevos,omitempty"`
	Accion  *Accion        `json:"accion,omitempty"`
	Pareja  []Pareja       `json:"parejas,omitempty"`
	Puntos  []Punto        `json:"puntos,omitempty"`
	Grados  float64        `json:"grados,omitempty"`
	Asa     *Asa           `json:"asa,omitempty"`
	Asas    []Asa          `json:"asas,omitempty"`
	Lado    *marco.Asa     `json:"lado,omitempty"`
	Cual    int            `json:"cual,omitempty"`
	L       string         `json:"l,omitempty"`
	Forma   string         `json:"forma,omitempty"`
	Medidas *Medidas       `json:"medidas,omitempty"`
	Opcion  [2]bool        `json:"opcion"`
	Sale    map[string]any `json:"sale"`
}

// hacer es la cuenta del caso.
func (c *casoDeMandos) hacer() map[string]any {
	var w, h float64
	if c.Marco != nil {
		w, h = c.Marco[0], c.Marco[1]
	}
	params := func(q Params) map[string]any { return map[string]any{"params": q} }
	paso := func(p model.Paso) map[string]any {
		m := params(p.Params)
		if p.Figura != "" {
			m["figura"] = p.Figura
		}
		if len(p.Paradas) > 0 {
			m["paradas"] = p.Paradas
		}
		if len(p.ParadasLinea) > 0 {
			m["paradaslinea"] = p.ParadasLinea
		}
		return m
	}
	// Con las curvas y lo que apriete la línea, tal como van en la receta.
	entera := func(p model.Paso) map[string]any { return map[string]any{"paso": p} }
	switch c.Que {
	case "nueva":
		return entera(Nueva(formasDePrueba[c.Forma], EstiloDe(c.Paso), c.Nuevos))
	case "figura":
		return entera(ConFigura(*c.Paso, formasDePrueba[c.Forma]))
	case "suyos":
		return params(SuyosDe(c.Paso))
	case "medidas":
		return map[string]any{
			"son":    MedidasDe(c.Paso.Params, w, h, *c.Lado),
			"params": ConMedidas(c.Paso.Params, w, h, *c.Lado, *c.Medidas),
		}
	case "medir":
		return map[string]any{"v": Medir(c.Paso.Params, c.P, c.Medida)}
	case "medido":
		return params(Medido(c.Paso.Params, c.P, c.Medida, c.V))
	case "con":
		return paso(Con(*c.Paso, c.Nuevos))
	case "accion":
		m := paso(c.Accion.En(*c.Paso))
		m["puesta"] = c.Accion.Puesta(*c.Paso)
		return m
	case "parejas":
		return params(Emparejados(c.Paso.Params, c.Pareja, c.P, c.V))
	case "asa":
		return map[string]any{"v": marco.Redondeado(c.Asa.Vale(c.Puntos[0]))}
	case "hacia":
		return map[string]any{"punto": HaciaDe(c.Puntos[0], c.Puntos[1], c.Grados)}
	case "giro":
		return map[string]any{"v": GiroDe(c.Puntos[0], c.Puntos[1], c.Puntos[2], c.Opcion[0])}
	case "arrastrada":
		return params(Arrastrada(w, h, c.Puntos[0], c.Puntos[1], c.Grados, c.Opcion[0], c.Opcion[1]))
	case "tendida":
		return params(Tendida(w, h, c.Puntos[0], c.Puntos[1], c.Opcion[0], c.Opcion[1]))
	case "cabo":
		return params(ConCabo(c.Paso.Params, w, h, c.Cual, c.Puntos[0], c.Opcion[0]))
	case "estirada":
		return params(Estirada(c.Paso.Params, w, h, *c.Lado, c.Puntos[0], c.Opcion[0]))
	case "dentro":
		caja := marco.De(c.Paso.Params, w, h, 1, 1)
		return map[string]any{
			"punto": EnFigura(caja, c.Paso.Params)(c.Puntos[0]), "vuelta": Sitio(caja, c.Paso.Params)(c.Puntos[0]),
		}
	case "apartadas":
		return map[string]any{"puntos": Apartadas(c.Paso.Params, w, h, c.V, c.Asas)}
	case "tinta":
		a, b, g := AsasDeTinta(c.Paso.Params, c.L, w, h)
		m := params(ConAsaDeTinta(c.Paso.Params, c.L, w, h, c.Cual, c.Puntos[0]))
		m["puntos"] = []Punto{a, b, g}
		return m
	}
	panic(c.Que)
}

// formasDePrueba son algunas de las que se eligen, como las lleva el catálogo del editor.
var formasDePrueba = map[string]model.Paso{
	"linea":      {Params: Params{"estirar": 0.01}, Curvas: []model.Curva{{Nudos: []float64{0, 0, 0.5, 0, 0, 0, 0, 0, 1, 0.5, 0, 0, 0, 0}}}},
	"rectangulo": {Figura: model.FiguraRectangulo, Params: Params{"esquina1": 0}},
	"triangulo":  {Figura: model.FiguraTriangulo, Params: Params{"punta": 0.5}},
	"qr":         {Figura: model.FiguraQR, Params: Params{"nivel": 1}, Texto: "https://sytue.eu"},
}

// casosAlAzar son siempre los mismos.
func casosAlAzar() []casoDeMandos {
	azar := rand.New(rand.NewPCG(17, 1)) //nolint:gosec // G404: son casos de prueba
	entre := func(a, b float64) float64 { return math.Round((a+azar.Float64()*(b-a))*1e3) / 1e3 }
	punto := func() Punto { return Punto{entre(-200, 1400), entre(-200, 1000)} }
	siONo := func() bool { return azar.IntN(2) == 1 }
	uno := func(de ...string) string { return de[azar.IntN(len(de))] }
	caja := func(mas Params) Params {
		q := Params{"x": entre(0, 1), "y": entre(0, 1), "ancho": entre(0.05, 0.9), "estirar": entre(0.1, 3), "angulo": entre(-180, 180)}
		if siONo() {
			q["inclinar"], q["espejoh"] = entre(-40, 40), float64(azar.IntN(2))
		}
		if siONo() {
			q["espejov"] = 1
		}
		for p, v := range mas {
			q[p] = v
		}
		return q
	}
	forma := func(figura string, mas Params) *model.Paso {
		return &model.Paso{Tipo: model.PasoTrazado, Figura: figura, Params: caja(mas)}
	}
	hoja := func() *Punto { return &Punto{math.Round(entre(300, 1600)), math.Round(entre(300, 1600))} }
	paradas := func() []float64 { return []float64{0, 0.2, 0.4, 0.1, 1, 0.3, 1, 0, 0, 0.5, 1, 0.9, 0.8, 0.7, 1} }
	var c []casoDeMandos
	for range 6 {
		tarta := forma(model.FiguraTarta, Params{"inicio": math.Round(entre(-360, 360)), "fin": math.Round(entre(-360, 360))})
		espiral := forma(model.FiguraEspiral, Params{"vueltas": entre(0, 9)})
		c = append(c,
			casoDeMandos{Que: "medir", Paso: tarta, P: "fin", Medida: MedidaTotal},
			casoDeMandos{Que: "medir", Paso: espiral, P: "vueltas", Medida: MedidaEnteras},
			casoDeMandos{Que: "medir", Paso: espiral, P: "vueltas", Medida: MedidaResto},
			casoDeMandos{Que: "medir", Paso: espiral, P: "ancho", Medida: MedidaAncho},
			casoDeMandos{Que: "medir", Paso: espiral, P: "ancho", Medida: MedidaAlto},
			casoDeMandos{Que: "medido", Paso: tarta, P: "fin", Medida: MedidaTotal, V: math.Round(entre(1, 360))},
			casoDeMandos{Que: "medido", Paso: espiral, P: "vueltas", Medida: MedidaEnteras, V: float64(azar.IntN(9))},
			casoDeMandos{Que: "medido", Paso: espiral, P: "vueltas", Medida: MedidaResto, V: float64(azar.IntN(359))},
			casoDeMandos{Que: "medido", Paso: espiral, P: "ancho", Medida: MedidaAncho, V: entre(0.1, 1)},
			casoDeMandos{Que: "medido", Paso: espiral, P: "ancho", Medida: MedidaAlto, V: entre(0.1, 1)},
		)
	}
	c = append(c, casoDeMandos{Que: "medir", Paso: forma(model.FiguraTarta, Params{"inicio": 90, "fin": 90}), P: "fin", Medida: MedidaTotal})
	for _, figura := range []string{model.FiguraRectangulo, model.FiguraBocadillo, model.FiguraBocadilloElipse, model.FiguraGota} {
		q := Params{"esquina1": 0.4, "clase1": 2, "cola": 0.3, "bola": 0.2}
		c = append(c,
			casoDeMandos{Que: "con", Paso: forma(figura, q), Nuevos: Params{"fijas": 1}},
			casoDeMandos{Que: "con", Paso: forma(figura, Params{"esquina1": 0.02, "esquina2": 0.9, "sueltas": 1, "cola": 0.05, "bola": 0.04, "fijas": 1}), Nuevos: Params{"fijas": 0}},
			casoDeMandos{Que: "con", Paso: forma(figura, q), Nuevos: Params{"sueltas": 1}},
			casoDeMandos{Que: "con", Paso: forma(figura, Params{"esquina1": 0.1, "esquina3": 0.7, "sueltas": 1}), Nuevos: Params{"sueltas": 1, "esquina2": 0.3}},
		)
	}
	for _, l := range []string{"", "l"} {
		tinta := map[string]string{"": "tinta", "l": "lineatinta"}[l]
		for de := range 6 {
			for a := range 6 {
				p := forma(model.FiguraElipse, Params{tinta: float64(de), l + "r": entre(0, 1), l + "g": entre(0, 1), l + "b": entre(0, 1)})
				if de > model.TintaLisa {
					for i, n := range sitios {
						p.Params[l+n] = sitioDeOficio(de)[i]
					}
					if siONo() {
						p.Params[l+"x1"] = entre(0, 1)
					}
					if l == "" {
						p.Paradas = paradas()
					} else {
						p.ParadasLinea = paradas()
					}
				}
				if siONo() {
					p.Params["grosor"] = 0.01
				}
				c = append(c, casoDeMandos{Que: "con", Paso: p, Nuevos: Params{tinta: float64(a)}})
			}
		}
	}
	for range 4 {
		flecha := forma(model.FiguraFlecha, Params{"extremo1": 1, "largo1": entre(0, 2), "extremo2": 3, "largo2": entre(0, 2), "hondo1": entre(-1, 1), "punta1": 2, "talla2": 3})
		conColores := forma(model.FiguraElipse, Params{"tinta": 2, "x0": entre(0, 1), "y0": entre(0, 1), "x1": entre(0, 1), "y1": entre(0, 1)})
		conColores.Paradas, conColores.ParadasLinea = paradas(), paradas()
		giro := map[string]Valor{"x0": {"y0", -1, 1}, "y0": {"x0", 1, 0}, "x1": {"y1", -1, 1}, "y1": {"x1", 1, 0}}
		c = append(c,
			casoDeMandos{Que: "accion", Paso: flecha, Accion: &Accion{Pone: map[string]Valor{"largo1": {"largo2", 1, 0}, "largo2": {"largo1", 1, 0}, "talla1": {"talla2", 1, 0}, "talla2": {"talla1", 1, 0}}}},
			casoDeMandos{Que: "accion", Paso: flecha, Accion: &Accion{Pone: map[string]Valor{"largo1": {"largo2", 9, 1}, "hondo2": {"", 0, -7}}}},
			casoDeMandos{Que: "accion", Paso: conColores, Accion: &Accion{Pone: giro}},
			casoDeMandos{Que: "accion", Paso: conColores, Accion: &Accion{Pone: map[string]Valor{}, Invierte: "paradas"}},
			casoDeMandos{Que: "accion", Paso: conColores, Accion: &Accion{Pone: map[string]Valor{}, Invierte: ParadasDeLinea}},
			casoDeMandos{Que: "accion", Paso: conColores, Accion: &Accion{Figura: model.FiguraTarta, Pone: map[string]Valor{"inicio": {"", 0, 90}, "radio": {"", 0, 0.5}}}},
			casoDeMandos{Que: "parejas", Paso: flecha, Pareja: []Pareja{{{"largo1", 1, 0}, {"largo2", 1, 0}}, {{"hondo1", 1, 0}, {"hondo2", -1, 0.5}}}, P: uno("largo1", "largo2", "hondo1", "talla2"), V: entre(-1, 1)},
			casoDeMandos{Que: "parejas", Paso: forma(model.FiguraTrapecio, Params{"izquierda": 0.2, "derecha": 0.7}), Pareja: []Pareja{{{"izquierda", 1, 0}, {"derecha", -1, 1}}}, P: uno("izquierda", "derecha"), V: entre(0, 1)},
		)
	}
	c = append(c,
		casoDeMandos{Que: "accion", Paso: forma("", Params{"raya1": 3, "hueco1": 2}), Accion: &Accion{Pone: map[string]Valor{"raya1": {"", 0, 3}, "hueco1": {"", 0, 2}, "raya2": {"", 0, 0}}}},
	)
	for i := range 24 {
		a := &Asa{Param: "p", En: punto(), Desde: punto(), Hasta: punto(), V0: entre(-1, 1), V1: entre(-1, 4), Gira: i%2 == 1}
		if i == 4 {
			a.Hasta = a.Desde
		}
		c = append(c,
			casoDeMandos{Que: "asa", Asa: a, Puntos: []Punto{punto()}},
			casoDeMandos{Que: "hacia", Puntos: []Punto{punto(), punto()}, Grados: entre(-180, 180)},
			casoDeMandos{Que: "giro", Puntos: []Punto{punto(), punto(), {entre(-300, 300), entre(-300, 300)}}, Opcion: [2]bool{siONo()}},
			casoDeMandos{Que: "arrastrada", Marco: hoja(), Puntos: []Punto{punto(), {entre(-300, 300), entre(-300, 300)}}, Grados: float64(azar.IntN(2)) * entre(-180, 180), Opcion: [2]bool{siONo(), siONo()}},
			casoDeMandos{Que: "tendida", Marco: hoja(), Puntos: []Punto{punto(), punto()}, Opcion: [2]bool{siONo(), siONo()}},
			casoDeMandos{Que: "estirada", Marco: hoja(), Paso: forma(model.FiguraElipse, Params{"grosor": entre(0, 0.1), "conescala": float64(azar.IntN(2))}), Lado: &marco.Asas[azar.IntN(8)], Puntos: []Punto{punto()}, Opcion: [2]bool{siONo()}},
			casoDeMandos{Que: "cabo", Marco: hoja(), Paso: forma(model.FiguraElipse, nil), Cual: i % 2, Puntos: []Punto{punto()}, Opcion: [2]bool{siONo()}},
			casoDeMandos{Que: "dentro", Marco: hoja(), Paso: forma(model.FiguraElipse, nil), Puntos: []Punto{punto()}},
		)
		l := uno("", "l")
		c = append(c, casoDeMandos{Que: "tinta", L: l, Marco: &Punto{entre(100, 900), entre(100, 900)}, Paso: forma(model.FiguraElipse, Params{
			l + "x0": entre(0, 1), l + "y0": entre(0, 1), l + "x1": entre(0, 1), l + "y1": entre(0, 1), l + "grueso": entre(0.2, 3),
		}), Cual: i % 3, Puntos: []Punto{punto()}})
	}
	recta := formasDePrueba["linea"]
	recta.Tipo, recta.Params = model.PasoTrazado, Params{"x": 0.5, "y": 0.5, "ancho": 0.3, "estirar": 0.01, "lineatinta": 1, "lr": 0.4, "grosor": 0.02}
	conTodo := forma(model.FiguraEstrella, Params{
		"lados": 7, "radio": 0.3, "opacidad": 0.6, "tinta": 2, "x0": 0.1, "r": 0.2, "g": 0.3, "b": 0.4,
		"lineatinta": 1, "lr": 0.9, "grosor": 0.01, "raya1": 3, "punta2": 1,
	})
	conTodo.Paradas, conTodo.ParadasLinea, conTodo.Puntos = paradas(), paradas(), []float64{0, 0.2, 1, 1}
	conTodo.Nombre, conTodo.Mezcla = "La mía", "multiplicar"
	for _, p := range []*model.Paso{conTodo, &recta, forma(model.FiguraRectangulo, Params{"r": 0.7, "esquina1": 0.3}), forma(model.FiguraQR, Params{"nivel": 2, "lineatinta": 1})} {
		c = append(c, casoDeMandos{Que: "suyos", Paso: p})
		for _, f := range []string{"linea", "rectangulo", "triangulo", "qr"} {
			c = append(c, casoDeMandos{Que: "nueva", Paso: p, Forma: f}, casoDeMandos{Que: "figura", Paso: p, Forma: f})
		}
	}
	c = append(c, casoDeMandos{Que: "nueva", Paso: conTodo, Forma: "triangulo", Nuevos: Params{"punta": 0.2}})
	for i := range 12 {
		ancla := marco.Asa{i%3 - 1, i/3%3 - 1}
		c = append(c, casoDeMandos{Que: "medidas", Marco: hoja(), Paso: forma(model.FiguraElipse, nil), Lado: &ancla, Medidas: &Medidas{entre(0, 900), entre(0, 900), entre(1, 700), entre(1, 700)}})
	}
	// Unas encima de otras, y encima de las de estirar.
	for i, p := range []*model.Paso{
		forma(model.FiguraEstrella, Params{"lados": 5, "radio": 0.45}), forma(model.FiguraRosquilla, Params{"radio": 0.5}),
		forma(model.FiguraRectangulo, nil), forma(model.FiguraGota, Params{"bola": 0.7, "punta": 0.5}), forma(model.FiguraCorazon, Params{"lobulos": 0.5}),
		forma(model.FiguraEstrella, Params{"lados": 5, "radio": 0.45}),
	} {
		m := hoja()
		p.Params["x"], p.Params["y"], p.Params["ancho"] = 0.5, 0.5, 0.4
		caja := marco.De(p.Params, m[0], m[1], 1, 1)
		uno := []float64{0.5, 1, 2}[i%3]
		if i == 5 { // de lejos, todas están encima de todas
			uno = 40
		}
		c = append(c, casoDeMandos{Que: "apartadas", Marco: m, Paso: p, V: uno, Asas: AsasDe(p, caja.W, caja.H, max(m[0], m[1]))})
	}
	return append(c,
		casoDeMandos{Que: "arrastrada", Marco: &Punto{800, 600}, Puntos: []Punto{{100, 100}, {0, 0}}},
		casoDeMandos{Que: "tendida", Marco: &Punto{800, 600}, Puntos: []Punto{{100, 100}, {100, 100}}},
	)
}

// enJSON es un valor tal como se lee del fichero.
func enJSON(t *testing.T, v any) (sale any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err == nil {
		err = json.Unmarshal(b, &sale)
	}
	if err != nil {
		t.Fatal(err)
	}
	return sale
}

func parecidos(a, b any) bool {
	switch x := a.(type) {
	case float64:
		y, si := b.(float64)
		return si && math.Abs(x-y) < 2e-6*max(1, math.Abs(x))
	case []any:
		y, si := b.([]any)
		if !si || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !parecidos(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, si := b.(map[string]any)
		if !si || len(x) != len(y) {
			return false
		}
		for k := range x {
			if !parecidos(x[k], y[k]) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(a, b)
}

func TestLosMandosHacenLoMismoAquiYEnElNavegador(t *testing.T) {
	if os.Getenv("ACTUALIZAR_MANDOS") != "" {
		casos := casosAlAzar()
		for i := range casos {
			casos[i].Sale = casos[i].hacer()
		}
		b, err := json.Marshal(casos)
		if err == nil {
			err = os.WriteFile(casosDeMandos, append(b, '\n'), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(casosDeMandos)
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoDeMandos
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	for i := range casos {
		if sale := enJSON(t, casos[i].hacer()); !parecidos(sale, enJSON(t, casos[i].Sale)) {
			t.Errorf("%d %s: sale %v, y tenía que ser %v", i, casos[i].Que, sale, casos[i].Sale)
		}
	}
}
