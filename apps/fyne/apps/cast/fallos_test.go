// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestCadaFalloDiceLoSuyo: añadir a alguien que no existe, que el servicio falle al añadirlo
// y no poder emitir dicen lo mismo que la web, y no «revisa la conexión».
func TestCadaFalloDiceLoSuyo(t *testing.T) {
	s := servicioCompleto()
	a, _ := appDePrueba(t, s, true)
	a.AbrirGestionar("v01")
	a.ges.video.Visibility = api.CastPeople
	a.gPersona.PonerTexto("nadie")
	for estado, quiero := range map[int]string{
		http.StatusBadRequest:          a.v.Traduce("manage.people.notFound", i18n.Vars{"query": "nadie"}),
		http.StatusNotFound:            a.v.Traduce("manage.people.notFound", i18n.Vars{"query": "nadie"}),
		http.StatusInternalServerError: a.v.Traduce("manage.people.error"),
		http.StatusForbidden:           a.v.Traduce("forbidden.description"),
	} {
		s.mu.Lock()
		s.falla = estado
		s.mu.Unlock()
		a.anadirPersona()
		if a.ges.errorPersona != quiero {
			t.Errorf("con un %d se lee %q y tenía que ser %q", estado, a.ges.errorPersona, quiero)
		}
	}
	s.mu.Lock()
	s.falla = http.StatusServiceUnavailable
	s.mu.Unlock()
	a.Ir(RutaEmitir)
	if quiero := a.v.Traduce("studio.unavailable"); a.emi.errorClave != quiero {
		t.Errorf("sin servicio de emisión se lee %q", a.emi.errorClave)
	}
}

// TestComentarConCtrlIntro: el comentario y la nota son de varias líneas, y Ctrl+Intro los
// envía como en la web; el comentario no pasa de lo que admite el servicio.
func TestComentarConCtrlIntro(t *testing.T) {
	s := servicioCompleto()
	a, _ := appDePrueba(t, s, true)
	a.AbrirVideo("v01")
	ctrl := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl}
	a.comentario.PonerTextoAlFinal("Uno\nDos")
	a.enfocar(a.comentario)
	a.comentario.TypedShortcut(ctrl)
	if !contiene(s.vistas(), `POST /api/v1/videos/v01/comments? {"body":"Uno\nDos"}`) || a.comentario.Texto() != "" {
		t.Errorf("no se envía: queda %q y se pidió %q", a.comentario.Texto(), s.vistas())
	}
	a.comentario.PonerTexto(strings.Repeat("ñ", comentarioMax+5))
	if n := utf8.RuneCountInString(a.comentario.Texto()); n != comentarioMax {
		t.Errorf("caben %d caracteres y el servicio admite %d", n, comentarioMax)
	}
	conMemoria(a)
	a.nota.PonerTexto("Revisar")
	en := time.Second
	a.ver.notaEn = &en
	a.nota.TypedShortcut(ctrl)
	if n := a.todasLasNotas()["v01"]; len(n) != 1 || n[0].Texto != "Revisar" {
		t.Errorf("la nota no se guarda con Ctrl+Intro: %+v", n)
	}
}
