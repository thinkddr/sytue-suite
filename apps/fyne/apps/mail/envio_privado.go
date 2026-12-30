// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

type (
	privateOutgoingProvider interface {
		PrivateOutbound() (api.PrivateMailOutbound, bool)
	}
	// privateSkippedOutbound es el puerto de «No saldrán» (D12): los envíos que no
	// valen en este repositorio o que se cancelaron/están cancelándose al traspasar.
	privateSkippedOutbound interface {
		EnviosSaltados(context.Context) ([]api.MailEnvioSaltado, error)
		DescartarEnvioSaltado(context.Context, string) error
	}
	// privateRetainedOutbound es el puerto de «Del servidor, sin enviar» (D27): lo que
	// quedó sin terminar en la cola del servidor al pasar el correo a la bóveda.
	privateRetainedOutbound interface {
		RetainedOutbounds(context.Context) ([]privateMail.RetainedOutbound, error)
		PrepareRetainedOutbound(context.Context, string, string) (api.MailOutgoingAttempt, error)
		DescartarRetenido(context.Context, string) error
	}
	privateOutgoingEditor struct {
		input      api.MailOutgoing
		attempt    api.MailOutgoingAttempt
		prepared   bool
		programado bool
		// sinConfirmar: preparado y sin confirmar tras fallar CommitOutbound (o tras un
		// rechazo que no se pudo cancelar). Bloquea el redactor y cambia «Enviar» a
		// «Reintentar» sobre la misma operación.
		sinConfirmar bool
		// dudoso: PrepareOutbound falló sin saber si quedó escrito en el diario.
		// Reintentar sin cambios reutiliza esta operación y sus bytes; si se corrigió
		// algo, se cancela primero (soltarLoDudoso) antes de pedir otra operación.
		dudoso bool
		// huella identifica el contenido lógico pedido (`mismoEnvio` de la web).
		huella [32]byte
	}
)

var (
	_ privateSkippedOutbound  = (*privateMail.Repository)(nil)
	_ privateRetainedOutbound = (*privateMail.Repository)(nil)
)

func (b *Buzon) saltadosPrivados() privateSkippedOutbound {
	p, _ := b.salidaPrivada().(privateSkippedOutbound)
	return p
}

func (b *Buzon) retenidosPrivados() privateRetainedOutbound {
	p, _ := b.salidaPrivada().(privateRetainedOutbound)
	return p
}

// ---- Clasificación de errores de bóveda / relevo (paridad con privateMailApi.ts) ----

// esFusionEnCurso dice si el error viene de la valla de una fusión de organización en
// curso (503 `private_storage_admission_closed` o el centinela `api.ErrFusionEnCurso`).
func esFusionEnCurso(err error) bool {
	if errors.Is(err, api.ErrFusionEnCurso) {
		return true
	}
	var e *api.Error
	return errors.As(err, &e) && e.Status == http.StatusServiceUnavailable && e.Code() == "private_storage_admission_closed"
}

// avisarFusion avisa de una fusión en curso como la puerta de la bóveda, sin rojo.
func (b *Buzon) avisarFusion() {
	b.avisar(ui.AvisoInfo, "vault.releaseMerging", nil)
}

// avisarFallo dice que algo no se pudo hacer: con la fusión en curso no ha fallado nada y
// basta esperar, así que se dice eso y sin rojo; si no, la frase de quien llama. Es el
// `avisoDeFallo` de la web.
func (b *Buzon) avisarFallo(err error, clave string, vars i18n.Vars) {
	if esFusionEnCurso(err) {
		b.avisarFusion()
		return
	}
	b.avisar(ui.AvisoPeligro, clave, vars)
}

// rechazoDelServidor es `rechazoDelServidor` de la web: un 4xx que no es de sesión (401)
// ni de esperar (408, 425, 429) —p. ej. 403 «De» inválido o 400/413/422 mensaje rechazado—.
// Repetir la misma petición no lo arregla.
func rechazoDelServidor(err error) bool {
	if errors.Is(err, api.ErrMailTooLarge) {
		return true
	}
	var e *api.Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Status >= 400 && e.Status <= 499 && e.Status != http.StatusUnauthorized &&
		e.Status != http.StatusRequestTimeout && e.Status != http.StatusTooEarly && e.Status != http.StatusTooManyRequests
}

// tieneMotivoFallo comprueba si una palabra fija de `fallo` está en la cadena del error.
func tieneMotivoFallo(err error, palabra string) bool {
	if err == nil {
		return false
	}
	if m := fallo.Motivo(err); m != "" && slices.Contains(strings.Split(m, "."), palabra) {
		return true
	}
	var motivador fallo.Motivador
	return errors.As(err, &motivador) && slices.Contains(motivador.MotivoFallo(), palabra)
}

func esRetenidoQuitado(err error) bool { return tieneMotivoFallo(err, "envio_quitado") }

func esRetenidoYaPedido(err error) bool {
	return tieneMotivoFallo(err, "envio_empezado") || errors.Is(err, model.ErrSubmissionStarted)
}

func esEnvioNoPedido(err error) bool {
	return errors.Is(err, privateMail.ErrNotFound) || tieneMotivoFallo(err, "no_encontrado")
}

func esEnvioYaSalido(err error) bool {
	return errors.Is(err, api.ErrDemasiadoTarde) || tieneMotivoFallo(err, "demasiado_tarde")
}

// rechazoPermanentePreparar dice si PrepareOutbound rechazó el envío para siempre
// (tamaño, sobre o registro inválido, o rechazo 4xx del servidor): repetir con lo mismo no
// lo arregla y hace falta cancelar/soltar para dejar corregir.
func rechazoPermanentePreparar(err error) bool {
	if rechazoDelServidor(err) {
		return true
	}
	return errors.Is(err, privateMail.ErrRecord) || errors.Is(err, model.ErrSubmission) || errors.Is(err, api.ErrMailTooLarge)
}

// entregaParcial son las direcciones que fallaron o quedaron sin confirmar cuando el
// recibo vuelve de una entrega inmediata (paridad con `entregaParcial` en privateMailApi.ts).
type entregaParcial struct {
	rechazados   []string
	sinConfirmar []string
	algunaSalio  bool
}

func evaluarEntregaParcial(destinos, estados []string) *entregaParcial {
	if len(estados) == 0 {
		return nil
	}
	esSinConfirmar := func(st string) bool {
		return st == "uncertain" || st == "ready" || st == "sending"
	}
	if !slices.ContainsFunc(estados, func(st string) bool { return st == "failed" || esSinConfirmar(st) }) {
		return nil
	}
	cuadra := len(destinos) == len(estados)
	var p entregaParcial
	p.algunaSalio = slices.Contains(estados, "accepted")
	if cuadra {
		for i, st := range estados {
			switch {
			case st == "failed":
				p.rechazados = append(p.rechazados, destinos[i])
			case esSinConfirmar(st):
				p.sinConfirmar = append(p.sinConfirmar, destinos[i])
			}
		}
	}
	return &p
}

func (b *Buzon) avisarEntregaParcial(p entregaParcial) {
	t := b.P.T
	var partes []string
	if len(p.rechazados) > 0 {
		partes = append(partes, t.T("compose.sentPartialRejected", i18n.Vars{"list": joinComa(p.rechazados)}))
	}
	if len(p.sinConfirmar) > 0 {
		partes = append(partes, t.T("compose.sentPartialUnconfirmed", i18n.Vars{"list": joinComa(p.sinConfirmar)}))
	}
	clave := "compose.sendUnconfirmed"
	if p.algunaSalio {
		clave = "compose.sentPartial"
	}
	b.P.Avisar(ui.AvisoAdvertencia, t.T(clave, nil), strings.Join(partes, " "))
}

// huellaEnvio resume lo pedido al enviar o programar (los mismos campos que `mismoEnvio`
// de la web): si no ha cambiado, reintentar reutiliza la misma operación; si cambió, es
// otra operación.
func huellaEnvio(br Borrador, programado bool, cuando time.Time, ventana int) [32]byte {
	h := sha256.New()
	escribir := func(s string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		_, _ = h.Write(n[:])
		_, _ = h.Write([]byte(s))
	}
	for _, s := range []string{br.De, br.Cuenta, br.Para, br.Cc, br.Cco, br.Asunto, br.Cuerpo, br.HTML, br.EnRespuestaA, strings.Join(br.Referencias, " ")} {
		escribir(s)
	}
	if programado {
		escribir("P:" + strconv.FormatInt(cuando.UTC().UnixNano(), 10))
	} else {
		escribir("E:" + strconv.Itoa(ventana))
	}
	for _, a := range br.Adjuntos {
		escribir(a.Nombre)
		escribir(a.Tipo)
		escribir(a.CID)
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(a.Datos)))
		_, _ = h.Write(n[:])
		_, _ = h.Write(a.Datos)
	}
	for _, d := range br.Drive {
		escribir(d.Nombre)
		escribir(d.URL)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// clonarBorrador hace una copia independiente de los slices del borrador para reabrirlo
// tras «Deshacer» sin compartir memoria ni referencias a una copia local ya borrada.
func clonarBorrador(br Borrador) Borrador {
	br.Adjuntos = adjuntosDe(br.Adjuntos)
	br.Drive = slices.Clone(br.Drive)
	br.Referencias = slices.Clone(br.Referencias)
	br.Copia = ""
	return br
}

func (rd *redaccion) estaSinConfirmar() bool {
	return rd != nil && rd.privado != nil && rd.privado.outgoing != nil && rd.privado.outgoing.sinConfirmar
}

// fijarEstadoEnvioPrivado bloquea o desbloquea el redactor según si hay un envío
// preparado sin confirmar o en curso, y actualiza el pie (botón «Reintentar», herramientas).
func (b *Buzon) fijarEstadoEnvioPrivado(rd *redaccion) {
	if !b.redaccionVigente(rd) {
		return
	}
	if rd.esRapida() {
		if o := rd.privado.outgoing; !rd.enviando && o != nil && (o.sinConfirmar || o.dudoso) {
			b.alRedactor(rd)
		} else {
			b.pintarBotonesRedactor(rd)
		}
		return
	}
	sinConfirmar := rd.estaSinConfirmar()
	aviso := ""
	if sinConfirmar {
		t := b.P.T
		cuerpo := "compose.sendUnconfirmedBody"
		if rd.privado.outgoing.programado {
			cuerpo = "compose.scheduleUnconfirmedBody"
		}
		aviso = t.T("compose.sendUnconfirmed", nil) + ". " + t.T(cuerpo, nil)
	}
	rd.r.Bloquear(rd.enviando || sinConfirmar, aviso)
	b.pintarBotonesRedactor(rd)
}

func (b *Buzon) avisarSinConfirmar(rd *redaccion, programado bool) {
	t := b.P.T
	clave := "compose.sendUnconfirmedBody"
	if programado {
		clave = "compose.scheduleUnconfirmedBody"
	}
	b.fijarEstadoEnvioPrivado(rd)
	b.P.Avisar(ui.AvisoAdvertencia, t.T("compose.sendUnconfirmed", nil), t.T(clave, nil))
}

// avisarEnvioTrasFusion cierra el redactor y avisa de que un envío ya preparado durante
// una fusión está pedido y saldrá (o quedará programado) cuando acabe la fusión.
func (b *Buzon) avisarEnvioTrasFusion(rd *redaccion, programado bool, cuando time.Time) {
	t := b.P.T
	original := rd.r.B
	if rd.privado != nil {
		if rd.privado.outgoing != nil {
			clear(rd.privado.outgoing.input.MIME)
		}
		rd.privado.outgoing = nil
	}
	b.borrarCopia(original.Copia)
	b.borrarBorrador(original.ID)
	b.cerrar(rd)
	b.alGuardarBorrador()
	if programado {
		b.P.Avisar(ui.AvisoInfo, t.T("compose.scheduleAfterMerge", nil), FechaLarga(b.P.Locale, cuando.Local()))
		return
	}
	b.P.Avisar(ui.AvisoInfo, t.T("compose.sendAfterMerge", nil), "")
}

// enviarPrivadoDesde resuelve si ya había un envío en curso/preparado/dudoso en este
// redactor antes de pedir uno nuevo (`intentoPara` + `soltarLoDudoso` de ComposeModal.tsx).
// Devuelve true si ya atendió la pulsación (o la dejó pendiente de cancelar lo dudoso).
func (b *Buzon) enviarPrivadoDesde(rd *redaccion, huella [32]byte, seguir func()) bool {
	if rd == nil || rd.privado == nil || rd.privado.outgoing == nil {
		return false
	}
	state := rd.privado.outgoing
	if state.sinConfirmar || state.prepared {
		b.reintentarEnvioPrivado(rd)
		return true
	}
	if state.dudoso {
		if state.huella == huella {
			// Sin cambios: reutiliza la MISMA operación, bytes y hora de salida.
			b.reintentarEnvioPrivado(rd)
			return true
		}
		// Cambió el contenido tras un preparar dudoso: cancela la operación anterior antes
		// de enviar la corregida con una operación nueva.
		b.soltarLoDudoso(rd, seguir)
		return true
	}
	b.reintentarEnvioPrivado(rd)
	return true
}

// soltarLoDudoso cancela un intento dudoso antes de pedir una versión corregida con otra
// operación: si nunca llegó a prepararse (`ErrNotFound`) o se canceló, llama a `seguir`.
// Si ya empezó a salir o falló al cancelar, avisa y detiene para no mandar dos versiones.
func (b *Buzon) soltarLoDudoso(rd *redaccion, seguir func()) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.privado == nil || rd.privado.outgoing == nil {
		return
	}
	port := b.salidaPrivada()
	if port == nil {
		b.avisarEnvio(api.ErrPrivateMailOperation)
		return
	}
	state := rd.privado.outgoing
	op := state.input.Operation
	rd.enviando = true
	b.fijarEstadoEnvioPrivado(rd)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, port.CancelOutbound(ctx, op)
	}, func(_ struct{}, err error) {
		rd.enviando = false
		if err == nil {
			clear(state.input.MIME)
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			b.adoptarBorradorPrivado(rd, api.MailOutboundMessageID(op), seguir)
			return
		}
		if esEnvioNoPedido(err) {
			clear(state.input.MIME)
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			seguir()
			return
		}
		if esFusionEnCurso(err) {
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarFusion()
			return
		}
		if estadoDe(err) == SinConexion {
			b.fijarEstadoEnvioPrivado(rd)
			b.guardarCopia(rd)
			b.avisar(ui.AvisoInfo, "compose.sendOffline", nil)
			return
		}
		// Ya salió o no se sabe: se suelta este intento y se avisa sin enviar sola la corregida.
		clear(state.input.MIME)
		rd.privado.outgoing = nil
		b.fijarEstadoEnvioPrivado(rd)
		t := b.P.T
		if esEnvioYaSalido(err) {
			b.P.Avisar(ui.AvisoAdvertencia, t.T("compose.previousSent", nil), t.T("compose.previousSentBody", nil))
			return
		}
		b.P.Avisar(ui.AvisoAdvertencia, t.T("compose.sendUnconfirmed", nil), t.T("compose.previousUnconfirmedBody", nil))
	})
}

// confirmarEnvioPrivado pide el consentimiento del tránsito por SMTP y entrega el envío
// al salir; si `dominiosNuevos` trae alguno de fuera de la organización, lo avisa dentro
// del mismo diálogo para no encadenar dos confirmaciones seguidas.
func (b *Buzon) confirmarEnvioPrivado(rd *redaccion, from string, recipients []string, raw []byte, releaseAt func() time.Time, programado bool, huella [32]byte) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.privado == nil {
		return
	}
	if b.salidaPrivada() == nil {
		b.avisarEnvioCon(api.ErrPrivateMailOperation, programado)
		return
	}
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return
	}
	t := b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	texto := t.T("privateMail.smtpConsentBody", nil)
	dominios := b.dominiosNuevos(rd.r.B)
	if len(dominios) > 0 {
		texto += "\n\n" + b.textoFuera(dominios)
	}
	body := ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v).A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var dialog *ui.Dialogo
	dialog = ui.Confirmacion(t.T("privateMail.smtpConsentTitle", nil), t.T("common.cancel", nil), t.T("privateMail.smtpConsentConfirm", nil), false, body, func() {
		dialog.Cerrar()
	}, func() {
		dialog.Cerrar()
		if !b.redaccionVigente(rd) || rd.privado == nil || rd.privado.outgoing != nil {
			return
		}
		b.recordarDominios(dominios)
		rd.privado.outgoing = &privateOutgoingEditor{
			input: api.MailOutgoing{
				Operation:  uuid.NewString(),
				DraftID:    rd.r.B.ID,
				From:       from,
				Recipients: append([]string(nil), recipients...),
				MIME:       bytes.Clone(raw),
				Consent:    model.SMTPConsent,
				ReleaseAt:  releaseAt(),
			},
			programado: programado,
			huella:     huella,
		}
		if rd.pararAuto != nil {
			rd.pararAuto()
		}
		b.reintentarEnvioPrivado(rd)
	})
	dialog.RotuloCerrar = t.T("ui.close", nil)
	dialog.Mostrar(lienzo)
}

func (b *Buzon) reintentarEnvioPrivado(rd *redaccion) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.privado == nil || rd.privado.outgoing == nil {
		return
	}
	port := b.salidaPrivada()
	if port == nil {
		b.avisarEnvioCon(api.ErrPrivateMailOperation, rd.privado.outgoing.programado)
		return
	}
	state := rd.privado.outgoing
	input := state.input
	input.MIME = bytes.Clone(input.MIME)
	attempt, prepared := state.attempt, state.prepared
	rd.enviando = true
	b.fijarEstadoEnvioPrivado(rd)
	type result struct {
		attempt  api.MailOutgoingAttempt
		prepared bool
		status   api.MailOutgoingStatus
	}
	pedir(b, func(ctx context.Context) (result, error) {
		defer clear(input.MIME)
		out := result{attempt: attempt, prepared: prepared}
		if !out.prepared {
			var err error
			out.attempt, err = port.PrepareOutbound(ctx, input)
			if err != nil {
				return out, err
			}
			out.prepared = true
		}
		var err error
		out.status, err = port.CommitOutbound(ctx, out.attempt)
		return out, err
	}, func(value result, err error) {
		rd.enviando = false
		if value.prepared {
			state.prepared, state.dudoso, state.attempt = true, false, value.attempt
			clear(state.input.MIME)
			state.input.MIME = nil
		}
		if err != nil {
			b.alFallarEnvioPrivado(rd, port, state, err)
			return
		}
		b.alConfirmarEnvioPrivado(rd, port, state, value.attempt, value.status)
	})
}

func (b *Buzon) alFallarEnvioPrivado(rd *redaccion, port api.PrivateMailOutbound, state *privateOutgoingEditor, err error) {
	if !state.prepared {
		// Falló PrepareOutbound.
		switch {
		case esFusionEnCurso(err):
			// Una fusión no deja ni empezar a preparar: no hay nada pedido.
			clear(state.input.MIME)
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			if !rd.esRapida() { // lo suyo sigue en su caja
				b.guardarCopia(rd)
			}
			b.avisarFusion()
		case rechazoPermanentePreparar(err):
			// Rechazado para siempre al preparar: cancela por operación (por si algo entró)
			// y suelta para dejar corregir en el redactor.
			b.cancelarPrepararRechazado(rd, port, state, err)
		default:
			// Respuesta perdida o error ambiguo al preparar: queda dudoso con los mismos
			// bytes y operación; el redactor sigue editable.
			state.dudoso = true
			b.fijarEstadoEnvioPrivado(rd)
			if rd.esRapida() || !b.quedaSinRed(rd, err) {
				b.avisarEnvioCon(err, state.programado)
			}
		}
		return
	}
	// Falló CommitOutbound (el envío YA está preparado en el diario del núcleo).
	switch {
	case esFusionEnCurso(err):
		b.avisarEnvioTrasFusion(rd, state.programado, state.input.ReleaseAt)
	case rechazoDelServidor(err):
		b.recuperarEnvioRechazado(rd, port, state, err)
	default:
		state.sinConfirmar = true
		b.avisarSinConfirmar(rd, state.programado)
	}
}

func (b *Buzon) alConfirmarEnvioPrivado(rd *redaccion, port api.PrivateMailOutbound, state *privateOutgoingEditor, attempt api.MailOutgoingAttempt, status api.MailOutgoingStatus) {
	if status.Receipt.Canceled {
		// Cancelado mientras tanto (desde Programados u otro dispositivo): no salió.
		rd.privado.outgoing = nil
		b.fijarEstadoEnvioPrivado(rd)
		b.adoptarBorradorPrivado(rd, api.MailOutboundMessageID(attempt.Operation), func() {
			b.alGuardarBorrador()
			b.avisar(ui.AvisoInfo, "scheduled.canceled", nil)
		})
		return
	}
	if status.Receipt.Failed() {
		// Todos los destinos lo rechazaron: cancela primero y solo entonces dice que no salió.
		b.recuperarEnvioRechazado(rd, port, state, &api.Error{Status: http.StatusUnprocessableEntity})
		return
	}
	var parcial *entregaParcial
	if !status.Queued {
		parcial = evaluarEntregaParcial(state.input.Recipients, status.Receipt.States)
		if parcial == nil && !status.Receipt.Accepted() {
			// Recibo sin estados conocidos ni aceptación: no se cierra ni se da por enviado.
			state.sinConfirmar = true
			b.fijarEstadoEnvioPrivado(rd)
			b.P.Avisar(ui.AvisoPeligro, b.P.T.T("privateMail.deliveryUncertain", nil), "")
			return
		}
	}
	original := clonarBorrador(rd.r.B)
	copia := rd.r.B.Copia
	rd.privado.outgoing = nil
	b.borrarCopia(copia)
	b.cerrar(rd)
	b.alGuardarBorrador()
	if rd.archivar {
		b.archivarContestada(original.Responde)
	}
	t := b.P.T
	if parcial != nil {
		b.avisarEntregaParcial(*parcial)
		return
	}
	if state.programado {
		b.cargarProgramados()
		b.P.Avisar(ui.AvisoExito, t.T("compose.scheduled", nil), FechaLarga(b.P.Locale, status.ReleaseAt.Local()))
		return
	}
	notice := ui.NuevoAviso(ui.AvisoExito, t.T("compose.sent", nil), "")
	notice.RotuloCerrar = t.T("ui.dismissNotification", nil)
	if status.Queued {
		b.cargarProgramados()
		notice.Descripcion = t.T("privateMail.queuedBody", nil)
		notice.Duracion = max(time.Until(status.ReleaseAt), time.Second)
		notice.RotuloAccion = t.T("compose.undo", nil)
		notice.AlPulsarAccion = func() { b.cancelarEnvioPrivado(port, attempt, original) }
	}
	b.P.Notificar(notice)
}

func (b *Buzon) cancelarEnvioPrivado(port api.PrivateMailOutbound, attempt api.MailOutgoingAttempt, original Borrador) {
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, port.CancelPrivateOutbound(ctx, attempt)
	}, func(_ struct{}, err error) {
		if err != nil {
			if esFusionEnCurso(err) {
				b.avisarFusion()
				return
			}
			if esEnvioYaSalido(err) {
				b.avisar(ui.AvisoPeligro, "error.undoSendGone", nil)
				return
			}
			b.avisar(ui.AvisoPeligro, "error.undoSend", nil)
			return
		}
		// El núcleo devolvió el mensaje entero a Borradores bajo este id: reabrirlo así
		// hace que guardarlo lo sustituya y no queden dos borradores (como la web).
		original.ID = api.MailOutboundMessageID(attempt.Operation)
		b.cargarProgramados()
		b.alGuardarBorrador()
		b.abrirRedactor(original)
		b.avisar(ui.AvisoExito, "undo.done", nil)
	})
}

// cancelarPrepararRechazado intenta cancelar por operación un PrepareOutbound rechazado
// para siempre y libera el redactor para que la persona pueda corregir y volver a enviar.
func (b *Buzon) cancelarPrepararRechazado(rd *redaccion, port api.PrivateMailOutbound, state *privateOutgoingEditor, causa error) {
	op := state.input.Operation
	rd.enviando = true
	b.fijarEstadoEnvioPrivado(rd)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, port.CancelOutbound(ctx, op)
	}, func(_ struct{}, cancelErr error) {
		rd.enviando = false
		switch {
		case cancelErr == nil:
			clear(state.input.MIME)
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			b.adoptarBorradorPrivado(rd, api.MailOutboundMessageID(op), func() {
				b.alGuardarBorrador()
				b.avisarEnvioCon(causa, state.programado)
			})
		case esEnvioNoPedido(cancelErr):
			clear(state.input.MIME)
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarEnvioCon(causa, state.programado)
		case esFusionEnCurso(cancelErr):
			state.dudoso = true
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarFusion()
		default:
			state.dudoso = true
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarEnvioCon(causa, state.programado)
		}
	})
}

// recuperarEnvioRechazado cancela un envío ya preparado que el servidor rechazó tal cual
// (o que rechazaron todos los destinos). SOLO si la cancelación se confirma (o la operación
// no existía) dice que no salió y desbloquea el redactor; si no se puede cancelar, no se
// sabe si salió y se queda bloqueado en «sin confirmar».
func (b *Buzon) recuperarEnvioRechazado(rd *redaccion, port api.PrivateMailOutbound, state *privateOutgoingEditor, causa error) {
	rd.enviando = true
	b.fijarEstadoEnvioPrivado(rd)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, port.CancelPrivateOutbound(ctx, state.attempt)
	}, func(_ struct{}, cancelErr error) {
		rd.enviando = false
		switch {
		case cancelErr == nil:
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			b.adoptarBorradorPrivado(rd, api.MailOutboundMessageID(state.attempt.Operation), func() {
				b.alGuardarBorrador()
				b.avisarEnvioCon(causa, state.programado)
			})
		case esEnvioNoPedido(cancelErr):
			rd.privado.outgoing = nil
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarEnvioCon(causa, state.programado)
		case esFusionEnCurso(cancelErr):
			state.sinConfirmar = true
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarFusion()
		default:
			state.sinConfirmar = true
			b.avisarSinConfirmar(rd, state.programado)
		}
	})
}

// adoptarBorradorPrivado adopta la copia que el núcleo devolvió a Borradores al cancelar
// (`outgoing_<op>`): guarda en ella lo de pantalla (conservando CCO y correcciones) y solo
// entonces borra el borrador anterior de este redactor, para no dejar dos copias.
func (b *Buzon) adoptarBorradorPrivado(rd *redaccion, devuelto string, luego func()) {
	rapida := b.redaccionVigente(rd) && rd.esRapida()
	if rapida {
		b.borrarBorrador(devuelto) // lo escrito sigue en su caja
	}
	if rapida || !b.redaccionVigente(rd) || devuelto == "" || rd.r.B.ID == devuelto || rd.privado == nil || rd.privado.port == nil {
		if luego != nil {
			luego()
		}
		return
	}
	anterior := rd.r.B.ID
	de, _, raw, err := b.componer(rd.r.B, true)
	if err != nil {
		if anterior == "" {
			rd.r.B.ID = devuelto
		}
		if luego != nil {
			luego()
		}
		return
	}
	port := rd.privado.port
	rev := api.MailDraftRevision{Editor: rd.privado.editor, Revision: uuid.NewString(), ID: devuelto, From: de, MIME: raw}
	pedir(b, func(ctx context.Context) (api.MailMessage, error) {
		defer clear(rev.MIME)
		att, err := port.PrepareDraftRevision(ctx, rev)
		if err != nil {
			return api.MailMessage{}, err
		}
		return port.CommitDraftRevision(ctx, att)
	}, func(m api.MailMessage, err error) {
		if err == nil {
			if m.ID != "" {
				rd.r.B.ID = m.ID
			} else {
				rd.r.B.ID = devuelto
			}
			if anterior != "" && anterior != rd.r.B.ID {
				b.borrarBorrador(anterior)
			}
		} else if anterior == "" {
			rd.r.B.ID = devuelto
		}
		if luego != nil {
			luego()
		}
	})
}

// cancelarDudosoAntesDeGuardar cancela un intento dudoso antes de guardar/cerrar el
// redactor (Escape o «Guardar borrador»): evita que la versión dudosa salga sola mientras
// el borrador queda guardado.
func (b *Buzon) cancelarDudosoAntesDeGuardar(rd *redaccion, silencioso, yCerrar, cerrarDespues bool) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.privado == nil || rd.privado.outgoing == nil {
		return
	}
	port := b.salidaPrivada()
	if port == nil {
		b.avisarEnvio(api.ErrPrivateMailOperation)
		return
	}
	state := rd.privado.outgoing
	op := state.input.Operation
	rd.enviando = true
	b.fijarEstadoEnvioPrivado(rd)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, port.CancelOutbound(ctx, op)
	}, func(_ struct{}, err error) {
		rd.enviando = false
		if esFusionEnCurso(err) {
			rd.privado.closeAfter = false
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarFusion()
			return
		}
		clear(state.input.MIME)
		rd.privado.outgoing = nil
		b.fijarEstadoEnvioPrivado(rd)
		rd.privado.closeAfter = rd.privado.closeAfter || cerrarDespues
		if err == nil {
			b.adoptarBorradorPrivado(rd, api.MailOutboundMessageID(op), func() {
				b.guardarBorradorPrivado(rd, silencioso, yCerrar)
			})
			return
		}
		if !esEnvioNoPedido(err) {
			// No se pudo cancelar (o ya salió): se guarda el borrador igualmente y se dice.
			rd.privado.avisoAlCerrar = func() {
				b.P.Avisar(ui.AvisoAdvertencia, b.P.T.T("compose.sendUnconfirmed", nil), b.P.T.T("compose.unconfirmedKeptDraft", nil))
			}
		}
		b.guardarBorradorPrivado(rd, silencioso, yCerrar)
	})
}

// descartarEnvioPrivado cancela un envío preparado o dudoso al confirmar el descarte (X o
// papelera), sin volver a llamar jamás a PrepareOutbound. Si ya no se puede cancelar por
// otro error que fusión, cierra conservando el borrador para no atrapar el redactor.
func (b *Buzon) descartarEnvioPrivado(rd *redaccion) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.privado == nil || rd.privado.outgoing == nil {
		return
	}
	port := b.salidaPrivada()
	if port == nil {
		b.avisarEnvio(api.ErrPrivateMailOperation)
		return
	}
	state := rd.privado.outgoing
	op := state.input.Operation
	prepared, attempt := state.prepared, state.attempt
	rd.enviando = true
	b.fijarEstadoEnvioPrivado(rd)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		if prepared {
			return struct{}{}, port.CancelPrivateOutbound(ctx, attempt)
		}
		return struct{}{}, port.CancelOutbound(ctx, op)
	}, func(_ struct{}, err error) {
		rd.enviando = false
		if esFusionEnCurso(err) {
			b.fijarEstadoEnvioPrivado(rd)
			b.avisarFusion()
			return
		}
		clear(state.input.MIME)
		rd.privado.outgoing = nil
		b.fijarEstadoEnvioPrivado(rd)
		switch {
		case err == nil:
			b.avisar(ui.AvisoExito, "scheduled.canceled", nil)
			b.borrarCopia(rd.r.B.Copia)
			b.borrarBorrador(rd.r.B.ID)
			if devuelto := api.MailOutboundMessageID(op); devuelto != rd.r.B.ID {
				b.borrarBorrador(devuelto)
			}
			b.cerrar(rd)
			b.alGuardarBorrador()
		case esEnvioNoPedido(err):
			b.borrarCopia(rd.r.B.Copia)
			b.borrarBorrador(rd.r.B.ID)
			b.cerrar(rd)
			b.alGuardarBorrador()
		case esEnvioYaSalido(err):
			b.avisar(ui.AvisoAdvertencia, "compose.cancelTooLate", nil)
			b.borrarCopia(rd.r.B.Copia)
			b.borrarBorrador(rd.r.B.ID)
			b.cerrar(rd)
			b.alGuardarBorrador()
		default:
			// No se pudo cancelar: se cierra conservando el borrador y diciendo que puede
			// que salga o que haya salido, para no dejar el redactor bloqueado sin salida.
			rd.privado.closeAfter = true
			rd.privado.discardEdits = false
			rd.privado.notifySaved = false
			rd.privado.avisoAlCerrar = func() {
				b.P.Avisar(ui.AvisoAdvertencia, b.P.T.T("compose.sendUnconfirmed", nil), b.P.T.T("compose.unconfirmedKeptDraft", nil))
			}
			b.guardarBorradorPrivado(rd, false, false)
		}
	})
}
