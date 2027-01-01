// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func setupRetainedOutbound(t testing.TB, state, hold string, attempts *int) (*importFixture, []byte, time.Time) {
	t.Helper()
	return setupRetainedOutboundMIME(t, state, hold, attempts, revisionMIME(t, "Retained original with exact Message-ID"))
}

// setupRetainedOutboundMIME es setupRetainedOutbound con el MIME retenido que se le dé.
func setupRetainedOutboundMIME(t testing.TB, state, hold string, attempts *int, raw []byte) (*importFixture, []byte, time.Time) {
	t.Helper()
	f := setupImport(t)
	release := time.Now().UTC().Add(-time.Hour)
	f.cuentaDeEnvios()
	f.ponerEnvio("held", state, hold, attempts, release, raw)
	f.importarFuente(t)
	return f, raw, release
}

// ponerFuente añade (o sustituye) una fila de la fuente retenida, antes de importarla.
func (f *importFixture) ponerFuente(kind, id string, raw []byte) {
	replaced := false
	row := storage.StreamSourceRow{Kind: kind, ID: id, Size: int64(len(raw)), SHA256: digest(raw)}
	for i := range f.source.rows {
		if f.source.rows[i].Kind == kind && f.source.rows[i].ID == id {
			f.source.rows[i] = row
			replaced = true
		}
	}
	if !replaced {
		f.source.rows = append(f.source.rows, row)
		if privateBody(row) {
			f.source.state.Blobs++
		} else {
			f.source.state.Rows++
		}
	}
	f.source.bodies[storage.LegacySourceCursor{Kind: kind, ID: id}] = raw
}

// cuentaDeEnvios pone la cuenta y los buzones que piden los envíos retenidos.
func (f *importFixture) cuentaDeEnvios() {
	f.ponerFuente("account", "account", []byte(`{"id":"account","address":"writing@example.test","signature":""}`))
	for _, role := range []string{"drafts", "sent", "scheduled"} {
		value, _ := json.Marshal(map[string]string{"id": role, "name": role, "role": role})
		f.ponerFuente("mailbox", role, value)
	}
}

// ponerEnvio añade un envío de la tabla outbound del servidor, con su MIME.
func (f *importFixture) ponerEnvio(id, state, hold string, attempts *int, release time.Time, raw []byte) {
	metadata := map[string]any{"id": id, "mail_from": "writing@example.test", "recipients": []string{"recipient@external.test"}, "state": state, "hold": hold, "next_retry_at": release}
	if attempts != nil {
		metadata["attempts"] = *attempts
	}
	value, _ := json.Marshal(metadata)
	f.ponerFuente("outbound", id, value)
	f.ponerFuente("mime_outbound", id, raw)
}

// importarFuente importa la fuente retenida como queda.
func (f *importFixture) importarFuente(t testing.TB) {
	t.Helper()
	slices.SortFunc(f.source.rows, func(a, b storage.StreamSourceRow) int {
		if n := strings.Compare(a.Kind, b.Kind); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	f.cfg.MigrationState = f.source.state
	f.repo.cfg.MigrationState = f.source.state
	if err := f.repo.ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatal(err)
	}
}

func TestPrivateMailRetainedOutboundNeedsFreshConsentAndKeepsStableExactMIME(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, release := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw, loseACK: true}
	f.cfg.Submission = relevoDeRetenidos{transport, nil}
	f.repo.cfg.Submission = f.cfg.Submission
	f.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	f.repo.cfg.AuthorizeSubmission = f.cfg.AuthorizeSubmission
	inventory, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(inventory) != 1 || !inventory[0].Eligible || !inventory[0].ReleaseAt.Equal(release) {
		t.Fatal("held original missing", err)
	}
	if _, err = f.repo.PrepareRetainedOutbound(t.Context(), "held", ""); !errors.Is(err, model.ErrSubmission) {
		t.Fatal("consent was inferred", err)
	}
	if pending, _ := f.repo.PendingOutbound(t.Context()); len(pending) != 0 || transport.sent != 0 {
		t.Fatal("listing/preconsent sent or staged external content")
	}
	attempt, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
	if err != nil {
		t.Fatal(err)
	}
	again, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
	if err != nil || again != attempt || attempt.Operation != inventory[0].Operation {
		t.Fatal("retry chose another operation", err)
	}
	if _, err = f.repo.CommitOutbound(t.Context(), attempt); err == nil || transport.sent != 1 {
		t.Fatal("lost ACK not exercised", err)
	}
	reopened := f.reopen(t)
	if err = reopened.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	status, err := reopened.CommitOutbound(t.Context(), attempt)
	if err != nil || !status.Receipt.Accepted() || transport.sent != 1 {
		t.Fatal("restoration resent accepted original", err)
	}
	sent, _, err := reopened.Messages(t.Context(), "sent", "", 20)
	if err != nil || len(sent) != 1 {
		t.Fatal("restored Sent missing", err)
	}
	body, err := reopened.Raw(t.Context(), sent[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := io.ReadAll(body)
	closeErr := body.Close()
	if err == nil {
		err = closeErr
	}
	defer clear(actual)
	if err != nil || !bytes.Equal(actual, raw) {
		t.Fatal("restoration changed original MIME", err)
	}
}

func TestPrivateMailRetainedOutboundNeverRequeuesAmbiguousOrAttemptedSources(t *testing.T) {
	t.Parallel()
	zero, one := 0, 1
	for _, input := range []struct {
		name, state, hold string
		attempts          *int
	}{
		{"sending", "sending", "scheduled", &zero},
		{"already-sent", "sent", "scheduled", &zero},
		{"attempted", "queued", "scheduled", &one},
		{"immediate", "queued", "", &zero},
		{"missing-witness", "queued", "scheduled", nil},
	} {
		t.Run(input.name, func(t *testing.T) {
			f, _, _ := setupRetainedOutbound(t, input.state, input.hold, input.attempts)
			values, err := f.repo.RetainedOutbounds(t.Context())
			// Lo que el servidor ya terminó (aquí, lo enviado) no se lista.
			if err != nil || len(values) != 1 && !retainedFinal(input.state) || len(values) == 1 && values[0].Eligible {
				t.Fatal("unsafe source eligible", err)
			}
			if _, err = f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent); !errors.Is(err, model.ErrSubmissionStarted) {
				t.Fatal("ambiguous source requeued", err)
			}
			if pending, _ := f.repo.PendingOutbound(t.Context()); len(pending) != 0 {
				t.Fatal("unsafe source staged")
			}
		})
	}
}

// relevoDeRetenidos es el relevo de las pruebas con lo que contesta a Receipt: con
// `recibo`, eso; sin él, como el de verdad, 404 a una operación que nunca se le
// registró ni envió.
type relevoDeRetenidos struct {
	*outboundTransportFixture
	recibo func(operation string) (model.SubmissionReceipt, error)
}

func (f relevoDeRetenidos) Receipt(ctx context.Context, operation string) (model.SubmissionReceipt, error) {
	if f.recibo != nil {
		f.queries++
		return f.recibo(operation)
	}
	if f.receipt.Operation != operation {
		f.queries++
		return model.SubmissionReceipt{}, &api.Error{Status: http.StatusNotFound}
	}
	return f.outboundTransportFixture.Receipt(ctx, operation)
}

func conRelevo(f *importFixture, transport api.PrivateMailSubmissionTransport) {
	f.cfg.Submission = transport
	f.repo.cfg.Submission = transport
	f.cfg.AuthorizeSubmission = func(context.Context) error { return nil }
	f.repo.cfg.AuthorizeSubmission = f.cfg.AuthorizeSubmission
}

// Un traspaso anterior a las fuentes retenidas (recibo v1) no tiene envíos retenidos:
// la lista es vacía, no un error que «Programados» enseñaría como un fallo.
//
// VISTO EN ROJO (2026-12-07): devolviendo ErrNotReady con un recibo v1, como antes,
// «un recibo v1 no es una lista vacía: [] mail: private source import is not
// complete».
func TestRetenidosDeUnTraspasoV1SonUnaListaVacia(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || values == nil || len(values) != 0 {
		t.Fatal("un recibo v1 no es una lista vacía:", values, err)
	}
}

// Cada retenido lleva el asunto de su MIME, para que la persona sepa cuál envía; un
// MIME que no se lee deja el asunto vacío sin tumbar la lista. Y dice si ya se pidió
// enviarlo desde aquí (Preparado): con fila en el diario de envíos o con su recibo.
//
// VISTO EN ROJO (2026-12-07): sin leer el asunto, «el retenido no trae el asunto de su
// MIME: ""»; dando el asunto aunque eml falle, «un MIME que no se lee cambia la lista»
// con «Medio mensaje»; sin mirar el diario, «tras prepararlo no consta como
// preparado»; y sin mirar los recibos, «con su recibo en este dispositivo no consta
// como preparado».
func TestRetenidoTraeSuAsuntoYSiYaSePreparo(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, nil})
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 {
		t.Fatal("sin el retenido", err)
	}
	if values[0].Subject != "Retained original with exact Message-ID" {
		t.Fatalf("el retenido no trae el asunto de su MIME: %q", values[0].Subject)
	}
	if values[0].Preparado {
		t.Fatal("sin pedir nada ya consta como preparado")
	}
	if _, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent); err != nil {
		t.Fatal(err)
	}
	if values, err = f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || !values[0].Preparado {
		t.Fatal("tras prepararlo no consta como preparado", err)
	}

	t.Run("con su recibo", func(t *testing.T) {
		f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		values, err := f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 {
			t.Fatal("sin el retenido", err)
		}
		receipt := api.MailOutgoingStatus{Attempt: api.MailOutgoingAttempt{Scope: testScope, Epoch: f.repo.cfg.MigrationState.Epoch, Operation: values[0].Operation}}
		if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), outboundReceipts, values[0].Operation, receipt); err != nil {
			t.Fatal(err)
		}
		if values, err = f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || !values[0].Preparado {
			t.Fatal("con su recibo en este dispositivo no consta como preparado", err)
		}
	})
	t.Run("cabecera que no se lee", func(t *testing.T) {
		// Del MIME solo se lee la cabecera (eml.LeerCabecera): con un cuerpo roto el
		// asunto sigue siendo el suyo, y con una cabecera rota se queda vacío sin tumbar
		// la lista.
		roto := []byte("Subject: Medio mensaje\r\nContent-Type: multipart/mixed; boundary=\"b\"\r\n\r\n--b\r\nContent-Type: text/plain\r\n\r\nhola")
		f, _, _ := setupRetainedOutboundMIME(t, "queued", "scheduled", &zero, roto)
		values, err := f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 || values[0].Subject != "Medio mensaje" || !values[0].Eligible {
			t.Fatal("un cuerpo roto cambia el asunto", values, err)
		}
		f, _, _ = setupRetainedOutboundMIME(t, "queued", "scheduled", &zero, []byte("esto no es una cabecera\r\n\r\nhola"))
		values, err = f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 || values[0].Subject != "" || !values[0].Eligible {
			t.Fatal("una cabecera que no se lee cambia la lista", values, err)
		}
	})
}

// Antes de preparar un retenido sin fila propia se pregunta al relevo: otro dispositivo
// pudo enviarlo ya con la misma operación. Con un recibo, no se prepara otra vez; sin
// red, el error tal cual y nada preparado; con un 404, se prepara.
//
// VISTO EN ROJO (2026-12-07): sin preguntar al relevo, «con su recibo en el relevo se
// preparó otra vez: <nil>» y «sin red se preparó a ciegas: <nil>»; preparando también
// con un recibo, lo primero. Y tratando el 404 como un fallo, la preparación de
// TestPrivateMailRetainedOutboundNeedsFreshConsentAndKeepsStableExactMIME acaba en
// «HTTP 404 Not Found». Devolviendo ErrSubmissionStarted a secas, «la web no sabe que
// ya se pidió: motivo ""».
func TestRetenidoQueElRelevoYaConoceNoSePrepara(t *testing.T) {
	t.Parallel()
	zero := 0
	sinRed := errors.New("sin red")
	for _, caso := range []struct {
		nombre string
		recibo func(string) (model.SubmissionReceipt, error)
		quiere error
		// motivo: lo que ve la web. Lo cancelado no «ya se pidió»: se quitó
		// (TestEnviarLoQueOtroQuitoDiceQueSeQuito).
		motivo string
	}{
		{"ya enviado", func(op string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{Operation: op, States: []string{"accepted"}}, nil
		}, model.ErrSubmissionStarted, "envio_empezado"},
		{"cancelado", func(op string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{Operation: op, States: []string{"ready"}, Canceled: true}, nil
		}, model.ErrSubmissionStarted, "envio_quitado"},
		{"sin red", func(string) (model.SubmissionReceipt, error) { return model.SubmissionReceipt{}, sinRed }, sinRed, ""},
		{"relevo caído", func(string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{}, &api.Error{Status: http.StatusServiceUnavailable}
		}, nil, ""},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
			transport := &outboundTransportFixture{raw: raw}
			conRelevo(f, relevoDeRetenidos{transport, caso.recibo})
			_, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
			switch {
			case err == nil && errors.Is(caso.quiere, model.ErrSubmissionStarted):
				t.Fatal("con su recibo en el relevo se preparó otra vez:", err)
			case err == nil:
				t.Fatal("sin red se preparó a ciegas:", err)
			case caso.quiere != nil && !errors.Is(err, caso.quiere):
				t.Fatal("no devuelve lo que contestó el relevo:", err)
			case errors.Is(caso.quiere, model.ErrSubmissionStarted) && fallo.Motivo(err) != caso.motivo:
				// La web solo ve `crypto_rejected` y este motivo: sin él dice «no se pudo».
				t.Fatalf("la web no sabe que ya se pidió: motivo %q", fallo.Motivo(err))
			}
			if transport.queries != 1 {
				t.Fatalf("se preguntó al relevo %d veces", transport.queries)
			}
			if pending, _ := f.repo.PendingOutbound(t.Context()); len(pending) != 0 {
				t.Fatal("quedó preparado")
			}
			// La lista dice lo mismo que el relevo: con su recibo, ya pedido (no se
			// enseña); sin respuesta, por confirmar.
			values, err := f.repo.RetainedOutbounds(t.Context())
			pedido := errors.Is(caso.quiere, model.ErrSubmissionStarted)
			if err != nil || len(values) != 1 || values[0].Preparado != pedido || values[0].SinConfirmar == pedido {
				t.Fatalf("la lista no dice lo que sabe el relevo: %+v %v", values, err)
			}
		})
	}
}

// La fuente retenida trae la tabla outbound ENTERA: lo enviado, lo rebotado y lo
// cancelado en el servidor antiguo es historia y no se enseña. Lo que estaba en la cola
// sin terminar, sí: lo que se puede enviar y lo que se estaba enviando o reintentando.
//
// VISTO EN ROJO (2026-12-07), sin retainedFinal: «bounced se enseña como retenido: 1»
// y lo mismo con sent y cancelled.
func TestRetenidosNoEnsenanLoQueElServidorYaTermino(t *testing.T) {
	t.Parallel()
	zero, one := 0, 1
	for _, caso := range []struct {
		state, hold string
		attempts    *int
		ensenar     bool
	}{
		{"sent", "", &one, false},
		{"bounced", "", &one, false},
		{"cancelled", "scheduled", &zero, false},
		{"sending", "", &zero, true},
		{"deferred", "", &one, true},
		{"queued", "scheduled", &zero, true},
	} {
		t.Run(caso.state, func(t *testing.T) {
			f, _, _ := setupRetainedOutbound(t, caso.state, caso.hold, caso.attempts)
			values, err := f.repo.RetainedOutbounds(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if caso.ensenar != (len(values) == 1) {
				t.Errorf("%s se enseña como retenido: %d", caso.state, len(values))
			}
		})
	}
}

// Lo pedido desde otro dispositivo no deja nada en este: ni fila ni recibo. Si su
// mensaje está en el catálogo (lo pidió otro dispositivo de esta bóveda) o el relevo
// tiene su recibo (lo pidió otro catálogo), ya está pedido y no se enseña con
// «Enviar» ni cuenta en el aviso. Sin relevo, queda por confirmar.
//
// VISTO EN ROJO (2026-12-07): sin mirar las cabezas del catálogo, «enviado desde otro
// dispositivo de la bóveda, sigue sin pedir»; sin preguntar al relevo, «con su recibo
// en el relevo, sigue sin pedir» y «sin relevo, no queda por confirmar».
func TestRetenidoPedidoDesdeOtroDispositivoNoSeOfreceOtraVez(t *testing.T) {
	t.Parallel()
	zero := 0
	t.Run("otro dispositivo de la bóveda", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, nil})
		attempt, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
		if err != nil {
			t.Fatal(err)
		}
		if status, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil || !status.Receipt.Accepted() {
			t.Fatal("no salió", err)
		}
		// Este dispositivo no sabe nada: lo hizo otro, y el relevo no contesta.
		for _, namespace := range []string{outboundNamespace, outboundReceipts} {
			if err := f.repo.cfg.Journal.Delete(f.repo.outboundOwner(), namespace, attempt.Operation); err != nil {
				t.Fatal(err)
			}
		}
		conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, func(string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{}, &api.Error{Status: http.StatusServiceUnavailable}
		}})
		values, err := f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 || !values[0].Preparado {
			t.Fatal("enviado desde otro dispositivo de la bóveda, sigue sin pedir", values, err)
		}
	})
	t.Run("otro catálogo", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		transport := &outboundTransportFixture{raw: raw}
		conRelevo(f, relevoDeRetenidos{transport, func(op string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{Operation: op, States: []string{"canceled"}, Canceled: true, Generation: 2}, nil
		}})
		values, err := f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 || !values[0].Preparado || values[0].SinConfirmar {
			t.Fatal("con su recibo en el relevo, sigue sin pedir", values, err)
		}
	})
	t.Run("sin relevo", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, func(string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{}, errors.New("sin red")
		}})
		values, err := f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 || values[0].Preparado || !values[0].SinConfirmar {
			t.Fatal("sin relevo, no queda por confirmar", values, err)
		}
	})
}

// Lo que la persona no quiere enviar se quita de la lista sin enviarlo, y no vuelve;
// un id que no es de lo retenido no se apunta.
//
// VISTO EN ROJO (2026-12-07), sin mirar lo quitado en RetainedOutbounds: «quitado,
// sigue en la lista: 1».
func TestRetenidoQuitadoNoVuelveASalir(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw}
	conRelevo(f, relevoDeRetenidos{transport, nil})
	if err := f.repo.DescartarRetenido(t.Context(), "otro"); !errors.Is(err, ErrNotFound) {
		t.Errorf("se apuntó un id que no es de lo retenido: %v", err)
	}
	if err := f.repo.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal(err)
	}
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 0 {
		t.Fatalf("quitado, sigue en la lista: %d %v", len(values), err)
	}
	if pending, _ := f.repo.PendingOutbound(t.Context()); len(pending) != 0 || transport.sent != 0 {
		t.Error("quitarlo lo envió")
	}
}

// La lista sale de un índice del dispositivo después de la primera vez: la fuente
// retenida no cambia en una época, y leerla entera (metadatos y asuntos) en cada
// carga de Mail costaba una pasada por cada envío que la cuenta hizo nunca.
//
// VISTO EN ROJO (2026-12-07), sin leer el índice: «la segunda carga no sale del
// índice: "Retained original with exact Message-ID"».
func TestRetenidosSeLeenUnaVezPorEpoca(t *testing.T) {
	t.Parallel()
	zero := 0
	f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	if _, err := f.repo.RetainedOutbounds(t.Context()); err != nil {
		t.Fatal(err)
	}
	var indice indiceRetenidos
	if found, err := f.repo.cfg.Journal.Read(f.repo.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, &indice); err != nil || !found || len(indice.Filas) != 1 {
		t.Fatal("no se guardó el índice", found, err)
	}
	indice.Filas[0].Subject = "Del índice"
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, indice); err != nil {
		t.Fatal(err)
	}
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || values[0].Subject != "Del índice" {
		t.Fatalf("la segunda carga no sale del índice: %q %v", values[0].Subject, err)
	}
	// Un índice de otra fuente (otra clave) no vale: se calcula otra vez.
	indice.Clave = "otra"
	if err := f.repo.cfg.Journal.Write(f.repo.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, indice); err != nil {
		t.Fatal(err)
	}
	if values, err = f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || values[0].Subject != "Retained original with exact Message-ID" {
		t.Fatalf("un índice que no cuadra se usó: %v %v", values, err)
	}
}
