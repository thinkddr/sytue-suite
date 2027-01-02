// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"net/url"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLoQueLlegaTardeNoTapaElFallo: el delta y las fechas de «Pospuestos» solo repintan una
// lista que se esté viendo. Con el esqueleto o el fallo delante, no: quitaban «Reintentar» y
// dejaban lo cambiado como si fuera la carpeta entera.
//
// VISTO EN ROJO: la bandeja caída pasaba a Listo con un solo correo, y «Pospuestos» se
// pintaba antes de haber cargado.
func TestLoQueLlegaTardeNoTapaElFallo(t *testing.T) {
	s := conPospuestos()
	s.vuelven = []api.MailSnooze{{ThreadID: "h1", Until: hace}}
	b := buzonConAvisos(t, s)
	b.ctx = t.Context()
	cambio := api.MailCambios{Changed: []api.MailMessage{sobre("mx", "hx", "in", "Suelto", false, time.Hour)}}
	b.Arrancar(t.Context())
	for _, e := range []Estado{Error, Cargando} {
		b.mensajes, b.P.Bandeja.Estado = nil, e
		antes := s.pidio("Mailboxes")
		b.aplicarDelta(cambio)
		if b.P.Bandeja.Estado != e {
			t.Errorf("un cambio suelto deja la lista en %d y estaba en %d", b.P.Bandeja.Estado, e)
		}
		if s.pidio("Mailboxes") == antes {
			t.Error("los contadores del lateral no se ponen al día")
		}
	}
	b.ElegirCarpeta(carpetaPorRol(b, "snoozed"))
	b.P.Bandeja.Estado = Cargando
	b.cargarVuelven()
	if b.P.Bandeja.Estado != Cargando || b.vuelven["h1"] != hace {
		t.Errorf("las fechas de vuelta quitan el esqueleto: estado %d, %v", b.P.Bandeja.Estado, b.vuelven)
	}
}

// TestSinRedSeLeeYAlVolverSigueSola: el `offline` de MailApp.tsx. Sin red la lista cargada se
// queda, en solo lectura, y el lateral esconde lo que necesita al servidor; al volver, lo que
// falló se pide solo.
//
// VISTO EN ROJO: nada ponía `Menu.SinConexion`, el triaje seguía a la vista y la lista caída
// esperaba a que alguien pulsara «Reintentar».
func TestSinRedSeLeeYAlVolverSigueSola(t *testing.T) {
	caida := &url.Error{Op: "Get", URL: "https://mail.sytue.eu", Err: errSinRed}
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	cuantas := len(b.P.Bandeja.Conversaciones)
	estado := func(donde string, sin bool) {
		t.Helper()
		if b.P.Menu.SinConexion != sin || b.P.Bandeja.SoloLectura != sin || b.P.Lector.SoloLectura != sin {
			t.Fatalf("%s: lateral sin red %v, lista en solo lectura %v y lector %v; tocaba %v", donde,
				b.P.Menu.SinConexion, b.P.Bandeja.SoloLectura, b.P.Lector.SoloLectura, sin)
		}
	}
	estado("con red", false)
	s.errCambios = caida
	b.vueltaDelta()
	estado("sin red", true)
	if b.P.Bandeja.Estado != Listo || len(b.P.Bandeja.Conversaciones) != cuantas {
		t.Error("lo ya cargado no se queda a la vista")
	}
	b.vueltaDelta()
	if b.esperaSondeo != SondeoBase {
		t.Errorf("sin red el sondeo se espacia a %v: tarda eso en ver que ha vuelto", b.esperaSondeo)
	}

	// Una búsqueda que cae sin red: el sondeo sigue preguntando y, al volver, se repite.
	s.errBuscar = caida
	b.buscarYa("obra")
	if b.P.Bandeja.Estado != SinConexion {
		t.Fatalf("la búsqueda queda en %d", b.P.Bandeja.Estado)
	}
	s.errBuscar, s.errCambios = nil, nil
	b.vueltaDelta()
	estado("de vuelta", false)
	if b.P.Bandeja.Estado == SinConexion || b.consulta != "obra" {
		t.Errorf("al volver la red la búsqueda sigue en %d (%q)", b.P.Bandeja.Estado, b.consulta)
	}

	// Un rechazo del servicio no es falta de red; y una vista de solo lectura lo sigue siendo.
	s.errCambios = &api.Error{Status: 500}
	b.limpiarBusqueda()
	b.cargarLista()
	b.vueltaDelta()
	estado("con un 500", false)
	b.soloLectura(true)
	b.mirarRed(caida)
	b.mirarRed(nil)
	if !b.P.Bandeja.SoloLectura {
		t.Error("al volver la red, un buzón de solo lectura deja de serlo")
	}
}

// TestSinRedCierraAjustesYDesactivaCuotaYPapeleraDeOcupa: sin red, Ajustes se cierra
// (como `MailApp.tsx:3872`), el medidor de cuota deja de abrir «Lo que ocupa»
// (`StorageMeter` sin `onClick`) y «Lo que ocupa» esconde la papelera (`LoQueOcupa.tsx:149`).
func TestSinRedCierraAjustesYDesactivaCuotaYPapeleraDeOcupa(t *testing.T) {
	caida := &url.Error{Op: "Get", URL: "https://mail.sytue.eu", Err: errSinRed}
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))

	// Con red, Ajustes abre; al caer la red, se cierra.
	b.verAjustes()
	if b.P.Ajustes == nil {
		t.Fatal("Ajustes no se abrió con red")
	}
	b.mirarRed(caida)
	if b.P.Ajustes != nil {
		t.Error("al quedarse sin red, Ajustes sigue abierto")
	}

	// El medidor de cuota solo es pulsable con red.
	b.P.Menu.EstadoCuota = Listo
	b.P.Menu.AlVerLoQueOcupa = func() {}
	b.P.Menu.SinConexion = false
	if _, ok := b.P.Menu.medidor().(*todoPulsable); !ok {
		t.Error("con red el medidor de cuota no es pulsable")
	}
	b.P.Menu.SinConexion = true
	if _, ok := b.P.Menu.medidor().(*todoPulsable); ok {
		t.Error("sin red el medidor de cuota sigue siendo pulsable")
	}

	// «Lo que ocupa» oculta la papelera de cada fila sin red.
	o := &ocupa{b: b, ancho: 560, tirados: map[string]bool{}}
	msg := sobre("big1", "hb1", "in", "Pesado", true, time.Hour)
	msg.Size = 5 << 20
	b.sinRed = false
	if botonDe(o.fila(msg), b.P.T.T("action.trash", nil)) == nil {
		t.Error("con red falta el botón de papelera en «Lo que ocupa»")
	}
	b.sinRed = true
	if botonDe(o.fila(msg), b.P.T.T("action.trash", nil)) != nil {
		t.Error("sin red «Lo que ocupa» sigue mostrando la papelera")
	}
}
