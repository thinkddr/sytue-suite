// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// TestLaContrasenaNoEntraEnElModelo: proteger con contraseña la manda aparte, una vez; después
// de guardarla se sigue presentando como la vigente; y al cambiarla o quitarla se presenta la
// de antes, que es la que tiene el servidor.
func TestLaContrasenaNoEntraEnElModelo(t *testing.T) {
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, `{"slides":[{"id":"a","boxes":[]}]}`)
		e.Propietario = true
		e.Proteger("una")
		if s := e.Serializar(); strings.Contains(s, "una") || !strings.Contains(s, `"protect":{"hasPassword":true}`) {
			t.Fatalf("el modelo lleva %s", s)
		}
		enviado := e.Sobre()
		if enviado.Nuevas[model.AmbitoDiapos] != "una" {
			t.Fatalf("el primer guardado presenta %+v", enviado)
		}
		e.sobre.Olvidar(enviado)
		if s := e.Sobre(); len(s.Nuevas) != 0 || s.Clave != "una" {
			t.Errorf("tras guardarla se presenta %+v", s)
		}
		e.CambiarClave("dos")
		if s := e.Sobre(); s.Clave != "una" || s.Nuevas[model.AmbitoDiapos] != "dos" {
			t.Errorf("al cambiarla se presenta %+v", s)
		}
		e.sobre.Olvidar(e.Sobre())
		e.QuitarProteccion()
		if s := e.Sobre(); s.Clave != "dos" || len(s.Nuevas) != 0 || e.m.Proteccion != nil {
			t.Errorf("al quitarla se presenta %+v", s)
		}
	})
}

// TestDesbloquearDejaEditarLoBloqueado: quien no es el dueño mueve lo bloqueado tras escribir la
// contraseña; y si el servidor dice que no era esa, vuelve lo que él tiene y el bloqueo.
func TestDesbloquearDejaEditarLoBloqueado(t *testing.T) {
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, protegida)
		e.Elegir(2)
		e.SeleccionarSolo("b3")
		e.Empujar(1, 0, false)
		if c := e.m.caja(e.objetivo(), "b3"); !casi(c.X, 10) {
			t.Fatalf("bloqueada, se ha movido a %v", c.X)
		}
		e.Desbloquear("clave")
		e.SeleccionarSolo("b3")
		e.Empujar(1, 0, false)
		if c := e.m.caja(e.objetivo(), "b3"); !casi(c.X, 11) {
			t.Fatalf("desbloqueada, no se mueve: %v", c.X)
		}
		e.Adoptar(protegida)
		if c := e.m.caja(e.objetivo(), "b3"); e.autorizado() || e.activa != 2 || !casi(c.X, 10) || e.Sobre().Clave != "" {
			t.Errorf("tras el rechazo: autorizado %v, activa %d, x %v", e.autorizado(), e.activa, c.X)
		}
	})
}

// TestElPanelProtegerEnseñaLoQueSePuede: sin proteger, contraseña y «Proteger»; protegida y sin
// la contraseña, las casillas apagadas y dónde escribirla.
func TestElPanelProtegerEnseñaLoQueSePuede(t *testing.T) {
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, protegida)
		panel := e.panelProteger()
		casillas := buscar[*ui.Eleccion](panel)
		if len(casillas) != 3 || !casillas[0].Marcada || !casillas[2].Marcada || !casillas[0].Disabled() {
			t.Errorf("las casillas del que no puede: %d", len(casillas))
		}
		campos := buscar[*ui.Entrada](panel)
		if len(campos) != 1 || campos[0].Rotulo != e.t("slides.protect.unlock") {
			t.Fatalf("falta dónde escribir la contraseña: %d campos", len(campos))
		}
		campos[0].PonerTexto("clave")
		campos[0].AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		if !e.autorizado() || campos[0].Texto() != "" {
			t.Error("Intro entrega la contraseña y vacía el campo")
		}
		if cs := buscar[*ui.Eleccion](e.panelProteger()); len(cs) != 3 || cs[0].Disabled() {
			t.Error("con la contraseña, las casillas se encienden")
		}
	})
}

// TestElRechazoDelServidorDevuelveLoSuyo: con una contraseña mala el servidor contesta 403
// (`protection_password`); la presentación vuelve a lo que él tiene y se dice por qué.
func TestElRechazoDelServidorDevuelveLoSuyo(t *testing.T) {
	valor, err := json.Marshal(protegida)
	if err != nil {
		t.Fatal(err)
	}
	var presentada string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method != http.MethodGet:
			var cuerpo struct {
				Proteccion struct {
					Clave string `json:"password"`
				} `json:"proteccion"`
			}
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &cuerpo)
			presentada = cuerpo.Proteccion.Clave
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":{"code":"protection_password","message":"x"}}`)
		case strings.HasSuffix(r.URL.Path, "/state"):
			_, _ = io.WriteString(w, `{"seq":1,"state":{"lamport":1,"registers":{"doc:slides":{"value":`+string(valor)+
				`,"dot":{"a":"x","c":1},"lamport":1}}}}`)
		default:
			_, _ = io.WriteString(w, `{"document":{"id":"d1","kind":"presentation","title":"Plan"},"role":"editor"}`)
		}
	}))
	defer srv.Close()
	a := NuevaApp(traductor(t), "es", api.NewDocs(srv.URL, nil, srv.Client()), api.NewSlides(srv.URL, nil, srv.Client()))
	a.lanzar = func(f func()) { f() }
	w := test.NewTempWindow(t, a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	a.AbrirID("d1", "Plan")
	e := a.Editor()
	e.Elegir(2)
	e.Desbloquear("mala")
	e.SeleccionarSolo("b3")
	e.Empujar(5, 0, false)
	a.Contexto().GuardarYa()
	fyne.DoAndWait(func() {})
	if presentada != "mala" {
		t.Errorf("el guardado ha presentado %q", presentada)
	}
	if c := e.m.caja(2, "b3"); c == nil || !casi(c.X, 10) || e.autorizado() {
		t.Errorf("tras el rechazo sigue lo que el servidor no tiene: %+v", c)
	}
}
