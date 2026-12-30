// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "slices"

// Los ajustes y filtros que solo están escritos en Go (ADR 0106): el navegador los pinta con
// este mismo motor. Los radios y los tamaños, en fracción del lado largo; los sitios, del marco.
const (
	// Luz y color.
	PasoBrillo        TipoPaso = "brillo"        // -1..+1, sin quemar los extremos
	PasoLucesYSombras TipoPaso = "lucesysombras" // cada una por su lado, mirando la luz de la zona
	PasoRecolorear    TipoPaso = "recolorear"    // un solo tono
	PasoSolarizar     TipoPaso = "solarizar"     // del revés, lo que brilla más que el umbral
	PasoNormales      TipoPaso = "normales"      // un mapa de normales: su relieve y hacia dónde
	PasoTransparencia TipoPaso = "transparencia" // modo: 0 quitar el papel, 1 el borde blanco, 2 el negro, 3 multiplicar

	// Detalle y ruido.
	PasoMediana       TipoPaso = "mediana"
	PasoBilateral     TipoPaso = "bilateral" // alisa sin cruzar los bordes
	PasoExtremo       TipoPaso = "extremo"   // modo: 0 lo más claro de alrededor, 1 lo más oscuro
	PasoPolvo         TipoPaso = "polvo"     // la mediana, solo donde se nota mucho
	PasoMatriz        TipoPaso = "matriz"    // cada píxel, con los pesos de los de al lado, en Puntos
	PasoFrecuencias   TipoPaso = "frecuencias"
	PasoDesentrelazar TipoPaso = "desentrelazar" // modo: 0 guarda las líneas pares, 1 las impares
	PasoDifundir      TipoPaso = "difundir"
	PasoNubes         TipoPaso = "nubes" // ruido de Perlin, de un color a otro

	// Desenfoques que no son iguales en toda la foto.
	PasoProfundidad TipoPaso = "profundidad" // modo: 0 alrededor de una elipse, 1 de una franja
	PasoCampo       TipoPaso = "campo"       // Puntos: sitio y radio de cada uno

	// Los que mueven los píxeles. `fuera` es lo que hay más allá del borde: 0 lo último, 1 la
	// foto otra vez, 2 del revés, 3 nada.
	PasoAfin       TipoPaso = "afin"
	PasoCizalla    TipoPaso = "cizalla" // con Puntos, por una curva y no por una recta
	PasoPolar      TipoPaso = "polar"   // modo: 0 a polares, 1 a rectangulares
	PasoEspejos    TipoPaso = "espejos"
	PasoDesplazar  TipoPaso = "desplazar"  // modo: 0 por la luz, 1 por el rojo y el verde, 2 por unas nubes
	PasoEcuaciones TipoPaso = "ecuaciones" // Texto dice de dónde sale cada punto

	// Los que dibujan con lo que hay.
	PasoProcedural  TipoPaso = "procedural" // Texto dice qué color sale
	PasoVoronoi     TipoPaso = "voronoi"
	PasoTramado     TipoPaso = "tramado" // modo: 0 en blanco y negro, 1 en los 216 colores de la web
	PasoIluminacion TipoPaso = "iluminacion"
)

func init() {
	porTipo := map[TipoPaso]limites{
		PasoBrillo: bipolar,
		PasoLucesYSombras: {
			"sombras": {-1, 1}, "rangosombras": {0, 1}, "luces": {-1, 1}, "rangoluces": {0, 1}, "radio": {0, 0.1},
		},
		PasoRecolorear:    {"tono": {0, 360}, "saturacion": {0, 1}, "luminosidad": {-1, 1}},
		PasoSolarizar:     {"umbral": {0, 1}},
		PasoNormales:      {"fuerza": {0, 4}, "angulo": {-180, 180}, "invertirx": {0, 1}, "invertiry": {0, 1}},
		PasoTransparencia: {"modo": {0, 3}},

		PasoMediana:       {"radio": {0, 0.05}},
		PasoBilateral:     {"radio": {0, 0.1}, "tolerancia": {0.01, 1}},
		PasoExtremo:       {"modo": {0, 1}, "radio": {0, 0.05}, "redondo": {0, 1}},
		PasoPolvo:         {"radio": {0, 0.02}, "tolerancia": {0, 1}},
		PasoMatriz:        {"tamanyo": {0, 0.02}, "constante": {-1, 1}},
		PasoFrecuencias:   {"cantidad": {0, 1}},
		PasoDesentrelazar: {"modo": {0, 1}},
		PasoDifundir:      {"radio": {0, 0.05}},
		PasoNubes: {
			"tamanyo": {0.005, 2}, "octavas": {1, 10}, "persistencia": {0, 1}, "semilla": {0, 999},
			"r0": {0, 1}, "g0": {0, 1}, "b0": {0, 1}, "r1": {0, 1}, "g1": {0, 1}, "b1": {0, 1},
		},

		PasoProfundidad: {
			"modo": {0, 1}, "radio": {0, 0.1}, "x": enElMarco, "y": enElMarco, "ancho": {0.001, 2}, "alto": {0.001, 2},
			"angulo": {-180, 180}, "difuminado": {0, 1},
		},
		PasoCampo: {},

		PasoAfin: {
			"dx": {-1, 1}, "dy": {-1, 1}, "escala": {0.05, 5}, "escalay": {0.05, 5}, "angulo": {-180, 180}, "fuera": {0, 3},
		},
		PasoCizalla:    {"horizontal": {-1, 1}, "vertical": {-1, 1}, "fuera": {0, 3}},
		PasoPolar:      {"modo": {0, 1}},
		PasoEspejos:    {"numero": {1, 24}, "x": enElMarco, "y": enElMarco, "angulo": {-180, 180}, "giro": {-180, 180}},
		PasoDesplazar:  {"modo": {0, 2}, "dx": {-0.5, 0.5}, "dy": {-0.5, 0.5}, "radio": {0, 0.1}, "fuera": {0, 3}},
		PasoEcuaciones: {"p1": {-1, 1}, "p2": {-1, 1}, "p3": {-1, 1}, "fuera": {0, 3}},

		PasoProcedural: {"p1": {-1, 1}, "p2": {-1, 1}, "p3": {-1, 1}},
		PasoVoronoi:    con(rgb, limites{"tamanyo": {0.002, 0.5}, "grosor": {0, 0.05}}),
		PasoTramado:    {"modo": {0, 1}, "tamanyo": {0, 0.02}},
		PasoIluminacion: {
			"difusa": {0, 2}, "ambiente": {0, 1}, "ra": {0, 1}, "ga": {0, 1}, "ba": {0, 1},
			"especular": {0, 2}, "brillo": {1, 128}, "rs": {0, 1}, "gs": {0, 1}, "bs": {0, 1}, "textura": {0, 5},
		},
	}
	for tipo, l := range porTipo {
		rangos[tipo] = l
	}
}

// deMas son los que se añadieron a pasos que ya había: el que falta los deja como eran.
var deMas = map[TipoPaso]limites{
	PasoDesenfoque: {"modo": {0, 2}},                    // 1 la media de un cuadro, 2 la de toda la foto
	PasoBordes:     {"modo": {0, 2}},                    // 1 solo los horizontales, 2 los verticales
	PasoGrano:      {"modo": {0, 2}, "encolor": {0, 1}}, // 1 al azar en cada píxel, 2 en campana
	PasoSemitono:   {"modo": {0, 2}, "encolor": {0, 1}}, // 1 redondos, 2 líneas; en color, las cuatro tintas
	PasoNeblina:    {"distancia": {0, 1}, "exposicion": {-2, 2}},
	PasoByN:        {"amarillo": {-1, 1}, "cian": {-1, 1}, "magenta": {-1, 1}},
	PasoRuido:      {"color": {0, 1}, "detalle": {0, 1}},
}

// listaDeNumeros es lo que lleva en Puntos un paso que no es una curva: fichas de unos cuantos
// números, cada uno con sus límites.
type listaDeNumeros struct {
	De [][2]float64 `json:"de"`
	// Cuantas fichas puede llevar: entre la primera y la última, o solo esas si es Justas.
	Cuantas []int `json:"cuantas"`
	Justas  bool  `json:"justas,omitempty"`
	// Enteros son los que eligen de una lista.
	Enteros []int `json:"enteros,omitempty"`
}

// NumerosPorLuz son los de cada una de las de [PasoIluminacion]: su clase (0 foco, 1 punto, 2
// de lejos), dónde está, a dónde mira, su altura, cuánto se abre, cuánto se deshace su borde,
// su color y su fuerza. NumerosPorCampo y NumerosPorFrecuencia, el sitio de cada punto y su
// radio; el de una frecuencia, en ciclos por lado largo.
const (
	NumerosPorLuz        = 12
	NumerosPorCampo      = 3
	NumerosPorFrecuencia = 3
)

var numerosDePaso = map[TipoPaso]listaDeNumeros{
	PasoMatriz:      {De: [][2]float64{{-100, 100}}, Cuantas: []int{9, 25}, Justas: true},
	PasoCampo:       {De: [][2]float64{enElMarco, enElMarco, {0, 0.1}}, Cuantas: []int{1, 16}},
	PasoFrecuencias: {De: [][2]float64{{-8192, 8192}, {-8192, 8192}, {0.5, 2000}}, Cuantas: []int{0, 12}},
	PasoIluminacion: {
		De: [][2]float64{
			{0, 2}, enElMarco, enElMarco, enElMarco, enElMarco, {0.01, 2}, {1, 90}, {0, 1}, {0, 1}, {0, 1}, {0, 1}, {0, 4},
		},
		Cuantas: []int{1, 8}, Enteros: []int{0},
	},
}

func (l listaDeNumeros) valida(tipo TipoPaso, puntos []float64) error {
	n := len(puntos) / len(l.De)
	bien := len(puntos)%len(l.De) == 0 && n >= l.Cuantas[0] && n <= l.Cuantas[1]
	if !bien || (l.Justas && !slices.Contains(l.Cuantas, n)) {
		return invalido("a %s le sobran o le faltan números", tipo)
	}
	for i, v := range puntos {
		cual := i % len(l.De)
		if err := numero(tipo+".puntos", v, l.De[cual][0], l.De[cual][1]); err != nil {
			return err
		}
		if slices.Contains(l.Enteros, cual) && v != float64(int(v)) {
			return invalido("%s.puntos = %g, y es una opción de una lista", tipo, v)
		}
	}
	return nil
}
