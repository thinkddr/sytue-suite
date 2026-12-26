// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"maps"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor/figuras"
)

// Los tiempos ensayados y el lápiz de presentar (`slides/presentar.ts`), sin pantalla: los
// dos cumplen los vectores compartidos de `diapos-funciones.json`.

// TiemposEnsayados es la opción «Con los tiempos ensayados» del avance automático.
const TiemposEnsayados = -1

// hayEnsayo dice si alguna diapositiva lleva su tiempo: sin ninguna, la opción no se ofrece.
func hayEnsayo(diapos []Diapo) bool {
	return slices.ContainsFunc(diapos, func(d Diapo) bool { _, ok := AvanceDe(d); return ok })
}

// PasoSolo es lo que hace sola una presentación: esperar e ir a una posición.
type PasoSolo struct {
	Espera      time.Duration
	Diapo, Paso int
}

// PasoAutomatico es `pasoAutomatico`: lo que toca en la posición (diapo, paso), o false si se
// queda ahí. Con segundos fijos es un bucle; con los tiempos ensayados cada diapositiva dura
// lo suyo, repartido entre sus animaciones, una sin tiempo espera a la persona y al acabar no
// se vuelve a empezar.
func PasoAutomatico(diapos []Diapo, diapo, paso, avance int) (PasoSolo, bool) {
	if avance > 0 {
		d, p := AvanceAutomatico(diapos, diapo, paso)
		return PasoSolo{time.Duration(avance) * time.Second, d, p}, true
	}
	if avance != TiemposEnsayados || diapo < 0 || diapo >= len(diapos) {
		return PasoSolo{}, false
	}
	propio, ok := AvanceDe(diapos[diapo])
	d, p := Avanzar(diapos, diapo, paso, 1)
	if !ok || (d == diapo && p == paso) {
		return PasoSolo{}, false
	}
	ms := redondoJS(propio * 1000 / float64(Pasos(diapos[diapo])+1))
	return PasoSolo{time.Duration(ms) * time.Millisecond, d, p}, true
}

// Ensayo es uno en marcha: en qué diapositiva se está, desde cuándo y lo que lleva cada una.
type Ensayo struct {
	ID    string
	Desde time.Time
	Lleva map[string]time.Duration
}

// Pasar lleva el ensayo a la diapositiva `id`: lo que llevaba la que se deja se suma a lo
// suyo, porque volver a una es seguir contándola.
func (e Ensayo) Pasar(id string, ahora time.Time) Ensayo {
	lleva := maps.Clone(e.Lleva)
	if lleva == nil {
		lleva = map[string]time.Duration{}
	}
	lleva[e.ID] += max(0, ahora.Sub(e.Desde))
	return Ensayo{ID: id, Desde: ahora, Lleva: lleva}
}

// Total es lo que ha durado hasta ahora.
func (e Ensayo) Total() time.Duration {
	var t time.Duration
	for _, d := range e.Lleva {
		t += d
	}
	return t
}

// aplicarEnsayo escribe los tiempos en sus diapositivas, en segundos con una décima. Las que
// no se han enseñado se quedan como estaban.
func aplicarEnsayo(diapos []Diapo, lleva map[string]time.Duration) {
	for i := range diapos {
		d, ok := lleva[diapos[i].ID]
		if !ok {
			continue
		}
		s, _ := AvanceDe(Diapo{Avance: puntero(max(0.1, float64(d.Milliseconds())/1000))})
		diapos[i].Avance = &s
	}
}

// ---- lápiz ----

// grosorLapiz es el del trazo, en px del escenario; su color es el del láser.
const grosorLapiz = 4

// caminoDeTrazo es el camino SVG de un trazo en px del escenario, con una décima; un toque
// sin mover es un punto.
func caminoDeTrazo(pts []fyne.Position) string {
	if len(pts) == 0 {
		return ""
	}
	resto := pts[1:]
	if len(resto) == 0 {
		resto = pts
	}
	par := func(p fyne.Position) string {
		una := func(v float32) string { return figuras.N2(redondoJS(float64(v)*10) / 10) }
		return una(p.X) + " " + una(p.Y)
	}
	var b strings.Builder
	b.WriteString("M" + par(pts[0]))
	for _, p := range resto {
		b.WriteString("L" + par(p))
	}
	return b.String()
}
