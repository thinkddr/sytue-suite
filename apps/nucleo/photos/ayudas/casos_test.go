// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ayudas

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// casos son los que pasan las dos cuentas: lo que entra y lo que tiene que salir.
type casos struct {
	Compases    []deCompas     `json:"compases"`
	Marcas      []deMarcas     `json:"marcas"`
	Cuadriculas []deCuadricula `json:"cuadriculas"`
	Medidas     []deMedida     `json:"medidas"`
	Objetos     []deObjeto     `json:"objetos"`
	Pegadas     []dePegada     `json:"pegadas"`
	Candidatas  []deCandidatas `json:"candidatas"`
	Siguen      []deSeguir     `json:"siguen"`
}

type deCompas struct {
	Unidad  float64 `json:"unidad"`
	Escala  float64 `json:"escala"`
	Enteras bool    `json:"enteras"`
	Sale    Compas  `json:"sale"`
}

type deMarcas struct {
	Desde  float64 `json:"desde"`
	Hasta  float64 `json:"hasta"`
	Origen float64 `json:"origen"`
	Unidad float64 `json:"unidad"`
	Compas Compas  `json:"compas"`
	Sale   []Marca `json:"sale"`
	// Cerca es la más cercana a cada uno de esos sitios.
	Sitios Punto `json:"sitios"`
	Cerca  Punto `json:"cerca"`
}

type deCuadricula struct {
	Q        numeros    `json:"q"`
	Hoja     Punto      `json:"hoja"`
	Minimo   float64    `json:"minimo"`
	Gruesas  [][]Tramo  `json:"gruesas"`
	Finas    [][]Tramo  `json:"finas"`
	Margenes *Caja      `json:"margenes"`
	Casillas []Caja     `json:"casillas"`
	Rumbos   []float64  `json:"rumbos"`
	Rectas   [][2]Punto `json:"rectas"`
}

type deMedida struct {
	A          Caja    `json:"a"`
	B          Caja    `json:"b"`
	Entre      Medida  `json:"entre"`
	Separacion []Tramo `json:"separacion"`
}

type deObjeto struct {
	Paso      model.Paso `json:"paso"`
	Hoja      Punto      `json:"hoja"`
	Mide      *Punto     `json:"mide"`
	Sale      *Objeto    `json:"sale"`
	Area      float64    `json:"area"`
	Perimetro float64    `json:"perimetro"`
	Dentro    []deDentro `json:"dentro"`
}

type deDentro struct {
	Punto Punto `json:"punto"`
	Si    bool  `json:"si"`
}

type deCandidatas struct {
	Iman      Iman   `json:"iman"`
	Ramas     []Rama `json:"ramas"`
	Movidas   []int  `json:"movidas"`
	Recientes []int  `json:"recientes"`
	Sale      []int  `json:"sale"`
}

type deSeguir struct {
	Cuales []int `json:"cuales"`
	Antes  []int `json:"antes"`
	Ahora  []int `json:"ahora"`
	Sale   []int `json:"sale"`
}

type dePegada struct {
	Iman    Iman          `json:"iman"`
	Ayudas  *model.Ayudas `json:"ayudas"`
	Hoja    Punto         `json:"hoja"`
	Capas   []model.Paso  `json:"capas"`
	Cogido  *Caja         `json:"cogido"`
	Entera  *Caja         `json:"entera"`
	Punto   Punto         `json:"punto"`
	Ejes    [2]bool       `json:"ejes"`
	Fijo    *Punto        `json:"fijo"`
	Hacia   [2]int        `json:"hacia"`
	Sale    Pegada        `json:"sale"`
	Recta   Pegada        `json:"recta"`
	Cuadrar Punto         `json:"cuadrar"`
}

var reglasDePrueba = [2]Compas{{100, 10}, {100, 10}}

// hacerCasos los inventa, siempre los mismos.
func hacerCasos() (c casos) {
	azar := rand.New(rand.NewPCG(116, 3)) //nolint:gosec // son casos de prueba
	entre := func(a, b float64) float64 { return math.Round((a+(b-a)*azar.Float64())*1e4) / 1e4 }
	suerte := func() bool { return azar.IntN(2) == 0 }
	punto := func(h Punto) Punto { return Punto{entre(0, h[0]), entre(0, h[1])} }
	caja := func(h Punto) Caja {
		x, y := entre(-20, h[0]*0.8), entre(-20, h[1]*0.8)
		return Caja{x, y, x + entre(5, h[0]/2), y + entre(5, h[1]/2)}
	}
	capa := func() model.Paso {
		q := numeros{"x": entre(0, 0.8), "y": entre(0, 0.8)}
		switch azar.IntN(4) {
		case 0:
			q["angulo"], q["tamanyo"] = entre(-180, 180), 0.1
			return model.Paso{Tipo: model.PasoTexto, Texto: "a", Params: q}
		case 1:
			q["ancho"], q["angulo"], q["inclinar"], q["estirar"] = entre(0.05, 0.5), entre(-180, 180), entre(-20, 20), entre(0.5, 2)
			return model.Paso{Tipo: model.PasoImagen, Foto: "0123456789abcdef", Params: q}
		}
		q["ancho"] = entre(0.05, 0.5)
		if suerte() {
			q["angulo"], q["estirar"], q["espejoh"] = entre(-180, 180), entre(0.3, 2), 1
			return model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraEstrella, Params: q}
		}
		q["figura"], q["ancho"], q["alto"] = float64(azar.IntN(4)), entre(-0.4, 0.4), entre(-0.4, 0.4)
		return model.Paso{Tipo: model.PasoForma, Params: q}
	}
	ayudas := func(i int) *model.Ayudas {
		q := numeros{"rejilla": float64(i % 6), "cada1": entre(0.04, 0.2), "partes1": float64(1 + azar.IntN(4)), "centrox": entre(0, 1), "centroy": entre(0, 1)}
		if suerte() {
			q["cada2"], q["partes2"], q["angulo1"], q["angulo2"] = entre(0.04, 0.2), 3, entre(-180, 180), entre(-180, 180)
			q["elevacion"], q["orientacion"], q["alabeo"] = entre(-90, 90), entre(-180, 180), entre(-180, 180)
		}
		if suerte() {
			q["izquierda"], q["arriba"], q["derecha"], q["columnas"], q["filas"], q["medianil"] = entre(0, 0.2), entre(0, 0.1), 0.05, 3, 2, 0.02
		}
		switch i {
		case 9: // dos ejes que son el mismo no hacen casillas
			q["angulo1"], q["angulo2"] = 20, 200
		case 11: // y unos márgenes que se cruzan no cuentan
			q["izquierda"], q["derecha"], q["columnas"] = 0.6, 0.6, 3
		case 13: // ni unas columnas que no caben
			q["columnas"], q["medianil"] = 3, 0.5
		}
		q["medios"], q["plano"] = float64(1+azar.IntN(3)), float64(azar.IntN(4))
		return &model.Ayudas{Verticales: []float64{entre(0, 1)}, Horizontales: []float64{entre(0, 1), 0.5}, Params: q}
	}
	for i := range 40 {
		x := deCompas{Unidad: []float64{1, 118.1102, 0.01, 40}[i%4], Escala: math.Exp(entre(-4, 4)), Enteras: i%4 == 0}
		x.Sale = CompasDe(x.Unidad, x.Escala, x.Enteras)
		c.Compases = append(c.Compases, x)
	}
	for _, escala := range []float64{0.64, 1000} { // justo lo que cabe, y un píxel que no cabe en la pantalla
		c.Compases = append(c.Compases, deCompas{1, escala, true, CompasDe(1, escala, true)})
	}
	for range 6 {
		x := deMarcas{Desde: entre(-50, 50), Hasta: entre(60, 200), Origen: entre(-100, 100), Unidad: entre(0.5, 3), Compas: Compas{[]float64{10, 50, 200}[azar.IntN(3)], []int{4, 5, 10}[azar.IntN(3)]}}
		x.Sale = Marcas(x.Desde, x.Hasta, x.Origen, x.Unidad, x.Compas)
		x.Sitios = Punto{x.Desde + 0.31*(x.Hasta-x.Desde), x.Desde + 0.77*(x.Hasta-x.Desde)}
		for i, v := range x.Sitios {
			x.Cerca[i] = ALaMarca(v, x.Origen, x.Unidad, x.Compas)
		}
		c.Marcas = append(c.Marcas, x)
	}
	for i := range 24 {
		h := Punto{entre(200, 600), entre(200, 600)}
		x := deCuadricula{Q: ayudas(i).Params, Hoja: h, Minimo: entre(15, 60)}
		hoja := Hoja{h[0], h[1]}
		for _, f := range Familias(x.Q, hoja, reglasDePrueba) {
			g, f := f.Fina(x.Minimo).Lineas(hoja)
			x.Gruesas, x.Finas = append(x.Gruesas, g), append(x.Finas, f)
		}
		if m, hay := Margenes(x.Q, hoja); hay {
			x.Margenes = &m
		}
		x.Casillas, x.Rumbos = Casillas(x.Q, hoja), Rumbos(x.Q, hoja)
		for range 3 {
			p := punto(h)
			x.Rectas = append(x.Rectas, [2]Punto{p, Recta(Punto{50, 50}, p, x.Rumbos)})
		}
		c.Cuadriculas = append(c.Cuadriculas, x)
	}
	for i := range 10 {
		h := Punto{400, 300}
		x := deMedida{A: caja(h), B: caja(h)}
		if i == 0 {
			x.A, x.B = Caja{100, 100, 200, 150}, Caja{100, 0, 400, 150}
		}
		x.Entre = Entre(Punto{x.A[0], x.A[1]}, Punto{x.B[2], x.B[3]})
		x.Separacion = Separacion(x.A, x.B)
		c.Medidas = append(c.Medidas, x)
	}
	for i := range 16 {
		x := deObjeto{Paso: capa(), Hoja: Punto{entre(200, 600), entre(200, 600)}, Mide: &Punto{entre(20, 200), entre(20, 200)}}
		switch i {
		case 3:
			x.Mide = nil
		case 5, 9:
			oculta := capa()
			oculta.Oculto = true
			x.Paso = model.Paso{Tipo: model.PasoGrupo, Pasos: []model.Paso{x.Paso, {Tipo: model.PasoInvertir}, oculta, capa()}}
		case 7:
			x.Paso = model.Paso{Tipo: model.PasoGrupo, Pasos: []model.Paso{{Tipo: model.PasoInvertir}}}
		}
		if o, hay := DeCapa(x.Paso, Hoja{x.Hoja[0], x.Hoja[1]}, midiendo(x.Mide)); hay {
			x.Sale, x.Area, x.Perimetro = &o, Area(o.Borde), Perimetro(o.Borde, o.Abierto)
			for range 6 {
				p := punto(x.Hoja)
				x.Dentro = append(x.Dentro, deDentro{p, o.Contiene(p, 30)})
			}
			if len(o.Borde) > 4 { // un contorno redondo ocupa mucho, y su área y su perímetro ya lo dicen
				x.Sale = &Objeto{Caja: o.Caja, Claves: o.Claves, Abierto: o.Abierto}
			}
		}
		c.Objetos = append(c.Objetos, x)
	}
	for i := range 90 {
		m := todo
		m.Alcance = entre(4, 25)
		for _, v := range []*bool{&m.Rejilla, &m.Guias, &m.Pagina, &m.MediaPagina, &m.Margenes, &m.MedioMargen, &m.Cajas, &m.Medios, &m.Huecos, &m.Claves, &m.Contornos, &m.Seleccion, &m.Pixeles, &m.Enteros} {
			*v = suerte()
		}
		h := Punto{entre(200, 600), entre(200, 600)}
		x := dePegada{Iman: m, Hoja: h, Ayudas: ayudas(i), Punto: punto(h), Ejes: [2]bool{suerte(), true}}
		for range azar.IntN(5) {
			x.Capas = append(x.Capas, capa())
		}
		switch i % 3 {
		case 0:
			e := caja(h)
			x.Entera = &e
		case 1:
			x.Fijo, x.Hacia = &Punto{h[0] / 2, h[1] / 2}, [2]int{azar.IntN(3) - 1, azar.IntN(3) - 1}
		}
		if i%4 == 0 {
			s := caja(h)
			x.Cogido = &s
		}
		if i == 89 {
			x.Iman.Si = false
		}
		x.pegar()
		c.Pegadas = append(c.Pegadas, x)
	}
	// Entre dos capas: la segunda empieza en `x`, y las dos miden 100 a lo ancho. Van de derecha a izquierda.
	entreDos := func(m Iman, x float64, como dePegada) {
		como.Iman, como.Hoja, como.Ayudas = m, Punto{400, 200}, &model.Ayudas{}
		for _, en := range []float64{x, 40} {
			como.Capas = append(como.Capas, model.Paso{Tipo: model.PasoForma, Params: numeros{"x": en / 400, "y": 0.2, "ancho": 0.25, "alto": 0.5}})
		}
		como.pegar()
		c.Pegadas = append(c.Pegadas, como)
	}
	reparte := Iman{Si: true, Alcance: 60, Huecos: true}
	entreDos(reparte, 180, dePegada{Entera: &Caja{180, 60, 230, 70}}) // no cabe en medio
	entreDos(reparte, 140, dePegada{Entera: &Caja{190, 60, 200, 70}}) // se tocan: no hay hueco que copiar
	reparte.Alcance = 8
	entreDos(reparte, 170, dePegada{Entera: &Caja{297, 60, 330, 70}})   // a la derecha
	entreDos(reparte, 170, dePegada{Entera: &Caja{-23, 60, 8, 70}})     // a la izquierda
	entreDos(reparte, 170, dePegada{Entera: &Caja{147, 60, 157, 70}})   // en medio
	entreDos(reparte, 170, dePegada{Entera: &Caja{297, 160, 330, 170}}) // en otra fila
	entreDos(reparte, 170, dePegada{Punto: Punto{297, 60}, Ejes: [2]bool{true, true}})
	entreDos(Iman{Si: true, Alcance: 8}, 170, dePegada{Entera: &Caja{297, 60, 330, 70}})
	// Sobre una guía y yendo por ella, se pega a la que cruza; y una línea que no mide nada es un punto.
	porLaGuia := dePegada{
		Iman: Iman{Si: true, Alcance: 8, Guias: true, Contornos: true}, Hoja: Punto{400, 200}, Punto: Punto{97, 40}, Ejes: [2]bool{true, true},
		Ayudas: &model.Ayudas{Verticales: []float64{0.25}, Horizontales: []float64{0.2}},
		Capas:  []model.Paso{{Tipo: model.PasoForma, Params: numeros{"figura": 2, "x": 0.23, "y": 0.2, "ancho": 0, "alto": 0}}},
	}
	porLaGuia.pegar()
	c.Pegadas = append(c.Pegadas, porLaGuia)
	// Cuatro capas, y la segunda es un grupo con otro dentro.
	ramas := []Rama{{Ruta: []int{0}}, {Ruta: []int{1}}, {Ruta: []int{1, 0}}, {Ruta: []int{1, 1}}, {Ruta: []int{1, 1, 0}}, {Ruta: []int{2}}, {Ruta: []int{4}}}
	for _, x := range []deCandidatas{
		{Movidas: []int{0}},
		{Movidas: []int{2}},
		{Movidas: []int{1}},
		{Movidas: []int{0, 5}, Iman: Iman{Candidatas: CandidatasTodas}},
		{Movidas: []int{2}, Iman: Iman{Candidatas: CandidatasNivel}},
		{Movidas: []int{5}, Iman: Iman{Candidatas: CandidatasNivel}},
		{Iman: Iman{Candidatas: CandidatasNivel}},
		{Movidas: []int{2}, Iman: Iman{Candidatas: CandidatasDentro}},
		{Movidas: []int{0}, Recientes: []int{0, 4, 5, 6}, Iman: Iman{Candidatas: CandidatasRecientes, Cuantas: 3}},
		// Lo que va igual de hondo en otro grupo no es de su nivel.
		{Ramas: []Rama{{Ruta: []int{0}}, {Ruta: []int{0, 0}}, {Ruta: []int{0, 1}}, {Ruta: []int{1}}, {Ruta: []int{1, 0}}}, Movidas: []int{1}, Iman: Iman{Candidatas: CandidatasNivel}},
	} {
		if x.Ramas == nil {
			x.Ramas = ramas
		}
		x.Sale = x.Iman.Elegir(x.Ramas, x.Movidas, x.Recientes)
		c.Candidatas = append(c.Candidatas, x)
	}
	conDeTodo := slices.Clone(ramas)
	conDeTodo[1].Oculta, conDeTodo[5].SinIman = true, true
	for _, visibles := range []bool{true, false} {
		x := deCandidatas{Ramas: conDeTodo, Iman: Iman{Visibles: visibles}}
		x.Sale = x.Iman.Elegir(x.Ramas, nil, nil)
		c.Candidatas = append(c.Candidatas, x)
	}
	for _, ahora := range [][]int{{1, 2, 3, 4}, {1, 2, 9, 3, 4}, {1, 4}, {8, 9}, {7, 1, 2, 3, 4}, {1, 2, 3, 4, 5}, {1, 9, 3, 4}, nil} {
		x := deSeguir{Cuales: []int{3, 0, 2, 1}, Antes: []int{1, 2, 3, 4}, Ahora: ahora}
		x.Sale = Siguen(x.Cuales, x.Antes, x.Ahora, func(a, b int) bool { return a == b })
		c.Siguen = append(c.Siguen, x)
	}
	// Quitando una de tres iguales, las que quedan no son la misma dos veces.
	iguales := deSeguir{Cuales: []int{0, 1, 2}, Antes: []int{1, 1, 1}, Ahora: []int{1, 1}}
	iguales.Sale = Siguen(iguales.Cuales, iguales.Antes, iguales.Ahora, func(a, b int) bool { return a == b })
	c.Siguen = append(c.Siguen, iguales)
	return c
}

func midiendo(m *Punto) func(model.Paso) (float64, float64, bool) {
	return func(model.Paso) (float64, float64, bool) {
		if m == nil {
			return 0, 0, false
		}
		return m[0], m[1], true
	}
}

func (x *dePegada) pegar() {
	hoja := Hoja{x.Hoja[0], x.Hoja[1]}
	var objetos []Objeto
	for _, p := range x.Capas {
		if o, hay := DeCapa(p, hoja, midiendo(&Punto{80, 40})); hay {
			objetos = append(objetos, o)
		}
	}
	d := x.Iman.Reunir(x.Ayudas, hoja, objetos, x.Cogido, Familias(x.Ayudas.Params, hoja, reglasDePrueba))
	z := PiezaDePunto(x.Punto, x.Ejes)
	if x.Entera != nil {
		z = PiezaEntera(*x.Entera, deCaja(*x.Entera).Claves)
	}
	if x.Fijo != nil {
		d = d.ConTallas(*x.Fijo, x.Hacia)
	}
	x.Sale = d.Pegar(z, x.Iman.Alcance)
	x.Cuadrar = x.Iman.Cuadrar(Punto{z.Caja[0], z.Caja[1]}, x.Sale.D)
	x.Recta = d.PegarEnRecta(Punto{30, 40}, x.Punto, x.Iman.Alcance)
}

// Los casos los comparte el navegador: `ACTUALIZAR_AYUDAS=1` los vuelve a escribir.
//
// VISTO EN ROJO (2026-12-29) con unos sesenta fallos puestos a mano en las cuentas, uno cada vez.
func TestLasMismasCuentasQueElNavegador(t *testing.T) {
	const fichero = "testdata/casos.json"
	sale, err := json.Marshal(hacerCasos())
	if err != nil {
		t.Fatal(err)
	}
	var hay, quiero map[string][]any
	if err := json.Unmarshal(sale, &hay); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("ACTUALIZAR_AYUDAS") != "" {
		if sale, err = json.Marshal(abreviado(hay)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fichero, append(sale, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	crudo, err := os.ReadFile(fichero)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &quiero); err != nil {
		t.Fatal(err)
	}
	for que, suyos := range hay {
		if len(suyos) != len(quiero[que]) {
			t.Fatalf("%s: %d casos, y eran %d", que, len(suyos), len(quiero[que]))
		}
		for i := range suyos {
			if d := distinto(suyos[i], quiero[que][i]); d != "" {
				t.Errorf("%s %d: %s", que, i, d)
			}
		}
	}
	pegadas := 0
	for _, x := range hacerCasos().Pegadas {
		if x.Sale.D != (Punto{}) {
			pegadas++
		}
	}
	if pegadas < 45 {
		t.Errorf("solo se pegan %d: los casos no dicen mucho", pegadas)
	}
}

// abreviado deja siete decimales, que el fichero ocupa la mitad.
func abreviado(v any) any {
	switch v := v.(type) {
	case float64:
		return math.Round(v*1e7) / 1e7
	case []any:
		for i := range v {
			v[i] = abreviado(v[i])
		}
	case map[string]any:
		for k := range v {
			v[k] = abreviado(v[k])
		}
	case map[string][]any:
		for k := range v {
			abreviado(v[k])
		}
	}
	return v
}

// distinto dice en qué se diferencian dos, sin contar el último decimal: no todas las máquinas redondean
// igual un seno.
func distinto(a, b any) string {
	switch a := a.(type) {
	case float64:
		if b, sonDos := b.(float64); sonDos && cerca(a, b) {
			return ""
		}
	case []any:
		b, sonDos := b.([]any)
		if !sonDos || len(a) != len(b) {
			break
		}
		for i := range a {
			if d := distinto(a[i], b[i]); d != "" {
				return fmt.Sprintf("[%d]%s", i, d)
			}
		}
		return ""
	case map[string]any:
		b, sonDos := b.(map[string]any)
		if !sonDos || len(a) != len(b) {
			break
		}
		for k := range a {
			if d := distinto(a[k], b[k]); d != "" {
				return "." + k + d
			}
		}
		return ""
	default:
		if reflect.DeepEqual(a, b) {
			return ""
		}
	}
	return fmt.Sprintf(" = %v, y era %v", a, b)
}
