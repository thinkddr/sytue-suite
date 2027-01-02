// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package application_test

// El correo en modo de bóveda (ADR 0087) de punta a punta en el dispositivo:
// preparar (la época del correo retenido del servidor, con la bóveda como
// destino), dar de alta la clave de entrada (también rotarla cuando el plan
// vigente es el de Matrix) y recibir (reclamar, abrir, guardar en la bóveda y
// dar el recibo). La bóveda es la de verdad sobre el servidor falso de
// pqvaulttest, con su capa de ficheros y su contrato de entrada
// (storage/vaultingress); lo que se dobla son los extremos de entrada de Mail
// (estado y fuente del correo retenido, control de la entrada privada) y de
// Rooms (la autoridad del correo). El doble de Mail verifica cada acción firmada
// contra la clave que Sytue ID tiene registrada, como el servidor.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/ingress"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/application"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	contract "git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/agecipher"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/keyring"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/transfer"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultingress"
)

var ambito = storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "mail"}

// epocaDeMatrix es la de un correo que ya se retuvo en tiempos de Matrix.
const epocaDeMatrix = "22222222-2222-4222-8222-222222222222"

// recursos es la sesión de la app: el testigo siempre vale, el arrendamiento se
// da y la vida es la de la prueba.
type recursos struct{ ctx context.Context }

func (r recursos) PrivateStorageScope() storage.Scope   { return ambito }
func (r recursos) Check(ctx context.Context) error      { return ctx.Err() }
func (r recursos) Revalidate(ctx context.Context) error { return ctx.Err() }
func (r recursos) Context() context.Context             { return r.ctx }
func (r recursos) Register(context.Context, offline.PrivateWork) (func(), error) {
	return func() {}, nil
}

func (r recursos) WorkLease() offline.WorkLease {
	return func(context.Context) (func(), error) { return func() {}, nil }
}

// rooms es Rooms para el correo de la bóveda: la autoridad del correo y nada de
// Matrix. El corte de identidad no se le pide nunca en modo de bóveda.
type rooms struct {
	mu        sync.Mutex
	autoridad matrixproof.Authority
	cortes    int
}

func (r *rooms) MatrixStorageAuthority(_ context.Context, scope storage.Scope) (matrixproof.Authority, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if scope != ambito {
		return matrixproof.Authority{}, contract.ErrContract
	}
	return r.autoridad, nil
}

func (r *rooms) corte() (storage.IdentityCutoverState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cortes++
	return storage.IdentityCutoverState{}, errors.New("rooms.cutover en modo de bóveda")
}

func (r *rooms) MatrixStorageMigration(context.Context, storage.Scope) (storage.IdentityCutoverState, error) {
	return r.corte()
}

func (r *rooms) BeginMatrixStorageMigration(context.Context, storage.Scope, string) (storage.IdentityCutoverState, error) {
	return r.corte()
}

func (r *rooms) CompleteMatrixStorageMigration(context.Context, storage.Scope, string, storage.Reference) (storage.IdentityCutoverState, error) {
	return r.corte()
}

func (r *rooms) poner(a matrixproof.Authority) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.autoridad = a
}

// tarea es una entrega en la cola de Mail: cifrada para un plan, reclamada o no.
type tarea struct {
	task    contract.Task
	cifrado []byte
	claim   *contract.Claim
	firma   string // la clave que firmó la reclamación
	recibo  *contract.Receipt
}

// correo es el servidor de Mail visto por el dispositivo: el estado y la fuente
// del correo retenido y el control de la entrada privada. Retiene cada reto y
// solo acepta la acción firmada por la clave activa en Sytue ID.
type correo struct {
	mu       sync.Mutex
	registro vaultproof.Registered
	estado   storage.LegacyMigrationState
	filas    []storage.StreamSourceRow
	// capturadas son las filas que había antes de retirar la fuente (nil: no se retiró), y
	// enviosDeEntonces, cuántos envíos eran si la bóveda ya la había importado.
	capturadas       []storage.StreamSourceRow
	enviosDeEntonces int64
	cuerpos          map[storage.LegacySourceCursor][]byte
	planes           map[string][]contract.KeyPlan // por época, de la generación 1 en adelante
	retos            map[string]matrixproof.Action
	firmadas         map[string]matrixproof.Action
	tareas           map[string]*tarea
	nonce            int

	begins           []string
	intentosAlta     []contract.KeyPlan
	rechazarRotacion bool
	// sinTerminar son las épocas por las que se preguntó qué envíos no estaban
	// terminados (PrivateStorageUnfinishedOutbound).
	sinTerminar []string
	// envios es el relevo de los envíos, solo en las pruebas que lo usan.
	envios api.PrivateMailSubmissionTransport
	// perderRecibo: el próximo recibo de una entrega no llega al servidor.
	perderRecibo bool
}

func nuevoCorreo(registro vaultproof.Registered) *correo {
	c := &correo{
		registro: registro,
		estado:   storage.LegacyMigrationState{Scope: ambito, Mode: "legacy"},
		cuerpos:  map[storage.LegacySourceCursor][]byte{},
		planes:   map[string][]contract.KeyPlan{},
		retos:    map[string]matrixproof.Action{},
		firmadas: map[string]matrixproof.Action{},
		tareas:   map[string]*tarea{},
	}
	// El correo del servidor: una cuenta, la Entrada y un mensaje con su MIME.
	add := func(kind, id string, raw []byte) {
		sum := sha256.Sum256(raw)
		c.filas = append(c.filas, storage.StreamSourceRow{Kind: kind, ID: id, Size: int64(len(raw)), SHA256: hex.EncodeToString(sum[:])})
		c.cuerpos[storage.LegacySourceCursor{Kind: kind, ID: id}] = raw
	}
	add("account", "account", []byte(`{"id":"account","address":"persona@example.test","signature":"Firma del servidor"}`))
	add("mailbox", "inbox", []byte(`{"id":"inbox","name":"Inbox","role":"inbox","parent_id":null,"uid_next":2}`))
	add("message", "retenido", []byte(`{"id":"retenido","mailbox_id":"inbox","thread_id":"hilo","rfc822_msg_id":"<retenido@example.test>","subject":"Del servidor","from_addr":"alguien@example.test","to_addrs":["persona@example.test"],"size_bytes":8,"flags":[],"received_at":"2026-11-20T10:00:00Z","sent_at":null,"deleted_at":null,"uid":1}`))
	add("mime_message", "retenido", []byte("original"))
	add("thread", "hilo", []byte(`{"id":"hilo","subject":"Del servidor"}`))
	slices.SortFunc(c.filas, func(a, b storage.StreamSourceRow) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.ID, b.ID))
	})
	return c
}

// ponerEnvio añade a la fuente del servidor, antes de congelarla, una fila de la cola
// de salida con su MIME, en el estado que se diga.
func (c *correo) ponerEnvio(id, state, hold string) { c.ponerEnvioDe(id, state, hold, nil) }

// ponerEnvioDe es ponerEnvio con el mensaje de Enviados del que era (messages.id).
func (c *correo) ponerEnvioDe(id, state, hold string, mensaje any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	add := func(kind string, raw []byte) {
		sum := sha256.Sum256(raw)
		c.filas = append(c.filas, storage.StreamSourceRow{Kind: kind, ID: id, Size: int64(len(raw)), SHA256: hex.EncodeToString(sum[:])})
		c.cuerpos[storage.LegacySourceCursor{Kind: kind, ID: id}] = raw
	}
	metadata, _ := json.Marshal(map[string]any{"id": id, "mail_from": "persona@example.test", "recipients": []string{"fuera@example.test"}, "state": state, "hold": hold, "attempts": 0, "next_retry_at": "2026-11-20T09:00:00Z", "message_id": mensaje})
	add("outbound", metadata)
	add("mime_outbound", []byte("Subject: "+id+"\r\nFrom: persona@example.test\r\n\r\ncuerpo\r\n"))
	slices.SortFunc(c.filas, func(a, b storage.StreamSourceRow) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.ID, b.ID))
	})
}

// ponerPelado añade a la fuente un mensaje que entró por SMTP sin más sobre que su buzón.
func (c *correo) ponerPelado(id string, mime []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fila, _ := json.Marshal(map[string]any{"id": id, "mailbox_id": "inbox", "thread_id": nil, "rfc822_msg_id": "", "subject": "", "from_addr": "", "to_addrs": []string{}, "size_bytes": len(mime), "flags": []string{}, "received_at": "2026-11-20T10:00:00Z", "sent_at": nil, "deleted_at": nil, "uid": 2})
	for tipo, raw := range map[string][]byte{"message": fila, "mime_message": mime} {
		sum := sha256.Sum256(raw)
		c.filas = append(c.filas, storage.StreamSourceRow{Kind: tipo, ID: id, Size: int64(len(raw)), SHA256: hex.EncodeToString(sum[:])})
		c.cuerpos[storage.LegacySourceCursor{Kind: tipo, ID: id}] = raw
	}
	slices.SortFunc(c.filas, func(a, b storage.StreamSourceRow) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.ID, b.ID))
	})
}

// retirar es lo que hace services/mail con la fuente ya importada (ADR 0097): se van los
// mensajes, sus MIME, los hilos y los envíos terminados. Se quedan la cuenta, las carpetas
// y lo que el servidor no terminó de enviar. A la bóveda que la importó entera se le siguen
// diciendo el recuento y el total de entonces.
func (c *correo) retirar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.capturadas = slices.Clone(c.filas)
	if c.estado.Mode != "legacy" {
		for _, fila := range c.filas {
			if fila.Kind == "outbound" {
				c.enviosDeEntonces++
			}
		}
	}
	c.filas = slices.DeleteFunc(c.filas, func(fila storage.StreamSourceRow) bool {
		cursor := storage.LegacySourceCursor{Kind: fila.Kind, ID: fila.ID}
		terminado := false
		if fila.Kind == "outbound" || fila.Kind == "mime_outbound" {
			var envio struct {
				State string `json:"state"`
			}
			_ = json.Unmarshal(c.cuerpos[storage.LegacySourceCursor{Kind: "outbound", ID: fila.ID}], &envio)
			terminado = model.EnvioTerminado(envio.State)
		}
		if !terminado && fila.Kind != "message" && fila.Kind != "mime_message" && fila.Kind != "thread" {
			return false
		}
		if fila.Kind != "outbound" {
			delete(c.cuerpos, cursor)
		}
		return true
	})
}

// retenido deja el servidor ya en `frozen` con la época que se diga, como el de
// una cuenta que retuvo su correo con Matrix.
func (c *correo) retenido(epoch string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.congelar(epoch)
}

func (c *correo) congelar(epoch string) {
	started := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	c.estado = storage.LegacyMigrationState{Scope: ambito, Mode: "frozen", Epoch: epoch, StartedAt: &started}
	for _, fila := range c.filas {
		if fila.Kind == "mime_message" || fila.Kind == "mime_outbound" {
			c.estado.Blobs++
		} else {
			c.estado.Rows++
		}
	}
}

func (c *correo) vigente(epoch string) (contract.KeyPlan, bool) {
	planes := c.planes[epoch]
	if len(planes) == 0 {
		return contract.KeyPlan{}, false
	}
	return planes[len(planes)-1], true
}

// --- Fuente del correo retenido (privateMail.Source y el Begin del servidor) ---

func (c *correo) PrivateStorageCapabilities(_ context.Context, scope storage.Scope) (storage.AppMigrationState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if scope != ambito {
		return storage.AppMigrationState{}, contract.ErrContract
	}
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: c.estado, MaxBodyBytes: 50 << 20, PrivateIngressReady: true}, nil
}

func (c *correo) PrivateStorageState(context.Context, storage.Scope) (storage.LegacyMigrationState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.estado, nil
}

func (c *correo) PrivateStorageSourcePage(_ context.Context, scope storage.Scope, epoch string, after storage.LegacySourceCursor) (storage.StreamSourcePage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if scope != ambito || epoch != c.estado.Epoch || c.estado.Mode == "legacy" {
		return storage.StreamSourcePage{}, contract.ErrContract
	}
	page := storage.StreamSourcePage{Scope: scope, Epoch: epoch, Rows: []storage.StreamSourceRow{}}
	for _, fila := range c.filas {
		if fila.Kind > after.Kind || fila.Kind == after.Kind && fila.ID > after.ID {
			page.Rows = append(page.Rows, fila)
		}
	}
	return page, nil
}

func (c *correo) OpenPrivateStorageSource(_ context.Context, _ storage.Scope, _ string, row storage.StreamSourceRow) (io.ReadCloser, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	body, ok := c.cuerpos[storage.LegacySourceCursor{Kind: row.Kind, ID: row.ID}]
	if !ok {
		return nil, contract.ErrContract
	}
	return io.NopCloser(bytes.NewReader(body)), nil
}

// ProvisionAndBeginPrivateStorageMigration es el Begin del servidor: solo con la
// clave de entrada de esa época ya dada de alta, y nunca otra época encima.
func (c *correo) ProvisionAndBeginPrivateStorageMigration(_ context.Context, scope storage.Scope, epoch string) (storage.LegacyMigrationState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.begins = append(c.begins, epoch)
	if _, ok := c.vigente(epoch); !ok || scope != ambito {
		return storage.LegacyMigrationState{}, contract.ErrContract
	}
	switch {
	case c.estado.Mode == "legacy":
		c.congelar(epoch)
	case c.estado.Epoch != epoch:
		return storage.LegacyMigrationState{}, contract.ErrContract
	}
	return c.estado, nil
}

// PrivateStorageUnfinishedOutbound contesta como services/mail: de la captura de esa
// época, las filas 'outbound' y cuáles no estaban terminadas.
func (c *correo) PrivateStorageUnfinishedOutbound(_ context.Context, scope storage.Scope, epoch string) (model.EnviosSinTerminar, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sinTerminar = append(c.sinTerminar, epoch)
	if scope != ambito || epoch != c.estado.Epoch || c.estado.Mode == "legacy" {
		return model.EnviosSinTerminar{}, contract.ErrContract
	}
	lista := model.EnviosSinTerminar{Epoch: epoch, IDs: []string{}}
	filas := c.filas
	if c.capturadas != nil && c.estado.Rows+c.estado.Blobs == int64(len(c.capturadas)) {
		filas = c.capturadas
	}
	for _, fila := range filas {
		if fila.Kind != "outbound" {
			continue
		}
		lista.Total++
		var envio struct {
			State string `json:"state"`
		}
		_ = json.Unmarshal(c.cuerpos[storage.LegacySourceCursor{Kind: fila.Kind, ID: fila.ID}], &envio)
		if !model.EnvioTerminado(envio.State) {
			lista.IDs = append(lista.IDs, fila.ID)
		}
	}
	lista.Total = max(lista.Total, c.enviosDeEntonces)
	return lista, nil
}

func (c *correo) PrivateSubmissions(storage.Scope, string) (api.PrivateMailSubmissionTransport, error) {
	if c.envios == nil {
		return nil, errors.New("sin envíos en estas pruebas")
	}
	return c.envios, nil
}

// relevo es el servidor de envío visto por el dispositivo: guarda cada envío con
// su generación y su control, y solo lo cambia quien trae el control vigente, como
// el de verdad. No entrega nada.
type relevo struct {
	mu        sync.Mutex
	acepta    bool // entrega lo que le llega; si no, nada sale
	recibos   map[string]model.SubmissionReceipt
	controles int
}

func errorDelRelevo(status int, code string) *api.Error {
	return &api.Error{Status: status, URL: "https://mail.invalid/private-storage/submissions", Body: `{"error":{"code":"` + code + `"}}`}
}

func (r *relevo) Submit(_ context.Context, input model.Submission, _ io.Reader, _ int64) (model.SubmissionReceipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	receipt, ok := r.recibos[input.Operation]
	if !r.acepta || !ok {
		return model.SubmissionReceipt{}, errors.New("nada sale en estas pruebas")
	}
	for i := range receipt.States {
		receipt.States[i] = "accepted"
	}
	return r.recibo(input.Operation)
}

func (r *relevo) Receipt(_ context.Context, op string) (model.SubmissionReceipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.recibo(op)
}

func (r *relevo) recibo(op string) (model.SubmissionReceipt, error) {
	receipt, ok := r.recibos[op]
	if !ok {
		return model.SubmissionReceipt{}, errorDelRelevo(404, "not_found")
	}
	receipt.States = slices.Clone(receipt.States)
	return receipt, nil
}

func (r *relevo) Register(_ context.Context, registration model.SubmissionRegistration) (model.SubmissionReceipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	input := registration.Input
	if existing, ok := r.recibos[input.Operation]; ok {
		if existing.Fingerprint != registration.Fingerprint || existing.Generation == 1 && existing.Control != input.Control {
			return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_control_changed")
		}
		return r.recibo(input.Operation)
	}
	states := make([]string, len(input.Recipients))
	for i := range states {
		states[i] = "ready"
	}
	r.recibos[input.Operation] = model.SubmissionReceipt{Operation: input.Operation, Fingerprint: registration.Fingerprint, States: states, Generation: 1, Control: input.Control}
	return r.recibo(input.Operation)
}

func (r *relevo) Control(_ context.Context, change model.SubmissionControlChange) (model.SubmissionReceipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	receipt, ok := r.recibos[change.Operation]
	switch {
	case !ok:
		return model.SubmissionReceipt{}, errorDelRelevo(404, "not_found")
	case receipt.Fingerprint != change.Fingerprint:
		return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_submission_changed")
	case receipt.Generation == change.Generation+1 && receipt.Control == change.NextControl && receipt.Canceled == change.Cancel:
		return r.recibo(change.Operation)
	case receipt.Generation != change.Generation || receipt.Control != change.Control:
		return model.SubmissionReceipt{}, errorDelRelevo(409, "private_mail_control_changed")
	case receipt.Canceled:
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
	r.recibos[change.Operation] = receipt
	r.controles++
	return r.recibo(change.Operation)
}

// --- Control de la entrada privada (ingress.HTTPControl y el estado del alta) ---

func (c *correo) Enrollment(_ context.Context, scope storage.Scope, epoch string) (contract.EnrollmentState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := contract.EnrollmentState{Version: 1, Scope: scope, Epoch: epoch, Status: "absent"}
	if plan, ok := c.vigente(epoch); ok {
		state.Status, state.Generation, state.Plan = "active", plan.Generation, &plan
	}
	return state, nil
}

// autoridad es la que el servidor da por buena: la de la clave activa en Sytue
// ID, nunca la que diga el cliente.
func (c *correo) autoridad() (matrixproof.Authority, error) {
	return vaultproof.Authority(ambito, c.registro)
}

func (c *correo) Challenge(_ context.Context, request contract.ControlRequest, authority matrixproof.Authority) (matrixproof.Action, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	actual, err := c.autoridad()
	if err != nil || authority != actual {
		return matrixproof.Action{}, contract.ErrRevoked
	}
	intent, err := matrixproof.IntentFor(request.Scope, actual.Generation, request.Epoch, request.Kind, request.Target, request)
	if err != nil {
		return matrixproof.Action{}, err
	}
	now := time.Now()
	c.nonce++
	action := matrixproof.Action{Version: 1, Generation: intent.Generation, Scope: intent.Scope, Epoch: intent.Epoch, Kind: intent.Kind, Target: intent.Target, RootKey: actual.RootKey, RequestSHA256: intent.RequestSHA256, Nonce: fmt.Sprintf("reto_%d", c.nonce), IssuedAt: now.UnixMilli(), ExpiresAt: now.Add(time.Minute).UnixMilli()}
	c.retos[action.Nonce] = action
	return action, nil
}

// verificar comprueba la firma contra el transcript retenido y la clave activa.
func (c *correo) verificar(proof contract.ControlProof, consumir bool) (matrixproof.Authorization, error) {
	expected, ok := c.retos[proof.Proof.Nonce]
	if !ok {
		expected, ok = c.firmadas[proof.Proof.Nonce]
		if !ok || consumir {
			return matrixproof.Authorization{}, contract.ErrRevoked
		}
	}
	authorization, err := vaultproof.Verify(expected, proof.Proof, c.registro, time.Now())
	if err != nil {
		return matrixproof.Authorization{}, contract.ErrRevoked
	}
	if digest, err := matrixproof.RequestDigest(proof.Request); err != nil || digest != expected.RequestSHA256 {
		return matrixproof.Authorization{}, contract.ErrContract
	}
	if consumir {
		delete(c.retos, expected.Nonce)
		c.firmadas[expected.Nonce] = expected
	}
	return authorization, nil
}

func (c *correo) Apply(_ context.Context, proof contract.ControlProof) (contract.ControlResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	authorization, err := c.verificar(proof, true)
	if err != nil {
		return contract.ControlResult{}, err
	}
	result := contract.ControlResult{Version: 1, Authorization: authorization}
	request := proof.Request
	switch request.Kind {
	case "key.enroll":
		return result, c.alta(*request.Enrollment)
	case "task.claim":
		claim, err := c.reclamar(request)
		if err == nil {
			c.tareas[claim.Task.ID].firma = authorization.SigningKey
		}
		result.Claim = &claim
		return result, err
	case "task.ack":
		receipt, err := c.recibir(request)
		result.Receipt = &receipt
		return result, err
	default:
		return contract.ControlResult{}, contract.ErrContract
	}
}

// alta: la primera generación si no hay ninguna, el mismo plan otra vez, o el
// siguiente si lo autoriza la bóveda (la rotación de la cuarta tanda).
func (c *correo) alta(plan contract.KeyPlan) error {
	c.intentosAlta = append(c.intentosAlta, plan)
	current, ok := c.vigente(plan.Epoch)
	switch {
	case !ok && plan.Generation == 1:
	case ok && plan == current:
		return nil
	case ok && plan.Generation == current.Generation+1 && !c.rechazarRotacion:
	default:
		return contract.ErrRevoked
	}
	c.planes[plan.Epoch] = append(c.planes[plan.Epoch], plan)
	return nil
}

func (c *correo) reclamar(request contract.ControlRequest) (contract.Claim, error) {
	t := c.tareas[request.Claim.TaskID]
	if t == nil || t.recibo != nil || t.task.Epoch != request.Epoch {
		return contract.Claim{}, contract.ErrClaim
	}
	if t.claim != nil && t.claim.Token == request.Claim.Token && t.claim.Target == request.Target {
		return *t.claim, nil
	}
	generation := int64(1)
	if t.claim != nil {
		if t.claim.ExpiresAt.After(time.Now()) {
			return contract.Claim{}, contract.ErrClaim
		}
		generation = t.claim.Generation + 1
	}
	claim := contract.Claim{Version: 1, Task: t.task, Target: request.Target, Token: request.Claim.Token, Generation: generation, ExpiresAt: time.Now().Add(time.Duration(request.Claim.LeaseSeconds) * time.Second).UTC()}
	t.claim = &claim
	return claim, nil
}

func mismaReclamacion(a, b contract.Claim) bool {
	return a.Task == b.Task && a.Target == b.Target && a.Token == b.Token && a.Generation == b.Generation && a.ExpiresAt.Equal(b.ExpiresAt)
}

func (c *correo) recibir(request contract.ControlRequest) (contract.Receipt, error) {
	if c.perderRecibo {
		c.perderRecibo = false
		return contract.Receipt{}, errors.New("se cortó la conexión antes del recibo")
	}
	ack := request.Acknowledgment
	t := c.tareas[ack.Claim.Task.ID]
	if t == nil || t.claim == nil || !mismaReclamacion(*t.claim, ack.Claim) {
		return contract.Receipt{}, contract.ErrClaim
	}
	receipt := ack.Receipt
	t.recibo = &receipt
	return receipt, nil
}

func (c *correo) reclamacionVigente(proof contract.ControlProof) (*tarea, error) {
	if proof.Claim == nil {
		return nil, contract.ErrClaim
	}
	t := c.tareas[proof.Claim.Task.ID]
	if t == nil || t.claim == nil || t.recibo != nil || !mismaReclamacion(*t.claim, *proof.Claim) || !t.claim.ExpiresAt.After(time.Now()) {
		return nil, contract.ErrClaim
	}
	return t, nil
}

func (c *correo) Revalidate(_ context.Context, proof contract.ControlProof) (matrixproof.Authorization, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	authorization, err := c.verificar(proof, false)
	if err != nil {
		return matrixproof.Authorization{}, err
	}
	if _, err := c.reclamacionVigente(proof); err != nil {
		return matrixproof.Authorization{}, err
	}
	return authorization, nil
}

func (c *correo) Open(_ context.Context, proof contract.ControlProof) (storage.StreamSourceRow, io.ReadCloser, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.verificar(proof, false); err != nil {
		return storage.StreamSourceRow{}, nil, err
	}
	t, err := c.reclamacionVigente(proof)
	if err != nil {
		return storage.StreamSourceRow{}, nil, err
	}
	return t.task.Cipher, io.NopCloser(bytes.NewReader(t.cifrado)), nil
}

func (c *correo) Pending(_ context.Context, scope storage.Scope, epoch, after string, limit int) (contract.PendingPage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	page := contract.PendingPage{Version: 1, Scope: scope, Epoch: epoch, Tasks: []contract.Task{}}
	ids := make([]string, 0, len(c.tareas))
	for id, t := range c.tareas {
		if id > after && t.recibo == nil && t.task.Epoch == epoch {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids[:min(len(ids), limit)] {
		page.Tasks = append(page.Tasks, c.tareas[id].task)
	}
	return page, nil
}

// Inspect es lo que el servidor sabe de una entrega: su plan y, si alguien la
// reclamó, a qué destino. El receptor lo mira antes de reclamar (traspaso entre
// dispositivos); aquí nadie más la ha reclamado.
func (c *correo) Inspect(_ context.Context, _ storage.Scope, epoch, id string) (contract.TaskState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.tareas[id]
	if t == nil || t.task.Epoch != epoch {
		return contract.TaskState{}, contract.ErrContract
	}
	state := contract.TaskState{Version: 1, Task: t.task}
	for _, plan := range c.planes[epoch] {
		if plan.Generation == t.task.KeyGeneration && plan.KeyID == t.task.KeyID {
			state.Plan = plan
		}
	}
	if t.claim != nil {
		state.Assignment = &contract.Assignment{Target: t.claim.Target, Generation: t.claim.Generation, SigningKey: t.firma, ExpiresAt: t.claim.ExpiresAt}
		state.Receipt = t.recibo
	}
	return state, nil
}

func (c *correo) OpenHandoff(context.Context, contract.ControlProof, contract.Task) (storage.StreamSourceRow, io.ReadCloser, error) {
	return storage.StreamSourceRow{}, nil, errors.New("sin traspasos entre dispositivos en estas pruebas")
}

// entregar es la admisión SMTP: cifra para el plan que se diga el MIME y su
// sobre de enrutado, como persistPrivateInbound.
func (c *correo) entregar(t *testing.T, plan contract.KeyPlan, id string, mime []byte) contract.Task {
	t.Helper()
	return c.entregarSobre(t, plan, id, model.InboundEnvelope{ID: "msg_" + id, MailboxID: "inbox", Size: int64(len(mime)), ReceivedAt: time.Now().UTC()}, mime)
}

// entregarSobre es entregar con el sobre que se diga: el de una importación
// (POST /api/v1/messages/import) lleva además la carpeta, la fecha y las marcas
// del origen.
func (c *correo) entregarSobre(t *testing.T, plan contract.KeyPlan, id string, sobre model.InboundEnvelope, mime []byte) contract.Task {
	t.Helper()
	metadata, err := json.Marshal(sobre)
	if err != nil {
		t.Fatal(err)
	}
	var cifrado bytes.Buffer
	task, err := agecipher.Seal(t.Context(), &cifrado, plan, id, "mail.receive", metadata, bytes.NewReader(mime), int64(len(mime)))
	if err != nil {
		t.Fatal(err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tareas[id] = &tarea{task: task, cifrado: cifrado.Bytes()}
	return task
}

func (c *correo) tarea(id string) tarea {
	c.mu.Lock()
	defer c.mu.Unlock()
	return *c.tareas[id]
}

// --- El banco: la bóveda de verdad, su diario, Rooms y Mail ---

type banco struct {
	fake   *pqvaulttest.Fake
	vault  *pqvault.Vault
	device application.Device
	drive  *api.Drive
	cuenta *api.Account
	rooms  *rooms
	correo *correo
	diario *offline.Store
}

func nuevoBanco(t *testing.T) *banco {
	t.Helper()
	fake, drive, account := pqvaulttest.New(t, ambito)
	vault, device := abrirBoveda(t, drive, account)
	var public recoverywrap.PQVaultVerifyKey
	if len(fake.Signing) != 1 || json.Unmarshal(fake.Signing[0].PublicKey, &public) != nil {
		t.Fatal("la clave de firma de la bóveda no está en Sytue ID")
	}
	registro := vaultproof.Registered{Generation: fake.Signing[0].Generation, KeyID: fake.Signing[0].KeyID, Public: public}
	autoridad, err := vaultproof.Authority(ambito, registro)
	if err != nil {
		t.Fatal(err)
	}
	if err := device.RequireStorageAuthority(autoridad); err != nil {
		t.Fatal("la autoridad del banco no es la de esta bóveda", err)
	}
	diario, err := offline.OpenWithSecrets(t.TempDir(), new(authtest.Secrets))
	if err != nil {
		t.Fatal(err)
	}
	return &banco{fake: fake, vault: vault, device: device, drive: drive, cuenta: account, rooms: &rooms{autoridad: autoridad}, correo: nuevoCorreo(registro), diario: diario}
}

// abrirBoveda abre la bóveda del correo como la app nativa. La segunda vez es otro
// dispositivo de la misma persona.
func abrirBoveda(t *testing.T, drive *api.Drive, account *api.Account) (*pqvault.Vault, *vaultingress.Device) {
	t.Helper()
	vault, err := pqvault.Open(t.Context(), pqvault.Config{Scope: ambito, Server: drive, Registry: account, UnlockKey: bytes.Repeat([]byte{7}, recoverywrap.UnlockKeyLen)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)
	store, err := vaultfiles.New(vault)
	if err != nil {
		t.Fatal(err)
	}
	device, err := vaultingress.New(store)
	if err != nil {
		t.Fatal(err)
	}
	return vault, device
}

func (b *banco) autoridad() matrixproof.Authority {
	b.rooms.mu.Lock()
	defer b.rooms.mu.Unlock()
	return b.rooms.autoridad
}

// app monta el correo en modo de bóveda como lo hace el anfitrión
// (cifrado.NuevoCorreoBoveda): sin origen histórico ni nada de Matrix.
func (b *banco) app(t *testing.T) *application.Application {
	t.Helper()
	app, err := application.New(t.Context(), recursos{ctx: t.Context()}, application.Config{
		Gateway: b.drive, Source: b.correo, Control: b.correo, Rooms: b.rooms, Authority: b.autoridad(),
		Journal: b.diario, Isolated: b.device, Vault: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	return app
}

// planAjeno es un plan de entrada cuya identidad no está en la bóveda: el de
// Matrix de antes del traspaso.
func planAjeno(t *testing.T, epoch string, generation int64) contract.KeyPlan {
	t.Helper()
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	plan := contract.KeyPlan{Version: 1, Scope: ambito, Epoch: epoch, Generation: generation, Profile: contract.Profile, Recipient: identity.Recipient().String()}
	plan.KeyID = contract.PublicFingerprint(plan.Recipient)
	return plan
}

// Preparar una cuenta nueva: la época del correo retenido es la inicial del
// ámbito, el servidor solo la empieza con la clave de entrada ya dada de alta
// (firmada por la bóveda y verificada contra Sytue ID), su secreto vive en la
// bóveda y el buzón del servidor queda importado en ella. A Rooms no se le pide
// ningún corte de identidad. Reabrir no empieza nada otra vez.
func TestBovedaPreparaYDaDeAltaLaClaveDeEntrada(t *testing.T) {
	t.Parallel()
	b := nuevoBanco(t)
	app := b.app(t)
	if _, err := app.ReadyRepository(t.Context()); err == nil {
		t.Fatal("listo sin preparar")
	}
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := app.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	epoch, err := transfer.InitialSourceEpoch(ambito)
	if err != nil {
		t.Fatal(err)
	}
	c := b.correo
	if len(c.begins) != 1 || c.begins[0] != epoch || c.estado.Mode != "frozen" || c.estado.Epoch != epoch {
		t.Fatalf("la época del servidor: begins=%v estado=%+v", c.begins, c.estado)
	}
	plan, ok := c.vigente(epoch)
	if !ok || plan.Generation != 1 || len(c.planes[epoch]) != 1 {
		t.Fatalf("alta: %+v", c.planes)
	}
	if _, found, err := b.vault.ReadIngressSecret(t.Context(), keyring.SecretName(ambito, epoch, 1, plan.KeyID)); err != nil || !found {
		t.Fatal("el secreto del plan no está en la bóveda", found, err)
	}
	if b.rooms.cortes != 0 {
		t.Fatal("se pidió un corte de identidad de Matrix en modo de bóveda")
	}
	repository, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	messages, _, err := repository.Messages(t.Context(), "inbox", "", 50)
	if err != nil || len(messages) != 1 || messages[0].ID != "retenido" {
		t.Fatal("el correo del servidor no está en la bóveda", messages, err)
	}

	// Otra apertura sobre la misma bóveda y el mismo diario no empieza otra
	// época ni da de alta otra clave.
	again := b.app(t)
	if err := again.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(c.begins) != 1 || len(c.planes[epoch]) != 1 {
		t.Fatalf("reabrir volvió a empezar: begins=%v, %d planes", c.begins, len(c.planes[epoch]))
	}
	for _, intento := range c.intentosAlta {
		if intento != plan {
			t.Fatalf("reabrir propuso otra clave de entrada: generación %d", intento.Generation)
		}
	}
}

// Si la autoridad del correo cambia entre montar y preparar (otra bóveda tras un
// vaciado, o vuelve Matrix), el alta falla cerrada: ni clave nueva ni época.
func TestBovedaNoDaDeAltaConOtraAutoridad(t *testing.T) {
	t.Parallel()
	b := nuevoBanco(t)
	app := b.app(t)
	otra := b.autoridad()
	otra.Generation++
	b.rooms.poner(otra)
	if err := app.Prepare(t.Context()); !errors.Is(err, contract.ErrRevoked) {
		t.Fatalf("preparó con otra autoridad: %v", err)
	}
	if len(b.correo.begins) != 0 || len(b.correo.intentosAlta) != 0 || len(b.correo.planes) != 0 {
		t.Fatalf("algo cambió en el servidor: begins=%v altas=%v", b.correo.begins, b.correo.intentosAlta)
	}
}

// Tras un traspaso, la época retenida del servidor tiene el plan de entrada de
// Matrix, cuya identidad la bóveda no tiene: el alta propone el siguiente, una
// sola vez. Si el servidor no lo autoriza, nada cambia; el reintento recupera
// el mismo candidato en vez de crear otro.
func TestBovedaRotaElPlanDeEntradaQueNoTiene(t *testing.T) {
	t.Parallel()
	b := nuevoBanco(t)
	c := b.correo
	c.retenido(epocaDeMatrix)
	matrix := planAjeno(t, epocaDeMatrix, 1)
	c.planes[epocaDeMatrix] = []contract.KeyPlan{matrix}
	c.rechazarRotacion = true
	app := b.app(t)
	if err := app.Prepare(t.Context()); !errors.Is(err, contract.ErrRevoked) {
		t.Fatalf("rotó sin autorización: %v", err)
	}
	if len(c.intentosAlta) != 1 || c.intentosAlta[0].Generation != 2 || len(c.planes[epocaDeMatrix]) != 1 {
		t.Fatalf("intentos: %v planes: %v", c.intentosAlta, c.planes)
	}
	candidato := c.intentosAlta[0]

	c.mu.Lock()
	c.rechazarRotacion = false
	c.mu.Unlock()
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.vigente(epocaDeMatrix); got != candidato || len(c.planes[epocaDeMatrix]) != 2 || c.planes[epocaDeMatrix][0] != matrix {
		t.Fatalf("el plan vigente no es el candidato de antes: %+v", c.planes)
	}
	if len(c.begins) != 0 {
		t.Fatal("una época ya retenida se volvió a empezar", c.begins)
	}
	if _, found, err := b.vault.ReadIngressSecret(t.Context(), keyring.SecretName(ambito, epocaDeMatrix, 2, candidato.KeyID)); err != nil || !found {
		t.Fatal("el secreto del plan rotado no está en la bóveda", found, err)
	}
}

// El receptor reclama lo cifrado para SU clave, lo abre en la bóveda, lo guarda
// como un mensaje más de la Entrada y da el recibo con la referencia de la
// bóveda. Lo cifrado para el plan de Matrix se queda en la cola, sin reclamar.
func TestBovedaRecibeYDaElRecibo(t *testing.T) {
	t.Parallel()
	b := nuevoBanco(t)
	c := b.correo
	c.retenido(epocaDeMatrix)
	matrix := planAjeno(t, epocaDeMatrix, 1)
	c.planes[epocaDeMatrix] = []contract.KeyPlan{matrix}
	app := b.app(t)
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	plan, _ := c.vigente(epocaDeMatrix)
	mime := []byte("From: fuera@example.org\r\nTo: persona@example.test\r\nSubject: Recien llegado\r\nMessage-ID: <nuevo@example.org>\r\n\r\nHola desde fuera\r\n")
	c.entregar(t, matrix, "entrega_matrix", []byte("cifrado para Matrix"))
	nueva := c.entregar(t, plan, "entrega_boveda", mime)

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var cambios []ingress.PollResult
	err := app.RunReceiver(ctx, func(result ingress.PollResult, err error) {
		if err != nil {
			t.Error("el receptor falló", err)
		}
		cambios = append(cambios, result)
		if result.Completed > 0 || err != nil {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || len(cambios) == 0 || cambios[0] != (ingress.PollResult{Attempted: 1, Completed: 1}) {
		t.Fatalf("receptor: %v %+v", err, cambios)
	}

	recibida := c.tarea("entrega_boveda")
	if recibida.recibo == nil || recibida.claim == nil || recibida.recibo.TaskID != nueva.ID || recibida.recibo.Commit.RoomID != b.vault.PublicationTarget().RoomID || recibida.claim.Target != b.vault.PublicationTarget() {
		t.Fatalf("recibo: %+v reclamación: %+v", recibida.recibo, recibida.claim)
	}
	if ajena := c.tarea("entrega_matrix"); ajena.claim != nil || ajena.recibo != nil {
		t.Fatal("se reclamó lo cifrado para el plan de Matrix")
	}
	repository, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	body, err := repository.Raw(t.Context(), "msg_entrega_boveda")
	if err != nil {
		t.Fatal("el correo recibido no está en la bóveda", err)
	}
	raw, err := io.ReadAll(body)
	_ = body.Close()
	if err != nil || !bytes.Equal(raw, mime) {
		t.Fatal("el MIME recibido cambió", err)
	}
	messages, _, err := repository.Messages(t.Context(), "inbox", "", 50)
	if err != nil || len(messages) != 2 {
		t.Fatal("la Entrada no tiene el retenido y el recibido", messages, err)
	}
}

// Lo importado a una cuenta con la bóveda («Trae tus datos») llega por la misma
// cola que el SMTP. El receptor lo guarda en la carpeta que pidió (aquí no existe
// y la crea), con la fecha y las marcas del origen, y da el recibo: el worker
// reconcilia justo después de guardar, así que también la reconciliación tiene
// que aceptar el sobre con la carpeta que eligió el receptor.
//
// VISTO EN ROJO (2026-12-06), reconciliando con el sobre de la cola (sin
// adoptEnvelope en IngressExecutor.reconcile): «el receptor falló mail:
// concurrent private revisions require resolution» y, sin recibo, «receptor:
// context canceled».
func TestBovedaRecibeLoImportadoEnSuCarpeta(t *testing.T) {
	t.Parallel()
	b := nuevoBanco(t)
	c := b.correo
	c.retenido(epocaDeMatrix)
	c.planes[epocaDeMatrix] = []contract.KeyPlan{planAjeno(t, epocaDeMatrix, 1)}
	app := b.app(t)
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	plan, _ := c.vigente(epocaDeMatrix)
	mime := []byte("From: origen@example.org\r\nTo: persona@example.test\r\nSubject: De Gmail\r\nMessage-ID: <viejo@example.org>\r\n\r\nHola desde 2019\r\n")
	fecha := time.Date(2019, 5, 4, 3, 2, 1, 0, time.UTC)
	c.entregarSobre(t, plan, "importado", model.InboundEnvelope{
		ID: "msg_importado", MailboxID: "inbox", Size: int64(len(mime)), ReceivedAt: fecha,
		Subject: "De Gmail", From: "origen@example.org", Keywords: []string{api.MailFlagSeen, api.MailFlagFlagged},
		Import: &model.ImportTarget{MailboxName: "Proyectos"},
	}, mime)

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	err := app.RunReceiver(ctx, func(result ingress.PollResult, err error) {
		if err != nil {
			t.Error("el receptor falló", err)
		}
		if result.Completed > 0 || err != nil {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || c.tarea("importado").recibo == nil {
		t.Fatalf("receptor: %v", err)
	}
	repository, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := repository.Mailboxes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(boxes, func(box api.Mailbox) bool { return box.Name == "Proyectos" })
	if i < 0 {
		t.Fatalf("no se creó la carpeta pedida: %+v", boxes)
	}
	messages, _, err := repository.Messages(t.Context(), boxes[i].ID, "", 50)
	if err != nil || len(messages) != 1 || messages[0].ID != "msg_importado" {
		t.Fatal("lo importado no está en su carpeta", messages, err)
	}
	m := messages[0]
	if !m.ReceivedAt.Equal(fecha) || !m.Has(api.MailFlagSeen) || !m.Has(api.MailFlagFlagged) || m.Subject != "De Gmail" {
		t.Fatalf("lo importado perdió lo del origen: %+v", m)
	}
}

// Un navegador que ya usó Mail de Matrix tiene, en el MISMO diario cifrado que
// luego usa la bóveda (la web crea los dos con `PqcEncryptedJournal(scope)`, y el
// dueño y los espacios de nombres son los mismos), el trabajo que Matrix dejó a
// medias: un alta de entrada, la importación del correo retenido, una escritura,
// una entrega reclamada. Tras el traspaso nada de eso puede terminar (los
// dispositivos de Matrix quedaron vallados), y la bóveda no puede quedarse
// cerrada por ello: lo retira al preparar. Igual lo que dejó una bóveda anterior
// que se vació. Lo que es de la bóveda (su destino) y lo que no lleva destino se
// queda donde estaba.
//
// VISTO EN ROJO (2026-12-06), sin retirarTrabajoAjeno en Prepare: el alta,
// «inscripcion: mail receiver enrollment: intencion: ingress: device
// authorization was revoked» (también la de la bóveda vaciada); la importación,
// «origen_boveda: mail vault source: pqvault: la bóveda no coincide con su
// identidad»; la escritura, «importar: mail vault import: inicializar: mail:
// invalid private mailbox record»; la entrega reclamada, «lo ajeno sigue en el
// diario». Retirando también lo propio, «se retiró una entrega pendiente de la
// bóveda»; y lo que no lleva destino, «se retiró un envío pendiente».
func TestBovedaRetiraDelDiarioLoAjenoQueQuedoAMedias(t *testing.T) {
	t.Parallel()
	dueno := ambito.Tenant + "\x00" + ambito.Subject + "\x00" + ambito.Product
	matrix := storage.PublicationTarget{RoomID: "!correo-matrix:sytue.test", DeviceID: "MATRIXWEB"}
	autoridadMatrix := matrixproof.Authority{Version: 1, Scope: ambito, UserID: storage.IsolatedMatrixUserPrefix(ambito) + "web", RootKey: strings.Repeat("A", 42) + "E", Generation: 5, Status: "active"}
	casos := []struct {
		nombre, espacio, id string
		valor               func(plan contract.KeyPlan) any
	}{
		{"alta de entrada a medias", storage.PrivateIngressEnrollmentNamespace, epocaDeMatrix, func(plan contract.KeyPlan) any {
			return map[string]any{"v": 1, "scope": ambito, "epoch": epocaDeMatrix, "target": matrix, "authority": autoridadMatrix, "plan": plan}
		}},
		{"importación del correo retenido a medias", "mail-private-source-import-v1", "snapshot", func(contract.KeyPlan) any {
			return transfer.SourceBeginIntent{Version: 1, Scope: ambito, Epoch: epocaDeMatrix, Target: matrix}
		}},
		{"escritura a medias", "mail-private-writes-v1", strings.Repeat("ab", 32), func(contract.KeyPlan) any {
			return map[string]any{"v": 1, "scope": ambito, "target": matrix, "header": map[string]any{"type": "message", "id": "m1"}, "revision": "r1", "payload": []byte(`{}`)}
		}},
		{"entrega reclamada", storage.PrivateIngressNamespace, "entrega_matrix", func(contract.KeyPlan) any {
			return map[string]any{"authority": autoridadMatrix, "v": 1, "scope": ambito, "epoch": epocaDeMatrix, "id": "entrega_matrix", "target": matrix, "token": "token_matrix"}
		}},
		{"alta de una bóveda que se vació", storage.PrivateIngressEnrollmentNamespace, epocaDeMatrix, func(plan contract.KeyPlan) any {
			anterior := storage.PublicationTarget{RoomID: "!boveda-vaciada:sytue.test", DeviceID: "pq-anterior"}
			return map[string]any{"v": 1, "scope": ambito, "epoch": epocaDeMatrix, "target": anterior, "authority": autoridadMatrix, "plan": plan}
		}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			b := nuevoBanco(t)
			c := b.correo
			c.retenido(epocaDeMatrix)
			plan := planAjeno(t, epocaDeMatrix, 1)
			c.planes[epocaDeMatrix] = []contract.KeyPlan{plan}
			if err := b.diario.Write(dueno, caso.espacio, caso.id, caso.valor(plan)); err != nil {
				t.Fatal(err)
			}
			// Trabajo de la bóveda que sigue pendiente: una entrega reclamada con
			// su destino y un envío (sin destino propio). Ninguno se toca.
			propia := map[string]any{"v": 1, "scope": ambito, "epoch": epocaDeMatrix, "id": "entrega_boveda", "target": b.vault.PublicationTarget(), "token": "token_boveda"}
			if err := b.diario.Write(dueno, storage.PrivateIngressNamespace, "entrega_boveda", propia); err != nil {
				t.Fatal(err)
			}
			const operacion = "11111111-1111-4111-8111-111111111111"
			envio := map[string]any{"v": 1, "attempt": map[string]any{"scope": ambito, "epoch": epocaDeMatrix, "operation": operacion}}
			if err := b.diario.Write(dueno, storage.MailOutboundNamespace, operacion, envio); err != nil {
				t.Fatal(err)
			}

			app := b.app(t)
			if err := app.Prepare(t.Context()); err != nil {
				t.Fatalf("lo ajeno del diario cerró la bóveda: %v", err)
			}
			var resto json.RawMessage
			if found, err := b.diario.Read(dueno, caso.espacio, caso.id, &resto); err != nil || found && bytes.Contains(resto, []byte(matrix.RoomID)) {
				t.Fatalf("lo ajeno sigue en el diario: %s %v", resto, err)
			}
			if found, err := b.diario.Read(dueno, storage.PrivateIngressNamespace, "entrega_boveda", &resto); err != nil || !found {
				t.Fatal("se retiró una entrega pendiente de la bóveda", found, err)
			}
			if found, err := b.diario.Read(dueno, storage.MailOutboundNamespace, operacion, &resto); err != nil || !found {
				t.Fatal("se retiró un envío pendiente", found, err)
			}
		})
	}
}

// Los envíos no llevan destino, así que la criba de arriba no los toca; pero uno
// de otra época que la que retiene el servidor, o de otro ámbito, no saldrá nunca
// de esta bóveda: CommitOutbound lo rechaza igual que PendingOutbound. Con la
// autoridad de la bóveda tampoco saldrá de Matrix, que ya no abre ese ámbito. Se
// retira al preparar, y deja de contar como trabajo pendiente al cerrar sesión;
// queda su registro, que la persona ve en «No saldrán» («traspaso»: no se llegó a
// compartir ni a intentar). Lo que es de esta época y no vale por otra causa, o no
// se entiende, no se sabe ajeno: se salta y se queda, en la lista de saltados.
//
// VISTO EN ROJO (2026-12-06), sin retirarEnviosAjenos en Prepare: «sigue en el
// diario un envío que no saldrá nunca» para el de otra época y el de otro ámbito,
// y «lo saltado no es lo que se guardó» (estaban los seis). Con EnvioAjeno sin
// mirar si la fila está bien formada, «se borró sin decirlo un envío que no se
// sabe ajeno» para el que no tiene época y el guardado con otro id; y sin mirar
// la época, para el de esta época que no vale.
//
// VISTO EN ROJO (2026-12-07), retirando sin registrar: «lo retirado no queda en
// No saldrán: [] <nil>».
func TestBovedaRetiraLosEnviosDeOtraEpocaYGuardaLosQueNoSeEntienden(t *testing.T) {
	t.Parallel()
	dueno := ambito.Tenant + "\x00" + ambito.Subject + "\x00" + ambito.Product
	const otraEpoca = "33333333-3333-4333-8333-333333333333"
	envio := func(scope storage.Scope, epoch, operation string) map[string]any {
		return map[string]any{"v": 1, "attempt": map[string]any{"scope": scope, "epoch": epoch, "operation": operation}}
	}
	otroAmbito := storage.Scope{Tenant: ambito.Tenant, Subject: "otra-persona", Product: ambito.Product}
	retirados := map[string]any{
		"11111111-1111-4111-8111-000000000001": envio(ambito, otraEpoca, "11111111-1111-4111-8111-000000000001"),
		"11111111-1111-4111-8111-000000000002": envio(otroAmbito, epocaDeMatrix, "11111111-1111-4111-8111-000000000002"),
	}
	guardados := map[string]any{
		// De esta época, y no vale (le falta todo lo demás): no se sabe ajeno.
		"11111111-1111-4111-8111-000000000003": envio(ambito, epocaDeMatrix, "11111111-1111-4111-8111-000000000003"),
		// No se entiende.
		"11111111-1111-4111-8111-000000000004": map[string]any{"attempt": "ilegible"},
		// Sin época: está mal formado, no es de otra.
		"11111111-1111-4111-8111-000000000005": envio(ambito, "", "11111111-1111-4111-8111-000000000005"),
		// De otra época, pero guardado con otro id: no es la intención que dice ser.
		"11111111-1111-4111-8111-000000000006": envio(ambito, otraEpoca, "11111111-1111-4111-8111-000000000007"),
	}
	b := nuevoBanco(t)
	b.correo.retenido(epocaDeMatrix)
	b.correo.planes[epocaDeMatrix] = []contract.KeyPlan{planAjeno(t, epocaDeMatrix, 1)}
	for _, filas := range []map[string]any{retirados, guardados} {
		for id, valor := range filas {
			if err := b.diario.Write(dueno, storage.MailOutboundNamespace, id, valor); err != nil {
				t.Fatal(err)
			}
		}
	}

	app := b.app(t)
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	for id := range retirados {
		var resto json.RawMessage
		if found, err := b.diario.Read(dueno, storage.MailOutboundNamespace, id, &resto); err != nil || found {
			t.Errorf("sigue en el diario un envío que no saldrá nunca (%s): %s %v", id, resto, err)
		}
	}
	esperados := make([]string, 0, len(guardados))
	for id := range guardados {
		esperados = append(esperados, id)
		var resto json.RawMessage
		if found, err := b.diario.Read(dueno, storage.MailOutboundNamespace, id, &resto); err != nil || !found {
			t.Errorf("se borró sin decirlo un envío que no se sabe ajeno (%s): %v %v", id, found, err)
		}
	}
	repository, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pending, err := repository.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Errorf("envíos pendientes: %v %v", pending, err)
	}
	saltados, err := repository.EnviosSaltados(t.Context())
	ids := make([]string, 0, len(saltados))
	var registrados []string
	for _, saltado := range saltados {
		switch saltado.Motivo {
		case api.MotivoSaltadoNoVale:
			ids = append(ids, saltado.ID)
		case api.MotivoSaltadoTraspaso:
			registrados = append(registrados, saltado.ID)
		default:
			t.Errorf("motivo inesperado: %+v", saltado)
		}
	}
	slices.Sort(ids)
	slices.Sort(esperados)
	if err != nil || !slices.Equal(ids, esperados) {
		t.Errorf("lo saltado no es lo que se guardó: %v %v, y es %v", ids, err, esperados)
	}
	esperadosRetirados := make([]string, 0, len(retirados))
	for id := range retirados {
		esperadosRetirados = append(esperadosRetirados, id)
	}
	slices.Sort(esperadosRetirados)
	slices.Sort(registrados)
	if !slices.Equal(registrados, esperadosRetirados) {
		t.Errorf("lo retirado no queda en No saldrán: %v %v", registrados, err)
	}
}

// Un envío de otra época cuyo registro no se puede dejar (aquí, un campo que esta
// versión no entiende, aunque su `attempt` sí) no impide abrir el correo: se queda
// en el diario, se lista como «No sale desde aquí», la persona lo quita, y los demás
// se retiran igual.
//
// VISTO EN ROJO (2026-12-07), con el error del registro abortando la retirada: «no
// abre por un envío que se iba a tirar: envios_ajenos: mail: invalid private mailbox
// record».
func TestBovedaAbreAunqueNoPuedaRegistrarUnEnvioRetirado(t *testing.T) {
	t.Parallel()
	dueno := ambito.Tenant + "\x00" + ambito.Subject + "\x00" + ambito.Product
	const otraEpoca = "33333333-3333-4333-8333-333333333333"
	const (
		raro   = "11111111-1111-4111-8111-000000000011"
		normal = "11111111-1111-4111-8111-000000000012"
	)
	envio := func(operation string) map[string]any {
		return map[string]any{"v": 1, "attempt": map[string]any{"scope": ambito, "epoch": otraEpoca, "operation": operation}}
	}
	conCampoRaro := envio(raro)
	conCampoRaro["input"] = "de otra versión"
	b := nuevoBanco(t)
	b.correo.retenido(epocaDeMatrix)
	b.correo.planes[epocaDeMatrix] = []contract.KeyPlan{planAjeno(t, epocaDeMatrix, 1)}
	for id, valor := range map[string]any{raro: conCampoRaro, normal: envio(normal)} {
		if err := b.diario.Write(dueno, storage.MailOutboundNamespace, id, valor); err != nil {
			t.Fatal(err)
		}
	}

	app := b.app(t)
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal("no abre por un envío que se iba a tirar:", err)
	}
	var resto json.RawMessage
	if found, err := b.diario.Read(dueno, storage.MailOutboundNamespace, normal, &resto); err != nil || found {
		t.Errorf("el que sí se podía registrar no se retiró: %v %v", found, err)
	}
	if found, err := b.diario.Read(dueno, storage.MailOutboundNamespace, raro, &resto); err != nil || !found {
		t.Fatalf("se borró sin registro: %v %v", found, err)
	}
	repository, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	motivos := map[string]string{}
	saltados, err := repository.EnviosSaltados(t.Context())
	for _, saltado := range saltados {
		motivos[saltado.ID] = saltado.Motivo
	}
	if motivo, ok := motivos[raro]; err != nil || !ok || motivo != api.MotivoSaltadoNoVale {
		t.Errorf("el que se quedó no se lista como «No sale desde aquí»: %v %v", motivos, err)
	}
	if motivos[normal] != api.MotivoSaltadoTraspaso {
		t.Errorf("el retirado no queda en «No saldrán»: %v", motivos)
	}
	if err := repository.DescartarEnvioSaltado(t.Context(), raro); err != nil {
		t.Fatal("la persona no lo puede quitar:", err)
	}
}

// Lo que dejó programado otro catálogo y sigue en el diario que comparten en la
// web el Mail de Matrix y el de la bóveda (el caso 5 de la ADR 0087): su trabajo y
// su mensaje están en el catálogo de Matrix, que la bóveda no lee, así que de aquí
// no puede salir. Con la autoridad de la bóveda, abrir «Programados» lo cancela en
// el relevo y lo deja en «No saldrán»; lo mismo con lo de una bóveda que se vació.
// Sin el relevo no se toca: espera y se lista como «cancelando».
//
// La «bóveda de antes» es otra bóveda sobre otro servidor: su catálogo no es el de
// esta, como el de Matrix. Para el caso de Matrix se le quita a la fila el destino,
// que el Mail de Matrix no escribe.
//
// VISTO EN ROJO (2026-12-07): con destinoPropio de la aplicación siempre nil,
// ««Programados»: [] mail: concurrent private revisions require resolution» en «de
// Matrix» y «de una bóveda vaciada», y ««Programados»: [] mail: private source
// import is not complete» en «sin el relevo»; sin apartar las de otro catálogo en
// recorrerEnvios, ««Programados»: [{… Programado antes …}] <nil>» en «sin el
// relevo».
func TestBovedaCancelaLosEnviosQueMatrixDejoRegistrados(t *testing.T) {
	t.Parallel()
	dueno := ambito.Tenant + "\x00" + ambito.Subject + "\x00" + ambito.Product
	casos := []struct {
		nombre     string
		sinDestino bool
		conRelevo  bool
		motivo     string
	}{
		{"de Matrix", true, true, api.MotivoSaltadoTraspaso},
		{"de una bóveda vaciada", false, true, api.MotivoSaltadoTraspaso},
		{"sin el relevo", true, false, api.MotivoSaltadoCancelando},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			envios := &relevo{recibos: map[string]model.SubmissionReceipt{}}
			antes := nuevoBanco(t)
			antes.correo.retenido(epocaDeMatrix)
			antes.correo.planes[epocaDeMatrix] = []contract.KeyPlan{planAjeno(t, epocaDeMatrix, 1)}
			antes.correo.envios = envios
			appAntes := antes.app(t)
			if err := appAntes.Prepare(t.Context()); err != nil {
				t.Fatal(err)
			}
			repoAntes, err := appAntes.ReadyRepository(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			raw, err := eml.Componer(eml.Salida{De: "persona@example.test", Para: []string{"alguien@example.test"}, Asunto: "Programado antes", Texto: "Sale mañana"}, time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatal(err)
			}
			attempt, err := repoAntes.PrepareOutbound(t.Context(), api.MailOutgoing{Operation: uuid.NewString(), From: "persona@example.test", Recipients: []string{"alguien@example.test"}, MIME: raw, Consent: model.SMTPConsent, ReleaseAt: time.Now().Add(time.Hour)})
			if err != nil {
				t.Fatal(err)
			}
			if status, err := repoAntes.CommitOutbound(t.Context(), attempt); err != nil || !status.Queued {
				t.Fatal("no quedó programado antes", status, err)
			}
			appAntes.Close()
			op := attempt.Operation
			if caso.sinDestino {
				var fila map[string]json.RawMessage
				if found, err := antes.diario.Read(dueno, storage.MailOutboundNamespace, op, &fila); err != nil || !found {
					t.Fatal("no está la fila de antes", found, err)
				}
				delete(fila, "destino")
				if err := antes.diario.Write(dueno, storage.MailOutboundNamespace, op, fila); err != nil {
					t.Fatal(err)
				}
			}

			ahora := nuevoBanco(t)
			ahora.diario = antes.diario // el diario de la web es uno para los dos
			ahora.correo.retenido(epocaDeMatrix)
			ahora.correo.planes[epocaDeMatrix] = []contract.KeyPlan{planAjeno(t, epocaDeMatrix, 1)}
			if caso.conRelevo {
				ahora.correo.envios = envios
			}
			app := ahora.app(t)
			if err := app.Prepare(t.Context()); err != nil {
				t.Fatal(err)
			}
			repository, err := app.ReadyRepository(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if scheduled, err := repository.Scheduled(t.Context()); err != nil || len(scheduled) != 0 {
				t.Fatalf("«Programados»: %v %v", scheduled, err)
			}
			if cancelado := envios.recibos[op].Canceled; cancelado != caso.conRelevo {
				t.Errorf("cancelado en el relevo: %v, y con relevo es %v", cancelado, caso.conRelevo)
			}
			saltados, err := repository.EnviosSaltados(t.Context())
			if err != nil || len(saltados) != 1 || saltados[0].ID != op || saltados[0].Motivo != caso.motivo || saltados[0].Subject != "Programado antes" {
				t.Errorf("«No saldrán»: %+v %v", saltados, err)
			}
		})
	}
}

// «Del servidor, sin enviar» pregunta qué no estaba terminado al mismo services/mail que
// sirvió la captura, con la época de la bóveda, y solo enseña eso.
//
// VISTO EN ROJO (2026-12-13), sin pasar EnviosSinTerminar al repositorio: «se preguntó
// por [] (época …)».
func TestBovedaPreguntaQueEnviosNoEstabanTerminados(t *testing.T) {
	t.Parallel()
	b := nuevoBanco(t)
	b.correo.ponerEnvio("enviado", "sent", "")
	b.correo.ponerEnvio("programado", "queued", "scheduled")
	app := b.app(t)
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := app.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	repository, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	values, err := repository.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || values[0].Source.ID != "programado" {
		t.Fatal("lo retenido", values, err)
	}
	c := b.correo
	if len(c.sinTerminar) != 1 || c.sinTerminar[0] != c.estado.Epoch {
		t.Fatalf("se preguntó por %v (época %s)", c.sinTerminar, c.estado.Epoch)
	}
}
