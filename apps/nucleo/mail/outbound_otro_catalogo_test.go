// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// relevoFalso es el relevo de envíos privados (services/mail) visto desde el
// dispositivo. Contesta como el transporte de verdad: sus centinelas llegan como
// *api.Error con el estado HTTP y el código del servicio (private_submission.go).
type relevoFalso struct {
	recibos map[string]model.SubmissionReceipt
	// caido: el relevo no contesta (503) a nada.
	caido bool
	// errorRecibo y errorControl se devuelven una vez, sin aplicar nada.
	errorRecibo, errorControl *api.Error
	// errorRegistro se devuelve a cada Register, sin registrar nada.
	errorRegistro *api.Error
	// perderRespuesta: el Control se aplica y la respuesta no llega.
	perderRespuesta bool
	// moverControl: otro dispositivo mueve el control justo antes del próximo Control.
	moverControl bool
	// Lo que pasó: Control que cambiaron algo, llamadas a Control y registros.
	controles, llamadasControl, registros int
}

func nuevoRelevo() *relevoFalso {
	return &relevoFalso{recibos: map[string]model.SubmissionReceipt{}}
}

func errorDelRelevo(status int, code string) *api.Error {
	return &api.Error{Status: status, URL: "https://mail.invalid/private-storage/submissions", Body: `{"error":{"code":"` + code + `"}}`}
}

func controlAlAzar() string {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	return hex.EncodeToString(raw)
}

func (f *relevoFalso) Submit(context.Context, model.Submission, io.Reader, int64) (model.SubmissionReceipt, error) {
	return model.SubmissionReceipt{}, errors.New("el relevo falso no entrega: nada de estas pruebas debe salir")
}

func (f *relevoFalso) Receipt(_ context.Context, op string) (model.SubmissionReceipt, error) {
	if f.caido {
		return model.SubmissionReceipt{}, errorDelRelevo(503, "private_mail_submission_unavailable")
	}
	if err := f.errorRecibo; err != nil {
		f.errorRecibo = nil
		return model.SubmissionReceipt{}, err
	}
	receipt, ok := f.recibos[op]
	if !ok {
		return model.SubmissionReceipt{}, errorDelRelevo(404, "not_found")
	}
	receipt.States = slices.Clone(receipt.States)
	return receipt, nil
}

func (f *relevoFalso) Register(_ context.Context, registration model.SubmissionRegistration) (model.SubmissionReceipt, error) {
	if f.caido {
		return model.SubmissionReceipt{}, errorDelRelevo(503, "private_mail_submission_unavailable")
	}
	if f.errorRegistro != nil {
		return model.SubmissionReceipt{}, f.errorRegistro
	}
	input := registration.Input
	if existing, ok := f.recibos[input.Operation]; ok {
		if existing.Fingerprint != registration.Fingerprint {
			return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_submission_changed")
		}
		if existing.Generation == 1 && existing.Control != input.Control {
			return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_control_changed")
		}
		return f.Receipt(context.Background(), input.Operation)
	}
	f.registros++
	states := make([]string, len(input.Recipients))
	for i := range states {
		states[i] = "ready"
	}
	f.recibos[input.Operation] = model.SubmissionReceipt{Operation: input.Operation, Fingerprint: registration.Fingerprint, States: states, Generation: 1, Control: input.Control}
	return f.Receipt(context.Background(), input.Operation)
}

func (f *relevoFalso) Control(_ context.Context, change model.SubmissionControlChange) (model.SubmissionReceipt, error) {
	f.llamadasControl++
	if f.caido {
		return model.SubmissionReceipt{}, errorDelRelevo(503, "private_mail_submission_unavailable")
	}
	if err := f.errorControl; err != nil {
		f.errorControl = nil
		return model.SubmissionReceipt{}, err
	}
	receipt, ok := f.recibos[change.Operation]
	if !ok {
		return model.SubmissionReceipt{}, errorDelRelevo(404, "not_found")
	}
	if f.moverControl {
		f.moverControl = false
		receipt.Generation++
		receipt.Control = controlAlAzar()
		f.recibos[change.Operation] = receipt
	}
	switch {
	case receipt.Fingerprint != change.Fingerprint:
		return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_submission_changed")
	case receipt.Generation == change.Generation+1 && receipt.Control == change.NextControl && receipt.Canceled == change.Cancel:
		return f.Receipt(context.Background(), change.Operation)
	case receipt.Generation != change.Generation || receipt.Control != change.Control:
		return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_control_changed")
	case receipt.Canceled || !soloListoOFallido(receipt.States):
		return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_delivery_started")
	}
	receipt.Generation++
	receipt.Control = change.NextControl
	receipt.Canceled = change.Cancel
	if change.Cancel {
		for i := range receipt.States {
			receipt.States[i] = "canceled"
		}
	}
	f.recibos[change.Operation] = receipt
	f.controles++
	if f.perderRespuesta {
		f.perderRespuesta = false
		return model.SubmissionReceipt{}, errors.New("se perdió la respuesta del relevo")
	}
	return f.Receipt(context.Background(), change.Operation)
}

// estados pone en el relevo el estado de cada destinatario de op, como si alguien
// lo estuviera enviando o ya lo hubiera enviado.
func (f *relevoFalso) estados(op, state string) {
	receipt := f.recibos[op]
	for i := range receipt.States {
		receipt.States[i] = state
	}
	f.recibos[op] = receipt
}

// traspaso es la bóveda recién abierta (f.repo, con su destino propio) que comparte
// el diario con lo que dejó otro catálogo, y el relevo de los dos.
type traspaso struct {
	f      *importFixture
	relevo *relevoFalso
}

func nuevoTraspaso(t *testing.T) *traspaso {
	t.Helper()
	f := setupDrafts(t, "sent", "scheduled")
	relevo := nuevoRelevo()
	propio := f.crypto.binding.Target
	f.repo.cfg.DestinoPropio = &propio
	f.repo.cfg.Submission = relevo
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	return &traspaso{f: f, relevo: relevo}
}

// deOtroCatalogo programa un envío en otro catálogo (el de Matrix, o el de una
// bóveda que se vació si destino no es nil), con su propio diario y el mismo
// relevo, y deja su fila en el diario de la bóveda con el MIME preparado, como la
// encuentra la bóveda en el diario compartido de la web. retocar cambia la fila
// antes de dejarla.
func (b *traspaso) deOtroCatalogo(t *testing.T, asunto string, destino *storage.PublicationTarget, retocar func(*outboundIntent)) string {
	t.Helper()
	otro := newCryptoFixture()
	otro.binding.Target = storage.PublicationTarget{RoomID: "!matrix:test", DeviceID: "MATRIXWEB"}
	if destino != nil {
		otro.binding.Target = *destino
	}
	otro.binding.Rooms = []string{otro.binding.Target.RoomID}
	diario, err := offline.OpenWithSecrets(t.TempDir(), &authtest.Secrets{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := b.f.cfg
	cfg.Crypto, cfg.Journal, cfg.Files = otro, diario, nil
	cfg.Submission, cfg.AuthorizeSubmission = b.relevo, func(context.Context) error { return nil }
	cfg.DestinoPropio = destino
	repo, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := repo.ImportRetainedSource(t.Context(), b.f.source); err != nil {
		t.Fatal(err)
	}
	raw := revisionMIME(t, asunto)
	attempt, err := repo.PrepareOutbound(t.Context(), api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: raw, Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if status, err := repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Queued {
		t.Fatal("el otro catálogo no lo dejó programado", status, err)
	}
	var work outboundIntent
	if found, err := diario.Read(repo.outboundOwner(), outboundNamespace, attempt.Operation, &work); err != nil || !found || !work.Published || !work.Shared {
		t.Fatal("la fila del otro catálogo no quedó publicada y compartida", found, err)
	}
	staged, err := b.f.repo.cfg.Journal.StageFile(t.Context(), b.f.repo.outboundOwner(), outboundStage, bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	work.Source = &staged
	if retocar != nil {
		retocar(&work)
	}
	if err := b.f.repo.cfg.Journal.Write(b.f.repo.outboundOwner(), outboundNamespace, attempt.Operation, work); err != nil {
		t.Fatal(err)
	}
	return attempt.Operation
}

// propio programa un envío desde la bóveda misma.
func (b *traspaso) propio(t *testing.T, asunto string) string {
	t.Helper()
	attempt, err := b.f.repo.PrepareOutbound(t.Context(), api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: revisionMIME(t, asunto), Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if status, err := b.f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Queued {
		t.Fatal("la bóveda no lo dejó programado", status, err)
	}
	return attempt.Operation
}

// reescribirSin deja la fila como la reescribe una versión que no conoce esos
// campos: los pierde.
func (b *traspaso) reescribirSin(t *testing.T, op string, campos ...string) {
	t.Helper()
	var raw map[string]json.RawMessage
	if found, err := b.f.repo.cfg.Journal.Read(b.f.repo.outboundOwner(), outboundNamespace, op, &raw); err != nil || !found {
		t.Fatal(found, err)
	}
	for _, campo := range campos {
		delete(raw, campo)
	}
	if err := b.f.repo.cfg.Journal.Write(b.f.repo.outboundOwner(), outboundNamespace, op, raw); err != nil {
		t.Fatal(err)
	}
}

func (b *traspaso) fila(t *testing.T, op string) (outboundIntent, bool) {
	t.Helper()
	var work outboundIntent
	found, err := b.f.repo.cfg.Journal.Read(b.f.repo.outboundOwner(), outboundNamespace, op, &work)
	if err != nil {
		t.Fatal(err)
	}
	return work, found
}

func (b *traspaso) registro(t *testing.T, op string) (envioCancelado, bool) {
	t.Helper()
	var registro envioCancelado
	found, err := b.f.repo.cfg.Journal.Read(b.f.repo.outboundOwner(), envioCanceladoNamespace, op, &registro)
	if err != nil {
		t.Fatal(err)
	}
	return registro, found
}

func (b *traspaso) saltados(t *testing.T) map[string]api.MailEnvioSaltado {
	t.Helper()
	saltados, err := b.f.repo.EnviosSaltados(t.Context())
	if err != nil {
		t.Fatal("EnviosSaltados:", err)
	}
	out := map[string]api.MailEnvioSaltado{}
	for _, saltado := range saltados {
		out[saltado.ID] = saltado
	}
	return out
}

// El caso 5 de la ADR 0087: lo que Matrix dejó programado, en el diario que la
// bóveda comparte con él en la web. Su mensaje y su trabajo están en el catálogo de
// Matrix, que la bóveda no lee, así que no podía salir; y reconciliarlo daba
// ErrConflict, con lo que «Programados» no abría. Se cancela en el relevo, se
// retira y queda en «No saldrán» con su asunto, hasta que la persona lo quita
// (junto con el MIME que preparó este dispositivo).
//
// VISTO EN ROJO (2026-12-07): sin el resolver en DiscoverOutbound, «no se canceló
// en el relevo: {… Canceled:false}, controles=0», «la fila sigue en el diario y
// cuenta como pendiente» y «no queda en «No saldrán» como cancelado al traspasar:
// {… Motivo:cancelando}»; sin el resolver y sin saltarla en el descubrimiento,
// ««Programados» no abre: mail: concurrent private revisions require resolution».
func TestUnEnvioDeOtroCatalogoSeCancelaYNoCierraProgramados(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	fila, _ := b.fila(t, op)

	scheduled, err := b.f.repo.Scheduled(t.Context())
	if err != nil {
		t.Fatal("«Programados» no abre:", err)
	}
	if len(scheduled) != 0 {
		t.Errorf("lo de otro catálogo sale como programado de la bóveda: %v", scheduled)
	}
	if receipt := b.relevo.recibos[op]; !receipt.Canceled || b.relevo.controles != 1 {
		t.Errorf("no se canceló en el relevo: %+v, controles=%d", receipt, b.relevo.controles)
	}
	if _, sigue := b.fila(t, op); sigue {
		t.Error("la fila sigue en el diario y cuenta como pendiente")
	}
	saltado, ok := b.saltados(t)[op]
	if !ok || saltado.Motivo != api.MotivoSaltadoTraspaso || !saltado.Descartable || saltado.Subject != "Programado en Matrix" {
		t.Errorf("no queda en «No saldrán» como cancelado al traspasar: %+v", saltado)
	}
	if pending, err := b.f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("sigue pendiente de enviar: %v %v", pending, err)
	}
	if _, err := b.f.repo.cfg.Journal.OpenStagedFile(t.Context(), b.f.repo.outboundOwner(), outboundStage, *fila.Source); err != nil {
		t.Errorf("se borró el MIME preparado, la única copia accesible: %v", err)
	}
	if err := b.f.repo.DescartarEnvioSaltado(t.Context(), op); err != nil {
		t.Fatal("no se puede quitar de la lista:", err)
	}
	if _, ok := b.saltados(t)[op]; ok {
		t.Error("quitado, sigue en la lista")
	}
	if _, err := b.f.repo.cfg.Journal.OpenStagedFile(t.Context(), b.f.repo.outboundOwner(), outboundStage, *fila.Source); err == nil {
		t.Error("quitado de la lista, su MIME preparado sigue en el dispositivo")
	}
}

// Sin destino propio (el Mail de Matrix, o la bóveda que no dio el suyo) no se sabe
// qué es de otro catálogo: no se cancela nada.
//
// VISTO EN ROJO (2026-12-07), con cancelaAjenos tomando el destino del catálogo
// cuando no hay propio: «se canceló sin destino propio: 1 llamadas» y «se retiró
// la fila sin destino propio».
func TestSinDestinoPropioNoSeCancelaNada(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	b.f.repo.cfg.DestinoPropio = nil

	_ = b.f.repo.DiscoverOutbound(t.Context())
	if b.relevo.llamadasControl != 0 {
		t.Errorf("se canceló sin destino propio: %d llamadas", b.relevo.llamadasControl)
	}
	if _, sigue := b.fila(t, op); !sigue {
		t.Error("se retiró la fila sin destino propio")
	}
}

// Sin transporte del relevo no se puede vallar el envío: no se toca nada. La fila
// solo se lista («cancelando»), y no cierra «Programados» ni sale.
//
// VISTO EN ROJO (2026-12-07), sin apartar las de otro catálogo en recorrerEnvios:
// ««Programados» no abre sin relevo: [{… Programado en Matrix …}] <nil>» (salía
// como programado de la bóveda).
func TestSinTransporteNoSeCancelaNada(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	b.f.repo.cfg.Submission = nil

	if scheduled, err := b.f.repo.Scheduled(t.Context()); err != nil || len(scheduled) != 0 {
		t.Fatalf("«Programados» no abre sin relevo: %v %v", scheduled, err)
	}
	if _, sigue := b.fila(t, op); !sigue {
		t.Error("se retiró sin poder vallarlo en el relevo")
	}
	if receipt := b.relevo.recibos[op]; receipt.Canceled || b.relevo.llamadasControl != 0 {
		t.Errorf("se tocó el relevo sin transporte: %+v", receipt)
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoCancelando || !saltado.Descartable {
		t.Errorf("no se lista como «cancelando»: %+v", saltado)
	}
}

// Sin transporte del relevo, un envío que hay que reconciliar con él deja
// «Programados» con un error, no con un puntero nulo que tumba el proceso: el
// propio, con su fila o solo en el catálogo (por adoptar), y el de otro catálogo
// cuando no hay destino propio con el que saberlo (el Mail de Matrix).
//
// VISTO EN ROJO (2026-12-07): sin la guarda de synchronizeSharedOutbound, «panic:
// runtime error: invalid memory address or nil pointer dereference» en «solo en el
// catálogo»; sin la de ensureSharedOutbound, el mismo panic en «de otro catálogo,
// sin destino propio».
func TestSinTransporteNingunEnvioTumbaProgramados(t *testing.T) {
	t.Parallel()
	for _, caso := range []struct {
		nombre       string
		sinFila      bool
		otroCatalogo bool
	}{{"con su fila", false, false}, {"solo en el catálogo", true, false}, {"de otro catálogo, sin destino propio", false, true}} {
		t.Run(caso.nombre, func(t *testing.T) {
			b := nuevoTraspaso(t)
			if caso.otroCatalogo {
				b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
				b.f.repo.cfg.DestinoPropio = nil
			} else {
				op := b.propio(t, "Programado aquí")
				if caso.sinFila {
					if err := b.f.repo.cfg.Journal.Delete(b.f.repo.outboundOwner(), outboundNamespace, op); err != nil {
						t.Fatal(err)
					}
				}
			}
			b.f.repo.cfg.Submission = nil
			if _, err := b.f.repo.Scheduled(t.Context()); !errors.Is(err, ErrNotReady) {
				t.Errorf("sin relevo, «Programados»: %v", err)
			}
		})
	}
}

// Ningún envío de la bóveda se cancela como de otro catálogo, esté como esté.
//
// VISTO EN ROJO (2026-12-07), «se canceló un envío propio: 1 llamadas»: con
// deOtroCatalogo sin mirar las cabezas, en «compartido sin destino» y «publicado
// sin destino»; con candidataAjena sin mirar el destino, en «con destino propio»;
// sin mirar si se publicó, en «sin publicar»; y sin mirar las ingestas, en «con su
// mensaje a medio publicar».
func TestUnEnvioPropioDeLaBovedaNoSeCancelaNunca(t *testing.T) {
	t.Parallel()
	sinDestino := func(t *testing.T, b *traspaso, op string) { b.reescribirSin(t, op, "destino") }
	casos := map[string]func(t *testing.T, b *traspaso) string{
		"sin publicar": func(t *testing.T, b *traspaso) string {
			attempt, err := b.f.repo.PrepareOutbound(t.Context(), api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: revisionMIME(t, "Sin publicar"), Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)})
			if err != nil {
				t.Fatal(err)
			}
			sinDestino(t, b, attempt.Operation)
			// Como si fuera de Matrix: aun así, lo que no se publicó en ningún catálogo
			// lo publica esta bóveda (la excepción a «no saldrán»).
			return attempt.Operation
		},
		"compartido sin destino": func(t *testing.T, b *traspaso) string {
			op := b.propio(t, "Compartido por una versión vieja")
			sinDestino(t, b, op)
			return op
		},
		"publicado sin destino": func(t *testing.T, b *traspaso) string {
			op := b.propio(t, "Publicado y aún sin compartir")
			b.reescribirSin(t, op, "destino", "shared")
			return op
		},
		"con destino propio": func(t *testing.T, b *traspaso) string {
			propio := b.f.crypto.binding.Target
			return b.deOtroCatalogo(t, "Lleva el destino de esta bóveda", nil, func(work *outboundIntent) { work.Destino = &propio })
		},
		"con su mensaje a medio publicar": func(t *testing.T, b *traspaso) string {
			op := b.deOtroCatalogo(t, "Su ingesta no ha terminado", nil, nil)
			if err := b.f.repo.cfg.Journal.Write(b.f.repo.outboundOwner(), ingestNamespace, "outbound_queue_"+op, map[string]any{"v": 1}); err != nil {
				t.Fatal(err)
			}
			return op
		},
	}
	for nombre, preparar := range casos {
		t.Run(nombre, func(t *testing.T) {
			b := nuevoTraspaso(t)
			op := preparar(t, b)
			antes, _ := b.fila(t, op)
			_ = b.f.repo.DiscoverOutbound(t.Context())
			if b.relevo.llamadasControl != 0 || b.relevo.recibos[op].Canceled {
				t.Fatalf("se canceló un envío propio: %d llamadas", b.relevo.llamadasControl)
			}
			despues, sigue := b.fila(t, op)
			if !sigue || despues.Proposal != nil && despues.Proposal.Traspaso || antes.Canceled != despues.Canceled {
				t.Fatalf("se retiró o se tocó un envío propio: %v %+v", sigue, despues.Proposal)
			}
			if _, registrado := b.registro(t, op); registrado {
				t.Fatal("un envío propio quedó en «No saldrán»")
			}
		})
	}
}

// Una pestaña con una versión vieja reescribe la fila con su estructura y pierde el
// destino. La guarda de verdad son las cabezas del catálogo: su trabajo y su mensaje
// están aquí, así que no es de otro catálogo, y sigue en «Programados».
//
// VISTO EN ROJO (2026-12-07), con deOtroCatalogo sin mirar las cabezas: «una fila
// propia reescrita sin destino se canceló: 1 llamadas».
func TestUnaFilaPropiaReescritaSinDestinoNoSeCancela(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.propio(t, "Programado en la bóveda")
	if work, _ := b.fila(t, op); work.Destino == nil || *work.Destino != b.f.crypto.binding.Target {
		t.Fatal("la bóveda no marcó su fila con su destino", work.Destino)
	}
	b.reescribirSin(t, op, "destino")

	scheduled, err := b.f.repo.Scheduled(t.Context())
	if b.relevo.llamadasControl != 0 {
		t.Fatalf("una fila propia reescrita sin destino se canceló: %d llamadas", b.relevo.llamadasControl)
	}
	if err != nil || len(scheduled) != 1 || scheduled[0].ID != op {
		t.Errorf("no sigue en «Programados»: %v %v", scheduled, err)
	}
}

// Una intención de escritura pendiente del trabajo o del mensaje (aún no está en el
// catálogo, pero va a estar) basta para que no sea de otro catálogo.
//
// VISTO EN ROJO (2026-12-07), con deOtroCatalogo sin mirar las escrituras: «con una
// escritura pendiente de outbound se tomó por ajeno» y lo mismo con la de message.
func TestUnaEscrituraPendienteNoDejaCancelar(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	work, _ := b.fila(t, op)
	s := b.f.repo.catalogo
	ix, err := b.f.repo.indexarAjenos(s)
	if err != nil {
		t.Fatal(err)
	}
	if !b.f.repo.deOtroCatalogo(work, ix, s) {
		t.Fatal("sin nada pendiente, no se tomó por ajeno")
	}
	for _, tipo := range []string{"outbound", "message"} {
		id := op
		if tipo == "message" {
			id = work.Message.ID
		}
		con := *ix
		con.escrituras = map[string]bool{objectID(tipo, id): true}
		if b.f.repo.deOtroCatalogo(work, &con, s) {
			t.Errorf("con una escritura pendiente de %s se tomó por ajeno", tipo)
		}
	}
}

// Lo que la persona canceló desde Matrix se retira sin aviso: no salió, que es lo que
// se había dicho de él, y no se registra como cancelado por el traspaso.
//
// Lo que ya salió, no: queda en «No saldrán» como «salió», con su MIME. Mientras el
// relevo no contestaba se enseñaba como «se está cancelando», y otro dispositivo con
// el trabajo pudo enviarlo; la bóveda no lee lo enviado de Matrix, así que retirarlo
// en silencio lo hacía desaparecer sin rastro, y quien lo diera por no enviado lo
// escribiría otra vez. Si la persona pulsa «Quitar» sobre el «cancelando» y resulta
// que salió, se queda con su porqué: lo tiene que ver antes de que se vaya.
//
// VISTO EN ROJO (2026-12-07): registrando siempre, «lo canceló otro queda en «No
// saldrán»: traspaso»; sin el resolver, «la fila no se retiró».
// VISTO EN ROJO (2026-12-13), retirando lo que salió sin registro, como antes: «ya
// salió no queda en «No saldrán» como «salió»: {…} false» y «se borró su MIME
// preparado: offline: staged file is missing, changed or incomplete»; y al quitar el
// «cancelando», «se fue de la lista sin decir que salió: {…} false».
func TestUnEnvioDeOtroCatalogoYaSalidoDejaRastro(t *testing.T) {
	t.Parallel()
	for _, caso := range []string{"ya salió", "salió mientras se cancelaba", "lo canceló otro"} {
		t.Run(caso, func(t *testing.T) {
			b := nuevoTraspaso(t)
			op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
			fila, _ := b.fila(t, op)
			switch caso {
			case "ya salió":
				b.relevo.estados(op, "accepted")
			case "salió mientras se cancelaba":
				// El relevo no contesta: se enseña como «cancelando». Otro dispositivo lo
				// envía entretanto, y la persona pulsa «Quitar» cuando el relevo vuelve.
				b.relevo.caido = true
				_ = b.f.repo.DiscoverOutbound(t.Context())
				if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoCancelando {
					t.Fatalf("no se enseñó como «cancelando»: %+v", saltado)
				}
				b.relevo.caido = false
				b.relevo.estados(op, "accepted")
				if err := b.f.repo.DescartarEnvioSaltado(t.Context(), op); err != nil {
					t.Fatal(err)
				}
				if saltado, sigue := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoSalio {
					t.Fatalf("se fue de la lista sin decir que salió: %+v %v", saltado, sigue)
				}
			default:
				receipt := b.relevo.recibos[op]
				receipt.Generation++
				receipt.Control = controlAlAzar()
				receipt.Canceled = true
				b.relevo.recibos[op] = receipt
				b.relevo.estados(op, "canceled")
			}
			if _, err := b.f.repo.Scheduled(t.Context()); err != nil {
				t.Fatal(err)
			}
			if _, sigue := b.fila(t, op); sigue {
				t.Error("la fila no se retiró")
			}
			if b.relevo.llamadasControl != 0 {
				t.Errorf("se intentó cancelar lo que ya estaba decidido: %d", b.relevo.llamadasControl)
			}
			saltado, enLista := b.saltados(t)[op]
			_, mimeErr := b.f.repo.cfg.Journal.OpenStagedFile(t.Context(), b.f.repo.outboundOwner(), outboundStage, *fila.Source)
			if caso == "lo canceló otro" {
				if enLista {
					t.Errorf("%s queda en «No saldrán»: %s", caso, saltado.Motivo)
				}
				if mimeErr == nil {
					t.Error("su MIME preparado se queda sin que nadie pueda verlo")
				}
				return
			}
			if saltado.Motivo != api.MotivoSaltadoSalio || !saltado.Descartable || saltado.Subject != "Programado en Matrix" {
				t.Errorf("%s no queda en «No saldrán» como «salió»: %+v %v", caso, saltado, enLista)
			}
			if mimeErr != nil {
				t.Errorf("se borró su MIME preparado: %v", mimeErr)
			}
			// Visto, se quita como cualquier registro, y su MIME con él.
			if err := b.f.repo.DescartarEnvioSaltado(t.Context(), op); err != nil {
				t.Fatal(err)
			}
			if _, sigue := b.saltados(t)[op]; sigue {
				t.Error("quitado, sigue en la lista")
			}
			if _, err := b.f.repo.cfg.Journal.OpenStagedFile(t.Context(), b.f.repo.outboundOwner(), outboundStage, *fila.Source); err == nil {
				t.Error("quitado, su MIME se queda sin que nadie pueda verlo")
			}
		})
	}
}

// Lo que alguien ya está enviando no se puede cancelar: nunca se borra en silencio.
// Queda como «dudoso» (puede que haya salido), y la fila se retira.
//
// VISTO EN ROJO (2026-12-07): sin el resolver, «se quedó la fila: true» y «no
// queda como «dudoso»: {… Motivo:cancelando}» en los tres casos; tratando
// delivery_started como reintentable, lo mismo en «empezó al cancelar».
func TestUnEnvioEnVueloQuedaComoDudoso(t *testing.T) {
	t.Parallel()
	for _, caso := range []string{"sending", "uncertain", "empezó al cancelar"} {
		t.Run(caso, func(t *testing.T) {
			b := nuevoTraspaso(t)
			op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
			if caso == "empezó al cancelar" {
				b.relevo.errorControl = errorDelRelevo(409, "private_mail_delivery_started")
			} else {
				b.relevo.estados(op, caso)
			}
			if _, err := b.f.repo.Scheduled(t.Context()); err != nil {
				t.Fatal("«Programados» no abre:", err)
			}
			if _, sigue := b.fila(t, op); sigue {
				t.Errorf("se quedó la fila: %v", sigue)
			}
			if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoDudoso || !saltado.Descartable {
				t.Errorf("no queda como «dudoso»: %+v", saltado)
			}
		})
	}
}

// Matrix se cayó entre preparar el envío y registrarlo en el relevo: el relevo no
// lo conoce (404), pero un dispositivo viejo con el trabajo podría registrarlo y
// enviarlo. Se registra con la generación 1 y se cancela.
//
// VISTO EN ROJO (2026-12-07), tratando el 404 como un error más: «no se registró y
// canceló en el relevo: {… Generation:0 …} registros=0» y «no queda como cancelado
// al traspasar: {… Motivo:dudoso}».
func TestUnEnvioNoRegistradoSeRegistraYSeCancela(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Preparado y sin registrar", nil, func(work *outboundIntent) {
		work.Shared, work.Receipt, work.Proposal, work.Nonce = false, nil, nil, nil
		work.Input.Generation, work.Input.Control = 0, ""
	})
	delete(b.relevo.recibos, op)
	b.relevo.registros = 0

	if _, err := b.f.repo.Scheduled(t.Context()); err != nil {
		t.Fatal(err)
	}
	if receipt := b.relevo.recibos[op]; !receipt.Canceled || b.relevo.registros != 1 {
		t.Errorf("no se registró y canceló en el relevo: %+v registros=%d", receipt, b.relevo.registros)
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("no queda como cancelado al traspasar: %+v", saltado)
	}
}

// Con el relevo caído, abrir el correo y «Programados» no dependen de él. La fila
// espera sin salir ni contar como programada, se lista como «cancelando», y se
// cancela en cuanto el relevo vuelve.
//
// VISTO EN ROJO (2026-12-07): sin apartar las de otro catálogo en recorrerEnvios,
// ««Programados» depende del relevo: [{… Programado en Matrix …}] <nil>»; sin
// saltarla en discoverLocalOutbound, «una fila de otro catálogo cierra el
// descubrimiento: HTTP 503 Service Unavailable en …» y lo mismo en «Programados».
func TestSinRelevoElEnvioEsperaYSeLista(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	b.relevo.caido = true

	if err := b.f.repo.DiscoverOutbound(t.Context()); err != nil {
		t.Errorf("una fila de otro catálogo cierra el descubrimiento: %v", err)
	}
	if scheduled, err := b.f.repo.Scheduled(t.Context()); err != nil || len(scheduled) != 0 {
		t.Fatalf("«Programados» depende del relevo: %v %v", scheduled, err)
	}
	if pending, err := b.f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("sale como pendiente de enviar: %v %v", pending, err)
	}
	if _, sigue := b.fila(t, op); !sigue {
		t.Fatal("se retiró sin vallarlo en el relevo")
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoCancelando || saltado.Subject != "Programado en Matrix" {
		t.Errorf("no se lista como «cancelando»: %+v", saltado)
	}
	b.relevo.caido = false
	if err := b.f.repo.DiscoverOutbound(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !b.relevo.recibos[op].Canceled {
		t.Error("vuelto el relevo, no se canceló")
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("vuelto el relevo, no queda como cancelado: %+v", saltado)
	}
}

// Se pierde la respuesta del Control: la propuesta estaba guardada antes de llamar,
// así que la pasada siguiente ve el recibo cancelado y sabe que fue el traspaso. El
// relevo no avanza otra generación.
//
// VISTO EN ROJO (2026-12-07), sin guardar la propuesta antes del Control: «tras
// perder la respuesta no queda como cancelado al traspasar: {… Motivo:}».
func TestCancelarTrasPerderLaRespuestaNoDuplica(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	b.relevo.perderRespuesta = true

	_ = b.f.repo.DiscoverOutbound(t.Context())
	if !b.relevo.recibos[op].Canceled {
		t.Fatal("el Control no llegó al relevo")
	}
	if _, sigue := b.fila(t, op); !sigue {
		t.Fatal("sin respuesta, se retiró como si se supiera")
	}
	if err := b.f.repo.DiscoverOutbound(t.Context()); err != nil {
		t.Fatal(err)
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("tras perder la respuesta no queda como cancelado al traspasar: %+v", saltado)
	}
	if receipt := b.relevo.recibos[op]; b.relevo.controles != 1 || receipt.Generation != 2 {
		t.Errorf("se repitió la cancelación: controles=%d generación=%d", b.relevo.controles, receipt.Generation)
	}
}

// Se cae justo después de que el relevo acepte la cancelación, antes de escribir el
// registro. La pasada siguiente ve el recibo cancelado y la propuesta de la bóveda
// en la fila: deja el registro, y la persona sabe que se canceló por el traspaso.
//
// VISTO EN ROJO (2026-12-07), sin mirar la propuesta propia en motivoCancelado:
// «no queda el registro: {…} false».
func TestCancelarYCaerAntesDelRegistroDejaElRegistro(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	work, _ := b.fila(t, op)
	if err := b.f.repo.proponerCancelacion(&work, b.relevo.recibos[op]); err != nil {
		t.Fatal(err)
	}
	if _, err := b.f.repo.controlAjeno(t.Context(), &work); err != nil {
		t.Fatal(err)
	}
	// Aquí se cayó: la fila sigue, con su propuesta, y no hay registro.

	if err := b.f.repo.DiscoverOutbound(t.Context()); err != nil {
		t.Fatal(err)
	}
	registro, found := b.registro(t, op)
	if !found || registro.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("no queda el registro: %+v %v", registro, found)
	}
	if _, sigue := b.fila(t, op); sigue {
		t.Error("la fila sigue en el diario")
	}
}

// Otro dispositivo cambió la hora en Matrix después de que esta fila se escribiera:
// el relevo tiene otra generación. La bóveda no lee el catálogo de Matrix; cancela
// lo que el recibo dice AHORA, y si alguien lo mueve otra vez entre medias, vuelve a
// pedirlo.
//
// VISTO EN ROJO (2026-12-07), proponiendo desde la generación de la fila: «no se
// canceló con el recibo actual: {… Generation:3 …} canceled=false» y «no queda como
// cancelado al traspasar: {… Motivo:cancelando}».
func TestUnControlMovidoSeCancelaConElReciboActual(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	receipt := b.relevo.recibos[op]
	receipt.Generation++
	receipt.Control = controlAlAzar()
	b.relevo.recibos[op] = receipt
	b.relevo.moverControl = true

	if _, err := b.f.repo.Scheduled(t.Context()); err != nil {
		t.Fatal(err)
	}
	if receipt := b.relevo.recibos[op]; !receipt.Canceled || receipt.Generation != 4 {
		t.Errorf("no se canceló con el recibo actual: %+v canceled=%v", receipt, receipt.Canceled)
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("no queda como cancelado al traspasar: %+v", saltado)
	}
}

// Lo que el relevo contesta y no se arregla repitiendo (un 400, otro envío con la
// misma operación, una época que ya no es la del servidor) no deja la fila
// reintentándose cada 30 s para siempre, contando como pendiente: se retira como
// «dudoso».
//
// VISTO EN ROJO (2026-12-07), tratando todo error como reintentable: «la fila se
// queda para siempre» en los cuatro casos.
func TestUnErrorPermanenteDelRelevoNoDejaLaFilaParaSiempre(t *testing.T) {
	t.Parallel()
	casos := map[string]func(*relevoFalso){
		"400 en el Control":       func(r *relevoFalso) { r.errorControl = errorDelRelevo(400, "bad_request") },
		"otro envío en el relevo": func(r *relevoFalso) { r.errorRecibo = errorDelRelevo(409, "private_mail_submission_changed") },
		"época cambiada":          func(r *relevoFalso) { r.errorRecibo = errorDelRelevo(409, "private_storage_snapshot_changed") },
		"otro 4xx":                func(r *relevoFalso) { r.errorControl = errorDelRelevo(422, "unprocessable") },
	}
	for nombre, preparar := range casos {
		t.Run(nombre, func(t *testing.T) {
			b := nuevoTraspaso(t)
			op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
			preparar(b.relevo)
			_ = b.f.repo.DiscoverOutbound(t.Context())
			if _, sigue := b.fila(t, op); sigue {
				t.Fatal("la fila se queda para siempre")
			}
			if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoDudoso {
				t.Errorf("no queda como «dudoso»: %+v", saltado)
			}
		})
	}
}

// Lo programado de una bóveda que se vació lleva el destino de aquella, en la que
// esta no puede publicar, y su mensaje está en el catálogo vaciado. Es lo que hace
// cierta la frase de «Vaciar»: los envíos programados que no han salido no saldrán.
//
// VISTO EN ROJO (2026-12-07): con candidataAjena tomando por propio todo destino
// válido, «mail: concurrent private revisions require resolution» al abrir
// «Programados»; sin el resolver, «lo programado de la bóveda vaciada no se
// canceló».
func TestUnaBovedaVaciadaCancelaSusProgramados(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	vaciada := storage.PublicationTarget{RoomID: "!boveda-vaciada:test", DeviceID: "pq-vaciada"}
	op := b.deOtroCatalogo(t, "Programado antes de vaciar", &vaciada, nil)
	if work, _ := b.fila(t, op); work.Destino == nil || *work.Destino != vaciada {
		t.Fatal("la bóveda vaciada no marcó su fila", work.Destino)
	}
	if _, err := b.f.repo.Scheduled(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !b.relevo.recibos[op].Canceled {
		t.Fatal("lo programado de la bóveda vaciada no se canceló")
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("no queda como cancelado: %+v", saltado)
	}
}

// Quitar de la lista uno que aún se está cancelando: si el relevo no contesta no se
// quita (sin la valla, «no saldrá» dejaría de ser cierto); si contesta algo que no
// se arregla, queda como «dudoso»; si se cancela, se quita.
//
// VISTO EN ROJO (2026-12-07), con DescartarEnvioSaltado borrando la fila como antes:
// «sin relevo, se quitó: <nil>» y «sin relevo, se borró la fila».
func TestDescartarUnaHuerfanaSinRelevoNoLaBorra(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
	b.relevo.caido = true
	if err := b.f.repo.DescartarEnvioSaltado(t.Context(), op); err == nil {
		t.Errorf("sin relevo, se quitó: %v", err)
	}
	if _, sigue := b.fila(t, op); !sigue {
		t.Fatal("sin relevo, se borró la fila")
	}
	b.relevo.caido = false
	b.relevo.errorControl = errorDelRelevo(400, "bad_request")
	if err := b.f.repo.DescartarEnvioSaltado(t.Context(), op); err != nil {
		t.Fatal(err)
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoDudoso {
		t.Errorf("un error permanente no lo deja como «dudoso»: %+v", saltado)
	}

	otro := b.deOtroCatalogo(t, "Otro programado en Matrix", nil, nil)
	b.relevo.caido = true
	_ = b.f.repo.DiscoverOutbound(t.Context()) // sigue «cancelando»
	b.relevo.caido = false
	if err := b.f.repo.DescartarEnvioSaltado(t.Context(), otro); err != nil {
		t.Fatal(err)
	}
	if !b.relevo.recibos[otro].Canceled {
		t.Error("quitado sin cancelarlo en el relevo")
	}
	if saltado, ok := b.saltados(t)[otro]; ok {
		t.Errorf("cancelado y quitado, sigue en la lista: %+v", saltado)
	}
}

// sinRegistrar deja la fila como la deja quien se cayó entre preparar y registrar
// en el relevo: sin compartir, sin generación, y el relevo sin saber nada de ella.
func (b *traspaso) sinRegistrar(op string, work *outboundIntent) {
	work.Shared, work.Receipt, work.Proposal, work.Nonce = false, nil, nil, nil
	work.Input.Generation, work.Input.Control = 0, ""
	delete(b.relevo.recibos, op)
}

// Un 409 que dice cómo está la cuenta en el servidor ahora, no qué le pasó al envío,
// no retira la fila sin la valla: un tropiezo al comprobar la entrada privada da
// private_mail_ingress_required, igual que una entrada que aún no está lista. La fila
// espera («cancelando») y se cancela en la pasada siguiente.
//
// VISTO EN ROJO (2026-12-07), con todo 409 que no es un control movido como
// permanente: «con private_mail_ingress_required se retiró sin vallarlo» y lo mismo
// con private_mail_delivery_in_flight, private_storage_migration_required y
// storage_identity_changed.
func TestUnConflictoPasajeroDelRelevoNoQuitaLaValla(t *testing.T) {
	t.Parallel()
	for _, code := range conflictosPasajeros {
		t.Run(code, func(t *testing.T) {
			b := nuevoTraspaso(t)
			op := b.deOtroCatalogo(t, "Programado en Matrix", nil, nil)
			b.relevo.errorRecibo = errorDelRelevo(409, code)
			_ = b.f.repo.DiscoverOutbound(t.Context())
			if _, sigue := b.fila(t, op); !sigue {
				t.Fatalf("con %s se retiró sin vallarlo", code)
			}
			if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoCancelando {
				t.Errorf("no espera como «cancelando»: %+v", saltado)
			}
			if err := b.f.repo.DiscoverOutbound(t.Context()); err != nil {
				t.Fatal(err)
			}
			if !b.relevo.recibos[op].Canceled {
				t.Error("en la pasada siguiente no se canceló")
			}
			if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
				t.Errorf("no queda como cancelado al traspasar: %+v", saltado)
			}
		})
	}
}

// Matrix se cayó entre publicar y registrar, y el relevo ya no deja registrarlo: el
// From dejó de ser de la cuenta (403, ErrFromNoAutorizado) o la dirección ya no
// existe (404). Nadie lo puede registrar, así que no salió ni saldrá: «traspaso». Se
// retira en la primera pasada, sin quedarse reintentando, y también si es la persona
// quien lo quita de la lista.
//
// VISTO EN ROJO (2026-12-07), sin registroImposible: con el 403 del Register como un
// fallo pasajero más, «quitarla de la lista no la quita: HTTP 403 Forbidden en …»; con
// el 404 como cualquier otro, «no queda como que no salió: {… Motivo:dudoso}».
func TestElRelevoQueNoDejaRegistrarloLoDaPorNoSalido(t *testing.T) {
	t.Parallel()
	for _, status := range []int{403, 404} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			b := nuevoTraspaso(t)
			op := b.deOtroCatalogo(t, "Publicado y sin registrar", nil, func(work *outboundIntent) { b.sinRegistrar(work.Attempt.Operation, work) })
			b.relevo.errorRegistro = errorDelRelevo(status, "x")
			if status == 403 {
				// Que lo quite la persona: tiene que poder, sin «Descartar y cerrar».
				b.relevo.caido = true
				_ = b.f.repo.DiscoverOutbound(t.Context())
				b.relevo.caido = false
				if err := b.f.repo.DescartarEnvioSaltado(t.Context(), op); err != nil {
					t.Fatal("quitarla de la lista no la quita:", err)
				}
				if _, sigue := b.fila(t, op); sigue {
					t.Fatal("con 403 la fila se quedó reintentándose")
				}
				if _, ok := b.saltados(t)[op]; ok {
					t.Error("quitada, sigue en la lista")
				}
				return
			}
			_ = b.f.repo.DiscoverOutbound(t.Context())
			if _, sigue := b.fila(t, op); sigue {
				t.Fatalf("con %d la fila se quedó reintentándose", status)
			}
			if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
				t.Errorf("no queda como que no salió: %+v", saltado)
			}
			if _, conocido := b.relevo.recibos[op]; conocido {
				t.Error("el relevo lo registró")
			}
		})
	}
}

// Una bóveda que se vació dejó un envío preparado y sin confirmar (se cayó entre
// preparar y confirmar). Lleva el destino de aquella, así que no es de esta aunque no
// llegara a publicarse: se cancela y no sale, como dice «Vaciar».
//
// VISTO EN ROJO (2026-12-07), con candidataAjena exigiendo que se publicara o se
// compartiera: «la bóveda nueva lo da como pendiente de enviar: [{…}]» y «no se
// canceló en el relevo».
func TestUnaBovedaVaciadaCancelaLoQueNoLlegoAPublicar(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	vaciada := storage.PublicationTarget{RoomID: "!boveda-vaciada:test", DeviceID: "pq-vaciada"}
	op := b.deOtroCatalogo(t, "Preparado antes de vaciar", &vaciada, func(work *outboundIntent) {
		b.sinRegistrar(work.Attempt.Operation, work)
		work.Published = false
	})
	if pending, err := b.f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("la bóveda nueva lo da como pendiente de enviar: %v %v", pending, err)
	}
	if _, err := b.f.repo.Scheduled(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !b.relevo.recibos[op].Canceled {
		t.Fatal("no se canceló en el relevo")
	}
	if saltado := b.saltados(t)[op]; saltado.Motivo != api.MotivoSaltadoTraspaso {
		t.Errorf("no queda como cancelado: %+v", saltado)
	}
}
