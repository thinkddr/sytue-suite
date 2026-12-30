// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

type proveedorSinGuardar struct{ proveedorImagenesFalso }

func (*proveedorSinGuardar) ConfiarRemitente(context.Context, string) error {
	return errors.New("sin sitio")
}

func buzonConConfianza(t *testing.T, ri ImagenesRemotas) *Buzon {
	t.Helper()
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	b.ConFormato().ConImagenesRemotas(ri)
	b.carpetas = []api.Mailbox{{ID: "in", Role: "inbox"}, {ID: "sp", Role: "junk"}}
	b.carpetaID = "in"
	b.P.Lector.Cuerpo = func(string) (Cuerpo, bool) {
		return Cuerpo{HTML: `<p>Hola</p><img src="https://img.example/a.png">`, ConFormato: true}, true
	}
	return b
}

// Los casos de lector-confianza.test.tsx: el `From` se falsifica, así que quien suplanta a
// un remitente de confianza —la autenticación en contra, o en spam— no estrena sus imágenes
// ni puede ganarse el «siempre».
//
// VISTO EN ROJO sin remitenteConfiable: «spam» y «dmarc fail» las enseñaban sin preguntar.
func TestLaConfianzaNoAlcanzaAQuienSuplanta(t *testing.T) {
	for nombre, c := range map[string]struct {
		carpeta string
		auth    Autenticacion
		quiero  bool
	}{
		"verificado":        {"in", Autenticacion{SPF: "pass", DKIM: "pass", DMARC: "pass"}, true},
		"sin comprobar":     {"in", Autenticacion{}, true},
		"dmarc fail":        {"in", Autenticacion{SPF: "pass", DMARC: "fail"}, false},
		"spf fail sin nada": {"in", Autenticacion{SPF: "fail"}, false},
		"spam":              {"sp", Autenticacion{SPF: "pass", DKIM: "pass", DMARC: "pass"}, false},
	} {
		t.Run(nombre, func(t *testing.T) {
			b := buzonConConfianza(t, &proveedorImagenesFalso{confiados: map[string]bool{"boletin@tienda.example": true}})
			b.carpetaID = c.carpeta
			m := MensajeDe(api.MailMessage{ID: "m1", From: "Boletin@tienda.example"})
			m.Autenticacion = c.auth
			b.imagenesVisibles(m) // pregunta por el remitente
			if si := b.imagenesVisibles(m); si != c.quiero {
				t.Errorf("de confianza: se ven=%v y toca %v", si, c.quiero)
			}
			// Con uno de quien no se sabe nada: «siempre», solo donde vale algo.
			m.De[0].Correo = "otro@tienda.example"
			f := nuevaTarjetaMensaje(b.P.Lector, m, true).conFormato()
			if f.ver == nil {
				t.Fatal("no se pueden enseñar las de este mensaje")
			}
			if (f.siempre != nil) != c.quiero {
				t.Errorf("ofrece «siempre»=%v y toca %v", f.siempre != nil, c.quiero)
			}
			f.ver.AlPulsar()
			if !b.imagenesVisibles(m) {
				t.Error("«Mostrar imágenes» no las enseña")
			}
		})
	}
}

// Si no se guarda, se quita y se dice: dejarlas a la vista daba por hecho un «siempre» que no
// iba a durar.
func TestConfiarSinPoderGuardarloSeDice(t *testing.T) {
	b := buzonConConfianza(t, &proveedorSinGuardar{})
	m := MensajeDe(api.MailMessage{ID: "m1", From: "boletin@tienda.example"})
	b.verImagenes(m, true)
	if b.imagenesVisibles(m) {
		t.Error("siguen a la vista")
	}
	avisos := b.P.Avisos.Avisos()
	if len(avisos) != 1 || avisos[0].Titulo != b.P.T.T("error.trustedSender", nil) {
		t.Errorf("avisos: %+v", avisos)
	}
}
