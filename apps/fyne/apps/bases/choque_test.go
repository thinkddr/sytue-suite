// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// escribeOtra es otra persona escribiendo en un registro, sin que la pantalla se entere.
func (f *falso) escribeOtra(id, campo string, valor any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, _ := f.registro(id)
	r["data"].(m)[campo] = valor
}

func (f *falso) dato(id, campo string) any {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, _ := f.registro(id)
	return r["data"].(m)[campo]
}

const (
	preguntaDeUna  = "Otra persona había cambiado esta celda"
	quedarseLaMia  = "Quedarme con la mía"
	quedarseLaOtra = "Quedarme con la otra"
)

// La misma celda no se pisa: se ven las dos versiones, aunque lo de la otra persona llegue
// mientras se escribe, y lo mío se escribe si lo elijo. Otra celda del registro no estorba.
func TestLaMismaCeldaNoSePisa(t *testing.T) {
	f := nuevoFalso(2)
	p, w := abrir(t, f)
	g := p.abierta.rejilla
	w.Canvas().Focus(g)
	g.TypedRune('M')
	g.editor.PonerTexto("Mío")
	f.escribeOtra("r001", "nom", "De otra")
	f.escribeOtra("r001", "eda", 77.0)
	p.aplicarCambio(p.abierta, api.BasesChange{Action: "record.update", TableID: "t1", RecordID: "r001"})
	if g.Registros[0].Data["nom"] != "De otra" || !g.editando || g.editor.Texto() != "Mío" {
		t.Fatalf("lo que llega se lleva el editor: %v", g.Registros[0].Data)
	}
	g.editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	capturar(t, w, "choque")
	got := textos(w)
	for _, quiero := range []string{preguntaDeUna, "De otra · Nombre", "La otra versión", "Tu versión", "Mío"} {
		if !strings.Contains(got, quiero) {
			t.Fatalf("la pregunta no dice %q:\n%s", quiero, got)
		}
	}
	if v := f.dato("r001", "nom"); v != "De otra" {
		t.Fatalf("se ha pisado lo de la otra persona: %v", v)
	}

	// Vuelve a cambiar antes de contestar: se vuelve a preguntar con lo de ahora.
	f.escribeOtra("r001", "nom", "De otra más")
	pulsar(t, w, quedarseLaMia)
	if got := textos(w); f.dato("r001", "nom") != "De otra más" || !strings.Contains(got, preguntaDeUna) || !strings.Contains(got, "De otra más · Nombre") {
		t.Fatalf("no se vuelve a preguntar:\n%s", got)
	}
	pulsar(t, w, quedarseLaMia)
	if f.dato("r001", "nom") != "Mío" || g.Registros[0].Data["nom"] != "Mío" || strings.Contains(textos(w), preguntaDeUna) {
		t.Fatalf("lo elegido no se escribe: %v", f.dato("r001", "nom"))
	}
	// Deshacer devuelve lo de la otra persona, no lo que yo veía.
	p.moverHistoria(false)
	if f.dato("r001", "nom") != "De otra más" || f.dato("r001", "eda") != 77.0 {
		t.Errorf("deshacer deja %v y %v", f.dato("r001", "nom"), f.dato("r001", "eda"))
	}
}

// Quedarse con la otra no escribe nada, y deshacer trae la mía: no se pierde ni cerrando.
func TestQuedarseConLaOtraVersion(t *testing.T) {
	f := nuevoFalso(1)
	p, w := abrir(t, f)
	g := p.abierta.rejilla
	w.Canvas().Focus(g)
	f.escribeOtra("r001", "nom", nil)
	escribir(t, g, "Mío")
	if got := textos(w); !strings.Contains(got, "(vacía)") {
		t.Fatalf("no se dice que la otra está vacía:\n%s", got)
	}
	antes := len(f.peticiones("PUT"))
	pulsar(t, w, quedarseLaOtra)
	if len(f.peticiones("PUT")) != antes || g.Registros[0].Data["nom"] != nil || strings.Contains(textos(w), preguntaDeUna) {
		t.Fatalf("quedarse con la otra escribe o no se ve: %v", g.Registros[0].Data["nom"])
	}
	p.moverHistoria(false)
	if v := f.dato("r001", "nom"); v != "Mío" {
		t.Errorf("deshacer no trae la mía: %v", v)
	}
}

// Deshacer no pregunta: si la celda cambia entre leerla y escribirla, se deja como está.
func TestDeshacerNoPisaLoQueCambiaEntreLeerYEscribir(t *testing.T) {
	f := nuevoFalso(1)
	p, w := abrir(t, f)
	w.Canvas().Focus(p.abierta.rejilla)
	escribir(t, p.abierta.rejilla, "Ana")
	f.trasLeer = func(reg m) { reg["data"].(m)["nom"] = "De otra" }
	p.moverHistoria(false)
	if got := textos(w); f.dato("r001", "nom") != "De otra" || strings.Contains(got, preguntaDeUna) ||
		!strings.Contains(got, "Celdas que han cambiado después y se quedan como están: 1.") {
		t.Errorf("queda %v:\n%s", f.dato("r001", "nom"), got)
	}
}

// La misma celda dos veces seguidas, con la respuesta de la primera aún por llegar a lo que
// se miraba, no choca con nadie.
func TestNoSeChocaConUnoMismo(t *testing.T) {
	f := nuevoFalso(1)
	p, w := abrir(t, f)
	r := p.abierta.rejilla.Registros[0]
	p.cambiar(r, map[string]any{"nom": "Uno"}, nil)
	p.cambiar(r, map[string]any{"nom": "Dos"}, nil)
	if strings.Contains(textos(w), preguntaDeUna) || f.dato("r001", "nom") != "Dos" {
		t.Fatalf("se pregunta por lo que he escrito yo: %v", f.dato("r001", "nom"))
	}
}

// Un pegado que choca pregunta una vez por todas las celdas; dos guardados que chocan a la
// vez, una detrás de otra, y ninguna contesta por la otra.
func TestVariosChoques(t *testing.T) {
	f := nuevoFalso(3)
	p, w := abrir(t, f)
	f.escribeOtra("r001", "nom", "De otra 1")
	f.escribeOtra("r002", "nom", "De otra 2")
	p.pegar(celda{0, 0}, "Ana\nBea\nCarla")
	capturar(t, w, "choque-varias")
	if got := textos(w); !strings.Contains(got, "Celdas que otra persona había cambiado: 2") || f.dato("r003", "nom") != "Carla" {
		t.Fatalf("no se pregunta por las dos, o no se escribe la que no choca:\n%s", got)
	}
	pulsar(t, w, quedarseLaMia)
	if f.dato("r001", "nom") != "Ana" || f.dato("r002", "nom") != "Bea" {
		t.Fatalf("quedan %v y %v", f.dato("r001", "nom"), f.dato("r002", "nom"))
	}

	rs := p.abierta.rejilla.Registros
	f.escribeOtra("r001", "nom", "Otra 1")
	f.escribeOtra("r002", "nom", "Otra 2")
	p.cambiar(rs[0], map[string]any{"nom": "Mía 1"}, nil)
	p.cambiar(rs[1], map[string]any{"nom": "Mía 2"}, nil)
	if got := textos(w); !strings.Contains(got, "Mía 1") || strings.Contains(got, "Mía 2") {
		t.Fatalf("la primera pregunta no espera su respuesta:\n%s", got)
	}
	pulsar(t, w, quedarseLaMia)
	pulsar(t, w, quedarseLaOtra)
	if f.dato("r001", "nom") != "Mía 1" || f.dato("r002", "nom") != "Otra 2" || len(p.preguntas) != 0 {
		t.Errorf("quedan %v y %v", f.dato("r001", "nom"), f.dato("r002", "nom"))
	}
}

// Si se sale de la base antes de que conteste el servicio, se pregunta igual: lo escrito no
// está en ningún otro sitio.
func TestElChoqueSePreguntaAunqueSeSalgaDeLaBase(t *testing.T) {
	f := nuevoFalso(1)
	p, w := abrir(t, f)
	f.escribeOtra("r001", "nom", "De otra")
	var luego func()
	p.fondo = func(f func()) { luego = f }
	p.cambiar(p.abierta.rejilla.Registros[0], map[string]any{"nom": "Mío"}, nil)
	p.fondo = func(f func()) { f() }
	p.volverALista()
	luego()
	pulsar(t, w, quedarseLaMia)
	if v := f.dato("r001", "nom"); v != "Mío" {
		t.Errorf("queda %v", v)
	}
}

// La ficha de un registro enlazado que se guarda a medias sigue comparando con lo que
// enseña: lo que otra persona cambió en otro campo no es un cambio de esta.
func TestLaFichaAMediasNoDaPorVistoLoAjeno(t *testing.T) {
	f := nuevoFalso(2)
	f.registros["t1"][0]["links"] = m{"emp": []string{"e1"}}
	empresas := f.tabla("t2")
	empresas["fields"] = append(empresas["fields"].([]m), campoDe("cif", "t2", "CIF", "text", nil), campoDe("web", "t2", "Web", "text", nil))
	p, w := abrir(t, f)
	pulsar(t, w, "Abrir la fila 1")
	pulsar(t, w, "Acme")
	campoDeDialogo(t, w, "CIF").PonerTexto("B1")
	campoDeDialogo(t, w, "Razón social").PonerTexto("Acme SL")
	f.escribeOtra("e1", "web", "acme.example")
	f.fallan = map[string][]int{"PUT /records/e1/cells/raz": {422}}
	pulsar(t, w, "Guardar")
	if p.ficha == nil || p.ficha.r.ID != "e1" || p.ficha.fallo == "" || f.dato("e1", "cif") != "B1" {
		t.Fatalf("el guardado a medias no se queda en la ficha:\n%s", textos(w))
	}
	pulsar(t, w, "Guardar")
	if f.dato("e1", "raz") != "Acme SL" || f.dato("e1", "web") != "acme.example" || strings.Contains(textos(w), preguntaDeUna) {
		t.Errorf("queda %v y %v:\n%s", f.dato("e1", "raz"), f.dato("e1", "web"), textos(w))
	}
}
