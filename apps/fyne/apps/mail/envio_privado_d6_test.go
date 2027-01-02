// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type outboxD6Falso struct {
	prepareInputs []api.MailOutgoing
	commits       []api.MailOutgoingAttempt
	cancels       []string
	prepareErr    func(int, api.MailOutgoing) error
	commitResp    func(int, api.MailOutgoingAttempt) (api.MailOutgoingStatus, error)
	cancelErr     func(int, string) error
}

func (p *outboxD6Falso) PrepareOutbound(_ context.Context, input api.MailOutgoing) (api.MailOutgoingAttempt, error) {
	input.MIME = bytes.Clone(input.MIME)
	p.prepareInputs = append(p.prepareInputs, input)
	att := api.MailOutgoingAttempt{Scope: storage.Scope{Tenant: "acme", Subject: "owner", Product: "mail"}, Epoch: "11111111-1111-4111-8111-111111111111", Operation: input.Operation}
	if p.prepareErr != nil {
		if err := p.prepareErr(len(p.prepareInputs), input); err != nil {
			return att, err
		}
	}
	return att, nil
}

func (p *outboxD6Falso) CommitOutbound(_ context.Context, attempt api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
	p.commits = append(p.commits, attempt)
	if p.commitResp != nil {
		return p.commitResp(len(p.commits), attempt)
	}
	return api.MailOutgoingStatus{Attempt: attempt, Receipt: model.SubmissionReceipt{Operation: attempt.Operation, States: []string{"accepted"}}}, nil
}

func (p *outboxD6Falso) CancelPrivateOutbound(_ context.Context, attempt api.MailOutgoingAttempt) error {
	p.cancels = append(p.cancels, attempt.Operation)
	if p.cancelErr != nil {
		return p.cancelErr(len(p.cancels), attempt.Operation)
	}
	return nil
}

func (p *outboxD6Falso) CancelOutbound(_ context.Context, id string) error {
	p.cancels = append(p.cancels, id)
	if p.cancelErr != nil {
		return p.cancelErr(len(p.cancels), id)
	}
	return nil
}

func (p *outboxD6Falso) PendingOutbound(context.Context) ([]api.MailOutgoingAttempt, error) {
	return nil, nil
}
func (p *outboxD6Falso) Scheduled(context.Context) ([]api.MailScheduled, error) { return nil, nil }
func (p *outboxD6Falso) Reschedule(context.Context, string, time.Time) error    { return nil }

func abrirPrivadoD6(t *testing.T, probe *outboxD6Falso, drafts *draftRevisionUIProbe, br Borrador) (*Buzon, fyne.Window, *servicioFalso) {
	t.Helper()
	base := servicioConTodas()
	if drafts == nil {
		drafts = &draftRevisionUIProbe{}
	}
	srv := &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: base, port: drafts}, outbox: probe}
	b, w, _ := buzonConVentana(t, srv, fyne.NewSize(1280, 744))
	b.abrirRedactor(br)
	return b, w, base
}

// 1. Rechazo del servidor al confirmar (403): cancela primero con la operación, adopta la
// copia devuelta y SOLO entonces dice en rojo que no salió y deja corregir con otra operación.
func TestD6RechazoDelServidorCancelaAntesDeAvisarYDejaCorregir(t *testing.T) {
	probe := &outboxD6Falso{
		commitResp: func(n int, att api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			if n == 1 {
				return api.MailOutgoingStatus{}, &api.Error{Status: http.StatusForbidden}
			}
			return api.MailOutgoingStatus{Attempt: att, Receipt: model.SubmissionReceipt{Operation: att.Operation, States: []string{"accepted"}}}, nil
		},
	}
	drafts := &draftRevisionUIProbe{}
	b, w, _ := abrirPrivadoD6(t, probe, drafts, Borrador{ID: "b1", Para: "luis@example.org", Cco: "oculta@example.org", Asunto: "Presupuesto", Cuerpo: "Hola"})
	rd := b.redaccion

	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")

	if len(probe.cancels) != 1 || probe.cancels[0] != probe.prepareInputs[0].Operation {
		t.Fatalf("no canceló con la operación antes de avisar: cancels=%v", probe.cancels)
	}
	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoPeligro || av.Titulo != b.P.T.T("compose.sendFailed", nil) || av.Descripcion != b.P.T.T("compose.sendForbidden", nil) {
		t.Fatalf("aviso tras rechazo cancelado: %+v", av)
	}
	if rd.r.Bloqueado || rd.privado.outgoing != nil {
		t.Fatal("el redactor quedó bloqueado tras cancelar un rechazo")
	}
	// Al corregir y enviar de nuevo, sale con OTRA operación.
	rd.r.asunto.SetText("Presupuesto corregido")
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
	if b.redaccion != nil || len(probe.prepareInputs) != 2 || probe.prepareInputs[1].Operation == probe.prepareInputs[0].Operation {
		t.Fatalf("no usó nueva operación tras corregir: %+v", probe.prepareInputs)
	}
}

// Si un rechazo del servidor NO se puede cancelar, no se sabe si salió: NO dice en rojo que
// no salió; queda bloqueado en «sin confirmar» (ámbar).
func TestD6RechazoDelServidorSinPoderCancelarQuedaSinConfirmar(t *testing.T) {
	probe := &outboxD6Falso{
		commitResp: func(int, api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			return api.MailOutgoingStatus{}, &api.Error{Status: http.StatusForbidden}
		},
		cancelErr: func(int, string) error { return errors.New("relevo caído") },
	}
	b, w, _ := abrirPrivadoD6(t, probe, nil, Borrador{Para: "luis@example.org", Asunto: "Hola", Cuerpo: "Texto"})
	rd := b.redaccion
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")

	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoAdvertencia || av.Titulo != b.P.T.T("compose.sendUnconfirmed", nil) {
		t.Fatalf("rechazo sin cancelar debía quedar sin confirmar en ámbar: %+v", av)
	}
	if !rd.r.Bloqueado || rd.enviar.Texto != b.P.T.T("common.retry", nil) {
		t.Fatalf("el redactor no quedó bloqueado con botón Reintentar: bloqueado=%v texto=%q", rd.r.Bloqueado, rd.enviar.Texto)
	}
}

// 1b. Recibo cancelado mientras tanto (desde Programados u otro dispositivo): nunca dice
// «Correo enviado»; avisa «Envío cancelado» (info), desbloquea y deja editar.
func TestD6ReciboCanceladoMientrasTantoDesbloqueaYNoCierraComoEnviado(t *testing.T) {
	probe := &outboxD6Falso{
		commitResp: func(n int, att api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			if n == 1 {
				return api.MailOutgoingStatus{}, errors.New("red perdida")
			}
			return api.MailOutgoingStatus{Attempt: att, Receipt: model.SubmissionReceipt{Operation: att.Operation, Canceled: true, States: []string{"canceled"}}}, nil
		},
	}
	b, w, _ := abrirPrivadoD6(t, probe, nil, Borrador{Para: "luis@example.org", Asunto: "Hola", Cuerpo: "Texto"})
	rd := b.redaccion
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
	if !rd.r.Bloqueado {
		t.Fatal("tras sin confirmar debía bloquearse")
	}
	// Reintentar recibe recibo cancelado.
	test.Tap(rd.enviar)
	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoInfo || av.Titulo != b.P.T.T("scheduled.canceled", nil) {
		t.Fatalf("aviso tras recibo cancelado: %+v", av)
	}
	if b.redaccion != rd || rd.r.Bloqueado || rd.privado.outgoing != nil {
		t.Fatal("tras recibo cancelado el redactor debía seguir abierto y editable")
	}
}

// 1c. Entrega parcial (unos aceptados y otros fallidos/sin confirmar): avisa en ámbar
// nombrando las direcciones afectadas, nunca «Correo enviado» en verde.
func TestD6EntregaParcialAvisaEnAmbarConDirecciones(t *testing.T) {
	probe := &outboxD6Falso{
		commitResp: func(_ int, att api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			return api.MailOutgoingStatus{
				Attempt: att,
				Receipt: model.SubmissionReceipt{Operation: att.Operation, States: []string{"accepted", "failed", "uncertain"}},
			}, nil
		},
	}
	b, w, _ := abrirPrivadoD6(t, probe, nil, Borrador{Para: "luis@example.org, marta@example.org, sol@example.org", Asunto: "Hola", Cuerpo: "Texto"})
	b.enviar(b.redaccion, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")

	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoAdvertencia || av.Titulo != b.P.T.T("compose.sentPartial", nil) ||
		!strings.Contains(av.Descripcion, "marta@example.org") || !strings.Contains(av.Descripcion, "sol@example.org") {
		t.Fatalf("aviso de entrega parcial inesperado: %+v", av)
	}
	if b.redaccion != nil {
		t.Error("el redactor debía cerrarse tras la entrega parcial")
	}
}

// 2. PrepareOutbound rechazado para siempre (p. ej. ErrMailTooLarge / ErrRecord): cancela
// con la operación y suelta el intento para que la persona pueda editar y reenviar.
func TestD6PrepararRechazadoParaSiempreCancelaYDejaCorregir(t *testing.T) {
	probe := &outboxD6Falso{
		prepareErr: func(n int, _ api.MailOutgoing) error {
			if n == 1 {
				return api.ErrMailTooLarge
			}
			return nil
		},
		cancelErr: func(int, string) error { return privateMail.ErrNotFound },
	}
	b, w, _ := abrirPrivadoD6(t, probe, nil, Borrador{Para: "luis@example.org", Asunto: "Enorme", Cuerpo: "Texto"})
	rd := b.redaccion
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")

	if len(probe.cancels) != 1 || probe.cancels[0] != probe.prepareInputs[0].Operation {
		t.Fatalf("no comprobó/canceló la operación rechazada al preparar: %v", probe.cancels)
	}
	if rd.privado.outgoing != nil || rd.r.Bloqueado {
		t.Fatal("el rechazo permanente al preparar dejó atrapado el redactor")
	}
	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoPeligro || av.Descripcion != b.P.T.T("compose.sendInvalid", nil) {
		t.Fatalf("aviso inesperado: %+v", av)
	}
	// Corregir y volver a enviar funciona con una operación nueva.
	rd.r.asunto.SetText("Ligero")
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
	if b.redaccion != nil || len(probe.prepareInputs) != 2 || probe.prepareInputs[1].Operation == probe.prepareInputs[0].Operation {
		t.Fatalf("no permitió corregir y reenviar con otra operación: %+v", probe.prepareInputs)
	}
}

// 3. Bloqueo del redactor tras «sin confirmar»: campos ineditables, aviso en línea,
// Guardar/Escape repiten el aviso sin cerrar, y Descartar cancela (o guarda borrador si no
// puede cancelar, sin atrapar).
func TestD6SinConfirmarBloqueaEdicionYOfreceSalidaAlDescartar(t *testing.T) {
	probe := &outboxD6Falso{
		commitResp: func(int, api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			return api.MailOutgoingStatus{}, errors.New("timeout al confirmar")
		},
	}
	drafts := &draftRevisionUIProbe{}
	b, w, _ := abrirPrivadoD6(t, probe, drafts, Borrador{Para: "luis@example.org", Asunto: "Fijo", Cuerpo: "Original"})
	rd := b.redaccion
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")

	if !rd.r.Bloqueado || !rd.r.asunto.Disabled() || !rd.r.para.bloqueado || !rd.r.barra.bloqueada {
		t.Fatalf("los controles del redactor no quedaron bloqueados: bloq=%v asunto=%v para=%v barra=%v",
			rd.r.Bloqueado, rd.r.asunto.Disabled(), rd.r.para.bloqueado, rd.r.barra.bloqueada)
	}
	if !hayTexto(w.Canvas(), b.P.T.T("compose.sendUnconfirmedBody", nil)) {
		t.Error("falta el aviso en línea de envío sin confirmar en el redactor")
	}
	if rd.enviar.Texto != b.P.T.T("common.retry", nil) {
		t.Errorf("el botón principal dice %q, quería Reintentar", rd.enviar.Texto)
	}
	// Intentar adjuntar o soltar texto no modifica el borrador.
	rd.r.Adjuntar(eml.Adjunto{Nombre: "extra.txt", Tipo: "text/plain", Datos: []byte("x")})
	if len(rd.r.B.Adjuntos) != 0 {
		t.Error("dejó adjuntar con el redactor bloqueado")
	}
	if b.Soltar("colado", fyne.NewPos(10, 10)) {
		t.Error("dejó soltar texto con el redactor bloqueado")
	}
	// Escape / Guardar borrador no guardan ni cierran, repiten el aviso.
	nAntes := len(b.P.Avisos.Avisos())
	b.cerrarGuardando(rd)
	b.guardarBorrador(rd, false, true)
	if b.redaccion != rd || len(drafts.inputs) != 0 || len(b.P.Avisos.Avisos()) != nAntes+2 {
		t.Fatalf("Escape/Guardar no respetaron sin confirmar: abierto=%v drafts=%d avisos=%d", b.redaccion == rd, len(drafts.inputs), len(b.P.Avisos.Avisos())-nAntes)
	}
	// Si al descartar el relevo falla al cancelar, cierra conservando el borrador y avisando.
	for _, a := range b.P.Avisos.Avisos() {
		b.P.Avisos.Descartar(a)
	}
	probe.cancelErr = func(int, string) error { return errors.New("relevo 500") }
	b.aspaRedactor(rd)
	confirmar(t, b, "compose.discardConfirm")
	if b.redaccion != nil || len(drafts.inputs) != 1 {
		t.Fatalf("descartar sin poder cancelar debía cerrar conservando el borrador: abierto=%v drafts=%d", b.redaccion != nil, len(drafts.inputs))
	}
	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoAdvertencia || av.Descripcion != b.P.T.T("compose.unconfirmedKeptDraft", nil) {
		t.Fatalf("aviso tras descartar sin poder cancelar: %+v", av)
	}
}

// 4. Regla de la operación (como ComposeModal.tsx): tras un fallo ambiguo al preparar,
// reintentar sin cambiar nada usa la MISMA operación y los MISMOS bytes; si se corrige algo,
// cancela primero la operación dudosa y envía la nueva con OTRA operación (y si la anterior
// ya salió, avisa y no envía sola la corregida).
func TestD6ReglaDeOperacionEnPrepararDudoso(t *testing.T) {
	probe := &outboxD6Falso{
		prepareErr: func(n int, _ api.MailOutgoing) error {
			if n <= 2 {
				return errors.New("respuesta perdida al preparar")
			}
			return nil
		},
		cancelErr: func(int, string) error { return privateMail.ErrNotFound },
	}
	b, w, _ := abrirPrivadoD6(t, probe, nil, Borrador{Para: "luis@example.org", Asunto: "V1", Cuerpo: "Texto"})
	rd := b.redaccion

	// Primer intento: falla ambiguamente al preparar -> queda dudoso, pero editable.
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
	if rd.r.Bloqueado || rd.privado.outgoing == nil || !rd.privado.outgoing.dudoso {
		t.Fatalf("preparar dudoso debía seguir editable y dudoso: bloq=%v out=%+v", rd.r.Bloqueado, rd.privado.outgoing)
	}
	op1 := probe.prepareInputs[0].Operation
	mime1 := bytes.Clone(probe.prepareInputs[0].MIME)

	// Reintentar SIN cambiar nada -> reutiliza la MISMA operación y los MISMOS bytes (sin pedir permiso otra vez).
	b.enviar(rd, avisosVistos{adjunto: true})
	if len(probe.prepareInputs) != 2 || probe.prepareInputs[1].Operation != op1 || !bytes.Equal(probe.prepareInputs[1].MIME, mime1) {
		t.Fatalf("reintentar sin cambios cambió la operación o el MIME: op1=%s op2=%s", op1, probe.prepareInputs[1].Operation)
	}

	// Corregir el asunto y enviar -> cancela op1 (ErrNotFound -> nunca entró) y prepara con OTRA operación.
	rd.r.asunto.SetText("V2 corregido")
	b.enviar(rd, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
	if len(probe.cancels) != 1 || probe.cancels[0] != op1 {
		t.Fatalf("no canceló la operación dudosa antes de enviar la corregida: %v", probe.cancels)
	}
	if b.redaccion != nil || len(probe.prepareInputs) != 3 || probe.prepareInputs[2].Operation == op1 {
		t.Fatalf("no envió la versión corregida con nueva operación: %+v", probe.prepareInputs)
	}

	// Caso: la versión dudosa ya salió (ErrDemasiadoTarde al cancelar) -> avisa y NO envía la corregida sola.
	probe2 := &outboxD6Falso{
		prepareErr: func(n int, _ api.MailOutgoing) error {
			if n == 1 {
				return errors.New("respuesta perdida")
			}
			return nil
		},
		cancelErr: func(int, string) error { return api.ErrDemasiadoTarde },
	}
	b2, w2, _ := abrirPrivadoD6(t, probe2, nil, Borrador{Para: "luis@example.org", Asunto: "Antes", Cuerpo: "Texto"})
	rd2 := b2.redaccion
	b2.enviar(rd2, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b2, w2, "privateMail.smtpConsentConfirm")
	rd2.r.asunto.SetText("Corregida")
	b2.enviar(rd2, avisosVistos{adjunto: true})
	av := ultimoAvisoCompleto(b2)
	if av.Tono != ui.AvisoAdvertencia || av.Titulo != b2.P.T.T("compose.previousSent", nil) || len(probe2.prepareInputs) != 1 || b2.redaccion != rd2 {
		t.Fatalf("si la anterior ya salió no debe enviar sola la corregida: av=%+v prep=%d", av, len(probe2.prepareInputs))
	}
}

// 5. Fusión en curso al enviar y al programar:
//   - Sin preparar: dice `vault.releaseMerging` sin rojo y mantiene el redactor abierto.
//   - Ya preparado (`CommitOutbound` con fusión): cierra el redactor y usa
//     `compose.sendAfterMerge` / `compose.scheduleAfterMerge` (sin rojo).
func TestD6EnvioYProgramarDuranteFusionUsanSendYScheduleAfterMerge(t *testing.T) {
	// 5a. Sin preparar -> vault.releaseMerging, redactor abierto.
	probePrep := &outboxD6Falso{
		prepareErr: func(int, api.MailOutgoing) error { return api.ErrFusionEnCurso },
	}
	b1, w1, _ := abrirPrivadoD6(t, probePrep, nil, Borrador{Para: "luis@example.org", Asunto: "Sin preparar", Cuerpo: "Hola"})
	rd1 := b1.redaccion
	b1.enviar(rd1, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b1, w1, "privateMail.smtpConsentConfirm")
	av := ultimoAvisoCompleto(b1)
	if av.Tono != ui.AvisoInfo || av.Titulo != b1.P.T.T("vault.releaseMerging", nil) || b1.redaccion != rd1 || rd1.privado.outgoing != nil {
		t.Fatalf("fusión al preparar: av=%+v abierto=%v out=%v", av, b1.redaccion == rd1, rd1.privado.outgoing)
	}

	// 5b. Preparado y fusión al confirmar envío -> cierra y avisa compose.sendAfterMerge.
	probeSend := &outboxD6Falso{
		commitResp: func(int, api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			return api.MailOutgoingStatus{}, api.ErrFusionEnCurso
		},
	}
	b2, w2, _ := abrirPrivadoD6(t, probeSend, nil, Borrador{Para: "luis@example.org", Asunto: "En fusión", Cuerpo: "Hola"})
	b2.enviar(b2.redaccion, avisosVistos{adjunto: true})
	tapPrivateConsent(t, b2, w2, "privateMail.smtpConsentConfirm")
	av = ultimoAvisoCompleto(b2)
	if av.Tono != ui.AvisoInfo || av.Titulo != b2.P.T.T("compose.sendAfterMerge", nil) || b2.redaccion != nil {
		t.Fatalf("envío ya pedido en fusión: av=%+v abierto=%v", av, b2.redaccion != nil)
	}

	// 5c. Preparado y fusión al confirmar programación -> cierra y avisa compose.scheduleAfterMerge + fecha.
	cuando := time.Now().Add(24 * time.Hour).Truncate(time.Minute)
	probeSched := &outboxD6Falso{
		commitResp: func(int, api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
			return api.MailOutgoingStatus{}, api.ErrFusionEnCurso
		},
	}
	b3, w3, _ := abrirPrivadoD6(t, probeSched, nil, Borrador{Para: "luis@example.org", Asunto: "Programado en fusión", Cuerpo: "Hola"})
	b3.programar(b3.redaccion, cuando, true)
	tapPrivateConsent(t, b3, w3, "privateMail.smtpConsentConfirm")
	av = ultimoAvisoCompleto(b3)
	if av.Tono != ui.AvisoInfo || av.Titulo != b3.P.T.T("compose.scheduleAfterMerge", nil) ||
		av.Descripcion != FechaLarga(b3.P.Locale, cuando) || b3.redaccion != nil {
		t.Fatalf("programado ya pedido en fusión: av=%+v abierto=%v", av, b3.redaccion != nil)
	}
}
