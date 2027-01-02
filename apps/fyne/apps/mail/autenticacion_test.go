// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestElResumenDelRemitenteEsElDeLaWeb recorre testdata/remitente-verificado.json, que
// recorre también autenticacionRemitente.test.ts.
func TestElResumenDelRemitenteEsElDeLaWeb(t *testing.T) {
	casos := casosCompartidos[[]struct {
		Nombre, Resumen, Detalle string
		Auth                     Autenticacion
	}](t, "remitente-verificado.json")
	if len(casos) < 3 {
		t.Fatalf("solo hay %d casos", len(casos))
	}
	for _, c := range casos {
		igual(t, c.Nombre, string(c.Auth.Resumen()), c.Resumen)
		igual(t, c.Nombre, c.Auth.Detalle(), c.Detalle)
	}
}

// abrirCon abre un hilo de un solo mensaje con esos veredictos en el sobre.
func abrirCon(t *testing.T, spf, dkim, dmarc string) (*Buzon, func(string) bool, func(string)) {
	t.Helper()
	s := servicioConTodas()
	// En la lista, que es la versión que se queda al abrir el hilo (FundirHilo).
	m := &s.paginas[""][0]
	m.From, m.AuthSPF, m.AuthDKIM, m.AuthDMARC = "cobros@banco.example", spf, dkim, dmarc
	s.hilo = []api.MailMessage{*m}
	b, w, _ := ventanaConTodas(t, s)
	b.Abrir(hiloDe(t, b, "h1"))
	hay := func(texto string) bool {
		return len(recorrido.Buscar(w.Content(), func(o fyne.CanvasObject) bool {
			switch x := o.(type) {
			case *ui.Boton:
				return x.Texto == texto
			case *ui.AyudaEnLinea:
				return x.Cuerpo == texto
			case *enlaceSuave:
				return x.texto == texto
			}
			return false
		})) > 0
	}
	return b, hay, func(rotulo string) {
		t.Helper()
		for _, o := range recorrido.Buscar(w.Content(), func(o fyne.CanvasObject) bool {
			e, es := o.(*enlaceSuave) // el detalle de «Verificado» no es un botón: es una línea discreta
			return es && e.texto == rotulo
		}) {
			o.(*enlaceSuave).AlPulsar()
			return
		}
		x := ofrece(w, rotulo)
		if x == nil {
			t.Fatalf("no se ofrece «%s»", rotulo)
		}
		x.AlPulsar()
	}
}

func TestElLectorDiceSiElRemitenteEsQuienDice(t *testing.T) {
	aviso := func(b *Buzon) string {
		return b.P.T.T("reader.senderWarning", i18n.Vars{"domain": "banco.example"})
	}

	// Verificado: la palabra junto a la dirección, y el detalle solo al pedirlo.
	b, hay, pulsar := abrirCon(t, "pass", "pass", "pass")
	verificado, detalle := b.P.T.T("reader.senderVerified", nil), "SPF pass · DKIM pass · DMARC pass"
	if !hay(verificado) || hay(detalle) {
		t.Errorf("verificado: enseña la palabra %v y el detalle %v", hay(verificado), hay(detalle))
	}
	pulsar(verificado)
	if !hay(detalle) {
		t.Error("al pulsar «Verificado» no sale qué se comprobó")
	}
	pulsar(verificado)
	if hay(detalle) {
		t.Error("el detalle no se vuelve a plegar")
	}

	// Dudoso: el aviso con su dominio, y nunca «Verificado».
	b, _, _ = abrirCon(t, "pass", "", "fail")
	tarjeta := nuevaTarjetaMensaje(b.P.Lector, b.P.Lector.Conversacion.Mensajes[0], true)
	if got := tarjeta.avisoRemitenteDudoso().AccessibilityLabel(); got != aviso(b) {
		t.Errorf("el aviso dice %q; quiero %q", got, aviso(b))
	}
	if a := tarjeta.losAvisos(); a == nil || len(a.bloques) == 0 {
		t.Error("con DMARC fallido no hay aviso encima del cuerpo")
	}
	if tarjeta.conInsignia() {
		t.Error("un remitente dudoso lleva la insignia")
	}

	// Sin comprobar no se dice nada: ni insignia ni aviso.
	b, hay, _ = abrirCon(t, "", "", "")
	if hay(verificado) || nuevaTarjetaMensaje(b.P.Lector, b.P.Lector.Conversacion.Mensajes[0], true).conInsignia() {
		t.Error("sin veredictos dice «Verificado»")
	}
}
