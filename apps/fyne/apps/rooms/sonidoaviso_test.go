// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// salaQueSuena es una Sala que cuenta los toques, con el reloj en la mano y sin el «No
// molestar» del equipo donde corre la prueba.
func salaQueSuena(t *testing.T, s *servicioFalso) (sa *Sala, veces *int, reloj *time.Time) {
	t.Helper()
	antesNM, antesSistema := noMolestar, yaSuenaElSistema
	noMolestar = func() bool { return false }
	yaSuenaElSistema = func(bool) bool { return false }
	t.Cleanup(func() { noMolestar, yaSuenaElSistema = antesNM, antesSistema })
	sa, _ = salaDePrueba(t, s)
	sa.Almacen = almacenFalso{}
	ahora := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	sa.Ahora = func() time.Time { return ahora }
	n := 0
	sa.SonarAviso = func() { n++ }
	sa.Arrancar(context.Background())
	return sa, &n, &ahora
}

func llegaPorTrama(t *testing.T, sa *Sala, m api.RoomsMessage) {
	t.Helper()
	datos, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	sa.alLlegar(api.RoomsEvent{Type: "message", ChannelID: m.ChannelID, Payload: datos})
}

// Por la trama de verdad: suena el directo que no se mira y la mención en el canal abierto con
// la ventana detrás; una ráfaga suena una vez; y calla lo del canal que se está viendo.
func TestUnMensajeQueNoMirasSuena(t *testing.T) {
	sa, veces, ahora := salaQueSuena(t, servicioConDos())
	if sa.abierto != "c1" {
		t.Fatalf("se abrió %q", sa.abierto)
	}
	paso := func(que string, m api.RoomsMessage, quiero int) {
		t.Helper()
		*veces = 0
		llegaPorTrama(t, sa, m)
		if *veces != quiero {
			t.Errorf("%s: suena %d veces y eran %d", que, *veces, quiero)
		}
		*ahora = ahora.Add(time.Minute)
	}
	paso("un directo", api.RoomsMessage{ID: "n1", ChannelID: "d1", AuthorSub: "ana"}, 1)
	paso("lo propio", api.RoomsMessage{ID: "n2", ChannelID: "d1", AuthorSub: "yo"}, 0)
	paso("la mención que se está viendo", api.RoomsMessage{ID: "n3", ChannelID: "c1", AuthorSub: "ana", Mentions: []string{"yo"}}, 0)
	sa.EnSegundoPlano()
	paso("la mención con la ventana detrás", api.RoomsMessage{ID: "n4", ChannelID: "c1", AuthorSub: "ana", Mentions: []string{"yo"}}, 1)
	paso("@channel", api.RoomsMessage{ID: "n5", ChannelID: "c1", AuthorSub: "ana", MentionsAll: true}, 1)
	paso("un mensaje cualquiera", api.RoomsMessage{ID: "n6", ChannelID: "c1", AuthorSub: "ana", Body: "despliegue"}, 0)
	sa.prefsAviso.Keywords = []string{"despliegue"}
	paso("una palabra clave", api.RoomsMessage{ID: "n7", ChannelID: "c1", AuthorSub: "ana", Body: "¿Despliegue?"}, 1)

	*veces = 0
	for range 10 {
		llegaPorTrama(t, sa, api.RoomsMessage{ID: "r", ChannelID: "d1", AuthorSub: "ana"})
		*ahora = ahora.Add(100 * time.Millisecond)
	}
	if *veces != 1 {
		t.Errorf("una ráfaga de diez suena %d veces", *veces)
	}

	// Donde el aviso del sistema ya trae sonido, no suenan dos.
	*ahora = ahora.Add(time.Minute)
	yaSuenaElSistema = func(avisaElHub bool) bool { return avisaElHub }
	paso("un directo que avisa Windows", api.RoomsMessage{ID: "n8", ChannelID: "d1", AuthorSub: "ana"}, 0)
	paso("una palabra clave, que no avisa el Hub", api.RoomsMessage{ID: "n9", ChannelID: "c1", AuthorSub: "ana", Body: "despliegue"}, 1)
}

// El ajuste está en «Notificaciones»: nace con los directos encendidos y el resto apagado,
// encender uno suena de muestra, «Cancelar» no lo toca y «Guardar» lo deja en este
// dispositivo aunque el servicio falle. Sin con qué sonar, el bloque no está.
func TestElSonidoSeAjustaEnNotificaciones(t *testing.T) {
	s := servicioConDos()
	sa, veces, _ := salaQueSuena(t, s)
	sa.AbrirAjustesAviso()
	a := sa.ajustesAviso
	if a.Sonido != SonidoPorDefecto {
		t.Fatalf("nace con %+v", a.Sonido)
	}
	con := len(a.cuerpo.Objects)
	a.Sonido.Resto = true
	a.AlProbarSonido()
	if *veces != 1 {
		t.Errorf("la muestra suena %d veces", *veces)
	}
	if sa.sonido() != SonidoPorDefecto {
		t.Error("se guarda sin pulsar «Guardar»")
	}
	s.errAccion = &api.Error{Status: 500}
	a.pedirGuardar()
	if d := sa.sonido(); !d.Directos || !d.Resto {
		t.Errorf("guardado queda %+v", d)
	}
	// Basura o un campo suelto: lo que falta, el de por defecto.
	sa.Almacen.Poner(ClaveSonido, `{"resto":true}`)
	if d := sa.sonido(); !d.Directos || !d.Resto {
		t.Errorf("con un campo suelto queda %+v", d)
	}
	sa.Almacen.Poner(ClaveSonido, `{roto`)
	if d := sa.sonido(); d != SonidoPorDefecto {
		t.Errorf("con basura queda %+v", d)
	}

	s.errAccion = nil
	sa.SonarAviso = nil
	sa.AbrirAjustesAviso()
	if sin := len(sa.ajustesAviso.cuerpo.Objects); sin != con-1 {
		t.Errorf("sin con qué sonar hay %d bloques, y con ello %d", sin, con)
	}
}
