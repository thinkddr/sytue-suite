// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// servidorAvisos hace de GNOME Shell o de dunst: apunta lo que le piden y devuelve el
// número del aviso.
//
// Con cerrojo: la conexión del servidor lo llama desde su rutina, y el viaje por el bus
// no es una sincronización que el detector de carreras vea.
type servidorAvisos struct {
	mu       sync.Mutex
	acciones []string
	hints    map[string]dbus.Variant
	// capacidades es lo que dice saber hacer; sin nada, solo enseñar texto.
	capacidades []string
	// sustituye y cerrado son lo último que se le pidió sustituir y cerrar.
	sustituye, cerrado uint32
}

func (s *servidorAvisos) CloseNotification(n uint32) *dbus.Error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cerrado = n
	return nil
}

func (s *servidorAvisos) GetCapabilities() ([]string, *dbus.Error) { return s.capacidades, nil }

func (s *servidorAvisos) Notify(_ string, sustituye uint32, _, _, _ string, acciones []string,
	hints map[string]dbus.Variant, _ int32,
) (uint32, *dbus.Error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.acciones, s.hints, s.sustituye = acciones, hints, sustituye
	return 7, nil
}

func (s *servidorAvisos) pedido() ([]string, map[string]dbus.Variant) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.acciones, s.hints
}

// TestPulsarElAvisoLlevaADondeDice es el guardián del clic en Linux: el aviso pide la
// acción «default» —sin ella el servidor no avisa del clic— y, cuando llega
// `ActionInvoked` con su número, se hace lo que el aviso dice; un aviso cerrado sin
// pulsar no hace nada. VISTO EN ROJO sin «default» en la lista y sin la rutina que
// escucha.
func TestPulsarElAvisoLlevaADondeDice(t *testing.T) {
	servidor := busPropio(t)
	falso := &servidorAvisos{}
	if err := servidor.Export(falso, avisosRuta, avisosNombre); err != nil {
		t.Fatal(err)
	}
	if _, err := servidor.RequestName(avisosNombre, 0); err != nil {
		t.Fatal(err)
	}
	app, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	pulsado := make(chan struct{}, 2)
	aviso := Aviso{
		ID: "eu.sytue.mail", Nombre: "Sytue Mail", Titulo: "Correo nuevo", Cuerpo: "De Ada",
		AlPulsar: func() { pulsado <- struct{}{} },
	}
	if err := avisarEn(app, aviso); err != nil {
		t.Fatal(err)
	}
	acciones, hints := falso.pedido()
	if !slices.Contains(acciones, "default") {
		t.Fatalf("el aviso pide las acciones %q: sin «default» pulsarlo no hace nada", acciones)
	}
	if e, _ := hints["desktop-entry"].Value().(string); e != "eu.sytue.mail" {
		t.Errorf("desktop-entry = %q; el servidor saca de ahí el icono", e)
	}

	// Cerrado sin pulsar (motivo 2: lo descartó la persona): nada.
	if err := servidor.Emit(avisosRuta, avisosNombre+".NotificationClosed", uint32(7), uint32(2)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-pulsado:
		t.Fatal("un aviso descartado ha abierto su destino")
	case <-time.After(200 * time.Millisecond):
	}

	// Otro, y esta vez se pulsa.
	if err := avisarEn(app, aviso); err != nil {
		t.Fatal(err)
	}
	if err := servidor.Emit(avisosRuta, avisosNombre+".ActionInvoked", uint32(7), "default"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-pulsado:
	case <-time.After(2 * time.Second):
		t.Fatal("pulsar el aviso no ha llevado a ninguna parte")
	}
}

// TestContestarEnElAvisoDePlasma: con `inline-reply`, el mensaje se contesta en el aviso y
// lo escrito llega tal cual; el otro botón llega con su nombre. Otro programa del bus que
// mande la misma señal con el número acertado no contesta por nadie. Lo que
// se decide sin bus está en avisos_freedesktop_test.go.
func TestContestarEnElAvisoDePlasma(t *testing.T) {
	servidor := busPropio(t)
	falso := &servidorAvisos{capacidades: []string{"body", "actions", "inline-reply"}}
	if err := servidor.Export(falso, avisosRuta, avisosNombre); err != nil {
		t.Fatal(err)
	}
	if _, err := servidor.RequestName(avisosNombre, 0); err != nil {
		t.Fatal(err)
	}
	app, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if botones, texto := capacidades(app); !botones || !texto {
		t.Fatalf("capacidades: botones %v, texto %v", botones, texto)
	}

	hecho := make(chan [2]string, 4)
	aviso := Aviso{
		ID: "eu.sytue.rooms", Nombre: "Sytue Rooms", Esquema: "sytue-rooms", Titulo: "Ada", Cuerpo: "¿Vienes?",
		Acciones: []Accion{{ID: "responder", Titulo: "Responder", Texto: true, Sugerencia: "Escribe"}, {ID: "leida", Titulo: "Leída"}},
		AlActuar: func(id, texto string) { hecho <- [2]string{id, texto} },
		AlPulsar: func() { hecho <- [2]string{"clic"} },
	}
	if err := avisarPor(app, aviso); err != nil {
		t.Fatal(err)
	}
	acciones, pistas := falso.pedido()
	if want := []string{"default", "Sytue Rooms", "inline-reply", "Responder", "leida", "Leída"}; !slices.Equal(acciones, want) {
		t.Fatalf("se piden %q", acciones)
	}
	if p, _ := pistas["x-kde-reply-placeholder-text"].Value().(string); p != "Escribe" {
		t.Errorf("la pista del campo es %q", p)
	}

	// Un tercero con el número acertado, y la ficha que Plasma manda antes del clic.
	otro, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer otro.Close()
	_ = otro.Emit(avisosRuta, avisosNombre+".NotificationReplied", uint32(7), "no lo he escrito yo")
	_ = servidor.Emit(avisosRuta, avisosNombre+".ActivationToken", uint32(7), "ficha")
	if got, ok := espera(hecho); ok {
		t.Fatalf("se ha hecho %q", got)
	}
	_ = servidor.Emit(avisosRuta, avisosNombre+".NotificationReplied", uint32(7), "Voy 🚲")
	if got, _ := espera(hecho); got != [2]string{"responder", "Voy 🚲"} {
		t.Fatalf("la respuesta ha llegado como %q", got)
	}

	if err := avisarPor(app, aviso); err != nil {
		t.Fatal(err)
	}
	_ = servidor.Emit(avisosRuta, avisosNombre+".ActionInvoked", uint32(7), "leida")
	if got, _ := espera(hecho); got != [2]string{"leida", ""} {
		t.Fatalf("el botón ha hecho %q", got)
	}
}

// Un aviso con clave se sustituye al ponerlo otra vez y se cierra al retirarlo; retirar uno
// que no está no pide nada.
func TestUnAvisoConClaveSeSustituyeYSeRetira(t *testing.T) {
	servidor := busPropio(t)
	falso := &servidorAvisos{}
	if err := servidor.Export(falso, avisosRuta, avisosNombre); err != nil {
		t.Fatal(err)
	}
	if _, err := servidor.RequestName(avisosNombre, 0); err != nil {
		t.Fatal(err)
	}
	app, err := dbus.Connect(os.Getenv("DBUS_SESSION_BUS_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	a := Aviso{ID: "eu.sytue.pruebas", Nombre: "Sytue", Titulo: "Comité", Clave: "ab12"}
	for _, quiero := range []uint32{0, 7} {
		if err := avisarEn(app, a); err != nil {
			t.Fatal(err)
		}
		falso.mu.Lock()
		if falso.sustituye != quiero {
			t.Errorf("sustituye al %d, no al %d", falso.sustituye, quiero)
		}
		falso.mu.Unlock()
	}
	if err := retirarPor(app, a.ID, []string{"cd34", "ab12"}); err != nil {
		t.Fatal(err)
	}
	falso.mu.Lock()
	defer falso.mu.Unlock()
	if falso.cerrado != 7 {
		t.Errorf("se cierra el %d", falso.cerrado)
	}
}
