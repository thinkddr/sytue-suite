// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// aroDelTelefono es el aro de un chip, de la píldora o de un botón flotante.
func aroDelTelefono(f fyne.Focusable) fyne.CanvasObject {
	switch r := test.WidgetRenderer(f.(fyne.Widget)).(type) {
	case *chipCategoriaRenderer:
		return r.aro.Objetos()[0]
	case *pildoraNoLeidosRenderer:
		return r.aro.Objetos()[0]
	case *botonFlotanteCircularRenderer:
		return r.aro.Objetos()[0]
	}
	return nil
}

// TestLosControlesDelTelefonoSonDelTeclado: los chips, «No leídos», la lupa y «Redactar»
// son `<button>` con `sytue-focus-ring`: el tabulador para en ellos, se les ve el aro,
// las letras suben a los atajos y Espacio los pulsa.
//
// VISTO EN ROJO: eran widgets sin foco y el tabulador los saltaba; y sin DejarSubirTeclas en
// la píldora y los botones flotantes, se quedaban la letra.
func TestLosControlesDelTelefonoSonDelTeclado(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(390, 844))
	var subida rune
	w.Canvas().SetOnTypedRune(func(r rune) { subida = r })
	chips := b.P.Bandeja.r.chipsCat
	faltan := map[fyne.Focusable]string{
		b.P.pildoraNoLeidos: "la píldora", b.P.btnBuscarMovil: "la lupa", b.P.btnRedactarMovil: "«Redactar»",
		chips[0]: "el primer chip", chips[4]: "el chip de destacados",
	}
	for range 100 {
		w.Canvas().FocusNext()
		f := w.Canvas().Focused()
		n := faltan[f]
		if n == "" {
			continue
		}
		delete(faltan, f)
		if !aroDelTelefono(f).Visible() {
			t.Errorf("%s: enfocado y sin aro", n)
		}
		subida = 0
		f.TypedRune('c')
		if subida != 'c' {
			t.Errorf("%s se queda la letra", n)
		}
		w.Canvas().Unfocus()
		if aroDelTelefono(f).Visible() {
			t.Errorf("%s: sin foco y con aro", n)
		}
		w.Canvas().Focus(f)
	}
	for _, n := range faltan {
		t.Errorf("el tabulador no llega a %s", n)
	}
	b.P.pildoraNoLeidos.TypedRune(' ')
	if b.P.Bandeja.Filtro != FiltroNoLeidas {
		t.Error("Espacio no pulsa la píldora")
	}
	// La insignia se queda en «99+»: el nombre dice cuántos son.
	b.P.Bandeja.TotalNoLeidos = 128
	b.P.sincronizarDockMovil()
	if n := b.P.pildoraNoLeidos.AccessibilityLabel(); n != "No leídos. 128 sin leer" {
		t.Errorf("la píldora se llama %q", n)
	}
}

// TestElNombreDeLaFilaDiceLoQueSeVe: el número del hilo, la estrella, el clip y la fecha
// también se dicen, y lo pospuesto, hasta cuándo. VISTO EN ROJO: callaba los cinco.
func TestElNombreDeLaFilaDiceLoQueSeVe(t *testing.T) {
	b := NuevaBandeja(traductor(t), "es")
	c := ejemplo()[0]
	c.Total, c.Destacada, c.ConAdjunto = 3, true, true
	f := NuevaFilaConversacion()
	b.rellenar(f, 0, c)
	for _, quiero := range []string{"3 mensajes en la conversación", "Destacado", "Adjunto", ". " + f.Fecha} {
		if n := f.AccessibilityLabel(); !strings.Contains(n, quiero) {
			t.Errorf("la fila se llama %q y le falta %q", n, quiero)
		}
	}
	b.Vuelven = map[string]time.Time{c.HiloID: time.Date(2027, 1, 4, 9, 0, 0, 0, time.Local)}
	b.rellenar(f, 0, c)
	if n := f.AccessibilityLabel(); !strings.HasSuffix(n, "Pospuesto hasta el "+FechaLarga("es", b.Vuelven[c.HiloID])) {
		t.Errorf("la pospuesta se llama %q", n)
	}
}

// TestElTriajeDiceQueEsCadaIcono: el `title` de cada `RowAction`, en el portal de la
// pantalla y bajo su botón. VISTO EN ROJO: no había pista.
func TestElTriajeDiceQueEsCadaIcono(t *testing.T) {
	b, _ := buzonDePrueba(t, servicioConTodas())
	barra, parar := ui.BarraSuiteDePrueba(traductor(t), iconos.Mail)
	t.Cleanup(parar)
	w := test.NewTempWindow(t, barra.Montar(b.P.Objeto()))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 744))
	b.Arrancar(t.Context())
	f := primeraFila(t, b.P.Bandeja)
	r := test.WidgetRenderer(f).(*filaRenderer)
	f.MouseIn(nil)
	var papelera *botonTriaje
	for _, x := range r.triaje {
		if x.Visible() && x.d == PapeleraD {
			papelera = x
		}
	}
	if papelera == nil {
		t.Fatal("no se ve la papelera")
	}
	f.MouseOut()
	papelera.MouseIn(nil)
	if !f.pista.Visible() {
		t.Fatal("no hay pista bajo el botón")
	}
	f.pista.Abrir()
	if f.pista.Portal == nil || len(f.pista.Portal.Objects) == 0 || f.pista.Rotulo != "Mover a la papelera" {
		t.Errorf("la pista dice %q y su portal es %v", f.pista.Rotulo, f.pista.Portal)
	}
	d := fyne.CurrentApp().Driver()
	if a, p := d.AbsolutePositionForObject(papelera), d.AbsolutePositionForObject(f.pista); a != p {
		t.Errorf("la pista está en %v y su botón en %v", p, a)
	}
	papelera.Tapped(nil)
	if f.pista.Abierta() || f.pista.Visible() {
		t.Error("tras pulsar, la pista sigue ahí")
	}
}
