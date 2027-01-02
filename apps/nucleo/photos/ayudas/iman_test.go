// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ayudas

import (
	"math"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// todo es un imán que se pega a todo.
var todo = Iman{
	Si: true, Alcance: 8, Rejilla: true, Guias: true, Pagina: true, MediaPagina: true, Margenes: true, MedioMargen: true,
	Cajas: true, Medios: true, Huecos: true, Claves: true, Contornos: true, Seleccion: true,
}

func solo(como func(*Iman)) Iman {
	m := Iman{Si: true, Alcance: 8}
	como(&m)
	return m
}

func mismoPunto(a, b Punto) bool { return cerca(a[0], b[0]) && cerca(a[1], b[1]) }

func quiere(t *testing.T, que string, hay Pegada, d Punto, senyales ...Senyal) {
	t.Helper()
	bien := mismoPunto(hay.D, d) && len(hay.Senyales) == len(senyales)
	for i := range senyales {
		bien = bien && hay.Senyales[i].Clase == senyales[i].Clase && mismoTramo(hay.Senyales[i].Tramo, senyales[i].Tramo) && cerca(hay.Senyales[i].Mide, senyales[i].Mide)
	}
	if !bien {
		t.Errorf("%s: %+v\ny tenía que ser %v %+v", que, hay, d, senyales)
	}
}

// VISTO EN ROJO (2026-12-29) sin mirar el alcance, y con el centro pegándose a los bordes.
func TestSePegaPorLosLadosYPorElCentro(t *testing.T) {
	a := &model.Ayudas{Verticales: []float64{0.25}, Horizontales: []float64{0.9}}
	guias := solo(func(m *Iman) { m.Guias = true }).Reunir(a, hoja, nil, nil, nil)
	// La guía está en x = 100; la caja va de 94 a 154, y su lado derecho no llega a ninguna.
	quiere(t, "a una guía por la izquierda", guias.Pegar(PiezaEntera(Caja{94, 20, 154, 60}, nil), 8), Punto{6, 0},
		Senyal{"x", Tramo{{100, 0}, {100, 200}}, 0})
	quiere(t, "y por el centro", guias.Pegar(PiezaEntera(Caja{73, 150, 123, 177}, nil), 8), Punto{2, 3},
		Senyal{"x", Tramo{{100, 0}, {100, 200}}, 0}, Senyal{"y", Tramo{{0, 180}, {400, 180}}, 0})
	quiere(t, "de lejos, no", guias.Pegar(PiezaEntera(Caja{91, 20, 151, 60}, nil), 8), Punto{})
	quiere(t, "justo a lo que alcanza, tampoco", guias.Pegar(PiezaEntera(Caja{92, 20, 152, 60}, nil), 8), Punto{})

	pagina := solo(func(m *Iman) { m.Pagina, m.MediaPagina = true, true }).Reunir(nil, hoja, nil, nil, nil)
	quiere(t, "al centro de la página", pagina.Pegar(PiezaEntera(Caja{173, 30, 233, 70}, nil), 8), Punto{-3, 0},
		Senyal{"x", Tramo{{200, 0}, {200, 200}}, 0})
	// El centro está a 2 del borde, pero el borde es para los lados.
	quiere(t, "el centro no va a un borde", pagina.Pegar(PiezaEntera(Caja{-18, 30, 22, 70}, nil), 8), Punto{})
	sinMedio := solo(func(m *Iman) { m.Pagina = true }).Reunir(nil, hoja, nil, nil, nil)
	quiere(t, "sin las mitades", sinMedio.Pegar(PiezaEntera(Caja{173, 30, 233, 70}, nil), 8), Punto{})
	apagado := Iman{Guias: true}.Reunir(a, hoja, nil, nil, nil)
	quiere(t, "apagado", apagado.Pegar(PiezaEntera(Caja{94, 20, 154, 60}, nil), 8), Punto{})
}

func TestSePegaALasDemasCapas(t *testing.T) {
	d := solo(func(m *Iman) { m.Cajas, m.Medios = true, true }).Reunir(nil, hoja, []Objeto{deCaja(Caja{100, 100, 200, 140})}, nil, nil)
	// Por los dos lados a la vez, que mide lo mismo; la línea va de una a la otra, y dice lo que las separa.
	quiere(t, "encima de otra igual", d.Pegar(PiezaEntera(Caja{97, 20, 197, 60}, nil), 8), Punto{3, 0},
		Senyal{"x", Tramo{{100, 20}, {100, 140}}, 40}, Senyal{"x", Tramo{{200, 20}, {200, 140}}, 40}, Senyal{"x", Tramo{{150, 20}, {150, 140}}, 40})
	quiere(t, "un asa, solo en su eje", d.Pegar(PiezaDePunto(Punto{98, 99}, [2]bool{true, false}), 8), Punto{2, 0},
		Senyal{"x", Tramo{{100, 99}, {100, 140}}, 1})
}

func TestEntreDosLoMismoQueEntreOtras(t *testing.T) {
	d := solo(func(m *Iman) { m.Huecos = true }).Reunir(nil, hoja, []Objeto{deCaja(Caja{150, 100, 200, 140}), deCaja(Caja{40, 90, 120, 130})}, nil, nil)
	// Entre las dos hay 30.
	quiere(t, "a la derecha", d.Pegar(PiezaEntera(Caja{227, 110, 257, 150}, nil), 8), Punto{3, 0},
		Senyal{"flecha", Tramo{{120, 130}, {150, 130}}, 30}, Senyal{"flecha", Tramo{{200, 130}, {230, 130}}, 30})
	quiere(t, "a la izquierda", d.Pegar(PiezaEntera(Caja{-22, 110, 8, 150}, nil), 8), Punto{2, 0},
		Senyal{"flecha", Tramo{{10, 130}, {40, 130}}, 30}, Senyal{"flecha", Tramo{{120, 130}, {150, 130}}, 30})
	quiere(t, "en medio", d.Pegar(PiezaEntera(Caja{127, 110, 137, 150}, nil), 8), Punto{3, 0},
		Senyal{"flecha", Tramo{{120, 130}, {130, 130}}, 10}, Senyal{"flecha", Tramo{{140, 130}, {150, 130}}, 10})
	quiere(t, "en otra fila", d.Pegar(PiezaEntera(Caja{227, 10, 257, 50}, nil), 8), Punto{})
	quiere(t, "estirando, no se reparte", d.Pegar(PiezaDePunto(Punto{227, 110}, [2]bool{true, true}), 8), Punto{})
	tallas := d.ConTallas(Punto{230, 100}, [2]int{1, -1})
	quiere(t, "tan ancha como otra", tallas.Pegar(PiezaDePunto(Punto{306, 30}, [2]bool{true, true}), 8), Punto{4, 0},
		Senyal{"flecha", Tramo{{40, 110}, {120, 110}}, 80})
	quiere(t, "y tan alta, hacia arriba", tallas.Pegar(PiezaDePunto(Punto{260, 57}, [2]bool{true, true}), 8), Punto{0, 3},
		Senyal{"flecha", Tramo{{175, 100}, {175, 140}}, 40}, Senyal{"flecha", Tramo{{80, 90}, {80, 130}}, 40})
}

// Cada gesto pone las suyas: las de uno no pueden pisar las de otro.
//
// VISTO EN ROJO (2026-12-29) añadiéndolas a la lista que comparten.
func TestLasTallasDeUnGestoSonSuyas(t *testing.T) {
	d := Dianas{Lineas: make([]Linea, 0, 8), Cajas: []Caja{{0, 0, 80, 40}}}
	una := d.ConTallas(Punto{100, 0}, [2]int{1, 0})
	d.ConTallas(Punto{300, 0}, [2]int{1, 0})
	quiere(t, "tan ancha como otra", una.Pegar(PiezaDePunto(Punto{178, 30}, [2]bool{true, true}), 8), Punto{2, 0},
		Senyal{"flecha", Tramo{{0, 20}, {80, 20}}, 80})
}

func TestLosPuntosClaveVanAntes(t *testing.T) {
	redonda := elipse(Punto{100, 100}, 40, 40)
	d := solo(func(m *Iman) { m.Claves, m.Contornos, m.Pagina, m.MediaPagina = true, true, true, true }).Reunir(nil, hoja, []Objeto{redonda}, nil, nil)
	quiere(t, "a su extremo", d.Pegar(PiezaDePunto(Punto{144, 97}, [2]bool{true, true}), 8), Punto{-4, 3},
		Senyal{"punto", Tramo{{140, 100}, {140, 100}}, 0}, Senyal{"y", Tramo{{0, 100}, {400, 100}}, 0})
	// Lejos de los puntos clave, al borde: a 45°.
	k := 40 / math.Sqrt2
	hay := d.Pegar(PiezaDePunto(Punto{100 + k + 3, 100 + k + 3}, [2]bool{true, true}), 8)
	if math.Hypot(hay.D[0]+3, hay.D[1]+3) > 0.02 || len(hay.Senyales) != 1 {
		t.Errorf("al borde: %+v", hay)
	}
	linea := deLinea(Punto{10, 10}, Punto{60, 10})
	abierta := solo(func(m *Iman) { m.Contornos = true }).Reunir(nil, hoja, []Objeto{linea}, nil, nil)
	quiere(t, "a una línea", abierta.Pegar(PiezaDePunto(Punto{30, 14}, [2]bool{true, true}), 8), Punto{0, -4}, Senyal{"punto", Tramo{{30, 10}, {30, 10}}, 0})
	quiere(t, "y a su punta", abierta.Pegar(PiezaDePunto(Punto{66, 10}, [2]bool{true, true}), 8), Punto{-6, 0}, Senyal{"punto", Tramo{{60, 10}, {60, 10}}, 0})
	// De la punta de una abierta no se vuelve a su principio.
	codo := Dianas{Bordes: []Objeto{{Borde: []Punto{{0, 0}, {100, 0}, {100, 100}}, Abierto: true}}}
	quiere(t, "un codo no se cierra", codo.Pegar(PiezaDePunto(Punto{50, 52}, [2]bool{true, true}), 8), Punto{})
	quiere(t, "una caja, por los suyos", d.Pegar(PiezaEntera(Caja{143, 80, 163, 120}, []Punto{{143, 100}}), 8), Punto{-3, 0},
		Senyal{"punto", Tramo{{140, 100}, {140, 100}}, 0}, Senyal{"y", Tramo{{0, 100}, {400, 100}}, 0})
}

func TestSePegaALaCuadricula(t *testing.T) {
	m := solo(func(m *Iman) { m.Rejilla = true })
	derecha := m.Reunir(nil, hoja, nil, nil, Familias(numeros{"rejilla": model.RejillaCuadrada, "cada1": 0.1, "partes1": 2, "centrox": 0.01}, hoja, [2]Compas{}))
	quiere(t, "a la más cercana, también de las finas", derecha.Pegar(PiezaDePunto(Punto{61, 37}, [2]bool{true, true}), 8), Punto{3, 3})
	torcida := m.Reunir(nil, hoja, nil, nil, Familias(numeros{"rejilla": model.RejillaTresEjes, "cada1": 0.1, "partes1": 1}, hoja, [2]Compas{}))
	k := 40 * math.Sqrt(3) / 2
	quiere(t, "a un cruce", torcida.Pegar(PiezaDePunto(Punto{k + 3, 20 - 2}, [2]bool{true, true}), 8), Punto{-3, 2})
	// En medio de un lado vertical: el cruce queda lejos, y la línea, a dos.
	quiere(t, "a una línea", torcida.Pegar(PiezaDePunto(Punto{k + 2, 40}, [2]bool{true, true}), 8), Punto{-2, 0})
	quiere(t, "un asa de un lado, no", torcida.Pegar(PiezaDePunto(Punto{k + 2, 40}, [2]bool{true, false}), 8), Punto{})
}

func TestALoSeleccionadoYALosMargenes(t *testing.T) {
	a := &model.Ayudas{Params: numeros{"izquierda": 0.1, "columnas": 2, "medianil": 0.05}}
	c := Caja{300, 150, 320, 160}
	d := todo.Reunir(a, hoja, nil, &c, nil)
	quiere(t, "a un margen y a la selección", d.Pegar(PiezaEntera(Caja{42, 161, 72, 181}, nil), 8), Punto{-2, -1},
		Senyal{"x", Tramo{{40, 0}, {40, 200}}, 0}, Senyal{"y", Tramo{{40, 160}, {320, 160}}, 230})
	quiere(t, "a una columna", d.Pegar(PiezaEntera(Caja{228, 23, 268, 43}, nil), 8), Punto{2, 0},
		Senyal{"x", Tramo{{230, 0}, {230, 200}}, 0})
}

func TestEnPixelesEnteros(t *testing.T) {
	m := Iman{Pixeles: true}
	if d := m.Cuadrar(Punto{10.3, 5}, Punto{2.4, 0.5}); !mismoPunto(d, Punto{2.7, 1}) {
		t.Errorf("donde cae: %v", d)
	}
	m.Enteros = true
	if d := m.Cuadrar(Punto{10.3, 5}, Punto{2.4, -0.5}); d != (Punto{2, 0}) {
		t.Errorf("lo que anda: %v", d)
	}
	if d := (Iman{Enteros: true}).Cuadrar(Punto{10.3, 5}, Punto{2.4, 0.5}); d != (Punto{2.4, 0.5}) {
		t.Errorf("sin pedirlo: %v", d)
	}
}
