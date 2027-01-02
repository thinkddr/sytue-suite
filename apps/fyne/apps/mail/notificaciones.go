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
	if b.NotificarSistema == nil || b.baseSytueLista {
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
		cabecera := true
		for _, m := range ms {
			if m.ID == "" {
				continue
			}
			if b.avisadosSytue[m.ID] {
				cabecera = false
			}
			b.avisadosSytue[m.ID] = true
			if cabecera && !m.Has(api.MailFlagSeen) {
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
	// Comparte la consulta con el diálogo para respetar las cuentas que
	// se quiten o reconecten mientras el resumen va de camino.
	if !b.cargandoExternas {
		b.consultarExternas(true)
	}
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

// Cada entrada tiene su propio historial, incluso si dos proveedores devuelven
// el mismo identificador. Un cambio de dirección o de carpeta lo invalida.
type vigiliaBuzon struct {
	direccion, carpeta   string
	vistos               map[string]bool
	enCurso, actualizada bool
}

// La primera página es la autoridad. El total y los no leídos pueden quedarse
// iguales al entrar y salir un mensaje en la misma ronda. Un fallo de lectura
// conserva la última página confirmada para que la próxima ronda lo recupere.
func (b *Buzon) observarResumenExterno(resumen []api.ExternalMailAccountSummary) {
	if b.NotificarSistema == nil {
		return
	}
	activas := make(map[string]*vigiliaBuzon, len(resumen))
	for _, c := range resumen {
		if !c.Connected || !c.ServesMail() {
			continue
		}
		id := c.InstanceID
		v := b.externasBase[id]
		if v != nil && v.direccion != c.Address {
			v = nil
		}
		if c.State != api.ExternalMailOK {
			// Una caída temporal del proveedor no equivale a quitar la cuenta.
			if v != nil {
				activas[id] = v
			}
			continue
		}
		inbox, ok := carpetaEntradaExterna(c)
		if !ok {
			continue
		}
		if v == nil || v.carpeta != inbox.ID {
			v = &vigiliaBuzon{direccion: c.Address, carpeta: inbox.ID}
		}
		activas[id] = v
	}
	b.externasBase = activas
	for _, c := range resumen {
		if v := activas[c.InstanceID]; v != nil && c.State == api.ExternalMailOK {
			b.comprobarLlegadasExternas(c, v)
		}
	}
}

func (b *Buzon) comprobarLlegadasExternas(c api.ExternalMailAccountSummary, v *vigiliaBuzon) {
	if b.CorreoExterno == nil || v.enCurso {
		return
	}
	// Aprovecha la página ya recibida de la vista, nunca una petición
	// pendiente que aún puede fallar o cancelarse al cambiar de carpeta.
	if v.actualizada && !b.segundoPlano && b.enReposoExterno() && b.externa != nil && b.externa.Cuenta == c.InstanceID && b.externa.Carpeta == v.carpeta {
		v.actualizada = false
		return
	}
	v.actualizada = false
	v.enCurso = true
	pedir(b, func(ctx context.Context) (api.ExternalMailPage, error) {
		return b.CorreoExterno.MailMessages(ctx, c.InstanceID, v.carpeta, "", v.direccion)
	}, func(pg api.ExternalMailPage, err error) {
		v.enCurso = false
		if err != nil || b.externasBase[c.InstanceID] != v {
			return
		}
		actual, ok := b.cuentaExterna(c.InstanceID)
		if ok && actual.Connected && actual.Address == v.direccion {
			b.emitirAvisosExternos(c.InstanceID, v.carpeta, tituloCuentaExterna(c), v.llegadas(pg.Items))
		}
	})
}

// Las páginas llegan de más reciente a más antigua. Si se borró un correo,
// al final de la página puede asomar otro histórico que nunca habíamos visto.
// Solo son llegadas los nuevos que preceden al primer mensaje conocido.
func (v *vigiliaBuzon) llegadas(items []api.ExternalMailMessage) []api.ExternalMailMessage {
	avisar := v.vistos != nil
	if !avisar {
		v.vistos = map[string]bool{}
	}
	var nuevos []api.ExternalMailMessage
	for _, m := range items {
		if m.ID == "" {
			continue
		}
		if v.vistos[m.ID] {
			avisar = false
		}
		v.vistos[m.ID] = true
		if avisar && !m.Seen {
			nuevos = append(nuevos, m)
		}
	}
	podarVistos(v.vistos, items, func(m api.ExternalMailMessage) string { return m.ID })
	return nuevos
}

// La vista y la vigilia usan el mismo historial. La mezcla de varias cuentas
// nunca sirve de primera página, porque no necesariamente las muestra todas.
func (b *Buzon) notificarDePaginaExterna(v VistaExterna, ms []api.MailMessage) {
	base := b.externasBase[v.Cuenta]
	if b.NotificarSistema == nil || v.Mezclada() || base == nil || base.carpeta != v.Carpeta {
		return
	}
	items := make([]api.ExternalMailMessage, 0, len(ms))
	for _, m := range ms {
		o, ok := origenExterno(m.ID)
		if !ok || o.Cuenta != v.Cuenta || o.Carpeta != v.Carpeta {
			continue
		}
		ext := api.ExternalMailMessage{ID: o.ID, Subject: m.Subject, Snippet: m.Preview, Date: m.ReceivedAt.Format(time.RFC3339), Seen: m.Has(api.MailFlagSeen)}
		if m.From != "" || m.FromName != "" {
			ext.From = []api.ExternalMailAddress{{Name: m.FromName, Email: m.From}}
		}
		items = append(items, ext)
	}
	base.actualizada = true
	b.emitirAvisosExternos(v.Cuenta, v.Carpeta, base.direccion, base.llegadas(items))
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
			Clave:          escritorio.ClaveDeAviso("mail", "ext", cuenta, carpeta, msg.ID),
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
	if b.externa != nil && !b.externa.Mezclada() && b.externa.Cuenta == cuenta && b.externa.Carpeta == carpeta && b.P.Bandeja.Estado == Listo {
		b.abrirSobreExterno(sobre)
		return
	}
	b.avisoExterno = &sobre
	b.ElegirExterna(cuenta, carpeta)
}

func (b *Buzon) abrirSobreExterno(sobre api.MailMessage) {
	for _, c := range b.P.Bandeja.Conversaciones {
		if c.Ultimo.ID == sobre.ID {
			b.Abrir(c)
			return
		}
	}
	if cs := AgruparPorHilo([]Mensaje{MensajeDe(sobre)}); len(cs) > 0 {
		b.abrirConversacion(cs[0], []api.MailMessage{sobre})
	}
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
