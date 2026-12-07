// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notify

import (
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
)

func recibido(ch <-chan Evento) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// Un aviso le llega a la PERSONA en la sesión de cualquiera de sus organizaciones
// (ADR 0053); un evento de estado, solo en la organización en la que ocurrió. Y a
// nadie más: ni a otra persona de la misma organización ni a otra de otra.
func TestDispatchPorPersona(t *testing.T) {
	h := NewHub(4)
	beaGlobex, c1 := h.Subscribe("globex", []string{"bea", "mail:bea@corp.test"}, "bea", "mail:bea@corp.test", "mail:bea@gmail.test")
	defer c1()
	anaAcme, c2 := h.Subscribe("acme", []string{"ana"}, "ana")
	defer c2()
	carlaGlobex, c3 := h.Subscribe("globex", []string{"carla"}, "carla")
	defer c3()

	h.Dispatch("acme", "bea", Evento{Nombre: "notification"})
	if !recibido(beaGlobex) {
		t.Error("el aviso de acme no le llega a bea en su sesión de globex")
	}
	if recibido(anaAcme) || recibido(carlaGlobex) {
		t.Error("un aviso de bea le llega a otra persona")
	}

	h.Dispatch("acme", "mail:bea@corp.test", Evento{Nombre: "notification"})
	if !recibido(beaGlobex) {
		t.Error("el aviso a su buzón de organización no le llega")
	}
	// El correo de entrar no es personal (ADR 0053): su aviso no cruza de organización.
	h.Dispatch("acme", "mail:bea@gmail.test", Evento{Nombre: "notification"})
	if recibido(beaGlobex) {
		t.Error("un aviso de acme a su correo de entrar cruza a globex")
	}
	h.Dispatch("globex", "mail:bea@gmail.test", Evento{Nombre: "notification"})
	if !recibido(beaGlobex) {
		t.Error("el aviso a su correo de entrar en su organización no le llega")
	}

	h.Dispatch("acme", "bea", Evento{Nombre: "avatar"})
	if recibido(beaGlobex) {
		t.Error("un evento de estado de acme cruza a su sesión de globex")
	}
	h.Dispatch("globex", "bea", Evento{Nombre: "avatar"})
	if !recibido(beaGlobex) {
		t.Error("un evento de estado de su organización no le llega")
	}
}

// Darse de baja la quita de los dos índices.
func TestSubscribeBajaDeLosDosIndices(t *testing.T) {
	h := NewHub(1)
	_, cancel := h.Subscribe("globex", []string{"bea"}, "bea")
	cancel()
	if len(h.subs) != 0 || len(h.porPersona) != 0 {
		t.Fatalf("quedan suscripciones: %v %v", h.subs, h.porPersona)
	}
}

// La señal de cambios ALaPersona (hubnotify) le llega a la persona en la sesión de
// cualquiera de sus organizaciones, como un aviso: quien firma desde fuera una petición
// de CertiPDF la lista en la suya, no en la de quien pidió. Con ese destinatario,
// ningún otro evento va a nadie, ni a otra persona.
//
// VISTO EN ROJO (2026-12-05) sin la rama de DeLaPersona en Dispatch: la señal de acme
// no le llegó a bea en su sesión de globex.
func TestLaSenalALaPersonaCruzaDeOrganizacion(t *testing.T) {
	h := NewHub(4)
	beaGlobex, c1 := h.Subscribe("globex", []string{"bea"}, "bea")
	defer c1()
	anaAcme, c2 := h.Subscribe("acme", []string{"ana"}, "ana")
	defer c2()

	h.Dispatch("acme", hubnotify.ALaPersona("bea"), Evento{Nombre: hubnotify.EventoDatos})
	if !recibido(beaGlobex) {
		t.Error("la señal a la persona de acme no le llega a bea en su sesión de globex")
	}
	if recibido(anaAcme) {
		t.Error("la señal a bea le llega a otra persona")
	}
	h.Dispatch("acme", hubnotify.ALaPersona("bea"), Evento{Nombre: "avatar"})
	if recibido(beaGlobex) {
		t.Error("un evento que no es la señal cruza de organización con ALaPersona")
	}
}

// Un destinatario colectivo llega a las sesiones de la organización suscritas a él (las
// de ese grupo, ese rol, o todas) y a ninguna de otra organización; y con él, ningún
// evento que no sea la señal va a nadie.
//
// VISTO EN ROJO (2026-12-05) sin la rama de EsColectivo en Dispatch: el avatar a
// `grupo:ventas` le llegó a ana.
func TestLosColectivosSoloEnSuOrganizacionYSoloLaSenal(t *testing.T) {
	h := NewHub(4)
	ana, c1 := h.Subscribe("acme", []string{"ana"}, append([]string{"ana"}, hubnotify.Colectivos([]string{"ventas"}, nil)...)...)
	defer c1()
	luis, c2 := h.Subscribe("acme", []string{"luis"}, append([]string{"luis"}, hubnotify.Colectivos(nil, []string{"admin"})...)...)
	defer c2()
	bea, c3 := h.Subscribe("globex", []string{"bea"}, append([]string{"bea"}, hubnotify.Colectivos([]string{"ventas"}, []string{"admin"})...)...)
	defer c3()

	datos := Evento{Nombre: hubnotify.EventoDatos}
	h.Dispatch("acme", hubnotify.AlGrupo("ventas"), datos)
	if !recibido(ana) || recibido(luis) || recibido(bea) {
		t.Error("la señal al grupo ventas de acme no llega solo a ana")
	}
	h.Dispatch("acme", hubnotify.AlRol("admin"), datos)
	if recibido(ana) || !recibido(luis) || recibido(bea) {
		t.Error("la señal al rol admin de acme no llega solo a luis")
	}
	h.Dispatch("acme", hubnotify.ATodaLaOrganizacion, datos)
	if !recibido(ana) || !recibido(luis) || recibido(bea) {
		t.Error("la señal a toda acme no llega a sus dos sesiones y a nadie de globex")
	}
	h.Dispatch("acme", hubnotify.AlGrupo("ventas"), Evento{Nombre: "avatar"})
	if recibido(ana) {
		t.Error("un evento que no es la señal llega por un grupo")
	}
}
