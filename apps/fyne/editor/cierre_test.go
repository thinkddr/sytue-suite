// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"errors"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
)

type conDeuda struct {
	id    string
	debe  uint64
	fallo error
	hecho int
}

func (d *conDeuda) ID() string   { return d.id }
func (d *conDeuda) Debe() uint64 { return d.debe }
func (d *conDeuda) Volcar() error {
	d.hecho++
	if d.fallo == nil {
		d.debe = 0
	}
	return d.fallo
}

func TestLosTextosDelCierreCuadran(t *testing.T) {
	for _, f := range textosCierre.Faltan() {
		t.Error(f)
	}
}

// La ventana espera a todos los documentos con algo sin guardar, no solo al que está delante, y uno
// que falla no se da por perdido hasta que se cierra dos veces seguidas sin cambiar nada.
func TestElCierreEsperaATodos(t *testing.T) {
	avisos, cerradas := []string(nil), 0
	c := Cierre{Lanzar: func(f func()) { f() }, Avisar: func(titulo, _ string) { avisos = append(avisos, titulo) }, Idioma: "de"}
	cerrar := func() bool {
		ya := c.Antes(func() { cerradas++ })
		fyne.DoAndWait(func() {})
		return ya
	}
	uno, dos := &conDeuda{id: "a", debe: 3, fallo: errors.New("sin red")}, &conDeuda{id: "b", debe: 1}
	c.Vigilar(uno)
	c.Vigilar(dos)
	if cerrar() || uno.hecho != 1 || dos.hecho != 1 || cerradas != 0 || !slices.Equal(avisos, []string{"Speichern nicht möglich"}) {
		t.Fatalf("uno %+v, dos %+v, cerradas %d, avisos %v", uno, dos, cerradas, avisos)
	}
	uno.debe = 4 // un cambio nuevo: se vuelve a intentar
	if cerrar() || uno.hecho != 2 || len(avisos) != 2 {
		t.Errorf("con un cambio nuevo cierra sin intentarlo: %+v", uno)
	}
	if !cerrar() {
		t.Error("la segunda vez sin cambios no cierra")
	}
	uno.fallo, uno.debe = nil, 5
	if cerrar() || cerradas != 1 || !cerrar() {
		t.Errorf("cerradas %d", cerradas)
	}
}

// Volver a abrir un documento con algo sin guardar lo guarda antes de leerlo.
func TestAbrirDeNuevoGuardaAntes(t *testing.T) {
	c := Cierre{}
	antes, otro, nuevo := &conDeuda{id: "a", debe: 1}, &conDeuda{id: "b", debe: 1}, &conDeuda{id: "a"}
	for _, d := range []*conDeuda{antes, otro, nuevo} {
		c.Vigilar(d)
	}
	c.Anterior(nuevo)()
	if antes.hecho != 1 || otro.hecho != 0 || nuevo.hecho != 0 {
		t.Errorf("antes %d, otro %d, nuevo %d", antes.hecho, otro.hecho, nuevo.hecho)
	}
}

// El título que no se ha podido mandar sigue pendiente.
func TestElTituloQueFallaSigueDebiendose(t *testing.T) {
	var mandados []string
	fallo := errors.New("sin red")
	r := Renombrado{Mandar: func(s string) error { mandados = append(mandados, s); return fallo }}
	r.Cambio("Uno")
	r.Cambio("Dos")
	if r.Volcar() == nil || r.Debe() == 0 {
		t.Error("lo da por mandado")
	}
	fallo = nil
	if r.Volcar() != nil || r.Debe() != 0 || r.Volcar() != nil || !slices.Equal(mandados, []string{"Dos", "Dos"}) {
		t.Errorf("mandados: %v", mandados)
	}
}
