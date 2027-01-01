// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// Un envío que no vale en este repositorio no puede dejar sin salir a los que sí
// valen. En la web, el diario cifrado es el mismo para el Mail de Matrix y el de
// la bóveda (ADR 0087), así que puede tener intenciones que no son de la época ni
// del ámbito de quien lo abre; y una fila que no se entiende puede estar en
// cualquiera. Antes, PendingOutbound devolvía
// ErrRecord por esa fila y el trabajador no enviaba ninguna, en cada paso y sin
// decirlo; «Programados» tampoco abría. Saltar no es aceptar: lo que no valida no
// se envía ni se borra.
//
// VISTO EN ROJO (2026-12-06), con el código de antes (y EnviosSaltados devolviendo
// nada): «la lista de envíos no es solo el que vale: [] mail: invalid private
// mailbox record», «el trabajador no envió el que vale: enviados=0», ««Programados»
// no es solo lo que vale: [] json: cannot unmarshal string into Go struct field
// outboundIntent.v of type int / mail: invalid private mailbox record» y «lo
// saltado no se dice: []». Saltando sin validar (decodeOutbound sin
// validateOutbound), el de otra época entraba en la lista y en «Programados».
func TestUnEnvioQueNoValeNoDetieneLosDemas(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	raw := revisionMIME(t, "Sale aunque haya otro que no vale")
	transport := &outboundTransportFixture{raw: raw}
	f.repo.cfg.Submission = transport
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	input := api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: raw, Consent: model.SMTPConsent}
	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}

	// La misma intención, entera y con su MIME preparado, pero de otra época.
	var work outboundIntent
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, attempt.Operation, &work); err != nil || !found {
		t.Fatal(found, err)
	}
	deOtraEpoca := uuid.NewString()
	work.Attempt.Operation, work.Input.Operation = deOtraEpoca, deOtraEpoca
	otraEpoca := uuid.NewString()
	work.Attempt.Epoch, work.Input.Epoch = otraEpoca, otraEpoca
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), outboundNamespace, deOtraEpoca, work); err != nil {
		t.Fatal(err)
	}
	// Y una fila que no se entiende.
	ilegible := uuid.NewString()
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), outboundNamespace, ilegible, json.RawMessage(`{"v":"uno"}`)); err != nil {
		t.Fatal(err)
	}

	pending, err := f.repo.PendingOutbound(t.Context())
	if err != nil || len(pending) != 1 || pending[0] != attempt {
		t.Errorf("la lista de envíos no es solo el que vale: %v %v", pending, err)
	}
	if err := f.repo.runOutboundStep(t.Context(), nil); err != nil || transport.sent != 1 {
		t.Errorf("el trabajador no envió el que vale: enviados=%d %v", transport.sent, err)
	}
	if messages, _, err := f.repo.Messages(t.Context(), "sent", "", 20); err != nil || len(messages) != 1 {
		t.Errorf("el que vale no está en Enviados: %d %v", len(messages), err)
	}
	if scheduled, err := f.repo.Scheduled(t.Context()); err != nil || len(scheduled) != 0 {
		t.Errorf("«Programados» no es solo lo que vale: %v %v", scheduled, err)
	}
	for _, id := range []string{deOtraEpoca, ilegible} {
		var resto json.RawMessage
		if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, id, &resto); err != nil || !found {
			t.Errorf("se borró sin decirlo una fila que no vale (%s): %v %v", id, found, err)
		}
	}
	// Lo saltado no se pierde en silencio: es lo que la interfaz puede enseñar, con
	// lo que se pudo leer de cada uno, y la persona puede retirarlo.
	saltados, err := f.repo.EnviosSaltados(t.Context())
	esperados := []string{deOtraEpoca, ilegible}
	slices.Sort(esperados)
	if ids := idsSaltados(saltados); err != nil || !slices.Equal(ids, esperados) {
		t.Errorf("lo saltado no se dice: %v %v, y son %v", ids, err, esperados)
	}
	for _, saltado := range saltados {
		if !saltado.Descartable || saltado.ID == deOtraEpoca && saltado.Subject != "Sale aunque haya otro que no vale" {
			t.Errorf("un saltado del diario no se reconoce o no se puede retirar: %+v", saltado)
		}
	}
}

// idsSaltados son los ids de EnviosSaltados, en orden.
func idsSaltados(saltados []api.MailEnvioSaltado) []string {
	ids := make([]string, 0, len(saltados))
	for _, saltado := range saltados {
		ids = append(ids, saltado.ID)
	}
	slices.Sort(ids)
	return ids
}

// Un programado que ya está en el trabajo compartido del catálogo y cuya fila
// local deja de valer. El trabajo compartido es lo que cualquier otro dispositivo
// de la persona adopta y envía a su hora, y el relé solo acepta el envío que
// registró con él: la fila estropeada no la puede enviar nadie, pero el programado
// sí sale. Saltar la fila y nada más lo quitaba de «Programados» en este
// dispositivo, sin error y sin poder cancelarlo desde aquí, mientras otro lo
// enviaba. Se rehace desde el catálogo, como en un dispositivo sin fila: se ve, se
// cancela, y la cancelación, que es del relé, lo para en todos.
//
// VISTO EN ROJO (2026-12-06), saltando la fila sin rehacerla: ««Programados» no
// enseña el programado que otro dispositivo enviará: [] <nil>», «la fila no se
// rehízo desde el catálogo: true <nil> "estropeada"», «sigue saltado lo que ya
// vale: [<su id>] <nil>», «no se puede cancelar desde aquí: mail: invalid private
// mailbox record» y «otro dispositivo aún lo tiene programado: 1 <nil>».
func TestUnProgramadoCuyaFilaNoValeSeRehaceDelCatalogo(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	raw := revisionMIME(t, "Programado cuya fila se estropea")
	transport := &outboundTransportFixture{raw: raw}
	f.repo.cfg.Submission = transport
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	input := api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: raw, Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)}
	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if status, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Queued {
		t.Fatal("no quedó programado", status, err)
	}
	var work outboundIntent
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, attempt.Operation, &work); err != nil || !found {
		t.Fatal(found, err)
	}
	original := work.Fingerprint
	work.Fingerprint = "estropeada"
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), outboundNamespace, attempt.Operation, work); err != nil {
		t.Fatal(err)
	}

	if scheduled, err := f.repo.Scheduled(t.Context()); err != nil || len(scheduled) != 1 || scheduled[0].ID != attempt.Operation {
		t.Errorf("«Programados» no enseña el programado que otro dispositivo enviará: %v %v", scheduled, err)
	}
	var rehecha outboundIntent
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, attempt.Operation, &rehecha); err != nil || !found || rehecha.Fingerprint != original {
		t.Errorf("la fila no se rehízo desde el catálogo: %v %v %q", found, err, rehecha.Fingerprint)
	}
	if saltados, err := f.repo.EnviosSaltados(t.Context()); err != nil || len(saltados) != 0 {
		t.Errorf("sigue saltado lo que ya vale: %v %v", saltados, err)
	}
	if err := f.repo.CancelOutbound(t.Context(), attempt.Operation); err != nil || !transport.receipt.Canceled {
		t.Errorf("no se puede cancelar desde aquí: %v", err)
	}
	otro, _ := freshOutboundRepository(t, f, transport)
	if scheduled, err := otro.Scheduled(t.Context()); err != nil || len(scheduled) != 0 {
		t.Errorf("otro dispositivo aún lo tiene programado: %d %v", len(scheduled), err)
	}
	if transport.sent != 0 {
		t.Errorf("salió un programado cancelado: %d", transport.sent)
	}
}

// Un trabajo del catálogo que no vale en este repositorio y del que no hay fila
// local (lo programó otro dispositivo, o se volvió a entrar después de cerrar
// sesión, que vacía el diario). No se adopta, así que ni se envía ni se cancela
// desde aquí; y como el trabajo compartido es el mismo para todos, ningún
// dispositivo con estas reglas lo enviará. No puede dejar sin «Programados» a los
// demás: se salta, y EnviosSaltados lo dice.
//
// VISTO EN ROJO (2026-12-06), sin saltarlo ni decirlo: ««Programados» no es solo
// el que vale: [] mail: invalid private mailbox record» y «lo saltado del catálogo
// no se dice: [] <nil>».
func TestUnTrabajoDelCatalogoQueNoValeNoCierraProgramados(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	grande := revisionMIME(t, "Un programado más grande que el límite que el servidor pone después")
	transport := &outboundTransportFixture{raw: grande}
	f.repo.cfg.Submission = transport
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	deOtro := api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: grande, Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)}
	attempt, err := f.repo.PrepareOutbound(t.Context(), deOtro)
	if err != nil {
		t.Fatal(err)
	}
	if status, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Queued {
		t.Fatal("no quedó programado", status, err)
	}
	// Sin fila local: como en otro dispositivo, o al volver a entrar.
	if err := f.repo.cfg.Journal.Delete(f.repo.outboundOwner(), outboundNamespace, attempt.Operation); err != nil {
		t.Fatal(err)
	}
	pequeno := revisionMIME(t, "Corto")
	aqui := api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: pequeno, Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(2 * time.Hour)}
	if _, err := f.repo.PrepareOutbound(t.Context(), aqui); err != nil {
		t.Fatal(err)
	}
	// El límite del servidor baja entre los dos tamaños: el trabajo compartido del
	// primero deja de valer aquí, el segundo sigue valiendo.
	f.repo.cfg.MaxMessageBytes = int64(len(pequeno))

	if scheduled, err := f.repo.Scheduled(t.Context()); err != nil || len(scheduled) != 1 || scheduled[0].ID != aqui.Operation {
		t.Errorf("«Programados» no es solo el que vale: %v %v", scheduled, err)
	}
	// Se dice, pero no se puede retirar desde aquí: no hay nada suyo en el diario.
	if saltados, err := f.repo.EnviosSaltados(t.Context()); err != nil || !slices.Equal(idsSaltados(saltados), []string{attempt.Operation}) || saltados[0].Descartable {
		t.Errorf("lo saltado del catálogo no se dice: %+v %v", saltados, err)
	}
	var resto json.RawMessage
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, attempt.Operation, &resto); err != nil || found {
		t.Errorf("se adoptó un trabajo compartido que no vale aquí: %v %v", found, err)
	}
	if transport.sent != 0 {
		t.Errorf("salió un envío que no vale: %d", transport.sent)
	}
}

// Una fila que no vale no sale nunca, pero cuenta como trabajo pendiente al cerrar
// sesión (PendingForScope cuenta el diario entero), y la única salida era
// «Descartar y cerrar sesión», que vacía el almacén y se lleva también lo que vale.
// La persona la retira sola, viendo cuál es en EnviosSaltados. Por este camino no
// se retira lo que vale (eso se cancela) ni lo que no está.
//
// VISTO EN ROJO (2026-12-06), con DescartarEnvioSaltado sin hacer nada: «el
// saltado sigue contando como pendiente: 2, y antes 2 <nil>», «el saltado sigue en
// el diario: true <nil>», «se retiró como saltado un envío que vale: <nil>» y
// «retirar lo que no está no lo dice: <nil>». Sin volver a mirar, con el cerrojo,
// si la fila vale: «se retiró como saltado un envío que vale: <nil>» y «el que vale
// ya no está pendiente: [] <nil>».
func TestUnEnvioSaltadoSeRetiraSinTirarLoQueVale(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t, "sent", "scheduled")
	raw := revisionMIME(t, "El que vale y se queda")
	f.repo.cfg.Submission = &outboundTransportFixture{raw: raw}
	f.repo.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	input := api.MailOutgoing{Operation: uuid.NewString(), From: "writing@example.test", Recipients: []string{"recipient@external.test"}, MIME: raw, Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)}
	attempt, err := f.repo.PrepareOutbound(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	ilegible := uuid.NewString()
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), outboundNamespace, ilegible, json.RawMessage(`{"v":"uno"}`)); err != nil {
		t.Fatal(err)
	}
	antes, err := f.repo.Pending(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if err := f.repo.DescartarEnvioSaltado(t.Context(), ilegible); err != nil {
		t.Errorf("no se pudo retirar el saltado: %v", err)
	}
	if despues, err := f.repo.Pending(t.Context()); err != nil || despues.Count != antes.Count-1 {
		t.Errorf("el saltado sigue contando como pendiente: %d, y antes %d %v", despues.Count, antes.Count, err)
	}
	var resto json.RawMessage
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), outboundNamespace, ilegible, &resto); err != nil || found {
		t.Errorf("el saltado sigue en el diario: %v %v", found, err)
	}
	if err := f.repo.DescartarEnvioSaltado(t.Context(), attempt.Operation); !errors.Is(err, ErrConflict) {
		t.Errorf("se retiró como saltado un envío que vale: %v", err)
	}
	if pending, err := f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 1 || pending[0] != attempt {
		t.Errorf("el que vale ya no está pendiente: %v %v", pending, err)
	}
	if err := f.repo.DescartarEnvioSaltado(t.Context(), uuid.NewString()); !errors.Is(err, ErrNotFound) {
		t.Errorf("retirar lo que no está no lo dice: %v", err)
	}
}
