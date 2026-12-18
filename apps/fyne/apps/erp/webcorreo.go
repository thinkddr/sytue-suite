// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Comprobar la web y el correo de un contacto
//
// Como «Comprobar en VIES» con el NIF (vies.go), para la web y los correos de un cliente o
// de un proveedor: los que propone Sytue AI al rellenar una ficha o en un plan, o los que
// escribe la persona. «Comprobar la web y el correo», debajo de la web de la ficha y en
// cada contacto nuevo del plan, dice si la web existe y contesta (y adónde lleva, y su
// título) y si el dominio de cada correo recibe correo. Lo contestado va AL LADO y no
// cambia ningún campo: nada es automático, y nada sale sin pulsar.
//
// Lo ofrece quien tenga con qué preguntar (Pantalla.ComprobarWebCorreo): Sytue Office, por
// el portero de red. Su valor cero es el de siempre: la ficha y el plan no lo enseñan.

// PlazoWebCorreo es lo que se espera a la web y al DNS, juntos.
const PlazoWebCorreo = 30 * time.Second

// FalloWebCorreo es por qué una web o un correo no pasa la comprobación, o no se pudo
// hacer, para decirlo en el idioma de la pantalla. Vacío: pasa.
type FalloWebCorreo string

// Los fallos de una comprobación.
const (
	// WebCorreoNoEsWeb: no tiene forma de dirección web.
	WebCorreoNoEsWeb FalloWebCorreo = "no_es_web"
	// WebCorreoNoEsCorreo: no tiene forma de dirección de correo.
	WebCorreoNoEsCorreo FalloWebCorreo = "no_es_correo"
	// WebCorreoNoExiste: su dominio no está en el DNS.
	WebCorreoNoExiste FalloWebCorreo = "no_existe"
	// WebCorreoCertificado: la web contesta con un certificado que no vale para ella.
	WebCorreoCertificado FalloWebCorreo = "certificado"
	// WebCorreoNoResponde: la web (o el DNS, en un correo) no contesta ahora.
	WebCorreoNoResponde FalloWebCorreo = "no_responde"
	// WebCorreoNoRecibe: el dominio del correo declara que no recibe correo.
	WebCorreoNoRecibe FalloWebCorreo = "no_recibe"
	// WebCorreoSinRed: no se llegó (sin conexión, o «Sin conexión» encendido).
	WebCorreoSinRed FalloWebCorreo = "sin_red"
)

// ComprobacionWeb es lo que contestó una web.
type ComprobacionWeb struct {
	// Pedida es la dirección comprobada; Final, adónde llevaron las redirecciones.
	Pedida, Final string
	// Estado es el código HTTP de la última respuesta; Titulo, el de la página.
	Estado int
	Titulo string
	Fallo  FalloWebCorreo
}

// ComprobacionCorreo es lo que dijo el DNS del dominio de un correo.
type ComprobacionCorreo struct {
	Correo string
	// Servidores son los de sus registros MX; vacío si recibe en el propio dominio.
	Servidores []string
	Fallo      FalloWebCorreo
}

// ComprobacionWebCorreo es la comprobación de un contacto: su web (nil si no tiene) y
// cada uno de sus correos, en el orden de los campos.
type ComprobacionWebCorreo struct {
	Web     *ComprobacionWeb
	Correos []ComprobacionCorreo
}

// EstadoWebCorreo es una comprobación: en marcha o lo que contestó.
type EstadoWebCorreo struct {
	// Web y Correos son lo que se preguntó: si los campos cambian, lo contestado ya no es
	// de ellos.
	Web         string
	Correos     []string
	Consultando bool
	Resultado   *ComprobacionWebCorreo
	// Vacio: se pulsó sin web ni correo.
	Vacio bool
}

// camposCorreo son los correos de un contacto que se comprueban.
var camposCorreo = []string{"correo", "email_facturas"}

// webCorreoDe son la web y los correos de un contacto, sin repetir ni vacíos.
func webCorreoDe(datos func(string) string) (web string, correos []string) {
	for _, c := range camposCorreo {
		if s := strings.TrimSpace(datos(c)); s != "" && !slices.ContainsFunc(correos, func(o string) bool { return strings.EqualFold(o, s) }) {
			correos = append(correos, s)
		}
	}
	return strings.TrimSpace(datos("web")), correos
}

// deEste dice si el estado es de la web y los correos que hay ahora.
func (e *EstadoWebCorreo) deEste(web string, correos []string) bool {
	return e != nil && strings.EqualFold(e.Web, web) && slices.EqualFunc(e.Correos, correos, strings.EqualFold)
}

// TextosWebCorreo son los textos de «Comprobar la web y el correo», que solo dice Sytue
// Office (es, en; los otros veinticuatro idiomas, en `traduccionesWebCorreo`,
// textos_webcorreo_idiomas.go).
var TextosWebCorreo = map[string][2]string{
	"comprobar":           {"Comprobar la web y el correo", "Check the website and email"},
	"pista":               {"Solo al pulsarlo: se abre la web, como en el navegador, y el DNS dice si el dominio de cada correo recibe correo (no si existe ese buzón).", "Only when you press it: the website is opened, as in a browser, and the DNS says whether each email’s domain receives mail (not whether that mailbox exists)."},
	"nada":                {"No hay web ni correo que comprobar.", "There is no website or email to check."},
	"webResponde":         {"La web responde", "The website responds"},
	"webLleva":            {"Lleva a %s", "Takes you to %s"},
	"webNoPagina":         {"La página no existe", "The page does not exist"},
	"webError":            {"La web responde con un error", "The website responds with an error"},
	"webNoExiste":         {"Esa web no existe", "That website does not exist"},
	"webCertificado":      {"La web no tiene un certificado válido", "The website does not have a valid certificate"},
	"webCertificadoTexto": {"El navegador tampoco la abriría sin avisar.", "A browser would not open it without a warning either."},
	"webNoResponde":       {"La web no responde", "The website is not responding"},
	"noEsWeb":             {"No parece una dirección web", "This does not look like a web address"},
	"noExisteTexto":       {"Su dominio no está en el DNS.", "Its domain is not in the DNS."},
	"correoRecibe":        {"El dominio recibe correo", "The domain receives email"},
	"correoServidor":      {"Su servidor de correo: %s", "Its mail server: %s"},
	"correoPropio":        {"Recibe en la dirección del propio dominio.", "It receives mail at the domain’s own address."},
	"correoNoRecibe":      {"El dominio no recibe correo", "The domain does not receive email"},
	"correoNoRecibeTexto": {"Declara en el DNS que no acepta correo.", "It declares in the DNS that it accepts no email."},
	"correoNoExiste":      {"Ese dominio no existe", "That domain does not exist"},
	"noEsCorreo":          {"No parece una dirección de correo", "This does not look like an email address"},
	"dnsNoResponde":       {"No se ha podido consultar el DNS", "The DNS could not be queried"},
	"pruebaMasTarde":      {"Prueba más tarde.", "Try again later."},
	"sinRed":              {"No se ha podido salir a internet", "Could not reach the internet"},
	"sinRedTexto":         {"Mira la conexión, y que «Sin conexión» no esté puesto en Ajustes.", "Check the connection, and that «Offline» is not on in Settings."},
}

func textoWebCorreo(clave string, tr *i18n.Translator) string {
	return i18n.Propios{Base: TextosWebCorreo, Traducciones: traduccionesWebCorreo}.En(tr.Locale(), clave)
}

// bloqueWebCorreo es «Comprobar la web y el correo» con su pista y, si ya se comprobaron
// esta web y estos correos, lo que contestaron.
func bloqueWebCorreo(tr *i18n.Translator, v tema.Variante, e *EstadoWebCorreo, web string, correos []string, alPulsar func(), ancho float32) (fyne.CanvasObject, float32) {
	p := &pila{}
	boton := ui.NuevoBoton(textoWebCorreo("comprobar", tr), func() {
		if alPulsar != nil {
			alPulsar()
		}
	}).Con(ui.Secundario, ui.TallaSM)
	actual := e.deEste(web, correos)
	boton.Cargando = actual && e.Consultando
	// No se apaga sin datos: la ficha no se repinta al teclear, y pulsarlo sin ellos lo dice.
	boton.Inerte = alPulsar == nil || boton.Cargando
	o, h := botonera([]pieza{piezaDe(boton, boton.MinSize())}, ancho)
	p.add(o, h, 0)
	pista := ui.NuevoParrafo(textoWebCorreo("pista", tr), tema.TextoXS, ui.Normal, "text-subtle", v)
	p.add(pista, ui.AltoParrafo(pista, ancho), HuecoUno)
	if !actual || e.Consultando {
		return p.objeto()
	}
	if e.Vacio {
		o, h := ayudaPeligro(textoWebCorreo("nada", tr), ancho)
		p.add(o, h, HuecoDos)
		return p.objeto()
	}
	if e.Resultado == nil {
		return p.objeto()
	}
	var avisos []*ui.AyudaEnLinea
	if w := e.Resultado.Web; w != nil {
		avisos = append(avisos, avisoWeb(tr, *w))
	}
	for _, c := range e.Resultado.Correos {
		avisos = append(avisos, avisoCorreo(tr, c))
	}
	for _, a := range avisos {
		p.add(a, ui.AltoAyudaEnLinea(a, ancho), HuecoDos)
	}
	return p.objeto()
}

// avisoWeb es lo que contestó la web: responde (con adónde lleva y su título), con un
// error, o por qué no se pudo.
func avisoWeb(tr *i18n.Translator, w ComprobacionWeb) *ui.AyudaEnLinea {
	t := func(clave string) string { return textoWebCorreo(clave, tr) }
	pedida := sinEsquema(w.Pedida)
	switch w.Fallo {
	case "":
	case WebCorreoNoEsWeb:
		return ui.NuevaAyudaEnLinea(pedida).ConTono(ui.AyudaPeligro).ConTitulo(t("noEsWeb"))
	case WebCorreoNoExiste:
		return ui.NuevaAyudaEnLinea(pedida + " — " + t("noExisteTexto")).ConTono(ui.AyudaPeligro).ConTitulo(t("webNoExiste"))
	case WebCorreoCertificado:
		return ui.NuevaAyudaEnLinea(pedida + " — " + t("webCertificadoTexto")).ConTono(ui.AyudaPeligro).ConTitulo(t("webCertificado"))
	case WebCorreoSinRed:
		return ui.NuevaAyudaEnLinea(t("sinRedTexto")).ConTono(ui.AyudaPeligro).ConTitulo(t("sinRed"))
	case WebCorreoNoResponde, WebCorreoNoEsCorreo, WebCorreoNoRecibe:
		return ui.NuevaAyudaEnLinea(pedida + " — " + t("pruebaMasTarde")).ConTono(ui.AyudaAviso).ConTitulo(t("webNoResponde"))
	}
	final := sinEsquema(w.Final)
	switch {
	case w.Estado == 404 || w.Estado == 410:
		return ui.NuevaAyudaEnLinea(fmt.Sprintf("%s (%d)", final, w.Estado)).ConTono(ui.AyudaAviso).ConTitulo(t("webNoPagina"))
	case w.Estado >= 400 && w.Estado != 401 && w.Estado != 403:
		return ui.NuevaAyudaEnLinea(fmt.Sprintf("%s (%d)", final, w.Estado)).ConTono(ui.AyudaAviso).ConTitulo(t("webError"))
	}
	texto := final
	if hostDe(w.Final) != hostDe(w.Pedida) {
		texto = fmt.Sprintf(t("webLleva"), final)
	}
	if w.Titulo != "" {
		texto += " — " + w.Titulo
	}
	return ui.NuevaAyudaEnLinea(texto).ConTono(ui.AyudaExito).ConTitulo(t("webResponde"))
}

// avisoCorreo es lo que dijo el DNS del dominio de un correo.
func avisoCorreo(tr *i18n.Translator, c ComprobacionCorreo) *ui.AyudaEnLinea {
	t := func(clave string) string { return textoWebCorreo(clave, tr) }
	switch c.Fallo {
	case "":
	case WebCorreoNoEsCorreo, WebCorreoNoEsWeb:
		return ui.NuevaAyudaEnLinea(c.Correo).ConTono(ui.AyudaPeligro).ConTitulo(t("noEsCorreo"))
	case WebCorreoNoExiste:
		return ui.NuevaAyudaEnLinea(c.Correo + " — " + t("noExisteTexto")).ConTono(ui.AyudaPeligro).ConTitulo(t("correoNoExiste"))
	case WebCorreoNoRecibe:
		return ui.NuevaAyudaEnLinea(c.Correo + " — " + t("correoNoRecibeTexto")).ConTono(ui.AyudaPeligro).ConTitulo(t("correoNoRecibe"))
	case WebCorreoSinRed:
		return ui.NuevaAyudaEnLinea(t("sinRedTexto")).ConTono(ui.AyudaPeligro).ConTitulo(t("sinRed"))
	case WebCorreoNoResponde, WebCorreoCertificado:
		return ui.NuevaAyudaEnLinea(c.Correo + " — " + t("pruebaMasTarde")).ConTono(ui.AyudaAviso).ConTitulo(t("dnsNoResponde"))
	}
	detalle := t("correoPropio")
	if len(c.Servidores) > 0 {
		detalle = fmt.Sprintf(t("correoServidor"), c.Servidores[0])
	}
	return ui.NuevaAyudaEnLinea(c.Correo + " — " + detalle).ConTono(ui.AyudaExito).ConTitulo(t("correoRecibe"))
}

// sinEsquema es la dirección como se escribe: sin «https://» ni la barra final sola.
func sinEsquema(s string) string {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	if strings.Count(s, "/") == 1 && strings.HasSuffix(s, "/") {
		s = strings.TrimSuffix(s, "/")
	}
	return s
}

// hostDe es el dominio de una dirección, sin «www.»: llevar de ejemplo.es a
// www.ejemplo.es no es llevar a otro sitio.
func hostDe(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// consultarWebCorreo comprueba web y correos y deja lo contestado en *e; `pintar` se llama
// al empezar y al acabar, en el hilo de la interfaz. `vigente` dice si lo que llega aún
// tiene dónde pintarse (la ficha sigue abierta, el plan es el mismo).
func (p *Pantalla) consultarWebCorreo(e **EstadoWebCorreo, web string, correos []string, vigente func() bool, pintar func()) {
	if p.ComprobarWebCorreo == nil || ((*e).deEste(web, correos) && (*e).Consultando) {
		return
	}
	if web == "" && len(correos) == 0 {
		*e = &EstadoWebCorreo{Vacio: true}
		pintar()
		return
	}
	*e = &EstadoWebCorreo{Web: web, Correos: correos, Consultando: true}
	pintar()
	comprobar := p.ComprobarWebCorreo
	p.fondo(func() {
		ctx, cancelar := context.WithTimeout(context.Background(), PlazoWebCorreo)
		defer cancelar()
		r := comprobar(ctx, web, correos)
		enHilo(func() {
			if !vigente() {
				return
			}
			*e = &EstadoWebCorreo{Web: web, Correos: correos, Resultado: &r}
			pintar()
		})
	})
}

// comprobarWebCorreoFicha es «Comprobar la web y el correo» en la ficha de un contacto.
func (p *Pantalla) comprobarWebCorreoFicha(f *Ficha) {
	web, correos := webCorreoDe(func(c string) string { return f.Valores[c] })
	p.consultarWebCorreo(&f.WebCorreo, web, correos, func() bool { return p.esta(f) }, p.Repintar)
}

// comprobarWebCorreoPaso es «Comprobar la web y el correo» en un contacto nuevo del plan
// de Sytue AI.
func (p *Pantalla) comprobarWebCorreoPaso(x *PanelIA, pintar func(), ref string) {
	if x.Plan == nil {
		return
	}
	for _, paso := range x.Plan.Pasos {
		if paso.Ref != ref || paso.Existente != nil {
			continue
		}
		if x.WebCorreo == nil {
			x.WebCorreo = map[string]*EstadoWebCorreo{}
		}
		plan, gen := x.Plan, x.Generacion
		e := x.WebCorreo[ref]
		web, correos := webCorreoDe(func(c string) string { return texto(paso.Data[c]) })
		p.consultarWebCorreo(&e, web, correos,
			func() bool { return x.Plan == plan && x.Generacion == gen },
			func() {
				if x.Plan == plan && x.Generacion == gen {
					x.WebCorreo[ref] = e
				}
				pintar()
			})
		return
	}
}
