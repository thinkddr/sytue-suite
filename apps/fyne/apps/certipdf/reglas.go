// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
Reglas, cuadrícula y guías del visor: las cuentas, que son las de `reglas.ts` de la web (los casos
de las dos, en `testdata/reglas.json`). Son de cómo se mira el documento; nada de esto va al PDF.
Lo que se ve está en `guias.go`.
*/

// unidad es en qué miden las reglas, con el nombre que se guarda y se enseña.
type unidad string

var unidades = []unidad{"mm", "cm", "in", "pt"}

const puntosPorPulgada = 72.0

// puntos es lo que mide, en puntos.
func (u unidad) puntos() float64 {
	switch u {
	case "mm":
		return puntosPorMM
	case "cm":
		return 10 * puntosPorMM
	case "in":
		return puntosPorPulgada
	}
	return 1
}

// cuadricula es cada cuántos puntos va una raya y cada cuántas, una más fuerte.
func (u unidad) cuadricula() (paso float64, fuertes int) {
	switch u {
	case "in":
		return puntosPorPulgada / 4, 4
	case "pt":
		return 10, 5
	}
	return 5 * puntosPorMM, 2
}

// flecha es lo que mueve una guía una flecha, en puntos.
func (u unidad) flecha() float64 {
	switch u {
	case "in":
		return puntosPorPulgada / 16
	case "pt":
		return 1
	}
	return puntosPorMM
}

// entreNumeros es lo que tiene que haber entre dos números de la regla, en píxeles.
const entreNumeros = 40

// divisiones es cada cuántas unidades lleva número la regla a ese zoom, y en cuántas partes va
// lo de en medio.
func (u unidad) divisiones(zoom float64) (cada, partes int) {
	for diez := 1; ; diez *= 10 {
		for _, d := range [][2]int{{1, 10}, {2, 4}, {5, 5}} {
			cada = d[0] * diez
			if float64(cada)*u.puntos()*zoom < entreNumeros && cada < 1e6 {
				continue
			}
			if u == "in" && cada == 1 {
				return cada, 8
			}
			return cada, d[1]
		}
	}
}

// medida es una distancia en esa unidad, como se escribe: «5,25 cm».
func (u unidad) medida(puntos float64, l i18n.Locale) string {
	k := map[unidad]float64{"pt": 1, "mm": 10}[u]
	if k == 0 {
		k = 100
	}
	return i18n.FormatNumber(l, math.Round(puntos/u.puntos()*k)/k) + " " + string(u)
}

// iman es cuánto hay que correr esos valores para que el más cercano caiga en una guía o en la
// cuadrícula (paso 0, sin ella); 0 si no hay ninguna a menos de tolerancia.
func iman(valores, guias []float64, paso, tolerancia float64) float64 {
	corre, cerca := 0.0, tolerancia
	for _, v := range valores {
		lineas := guias
		if paso > 0 {
			lineas = append(slices.Clone(guias), math.Round(v/paso)*paso)
		}
		for _, l := range lineas {
			if math.Abs(l-v) < cerca {
				corre = l - v
				cerca = math.Abs(corre)
			}
		}
	}
	return corre
}

// vistaDeReglas es lo que se recuerda de quien mira, con los nombres de la web. Ajustar es que lo
// que se dibuja o se mueve cae en las guías y en la cuadrícula.
type vistaDeReglas struct {
	Reglas     bool   `json:"reglas"`
	Cuadricula bool   `json:"cuadricula"`
	Cajas      bool   `json:"cajas"`
	Finas      bool   `json:"finas"` // los trazos de la página, a un píxel a cualquier zoom
	Ajustar    bool   `json:"ajustar"`
	Unidad     unidad `json:"unidad"`
}

func leerVistaDeReglas(guardada string) vistaDeReglas {
	v := vistaDeReglas{Ajustar: true}
	if json.Unmarshal([]byte(guardada), &v) != nil {
		v = vistaDeReglas{Ajustar: true}
	}
	if !slices.Contains(unidades, v.Unidad) {
		v.Unidad = "cm"
	}
	return v
}

// guia es una de las que se sacan de las reglas: vertical, a esa distancia del borde izquierdo de
// la página, u horizontal, del de arriba. En puntos.
type guia struct {
	pagina   int // desde 1
	vertical bool
	en       float64
}

// cercaDeGuia es a cuántos píxeles de una guía o de la cuadrícula cae en ella lo que se arrastra.
const cercaDeGuia = 6

// pasoDeAjuste es el de la cuadrícula si se ve, y 0 si no.
func (v vistaDeReglas) pasoDeAjuste() float64 {
	if !v.Cuadricula {
		return 0
	}
	paso, _ := v.Unidad.cuadricula()
	return paso
}

// imanDeHoja es con qué se ajusta en una página lo que se arrastra. El de serie, con nada.
type imanDeHoja struct {
	verticales, horizontales []float64
	paso                     float64
}

// corre es cuánto se corre lo que pasa por esos puntos de la página, en el SVG.
func (m imanDeHoja) corre(zoom float64, puntos ...[2]float64) (dx, dy float64) {
	xs, ys := make([]float64, len(puntos)), make([]float64, len(puntos))
	for i, q := range puntos {
		xs[i], ys[i] = q[0], q[1]
	}
	cerca := cercaDeGuia / max(zoom, zoomMinimo)
	return iman(xs, m.verticales, m.paso, cerca), iman(ys, m.horizontales, m.paso, cerca)
}

// en es ese punto, corrido.
func (m imanDeHoja) en(zoom float64, q [2]float64) [2]float64 {
	dx, dy := m.corre(zoom, q)
	return [2]float64{q[0] + dx, q[1] + dy}
}
