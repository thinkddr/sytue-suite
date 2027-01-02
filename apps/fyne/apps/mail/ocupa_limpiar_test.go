// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"net/http"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// errFusion es el 503 del servicio mientras se fusiona el almacenamiento privado.
var errFusion = fmt.Errorf("valla: %w", &api.Error{
	Status: http.StatusServiceUnavailable, Body: `{"error":{"code":"private_storage_admission_closed"}}`,
})

// Si «Limpiar» o «Qué ocupa más» se llevan lo que se está leyendo, se abre la siguiente (o
// lo elegido en Ajustes), como al archivar: antes se quedaba en el lector lo que ya no estaba.
//
// VISTO EN ROJO (2026-12-29): sigue abierta "h2", que ya está en la papelera.
func TestLoQueSeVaDelLectorAvanza(t *testing.T) {
	for nombre, quitar := range map[string]func(*Buzon, fyne.Window){
		"limpiar": func(b *Buzon, w fyne.Window) {
			b.limpiarRemitente(Direccion{Correo: "m2@example.org"})
			casilla := recorrido.Buscar(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
				_, es := o.(*ui.Eleccion)
				return es
			})[0].(*ui.Eleccion)
			casilla.Tapped(nil) // «Conservar el más reciente» fuera: solo hay uno
			ofrece(w, b.P.T.T("action.trash", nil)).AlPulsar()
		},
		"ocupa": func(b *Buzon, w fyne.Window) {
			b.verLoQueOcupa()
			ofrece(w, b.P.T.T("action.trash", nil)+": Encuesta").AlPulsar()
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			s := servicioConTodas()
			m := sobre("m2", "h2", "in", "Encuesta", true, 0)
			m.From, m.Size = "m2@example.org", 900
			s.buscados = []api.MailMessage{m}
			b, w, _ := ventanaConTodas(t, s)
			b.Abrir(hiloDe(t, b, "h2"))
			quitar(b, w)
			if b.hiloID == "h2" {
				t.Errorf("sigue abierta %q, que ya está en la papelera; se ha pedido %v", b.hiloID, s.llamadas)
			}
			if b.hiloID != "h4" {
				t.Errorf("no se abre la siguiente, sino %q", b.hiloID)
			}
		})
	}
}

// Con «Deshacer» el mensaje vuelve también a la lista de «Qué ocupa más», y una fusión en
// curso no se cuenta como un fallo.
//
// VISTO EN ROJO (2026-12-29): deshecho, la fila no vuelve.
func TestLoTiradoVuelveALaLista(t *testing.T) {
	s := servicioConTodas()
	m := sobre("g1", "hg1", "in", "Planos", true, 0)
	m.Size = 900
	s.buscados = []api.MailMessage{m}
	b, w, _ := ventanaConTodas(t, s)
	b.verLoQueOcupa()
	tr := b.P.T
	rotulo := tr.T("action.trash", nil) + ": Planos"
	ofrece(w, rotulo).AlPulsar()
	if ofrece(w, rotulo) != nil {
		t.Fatal("tirado, la fila sigue")
	}
	deshacer(t, b, tr.T("triage.moved", map[string]any{"folder": "Papelera"}))
	if ofrece(w, rotulo) == nil {
		t.Fatal("deshecho, la fila no vuelve")
	}
	s.errMover = errFusion
	ofrece(w, rotulo).AlPulsar()
	if ofrece(w, rotulo) == nil {
		t.Error("sin poder moverlo, la fila no vuelve")
	}
	avisoDe(t, b, tr.T("vault.releaseMerging", nil))
}

// Mientras cuenta, «Limpiar» no deja elegir nada, y elegido, se cierra sin esperar al
// servidor.
//
// VISTO EN ROJO (2026-12-29): la casilla se puede tocar mientras cuenta; sigue abierto
// mientras se mueve.
func TestLimpiarNoEspera(t *testing.T) {
	s := servicioConTodas()
	quien := "m1@example.org"
	for i := range 2 {
		m := sobre("v"+strconvInt(i), "hv"+strconvInt(i), "in", "Boletín", true, 0)
		m.From = quien
		s.buscados = append(s.buscados, m)
	}
	b, w, _ := ventanaConTodas(t, s)
	contestar := enCola(b)
	b.limpiarRemitente(Direccion{Correo: quien})
	tr := b.P.T
	casilla := recorrido.Buscar(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
		_, es := o.(*ui.Eleccion)
		return es
	})[0].(*ui.Eleccion)
	archivar := ofrece(w, tr.T("action.archive", nil))
	if !casilla.Disabled() || !archivar.Inerte {
		t.Error("la casilla se puede tocar mientras cuenta")
	}
	if archivar.Variante != ui.Primario {
		t.Error("«Archivar» no es la acción principal")
	}
	contestar()
	if casilla.Disabled() || archivar.Inerte {
		t.Fatal("contado, no deja archivar")
	}
	archivar.AlPulsar()
	if hayDialogo(w.Canvas(), tr.T("cleanup.title", map[string]any{"sender": quien})) {
		t.Error("sigue abierto mientras se mueve")
	}
	contestar()
	avisoDe(t, b, tr.T("triage.moved", map[string]any{"folder": "Archivo"}))
}
