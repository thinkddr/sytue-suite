// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// contactoWebCorreo es el contacto del catálogo con su web y sus dos correos.
func contactoWebCorreo() Modelo {
	m := contactoVIES()
	m.Campos = append(m.Campos,
		Campo{Clave: "correo", Tipo: "correo", Etiqueta: "Correo"},
		Campo{Clave: "email_facturas", Tipo: "correo", Etiqueta: "Correo de facturas"},
		Campo{Clave: "web", Tipo: "url", Etiqueta: "Web"},
	)
	return m
}

// webCorreoDePrueba contesta lo que se le diga y apunta qué se le preguntó.
type webCorreoDePrueba struct {
	preguntas []string
	r         ComprobacionWebCorreo
}

func (w *webCorreoDePrueba) comprobar(_ context.Context, web string, correos []string) ComprobacionWebCorreo {
	w.preguntas = append(w.preguntas, web+" | "+strings.Join(correos, ", "))
	return w.r
}

// «Comprobar la web y el correo» sale debajo de la web de un contacto solo si la pantalla
// tiene con qué (la conectada no: lo de siempre), no comprueba nada hasta pulsarlo, pide
// la web y los dos correos (sin repetir) y lo contestado va al lado SIN cambiar ningún
// campo: la web que lleva a otro sitio y su título, el dominio que recibe y en qué
// servidor, y cada fallo con su texto.
// VISTO EN ROJO sin ofrecerlo en la ficha, repitiendo el correo de facturas igual al
// otro, sin decir adónde lleva la web y con el MX nulo dicho como que no responde.
func TestComprobarLaWebYElCorreoEnLaFicha(t *testing.T) {
	p := pantallaVIES(t)
	p.lista.Modelo = contactoWebCorreo()
	comprobar := textoWebCorreo("comprobar", p.tr)
	contacto := &Registro{ID: "c1", Modelo: ModeloContacto, Data: map[string]any{
		"nombre": "Exemple", "web": "exemple.fr", "correo": "contact@exemple.fr", "email_facturas": "CONTACT@exemple.fr",
	}}

	p.abrirFicha(contacto, nil)
	if p.ficha.ComprobarWebCorreo != nil || botonDe(p.ficha.Objeto(tema.Claro, 420), comprobar) != nil {
		t.Fatal("sin Pantalla.ComprobarWebCorreo (la conectada) la ficha lo ofrece")
	}

	w := &webCorreoDePrueba{r: ComprobacionWebCorreo{
		Web:     &ComprobacionWeb{Pedida: "https://exemple.fr", Final: "https://www.exemple-groupe.com/fr/", Estado: 200, Titulo: "Exemple Groupe"},
		Correos: []ComprobacionCorreo{{Correo: "contact@exemple.fr", Servidores: []string{"mx1.exemple.fr", "mx2.exemple.fr"}}},
	}}
	p.ComprobarWebCorreo = w.comprobar
	p.abrirFicha(contacto, nil)
	f := p.ficha
	b := botonDe(f.Objeto(tema.Claro, 420), comprobar)
	if b == nil {
		t.Fatal("la ficha del contacto no ofrece «Comprobar la web y el correo»")
	}
	if len(w.preguntas) != 0 {
		t.Fatalf("se comprobó sin pulsar: %v", w.preguntas)
	}
	test.Tap(b)
	if !slices.Equal(w.preguntas, []string{"exemple.fr | contact@exemple.fr"}) {
		t.Fatalf("preguntado: %v", w.preguntas)
	}
	textos := strings.Join(textosDe(f.Objeto(tema.Claro, 420)), " ")
	for _, s := range []string{
		textoWebCorreo("webResponde", p.tr), fmt.Sprintf(textoWebCorreo("webLleva", p.tr), "www.exemple-groupe.com/fr/") + " — Exemple Groupe",
		textoWebCorreo("correoRecibe", p.tr), "contact@exemple.fr — " + fmt.Sprintf(textoWebCorreo("correoServidor", p.tr), "mx1.exemple.fr"),
	} {
		if !strings.Contains(textos, s) {
			t.Errorf("la ficha no dice «%s»: %q", s, textos)
		}
	}
	if f.Cambiada() || f.Valores["web"] != "exemple.fr" {
		t.Errorf("la comprobación cambió la ficha: %v", f.Valores)
	}

	// Los fallos, con su texto.
	w.r = ComprobacionWebCorreo{
		Web: &ComprobacionWeb{Pedida: "https://exemple.fr", Fallo: WebCorreoCertificado},
		Correos: []ComprobacionCorreo{
			{Correo: "contact@exemple.fr", Fallo: WebCorreoNoRecibe},
		},
	}
	f.ComprobarWebCorreo()
	textos = strings.Join(textosDe(f.Objeto(tema.Claro, 420)), " ")
	for _, s := range []string{textoWebCorreo("webCertificado", p.tr), textoWebCorreo("correoNoRecibe", p.tr), textoWebCorreo("correoNoRecibeTexto", p.tr)} {
		if !strings.Contains(textos, s) {
			t.Errorf("con fallos, la ficha no dice «%s»: %q", s, textos)
		}
	}
	w.r = ComprobacionWebCorreo{Web: &ComprobacionWeb{Pedida: "https://exemple.fr", Final: "https://exemple.fr/", Estado: 404}}
	f.ComprobarWebCorreo()
	if textos := strings.Join(textosDe(f.Objeto(tema.Claro, 420)), " "); !strings.Contains(textos, textoWebCorreo("webNoPagina", p.tr)) || !strings.Contains(textos, "exemple.fr (404)") {
		t.Errorf("un 404: %q", textos)
	}

	// Sin web ni correo no se pregunta: se dice.
	w.preguntas = nil
	p.abrirFicha(&Registro{ID: "c2", Modelo: ModeloContacto, Data: map[string]any{"nombre": "Nada"}}, nil)
	p.ficha.ComprobarWebCorreo()
	if len(w.preguntas) != 0 || !contiene(textosDe(p.ficha.Objeto(tema.Claro, 420)), textoWebCorreo("nada", p.tr)) {
		t.Errorf("sin web ni correo: %v", w.preguntas)
	}

	// Solo los contactos: una factura no lo ofrece.
	p.lista.Modelo = facturaArnes()
	p.abrirFicha(&Registro{ID: "f1", Modelo: api.ERPFacturaVenta}, nil)
	if p.ficha.ComprobarWebCorreo != nil {
		t.Error("la ficha de una factura lo ofrece")
	}
}

// En el plan de Sytue AI, cada contacto NUEVO con web o correo lleva «Comprobar la web y
// el correo» (el que ya existía y el que no trae ninguno, no); pulsarlo comprueba lo
// PROPUESTO y lo contestado va a su lado sin tocar el plan.
// VISTO EN ROJO sin ofrecerlo en el plan y ofreciéndolo también en el contacto que ya
// existía.
func TestComprobarLaWebYElCorreoQuePoneLaIA(t *testing.T) {
	p := pantallaVIES(t)
	plan := &api.ERPPlan{Resumen: "Doy de alta a Exemple.", Pasos: []api.ERPPasoPlan{
		{Ref: "c1", Modelo: ModeloContacto, Data: map[string]any{"nombre": "Exemple", "web": "https://exemple.fr", "correo": "hola@exemple.fr"}},
		{Ref: "c2", Modelo: ModeloContacto, Data: map[string]any{"nombre": "Sin nada"}},
		{Ref: "c3", Modelo: ModeloContacto, Existente: &api.ERPRegistroCorto{ID: "c9", Etiqueta: "Otra"}, Data: map[string]any{"web": "otra.es"}},
	}}
	comprobar := textoWebCorreo("comprobar", p.tr)
	w := &webCorreoDePrueba{r: ComprobacionWebCorreo{Correos: []ComprobacionCorreo{{Correo: "hola@exemple.fr", Fallo: WebCorreoNoExiste}}}}
	p.ComprobarWebCorreo = w.comprobar
	p.AbrirIA()
	x := p.panelIA
	x.Modelos = []Modelo{contactoWebCorreo()}
	x.Plan = plan
	var botones []*ui.Boton
	recorrer(x.Cuerpo(tema.Claro, 670), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == comprobar {
			botones = append(botones, b)
		}
	})
	if len(botones) != 1 {
		t.Fatalf("botones en el plan: %d; quiero uno (el contacto nuevo con web y correo)", len(botones))
	}
	test.Tap(botones[0])
	if !slices.Equal(w.preguntas, []string{"https://exemple.fr | hola@exemple.fr"}) {
		t.Fatalf("preguntado: %v", w.preguntas)
	}
	if !contiene(textosDe(x.Cuerpo(tema.Claro, 670)), textoWebCorreo("correoNoExiste", p.tr)) {
		t.Error("el plan no dice lo contestado")
	}
	if len(plan.Pasos[0].Data) != 3 || plan.Pasos[0].Data["web"] != "https://exemple.fr" {
		t.Errorf("la comprobación cambió el plan: %+v", plan.Pasos[0].Data)
	}
}
