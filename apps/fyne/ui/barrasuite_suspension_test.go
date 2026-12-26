// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package ui

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Al dormirse el equipo la barra cierra el flujo de avisos, y al despertar lo abre y vuelve
// a pedir la lista: lo que llegó por medio sale ya, y no cuando el sistema dé por muerta la
// conexión vieja. Bloquear la pantalla lo deja abierto.
//
// VISTO EN ROJO (24-12-2026) sin AlDormirElEquipo en arrancar: el flujo seguía abierto.
func TestLaBarraSeEnteraDeQueElEquipoSeDuerme(t *testing.T) {
	hub := &hubDeMentira{enviar: make(chan string, 4), conexion: make(chan struct{}, 4)}
	var abiertos atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stream") {
			abiertos.Add(1)
			defer abiertos.Add(-1)
		}
		hub.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	s := suiteConSesion(t)
	s.Hub = api.NewHub(srv.URL, sesionDePrueba{}, nil)
	b := NuevaBarraSuite(traductorPrueba(t), s, iconos.Mail)
	b.cuenta.cuenta = api.NewAccount(srv.URL, sesionDePrueba{}, nil)
	t.Cleanup(b.Parar)
	w := test.NewWindow(b.Montar(widget.NewLabel("contenido")))
	t.Cleanup(w.Close)
	esperarConexion(t, hub)
	listas := func() (n int) { hub.leer(func() { n = hub.listas }); return n }
	asegurar := func(que string, listo func() bool) {
		t.Helper()
		esperar(t, listo)
		if !listo() {
			t.Fatal(que)
		}
	}
	asegurar("la barra no pide los avisos", func() bool { return listas() > 0 })
	antes := listas()

	suceso := func(que escritorio.SucesoEquipo) { fyne.DoAndWait(func() { s.ProbarSucesoDelEquipo(que) }) }
	suceso(escritorio.Bloquea)
	if abiertos.Load() != 1 {
		t.Fatal("bloquear la pantalla corta los avisos")
	}
	suceso(escritorio.Suspende)
	asegurar("el flujo de avisos sigue abierto con el equipo dormido", func() bool { return abiertos.Load() == 0 })
	suceso(escritorio.Reanuda)
	esperarConexion(t, hub)
	asegurar("al despertar no se repesca lo que llegó por medio", func() bool { return listas() > antes })
}

// La hoja de atajos enseña F11 y Ctrl+W solo donde las pone la app: en macOS están en el
// menú, con otras teclas.
func TestLaHojaDeAtajosDiceLasDeLaVentana(t *testing.T) {
	teclas := func(conVentana bool) (r []string) {
		for _, a := range grupoDeLaSuite(i18n.Locale("es"), conVentana).Atajos {
			if a.Descripcion == "" || strings.Contains(a.Descripcion, "shell.") {
				t.Errorf("el atajo %v dice %q", a.Teclas, a.Descripcion)
			}
			r = append(r, a.Teclas...)
		}
		return r
	}
	cerrar := AtajoDelSistema("Ctrl+W")
	if con := teclas(true); !slices.Contains(con, "F11") || !slices.Contains(con, cerrar) {
		t.Errorf("faltan las de la ventana: %v", con)
	}
	if sin := teclas(false); slices.Contains(sin, "F11") || slices.Contains(sin, cerrar) {
		t.Errorf("en macOS salen teclas que no hacen nada: %v", sin)
	}
}
