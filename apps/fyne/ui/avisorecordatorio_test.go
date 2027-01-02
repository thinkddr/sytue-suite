// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package ui

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/avisos"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

type appHub struct{ fyne.App }

func (appHub) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{ID: "eu.sytue.one", Name: "Sytue Hub"}
}

// campanaDelHub es la campana de Sytue Hub, y lo que pone y quita del sistema.
func campanaDelHub(t *testing.T) (a *avisosBarra, puestos *[]escritorio.Aviso, quitados *[]string) {
	t.Helper()
	antes, avisar, retirar := fyne.CurrentApp(), avisarSistema, retirarSistema
	fyne.SetCurrentApp(appHub{antes})
	puestos, quitados = &[]escritorio.Aviso{}, &[]string{}
	avisarSistema = func(x escritorio.Aviso) error { *puestos = append(*puestos, x); return nil }
	retirarSistema = func(_ string, claves ...string) error { *quitados = append(*quitados, claves...); return nil }
	t.Cleanup(func() {
		fyne.SetCurrentApp(antes)
		avisarSistema, retirarSistema = avisar, retirar
	})
	return nuevoAvisosBarra(traductorPrueba(t), nil), puestos, quitados
}

func recordatorioDelHub(id string, inicio, toca time.Time) api.HubNotification {
	return api.HubNotification{
		ID: id, Source: "calendar", Type: tipoRecordatorio, Title: "Recordatorio: Dentista",
		URL:    "https://calendar.sytue.eu/calendar/acme/events/" + eventoPrueba,
		Params: map[string]string{"title": "Dentista", "start": inicio.Format(time.RFC3339), "at": toca.Format(time.RFC3339), "location": "Sala 2"},
	}
}

// El recordatorio que Calendar ya dejó puesto en el sistema no suena otra vez cuando lo manda
// el Hub; el que no, sí, y con la misma clave, para que uno sustituya al otro.
func TestUnRecordatorioPuestoNoSeRepite(t *testing.T) {
	a, puestos, _ := campanaDelHub(t)
	inicio := time.Date(2026, 12, 9, 8, 30, 0, 0, time.UTC)
	toca := inicio.Add(-10 * time.Minute)
	clave := avisos.IDDeEvento(eventoPrueba, inicio, toca)
	a.yaPuesto = func(producto, c string) bool { return producto == "calendar" && c == clave }
	a.anunciar(recordatorioDelHub("n1", inicio, toca))
	if len(*puestos) != 0 {
		t.Fatalf("el que ya estaba puesto ha vuelto a salir: %+v", *puestos)
	}
	a.yaPuesto = func(string, string) bool { return false }
	a.anunciar(recordatorioDelHub("n2", inicio, toca))
	if len(*puestos) != 1 {
		t.Fatalf("salen %d avisos, quiero uno", len(*puestos))
	}
	x := (*puestos)[0]
	if x.Clave != clave || !x.Canal.Alta || x.Cuerpo != CuandoYDonde(a.t.Locale(), inicio, false, "Sala 2") {
		t.Errorf("sale con clave %q, canal %+v y cuerpo %q", x.Clave, x.Canal, x.Cuerpo)
	}
	u, err := url.Parse(destinoDe(recordatorioDelHub("n2", inicio, toca)))
	if err != nil || u.Query().Get("start") != "2026-12-09T08:30:00Z" {
		t.Errorf("el destino es %v (%v): no dice de qué repetición", u, err)
	}
}

// En el Hub, que avisa por todas, cada producto es un canal que se silencia por separado.
func TestElHubSeparaLosAvisosPorProducto(t *testing.T) {
	a, puestos, _ := campanaDelHub(t)
	a.anunciar(api.HubNotification{ID: "n1", Source: "cloud", Title: "Desplegado"})
	if len(*puestos) != 1 || (*puestos)[0].Canal != (escritorio.Canal{ID: "sytue-cloud", Nombre: "Sytue DevX"}) {
		t.Errorf("sale %+v", *puestos)
	}
	if c := a.canalDe("mail", api.HubNotification{Source: "mail"}); c != (escritorio.Canal{}) {
		t.Errorf("una app con lo suyo usa el canal %+v, quiero el de siempre", c)
	}
}

// Lo que se lee aquí o en otra parte se va de la pantalla del sistema, una vez.
func TestLoLeidoSeRetiraDelSistema(t *testing.T) {
	a, _, quitados := campanaDelHub(t)
	n := api.HubNotification{ID: "n1", Source: "cloud", Title: "Desplegado"}
	a.anunciar(n)
	a.retirar(true, n, api.HubNotification{ID: "de-otro-proceso"})
	a.retirar(true, n)
	if !slices.Equal(*quitados, []string{escritorio.ClaveDeAviso("hub", "n1")}) {
		t.Errorf("se han quitado %v", *quitados)
	}
}

// Un día completo es una fecha: ni hora ni zona.
func TestElCuerpoDeUnDiaCompletoEsSuFecha(t *testing.T) {
	n := api.HubNotification{Params: map[string]string{"start": "2026-10-01T00:00:00Z", "all_day": "1", "location": " Sala 2 "}}
	if got := CuerpoAviso("es", n); got != "1 oct 2026 · Sala 2" {
		t.Errorf("dice %q", got)
	}
	// Al oeste de Greenwich a esa hora aún es 30. La zona va de dato: cambiar time.Local es una
	// carrera con cualquier conexión que otra prueba haya dejado a medias.
	inicio, oeste := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.FixedZone("oeste", -8*3600)
	if got := cuandoYDondeEn(oeste, "es", inicio, true, "Sala 2"); got != "1 oct 2026 · Sala 2" {
		t.Errorf("un día completo, al oeste, dice %q", got)
	}
	if got := cuandoYDondeEn(oeste, "es", inicio, false, ""); !strings.HasPrefix(got, "30 sept 2026") {
		t.Errorf("con hora, al oeste, dice %q", got)
	}
}

// Con el permiso negado, el panel lo dice en vez de callar.
func TestElPanelDiceQueLosAvisosEstanDesactivados(t *testing.T) {
	a, _, _ := campanaDelHub(t)
	antes := permisoDeAvisos
	t.Cleanup(func() { permisoDeAvisos = antes })
	a.estado = listo
	sin := len(a.contenido())
	permisoDeAvisos = func() escritorio.Permiso { return escritorio.PermisoNegado }
	a.mirarPermiso()
	if con := len(a.contenido()); con != sin+1 {
		t.Errorf("el panel tiene %d elementos con el permiso negado y %d sin él", con, sin)
	}
}
