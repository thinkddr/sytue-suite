// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"image"
	"math"
	"math/rand/v2"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func cerca(t *testing.T, que string, a, b Punto, tope float64) {
	t.Helper()
	if d := math.Hypot(a[0]-b[0], a[1]-b[1]); !(d <= tope) {
		t.Errorf("%s: %v, y tenía que ser %v (a %g)", que, a, b, d)
	}
}

func capa(tipo model.TipoPaso, params map[string]float64) model.Paso {
	return model.Paso{Tipo: tipo, Params: params}
}

func hecha(t *testing.T, p model.Paso, ordenes ...Orden) model.Paso {
	t.Helper()
	for _, o := range ordenes {
		var err error
		if p, err = Aplicar(p, o); err != nil {
			t.Fatalf("%s: %v", o.Que, err)
		}
	}
	return p
}

func mallaNueva(columnas, filas int) model.Paso {
	return MallaNueva(columnas, filas).En(capa(model.PasoMalla, map[string]float64{}))
}

func planosNuevos(caras int) model.Paso {
	return PlanosNuevos(caras).En(capa(model.PasoPlanos, map[string]float64{}))
}

func TestUnCuadroLlevaCadaEsquinaALaSuyaYVuelve(t *testing.T) {
	c := Cuadro{{0.1, 0.2}, {0.9, 0.05}, {0.8, 0.95}, {0.2, 0.7}}
	m := DelCuadro(c)
	for i, e := range Entero {
		x, y := m.Aplicar(e[0], e[1])
		cerca(t, "esquina", Punto{x, y}, c[i], 1e-12)
	}
	v := m.vuelta()
	for _, p := range []Punto{{0.5, 0.5}, {0.3, 0.9}, {1.1, -0.1}} {
		q, hay := m.delante(p)
		if !hay {
			t.Fatalf("%v no se ve", p)
		}
		r, hay := v.delante(q)
		if !hay {
			t.Fatalf("de vuelta de %v, no se ve", p)
		}
		cerca(t, "ida y vuelta", r, p, 1e-9)
	}
	// Detrás del horizonte no hay nada: con los lados que se juntan arriba, más arriba de donde se juntan.
	fuga := DelCuadro(Cuadro{{0.4, 0}, {0.6, 0}, {1, 1}, {0, 1}}).vuelta()
	if _, hay := fuga.delante(Punto{0.5, -0.1}); !hay {
		t.Error("antes del horizonte sí se ve")
	}
	if _, hay := fuga.delante(Punto{0.5, -0.4}); hay {
		t.Error("detrás del horizonte se ve algo")
	}
	// Del revés, lo mismo.
	espejo := DelCuadro(Cuadro{{1, 0}, {0, 0}, {0, 1}, {1, 1}}).vuelta()
	if p, hay := espejo.delante(Punto{0.25, 0.4}); !hay {
		t.Error("en un espejo no se ve nada")
	} else {
		cerca(t, "espejo", p, Punto{0.75, 0.4}, 1e-12)
	}
}

func TestQueCuadrosSePuedenVer(t *testing.T) {
	for _, c := range []struct {
		c    Cuadro
		vale bool
	}{
		{Entero, true},
		{Cuadro{{1, 0}, {0, 0}, {0, 1}, {1, 1}}, true},
		{Cuadro{{0, 0}, {1, 0}, {0.2, 0.2}, {0, 1}}, false}, // una esquina hacia dentro
		{Cuadro{{0, 0}, {1, 1}, {1, 0}, {0, 1}}, false},     // dos lados que se cruzan
		{Cuadro{{0, 0}, {0.5, 0}, {1, 0}, {0, 1}}, false},   // tres en línea
	} {
		if c.c.Convexo() != c.vale {
			t.Errorf("%v: %v", c.c, !c.vale)
		}
	}
}

func TestDePlanos(t *testing.T) {
	p := hecha(t, planosNuevos(1), Orden{Que: "esquina", Cuales: []int{0}, X: 0.2, Y: 0.1})
	z := PlanosDe(p)
	de, sigue, hay := z.Vuelta().De(Punto{0.2, 0.1})
	if sigue || !hay {
		t.Fatal("la esquina no se ve")
	}
	cerca(t, "de la esquina sale la de la foto", de, Punto{0, 0}, 1e-9)

	// Con la fuente, la rejilla se mueve y la foto no.
	otra := hecha(t, p, Orden{Que: "esquina", Cuales: []int{3}, X: 0.7, Y: 0.8, Fuente: true})
	antes, despues := z.Vuelta(), PlanosDe(otra).Vuelta()
	for _, q := range []Punto{{0.3, 0.3}, {0.5, 0.9}, {0.95, 0.5}} {
		a, _, _ := antes.De(q)
		b, _, _ := despues.De(q)
		cerca(t, "la foto se queda", b, a, 1e-5)
	}
	if PlanosDe(otra).Vista[3] != (Punto{0.7, 0.8}) {
		t.Error("la esquina no ha ido a donde se llevaba")
	}

	// Igualarlas deja la foto como estaba, y la rejilla donde está.
	igual := PlanosDe(hecha(t, otra, Orden{Que: "igualar"}))
	if !igual.Quietos() || igual.Vista[3] != (Punto{0.7, 0.8}) {
		t.Errorf("igualar: %+v", igual)
	}
	if nuevos := PlanosDe(hecha(t, otra, Orden{Que: "reiniciar"})); !nuevos.Quietos() || nuevos.Vista[3] != (Punto{1, 1}) {
		t.Errorf("reiniciar: %+v", nuevos)
	}

	// Lo que se cruzaría consigo mismo no se hace.
	if q := hecha(t, planosNuevos(1), Orden{Que: "esquina", Cuales: []int{0}, X: 1.5, Y: 1.5}); PlanosDe(q).Vista[0] != (Punto{0, 0}) {
		t.Errorf("la esquina ha pasado al otro lado: %v", PlanosDe(q).Vista)
	}
}

func TestDosPlanosSonUnoPartido(t *testing.T) {
	uno := hecha(t, planosNuevos(1), Orden{Que: "esquina", Cuales: []int{0}, X: 0.2, Y: 0.1}, Orden{Que: "esquina", Cuales: []int{3}, X: 0.8, Y: 0.9})
	dos := hecha(t, uno, Orden{Que: "caras", Caras: 2})
	a, b := PlanosDe(uno).Vuelta(), PlanosDe(dos).Vuelta()
	for y := range 11 {
		for x := range 11 {
			q := Punto{float64(x) / 10, float64(y) / 10}
			de, _, hay := a.De(q)
			otro, _, hayOtro := b.De(q)
			if hay != hayOtro {
				t.Fatalf("%v se ve en uno y en otro no", q)
			}
			cerca(t, "partir no mueve la foto", otro, de, 1e-4)
		}
	}
	if vuelto := PlanosDe(hecha(t, dos, Orden{Que: "caras", Caras: 1})); vuelto.Vista[0] != PlanosDe(uno).Vista[0] || vuelto.Vista[3] != PlanosDe(uno).Vista[3] {
		t.Errorf("al volver a uno se han perdido las esquinas: %v", vuelto.Vista)
	}
}

// Los dos cuadros comparten un lado: la foto no se puede partir por él, lleguen como lleguen.
func TestEntreDosPlanosNoSeAbreUnaRaja(t *testing.T) {
	p := hecha(t, planosNuevos(2),
		Orden{Que: "esquina", Cuales: []int{0}, X: 0, Y: 0.3}, Orden{Que: "esquina", Cuales: []int{3}, X: 0, Y: 0.6},
		Orden{Que: "esquina", Cuales: []int{2}, X: 1, Y: 0.1}, Orden{Que: "esquina", Cuales: []int{1}, X: 0.45, Y: -0.05})
	z := PlanosDe(p)
	v := z.Vuelta()
	if v.igualar[0] == 1 {
		t.Fatal("en esta los dos cuadros van al mismo paso: no prueba nada")
	}
	for i := range 15 {
		// Por el lado y por donde seguiría.
		q := entre(z.Vista[1], z.Vista[4], float64(i)/10-0.2)
		a, _, _ := v.De(Punto{q[0] - 1e-9, q[1]})
		b, _, _ := v.De(Punto{q[0] + 1e-9, q[1]})
		cerca(t, "a los dos lados", a, b, 1e-6)
	}
	// Recortado, lo de fuera se queda y lo de dentro no.
	z.Corta = true
	v = z.Vuelta()
	if de, sigue, _ := v.De(Punto{0.02, 0.05}); !sigue || de != (Punto{0.02, 0.05}) {
		t.Errorf("fuera de los cuadros se ha movido a %v", de)
	}
	if _, sigue, _ := v.De(Punto{0.2, 0.4}); sigue {
		t.Error("dentro de los cuadros no se ha movido")
	}
}

func TestGirarYEspejarPorDentro(t *testing.T) {
	de := func(p model.Paso, x, y float64) Punto {
		q, _, _ := PlanosDe(p).Vuelta().De(Punto{x, y})
		return q
	}
	p := planosNuevos(1)
	derecha := hecha(t, p, Orden{Que: "girar", Cuartos: 1})
	cerca(t, "a la derecha, arriba a la izquierda está lo de abajo a la izquierda", de(derecha, 0, 0), Punto{0, 1}, 1e-9)
	cerca(t, "y arriba a la derecha, lo de arriba a la izquierda", de(derecha, 1, 0), Punto{0, 0}, 1e-9)
	espejo := hecha(t, p, Orden{Que: "espejar", Eje: "h"})
	cerca(t, "espejo", de(espejo, 0, 0.2), Punto{1, 0.2}, 1e-9)
	cerca(t, "de arriba abajo", de(hecha(t, p, Orden{Que: "espejar", Eje: "v"}), 0.3, 0), Punto{0.3, 1}, 1e-9)
	// En un espejo se gira igual hacia el mismo lado: lo que había arriba a la izquierda va a la derecha.
	girado := hecha(t, espejo, Orden{Que: "girar", Cuartos: 1})
	cerca(t, "girar lo que hay en el espejo", de(girado, 1, 0), Punto{1, 0}, 1e-9)
	if q := hecha(t, p, Orden{Que: "girar", Cuartos: 1}, Orden{Que: "girar", Cuartos: -1}); len(q.Params) != 1 {
		t.Errorf("ida y vuelta deja escrito %v", q.Params)
	}
	if hecha(t, p, Orden{Que: "girar", Cuartos: -1}).Params["cuartos"] != 3 {
		t.Error("a la izquierda es tres veces a la derecha")
	}
}

func TestLasEsquinasSePeganAlBordeYVanRectas(t *testing.T) {
	p := hecha(t, planosNuevos(1), Orden{Que: "esquina", Cuales: []int{0}, X: 0.3, Y: 0.2})
	va := func(o Orden) Punto {
		o.Que, o.Cuales, o.Cerca = "esquina", []int{0}, Punto{0.02, 0.03}
		return PlanosDe(hecha(t, p, o)).Vista[0]
	}
	if q := va(Orden{X: 0.015, Y: 0.4, Iman: true}); q != (Punto{0, 0.4}) {
		t.Errorf("con imán: %v", q)
	}
	if q := va(Orden{X: 0.015, Y: 0.4}); q != (Punto{0.015, 0.4}) {
		t.Errorf("sin imán: %v", q)
	}
	if q := va(Orden{X: 0.2, Y: 0.21, Recto: true}); q != (Punto{0.2, 0.2}) {
		t.Errorf("recto a lo ancho: %v", q)
	}
	if q := va(Orden{X: 0.31, Y: 0.1, Recto: true}); q != (Punto{0.3, 0.1}) {
		t.Errorf("recto a lo alto: %v", q)
	}
}

// ── La malla ────────────────────────────────────────────────────────────────

// torcida es una malla con los nudos movidos al azar, siempre igual.
func torcida(columnas, filas int) Malla {
	m := MallaNueva(columnas, filas)
	azar := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: para una prueba que tiene que dar lo mismo
	for i := range m.Nudos {
		d := Punto{(azar.Float64() - 0.5) * 0.12, (azar.Float64() - 0.5) * 0.12}
		m.Nudos[i].Vista.En = mas(m.Nudos[i].Vista.En, d)
	}
	return m
}

func TestLaMallaPasaPorSusNudosYNoSeParte(t *testing.T) {
	m := torcida(4, 3)
	for j := range m.Filas - 1 {
		for i := range m.Columnas - 1 {
			vista, _ := m.Parches(i, j)
			cerca(t, "arriba a la izquierda", vista.En(0, 0), m.nudo(i, j).Vista.En, 1e-12)
			cerca(t, "arriba a la derecha", vista.En(1, 0), m.nudo(i+1, j).Vista.En, 1e-12)
			cerca(t, "abajo a la izquierda", vista.En(0, 1), m.nudo(i, j+1).Vista.En, 1e-12)
			if i == 0 {
				continue
			}
			// El de al lado acaba donde empieza este, y con la misma cuesta: no se nota la línea.
			antes, _ := m.Parches(i-1, j)
			for k := range 5 {
				v := float64(k) / 4
				cerca(t, "los dos lados de una línea", antes.En(1, v), vista.En(0, v), 1e-12)
				a, _ := antes.Cuestas(1, v)
				b, _ := vista.Cuestas(0, v)
				cerca(t, "la cuesta a los dos lados", a, b, 1e-9)
			}
		}
	}
}

func TestPartirNoMueveNada(t *testing.T) {
	m := torcida(3, 3)
	for i, otra := range []Malla{m.ConColumna(1, 0.3), m.ConFila(0, 0.7), m.ConFila(1, 0.5).ConColumna(0, 0.2)} {
		tope := 1e-6
		if i == 2 { // la segunda ya parte asas que no son iguales
			tope = 1e-3
		}
		if len(otra.Nudos) != otra.Columnas*otra.Filas {
			t.Fatalf("%d nudos en %d×%d", len(otra.Nudos), otra.Columnas, otra.Filas)
		}
		for y := range 9 {
			for x := range 9 {
				p := Punto{0.1 + float64(x)*0.1, 0.1 + float64(y)*0.1}
				a, lejos := m.Donde(p, Punto{1, 1})
				b, _ := otra.Donde(p, Punto{1, 1})
				if lejos > 1e-6 {
					continue
				}
				de, _ := m.foto(a)
				suyo, _ := otra.foto(b)
				cerca(t, "la foto", suyo, de, tope)
			}
		}
	}
	// Y quitar la que se ha puesto deja lo que había.
	vuelta := m.ConColumna(1, 0.4).SinColumna(2)
	for i := range m.Nudos {
		cerca(t, "nudo", vuelta.Nudos[i].Vista.En, m.Nudos[i].Vista.En, 1e-12)
		for k := range 4 {
			cerca(t, "asa", vuelta.Nudos[i].Vista.Asas[k], m.Nudos[i].Vista.Asas[k], 0.02)
		}
	}
}

func TestDondeEncuentraLoQueSeVe(t *testing.T) {
	m := torcida(4, 4)
	for _, s := range []Sitio{{0, 0, 0.3, 0.6}, {1, 2, 0.5, 0.5}, {2, 1, 0.95, 0.1}} {
		vista, _ := m.Parches(s.I, s.J)
		p := vista.En(s.U, s.V)
		en, lejos := m.Donde(p, Punto{1, 1})
		if lejos > 1e-9 || en.I != s.I || en.J != s.J || math.Abs(en.U-s.U) > 1e-6 || math.Abs(en.V-s.V) > 1e-6 {
			t.Errorf("%+v está en %+v, a %g", s, en, lejos)
		}
	}
	if _, lejos := MallaNueva(2, 2).Donde(Punto{1.5, 0.5}, Punto{0.5, 1}); math.Abs(lejos-1) > 1e-6 {
		t.Errorf("fuera, a %g", lejos)
	}
}

func TestAnyadirUnNudoODosLineas(t *testing.T) {
	mide := func(p model.Paso) [2]float64 { return [2]float64{p.Params["columnas"], p.Params["filas"]} }
	p := mallaNueva(2, 2)
	en := func(x, y float64) Orden { return Orden{Que: "anyadir", X: x, Y: y, Cerca: Punto{0.02, 0.02}} }
	for _, c := range []struct {
		que   string
		orden Orden
		salen [2]float64
	}{
		{"dentro", en(0.3, 0.6), [2]float64{3, 3}},
		{"en el borde de arriba", en(0.3, 0.005), [2]float64{3, 2}},
		{"en el de abajo", en(0.3, 1), [2]float64{3, 2}},
		{"en uno de los lados", en(0.99, 0.6), [2]float64{2, 3}},
		{"en una esquina", en(0, 0), [2]float64{2, 2}},
	} {
		if q := mide(hecha(t, p, c.orden)); q != c.salen {
			t.Errorf("%s: %v", c.que, q)
		}
	}
	dentro := hecha(t, p, en(0.3, 0.6))
	cerca(t, "el nudo", MallaDe(dentro).nudo(1, 1).Vista.En, Punto{0.3, 0.6}, 1e-6)
	if q := mide(hecha(t, dentro, en(0.305, 0.2))); q != [2]float64{3, 4} {
		t.Errorf("sobre una línea que ya está: %v", q)
	}
	if q := mide(hecha(t, dentro, en(0.3, 0.6))); q != [2]float64{3, 3} {
		t.Errorf("sobre un nudo que ya está: %v", q)
	}
	// Partir pone la línea en medio de lo más ancho.
	mitad := MallaDe(hecha(t, dentro, Orden{Que: "partir"}))
	cerca(t, "partir por columnas", mitad.nudo(2, 0).Vista.En, Punto{0.65, 0}, 1e-6)
	cerca(t, "partir por filas", MallaDe(hecha(t, dentro, Orden{Que: "partir", Filas: true})).nudo(0, 1).Vista.En, Punto{0, 0.3}, 1e-6)
	// Quitar un nudo de dentro se lleva sus dos líneas; uno de un borde, la que sale de él; una esquina, ninguna.
	for n, salen := range map[int][2]float64{4: {2, 2}, 1: {2, 3}, 3: {3, 2}, 0: {3, 3}} {
		if q := mide(hecha(t, dentro, Orden{Que: "quitar", Cuales: []int{n}})); q != salen {
			t.Errorf("sin el nudo %d: %v", n, q)
		}
	}
	// No se pasa de lo que cabe.
	llena := mallaNueva(model.MaxLadoDeMalla, 2)
	if q := mide(hecha(t, llena, Orden{Que: "partir"}, en(0.51, 0))); q != [2]float64{model.MaxLadoDeMalla, 2} {
		t.Errorf("una llena se parte: %v", q)
	}
	if q := mide(hecha(t, mallaNueva(12, 12), Orden{Que: "partir"})); q != [2]float64{12, 12} {
		t.Errorf("más nudos de los que caben: %v", q)
	}
}

func TestMoverNudosAsasYParches(t *testing.T) {
	p := mallaNueva(3, 3)
	movida := MallaDe(hecha(t, p, Orden{Que: "mover", Cuales: []int{4, 5}, DX: 0.1, DY: -0.05}))
	cerca(t, "uno", movida.Nudos[4].Vista.En, Punto{0.6, 0.45}, 1e-9)
	cerca(t, "y el otro", movida.Nudos[5].Vista.En, Punto{1.1, 0.45}, 1e-9)
	if movida.Nudos[4].Foto != MallaDe(p).Nudos[4].Foto || movida.Nudos[0] != MallaDe(p).Nudos[0] {
		t.Error("se ha movido lo que no era")
	}

	// Lo que se coge acaba donde se lleva.
	for _, q := range []Punto{{0.2, 0.3}, {0.5, 0.2}, {0.75, 0.75}} {
		tirada := MallaDe(hecha(t, p, Orden{Que: "tirar", X: q[0], Y: q[1], DX: 0.06, DY: 0.04, Cerca: Punto{0.01, 0.01}}))
		antes, _ := MallaDe(p).Donde(q, Punto{1, 1})
		vista, _ := tirada.Parches(antes.I, antes.J)
		cerca(t, "tirar", vista.En(antes.U, antes.V), Punto{q[0] + 0.06, q[1] + 0.04}, 1e-5)
	}
	// De una línea, solo se mueven sus dos nudos.
	linea := MallaDe(hecha(t, p, Orden{Que: "tirar", X: 0.505, Y: 0.25, DX: 0.06, Cerca: Punto{0.01, 0.01}}))
	for i, n := range linea.Nudos {
		if seMueve := n.Vista != n.Foto; seMueve != (i == 1 || i == 4) {
			t.Errorf("nudo %d: %v", i, seMueve)
		}
	}
	if fuera := MallaDe(hecha(t, p, Orden{Que: "tirar", X: 1.4, Y: 0.5, DX: 0.1, Cerca: Punto{0.01, 0.01}})); !fuera.Quieta() {
		t.Error("fuera de la malla no hay de qué tirar")
	}

	// La de enfrente gira con ella y sigue midiendo lo mismo.
	asa := MallaDe(hecha(t, p, Orden{Que: "asa", Cuales: []int{4}, Asa: Derecha, X: 0.5, Y: 0.7})).Nudos[4].Vista
	cerca(t, "el asa", asa.Asas[Derecha], Punto{0, 0.2}, 1e-6)
	cerca(t, "la de enfrente", asa.Asas[Izquierda], Punto{0, -1.0 / 6}, 1e-6)
	cerca(t, "las otras, no", asa.Asas[Arriba], Punto{0, -1.0 / 6}, 1e-6)
	suelta := MallaDe(hecha(t, p, Orden{Que: "asa", Cuales: []int{4}, Asa: Derecha, X: 0.5, Y: 0.7, Suelto: true})).Nudos[4].Vista
	cerca(t, "suelta va sola", suelta.Asas[Izquierda], Punto{-1.0 / 6, 0}, 1e-6)
	agudo := hecha(t, p, Orden{Que: "agudo", Cuales: []int{4}, Agudo: true})
	cerca(t, "y en un nudo agudo", MallaDe(hecha(t, agudo, Orden{Que: "asa", Cuales: []int{4}, Asa: Abajo, X: 0.6, Y: 0.6})).Nudos[4].Vista.Asas[Arriba], Punto{0, -1.0 / 6}, 1e-6)
}

func TestAgudosYSuaves(t *testing.T) {
	p := hecha(t, mallaNueva(3, 2), Orden{Que: "mover", Cuales: []int{1}, DY: 0.3})
	agudo := hecha(t, p, Orden{Que: "agudo", Cuales: []int{1}, Agudo: true})
	n := MallaDe(agudo).Nudos[1]
	if !n.Agudo {
		t.Fatal("no se acuerda")
	}
	cerca(t, "agudo, cada una al suyo", n.Vista.Asas[Izquierda], Punto{-0.5 / 3, -0.1}, 1e-6)
	cerca(t, "agudo, y la otra", n.Vista.Asas[Derecha], Punto{0.5 / 3, -0.1}, 1e-6)
	n = MallaDe(hecha(t, agudo, Orden{Que: "agudo", Cuales: []int{1}})).Nudos[1]
	if n.Agudo || math.Abs(n.Vista.Asas[Izquierda][1]) > 1e-6 || math.Abs(n.Vista.Asas[Derecha][1]) > 1e-6 {
		t.Errorf("suave, en la recta de uno a otro: %+v", n)
	}
	cerca(t, "en un borde, hacia dentro", n.Vista.Asas[Abajo], Punto{0, 0.7 / 3}, 1e-6)
	cerca(t, "y hacia fuera, igual", n.Vista.Asas[Arriba], Punto{0, -0.7 / 3}, 1e-6)
}

// Con la fuente se mueve la rejilla y no la foto: de cada nudo sigue saliendo lo que había debajo.
func TestLaFuenteNoMueveLaFoto(t *testing.T) {
	m := torcida(4, 4)
	p := m.En(capa(model.PasoMalla, map[string]float64{}))
	for _, o := range []Orden{
		{Que: "mover", Cuales: []int{5}, DX: 0.05, DY: 0.04, Fuente: true},
		{Que: "tirar", X: 0.5, Y: 0.5, DX: 0.03, DY: -0.03, Fuente: true, Cerca: Punto{0.01, 0.01}},
	} {
		sale := MallaDe(hecha(t, p, o))
		for i, n := range sale.Nudos {
			s, lejos := m.Donde(n.Vista.En, Punto{1, 1})
			if lejos > 1e-3 {
				continue
			}
			de, _ := m.foto(s)
			cerca(t, o.Que, n.Foto.En, de, 1e-4)
			_ = i
		}
	}
	// En una sin tocar, además, la foto sigue entera.
	nueva := MallaDe(hecha(t, mallaNueva(3, 3), Orden{Que: "mover", Cuales: []int{4}, DX: 0.1, DY: 0.1, Fuente: true},
		Orden{Que: "asa", Cuales: []int{4}, Asa: Abajo, X: 0.7, Y: 0.8, Fuente: true}))
	for i, n := range nueva.Nudos {
		cerca(t, "nudo", n.Foto.En, n.Vista.En, 1e-5)
		for k := range 4 {
			cerca(t, "asa", n.Foto.Asas[k], n.Vista.Asas[k], 1e-5)
		}
		_ = i
	}
	if nueva.Nudos[4].Vista.En != (Punto{0.6, 0.6}) {
		t.Errorf("el nudo no se ha movido: %v", nueva.Nudos[4].Vista.En)
	}
	igual := MallaDe(hecha(t, p, Orden{Que: "igualar"}))
	if !igual.Quieta() || igual.Nudos[5].Vista.En == MallaNueva(4, 4).Nudos[5].Vista.En {
		t.Error("igualar tiene que dejar la rejilla torcida y la foto como estaba")
	}
	if recta := MallaDe(hecha(t, p, Orden{Que: "reiniciar"})); !recta.Quieta() || recta.Nudos[5].Vista.En != (Punto{0.333333, 0.333333}) {
		t.Errorf("reiniciar: %v", recta.Nudos[5].Vista.En)
	}
}

// ── La esfera y las vistas ──────────────────────────────────────────────────

func TestGirarLaEsfera(t *testing.T) {
	centro := Punto{0.5, 0.5}
	cerca(t, "al frente sale lo que se mira", EsferaDe(90, 0, 0).De(centro), Punto{0.75, 0.5}, 1e-9)
	cerca(t, "arriba", EsferaDe(0, 45, 0).De(centro), Punto{0.5, 0.25}, 1e-9)
	cerca(t, "las dos cosas", EsferaDe(-90, 30, 0).De(centro), Punto{0.25, 0.5 - 1.0/6}, 1e-9)
	// Con la cabeza ladeada a la derecha, lo de la derecha baja.
	cerca(t, "ladeada", EsferaDe(0, 0, 30).De(Punto{0.75, 0.5}), Punto{0.75, 0.5 + 1.0/6}, 1e-9)
	for _, e := range []Esfera{EsferaDe(20, 30, 40), EsferaDe(-170, -80, 100)} {
		v := vector{0.3, -0.5, 0.8}
		w := e.aLaVista(e.deLaVista(v))
		for i := range v {
			if math.Abs(v[i]-w[i]) > 1e-12 {
				t.Fatalf("de vuelta: %v", w)
			}
		}
	}
}

func TestLaVistaDeUnaProyeccion(t *testing.T) {
	marco := image.Pt(1000, 500)
	cuadro := model.Paso{Tipo: model.PasoProyeccion, Params: map[string]float64{"modo": 0}, Puntos: []float64{0.2, 0.2, 0.6, 0.1, 0.6, 0.9, 0.2, 0.8}}
	z, vale := PlanoDe(cuadro, marco)
	if !vale || z.Ancho != 403 || z.Alto != 400 {
		t.Errorf("mide %d×%d (%v)", z.Ancho, z.Alto, vale)
	}
	p, _ := z.AlMarco(Punto{0, 0})
	cerca(t, "su esquina", p, Punto{0.2, 0.2}, 1e-12)
	p, _ = z.AlPlano(Punto{0.6, 0.9})
	cerca(t, "y de vuelta", p, Punto{1, 1}, 1e-9)
	cuadro.Params["estirar"] = 2
	if z, _ = PlanoDe(cuadro, marco); z.Ancho != 806 || z.Alto != 400 {
		t.Errorf("estirada mide %d×%d", z.Ancho, z.Alto)
	}
	cuadro.Params["estirar"] = 20
	if z, _ = PlanoDe(cuadro, marco); z.Ancho*z.Alto > 510_000 || z.Ancho < 15*z.Alto {
		t.Errorf("no puede tener más píxeles que el marco, y mide %d×%d", z.Ancho, z.Alto)
	}
	cuadro.Puntos = []float64{0, 0, 1, 1, 1, 0, 0, 1}
	if _, vale = PlanoDe(cuadro, marco); vale {
		t.Error("un cuadro que se cruza no se ve de frente")
	}

	mira := model.Paso{Tipo: model.PasoProyeccion, Params: map[string]float64{"modo": 1, "giro": 30, "cabeceo": 20, "alabeo": 10, "campo": 90}}
	z, _ = PlanoDe(mira, image.Pt(3600, 1800))
	if z.Ancho != 1146 || z.Alto != 764 || !z.Redonda() {
		t.Errorf("la de una esfera mide %d×%d", z.Ancho, z.Alto)
	}
	p, _ = z.AlMarco(Punto{0.5, 0.5})
	cerca(t, "en medio está a donde se mira", p, Punto{0.5 + 30.0/360, 0.5 - 20.0/180}, 1e-9)
	for _, q := range []Punto{{0, 0}, {0.9, 0.2}, {0.3, 1}} {
		en, _ := z.AlMarco(q)
		v, hay := z.AlPlano(en)
		if !hay {
			t.Fatalf("%v no vuelve", q)
		}
		cerca(t, "ida y vuelta", v, q, 1e-9)
	}
	if _, hay := z.AlPlano(Punto{0.5 + 30.0/360 + 0.5, 0.5}); hay {
		t.Error("lo de detrás no se ve")
	}
}

func TestMirarArrastra(t *testing.T) {
	mira := model.Paso{Tipo: model.PasoProyeccion, Params: map[string]float64{"modo": 1, "giro": 170, "cabeceo": 0, "alabeo": 0, "campo": 90}}
	q := hecha(t, mira, Orden{Que: "mirar", DX: -0.5}).Params
	if q["giro"] != -145 || q["cabeceo"] != 0 {
		t.Errorf("a la derecha y dando la vuelta: %v", q)
	}
	if q = hecha(t, mira, Orden{Que: "mirar", DY: 0.5}).Params; q["cabeceo"] != 30 {
		t.Errorf("hacia abajo se ve lo de arriba: %v", q)
	}
	if q = hecha(t, mira, Orden{Que: "mirar", DY: 9}).Params; q["cabeceo"] != 90 {
		t.Errorf("más arriba de arriba no hay nada: %v", q)
	}
	mira.Params["alabeo"] = 90
	if q = hecha(t, mira, Orden{Que: "mirar", DX: 0.1}).Params; math.Abs(q["cabeceo"]-9) > 1e-6 {
		t.Errorf("con la cabeza ladeada, a la derecha es abajo: %v", q)
	}
}

func TestLasAnclas(t *testing.T) {
	const ancho = 1.5
	una := AnclasDe([]float64{0.2, 0.2, 0.5, 0.3}, ancho)
	cerca(t, "una la mueve entera", una.De(Punto{0.9, 0.9}), Punto{0.6, 0.8}, 1e-9)
	// Dos la giran y la agrandan: a una distancia doble, el doble de grande en todas partes.
	dos := AnclasDe([]float64{0.4, 0.5, 0.3, 0.5, 0.6, 0.5, 0.7, 0.5}, ancho)
	cerca(t, "en medio", dos.De(Punto{0.5, 0.5}), Punto{0.5, 0.5}, 1e-9)
	cerca(t, "al doble", dos.De(Punto{0.5, 0.9}), Punto{0.5, 0.7}, 1e-6)
	tres := AnclasDe([]float64{0.1, 0.1, 0.1, 0.1, 0.9, 0.1, 0.9, 0.1, 0.5, 0.5, 0.6, 0.4}, ancho)
	cerca(t, "cada una cae en la suya", tres.De(Punto{0.6, 0.4}), Punto{0.5, 0.5}, 1e-5)
	cerca(t, "y la que no se mueve, no", tres.De(Punto{0.1, 0.1}), Punto{0.1, 0.1}, 1e-5)
	cerca(t, "sin ninguna movida, nada", AnclasDe([]float64{0.1, 0.1, 0.1, 0.1, 0.9, 0.3, 0.9, 0.3, 0.5, 0.8, 0.5, 0.8}, ancho).De(Punto{0.33, 0.77}), Punto{0.33, 0.77}, 1e-9)
	cerca(t, "dos en el mismo sitio", AnclasDe([]float64{0.1, 0.1, 0.2, 0.2, 0.3, 0.3, 0.2, 0.2}, ancho).De(Punto{0.2, 0.2}), Punto{0.2, 0.2}, 1e-9)
}

func TestLoQueNoSePuedePedir(t *testing.T) {
	malla, planos := mallaNueva(2, 2), planosNuevos(1)
	for _, c := range []struct {
		p model.Paso
		o Orden
	}{
		{malla, Orden{Que: "nada"}},
		{malla, Orden{Que: "mover", Cuales: []int{4}}},
		{malla, Orden{Que: "asa", Cuales: []int{0}, Asa: 4}},
		{malla, Orden{Que: "asa"}},
		{planos, Orden{Que: "esquina", Cuales: []int{-1}}},
		{planos, Orden{Que: "esquina"}},
		{planos, Orden{Que: "caras", Caras: 3}},
		{planos, Orden{Que: "partir"}},
		{capa(model.PasoInvertir, nil), Orden{Que: "mover"}},
	} {
		if _, err := Aplicar(c.p, c.o); err == nil {
			t.Errorf("%s se ha tragado %+v", c.p.Tipo, c.o)
		}
	}
	// Fuera de lo que admite la receta se queda en lo más que admite.
	lejos := hecha(t, malla, Orden{Que: "mover", Cuales: []int{0}, DX: -1000})
	if err := lejos.Valida(); err != nil {
		t.Error(err)
	}
}

// Un ancla más no mueve la foto: sale de lo que se ve donde se pone.
//
// VISTO EN ROJO (2026-12-29): saliendo de donde se pone, y sin contar con que el marco es más ancho.
func TestOtraAnclaNoMueveLaFoto(t *testing.T) {
	// Un marco de 2:1, girado un poco alrededor del centro.
	p := model.Paso{Tipo: model.PasoAnclas, Params: map[string]float64{"fuera": 0}, Puntos: []float64{
		0.25, 0.5, 0.3, 0.3, 0.75, 0.5, 0.7, 0.7, 0.5, 0.1, 0.55, 0.2,
	}}
	otra := hecha(t, p, Orden{Que: "anyadir", X: 0.4, Y: 0.8, Cerca: Punto{0.01, 0.02}})
	if len(otra.Puntos) != 16 {
		t.Fatalf("lleva %d números", len(otra.Puntos))
	}
	de, en := Punto(otra.Puntos[12:14]), Punto(otra.Puntos[14:])
	cerca(t, "donde se pone", en, Punto{0.4, 0.8}, 1e-9)
	cerca(t, "de dónde sale", de, AnclasDe(p.Puntos, 2).De(en), 1e-5)
	if d := menos(de, en); math.Hypot(d[0], d[1]) < 0.05 {
		t.Errorf("esta no prueba nada: sale de %v", de)
	}
	if _, err := Aplicar(p, Orden{Que: "quitar"}); err == nil {
		t.Error("eso no se le hace")
	}
	llena := p
	llena.Puntos = make([]float64, 32*4)
	if q := hecha(t, llena, Orden{Que: "anyadir"}); len(q.Puntos) != 32*4 {
		t.Errorf("caben %d", len(q.Puntos)/4)
	}
}
