// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/blobs"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/mime"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// causaDelAviso es por qué se avisa a quien escribió. De ella sale lo que lee
// (ADR 0087, decisión D23: el texto depende del motivo) y lo que dice la parte del
// aviso que leen los programas (RFC 3464: «Action» y «Status»).
type causaDelAviso int

const (
	// avisoRechazo: el servidor de destino lo rechazó para siempre (5xx), o falló
	// algo que no se arregla reintentando (el .eml ya no está).
	avisoRechazo causaDelAviso = iota
	// avisoPlazo: el destino lo fue aplazando (4xx), o no contestaba, hasta que se
	// acabó el plazo de reintentos (QUEUE_RETRY_WINDOW) o el tope de intentos.
	avisoPlazo
	// avisoBovedaDestino: como avisoPlazo, pero quien lo iba a recibir tiene su
	// correo en esta instalación y nuestro MX lo aplazaba porque espera a pasarlo a
	// la bóveda (450 4.2.1, Inbound.Aplazar).
	avisoBovedaDestino
	// avisoBovedaRemitente: quien escribió pasó su correo a la bóveda antes de que
	// se entregara (QueueWorker.CerrarAntesDeLaBoveda).
	avisoBovedaRemitente
	// avisoEnvenenado: la entrega se quedó a medias QUEUE_MAX_RECOVERIES veces; lo
	// más probable es que el mensaje tumbe el proceso (decisión D24).
	avisoEnvenenado
	// avisoRetraso: todavía no se ha entregado y se sigue intentando («Action:
	// delayed», decisión D22). Es el único aviso que no cierra la fila.
	avisoRetraso
)

// aviso es lo que se le cuenta a quien escribió de las direcciones de
// OutboundMessage.Recipients y de las de sus filas hermanas (otras).
type aviso struct {
	causa causaDelAviso
	// motivo es lo que pasó, tal cual queda en last_error: lo que contestó el destino
	// o lo que falló aquí. Va en el cuerpo, en «Motivo:» (motivoParaLeer).
	motivo string
	// respuestas es lo que el destino contestó a cada dirección, si se sabe. De ahí
	// salen el Status y el Diagnostic-Code de cada una.
	respuestas []RechazoRCPT
	// hasta es hasta cuándo se seguirá intentando (solo avisoRetraso).
	hasta time.Time
	// otras son las demás filas del mismo mensaje que entran en este aviso: un
	// mensaje a varios dominios da un aviso, no uno por dominio. En uno de retraso,
	// las que también siguen aplazadas (H4, Store.ReservarAvisoDeRetraso); en uno de
	// no entrega, las que rebotaron por lo mismo (Store.Rebotar). De cada una, sus
	// direcciones, su last_error, sus intentos y el final del último.
	otras []domain.OutboundMessage
	// rechazoDelDestino: en un avisoRechazo, lo rechazó el servidor de destino
	// aunque sus respuestas ya no estén (la fila esperó para avisar con una hermana,
	// y de la espera solo queda last_error). Sin él, el texto sería el de un fallo
	// nuestro (algunaRespuestaSMTP).
	rechazoDelDestino bool
	// boveda son las direcciones cuyo correo espera a pasar a la bóveda (solo
	// avisoRetraso): se le dice a quien escribió, que puede avisarles a tiempo.
	boveda []string
	// recuperaciones son las veces que la entrega se quedó a medias (avisoEnvenenado).
	recuperaciones int
	// idioma es el de la cuenta que envió (accounts.locale), en el que se escribe el
	// aviso. Vacío: castellano (lengua).
	idioma i18n.Locale
}

// conLaMismaRespuesta es lo que contestó el destino cuando contestó lo mismo a
// todos (un fallo de la conversación entera, no de un RCPT).
func conLaMismaRespuesta(destinatarios []string, err error) []RechazoRCPT {
	out := make([]RechazoRCPT, 0, len(destinatarios))
	for _, d := range destinatarios {
		out = append(out, RechazoRCPT{Destinatario: d, Err: err})
	}
	return out
}

// respuestasDe es lo que el destino contestó a cada destinatario, sacado del error
// de un intento: la de cada uno si no aceptó a ninguno (NingunoAceptado), y si no,
// la misma para todos.
func respuestasDe(destinatarios []string, err error) []RechazoRCPT {
	if ninguno, ok := errors.AsType[*NingunoAceptado](err); ok {
		return ninguno.Respuestas
	}
	return conLaMismaRespuesta(destinatarios, err)
}

// bounce cierra una unidad de salida que NO se va a entregar: la marca en la cola
// y AVISA a quien la escribió.
//
// El aviso es la mitad que faltaba. Hasta ahora un mensaje que agotaba reintentos
// —o que el destino rechazaba con un 5xx— solo cambiaba de estado en una tabla:
// sin correo de vuelta, sin nada en la interfaz y sin más rastro que una línea de
// log que nadie mira. Desde la silla de quien escribe, «enviar» y no enviarse
// nunca son indistinguibles, que es el peor fallo posible en un correo: uno cree
// que la otra parte lo tiene.
//
// Se entrega en la BANDEJA del remitente, como hace cualquier servidor con el
// mailer-daemon, y por el mismo camino que un correo de fuera: blob en S3 + sobre
// en PostgreSQL. Reusar ese camino es lo que hace que salga en la lista, en la
// búsqueda, en el hilo y en el móvil sin tocar ni una línea más.
//
// Si no se ha podido apuntar el rebote, no se avisa, como en diferir: la fila sigue
// en 'sending', el barrido la recoge y la cierra entonces, con su aviso. Avisar ya
// daba dos avisos del mismo rebote; y con una fila envenenada cuyo cierre fallara
// siempre, uno cada media hora, sin fin.
//
// UN AVISO POR MENSAJE (D22). La cola tiene una fila por mensaje y dominio de
// destino; al cerrarla (Store.Rebotar), la fila se lleva en su aviso a las hermanas
// que rebotaron por lo mismo y esperaban, o espera ella si una hermana se está
// entregando, o se va a intentar antes de un minuto, y puede rebotar también.
// Quedan, si no es nil, son los destinatarios
// que de verdad no lo recibieron, si no son todos los de la fila.
func (q *QueueWorker) bounce(ctx context.Context, it domain.OutboundMessage, quedan []string, a aviso) {
	r, err := q.cola.Rebotar(ctx, it, quedan, a.motivo, claveDelRebote(a), esperaDelRebote)
	if err != nil {
		q.logger.Error("queue: marcar rebotado", "id", it.ID, "motivo", a.motivo, "error", err)
		return
	}
	switch r.Resultado {
	case store.ReboteEspera:
		q.logger.Info("queue: el rebote espera a una hermana que se está entregando o se va a intentar ya, para avisar de las dos en uno", "id", it.ID, "tenant", it.Tenant)
		return
	case store.ReboteYaAvisado:
		return
	case store.ReboteAvisa:
	}
	if quedan != nil {
		it.Recipients = quedan
	}
	a.otras = r.Hermanas
	if err := q.avisar(ctx, it, a); err != nil {
		// Best-effort: la cola ya está cerrada y reintentar el aviso duplicaría el
		// correo. Se registra con el motivo original para no perderlo del todo.
		q.logger.Error("queue: avisar del rebote", "id", it.ID, "filas", len(r.Hermanas)+1, "motivo", a.motivo, "error", err)
	}
}

// causasDelRebote son las claves con que una fila guarda por qué rebotó mientras
// espera para avisar (bounce_pending, migración 0051), y lo que cada una dice del
// aviso. Solo se juntan en un aviso las filas con la misma.
var causasDelRebote = []struct {
	clave      string
	causa      causaDelAviso
	delDestino bool
}{
	{"rechazo", avisoRechazo, true},
	{"fallo", avisoRechazo, false},
	{"plazo", avisoPlazo, false},
	{"boveda_destino", avisoBovedaDestino, false},
	{"boveda_remitente", avisoBovedaRemitente, false},
	{"envenenado", avisoEnvenenado, false},
}

// claveDelRebote es la clave de causasDelRebote de un aviso de no entrega. Un
// rechazo es del destino si contestó (algunaRespuestaSMTP) o si ya lo era al
// esperar; si no, es un fallo nuestro (el .eml que ya no está), y su texto es otro.
func claveDelRebote(a aviso) string {
	delDestino := a.causa == avisoRechazo && (a.rechazoDelDestino || algunaRespuestaSMTP(a.respuestas))
	for _, c := range causasDelRebote {
		if c.causa == a.causa && c.delDestino == delDestino {
			return c.clave
		}
	}
	return "fallo"
}

// avisoPendiente es el aviso de una fila que ya rebotó y esperaba para avisar: por
// qué rebotó (su bounce_pending), y como motivo, lo que quedó en last_error al
// esperar. Lo que contestó el destino a cada dirección ya no está; está su texto.
// Una clave que no se conoce se avisa como un fallo, que es lo que menos promete.
func avisoPendiente(it domain.OutboundMessage) aviso {
	a := aviso{causa: avisoRechazo, motivo: it.LastError, recuperaciones: it.Recoveries}
	for _, c := range causasDelRebote {
		if c.clave == it.BouncePending {
			a.causa, a.rechazoDelDestino = c.causa, c.delDestino
			break
		}
	}
	return a
}

// remitenteVacio: el mensaje salió con remitente de sobre vacío (MAIL FROM:<>),
// que es como salen los avisos de entrega. A esos no se les avisa de nada (RFC
// 5321 §4.5.5): un aviso de un aviso es como empiezan los bucles entre servidores.
func remitenteVacio(from string) bool {
	return strings.Trim(strings.TrimSpace(from), "<>") == ""
}

// notifySender entrega el aviso en la bandeja de quien envió.
//
// NO SALE NUNCA POR SMTP. El aviso se deja en la Entrada de la cuenta del
// remitente, que tiene que ser de esta instalación (LookupAddress); si no lo es, no
// hay aviso. Así no hay retrodispersión posible, ni siquiera si un día entrara en
// la cola un mensaje con un remitente ajeno: un aviso a una dirección de fuera es
// justo lo que un spammer usa para rebotar su correo a quien suplanta. Hoy no
// pasa, porque a la cola solo llega lo que envía una cuenta autenticada (el MSA y
// JMAP exigen que el remitente sea suyo) o lo que se envía en su nombre (la
// respuesta de vacaciones).
//
// Tampoco se avisa de una respuesta automática (AutoSubmitted, la de vacaciones): la
// manda Sytue en nombre de la cuenta, y un «No se ha podido entregar» de algo que no
// escribió solo le llena la Entrada cada vez que le escribe una dirección que no existe.
func (q *QueueWorker) notifySender(ctx context.Context, it domain.OutboundMessage, a aviso) error {
	if remitenteVacio(it.From) || it.AutoSubmitted {
		return nil
	}
	// El remitente del sobre es una dirección local (el servicio ya lo validó al
	// aceptar el envío): de ahí salen su tenant y su cuenta.
	resolved, err := q.store.LookupAddress(ctx, it.From)
	if err != nil {
		return fmt.Errorf("bounce: resolver remitente %q: %w", it.From, err)
	}
	t, err := tenancy.New(resolved.Tenant)
	if err != nil {
		return fmt.Errorf("bounce: tenant %q: %w", resolved.Tenant, err)
	}
	tctx := tenancy.Into(ctx, t)
	// El aviso sale en el idioma de la cuenta, que viene en la misma consulta que la
	// resuelve: ni una más por aviso (D22, H6).
	a.idioma = idiomaDelAviso(resolved.Locale)

	mailbox, err := q.store.MailboxByRole(tctx, resolved.AccountID, domain.RoleInbox)
	if err != nil {
		return fmt.Errorf("bounce: bandeja de entrada: %w", err)
	}

	raw := buildBounceNotice(it, a, q.hostname, time.Now())
	// Se parsea lo que se acaba de componer, en vez de rellenar el sobre a mano:
	// así el asunto, el remitente y el extracto salen del MISMO parser que trata
	// el correo de fuera, y no hay dos maneras de construir un sobre.
	parsed, err := mime.Parse(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("bounce: parsear el aviso: %w", err)
	}

	blobKey, err := blobs.GuardarMensaje(tctx, q.store, q.blobs, t, raw)
	if err != nil {
		return fmt.Errorf("bounce: subir el aviso: %w", err)
	}

	m := parsed.Envelope
	m.AccountID = resolved.AccountID
	m.MailboxID = mailbox.ID
	m.BlobKey = blobKey
	m.SizeBytes = int64(len(raw))
	if err := q.store.InsertMessage(tctx, &m); err != nil {
		return fmt.Errorf("bounce: persistir el aviso: %w", err)
	}
	// Un correo más en la Entrada, sin leer: la señal del widget de Mail, como la de
	// cualquier correo que entra (Inbound.publishDelivered). Nil-safe.
	q.hubNotifier.AvisarCambio(tctx, resolved.Tenant, "mail", resolved.Subject)
	return nil
}

// buildBounceNotice compone el aviso que recibe quien envió: un informe de entrega
// de los de siempre (RFC 3464, multipart/report), con el texto para la persona
// primero y la parte message/delivery-status después, que es la que leen los
// clientes de correo para enseñarlo como tal y la que dice «failed» o «delayed» de
// cada destinatario. `mta` es el nombre del servidor que informa (MAIL_HOSTNAME).
//
// Sin adjuntar el original: el mensaje sigue en Enviados y duplicar el cuerpo en
// la bandeja multiplicaría el consumo del buzón justo cuando el destino puede ser
// una lista de cien direcciones. Por lo mismo no va la parte con sus cabeceras: el
// aviso nombra solo las direcciones de las que habla, no todas las del To.
//
// El texto va en el idioma de la cuenta (a.idioma, avisos_textos.go). La parte
// message/delivery-status no se traduce: la leen los programas, y RFC 3464 la
// quiere en US-ASCII.
func buildBounceNotice(it domain.OutboundMessage, a aviso, mta string, now time.Time) []byte {
	dominio := domainOf(it.From)
	if mta = strings.TrimSpace(mta); mta == "" {
		mta = dominio
	}
	asunto := strings.TrimSpace(it.Subject)
	if asunto == "" {
		asunto = a.t("sin_asunto")
	}
	titulo, cuerpo := textoDelAviso(it, a, asunto)
	limite := "sytue-aviso-" + uuid.NewString()

	var b strings.Builder
	fmt.Fprintf(&b, "From: Sytue Mail <mailer-daemon@%s>\r\n", dominio)
	fmt.Fprintf(&b, "To: %s\r\n", sanitizeHeader(it.From))
	fmt.Fprintf(&b, "Subject: %s: %s\r\n", titulo, sanitizeHeader(asunto))
	fmt.Fprintf(&b, "Date: %s\r\n", now.UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", uuid.NewString(), dominio)
	// Marcas RFC 3834: esto es una respuesta automática. Sin ellas, una regla de
	// vacaciones del propio buzón podría contestarle al daemon y montar un bucle.
	b.WriteString("Auto-Submitted: auto-replied\r\n")
	b.WriteString("X-Auto-Response-Suppress: All\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/report; report-type=delivery-status; boundary=\"%s\"\r\n", limite)
	b.WriteString("\r\n")

	// La parte que lee la persona. En 8bit y no en quoted-printable: es UTF-8 y lo
	// que se busca en ella («bóveda», la respuesta del servidor) tiene que estar tal
	// cual en el .eml, que es lo que indexa la búsqueda.
	fmt.Fprintf(&b, "--%s\r\n", limite)
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(cuerpo)

	fmt.Fprintf(&b, "\r\n--%s\r\n", limite)
	b.WriteString("Content-Type: message/delivery-status\r\n\r\n")
	b.WriteString(informeDeEntrega(it, a, mta, now))
	fmt.Fprintf(&b, "\r\n--%s--\r\n", limite)
	return []byte(b.String())
}

// informeDeEntrega es la parte message/delivery-status (RFC 3464 §2): un bloque del
// mensaje y uno por destinatario. Va en US-ASCII, como pide el tipo.
func informeDeEntrega(it domain.OutboundMessage, a aviso, mta string, now time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Reporting-MTA: dns; %s\r\n", ascii(mta))
	if !it.CreatedAt.IsZero() {
		fmt.Fprintf(&b, "Arrival-Date: %s\r\n", fechaRFC(it.CreatedAt))
	}
	accion := "failed"
	if a.causa == avisoRetraso {
		accion = "delayed"
	}
	for _, d := range it.Recipients {
		resp := respuestaA(a.respuestas, d)
		b.WriteString("\r\n")
		fmt.Fprintf(&b, "Final-Recipient: rfc822; %s\r\n", ascii(d))
		fmt.Fprintf(&b, "Action: %s\r\n", accion)
		fmt.Fprintf(&b, "Status: %s\r\n", estadoDe(a.causa, resp))
		if diag := diagnosticoSMTP(resp); diag != "" {
			fmt.Fprintf(&b, "Diagnostic-Code: smtp; %s\r\n", diag)
		}
		// La fecha del último intento solo cuando se acaba de intentar: al pasar a la
		// bóveda no se intenta, y la fila envenenada se intentó hace media hora.
		if a.causa != avisoBovedaRemitente && a.causa != avisoEnvenenado {
			fmt.Fprintf(&b, "Last-Attempt-Date: %s\r\n", fechaRFC(now))
		}
		if a.causa == avisoRetraso && !a.hasta.IsZero() {
			fmt.Fprintf(&b, "Will-Retry-Until: %s\r\n", fechaRFC(a.hasta))
		}
	}
	// Las direcciones de las filas hermanas (H4, y las de un rebote agrupado). De
	// ellas no hay respuesta con su código, solo el texto de last_error, así que van
	// con el Status genérico de su causa y sin Diagnostic-Code; su último intento es
	// el de su fila, con la misma excepción que arriba.
	for _, h := range a.otras {
		for _, d := range h.Recipients {
			b.WriteString("\r\n")
			fmt.Fprintf(&b, "Final-Recipient: rfc822; %s\r\n", ascii(d))
			fmt.Fprintf(&b, "Action: %s\r\n", accion)
			fmt.Fprintf(&b, "Status: %s\r\n", estadoDe(a.causa, nil))
			if !h.UpdatedAt.IsZero() && a.causa != avisoBovedaRemitente && a.causa != avisoEnvenenado {
				fmt.Fprintf(&b, "Last-Attempt-Date: %s\r\n", fechaRFC(h.UpdatedAt))
			}
			if a.causa == avisoRetraso && !a.hasta.IsZero() {
				fmt.Fprintf(&b, "Will-Retry-Until: %s\r\n", fechaRFC(a.hasta))
			}
		}
	}
	return b.String()
}

// respuestaA es lo que el destino contestó a `destinatario`, o nil si no se sabe.
func respuestaA(respuestas []RechazoRCPT, destinatario string) error {
	for _, r := range respuestas {
		if strings.EqualFold(r.Destinatario, destinatario) {
			return r.Err
		}
	}
	return nil
}

// respuestaSMTP es la respuesta del servidor de destino dentro de err, si la hay.
func respuestaSMTP(err error) (*gosmtp.SMTPError, bool) {
	var r *gosmtp.SMTPError
	if err == nil || !errors.As(err, &r) {
		return nil, false
	}
	return r, true
}

// codigoAmpliado es el código RFC 3463 de la respuesta («4.2.1»), si lo dio.
func codigoAmpliado(r *gosmtp.SMTPError) (string, bool) {
	c := r.EnhancedCode
	if c[0] != 2 && c[0] != 4 && c[0] != 5 {
		return "", false
	}
	return fmt.Sprintf("%d.%d.%d", c[0], c[1], c[2]), true
}

// estadoDe es el Status (RFC 3463) de un destinatario. Un plazo vencido es 4.4.7
// («delivery time expired»), dijera lo que dijera el destino la última vez; un
// rechazo o un retraso llevan el código que dio el servidor, si es de su clase; y
// lo que cerramos nosotros sin que el destino tenga que ver, 5.3.0 (fallo del
// sistema de correo).
func estadoDe(c causaDelAviso, err error) string {
	switch c {
	case avisoPlazo, avisoBovedaDestino:
		return "4.4.7"
	case avisoBovedaRemitente, avisoEnvenenado:
		return "5.3.0"
	case avisoRetraso:
		return codigoDeLaClase(err, "4.", "4.0.0")
	case avisoRechazo:
		return codigoDeLaClase(err, "5.", "5.0.0")
	}
	return "5.0.0"
}

// codigoDeLaClase es el código RFC 3463 que dio el servidor si empieza por
// `clase` («4.» o «5.»), y si no, `defecto`.
func codigoDeLaClase(err error, clase, defecto string) string {
	if r, ok := respuestaSMTP(err); ok {
		if cod, ok := codigoAmpliado(r); ok && strings.HasPrefix(cod, clase) {
			return cod
		}
	}
	return defecto
}

// diagnosticoSMTP es la respuesta del destino como la escribe un servidor («450
// 4.2.1 Mailbox temporarily unavailable»), o "" si no contestó.
func diagnosticoSMTP(err error) string {
	r, ok := respuestaSMTP(err)
	if !ok {
		return ""
	}
	texto := fmt.Sprintf("%d", r.Code)
	if cod, ok := codigoAmpliado(r); ok {
		texto += " " + cod
	}
	if msg := strings.TrimSpace(r.Message); msg != "" {
		texto += " " + msg
	}
	const maximo = 900 // una línea de correo no pasa de 998
	if len(texto) > maximo {
		texto = texto[:maximo]
	}
	return ascii(texto)
}

// esAplazamientoDeLaBoveda: la respuesta es la de nuestro MX a quien espera a pasar
// su correo a la bóveda (450 4.2.1, smtp.rcptAplazado). Otros servidores también
// contestan 4.2.1 (Gmail, cuando alguien recibe demasiado correo), así que solo
// vale si el destinatario es de esta instalación: eso lo mira quien llama. Una
// caída de Rooms no llega aquí: nuestro MX la contesta con 451 4.3.0
// (ErrRoomsNoContesta), porque abrir Sytue Mail no la arregla.
func esAplazamientoDeLaBoveda(err error) bool {
	r, ok := respuestaSMTP(err)
	if !ok || r.Code != 450 {
		return false
	}
	cod, ok := codigoAmpliado(r)
	return ok && cod == "4.2.1"
}

// textoDelAviso es el título del asunto y el cuerpo que lee quien escribió, según
// por qué se le avisa (D23) y en el idioma de su cuenta (H6): el párrafo que lo
// cuenta, el bloque de datos y el párrafo con lo que puede hacer.
func textoDelAviso(it domain.OutboundMessage, a aviso, asunto string) (titulo, cuerpo string) {
	titulo = a.t("asunto.fallo")
	var entrada, salida, boveda string
	switch a.causa {
	case avisoRetraso:
		titulo = a.t("asunto.retraso")
		entrada, salida = "retraso", "retraso.fin"
		if len(a.boveda) > 0 {
			boveda = strings.ReplaceAll(a.t("retraso.boveda"), "{direcciones}", strings.Join(a.boveda, ", "))
		}
	case avisoPlazo:
		entrada, salida = "plazo", "plazo.fin"
	case avisoBovedaDestino:
		entrada, salida = "boveda_destino", "boveda_destino.fin"
	case avisoBovedaRemitente:
		entrada, salida = "boveda_remitente", "boveda_remitente.fin"
	case avisoEnvenenado:
		entrada, salida = "envenenado", "envenenado.fin"
	default: // avisoRechazo
		entrada, salida = "fallo", "fallo.fin"
		if a.rechazoDelDestino || algunaRespuestaSMTP(a.respuestas) {
			entrada, salida = "rechazo", "rechazo.fin"
		}
	}

	filas := []linea{
		{a.t("etiqueta.asunto"), asunto},
		{a.t("etiqueta.direcciones"), strings.Join(a.direcciones(it), ", ")},
	}
	if !it.CreatedAt.IsZero() {
		filas = append(filas, linea{a.t("etiqueta.enviado"), fechaLegible(a.lengua(), it.CreatedAt)})
	}
	if a.causa == avisoRetraso && !a.hasta.IsZero() {
		filas = append(filas, linea{a.t("etiqueta.hasta"), fechaLegible(a.lengua(), a.hasta)})
	}
	filas = append(filas, linea{a.t("etiqueta.intentos"), strconv.Itoa(a.intentos(it))})
	if a.causa == avisoEnvenenado && a.recuperaciones > 0 {
		filas = append(filas, linea{a.t("etiqueta.interrupciones"), strconv.Itoa(a.recuperaciones)})
	}
	for i, m := range a.motivos(it) {
		etiqueta := ""
		if i == 0 {
			etiqueta = a.t("etiqueta.motivo")
		}
		filas = append(filas, linea{etiqueta, m})
	}

	var b strings.Builder
	b.WriteString(envolver(a.t(entrada), 0, ""))
	b.WriteString("\r\n\r\n")
	if boveda != "" {
		b.WriteString(envolver(boveda, 0, ""))
		b.WriteString("\r\n\r\n")
	}
	bloqueDeDatos(&b, filas)
	b.WriteString("\r\n")
	b.WriteString(envolver(a.t(salida), 0, ""))
	b.WriteString("\r\n")
	return titulo, b.String()
}

// direcciones son todas las direcciones de las que habla el aviso: las de la fila y
// las de sus hermanas, por ese orden.
func (a aviso) direcciones(it domain.OutboundMessage) []string {
	out := append([]string(nil), it.Recipients...)
	for _, h := range a.otras {
		out = append(out, h.Recipients...)
	}
	return out
}

// intentos son los que se han hecho: los de la fila, contando el que acaba de
// fallar, o los de la hermana que más lleve. Las filas de un mensaje se encolan a
// la vez pero cada dominio tiene su backoff, y a quien lee le importa hasta dónde
// se ha insistido.
func (a aviso) intentos(it domain.OutboundMessage) int {
	n := it.Attempts + 1
	for _, h := range a.otras {
		n = max(n, h.Attempts)
	}
	return n
}

// motivos son las líneas «Motivo» del aviso: una, la de la fila, o, si el aviso
// nombra filas hermanas, una por fila con su dominio delante, porque cada dominio
// contesta lo suyo.
func (a aviso) motivos(it domain.OutboundMessage) []string {
	propio := a.motivoParaLeer(it)
	if len(a.otras) == 0 {
		return []string{propio}
	}
	var out []string
	if m := conSuDominio(it.Recipients, propio); m != "" {
		out = append(out, m)
	}
	for _, h := range a.otras {
		if m := conSuDominio(h.Recipients, a.motivoDeHermana(h)); m != "" {
			out = append(out, m)
		}
	}
	return out
}

// motivoDeHermana es la línea «Motivo» de una fila hermana: lo que quedó en su
// last_error, como motivoParaLeer el de la fila del aviso. Las cerradas al pasar a
// la bóveda o por envenenadas llevan delante lo que escribe este servidor, que el
// cuerpo ya cuenta (sinMotivoPropio).
func (a aviso) motivoDeHermana(h domain.OutboundMessage) string {
	switch a.causa {
	case avisoBovedaRemitente:
		return a.legible(sinMotivoPropio(h.LastError))
	case avisoEnvenenado:
		return a.legible(loQueDijoAntes(sinMotivoPropio(h.LastError)))
	case avisoRechazo, avisoPlazo, avisoBovedaDestino, avisoRetraso:
	}
	return a.legible(h.LastError)
}

// conSuDominio pone delante del motivo de una fila el dominio de sus direcciones
// (todas las de una fila son del mismo), salvo que el motivo ya las nombre: cuando
// el destino contestó algo distinto a cada una, last_error es «dirección:
// respuesta» por cada una (motivoDe).
func conSuDominio(direcciones []string, motivo string) string {
	if motivo == "" || len(direcciones) == 0 {
		return motivo
	}
	dominio := strings.ToLower(domainOf(direcciones[0]))
	if dominio == "" || strings.Contains(strings.ToLower(motivo), "@"+dominio) {
		return motivo
	}
	return dominio + ": " + motivo
}

// motivoParaLeer es la línea «Motivo» del aviso: lo que contestó el destino, tal
// cual, que es lo que alguien puede buscar o enseñar a quien administra el otro
// servidor. No lleva lo que este servidor escribe en last_error en castellano para
// quien opera: de una fila que se pasó a la bóveda o que se dio por envenenada, el
// cuerpo ya cuenta qué pasó, y el motivo es lo que el destino había contestado
// antes, si contestó; y lo demás lo arregla legible.
func (a aviso) motivoParaLeer(it domain.OutboundMessage) string {
	motivo := a.motivo
	switch a.causa {
	case avisoBovedaRemitente:
		motivo = sinMotivoPropio(it.LastError)
	case avisoEnvenenado:
		motivo = loQueDijoAntes(sinMotivoPropio(it.LastError))
	case avisoRechazo, avisoPlazo, avisoBovedaDestino, avisoRetraso:
		// Lo que contestó el destino, tal cual.
	}
	return a.legible(motivo)
}

// legible es un motivo tal como lo lee quien escribió (D22, H6). last_error lo
// escribe este servidor para quien opera, en castellano, y una cuenta en alemán
// leía «Grund: todos los MX fallaron: SMTP error 451: …». Lo que contestó el
// destino va tal cual; el «todos los MX fallaron: » que Send pone delante de casi
// todo aplazamiento se quita, porque no dice nada que no diga ya la respuesta; y lo
// que es de este servidor (la entrega que se quedó a medias, el .eml que ya no
// está, el relé que no acepta las credenciales o no cifra) se dice en el idioma
// del aviso, seguido de lo que contestó el otro lado.
func (a aviso) legible(motivo string) string {
	motivo = strings.TrimSpace(motivo)
	if strings.HasPrefix(motivo, motivoColgadaBase) {
		legible := a.t("motivo.colgada")
		if antes := a.delServidor(respuestaDelDestino(motivo)); antes != "" {
			legible += "; " + antes
		}
		return legible
	}
	return a.delServidor(respuestaDelDestino(motivo))
}

// motivosDelServidor son los motivos que este servidor escribe en last_error, con
// la clave con que el aviso los dice.
var motivosDelServidor = []struct{ base, clave string }{
	{motivoSinCopiaBase, "motivo.sin_copia"},
	{motivoReleBase, "motivo.rele"},
	{motivoSinTLSBase, "motivo.sin_tls"},
}

// delServidor dice en el idioma del aviso el motivo de este servidor con el que
// empieza `motivo`, si empieza por uno, y deja detrás, tal cual, lo que contestó el
// otro lado: lo que va tras el primer «: » (el host del relé, entre paréntesis,
// queda fuera).
func (a aviso) delServidor(motivo string) string {
	for _, m := range motivosDelServidor {
		resto, ok := strings.CutPrefix(motivo, m.base)
		if !ok {
			continue
		}
		dicho := a.t(m.clave)
		if _, detalle, ok := strings.Cut(resto, ": "); ok && strings.TrimSpace(detalle) != "" {
			dicho += "; " + strings.TrimSpace(detalle)
		}
		return dicho
	}
	return motivo
}

// algunaRespuestaSMTP: el servidor de destino contestó a alguno (y no fue un fallo
// nuestro, como un .eml que ya no está).
func algunaRespuestaSMTP(respuestas []RechazoRCPT) bool {
	for _, r := range respuestas {
		if _, ok := respuestaSMTP(r.Err); ok {
			return true
		}
	}
	return false
}

// fechaRFC es una fecha como la piden las cabeceras (RFC 5322).
func fechaRFC(t time.Time) string { return t.UTC().Format(time.RFC1123Z) }

// ascii deja un valor en una línea de US-ASCII, que es lo que admite la parte
// message/delivery-status: lo demás se cambia por «?».
func ascii(v string) string {
	var b strings.Builder
	for _, r := range v {
		switch {
		case r == '\r' || r == '\n' || r == '\t':
			b.WriteByte(' ')
		case r < 0x20 || r > 0x7e:
			b.WriteByte('?')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sanitizeHeader impide que un asunto con salto de línea parta la cabecera en dos
// (inyección de cabeceras). El asunto llega de quien escribió el correo, así que
// es entrada de usuario aunque venga de nuestra propia base de datos.
func sanitizeHeader(v string) string {
	return strings.NewReplacer("\r", " ", "\n", " ", "\x00", "").Replace(v)
}
