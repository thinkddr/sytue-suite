// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/blobs"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/mime"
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
// OutboundMessage.Recipients.
type aviso struct {
	causa causaDelAviso
	// motivo es lo que pasó, tal cual queda en last_error: lo que contestó el destino
	// o lo que falló aquí. Va en el cuerpo, en «Motivo:».
	motivo string
	// respuestas es lo que el destino contestó a cada uno, si se sabe. De ahí salen
	// el Status y el Diagnostic-Code de cada destinatario.
	respuestas []RechazoRCPT
	// hasta es hasta cuándo se seguirá intentando (solo avisoRetraso).
	hasta time.Time
	// boveda: quien lo va a recibir espera a pasar su correo a la bóveda (solo
	// avisoRetraso): se le dice a quien escribió, que puede avisarle a tiempo.
	boveda bool
	// recuperaciones son las veces que la entrega se quedó a medias (avisoEnvenenado).
	recuperaciones int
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
	var ninguno *NingunoAceptado
	if errors.As(err, &ninguno) {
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
func (q *QueueWorker) bounce(ctx context.Context, it domain.OutboundMessage, a aviso) {
	if err := q.cola.MarkBounced(ctx, it.ID, nil, a.motivo); err != nil {
		q.logger.Error("queue: marcar rebotado", "id", it.ID, "motivo", a.motivo, "error", err)
		return
	}
	if err := q.avisar(ctx, it, a); err != nil {
		// Best-effort: la cola ya está cerrada y reintentar el aviso duplicaría el
		// correo. Se registra con el motivo original para no perderlo del todo.
		q.logger.Error("queue: avisar del rebote", "id", it.ID, "motivo", a.motivo, "error", err)
	}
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
// aviso nombra solo a los destinatarios de los que habla, no a todos los del To.
//
// ponytail: texto en castellano, como el resto del correo que emite la plataforma
// (`services/id/internal/http/mailer.go`). Traducirlo pide saber el idioma de la
// cuenta, que hoy no viaja hasta este worker; cuando viaje, el cambio es
// textoDelAviso.
func buildBounceNotice(it domain.OutboundMessage, a aviso, mta string, now time.Time) []byte {
	dominio := domainOf(it.From)
	if mta = strings.TrimSpace(mta); mta == "" {
		mta = dominio
	}
	asunto := strings.TrimSpace(it.Subject)
	if asunto == "" {
		asunto = "(sin asunto)"
	}
	titulo, cuerpo := textoDelAviso(it, a, asunto, now)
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
// por qué se le avisa (D23).
func textoDelAviso(it domain.OutboundMessage, a aviso, asunto string, now time.Time) (titulo, cuerpo string) {
	titulo = "No se ha podido entregar"
	espera := duracionLegible(now.Sub(it.CreatedAt))
	var entrada, salida string
	switch a.causa {
	case avisoRetraso:
		titulo = "Todavía no se ha entregado"
		entrada = fmt.Sprintf("Tu mensaje todavía no ha llegado a su destino: el servidor de destino lo\r\n"+
			"está aplazando, o no contesta, desde hace %s. Se seguirá intentando\r\n"+
			"hasta el %s.", espera, fechaLegible(a.hasta))
		if a.boveda {
			entrada += "\r\n\r\nQuien lo va a recibir tiene su correo en Sytue y está pendiente de\r\n" +
				"pasarlo a la bóveda, el almacenamiento cifrado de Sytue. Si le avisas de\r\n" +
				"que abra Sytue Mail, le llegará en cuanto lo haga."
		}
		salida = "No tienes que hacer nada. Si llega, no recibirás más avisos; si no llega\r\n" +
			"antes de esa fecha, recibirás otro diciendo que no se ha podido entregar.\r\n" +
			"De este retraso no se te volverá a avisar."
	case avisoPlazo:
		entrada = fmt.Sprintf("Tu mensaje no ha llegado a su destino: el servidor de destino lo ha ido\r\n"+
			"aplazando, o no contestaba, y tras %s intentándolo se ha dejado de\r\n"+
			"intentar.", espera)
		salida = "No es un rechazo: puede que ese servidor esté caído o que ahora no admita\r\n" +
			"correo para esa dirección. El mensaje original sigue en Enviados: puedes\r\n" +
			"reenviarlo más tarde o avisar por otro medio a quien iba dirigido."
	case avisoBovedaDestino:
		entrada = fmt.Sprintf("Tu mensaje no ha llegado a su destino: quien lo iba a recibir tiene su\r\n"+
			"correo en Sytue y está pendiente de pasarlo a la bóveda, el almacenamiento\r\n"+
			"cifrado de Sytue. Hasta que abra Sytue Mail y lo haga, no puede recibir\r\n"+
			"correo nuevo, y tras %s esperando se ha dejado de intentar.", espera)
		salida = "No es un rechazo ni un problema de la dirección. Avísale por otro medio\r\n" +
			"de que abra Sytue Mail; cuando lo haya hecho, reenvía el mensaje desde\r\n" +
			"Enviados."
	case avisoBovedaRemitente:
		entrada = "Tu mensaje no ha llegado a su destino, y no porque lo haya rechazado:\r\n" +
			"pasaste tu correo a la bóveda antes de que se entregara, y desde la bóveda\r\n" +
			"el correo sale desde tus dispositivos, así que el servidor ya no puede\r\n" +
			"seguir intentándolo."
		salida = "Vuelve a enviarlo desde la bóveda: el original sigue en Enviados."
	case avisoEnvenenado:
		entrada = fmt.Sprintf("Tu mensaje no ha llegado a su destino: al entregarlo, el servicio de\r\n"+
			"correo se ha interrumpido %d veces sin llegar a terminar, y se ha dejado\r\n"+
			"de intentar para que no vuelva a pasar.", a.recuperaciones)
		salida = "No lo ha rechazado el destino. Puede que lo recibiera alguna de esas veces\r\n" +
			"sin que el servidor llegara a saberlo: pregúntalo antes de reenviarlo. Si\r\n" +
			"hay que reenviarlo, prueba sin los adjuntos más grandes, y si vuelve a\r\n" +
			"pasar, avisa a quien administra Sytue en tu organización."
	default: // avisoRechazo
		if algunaRespuestaSMTP(a.respuestas) {
			entrada = "Tu mensaje no ha llegado a su destino: el servidor de destino lo ha\r\n" +
				"rechazado, y no se va a volver a intentar."
			salida = "El mensaje original sigue en Enviados: puedes corregir la dirección y\r\n" +
				"reenviarlo desde ahí. Si la dirección es correcta, hay que hablar con\r\n" +
				"quien administra el servidor de destino."
		} else {
			entrada = "Tu mensaje no ha llegado a su destino: no se ha podido enviar, y no se\r\n" +
				"va a volver a intentar."
			salida = "El mensaje original sigue en Enviados: puedes reenviarlo desde ahí."
		}
	}

	var b strings.Builder
	b.WriteString(entrada)
	b.WriteString("\r\n\r\n")
	fmt.Fprintf(&b, "Asunto:        %s\r\n", asunto)
	fmt.Fprintf(&b, "Destinatarios: %s\r\n", strings.Join(it.Recipients, ", "))
	fmt.Fprintf(&b, "Intentos:      %d\r\n", it.Attempts+1)
	if motivo := strings.TrimSpace(a.motivo); motivo != "" {
		fmt.Fprintf(&b, "Motivo:        %s\r\n", motivo)
	}
	b.WriteString("\r\n")
	b.WriteString(salida)
	b.WriteString("\r\n")
	return titulo, b.String()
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

var meses = [...]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio",
	"agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// fechaLegible es una fecha para el cuerpo del aviso. En UTC y diciéndolo: el
// worker no sabe en qué zona vive quien lo lee.
func fechaLegible(t time.Time) string {
	t = t.UTC()
	return fmt.Sprintf("%d de %s de %d a las %02d:%02d (UTC)", t.Day(), meses[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}

// duracionLegible es un tiempo de espera redondeado a lo que dice una persona:
// días a partir de dos, horas a partir de una, y si no, minutos.
func duracionLegible(d time.Duration) string {
	horas := int(d.Round(time.Hour) / time.Hour)
	switch {
	case horas >= 48:
		return fmt.Sprintf("%d días", int((d+12*time.Hour)/(24*time.Hour)))
	case horas >= 2:
		return fmt.Sprintf("%d horas", horas)
	case horas == 1:
		return "una hora"
	}
	if minutos := int(d.Round(time.Minute) / time.Minute); minutos > 1 {
		return fmt.Sprintf("%d minutos", minutos)
	}
	return "un minuto"
}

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
