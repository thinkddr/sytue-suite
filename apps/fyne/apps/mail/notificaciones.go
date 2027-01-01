// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Avisos nativos de correo nuevo (Sytue en bóveda y cuentas externas)
//
// En la edición con bóveda privada el servidor no conoce el remitente ni el asunto
// (services/mail/internal/delivery/private_ingress.go), así que no manda avisos al Hub;
// y los buzones externos (Gmail, Outlook, Yahoo, iCloud, IMAP, POP3) viven en su
// proveedor, fuera del Hub. Este fichero vigila ambos orígenes desde el buzón y entrega
// los avisos ya traducidos a `Buzon.NotificarSistema` para que salgan en el SO nativo
// (Linux, macOS, Windows, Android e iOS).

const (
	// VigiliaExternaFondo es cada cuánto se consulta el resumen de cuentas externas con
	// la app en segundo plano: suficiente para avisar al sistema sin despertar al
	// proveedor innecesariamente.
	VigiliaExternaFondo = 60 * time.Second
	// maxAvisosIndividuales agrupa las ráfagas grandes en un solo aviso del sistema
	// (mismo criterio que `local/correo/entreapps.go`).
	maxAvisosIndividuales = 3
	// topeAvisados evita que los mapas de mensajes ya vistos crezcan sin límite en una
	// sesión muy larga.
	topeAvisados = 2000
)

// AvisoCorreo es un correo nuevo listo para anunciar en el sistema operativo.
type AvisoCorreo struct {
	// Clave identifica el aviso ante el sistema (sustituye/evita duplicados).
	Clave string
	// Titulo y Cuerpo son los textos ya traducidos al idioma del buzón.
	Titulo, Cuerpo string
	// HiloID es la conversación de Sytue a abrir al pulsar; vacío en avisos agrupados
	// o de cuentas externas.
	HiloID string
	// CuentaExterna, CarpetaExterna y MensajeID señalan el mensaje de una cuenta
	// externa a abrir al pulsar; vacíos en correo de Sytue.
	CuentaExterna, CarpetaExterna, MensajeID string
	// AlAbrir abre la conversación o la bandeja correspondiente (hilo de la interfaz).
	AlAbrir func()
}

// ConNotificacionesSistema registra el canal hacia el sistema operativo y, si el buzón
// ya está arrancado, pone en marcha la base de Sytue y la vigilia de cuentas externas.
func (b *Buzon) ConNotificacionesSistema(f func(AvisoCorreo)) *Buzon {
	b.NotificarSistema = f
	if f == nil {
		b.pararVigiliaExternas()
		return b
	}
	if b.ctx != nil && b.ctx.Err() == nil {
		if !b.baseSytueLista && len(b.carpetas) > 0 {
			b.iniciarBaseSytue()
		}
		if b.CorreoExterno != nil && b.pararVigiliaExterna == nil {
			b.programarVigiliaExterna()
		}
	}
	return b
}

func (b *Buzon) resetearAvisosCorreo() {
	b.pararVigiliaExternas()
	b.avisadosSytue = nil
	b.baseSytueLista = false
	b.pidiendoBaseSytue = false
	b.externasBase = nil
	b.externasCarpetaBase = nil
	b.externasAvisadas = nil
	b.externasEnCurso = nil
}

func (b *Buzon) pararVigiliaExternas() {
	if b.pararVigiliaExterna != nil {
		b.pararVigiliaExterna()
		b.pararVigiliaExterna = nil
	}
}

// ---- Correo privado de Sytue (bóveda) ----

// iniciarBaseSytue apunta los correos ya presentes en Recibidos al arrancar para no
// anunciar el buzón histórico como correo recién llegado.
func (b *Buzon) iniciarBaseSytue() {
	if b.NotificarSistema == nil || b.baseSytueLista || b.pidiendoBaseSytue || b.S == nil || b.ctx == nil || b.ctx.Err() != nil {
		return
	}
	inbox, ok := b.carpetaDeRol("inbox")
	if !ok {
		return
	}
	if b.externa == nil && b.compartido == nil && b.carpetaID == inbox.ID && b.hayLista() {
		b.registrarBaseSytue(inbox.ID, b.mensajes)
		return
	}
	b.pidiendoBaseSytue = true
	pedir(b, func(ctx context.Context) ([]api.MailMessage, error) {
		ms, _, err := b.S.Messages(ctx, inbox.ID, "", PorPagina)
		return ms, err
	}, func(ms []api.MailMessage, err error) {
		b.pidiendoBaseSytue = false
		if err != nil {
			return
		}
		b.registrarBaseSytue(inbox.ID, ms)
	})
}

func (b *Buzon) registrarBaseSytue(carpeta string, ms []api.MailMessage) {
	if b.NotificarSistema == nil {
		return
	}
	inbox, ok := b.carpetaDeRol("inbox")
	if !ok || carpeta != inbox.ID {
		return
	}
	if b.avisadosSytue == nil {
		b.avisadosSytue = map[string]bool{}
	}
	for _, m := range ms {
		if m.ID != "" {
			b.avisadosSytue[m.ID] = true
		}
	}
	b.baseSytueLista = true
}

// ComprobarLlegadasPrivadas revisa la Entrada del buzón de Sytue tras recibir correo
// descifrado en la bóveda y anuncia en el SO los mensajes nuevos sin leer, incluso si
// la app está en segundo plano o mostrando otra carpeta o una cuenta externa.
func (b *Buzon) ComprobarLlegadasPrivadas() {
	if b.NotificarSistema == nil || b.S == nil || b.ctx == nil || b.ctx.Err() != nil {
		return
	}
	inbox, ok := b.carpetaDeRol("inbox")
	if !ok {
		return
	}
	b.refrescarContadores()
	pedir(b, func(ctx context.Context) ([]api.MailMessage, error) {
		ms, _, err := b.S.Messages(ctx, inbox.ID, "", PorPagina)
		return ms, err
	}, func(ms []api.MailMessage, err error) {
		if err != nil {
			return
		}
		if !b.baseSytueLista {
			b.registrarBaseSytue(inbox.ID, ms)
			return
		}
		if b.avisadosSytue == nil {
			b.avisadosSytue = map[string]bool{}
		}
		var nuevos []api.MailMessage
		for _, m := range ms {
			if m.ID == "" {
				continue
			}
			ya := b.avisadosSytue[m.ID]
			b.avisadosSytue[m.ID] = true
			if !ya && !m.Has(api.MailFlagSeen) {
				nuevos = append(nuevos, m)
			}
		}
		podarVistos(b.avisadosSytue, ms, func(m api.MailMessage) string { return m.ID })
		if len(nuevos) > 0 {
			b.emitirAvisosSytue(nuevos)
		}
	})
}

func (b *Buzon) emitirAvisosSytue(nuevos []api.MailMessage) {
	if b.NotificarSistema == nil || len(nuevos) == 0 {
		return
	}
	if len(nuevos) > maxAvisosIndividuales {
		b.NotificarSistema(AvisoCorreo{
			Clave:  escritorio.ClaveDeAviso("mail", "sytue-lote"),
			Titulo: b.P.T.T("notifications.mailUnread", i18n.Vars{"count": len(nuevos)}),
			Cuerpo: cmp.Or(b.principal, "Sytue Mail"),
			AlAbrir: func() {
				if inbox, ok := b.carpetaDeRol("inbox"); ok {
					b.verCarpeta(inbox)
				}
			},
		})
		return
	}
	for _, m := range nuevos {
		hilo := cmp.Or(m.ThreadID, m.ID)
		de := cmp.Or(strings.TrimSpace(m.FromName), strings.TrimSpace(m.From), b.P.T.T("reader.unknownSender", nil))
		asunto := cmp.Or(strings.TrimSpace(m.Subject), b.P.T.T("common.noSubject", nil))
		b.NotificarSistema(AvisoCorreo{
			Clave:  escritorio.ClaveDeAviso("mail", "sytue-"+m.ID),
			Titulo: b.P.T.T("notifications.kind.mail.message.received", i18n.Vars{"from": de}),
			Cuerpo: asunto,
			HiloID: hilo,
			AlAbrir: func() {
				b.AbrirHilo(hilo)
			},
		})
	}
}

// ---- Buzones externos (Gmail, Outlook, Yahoo, iCloud, IMAP, POP3) ----

// programarVigiliaExterna arma la comprobación periódica del resumen de cuentas externas
// para emitir avisos nativos aunque no esté abierta ninguna carpeta externa o la ventana
// esté en segundo plano.
func (b *Buzon) programarVigiliaExterna() {
	b.pararVigiliaExternas()
	if b.NotificarSistema == nil || b.CorreoExterno == nil || b.ctx == nil || b.ctx.Err() != nil {
		return
	}
	intervalo := RefrescoExterno
	if b.segundoPlano {
		intervalo = VigiliaExternaFondo
	}
	b.pararVigiliaExterna = b.Esperar(intervalo, b.vueltaVigiliaExterna)
}

func (b *Buzon) vueltaVigiliaExterna() {
	b.pararVigiliaExterna = nil
	if b.NotificarSistema == nil || b.CorreoExterno == nil || b.ctx == nil || b.ctx.Err() != nil {
		return
	}
	pedir(b, b.CorreoExterno.MailSummary, func(v []api.ExternalMailAccountSummary, err error) {
		if err == nil {
			b.resumenExternas = v
			b.P.Menu.EstadoExternas = Listo
			b.ponerArbol()
			b.observarResumenExterno(v, true)
			if !b.segundoPlano {
				b.P.Refrescar()
			}
		}
		b.programarVigiliaExterna()
	})
}

func carpetaEntradaExterna(c api.ExternalMailAccountSummary) (api.ExternalMailFolder, bool) {
	i := slices.IndexFunc(c.Folders, func(f api.ExternalMailFolder) bool { return f.Role == "inbox" })
	if i < 0 {
		return api.ExternalMailFolder{}, false
	}
	return c.Folders[i], true
}

func tituloCuentaExterna(c api.ExternalMailAccountSummary) string {
	return cmp.Or(strings.TrimSpace(c.Address), strings.TrimSpace(c.Name), api.MailProviderNames[c.Provider])
}

// observarResumenExterno actualiza la línea base de no leídos de cada cuenta externa y,
// cuando `puedeAvisar` es cierto y sube el contador de alguna Entrada, lee su primera
// página para avisar al sistema operativo de los mensajes recién llegados.
func (b *Buzon) observarResumenExterno(resumen []api.ExternalMailAccountSummary, puedeAvisar bool) {
	if b.NotificarSistema == nil {
		return
	}
	if b.externasBase == nil {
		b.externasBase = map[string]int{}
	}
	activas := make(map[string]bool, len(resumen))
	for _, c := range resumen {
		activas[c.InstanceID] = true
		if !c.Connected || c.State != api.ExternalMailOK {
			continue
		}
		inbox, ok := carpetaEntradaExterna(c)
		if !ok {
			continue
		}
		noLeidos := int(inbox.Unread)
		antes, vista := b.externasBase[c.InstanceID]
		b.externasBase[c.InstanceID] = noLeidos
		if !vista {
			continue // primera vez que se ve la cuenta: solo fijar base, sin ráfaga inicial
		}
		if puedeAvisar && noLeidos > antes {
			b.comprobarLlegadasExternas(c, inbox.ID, noLeidos-antes)
		}
	}
	for id := range b.externasBase {
		if !activas[id] {
			delete(b.externasBase, id)
			delete(b.externasCarpetaBase, id)
		}
	}
}

func (b *Buzon) comprobarLlegadasExternas(c api.ExternalMailAccountSummary, carpeta string, delta int) {
	if b.CorreoExterno == nil || b.NotificarSistema == nil {
		return
	}
	if b.externasEnCurso == nil {
		b.externasEnCurso = map[string]bool{}
	}
	if b.externasEnCurso[c.InstanceID] {
		return
	}
	b.externasEnCurso[c.InstanceID] = true
	dir := c.Address
	titulo := tituloCuentaExterna(c)
	pedir(b, func(ctx context.Context) (api.ExternalMailPage, error) {
		return b.CorreoExterno.MailMessages(ctx, c.InstanceID, carpeta, "", dir)
	}, func(pg api.ExternalMailPage, err error) {
		delete(b.externasEnCurso, c.InstanceID)
		if err != nil {
			return
		}
		b.procesarLlegadasExternas(c.InstanceID, carpeta, titulo, pg.Items, delta)
	})
}

func claveExternaAviso(cuenta, id string) string { return cuenta + "\x00" + id }

func (b *Buzon) procesarLlegadasExternas(cuenta, carpeta, tituloCuenta string, items []api.ExternalMailMessage, delta int) {
	if b.NotificarSistema == nil {
		return
	}
	if b.externasAvisadas == nil {
		b.externasAvisadas = map[string]bool{}
	}
	if b.externasCarpetaBase == nil {
		b.externasCarpetaBase = map[string]bool{}
	}
	baseLista := b.externasCarpetaBase[cuenta]
	var nuevos []api.ExternalMailMessage
	for _, m := range items {
		if m.ID == "" {
			continue
		}
		k := claveExternaAviso(cuenta, m.ID)
		ya := b.externasAvisadas[k]
		b.externasAvisadas[k] = true
		if !ya && !m.Seen {
			nuevos = append(nuevos, m)
		}
	}
	b.externasCarpetaBase[cuenta] = true
	podarVistos(b.externasAvisadas, items, func(m api.ExternalMailMessage) string { return claveExternaAviso(cuenta, m.ID) })
	if !baseLista {
		if delta <= 0 {
			return
		}
		if len(nuevos) > delta {
			nuevos = nuevos[:delta]
		}
	}
	if len(nuevos) > 0 {
		b.emitirAvisosExternos(cuenta, carpeta, tituloCuenta, nuevos)
	}
}

// registrarBaseExterna siembra los mensajes ya cargados al abrir una Entrada externa o
// el buzón unificado de entrada para evitar avisos repetidos.
func (b *Buzon) registrarBaseExterna(v VistaExterna, ms []api.MailMessage) {
	if b.NotificarSistema == nil || !b.vistaEsEntradaExterna(v) {
		return
	}
	if b.externasAvisadas == nil {
		b.externasAvisadas = map[string]bool{}
	}
	if b.externasCarpetaBase == nil {
		b.externasCarpetaBase = map[string]bool{}
	}
	for _, m := range ms {
		if o, ok := origenExterno(m.ID); ok {
			b.externasAvisadas[claveExternaAviso(o.Cuenta, o.ID)] = true
			b.externasCarpetaBase[o.Cuenta] = true
		}
	}
	if !v.Mezclada() && v.Cuenta != "" {
		b.externasCarpetaBase[v.Cuenta] = true
	}
}

// notificarDePaginaExterna detecta correos nuevos al refrescar cada 30 s una Entrada
// externa o el buzón unificado, incluso si otro correo se leyó en otro dispositivo y el
// total de no leídos no subió.
func (b *Buzon) notificarDePaginaExterna(v VistaExterna, ms []api.MailMessage) {
	if b.NotificarSistema == nil || !b.vistaEsEntradaExterna(v) {
		return
	}
	if b.externasAvisadas == nil {
		b.externasAvisadas = map[string]bool{}
	}
	if b.externasCarpetaBase == nil {
		b.externasCarpetaBase = map[string]bool{}
	}
	type grupo struct {
		carpeta string
		items   []api.ExternalMailMessage
	}
	porCuenta := map[string]*grupo{}
	var orden []string
	for _, m := range ms {
		o, ok := origenExterno(m.ID)
		if !ok {
			continue
		}
		k := claveExternaAviso(o.Cuenta, o.ID)
		ya := b.externasAvisadas[k]
		b.externasAvisadas[k] = true
		if !b.externasCarpetaBase[o.Cuenta] || ya || m.Has(api.MailFlagSeen) {
			continue
		}
		g := porCuenta[o.Cuenta]
		if g == nil {
			g = &grupo{carpeta: o.Carpeta}
			porCuenta[o.Cuenta] = g
			orden = append(orden, o.Cuenta)
		}
		ext := api.ExternalMailMessage{ID: o.ID, Subject: m.Subject, Snippet: m.Preview, Date: m.ReceivedAt.Format(time.RFC3339)}
		if m.From != "" || m.FromName != "" {
			ext.From = []api.ExternalMailAddress{{Name: m.FromName, Email: m.From}}
		}
		g.items = append(g.items, ext)
	}
	for _, cuenta := range orden {
		g := porCuenta[cuenta]
		titulo := cuenta
		if a, ok := b.cuentaExterna(cuenta); ok {
			titulo = cmp.Or(strings.TrimSpace(a.Address), strings.TrimSpace(a.Name), api.MailProviderNames[a.Provider])
		}
		b.emitirAvisosExternos(cuenta, g.carpeta, titulo, g.items)
	}
}

func (b *Buzon) vistaEsEntradaExterna(v VistaExterna) bool {
	if v.Mezclada() {
		return v.Unificado == "inbox"
	}
	if f, ok := b.carpetaExterna(v.Cuenta, func(f api.ExternalMailFolder) bool { return f.ID == v.Carpeta }); ok {
		return f.Role == "inbox"
	}
	return false
}

func (b *Buzon) emitirAvisosExternos(cuenta, carpeta, tituloCuenta string, nuevos []api.ExternalMailMessage) {
	if b.NotificarSistema == nil || len(nuevos) == 0 {
		return
	}
	if len(nuevos) > maxAvisosIndividuales {
		b.NotificarSistema(AvisoCorreo{
			Clave:          escritorio.ClaveDeAviso("mail", "ext-lote-"+cuenta),
			Titulo:         b.P.T.T("notifications.mailUnread", i18n.Vars{"count": len(nuevos)}),
			Cuerpo:         cmp.Or(tituloCuenta, cuenta),
			CuentaExterna:  cuenta,
			CarpetaExterna: carpeta,
			AlAbrir: func() {
				b.ElegirExterna(cuenta, carpeta)
			},
		})
		return
	}
	for _, m := range nuevos {
		msg := m
		de := ""
		if len(msg.From) > 0 {
			de = cmp.Or(strings.TrimSpace(msg.From[0].Name), strings.TrimSpace(msg.From[0].Email))
		}
		de = cmp.Or(de, b.P.T.T("reader.unknownSender", nil))
		asunto := cmp.Or(strings.TrimSpace(msg.Subject), b.P.T.T("common.noSubject", nil))
		cuerpo := asunto
		if tituloCuenta != "" {
			cuerpo = asunto + " · " + tituloCuenta
		}
		b.NotificarSistema(AvisoCorreo{
			Clave:          escritorio.ClaveDeAviso("mail", "ext-"+cuenta+"-"+msg.ID),
			Titulo:         b.P.T.T("notifications.kind.mail.message.received", i18n.Vars{"from": de}),
			Cuerpo:         cuerpo,
			CuentaExterna:  cuenta,
			CarpetaExterna: carpeta,
			MensajeID:      msg.ID,
			AlAbrir: func() {
				b.AbrirMensajeExterno(cuenta, carpeta, msg)
			},
		})
	}
}

// AbrirMensajeExterno abre la carpeta de una cuenta externa y el mensaje señalado (p. ej.
// al pulsar un aviso del sistema operativo).
func (b *Buzon) AbrirMensajeExterno(cuenta, carpeta string, m api.ExternalMailMessage) {
	b.dejarAjustes()
	sobre := sobreExterno(cuenta, carpeta, m)
	id := sobre.ID
	if b.externa != nil && !b.externa.Mezclada() && b.externa.Cuenta == cuenta && b.externa.Carpeta == carpeta && b.P.Bandeja.Estado == Listo {
		for _, c := range b.P.Bandeja.Conversaciones {
			if c.HiloID == id || c.Ultimo.ID == id {
				b.Abrir(c)
				return
			}
		}
		if cs := AgruparPorHilo([]Mensaje{MensajeDe(sobre)}); len(cs) > 0 {
			b.Abrir(cs[0])
		}
		return
	}
	b.hiloPedido = id
	b.ElegirExterna(cuenta, carpeta)
}

func podarVistos[T any](vistos map[string]bool, recientes []T, clave func(T) string) {
	if len(vistos) <= topeAvisados {
		return
	}
	mantener := make(map[string]bool, len(recientes))
	for _, x := range recientes {
		if k := clave(x); k != "" {
			mantener[k] = true
		}
	}
	for k := range vistos {
		if !mantener[k] {
			delete(vistos, k)
		}
	}
}
