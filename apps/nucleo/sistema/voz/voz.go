// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package voz lee texto en voz alta con la voz del SISTEMA: lo que en la web es
// `speechSynthesis` del navegador («Leer en voz alta» de CertiPDF).
//
//   - macOS: `say`, con la primera voz instalada del idioma pedido (`say -v '?'`).
//   - Windows: `System.Speech` (SAPI) desde PowerShell, con la voz de esa cultura.
//   - Linux: Speech Dispatcher (`spd-say`), el mismo servicio que usa el lector de
//     pantalla Orca, con el idioma pedido.
//
// Donde no hay voz —Android, iOS, un Linux sin Speech Dispatcher— [Leer] devuelve
// [ErrNoDisponible] y quien llama lo DICE (`pdf.speak.unsupported`), igual que la web
// en un navegador sin `speechSynthesis`: callarse se leería como un botón roto.
//
// ponytail: Android e iOS tienen voz (TextToSpeech, AVSpeechSynthesizer), pero piden
// JNI y Objective-C que desde el frontal no se pueden ver funcionar. Se relevan cuando
// haya un móvil donde probarlos.
package voz

import (
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
)

// ErrNoDisponible es que este sistema no tiene voz que usar.
var ErrNoDisponible = errors.New("voz: el sistema no lee en voz alta")

// Leer empieza a leer `texto` en `idioma` (BCP 47, «es-ES») y vuelve enseguida.
// `alAcabar` se llama UNA vez, en su propia rutina, cuando termina: porque acabó o
// porque se calló. Devuelve con qué callarla.
func Leer(texto, idioma string, alAcabar func()) (callar func(), err error) {
	// Un salto de línea parte el texto en mensajes en Speech Dispatcher: se lee seguido.
	texto = strings.Join(strings.Fields(texto), " ")
	if texto == "" {
		return func() {}, nil
	}
	return leer(texto, idioma, "", 1, alAcabar)
}

// LeerCon es [Leer] a otra velocidad —1 es la de la voz; 2, el doble— y con la voz de ese
// nombre, que tiene que ser una de [Voces]. Sin nombre, la que elija [Leer].
func LeerCon(texto, idioma, nombre string, velocidad float64, alAcabar func()) (callar func(), err error) {
	texto = strings.Join(strings.Fields(texto), " ")
	if texto == "" {
		return func() {}, nil
	}
	return leer(texto, idioma, nombre, velocidad, alAcabar)
}

// maxVoces es cuántas se ofrecen: Speech Dispatcher da cientos de variantes por idioma.
const maxVoces = 40

// Voces son los nombres de las voces instaladas que hablan ese idioma, como los da el
// sistema. Tarda lo que tarde el sistema en contestar: no se llama desde la interfaz.
func Voces(idioma string) []string {
	if lengua(idioma) == "" {
		return nil
	}
	v := listar(idioma)
	return v[:min(len(v), maxVoces)]
}

// vocesDe son, de la lista de `say -v '?'`, las de esa lengua.
func vocesDe(lista, idioma string) []string {
	var out []string
	for linea := range strings.SplitSeq(lista, "\n") {
		if m := lineaDeVoz.FindStringSubmatch(linea); len(m) > 2 && lengua(m[2]) == lengua(idioma) && !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// vocesDeSpd son, de la tabla de `spd-say -L` —nombre, idioma y variante—, las de esa
// lengua. El nombre puede llevar espacios; las otras dos columnas, no.
func vocesDeSpd(tabla, idioma string) []string {
	var out []string
	for linea := range strings.SplitSeq(tabla, "\n") {
		c := strings.Fields(linea)
		if len(c) < 3 || lengua(c[len(c)-2]) != lengua(idioma) {
			continue
		}
		if n := strings.Join(c[:len(c)-2], " "); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// palabrasPorMinuto es la velocidad que entiende `say`: la suya de siempre son 175.
func palabrasPorMinuto(velocidad float64) int { return int(math.Round(175 * velocidad)) }

// ritmoDeSpd es la de Speech Dispatcher, de -100 a 100: con eSpeak, 80 palabras por
// minuto en un extremo, 175 en el cero y 450 en el otro.
func ritmoDeSpd(velocidad float64) int {
	recorrido := 450.0 - 175
	if velocidad < 1 {
		recorrido = 175 - 80
	}
	return int(math.Round(min(max(175*(velocidad-1)/recorrido, -1), 1) * 100))
}

// ritmoDeSAPI es la de Windows, de -10 a 10: diez puntos son el triple de rápido.
func ritmoDeSAPI(velocidad float64) int {
	return int(math.Round(min(max(10*math.Log(velocidad)/math.Log(3), -10), 10)))
}

// lengua es la parte del idioma que entienden las voces: «es» de «es-ES». El noruego se
// declara con dos códigos, y las voces llevan el suyo.
func lengua(idioma string) string {
	l, _, _ := strings.Cut(strings.ReplaceAll(idioma, "_", "-"), "-")
	if l = strings.ToLower(l); l == "no" {
		return "nb"
	}
	return l
}

// lineaDeVoz es una línea de `say -v '?'`: el nombre (que puede llevar espacios y
// paréntesis), su idioma como `es_ES` y, detrás de «#», una frase de muestra.
var lineaDeVoz = regexp.MustCompile(`^(.+?)\s+([a-z]{2,3})[_-]([A-Za-z0-9]{2,4})\s+#`)

// vozDe elige, de la lista de `say -v '?'`, la voz para `idioma`: la de su región si la
// hay y si no, la primera de su lengua. Vacío es que no hay ninguna y se lee con la del
// sistema.
func vozDe(lista, idioma string) string {
	l := lengua(idioma)
	_, region, _ := strings.Cut(strings.ReplaceAll(idioma, "_", "-"), "-")
	primera := ""
	for linea := range strings.SplitSeq(lista, "\n") {
		m := lineaDeVoz.FindStringSubmatch(linea)
		if len(m) < 4 || lengua(m[2]) != l {
			continue
		}
		if region != "" && strings.EqualFold(m[3], region) {
			return m[1]
		}
		if primera == "" {
			primera = m[1]
		}
	}
	return primera
}
