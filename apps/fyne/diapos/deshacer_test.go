// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// tresCajas son tres formas sueltas y otra diapositiva detrás.
const tresCajas = `{"slides":[{"id":"a","boxes":[` +
	`{"id":"x","x":10,"y":10,"w":20,"h":20,"kind":"shape","html":"","shape":"rect"},` +
	`{"id":"y","x":40,"y":10,"w":30,"h":10,"kind":"shape","html":"","shape":"ellipse"},` +
	`{"id":"z","x":10,"y":60,"w":10,"h":30,"html":"<p>hola</p>"}],"notes":"nota"},{"id":"b","boxes":[]}]}`

// Un arrastre, un cambio a varias cajas y un reemplazo en todo son UN paso; rehacer los
// devuelve, y un cambio nuevo olvida lo rehecho.
func TestDeshacerYRehacerTodaLaPresentacion(t *testing.T) {
	e, ctx, _ := montar(t, tresCajas)
	inicial := e.Serializar()
	if e.PuedeDeshacer() || e.PuedeRehacer() {
		t.Fatal("recién abierta no hay nada que deshacer")
	}

	// Un arrastre de verdad, con muchos movimientos.
	e.SeleccionarSolo("x")
	m := marcoDe(t, e, "x")
	for range 10 {
		m.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 5, DY: 3}})
	}
	m.DragEnd()
	arrastrada := e.Serializar()
	if arrastrada == inicial {
		t.Fatal("el arrastre no ha movido nada")
	}
	// Un aspecto a las dos formas.
	e.Alternar("y")
	e.ponerTrazo(puntero(6.0), nil)
	conTrazo := e.Serializar()
	if strings.Count(conTrazo, `"strokeWidth":6`) != 2 {
		t.Fatalf("el grosor no ha ido a las dos: %s", conTrazo)
	}
	// Otra diapositiva: deshacer tiene que volver a enseñar la que cambia.
	e.Elegir(1)
	e.Deshacer(false)
	if e.Serializar() != arrastrada || e.activa != 0 {
		t.Errorf("un paso atrás deja\n%s\nen la %d", e.Serializar(), e.activa)
	}
	e.Deshacer(false)
	if e.Serializar() != inicial {
		t.Errorf("el arrastre no era un solo paso:\n%s", e.Serializar())
	}
	if e.PuedeDeshacer() || !e.PuedeRehacer() {
		t.Error("al principio no se deshace más, y se puede rehacer")
	}
	e.Deshacer(true)
	e.Deshacer(true)
	if e.Serializar() != conTrazo {
		t.Errorf("rehacer no lo devuelve:\n%s", e.Serializar())
	}
	e.Deshacer(false)
	e.SeleccionarSolo("z")
	e.BorrarSeleccion()
	if e.PuedeRehacer() {
		t.Error("tras un cambio nuevo ya no hay nada que rehacer")
	}
	if ctx.Guardado != editor.Sucio {
		t.Error("deshacer también es un cambio que se guarda")
	}
}

// Teclear seguido en un mismo sitio es un paso, y dejar de hacerlo abre otro.
func TestLosCambiosSeguidosDeUnGrupoSonUnPaso(t *testing.T) {
	h := historial{}
	m, _ := Leer([]byte(tresCajas))
	h.empezar(m)
	hora := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	for i, letra := range []string{"h", "ho", "hola"} {
		m.Diapos[0].Notas = letra
		h.anotar(m, "notas:a", hora.Add(time.Duration(i)*300*time.Millisecond))
	}
	if len(h.pasado) != 1 {
		t.Errorf("tres letras seguidas son %d pasos", len(h.pasado))
	}
	m.Diapos[0].Notas = "hola y adiós"
	h.anotar(m, "notas:a", hora.Add(10*time.Second))
	h.anotar(m, "notas:a", hora.Add(11*time.Second)) // sin cambio no hay paso
	if len(h.pasado) != 2 {
		t.Errorf("tras una pausa son %d pasos y tenían que ser 2", len(h.pasado))
	}
	for range maxPasos + 20 {
		m.Diapos[0].Notas += "."
		h.anotar(m, "", hora)
	}
	if len(h.pasado) != maxPasos {
		t.Errorf("el historial guarda %d pasos y el tope es %d", len(h.pasado), maxPasos)
	}
}

// Lo que otra persona ha hecho entretanto no lo quita quien deshace: el guardado lleva solo lo
// propio, que es la garantía de la nativa (no recibe lo ajeno con la presentación abierta).
func TestDeshacerNoQuitaLoDeOtraPersona(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	base := e.Serializar()
	e.SeleccionarSolo("x")
	e.Empujar(5, 0, false)
	movida := e.Serializar()
	servidor := aplicarComoElServicio(t, base, base, movida)

	var otra Modelo // en la web, alguien cambia las notas y añade una caja
	if err := json.Unmarshal([]byte(servidor), &otra); err != nil {
		t.Fatal(err)
	}
	otra.Diapos[0].Notas = "de otra persona"
	otra.Diapos[1].Cajas = append(otra.Diapos[1].Cajas, Caja{ID: "suya", W: 10, H: 10})
	servidor = comoJSON(otra)

	e.Deshacer(false)
	servidor = aplicarComoElServicio(t, servidor, movida, e.Serializar())
	var queda Modelo
	if err := json.Unmarshal([]byte(servidor), &queda); err != nil {
		t.Fatal(err)
	}
	if queda.Diapos[0].Cajas[0].X != 10 {
		t.Errorf("lo mío no se ha deshecho: x=%g", queda.Diapos[0].Cajas[0].X)
	}
	if queda.Diapos[0].Notas != "de otra persona" || len(queda.Diapos[1].Cajas) != 1 {
		t.Errorf("deshacer se ha llevado lo ajeno: %s", servidor)
	}
}

// aplicarComoElServicio guarda en `servidor` lo que va de `base` a `mio`, como parche.
func aplicarComoElServicio(t *testing.T, servidor, base, mio string) string {
	t.Helper()
	dif, err := api.Diferencias(base, mio)
	if err != nil {
		t.Fatal(err)
	}
	var cambios []model.Cambio
	if err := json.Unmarshal([]byte(comoJSON(dif)), &cambios); err != nil {
		t.Fatal(err)
	}
	queda, err := model.AplicarCambios(servidor, cambios)
	if err != nil {
		t.Fatal(err)
	}
	return queda
}

// Lo bloqueado tampoco se cambia deshaciendo, y el paso no se gasta.
func TestDeshacerRespetaLoBloqueado(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	e.SeleccionarSolo("x")
	e.Empujar(5, 0, false)
	movida := e.Serializar()
	// El dueño bloquea la caja (llega con el siguiente guardado en la base).
	e.m.Proteccion = &Proteccion{Cajas: []string{"x"}}
	e.historial.estable.Proteccion = e.m.copiar().Proteccion
	for _, p := range e.historial.pasado {
		p.Proteccion = e.m.copiar().Proteccion
	}
	e.anotarBase()
	e.Deshacer(false)
	if e.m.caja(0, "x").X != 15 {
		t.Errorf("deshacer ha movido una caja bloqueada; antes: %s", movida)
	}
	if !e.PuedeDeshacer() || e.PuedeRehacer() {
		t.Error("el paso se ha gastado")
	}
}
