// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Si el remitente es quien dice ser
//
// `lib/autenticacionRemitente.ts` de la web: lo que el MX comprobó al recibir el correo
// (SPF, DKIM y DMARC), dicho en una palabra y no en tres siglas. Los casos, comunes con la
// web, están en `testdata/remitente-verificado.json`.

// Autenticacion son los veredictos del sobre (`auth_spf`, `auth_dkim` y `auth_dmarc`);
// vacío, no se comprobó.
type Autenticacion struct {
	SPF, DKIM, DMARC string
}

// ResumenRemitente es lo que se le dice a quien lee.
type ResumenRemitente string

const (
	// SinResumen: no hay base para decir nada (correo propio, importado, o un dominio sin
	// política), y no se pinta nada.
	SinResumen ResumenRemitente = ""
	// RemitenteVerificado: DMARC pasa. Es lo único que prueba que el dominio del `From`
	// respondió por el mensaje: un SPF o un DKIM sueltos pueden ser de otro cualquiera.
	RemitenteVerificado ResumenRemitente = "verificado"
	// RemitenteDudoso: DMARC falla o, sin DMARC, SPF falla y nadie firmó con DKIM.
	RemitenteDudoso ResumenRemitente = "aviso"
)

// Resumen es `resumenRemitente`.
func (a Autenticacion) Resumen() ResumenRemitente {
	switch a.DMARC {
	case "pass":
		return RemitenteVerificado
	case "fail":
		return RemitenteDudoso
	}
	if (a.SPF == "fail" || a.SPF == "softfail") && (a.DKIM == "" || a.DKIM == "fail") {
		return RemitenteDudoso
	}
	return SinResumen
}

// Detalle es `detalleRemitente`: «SPF pass · DKIM fail · DMARC pass», solo lo comprobado.
func (a Autenticacion) Detalle() string {
	var partes []string
	for _, p := range [][2]string{{"SPF", a.SPF}, {"DKIM", a.DKIM}, {"DMARC", a.DMARC}} {
		if p[1] != "" {
			partes = append(partes, p[0]+" "+p[1])
		}
	}
	return strings.Join(partes, " · ")
}

// dominioDelRemitente es lo de detrás de la última arroba, que es de quien se duda.
func dominioDelRemitente(m Mensaje) string {
	if len(m.De) == 0 {
		return ""
	}
	correo := m.De[0].Correo
	return correo[strings.LastIndexByte(correo, '@')+1:]
}

// avisoRemitenteDudoso va antes del cuerpo: es lo que hay que leer ANTES de pulsar un
// enlace del mensaje.
func (t *TarjetaMensaje) avisoRemitenteDudoso() *ui.AyudaEnLinea {
	return ui.NuevaAyudaEnLinea(t.L.T.T("reader.senderWarning",
		i18n.Vars{"domain": dominioDelRemitente(t.Mensaje)})).ConTono(ui.AyudaAviso)
}

// tamanoVerificado es el escudo y el galón de 12, y altoVerificado la línea en la que va.
const tamanoVerificado float32 = 12

var altoVerificado = tema.TextoBase.Linea

// botonVerificado enseña u oculta el detalle: con el dedo no hay `title` que lo diga. Es una
// línea discreta: lo que hay que mirar es el aviso de cuando algo va mal.
func (t *TarjetaMensaje) botonVerificado() *enlaceSuave {
	galon := iconos.ChevronAbajo
	if t.verificacion {
		galon = iconos.ChevronArriba
	}
	rotulo := t.L.T.T("reader.senderVerified", nil)
	return nuevoEnlaceSuave(&enlaceSuave{
		texto: rotulo, tinta: "success-text", tamano: tamanoVerificado, alto: altoVerificado, galon: galon,
		glifo: iconos.Trazo(iconos.Escudo, tamanoVerificado, "success-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())),
	}, rotulo, t.alternarVerificacion)
}

// avisarRemitente pone lo que haya que decir del remitente; sin base para ello, nada.
func (t *TarjetaMensaje) avisarRemitente(a *avisosTarjeta, r ResumenRemitente) {
	switch r {
	case RemitenteVerificado:
		a.poner(t.botonVerificado(), func(float32) float32 { return altoVerificado }, true)
		if t.verificacion {
			a.ayuda(t.detalleVerificado())
		}
	case RemitenteDudoso:
		a.ayuda(t.avisoRemitenteDudoso())
	case SinResumen:
	}
}

// detalleVerificado es lo que se despliega: cuándo llegó y qué se comprobó.
func (t *TarjetaMensaje) detalleVerificado() *ui.AyudaEnLinea {
	return ui.NuevaAyudaEnLinea(t.Mensaje.Autenticacion.Detalle()).
		ConTono(ui.AyudaExito).ConTitulo(FechaLarga(t.L.Locale, t.Mensaje.Recibido))
}

func (t *TarjetaMensaje) alternarVerificacion() {
	t.verificacion = !t.verificacion
	t.Refresh()
	if t.L != nil {
		t.L.Refresh() // cambia el alto
	}
}

// ---- La insignia, junto a la dirección ----

// tallaInsignia es el escudo de 13, y huecoInsignia el `gap-1` con su palabra.
const (
	tallaInsignia float32 = 13
	huecoInsignia float32 = 1 * 0.25 * tema.Rem
)

// conInsignia dice si la cabecera lleva «Verificado»: desplegada, como en la web.
func (t *TarjetaMensaje) conInsignia() bool {
	return t.Expandida && t.Mensaje.Autenticacion.Resumen() == RemitenteVerificado
}

// pintarInsignia pone el escudo y su palabra, que en el teléfono se queda en el escudo
// (`max-sm:sr-only`).
func (r *tarjetaRenderer) pintarInsignia(v tema.Variante) {
	hay := r.t.conInsignia()
	r.escudo.Tenir("success-text", v)
	r.escudo.Ver(hay)
	r.verificado.Text, r.verificado.Color = r.t.L.T.T("reader.senderVerified", nil), tema.Color("success-text", v)
	verlo(r.verificado, hay && !r.t.plana())
}

// anchoInsignia es lo que se le quita a la dirección, con el `gap-2` que las separa.
func (r *tarjetaRenderer) anchoInsignia() float32 {
	if !r.t.conInsignia() {
		return 0
	}
	ancho := tema.Espacio(2) + tallaInsignia
	if !r.t.plana() {
		ancho += huecoInsignia + ui.Medir(r.verificado.Text, tema.TextoXS, ui.Medio).Width
	}
	return ancho
}

// colocarInsignia la pone detrás de la dirección, centrada en su línea.
func (r *tarjetaRenderer) colocarInsignia(x, y float32) {
	if !r.t.conInsignia() {
		return
	}
	verlo(r.verificado, !r.t.plana()) // sin lienzo todavía, Refresh lo da por un teléfono
	x += tema.Espacio(2)
	r.escudo.Colocar(x, y+(tema.TextoXS.Linea-tallaInsignia)/2, tallaInsignia)
	ui.ColocarTexto(r.verificado, tema.TextoXS, x+tallaInsignia+huecoInsignia, y)
}

func (r *tarjetaRenderer) objetosInsignia() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.escudo.Objeto(), r.verificado}
}
