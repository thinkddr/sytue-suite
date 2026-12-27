// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package expresion son las expresiones regulares de paquete que se compilan al usarlas.
//
// Un `var re = regexp.MustCompile(…)` a nivel de paquete se compila al arrancar CUALQUIER
// programa que importe el paquete, lo use o no. Las apps de escritorio y de móvil enlazan
// casi todo el núcleo —Notepads lleva dentro el lector de Excel, porque sabe insertar una
// hoja—, así que cada una compilaba unas 600 expresiones antes de abrir la ventana: unos
// 8 MB de memoria que se quedaban en el montón para siempre y más de 10 ms de arranque.
//
// Con [Perezosa] se declara igual y se usa igual:
//
//	var reNumero = expresion.Perezosa(`^\d+$`)
//	…
//	if reNumero.MatchString(s) {
//
// Una mal escrita entra en pánico la primera vez que se usa, no al arrancar. Para que eso
// no llegue a nadie, una prueba de cada módulo lee su código y compila el patrón de cada
// una ([git.sytue.eu/sytue/one/apps/nucleo/expresion/expresiontest]); por eso el patrón es
// una constante o una suma de constantes.
package expresion

import (
	"regexp"
	"sync"
)

// Regexp es una expresión de paquete. Se crea con [Perezosa] y se puede usar desde varias
// gorrutinas a la vez, como `regexp.Regexp`.
type Regexp struct {
	patron string
	una    sync.Once
	re     *regexp.Regexp
}

// Perezosa declara una expresión que se compila la primera vez que se usa.
func Perezosa(patron string) *Regexp { return &Regexp{patron: patron} }

// Perezosas declara varias, para una lista de patrones que se prueban en orden.
func Perezosas(patrones ...string) []*Regexp {
	out := make([]*Regexp, len(patrones))
	for i, p := range patrones {
		out[i] = Perezosa(p)
	}
	return out
}

// Regexp es la expresión compilada, para lo que pide una de la biblioteca estándar.
func (r *Regexp) Regexp() *regexp.Regexp {
	r.una.Do(func() { r.re = regexp.MustCompile(r.patron) })
	return r.re
}

// String es el patrón, sin compilarlo.
func (r *Regexp) String() string { return r.patron }

// Los métodos de `regexp.Regexp` que usa la suite, con sus mismos nombres.

func (r *Regexp) Match(b []byte) bool                  { return r.Regexp().Match(b) }
func (r *Regexp) MatchString(s string) bool            { return r.Regexp().MatchString(s) }
func (r *Regexp) Find(b []byte) []byte                 { return r.Regexp().Find(b) }
func (r *Regexp) FindString(s string) string           { return r.Regexp().FindString(s) }
func (r *Regexp) FindStringIndex(s string) []int       { return r.Regexp().FindStringIndex(s) }
func (r *Regexp) FindSubmatch(b []byte) [][]byte       { return r.Regexp().FindSubmatch(b) }
func (r *Regexp) FindStringSubmatch(s string) []string { return r.Regexp().FindStringSubmatch(s) }
func (r *Regexp) FindStringSubmatchIndex(s string) []int {
	return r.Regexp().FindStringSubmatchIndex(s)
}
func (r *Regexp) FindAll(b []byte, n int) [][]byte     { return r.Regexp().FindAll(b, n) }
func (r *Regexp) FindAllIndex(b []byte, n int) [][]int { return r.Regexp().FindAllIndex(b, n) }

func (r *Regexp) FindAllString(s string, n int) []string { return r.Regexp().FindAllString(s, n) }

func (r *Regexp) FindAllSubmatch(b []byte, n int) [][][]byte { return r.Regexp().FindAllSubmatch(b, n) }

func (r *Regexp) FindAllStringIndex(s string, n int) [][]int {
	return r.Regexp().FindAllStringIndex(s, n)
}

func (r *Regexp) FindAllStringSubmatch(s string, n int) [][]string {
	return r.Regexp().FindAllStringSubmatch(s, n)
}

func (r *Regexp) FindAllStringSubmatchIndex(s string, n int) [][]int {
	return r.Regexp().FindAllStringSubmatchIndex(s, n)
}
func (r *Regexp) ReplaceAll(b, por []byte) []byte       { return r.Regexp().ReplaceAll(b, por) }
func (r *Regexp) ReplaceAllString(s, por string) string { return r.Regexp().ReplaceAllString(s, por) }

func (r *Regexp) ReplaceAllLiteralString(s, por string) string {
	return r.Regexp().ReplaceAllLiteralString(s, por)
}

func (r *Regexp) ReplaceAllFunc(b []byte, f func([]byte) []byte) []byte {
	return r.Regexp().ReplaceAllFunc(b, f)
}

func (r *Regexp) ReplaceAllStringFunc(s string, f func(string) string) string {
	return r.Regexp().ReplaceAllStringFunc(s, f)
}
func (r *Regexp) Split(s string, n int) []string { return r.Regexp().Split(s, n) }
