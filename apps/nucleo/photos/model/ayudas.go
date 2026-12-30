// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"maps"
	"slices"
)

// # Ayudas
//
// Lo que se dibuja encima de la foto para colocar lo demás: guías, columnas, márgenes y cuadrícula. Van
// con ella, como en cualquier editor, y no cambian ni un píxel. Lo que se ve o se esconde y a qué se
// pega lo que se mueve es de cada dispositivo, y no está aquí. También van las vistas guardadas, que son
// los sitios de la foto a los que se quiere volver, y las muestras, los puntos en los que se mira el color.
//
// Los sitios van en partes del marco, y las distancias, en partes de su lado largo.
type Ayudas struct {
	// Verticales y Horizontales son las guías: a qué parte del ancho, y a qué parte del alto.
	Verticales   []float64          `json:"verticales,omitempty"`
	Horizontales []float64          `json:"horizontales,omitempty"`
	Params       map[string]float64 `json:"params,omitempty"`
	Vistas       []VistaGuardada    `json:"vistas,omitempty"`
	Muestras     []Muestra          `json:"muestras,omitempty"`
}

// VistaGuardada es desde dónde se mira la foto: `x` e `y` son el punto que queda en el centro de la
// mesa; `z`, cuánto se amplía, que 1 es la foto entera, y `giro`, los grados que está girada la mesa.
type VistaGuardada struct {
	Nombre string             `json:"nombre"`
	Params map[string]float64 `json:"params"`
}

// Muestra es un punto de la foto: `x`, `y` y, en `modelo`, cómo se dice su color.
type Muestra struct {
	Params map[string]float64 `json:"params"`
}

// Las maneras de decir un color.
const (
	EnRGB         = iota // de 0 a 255
	EnTantos             // el mismo, en tantos por ciento
	EnHexadecimal        // como en la web
	EnTSL                // tono, saturación y luminosidad
	EnLab
	EnCMYK
	EnGris  // la luz que da
	EnTinta // la suma de las cuatro
)

// Las clases de cuadrícula, en `rejilla`.
const (
	RejillaAutomatica  = 0 // la que toque según lo que se amplíe
	RejillaCuadrada    = 1
	RejillaRectangular = 2
	RejillaDosEjes     = 3
	RejillaTresEjes    = 4 // con un plano, solo las líneas de ese plano: 1 suelo, 2 frente, 3 lado
	RejillaCubo        = 5 // los tres ejes, de un cubo que se gira
)

// MedidaDeOficio es la unidad de `metros` en un dibujo que no dice cuál: metros.
const MedidaDeOficio = 2

const (
	// MaxGuias son las que caben de cada clase.
	MaxGuias    = 100
	MaxVistas   = 32
	MaxMuestras = 16
)

var (
	deTinta = [2]float64{0, 0xffffff}
	deVista = limites{"x": {0, 1}, "y": {0, 1}, "z": {0.01, 1000}, "giro": {-180, 180}}

	deMuestra = limites{"x": {0, 1}, "y": {0, 1}, "modelo": {EnRGB, EnTinta}}
	// deAyudas: sin ellas, el origen en la esquina, ningún margen, una columna y una fila, y la
	// cuadrícula automática. `cada2` y `cada3`, y sus partes, valen lo que las primeras.
	deAyudas = limites{
		"origenx": enElMarco, "origeny": enElMarco, "fijas": {0, 1},
		"izquierda": {0, 1}, "arriba": {0, 1}, "derecha": {0, 1}, "abajo": {0, 1},
		"columnas": {1, 64}, "filas": {1, 64}, "medianil": {0, 1}, "relleno": {0, 1},
		"rejilla": {0, 5}, "plano": {0, 3}, "medios": {1, 12}, "centrox": enElMarco, "centroy": enElMarco,
		"cada1": {0.0001, 2}, "cada2": {0.0001, 2}, "cada3": {0.0001, 2},
		"partes1": {1, 64}, "partes2": {1, 64}, "partes3": {1, 64},
		"angulo1": {-180, 180}, "angulo2": {-180, 180}, "angulo3": {-180, 180},
		"elevacion": {-90, 90}, "orientacion": {-180, 180}, "alabeo": {-180, 180},
		"tintaguias": deTinta, "tintacolumnas": deTinta, "tintamargenes": deTinta, "tintalineas": deTinta, "tintapartes": deTinta,
		"velolineas": {0, 1}, "velopartes": {0, 1},
		// Lo que mide de verdad el lado largo, en metros, y en qué unidad se dice.
		"metros": {1e-6, 1e9}, "medida": {0, 7},
	}
)

func (a *Ayudas) valida() error {
	if a == nil {
		return nil
	}
	for _, guias := range [][]float64{a.Verticales, a.Horizontales} {
		if len(guias) > MaxGuias {
			return invalido("%d guías; el máximo es %d", len(guias), MaxGuias)
		}
		for _, v := range guias {
			if err := numero("una guía", v, enElMarco[0], enElMarco[1]); err != nil {
				return err
			}
		}
	}
	if len(a.Vistas) > MaxVistas {
		return invalido("%d vistas guardadas; el máximo es %d", len(a.Vistas), MaxVistas)
	}
	for _, v := range a.Vistas {
		if v.Nombre == "" {
			return invalido("una vista guardada necesita nombre")
		}
		if err := letrero("una vista", v.Nombre); err != nil {
			return err
		}
		if err := validaParams("una vista", v.Params, deVista, nil); err != nil {
			return err
		}
	}
	if len(a.Muestras) > MaxMuestras {
		return invalido("%d muestras de color; el máximo es %d", len(a.Muestras), MaxMuestras)
	}
	for _, m := range a.Muestras {
		if err := validaParams("una muestra", m.Params, deMuestra, nil); err != nil {
			return err
		}
	}
	return validaParams("las ayudas", a.Params, nil, deAyudas)
}

// Hay dice si hay alguna.
func (a *Ayudas) Hay() bool {
	return a != nil && len(a.Verticales)+len(a.Horizontales)+len(a.Params)+len(a.Vistas)+len(a.Muestras) > 0
}

// Clonar las copia, si las hay.
func (a *Ayudas) Clonar() *Ayudas {
	if a == nil {
		return nil
	}
	vistas := slices.Clone(a.Vistas)
	for i := range vistas {
		vistas[i].Params = maps.Clone(vistas[i].Params)
	}
	muestras := slices.Clone(a.Muestras)
	for i := range muestras {
		muestras[i].Params = maps.Clone(muestras[i].Params)
	}
	return &Ayudas{slices.Clone(a.Verticales), slices.Clone(a.Horizontales), maps.Clone(a.Params), vistas, muestras}
}

func (a *Ayudas) canonica() map[string]any {
	m := map[string]any{}
	poner(m, "verticales", fijosDe(a.Verticales))
	poner(m, "horizontales", fijosDe(a.Horizontales))
	poner(m, "params", fijos(a.Params))
	vistas := make([]map[string]any, len(a.Vistas))
	for i, v := range a.Vistas {
		vistas[i] = map[string]any{"nombre": v.Nombre, "params": fijos(v.Params)}
	}
	poner(m, "vistas", vistas)
	muestras := make([]map[string]any, len(a.Muestras))
	for i, x := range a.Muestras {
		muestras[i] = map[string]any{"params": fijos(x.Params)}
	}
	poner(m, "muestras", muestras)
	return m
}

// Ajustar deja en sus límites lo que se haya salido.
func (a *Ayudas) Ajustar() {
	enSuSitio(a.Params, deAyudas)
	for _, v := range a.Vistas {
		enSuSitio(v.Params, deVista)
	}
	for _, m := range a.Muestras {
		enSuSitio(m.Params, deMuestra)
	}
	for _, guias := range [][]float64{a.Verticales, a.Horizontales} {
		for i, v := range guias {
			guias[i] = min(enElMarco[1], max(enElMarco[0], v))
		}
	}
}

// LimiteDeAyuda son los valores que admite uno de sus parámetros.
func LimiteDeAyuda(nombre string) [2]float64 { return deAyudas[nombre] }
