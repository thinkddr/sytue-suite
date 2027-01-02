// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # Las formas retocadas (`packages/escena/src/trazadoForma.ts`)
//
// Las que llevan tiradores amarillos tienen en su geometría, en vez de un número, la letra de un ajuste:
// los `adj` de Office, en su orden y en cienmilésimas. La retocada se llama `roundRect:30000`.

// ajuste es lo que vale uno de fábrica y hasta dónde llega.
type ajuste struct {
	De  int    `json:"v"`
	Max string `json:"max"`
}

type tiradorDe struct {
	N int    `json:"n"`
	X string `json:"x"`
	Y string `json:"y"`
}

var ajustadaRe = expresion.Perezosa(`^([a-zA-Z0-9]{1,40}):(\d{1,7}(?:,\d{1,7}){0,2})$`)

// ajustable es la geometría de una de las que se retocan, por su nombre: retocada o no.
func ajustable(forma string) (formaDeCatalogo, bool) {
	id, v, _ := strings.Cut(forma, ":")
	f, ok := leida().ajustables[id]
	if !ok || id == forma {
		return f, ok
	}
	if !ajustadaRe.MatchString(forma) {
		return f, false
	}
	for x := range strings.SplitSeq(v, ",") {
		n, _ := strconv.Atoi(x)
		f.valores = append(f.valores, n)
	}
	return f, len(f.valores) <= len(f.Ajustes)
}

// EsAjustada es `esFormaAjustada`.
func EsAjustada(forma string) bool {
	_, ok := ajustable(forma)
	return ok && strings.Contains(forma, ":")
}

// SinAjustes es `sinAjustes`: `roundRect:30000` → `roundRect`; las demás, tal cual.
func SinAjustes(forma string) string {
	if !EsAjustada(forma) {
		return forma
	}
	id, _, _ := strings.Cut(forma, ":")
	return id
}

// AjustesDe son los de una forma, uno por cada `adj` de Office; nil si no se retoca.
func AjustesDe(forma string) []int {
	f, ok := ajustable(forma)
	if !ok {
		return nil
	}
	out := make([]int, len(f.Ajustes))
	for i := range out {
		out[i] = f.vale(i)
	}
	return out
}

func (f formaDeCatalogo) vale(i int) int {
	if i < len(f.valores) {
		return f.valores[i]
	}
	return f.Ajustes[i].De
}

// ConAjustes es `conAjustes`: una forma con esos ajustes; los que falten, los de fábrica.
func ConAjustes(id string, valores []int) string {
	f, ok := leida().ajustables[id]
	if !ok {
		return id
	}
	out, iguales := make([]string, len(f.Ajustes)), true
	for i, a := range f.Ajustes {
		v := a.De
		if i < len(valores) {
			v = min(9_999_999, max(0, valores[i]))
		}
		out[i], iguales = strconv.Itoa(v), iguales && v == a.De
	}
	if iguales {
		return id
	}
	return id + ":" + strings.Join(out, ",")
}

// suma es una de `catalogo.ts`: lo que lleva de la caja y lo que lleva de su lado menor.
func suma(cuenta string, valor func(byte) float64) (caja, menor float64) {
	for primero := true; cuenta != ""; primero = false {
		fin := len(cuenta)
		if i := strings.IndexAny(cuenta[1:], "+-"); i >= 0 {
			fin = i + 1
		}
		termino := cuenta[:fin]
		cuenta = cuenta[fin:]
		numero := strings.TrimRightFunc(termino, unicode.IsLetter)
		letras := termino[len(numero):]
		v, err := strconv.ParseFloat(numero, 64)
		if err != nil { // «a» o «-A»: una vez
			v = 1
			if numero == "-" {
				v = -1
			}
		}
		for _, letra := range []byte(letras) {
			v *= valor(letra)
		}
		// Un número suelto detrás de otro es del lado menor; con letras, lo dicen ellas.
		if letras == "" && !primero || strings.ToLower(letras) != letras {
			menor += v
		} else {
			caja += v
		}
	}
	return caja, menor
}

// medidasDe es lo que mide la caja por dentro del margen, y lo que vale en ella cada letra de una suma.
type medidasDe struct {
	an, al, menor float64
	valor         func(byte) float64
}

func (f formaDeCatalogo) medidas(w, h float64) (m medidasDe) {
	m.an, m.al = max(1, w-2*margenForma), max(1, h-2*margenForma)
	m.menor = min(m.an, m.al)
	m.valor = func(letra byte) float64 {
		switch letra {
		case 'X':
			return m.an / m.menor
		case 'Y':
			return m.al / m.menor
		}
		i := numeroDe(letra)
		a, b := suma(f.Ajustes[i].Max, m.valor)
		return max(0, min(float64(f.vale(i))/1e5, a+b))
	}
	return m
}

func (m medidasDe) en(cuenta string, largo float64, valor func(byte) float64) float64 {
	a, b := suma(cuenta, valor)
	return margenForma + float64(a*largo) + float64(b*m.menor)
}

func numeroDe(letra byte) int { return int(unicode.ToLower(rune(letra)) - 'a') }

// Tirador es uno amarillo: el ajuste que mueve, dónde está en su caja y si va a lo ancho o a lo alto.
type Tirador struct {
	N      int
	X, Y   float64
	EnAlto bool
}

func conLetra(cuenta string, n int) bool {
	return strings.ContainsRune(strings.ToLower(cuenta), 'a'+rune(n)) //nolint:gosec // n es el de un ajuste: menos de diez
}

func (t tiradorDe) enAlto() bool { return conLetra(t.Y, t.N) }

// TiradoresDe es `tiradoresDe`: los de una forma en una caja de w×h px; vacío si no tiene.
func TiradoresDe(forma string, w, h float64) []Tirador {
	f, ok := ajustable(forma)
	if !ok {
		return nil
	}
	m, out := f.medidas(w, h), make([]Tirador, len(f.Tiradores))
	for i, t := range f.Tiradores {
		out[i] = Tirador{N: t.N, X: a2(m.en(t.X, m.an, m.valor)), Y: a2(m.en(t.Y, m.al, m.valor)), EnAlto: t.enAlto()}
	}
	return out
}

// MoverTirador es `moverTirador`: la forma con el ajuste n puesto para que su tirador quede en p, que es su
// X o, si va a lo alto, su Y.
func MoverTirador(forma string, n int, w, h, p float64) string {
	f, ok := ajustable(forma)
	i := slices.IndexFunc(f.Tiradores, func(t tiradorDe) bool { return t.N == n })
	if !ok || i < 0 {
		return forma
	}
	t, m := f.Tiradores[i], f.medidas(w, h)
	cuenta, largo := t.X, m.an
	if t.enAlto() {
		cuenta, largo = t.Y, m.al
	}
	// Es una recta: con lo que da en 0 y en 1 se sabe lo que da en p.
	con := func(v float64) float64 {
		return m.en(cuenta, largo, func(letra byte) float64 {
			if numeroDe(letra) == n {
				return v
			}
			return m.valor(letra)
		})
	}
	a, b := suma(f.Ajustes[n].Max, m.valor)
	v := max(0, min((p-con(0))/(con(1)-con(0)), a+b))
	valores := AjustesDe(forma)
	valores[n] = int(redondo(v * 1e5))
	return ConAjustes(SinAjustes(forma), valores)
}
