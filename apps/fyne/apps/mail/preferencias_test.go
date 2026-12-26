// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Deshacer el envío» y «Lectura» con el correo en la bóveda (preferencias.go): en la web
// esas filas de Ajustes se veían y no hacían nada, porque el servicio las tiene
// congeladas, y en Fyne no existían. Ahora se eligen en Ajustes, se guardan en el
// dispositivo (decidido el 2026-12-06) y se usan: el envío sale con esa ventana y
// archivar avanza en ese sentido. Es `ajustes-boveda.test.tsx` de la web.

// almacenAjustesFalso es el almacén por persona de la sesión, en memoria.
type almacenAjustesFalso map[string]string

func (a almacenAjustesFalso) Leer(clave string) string  { return a[clave] }
func (a almacenAjustesFalso) Poner(clave, valor string) { a[clave] = valor }

// VISTO EN ROJO (2026-12-06), con el paso siempre hacia abajo: «la más reciente: la de
// encima: abre "c" y la web abre "a"». Y sin la salida de «Volver a la lista»: «abre "c"
// y la web abre ""».
func TestSiguienteTrasQuitarSigueElModoElegido(t *testing.T) {
	lista := []Conversacion{{HiloID: "a"}, {HiloID: "b"}, {HiloID: "c"}}
	for _, c := range []struct {
		motivo, abierta, modo string
		quitadas              []string
		quiero                string
	}{
		{"la más reciente: la de encima", "b", AvanceMasReciente, []string{"b"}, "a"},
		{"la más reciente salta lo que se va a la vez", "c", AvanceMasReciente, []string{"b", "c"}, "a"},
		{"la primera no salta a la de debajo", "a", AvanceMasReciente, []string{"a"}, ""},
		{"volver a la lista: ninguna", "b", AvanceALista, []string{"b"}, ""},
		{"un modo desconocido es el de por defecto", "b", "", []string{"b"}, "c"},
	} {
		quitadas := map[string]bool{}
		for _, id := range c.quitadas {
			quitadas[id] = true
		}
		if got := siguienteTrasQuitar(lista, c.abierta, quitadas, c.modo); got != c.quiero {
			t.Errorf("%s: abre %q y la web abre %q", c.motivo, got, c.quiero)
		}
	}
}

// VISTO EN ROJO (2026-12-06), con `ponerVentanaDeshacer` y `ponerModoAvance` sin escribir
// en el almacén: «tras elegir 30 s el almacén tiene "20"» y «tras elegir «la más
// reciente» el almacén tiene ""». Y con la insignia invertida (`!p.EnEsteDispositivo`):
// con la bóveda las dos filas decían <nil>, y sin ella «En este dispositivo».
func TestDeshacerYLecturaSeEligenEnAjustesYSeGuardanEnElDispositivo(t *testing.T) {
	almacen := almacenAjustesFalso{ClaveDeshacerEnvio: "20"}
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.Preferencias, b.AjustesDelDispositivo = almacen, true
	tr := traductor(t)
	b.verAjustes()
	p := b.P.Ajustes
	deshacer, avance := p.Selector("undo-send"), p.Selector("auto-advance")
	if deshacer == nil || avance == nil {
		t.Fatal("faltan las filas «Deshacer el envío» y «Después de archivar o eliminar»")
	}
	// Lo guardado en el dispositivo, no el de por defecto.
	if deshacer.Valor() != tr.T("settings.undoSendOption", i18n.Vars{"count": 20}) || len(deshacer.Opciones) != 4 {
		t.Fatalf("el selector enseña %q de %v", deshacer.Valor(), deshacer.Opciones)
	}
	if avance.Valor() != tr.T("settings.autoAdvanceOlder", nil) {
		t.Fatalf("sin lectura guardada, el auto-avance enseña %q", avance.Valor())
	}
	for _, clave := range []string{"undo-send", "auto-advance"} {
		if e := p.estado(clave); e == nil || e.Rotulo != tr.T("settings.onThisDevice", nil) {
			t.Errorf("con la bóveda, la fila %q dice %+v", clave, e)
		}
	}

	deshacer.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	if almacen[ClaveDeshacerEnvio] != "30" || b.ventanaDeshacer() != 30 {
		t.Errorf("tras elegir 30 s el almacén tiene %q", almacen[ClaveDeshacerEnvio])
	}
	avance.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	var l lecturaGuardada
	if err := json.Unmarshal([]byte(almacen[ClaveLectura]), &l); err != nil || l != (lecturaGuardada{AutoAdvance: AvanceMasReciente, SwipeRight: "archive", SwipeLeft: "trash"}) {
		t.Errorf("tras elegir «la más reciente» el almacén tiene %q", almacen[ClaveLectura])
	}
	avisos := b.P.Avisos.Avisos()
	titulos := make([]string, 0, len(avisos))
	for _, a := range avisos {
		titulos = append(titulos, a.Titulo)
	}
	if !slices.Contains(titulos, tr.T("settings.undoSendSaved", nil)) || !slices.Contains(titulos, tr.T("settings.readingSaved", nil)) {
		t.Errorf("guardar no lo dice: %q", titulos)
	}

	// Sin la bóveda (la edición local), las filas están y no dicen nada del dispositivo.
	b.dejarAjustes()
	b.AjustesDelDispositivo = false
	b.verAjustes()
	if e := b.P.Ajustes.estado("undo-send"); e != nil {
		t.Errorf("sin la bóveda la fila dice %+v", e)
	}
}

// VISTO EN ROJO (2026-12-06), con `enviar` usando `VentanaDeshacer` y no la elegida: el
// envío pidió `Send(ada@example.org,10,grace@example.org)`.
func TestEnviarRetieneLaVentanaElegida(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	b.Preferencias = almacenAjustesFalso{ClaveDeshacerEnvio: "30"}
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "Hola", Cuerpo: "Qué tal."})
	b.enviar(b.redaccion, avisosVistos{})
	if !slices.Contains(s.llamadas, "Send(ada@example.org,30,grace@example.org)") {
		t.Fatalf("envío: %v", s.llamadas)
	}
	// La duración del aviso no se mira: en las pruebas los avisos no se van solos
	// (`AvisosSinReloj`).
	av := b.P.Avisos.Avisos()
	if len(av) != 1 || av[0].Descripcion != traductor(t).T("compose.sendIn", i18n.Vars{"count": 30}) {
		t.Fatalf("el aviso no dice la ventana elegida: %+v", av)
	}
}

// VISTO EN ROJO (2026-12-06), con la hora fijada al pulsar Enviar y no al confirmar:
// «sale a 29.66s de confirmar», los 300 ms de leer el consentimiento menos. Y con
// `VentanaDeshacer` en vez de la elegida: «sale a 10.0004s de confirmar».
func TestConLaBovedaLaSalidaSeProgramaAlConfirmarConLaVentanaElegida(t *testing.T) {
	base := servicioConTodas()
	probe := &outgoingUIProbe{}
	service := &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: base, port: &draftRevisionUIProbe{}}, outbox: probe}
	b, window, _ := buzonConVentana(t, service, fyne.NewSize(1280, 744))
	b.Preferencias = almacenAjustesFalso{ClaveDeshacerEnvio: "30"}
	b.abrirRedactor(Borrador{Para: "recipient@external.test", Asunto: "Hola", Cuerpo: "Qué tal."})
	b.enviar(b.redaccion, avisosVistos{adjunto: true})
	// Leer el consentimiento lleva su tiempo: la ventana no puede gastarse en él.
	time.Sleep(300 * time.Millisecond)
	confirmado := time.Now()
	tapPrivateConsent(t, b, window, "privateMail.smtpConsentConfirm")
	if len(probe.inputs) != 1 {
		t.Fatal("no se entregó el envío a la cola de la bóveda")
	}
	salida := probe.inputs[0].ReleaseAt
	if salida.Before(confirmado.Add(30*time.Second)) || salida.After(time.Now().Add(30*time.Second)) {
		t.Errorf("sale a %v de confirmar; tenía que ser a 30 s", salida.Sub(confirmado))
	}
}

// VISTO EN ROJO (2026-12-06), con `quitarYAvanzar` en el modo por defecto: «tras
// archivar h2 se lee ""», de vuelta a la lista en vez de abrir h1, la de encima.
func TestArchivarAvanzaComoDiceLaLecturaDelDispositivo(t *testing.T) {
	s := servicioConTodas()
	b := buzonConAvisos(t, s)
	b.Preferencias = almacenAjustesFalso{ClaveLectura: `{"autoAdvance":"newer"}`}
	b.Arrancar(context.Background())
	cs := b.P.Bandeja.Conversaciones
	if len(cs) != 2 || cs[0].HiloID != "h1" || cs[1].HiloID != "h2" {
		t.Fatalf("la lista de partida no es h1, h2: %+v", cs)
	}
	b.Abrir(cs[1])
	b.P.Acciones.Archivar(b.P.Bandeja.Conversaciones[1])
	if b.hiloID != "h1" || b.P.Lector.Conversacion.HiloID != "h1" {
		t.Fatalf("tras archivar h2 se lee %q; con «la más reciente» tenía que abrirse h1", b.hiloID)
	}
}

// TestElSelectorDeAvanceNoRecortaSuOpcion: «Después de archivar o eliminar» mide su
// opción más larga, con el `w-56` de suelo (`w-auto min-w-56` en MailSettings.tsx).
// Con el `w-56` fijo, «Abrir la siguiente (más antigua)» salía «Abrir la siguiente
// (más anti…» con 700 px libres a su izquierda.
func TestElSelectorDeAvanceNoRecortaSuOpcion(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.verAjustes()
	avance := b.P.Ajustes.Selector("auto-advance")
	if avance == nil {
		t.Fatal("falta la fila «Después de archivar o eliminar»")
	}
	justo := ui.NuevoSelector(avance.Opciones, nil).MinSize().Width
	if got := avance.MinSize().Width; got < justo || got < anchoSelectorAvance {
		t.Errorf("el selector mide %v y su opción más larga pide %v (suelo %v)", got, justo, anchoSelectorAvance)
	}
}
