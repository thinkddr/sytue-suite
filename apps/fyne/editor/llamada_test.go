// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

type appQueAbre struct {
	fyne.App
	abierto []*url.URL
}

func (a *appQueAbre) OpenURL(u *url.URL) error { a.abierto = append(a.abierto, u); return nil }

// TestLlamarDesdeElDocumento: el botón sale si Rooms contesta, dice si hay que unirse y cuántos
// hay, y en una ventana estrecha se queda en el icono; quien está dentro se marca en los avatares.
func TestLlamarDesdeElDocumento(t *testing.T) {
	sala, dentro := http.StatusNotFound, `[]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/participants") {
			_, _ = io.WriteString(w, `{"participants":`+dentro+`}`)
			return
		}
		w.WriteHeader(sala)
		_, _ = io.WriteString(w, `{"id":"s1"}`)
	}))
	defer srv.Close()
	abre := &appQueAbre{App: test.NewTempApp(t)}
	fyne.SetCurrentApp(abre)

	ctx := &Contexto{Tipo: Documento, Titulo: "  Plan \n anual ", T: func(clave string, v i18n.Vars) string {
		if n, ok := v["name"].(string); ok {
			return n + " " + clave
		}
		return clave
	}}
	c := NuevaCabecera(ctx, func() {})
	test.NewTempWindow(t, c)
	poner := func(ancho float32) {
		c.Resize(fyne.NewSize(ancho, AltoCabecera))
		c.Sincronizar()
		c.Refresh()
	}
	refrescos := 0
	ctx.RefrescarCabecera = func() { refrescos++; poner(1400) }
	ctx.Presentes = []Presente{{"ana", ""}, {"luis", "Luis"}}
	poner(1400)
	if c.llamar.Visible() {
		t.Fatal("sin saber si hay Rooms, el botón no sale")
	}

	abierto := true
	var otra func()
	l := &Llamadas{
		Rooms: api.NewRooms(srv.URL, nil, srv.Client()), Ventana: func(q string) string { return "https://rooms.sytue.test/pip?" + q },
		Lanzar: func(f func()) { f() }, Programar: func(d time.Duration, f func()) {
			if d != 15*time.Second {
				t.Errorf("vuelve a mirar en %v", d)
			}
			otra = f
		},
	}
	debe := func(rotulo, ancho1400, ancho1000 string) {
		t.Helper()
		poner(1400)
		if !c.llamar.Visible() || c.llamar.AccessibilityLabel() != rotulo || c.llamar.Texto != ancho1400 || c.llamar.SoloIcono {
			t.Errorf("ancha: %q, %q, solo icono %v", c.llamar.AccessibilityLabel(), c.llamar.Texto, c.llamar.SoloIcono)
		}
		poner(1000)
		if solo := ancho1000 == ""; !c.llamar.Visible() || c.llamar.SoloIcono != solo || !solo && c.llamar.Texto != ancho1000 {
			t.Errorf("estrecha: %q, solo icono %v", c.llamar.Texto, c.llamar.SoloIcono)
		}
	}
	l.Enganchar(ctx, "d1", func() bool { return abierto })
	debe("call.start", "call.start", "")

	sala, dentro = http.StatusOK, `[{"identity":"ana","name":"Ana Ruiz"},{"identity":"eva"}]`
	otra()
	debe("call.join (2)", "call.join (2)", "2")
	avatares := make([]*avatarPresente, 0, len(c.presentes.fila.Objects))
	for _, o := range c.presentes.fila.Objects {
		avatares = append(avatares, o.(*ui.Pista).Hijo.(*avatarPresente))
	}
	if a, b := avatares[0], avatares[1]; a.AccessibilityLabel() != "Ana Ruiz call.peer" || a.letras.Text != "AN" || a.aro.Hidden || b.AccessibilityLabel() != "Luis" || !b.aro.Hidden {
		t.Errorf("avatares: %q %q aro %v; %q aro %v", a.AccessibilityLabel(), a.letras.Text, !a.aro.Hidden, b.AccessibilityLabel(), !b.aro.Hidden)
	}
	antes := refrescos
	otra()
	if refrescos != antes {
		t.Error("sin cambios no se repinta la cabecera")
	}

	poner(1400)
	test.Tap(c.llamar)
	if len(abre.abierto) != 1 || abre.abierto[0].String() != "https://rooms.sytue.test/pip?cam=0&documento=d1&mic=1&titulo=Plan+anual" {
		t.Errorf("abre %v", abre.abierto)
	}

	sala = http.StatusBadGateway
	otra()
	if c.llamar.Visible() || ctx.Llamada != nil {
		t.Error("con Rooms caído el botón se va")
	}
	abierto, otra = false, nil
	l.Enganchar(ctx, "d1", func() bool { return abierto })
	if otra != nil {
		t.Error("cerrado el documento se sigue mirando")
	}
}
