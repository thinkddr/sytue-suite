// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ayudas

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

type numeros = map[string]float64

var hoja = Hoja{400, 200}

func cerca(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func mismoTramo(a, b Tramo) bool {
	return cerca(a[0][0], b[0][0]) && cerca(a[0][1], b[0][1]) && cerca(a[1][0], b[1][0]) && cerca(a[1][1], b[1][1])
}

// Las marcas con número, a 64 píxeles de la pantalla o más, y de 1, 2 o 5 en 1, 2 o 5.
func TestCadaCuantoVaUnaMarca(t *testing.T) {
	for _, c := range []struct {
		unidad, escala float64
		enteras        bool
		quiere         Compas
	}{
		{1, 1, true, Compas{100, 10}},
		{1, 0.2, true, Compas{500, 5}},
		{1, 0.4, true, Compas{200, 4}},
		{1, 0.64, true, Compas{100, 10}},
		{1, 8, true, Compas{10, 10}},
		{1, 20, true, Compas{5, 5}},
		{1, 40, true, Compas{2, 2}},
		{1, 200, true, Compas{1, 1}},
		{1, 200, false, Compas{0.5, 5}},
		{300, 0.5, false, Compas{0.5, 5}},
		{118.11, 0.2, false, Compas{5, 5}},
	} {
		if hay := CompasDe(c.unidad, c.escala, c.enteras); !cerca(hay.Cada, c.quiere.Cada) || hay.Partes != c.quiere.Partes {
			t.Errorf("%v a %v: %+v, y tenía que ser %+v", c.unidad, c.escala, hay, c.quiere)
		}
	}
}

func TestLasMarcasDeUnaRegla(t *testing.T) {
	hay := Marcas(-10, 25, 10, 2, Compas{5, 5}) // una unidad son dos píxeles, y el cero está en el 10
	quiere := []Marca{{-10, -10, true}, {-8, -9, false}, {-6, -8, false}, {-4, -7, false}, {-2, -6, false}, {0, -5, true}}
	if !slices.Equal(hay[:6], quiere) {
		t.Errorf("empieza en %v", hay[:6])
	}
	if u := hay[len(hay)-1]; u != (Marca{24, 7, false}) {
		t.Errorf("acaba en %v", u)
	}
}

func TestUnaCuadriculaDerecha(t *testing.T) {
	q := numeros{"rejilla": model.RejillaRectangular, "cada1": 0.25, "partes1": 2, "cada2": 0.125, "centrox": 0.05}
	fs := Familias(q, hoja, [2]Compas{})
	if len(fs) != 2 || fs[0].Compas != (Compas{100, 2}) || fs[1].Compas != (Compas{50, 2}) {
		t.Fatalf("%+v", fs)
	}
	gruesas, finas := fs[0].Lineas(hoja)
	if len(gruesas) != 4 || len(finas) != 4 || !mismoTramo(gruesas[0], Tramo{{320, 200}, {320, 0}}) && !mismoTramo(gruesas[0], Tramo{{320, 0}, {320, 200}}) {
		t.Errorf("de arriba abajo: %v y %v", gruesas, finas)
	}
	// Una hoja de 200 con líneas cada 25 desde el borde: las dos de los bordes, también.
	if g, f := fs[1].Lineas(hoja); len(g) != 5 || len(f) != 4 {
		t.Errorf("de lado a lado: %d y %d", len(g), len(f))
	}
}

func TestLaAutomaticaEsLaDeLasReglas(t *testing.T) {
	reglas := [2]Compas{{100, 10}, {50, 5}}
	fs := Familias(numeros{"origenx": 0.5, "origeny": 0.25, "centrox": 0.9}, hoja, reglas)
	if fs[0].Compas != reglas[0] || fs[1].Compas != reglas[1] || fs[0].Origen != (Punto{200, 50}) {
		t.Errorf("%+v", fs)
	}
}

// En una isométrica, las tres familias se cruzan en los mismos puntos, y un cubo a 45° y 35,26° da la
// misma.
func TestUnaIsometrica(t *testing.T) {
	q := numeros{"rejilla": model.RejillaTresEjes, "cada1": 0.1}
	fs := Familias(q, hoja, [2]Compas{})
	if len(fs) != 3 {
		t.Fatalf("%d familias", len(fs))
	}
	for _, f := range fs {
		if !cerca(f.Cada, 40*math.Sqrt(3)/2) {
			t.Errorf("cada %v", f.Cada)
		}
	}
	d := Dianas{Familias: fs}
	va, _ := alCruce(Punto{50, 33}, fs[0], fs[1])
	for _, f := range fs {
		if l := f.falta(Punto{50 + va[0], 33 + va[1]}) / f.Cada; math.Abs(l) > 1e-9 {
			t.Errorf("la tercera no pasa por el cruce: %v (%v)", l, d.inclinada())
		}
	}
	ejes := Ejes(numeros{"rejilla": model.RejillaCubo, "cada1": 0.1}, hoja)
	largo := math.Hypot(ejes[0][0], ejes[0][1])
	for i, e := range Ejes(q, hoja) {
		k := largo / 40
		if !cerca(ejes[i][0], e[0]*k) || !cerca(ejes[i][1], e[1]*k) {
			t.Errorf("eje %d del cubo: %v, y no %v", i, ejes[i], e)
		}
	}
	q["plano"] = 2
	if fs := Familias(q, hoja, [2]Compas{}); len(fs) != 2 || !cerca(fs[1].normal()[1], 0) {
		t.Errorf("en el frente: %+v", fs)
	}
}

func TestLasQueNoSeVerianNoSePintan(t *testing.T) {
	f := Familia{Compas: Compas{10, 5}}
	if s := f.Fina(3); s.Compas != (Compas{10, 1}) {
		t.Errorf("%+v", s.Compas)
	}
	if s := f.Fina(2); s.Compas != f.Compas {
		t.Errorf("%+v", s.Compas)
	}
	if s := f.Fina(35); s.Compas != (Compas{40, 1}) {
		t.Errorf("%+v", s.Compas)
	}
}

func TestLasColumnasVanEntreLosMargenes(t *testing.T) {
	q := numeros{"izquierda": 0.1, "derecha": 0.05, "arriba": 0.025, "columnas": 3, "filas": 2, "medianil": 0.05}
	if m, hay := Margenes(q, hoja); !hay || m != (Caja{40, 10, 380, 200}) {
		t.Fatalf("los márgenes: %v", m)
	}
	c := Casillas(q, hoja)
	if len(c) != 6 || c[0] != (Caja{40, 10, 140, 95}) || c[4] != (Caja{160, 115, 260, 200}) {
		t.Errorf("%v", c)
	}
	if Casillas(numeros{"izquierda": 0.1}, hoja) != nil || Casillas(numeros{"columnas": 30, "medianil": 0.5}, hoja) != nil {
		t.Error("una sola casilla, o las que no caben, no se dibujan")
	}
	if _, hay := Margenes(numeros{"izquierda": 0.6, "derecha": 0.6}, hoja); hay {
		t.Error("los que se cruzan no dejan nada dentro")
	}
}

func TestIrRecto(t *testing.T) {
	if hay := Rumbos(nil, hoja); !slices.Equal(hay, []float64{0, 45, 90, 135}) {
		t.Errorf("%v", hay)
	}
	if hay := Rumbos(numeros{"rejilla": model.RejillaTresEjes, "medios": 2}, hoja); !slices.Equal(hay, []float64{0, 30, 45, 60, 90, 120, 135, 150}) {
		t.Errorf("por la isométrica: %v", hay)
	}
	if hay := Rumbos(numeros{"rejilla": model.RejillaDosEjes, "angulo1": 10, "angulo2": -80}, hoja); !slices.Equal(hay, []float64{0, 10, 45, 90, 100, 135}) {
		t.Errorf("con dos ejes: %v", hay)
	}
	p := Recta(Punto{10, 10}, Punto{110, 20}, []float64{0, 45, 90, 135})
	if p != (Punto{110, 10}) {
		t.Errorf("a nivel: %v", p)
	}
	if p := Recta(Punto{0, 0}, Punto{-60, -40}, []float64{0, 45, 90}); !cerca(p[0], -50) || !cerca(p[1], -50) {
		t.Errorf("en diagonal: %v", p)
	}
}

func TestLoQueMide(t *testing.T) {
	if m := Entre(Punto{10, 50}, Punto{40, 10}); !cerca(m.Largo, 50) || !cerca(m.Grados, 53.13010235415598) {
		t.Errorf("%+v", m)
	}
	cuadro := []Punto{{0, 0}, {30, 0}, {30, 20}, {0, 20}}
	if a, p := Area(cuadro), Perimetro(cuadro, false); a != 600 || p != 100 {
		t.Errorf("%v y %v", a, p)
	}
	slices.Reverse(cuadro)
	if a := Area(cuadro); a != 600 {
		t.Errorf("dando la vuelta al revés: %v", a)
	}
	if p := Perimetro(cuadro, true); p != 80 {
		t.Errorf("abierto: %v", p)
	}
	a, dentro, lejos := Caja{100, 100, 200, 150}, Caja{0, 0, 400, 200}, Caja{250, 160, 300, 180}
	if s := Separacion(a, dentro); !reflect.DeepEqual(s, []Tramo{{{0, 125}, {100, 125}}, {{200, 125}, {400, 125}}, {{150, 0}, {150, 100}}, {{150, 150}, {150, 200}}}) {
		t.Errorf("dentro: %v", s)
	}
	if s := Separacion(a, lejos); !reflect.DeepEqual(s, []Tramo{{{200, 125}, {250, 125}}, {{150, 150}, {150, 160}}}) {
		t.Errorf("fuera: %v", s)
	}
	if s := Separacion(lejos, a); !reflect.DeepEqual(s, []Tramo{{{200, 170}, {250, 170}}, {{275, 150}, {275, 160}}}) {
		t.Errorf("al revés: %v", s)
	}
}

func TestLaFormaDeCadaCapa(t *testing.T) {
	mide := func(p model.Paso) (float64, float64, bool) { return 100, 50, p.Texto != "" || p.Foto != "" }
	de := func(p model.Paso) Objeto {
		t.Helper()
		o, hay := DeCapa(p, hoja, mide)
		if !hay {
			t.Fatalf("%s no tiene forma", p.Tipo)
		}
		return o
	}
	forma := func(figura float64) model.Paso {
		return model.Paso{Tipo: model.PasoForma, Params: numeros{"figura": figura, "x": 0.5, "y": 0.5, "ancho": -0.25, "alto": 0.2}}
	}
	if o := de(forma(0)); o.Caja != (Caja{100, 100, 200, 140}) || len(o.Claves) != 9 || o.Claves[8] != (Punto{150, 120}) || Area(o.Borde) != 4000 {
		t.Errorf("un rectángulo: %+v", o)
	}
	if o := de(forma(1)); o.Caja != (Caja{100, 100, 200, 140}) || math.Abs(Area(o.Borde)-math.Pi*50*20) > 1 {
		t.Errorf("una elipse: %+v %v", o.Caja, Area(o.Borde))
	}
	if o := de(forma(3)); !o.Abierto || !slices.Equal(o.Claves, []Punto{{200, 100}, {100, 140}, {150, 120}}) {
		t.Errorf("una flecha: %+v", o)
	}
	texto := model.Paso{Tipo: model.PasoTexto, Texto: "a", Params: numeros{"x": 0.5, "y": 0.5, "angulo": 90}}
	if o := de(texto); !cerca(o.Caja[0], 175) || !cerca(o.Caja[3], 150) || !cerca(o.Borde[0][0], 225) || !cerca(o.Borde[0][1], 50) {
		t.Errorf("un texto girado: %+v", o)
	}
	imagen := model.Paso{Tipo: model.PasoImagen, Foto: "a", Params: numeros{"x": 0.5, "y": 0.5, "ancho": 0.5}}
	if o := de(imagen); o.Caja != (Caja{100, 50, 300, 150}) {
		t.Errorf("otra foto: %+v", o.Caja)
	}
	trazado := model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraEstrella, Params: numeros{"x": 0.5, "y": 0.5, "ancho": 0.5, "estirar": 0.5}}
	if o := de(trazado); o.Caja != (Caja{100, 50, 300, 150}) || o.Abierto {
		t.Errorf("una estrella: %+v", o)
	}
	oculta := forma(0)
	oculta.Oculto, oculta.Params["x"] = true, 0.9
	if o := de(model.Paso{Tipo: model.PasoGrupo, Pasos: []model.Paso{{Tipo: model.PasoInvertir}, oculta, forma(0), texto}}); o.Caja != (Caja{100, 50, 225, 150}) || len(o.Borde) != 4 {
		t.Errorf("un grupo: %+v", o)
	}
	imagen.Foto = ""
	for _, p := range []model.Paso{imagen, {Tipo: model.PasoInvertir}, {Tipo: model.PasoGrupo}, {Tipo: model.PasoTexto}} {
		if _, hay := DeCapa(p, hoja, mide); hay {
			t.Errorf("%s no ocupa un sitio que se sepa", p.Tipo)
		}
	}
}
