// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// hayEnDialogo busca un texto (también párrafos partidos en varias líneas) en el diálogo superior.
func hayEnDialogo(c fyne.Canvas, aguja string) bool {
	top := c.Overlays().Top()
	if top == nil {
		return false
	}
	var mirar func(fyne.CanvasObject) bool
	mirar = func(o fyne.CanvasObject) bool {
		switch x := o.(type) {
		case *canvas.Text:
			if strings.Contains(x.Text, aguja) {
				return true
			}
		case *ui.Parrafo:
			if strings.Contains(x.Texto, aguja) {
				return true
			}
		case *ui.Rotulo:
			if strings.Contains(x.Texto, aguja) {
				return true
			}
		}
		return slices.ContainsFunc(hijos(o), mirar)
	}
	return mirar(top)
}

type motivoError struct {
	err     error
	motivos []string
}

func (e motivoError) Error() string         { return e.err.Error() }
func (e motivoError) Unwrap() error         { return e.err }
func (e motivoError) MotivoFallo() []string { return e.motivos }

type outboxBovedaFalso struct {
	*outgoingUIProbe
	saltados          []api.MailEnvioSaltado
	errSaltados       error
	errQuitarSaltado  error
	saltadosQuitados  []string
	retenidos         []privateMail.RetainedOutbound
	errRetenidos      error
	errPrepararRet    error
	errCommitRet      error
	canceladoEnCommit bool
	errQuitarRet      error
	retPreparados     []string
	retQuitados       []string
}

func (o *outboxBovedaFalso) EnviosSaltados(context.Context) ([]api.MailEnvioSaltado, error) {
	if o.errSaltados != nil {
		return nil, o.errSaltados
	}
	return slices.Clone(o.saltados), nil
}

func (o *outboxBovedaFalso) DescartarEnvioSaltado(_ context.Context, id string) error {
	o.saltadosQuitados = append(o.saltadosQuitados, id)
	if o.errQuitarSaltado != nil {
		return o.errQuitarSaltado
	}
	o.saltados = slices.DeleteFunc(o.saltados, func(s api.MailEnvioSaltado) bool { return s.ID == id })
	return nil
}

func (o *outboxBovedaFalso) RetainedOutbounds(context.Context) ([]privateMail.RetainedOutbound, error) {
	if o.errRetenidos != nil {
		return nil, o.errRetenidos
	}
	return slices.Clone(o.retenidos), nil
}

func (o *outboxBovedaFalso) PrepareRetainedOutbound(_ context.Context, id, consent string) (api.MailOutgoingAttempt, error) {
	if consent != model.SMTPConsent {
		return api.MailOutgoingAttempt{}, model.ErrSubmission
	}
	o.retPreparados = append(o.retPreparados, id)
	if o.errPrepararRet != nil {
		return api.MailOutgoingAttempt{}, o.errPrepararRet
	}
	return api.MailOutgoingAttempt{Scope: storage.Scope{Tenant: "acme", Subject: "owner", Product: "mail"}, Epoch: "11111111-1111-4111-8111-111111111111", Operation: "op-" + id}, nil
}

func (o *outboxBovedaFalso) CommitOutbound(_ context.Context, attempt api.MailOutgoingAttempt) (api.MailOutgoingStatus, error) {
	o.commits = append(o.commits, attempt)
	if o.errCommitRet != nil {
		return api.MailOutgoingStatus{}, o.errCommitRet
	}
	if o.canceladoEnCommit {
		return api.MailOutgoingStatus{Attempt: attempt, Receipt: model.SubmissionReceipt{Operation: attempt.Operation, Canceled: true, States: []string{"canceled"}}}, nil
	}
	return api.MailOutgoingStatus{Attempt: attempt, Queued: true, ReleaseAt: time.Now().Add(time.Hour)}, nil
}

func (o *outboxBovedaFalso) DescartarRetenido(_ context.Context, id string) error {
	o.retQuitados = append(o.retQuitados, id)
	if o.errQuitarRet != nil {
		return o.errQuitarRet
	}
	o.retenidos = slices.DeleteFunc(o.retenidos, func(r privateMail.RetainedOutbound) bool { return r.Source.ID == id })
	return nil
}

func retenidoDePrueba(id, asunto, situacion string, release time.Time, preparado, sinConfirmar bool) privateMail.RetainedOutbound {
	return privateMail.RetainedOutbound{
		Source:       storage.StreamSourceRow{ID: id, Kind: "outbound"},
		Operation:    "op-" + id,
		From:         "ada@sytue.eu",
		Recipients:   []string{"grace@example.org"},
		Subject:      asunto,
		ReleaseAt:    release,
		Eligible:     situacion == privateMail.RetenidoEnviar,
		Situacion:    situacion,
		Preparado:    preparado,
		SinConfirmar: sinConfirmar,
	}
}

func TestPorRevisarCuentaSaltadosYRetenidos(t *testing.T) {
	saltados := []api.MailEnvioSaltado{
		{MailScheduled: api.MailScheduled{ID: "a"}, Motivo: api.MotivoSaltadoTraspaso, Descartable: true},
		{MailScheduled: api.MailScheduled{ID: "b"}, Motivo: api.MotivoSaltadoNoVale, Descartable: false},
	}
	retenidos := []privateMail.RetainedOutbound{
		retenidoDePrueba("r1", "A", privateMail.RetenidoEnviar, time.Now().Add(time.Hour), false, false),
		retenidoDePrueba("r2", "B", privateMail.RetenidoNoLlego, time.Now(), false, false),
		retenidoDePrueba("r3", "C", privateMail.RetenidoEnviar, time.Now(), true, false), // ya pedido: no cuenta
		retenidoDePrueba("r4", "D", privateMail.RetenidoEnviar, time.Now(), false, true), // sin confirmar: no cuenta
	}
	if got := porRevisar(saltados, retenidos); got != 3 {
		t.Fatalf("porRevisar = %d, quería 3", got)
	}
	if got := porRevisar(saltados[1:], retenidos[2:]); got != 0 {
		t.Fatalf("sin nada accionable: porRevisar = %d, quería 0", got)
	}
}

func TestAvisoAlArrancarConEnviosPorRevisar(t *testing.T) {
	out := &outboxBovedaFalso{
		outgoingUIProbe: &outgoingUIProbe{},
		saltados: []api.MailEnvioSaltado{
			{MailScheduled: api.MailScheduled{ID: "s1", Subject: "Viejo", Recipients: []string{"a@b.eu"}}, Motivo: api.MotivoSaltadoTraspaso, Descartable: true},
		},
	}
	srv := &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: servicioConTodas(), port: &draftRevisionUIProbe{}}, outbox: out}
	b, w, _ := buzonConVentana(t, srv, fyne.NewSize(1280, 744))
	b.Arrancar(context.Background())

	a := avisoDe(t, b, b.P.T.T("scheduled.skippedNotice", nil))
	if a.Tono != ui.AvisoAdvertencia || a.RotuloAccion != b.P.T.T("scheduled.skippedView", nil) || a.AlPulsarAccion == nil {
		t.Fatalf("aviso inesperado: %+v", a)
	}
	// Pulsarlo abre «Programados» con la sección «No saldrán».
	a.AlPulsarAccion()
	if !hayTexto(w.Canvas(), b.P.T.T("scheduled.skippedTitle", nil)) {
		t.Fatal("pulsar «Ver» no abrió Programados con «No saldrán»")
	}
}

func TestProgramadosMuestraNoSaldranYPermiteQuitar(t *testing.T) {
	out := &outboxBovedaFalso{
		outgoingUIProbe: &outgoingUIProbe{},
		saltados: []api.MailEnvioSaltado{
			{MailScheduled: api.MailScheduled{ID: "a", Subject: "Por traspaso", Recipients: []string{"uno@x.eu"}}, Motivo: api.MotivoSaltadoTraspaso, Descartable: true},
			{MailScheduled: api.MailScheduled{ID: "b", Subject: "Dudoso"}, Motivo: api.MotivoSaltadoDudoso, Descartable: true},
			{MailScheduled: api.MailScheduled{ID: "c", Subject: "Cancelando"}, Motivo: api.MotivoSaltadoCancelando, Descartable: true},
			{MailScheduled: api.MailScheduled{ID: "d", Subject: "Salió"}, Motivo: api.MotivoSaltadoSalio, Descartable: true},
			{MailScheduled: api.MailScheduled{ID: "e", Subject: "No vale"}, Motivo: api.MotivoSaltadoNoVale, Descartable: false},
		},
	}
	srv := &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: servicioConTodas(), port: &draftRevisionUIProbe{}}, outbox: out}
	b, w, _ := buzonConVentana(t, srv, fyne.NewSize(1280, 744))
	b.verProgramados()

	for _, clave := range []string{
		"scheduled.skippedTitle",
		"scheduled.skippedTraspaso",
		"scheduled.skippedDudoso",
		"scheduled.skippedCancelando",
		"scheduled.skippedSalio",
		"scheduled.skippedNoVale",
	} {
		if !hayEnDialogo(w.Canvas(), b.P.T.T(clave, nil)) {
			t.Errorf("falta texto %s en «No saldrán»", clave)
		}
	}

	// Quitar el primero lo borra de la lista.
	quitar := ofrece(w, b.P.T.T("scheduled.skippedDiscard", nil))
	if quitar == nil {
		t.Fatal("falta botón «Quitar de la lista»")
	}
	test.Tap(quitar)
	if !slices.Equal(out.saltadosQuitados, []string{"a"}) {
		t.Fatalf("saltadosQuitados = %v", out.saltadosQuitados)
	}
	if hayEnDialogo(w.Canvas(), "Por traspaso") {
		t.Error("el saltado descartado sigue visible")
	}

	// Durante una fusión, quitar dice vault.releaseMerging y no rojo.
	out.errQuitarSaltado = api.ErrFusionEnCurso
	test.Tap(ofrece(w, b.P.T.T("scheduled.skippedDiscard", nil)))
	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoInfo || av.Titulo != b.P.T.T("vault.releaseMerging", nil) {
		t.Fatalf("fusión al quitar saltado: %+v", av)
	}

	// Si falla cargar «No saldrán», el diálogo sigue abierto sin esa sección.
	test.Tap(ofrece(w, b.P.T.T("common.close", nil)))
	out.errSaltados = errors.New("fallo lectura")
	b.verProgramados()
	if hayEnDialogo(w.Canvas(), b.P.T.T("scheduled.skippedTitle", nil)) {
		t.Error("no debería pintarse «No saldrán» cuando falla su lectura")
	}
}

func TestProgramadosMuestraRetenidosYPermiteEnviarOQuitar(t *testing.T) {
	futuro := time.Now().Add(48 * time.Hour)
	pasado := time.Now().Add(-time.Hour)
	out := &outboxBovedaFalso{
		outgoingUIProbe: &outgoingUIProbe{},
		retenidos: []privateMail.RetainedOutbound{
			retenidoDePrueba("r-env", "Presupuesto futuro", privateMail.RetenidoEnviar, futuro, false, false),
			retenidoDePrueba("r-ya", "Presupuesto vencido", privateMail.RetenidoEnviar, pasado, false, false),
			retenidoDePrueba("r-no", "No llegó", privateMail.RetenidoNoLlego, pasado, false, false),
			retenidoDePrueba("r-dud", "Dudoso", privateMail.RetenidoDudoso, pasado, false, false),
			retenidoDePrueba("r-prep", "Ya pedido", privateMail.RetenidoEnviar, futuro, true, false),
		},
	}
	srv := &privateOutgoingUIService{privateDraftService: &privateDraftService{servicioFalso: servicioConTodas(), port: &draftRevisionUIProbe{}}, outbox: out}
	b, w, _ := buzonConVentana(t, srv, fyne.NewSize(1280, 744))
	b.verProgramados()

	if !hayEnDialogo(w.Canvas(), b.P.T.T("scheduled.retainedTitle", nil)) ||
		!hayEnDialogo(w.Canvas(), b.P.T.T("scheduled.retainedBody", nil)) ||
		!hayEnDialogo(w.Canvas(), b.P.T.T("scheduled.retainedNoLlego", nil)) ||
		!hayEnDialogo(w.Canvas(), b.P.T.T("scheduled.retainedDudoso", nil)) {
		t.Fatal("faltan textos en «Del servidor, sin enviar»")
	}
	if hayEnDialogo(w.Canvas(), "Ya pedido") {
		t.Error("un retenido ya preparado no debe enseñarse")
	}

	// Enviar el primero pide confirmación con la fecha futura y luego llama a Prepare + Commit.
	test.Tap(ofrece(w, b.P.T.T("scheduled.retainedSend", nil)))
	if len(out.retPreparados) != 0 {
		t.Fatal("envió un retenido sin confirmar")
	}
	esperado := b.P.T.T("scheduled.retainedConfirmAt", map[string]any{"date": FechaLarga(b.P.Locale, futuro)})
	if !hayEnDialogo(w.Canvas(), esperado) {
		t.Fatalf("la confirmación no dice cuándo saldrá (%q)", esperado)
	}
	confirmar(t, b, "scheduled.retainedSend")
	if !slices.Equal(out.retPreparados, []string{"r-env"}) || len(out.commits) != 1 {
		t.Fatalf("retPreparados=%v commits=%d", out.retPreparados, len(out.commits))
	}
	avisoDe(t, b, b.P.T.T("scheduled.retainedQueued", nil))

	// Quitarlo si otro dispositivo ya lo pidió (envio_empezado): aviso info retainedDiscardStarted.
	out.errQuitarRet = motivoError{err: model.ErrSubmissionStarted, motivos: []string{"envio_empezado"}}
	test.Tap(ofrece(w, b.P.T.T("scheduled.skippedDiscard", nil)))
	av := ultimoAvisoCompleto(b)
	if av.Tono != ui.AvisoInfo || av.Titulo != b.P.T.T("scheduled.retainedDiscardStarted", nil) {
		t.Fatalf("descartar ya pedido: %+v", av)
	}
	out.errQuitarRet = nil

	// Enviar el vencido: confirmación dice «Saldrá ahora.» y maneja cada error del relevo.
	casos := []struct {
		nombre string
		setup  func()
		tono   ui.TonoAviso
		clave  string
	}{
		{"quitado fuera", func() {
			out.errPrepararRet = motivoError{err: model.ErrSubmissionStarted, motivos: []string{"envio_quitado"}}
		}, ui.AvisoAdvertencia, "scheduled.retainedRemoved"},
		{"ya pedido", func() {
			out.errPrepararRet = motivoError{err: model.ErrSubmissionStarted, motivos: []string{"envio_empezado"}}
		}, ui.AvisoInfo, "scheduled.retainedAlready"},
		{"pendiente al confirmar", func() { out.errCommitRet = errors.New("red caída") }, ui.AvisoAdvertencia, "scheduled.retainedPending"},
		{"cancelado al confirmar", func() { out.canceladoEnCommit = true }, ui.AvisoAdvertencia, "scheduled.retainedRemovedDraft"},
		{"fusión al preparar", func() { out.errPrepararRet = api.ErrFusionEnCurso }, ui.AvisoInfo, "vault.releaseMerging"},
	}
	for _, c := range casos {
		out.errPrepararRet, out.errCommitRet, out.canceladoEnCommit = nil, nil, false
		out.retenidos = []privateMail.RetainedOutbound{
			retenidoDePrueba("r-ya", "Presupuesto vencido", privateMail.RetenidoEnviar, pasado, false, false),
		}
		c.setup()
		for _, a := range b.P.Avisos.Avisos() {
			b.P.Avisos.Descartar(a)
		}
		if closeBtn := ofrece(w, b.P.T.T("common.close", nil)); closeBtn != nil {
			test.Tap(closeBtn)
		}
		b.verProgramados()
		test.Tap(ofrece(w, b.P.T.T("scheduled.retainedSend", nil)))
		if !hayEnDialogo(w.Canvas(), b.P.T.T("scheduled.retainedConfirmNow", nil)) {
			t.Fatalf("%s: la confirmación de un vencido no dice «Saldrá ahora.»", c.nombre)
		}
		confirmar(t, b, "scheduled.retainedSend")
		av := ultimoAvisoCompleto(b)
		if av.Tono != c.tono || av.Titulo != b.P.T.T(c.clave, nil) {
			t.Errorf("%s: aviso=%+v, quería tono=%v clave=%s", c.nombre, av, c.tono, c.clave)
		}
	}
}

type servicioProgramadosFusion struct {
	*servicioFalso
	err error
}

func (s *servicioProgramadosFusion) CancelOutbound(context.Context, string) error { return s.err }
func (s *servicioProgramadosFusion) Reschedule(context.Context, string, time.Time) error {
	return s.err
}

// TestProgramadosCancelarOReprogramarDuranteFusionNoDiceYaHaSalido vigila D6 en «Programados»:
// cancelar, adelantar o reprogramar durante una fusión dice `vault.releaseMerging` sin rojo,
// nunca «ya no se puede cancelar; el correo ha salido» ni «ya no se puede reprogramar».
func TestProgramadosCancelarOReprogramarDuranteFusionNoDiceYaHaSalido(t *testing.T) {
	fusion503 := fmt.Errorf("valla: %w", &api.Error{Status: http.StatusServiceUnavailable, Body: `{"error":{"code":"private_storage_admission_closed"}}`})
	for _, errFusion := range []error{api.ErrFusionEnCurso, fusion503} {
		base := servicioConTodas()
		base.programados = []api.MailScheduled{{ID: "p1", Subject: "Informe", Recipients: []string{"g@example.org"}, ReleaseAt: time.Now().Add(48 * time.Hour)}}
		b, w, _ := buzonConVentana(t, &servicioProgramadosFusion{servicioFalso: base, err: errFusion}, fyne.NewSize(1280, 744))
		b.verProgramados()

		// 1. Cancelar durante fusión.
		test.Tap(ofrece(w, b.P.T.T("common.cancel", nil)))
		av := ultimoAvisoCompleto(b)
		if av.Tono != ui.AvisoInfo || av.Titulo != b.P.T.T("vault.releaseMerging", nil) {
			t.Fatalf("cancelar en fusión (%v): aviso=%+v", errFusion, av)
		}
		if strings.Contains(av.Titulo, b.P.T.T("scheduled.cancelGone", nil)) {
			t.Fatal("dijo erróneamente «el correo ha salido»")
		}

		// 2. Adelantar («Enviar ahora») durante fusión.
		test.Tap(ofrece(w, b.P.T.T("scheduled.sendNow", nil)))
		test.Tap(ofrece(w, b.P.T.T("scheduled.sendNow", nil)))
		av = ultimoAvisoCompleto(b)
		if av.Tono != ui.AvisoInfo || av.Titulo != b.P.T.T("vault.releaseMerging", nil) {
			t.Fatalf("enviar ahora en fusión (%v): aviso=%+v", errFusion, av)
		}

		// 3. Reprogramar («Editar hora» -> «Guardar hora») durante fusión.
		test.Tap(ofrece(w, b.P.T.T("scheduled.editTime", nil)))
		test.Tap(ofrece(w, b.P.T.T("scheduled.saveTime", nil)))
		av = ultimoAvisoCompleto(b)
		if av.Tono != ui.AvisoInfo || av.Titulo != b.P.T.T("vault.releaseMerging", nil) {
			t.Fatalf("reprogramar en fusión (%v): aviso=%+v", errFusion, av)
		}
		// La edición sigue abierta con su botón «Guardar hora» para reintentarla al acabar.
		if ofrece(w, b.P.T.T("scheduled.saveTime", nil)) == nil {
			t.Error("la edición de hora se cerró durante la fusión")
		}
	}
}

func ultimoAvisoCompleto(b *Buzon) *ui.Aviso {
	av := b.P.Avisos.Avisos()
	if len(av) == 0 {
		return &ui.Aviso{}
	}
	return av[len(av)-1]
}
