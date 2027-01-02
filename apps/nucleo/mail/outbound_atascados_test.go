// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// parteDeClave es un trozo de la ruta con la que el diario en ficheros guarda una
// clave (offline.clave): el principio del hash de cada parte.
func parteDeClave(parte string) string {
	suma := sha256.Sum256([]byte(parte))
	return hex.EncodeToString(suma[:16])
}

// taponarEspacio deja un fichero donde el diario guarda el espacio ns de owner, así
// que toda escritura en él falla, también siendo root: como un disco que se llena a
// mitad de preparar. Devuelve cómo quitarlo.
func taponarEspacio(t *testing.T, raiz, owner, ns string) func() {
	t.Helper()
	dir := filepath.Join(raiz, parteDeClave(owner))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	tapon := filepath.Join(dir, parteDeClave(ns))
	if err := os.WriteFile(tapon, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(tapon); err != nil {
			t.Fatal(err)
		}
	}
}

func (f *importFixture) intencionEnElDiario(t *testing.T, operation string) bool {
	t.Helper()
	var work outboundIntent
	found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, operation, &work)
	clear(work.Envelope)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// Preparar escribe la intención y después guarda el mensaje. Si guardarlo falla, la
// intención se quedaba en el diario sin fuente: el trabajador no la podía enviar y la
// reintentaba sin fin, «Programados» la enseñaba como si fuera a salir, y cancelarla
// fallaba pidiendo al relevo un recibo que nunca existió. Ahora se descarta, y el
// mensaje no se pierde: sigue en los bytes del redactor, y reintentar lo mismo lo
// prepara entero con la misma operación.
//
// VISTO EN ROJO (2026-12-14), sin descartarla al fallar StageFile: «la intención sin el
// mensaje se quedó en el diario» y «el trabajador la tiene por pendiente: 1 <nil>».
func TestPrepararQueNoGuardaElMensajeNoDejaLaIntencion(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	input, transport := envioDePrueba(t, f, "No se queda a medias")
	destapar := taponarEspacio(t, f.path, f.repo.outboundOwner(), outboundStage)
	if _, err := f.repo.PrepareOutbound(t.Context(), input); err == nil {
		t.Fatal("con el espacio del mensaje taponado, preparar no falló: la prueba no prueba nada")
	}
	if f.intencionEnElDiario(t, input.Operation) {
		t.Error("la intención sin el mensaje se quedó en el diario")
	}
	if pending, err := f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("el trabajador la tiene por pendiente: %d %v", len(pending), err)
	}
	destapar()
	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatalf("reintentar con lo mismo no la vuelve a preparar: %v", err)
	}
	if status, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Receipt.Accepted() || transport.sent != 1 {
		t.Fatalf("lo preparado al reintentar no salió una vez: %v %+v enviados=%d", err, status, transport.sent)
	}
}

// sinFuenteDeAntes deja en el diario una intención como la que dejaba un preparar de
// antes al fallar guardando el mensaje: entera, pero sin fuente.
func sinFuenteDeAntes(t *testing.T, f *importFixture, input api.MailOutgoing) api.MailOutgoingAttempt {
	t.Helper()
	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	var work outboundIntent
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, input.Operation, &work); err != nil || !found {
		t.Fatal(found, err)
	}
	if err := f.repo.cfg.Journal.DeleteStagedFile(f.repo.outboundOwner(), outboundStage, *work.Source); err != nil {
		t.Fatal(err)
	}
	work.Source = nil
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), outboundNamespace, input.Operation, work); err != nil {
		t.Fatal(err)
	}
	return attempt
}

// La que dejó así una versión anterior: cancelarla la quita sin pedir nada al relevo,
// y dice que no dejó borrador (nunca se guardó en el catálogo); el trabajador, que
// tampoco la puede enviar, la quita en vez de reintentarla para siempre. El borrador
// del redactor no se toca.
//
// VISTO EN ROJO (2026-12-14), sin la rama de sinFuente en cancelar: «cancelar una
// intención sin fuente falla: mail: draft revision capture is incomplete»; y sin la de
// confirmar, «el trabajador no la quita».
func TestUnaIntencionSinFuenteSeCancelaYSeQuitaSinPedirRecibo(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	draft, err := f.repo.SaveDraft(t.Context(), "", "writing@example.test", revisionMIME(t, "Sigue en Borradores"))
	if err != nil {
		t.Fatal(err)
	}
	input, transport := envioDePrueba(t, f, "Sin fuente")
	input.DraftID = draft.ID
	cancelada := sinFuenteDeAntes(t, f, input)
	borrador, err := f.repo.CancelarProgramado(t.Context(), cancelada.Operation)
	if err != nil {
		t.Fatalf("cancelar una intención sin fuente falla: %v", err)
	}
	if borrador != "" || f.intencionEnElDiario(t, cancelada.Operation) {
		t.Errorf("cancelarla no la quitó o dice que dejó un borrador: %q", borrador)
	}

	otro := input
	otro.Operation = uuid.NewString()
	sinFuenteDeAntes(t, f, otro)
	if err := f.repo.runOutboundStep(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if f.intencionEnElDiario(t, otro.Operation) {
		t.Error("el trabajador no la quita")
	}
	if transport.sent != 0 || transport.queries != 0 {
		t.Errorf("se habló con el relevo de algo que nunca llegó a él: enviados=%d consultas=%d", transport.sent, transport.queries)
	}
	drafts, _, err := f.repo.Messages(t.Context(), "drafts", "", 20)
	if err != nil || len(drafts) != 1 || drafts[0].ID != draft.ID {
		t.Errorf("el borrador del redactor no sigue igual: %v %v", drafts, err)
	}
}

// Una intención sin fuente ya presente en el diario se completa si el redactor
// vuelve a preparar con los mismos bytes, y se descarta al reprogramarla en vez de
// quedarse atascada con ErrDraftRevisionSource.
func TestUnaIntencionSinFuenteSeCompletaAlReintentarYSeQuitaAlReprogramar(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	input, transport := envioDePrueba(t, f, "Completar sin fuente")
	sinFuenteDeAntes(t, f, input)

	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatalf("reintentar preparar sobre una intención sin fuente falla: %v", err)
	}
	if status, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Receipt.Accepted() || transport.sent != 1 {
		t.Fatalf("la intención completada no salió una vez: %v %+v enviados=%d", err, status, transport.sent)
	}

	reprogramar := input
	reprogramar.Operation = uuid.NewString()
	reprogramar.ReleaseAt = time.Now().Add(time.Hour)
	sinFuenteDeAntes(t, f, reprogramar)
	queriesAntes := transport.queries
	if err := f.repo.Reschedule(t.Context(), reprogramar.Operation, time.Now().Add(2*time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reprogramar una intención sin fuente = %v; quiero ErrNotFound", err)
	}
	if f.intencionEnElDiario(t, reprogramar.Operation) {
		t.Error("reprogramar no quitó la intención sin fuente del diario")
	}
	if transport.queries != queriesAntes || transport.sent != 1 {
		t.Errorf("reprogramar sin fuente tocó el relevo: consultas=%d (antes %d), enviados=%d", transport.queries, queriesAntes, transport.sent)
	}
}

// Una intención sin fuente dejada por otro catálogo (una bóveda vaciada) nunca salió
// de este diario: el descubrimiento y el descarte manual la quitan sin hablar con el
// relevo, incluso sin transporte, y sin dejar un registro fantasma en «No saldrán».
func TestUnaIntencionSinFuenteDeOtroCatalogoSeQuitaSinRelevoNiRegistro(t *testing.T) {
	t.Parallel()
	b := nuevoTraspaso(t)
	ajenaSinFuente := func(asunto string) string {
		t.Helper()
		input := api.MailOutgoing{
			Operation:  uuid.NewString(),
			From:       "writing@example.test",
			Recipients: []string{"recipient@external.test"},
			MIME:       revisionMIME(t, asunto),
			Consent:    model.SMTPConsent,
			ReleaseAt:  time.Now().Add(time.Hour),
		}
		b.f.repo.cfg.Submission = b.relevo
		attempt := sinFuenteDeAntes(t, b.f, input)
		var work outboundIntent
		if found, err := b.f.repo.cfg.Journal.Read(b.f.repo.outboundOwner(), outboundNamespace, attempt.Operation, &work); err != nil || !found {
			t.Fatal(found, err)
		}
		vaciada := storage.PublicationTarget{RoomID: "!vaciada:test", DeviceID: "VACIADA"}
		work.Destino = &vaciada
		if err := b.f.repo.cfg.Journal.Write(b.f.repo.outboundOwner(), outboundNamespace, attempt.Operation, work); err != nil {
			t.Fatal(err)
		}
		return attempt.Operation
	}

	opDescubierta := ajenaSinFuente("Sin fuente de bóveda vaciada")
	b.f.repo.cfg.Submission = nil
	if err := b.f.repo.DiscoverOutbound(t.Context()); err != nil {
		t.Fatalf("DiscoverOutbound con intención sin fuente ajena y sin relevo falla: %v", err)
	}
	if b.f.intencionEnElDiario(t, opDescubierta) {
		t.Error("DiscoverOutbound no quitó la intención sin fuente de otro catálogo")
	}
	if saltados := b.saltados(t); len(saltados) != 0 {
		t.Errorf("la intención sin fuente dejó registro en No saldrán: %+v", saltados)
	}

	opDescartada := ajenaSinFuente("Sin fuente descartada a mano")
	b.f.repo.cfg.Submission = nil
	if err := b.f.repo.DescartarEnvioSaltado(t.Context(), opDescartada); err != nil {
		t.Fatalf("DescartarEnvioSaltado sin relevo falla con intención sin fuente: %v", err)
	}
	if b.f.intencionEnElDiario(t, opDescartada) {
		t.Error("DescartarEnvioSaltado no quitó la intención sin fuente")
	}
	if saltados := b.saltados(t); len(saltados) != 0 {
		t.Errorf("DescartarEnvioSaltado dejó registro en No saldrán: %+v", saltados)
	}
	if b.relevo.registros != 0 || b.relevo.llamadasControl != 0 {
		t.Errorf("se tocó el relevo por intenciones sin fuente: registros=%d controles=%d", b.relevo.registros, b.relevo.llamadasControl)
	}
}

// Cancelar lo que ya salió dice «ya ha salido», con un motivo que la web lee
// (`demasiado_tarde`): el redactor que reemplaza un envío por su versión corregida lo
// cancela antes, y tiene que saber si no pudo porque ya salió para no mandar las dos
// sin decirlo. Lo completado ya no está en el diario ni en el catálogo, solo su recibo:
// antes cancelar seguía buscándolo y no lo encontraba, como si nunca se hubiera pedido.
// Lo que nunca se pidió sí es «no encontrado».
//
// VISTO EN ROJO (2026-12-14), sin mirar el recibo aceptado ni dar el motivo: «cancelar
// lo que ya salió no dice que ya salió: mail: private mailbox resource not found» (el
// «no encontrado» con el que la web lo habría dado por no pedido), «el motivo para la
// web es "" y no "demasiado_tarde"» y «cancelar lo dudoso: api: el correo ya ha salido,
// motivo ""».
func TestCancelarLoQueYaSalioLoDice(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	input, _ := envioDePrueba(t, f, "Ya salió")
	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if status, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Receipt.Accepted() {
		t.Fatal(status, err)
	}
	err = f.repo.CancelPrivateOutbound(t.Context(), attempt)
	if !errors.Is(err, api.ErrDemasiadoTarde) {
		t.Errorf("cancelar lo que ya salió no dice que ya salió: %v", err)
	}
	if motivo := fallo.Motivo(err); motivo != "demasiado_tarde" {
		t.Errorf("el motivo para la web es %q y no \"demasiado_tarde\"", motivo)
	}

	dudoso, transport := envioDePrueba(t, f, "Sin saber si llegó")
	transport.state = "uncertain"
	intento, err := f.repo.PrepareOutbound(t.Context(), dudoso)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.CommitOutbound(t.Context(), intento); err != nil {
		t.Fatal(err)
	}
	err = f.repo.CancelPrivateOutbound(t.Context(), intento)
	if !errors.Is(err, api.ErrDemasiadoTarde) || fallo.Motivo(err) != "demasiado_tarde" {
		t.Errorf("cancelar lo dudoso: %v, motivo %q", err, fallo.Motivo(err))
	}

	nunca := api.MailOutgoingAttempt{Scope: attempt.Scope, Epoch: attempt.Epoch, Operation: uuid.NewString()}
	if err := f.repo.CancelPrivateOutbound(t.Context(), nunca); !errors.Is(err, ErrNotFound) || errors.Is(err, api.ErrDemasiadoTarde) {
		t.Errorf("lo que nunca se pidió no es «no encontrado»: %v", err)
	}
}

// Cancelar dice «demasiado_tarde» también cuando lo contesta el relevo de verdad y no el
// de prueba: el 409 `private_mail_delivery_started` de services/mail
// (jmap/private_submission.go) y model.ErrSubmissionStarted. Sin esto la web recibía
// `crypto_rejected` sin motivo, y el redactor que reemplaza un envío dudoso por su
// versión corregida no sabía que el de antes ya había empezado a salir. Cualquier otro
// rechazo sigue siendo lo que era.
//
// VISTO EN ROJO (2026-12-14), quitando de yaSalio el 409 del relevo y
// ErrSubmissionStarted: «409 del relevo: no es demasiado_tarde» y «el control del relevo:
// no es demasiado_tarde».
func TestYaSalioReconoceLoQueContestaElRelevo(t *testing.T) {
	t.Parallel()
	for que, err := range map[string]error{
		"409 del relevo":         &api.Error{Status: 409, Body: `{"error":{"code":"private_mail_delivery_started","message":"delivery started"},"request_id":"r"}`},
		"el control del relevo":  fmt.Errorf("cancelar: %w", model.ErrSubmissionStarted),
		"el centinela":           api.ErrDemasiadoTarde,
		"ya traducido de antes":  envioYaSalido{api.ErrDemasiadoTarde},
		"envuelto en otro fallo": fmt.Errorf("confirmar: %w", envioYaSalido{api.ErrDemasiadoTarde}),
	} {
		got := yaSalio(err)
		if !errors.Is(got, api.ErrDemasiadoTarde) || fallo.Motivo(got) != "demasiado_tarde" {
			t.Errorf("%s: no es demasiado_tarde (%v, motivo %q)", que, got, fallo.Motivo(got))
		}
		if !errors.Is(got, err) {
			t.Errorf("%s: se perdió la causa: %v", que, got)
		}
	}
	for que, err := range map[string]error{
		"otro 409":           &api.Error{Status: 409, Body: `{"error":{"code":"private_mail_control_moved"}}`},
		"un 5xx":             &api.Error{Status: 503},
		"el control movido":  model.ErrSubmissionControl,
		"un registro dañado": ErrRecord,
	} {
		got := yaSalio(err)
		if errors.Is(got, api.ErrDemasiadoTarde) || fallo.Motivo(got) == "demasiado_tarde" {
			t.Errorf("%s: se dio por salido: %v", que, got)
		}
		if !errors.Is(got, err) {
			t.Errorf("%s: se perdió la causa: %v", que, got)
		}
	}
}
