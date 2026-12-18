// SPDX-License-Identifier: Apache-2.0
package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// InboundLegacyAdmission uses the SAME transaction for the storage fence, blob
// reservation and message insert. It never reacquires the pool while holding a
// row lock, so a one-connection pool remains usable during SMTP admission.
type InboundLegacyAdmission struct {
	tx        pgx.Tx
	recipient ResolvedAddress
}

func (a *InboundLegacyAdmission) Mailbox(ctx context.Context, role domain.SpecialUse) (domain.Mailbox, error) {
	return mailboxByRoleTx(ctx, a.tx, a.recipient.AccountID, role)
}

// Mailboxes son las carpetas de la cuenta admitida, para que la importación elija
// la suya (model.PlaceImport) con la cuenta ya bloqueada: la carpeta que crea y el
// mensaje que guarda en ella son la misma decisión.
func (a *InboundLegacyAdmission) Mailboxes(ctx context.Context) ([]domain.Mailbox, error) {
	rows, err := a.tx.Query(ctx, `SELECT id,tenant,account_id,parent_id,name,role,uid_validity,uid_next,created_at,updated_at FROM mailboxes WHERE tenant=current_setting('app.tenant',true) AND account_id=$1 ORDER BY id`, a.recipient.AccountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Mailbox
	for rows.Next() {
		mailbox, err := scanMailboxRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, mailbox)
	}
	return out, rows.Err()
}

// CreateMailbox crea en la cuenta admitida la carpeta que pide una importación.
func (a *InboundLegacyAdmission) CreateMailbox(ctx context.Context, name string) (domain.Mailbox, error) {
	if !domain.ValidMailboxName(name) {
		return domain.Mailbox{}, domain.ErrInvalidAddress
	}
	return createMailboxTx(ctx, a.tx, a.recipient.AccountID, nil, name)
}

func (a *InboundLegacyAdmission) Filters(ctx context.Context) ([]domain.Filter, error) {
	return queryFiltersTx(ctx, a.tx, a.recipient.AccountID, true)
}

func (a *InboundLegacyAdmission) Insert(ctx context.Context, message *domain.Message) error {
	if message == nil || message.AccountID != a.recipient.AccountID {
		return domain.ErrNotFound
	}
	return insertMessageTx(ctx, a.tx, a.recipient.Tenant, message)
}

// InsertEntrante es Insert para el correo legítimo: mira el hilo antes de decidir
// el buzón (InsertMessageEntrante), en la misma transacción de la admisión. La
// respuesta a un hilo silenciado va al Archivo (silenciado=true: no debe sonar) y la
// de uno pospuesto lo devuelve a la Entrada.
func (a *InboundLegacyAdmission) InsertEntrante(ctx context.Context, message *domain.Message) (silenciado bool, err error) {
	if message == nil || message.AccountID != a.recipient.AccountID {
		return false, domain.ErrNotFound
	}
	return insertarEntranteTx(ctx, a.tx, a.recipient.Tenant, message)
}

func (a *InboundLegacyAdmission) ReservarBlobCompartido(ctx context.Context, hash, key string, size int64) (bool, bool, error) {
	return reserveSharedBlobTx(ctx, a.tx, hash, key, size)
}

func (a *InboundLegacyAdmission) MarcarBlobListo(ctx context.Context, hash string) error {
	return markSharedBlobReadyTx(ctx, a.tx, hash)
}

func (a *InboundLegacyAdmission) LiberarBlobCompartido(ctx context.Context, hash string) error {
	return releaseSharedBlobTx(ctx, a.tx, hash)
}

type PrivateInboundPlan struct {
	Config     pg.PrivateIngressConfig
	Key        ingress.KeyPlan
	TaskID     string
	MailboxID  uuid.UUID
	ReceivedAt time.Time
}

func privateInboundConfig(scope storage.Scope, epoch uuid.UUID) pg.PrivateIngressConfig {
	return pg.PrivateIngressConfig{Scope: scope, Epoch: epoch, Sealed: func(ctx context.Context, tx pgx.Tx, id string) error {
		event, err := events.NewEvent("private_ingress", "private_ingress.sealed", scope.Tenant, map[string]string{"task_id": id})
		if err != nil {
			return err
		}
		return events.Publish(ctx, tx, event)
	}}
}

// AdmitInbound serializes the recipient's legacy/private decision with the
// actual legacy write. Private input gets a durable task ID and retained public
// age key before any encryption or object I/O. A missing private enrollment is
// a temporary SMTP failure, never permission to fall back to plaintext.
func (s *Store) AdmitInbound(ctx context.Context, recipient ResolvedAddress, role domain.SpecialUse, legacy func(*InboundLegacyAdmission) error) (*PrivateInboundPlan, error) {
	return s.admit(ctx, recipient, legacy, func(ctx context.Context, tx pgx.Tx, scope storage.Scope, epoch uuid.UUID) (*PrivateInboundPlan, error) {
		return planPrivateInboundTx(ctx, tx, scope, epoch, recipient, []domain.SpecialUse{role}, nil)
	})
}

// LegacyImport es lo que la importación en claro hace dentro de la admisión: la
// carpeta (elegirla o crearla), el blob compartido y el sobre, en la transacción
// que tiene la cuenta bloqueada. Lo satisface *InboundLegacyAdmission; es interfaz
// para que el handler se pruebe sin PostgreSQL.
type LegacyImport interface {
	Mailboxes(ctx context.Context) ([]domain.Mailbox, error)
	CreateMailbox(ctx context.Context, name string) (domain.Mailbox, error)
	Insert(ctx context.Context, message *domain.Message) error
	ReservarBlobCompartido(ctx context.Context, hash, key string, size int64) (existe, listo bool, err error)
	MarcarBlobListo(ctx context.Context, hash string) error
	LiberarBlobCompartido(ctx context.Context, hash string) error
}

// AdmitImport es AdmitInbound para «Trae tus datos» (POST /api/v1/messages/import):
// la MISMA decisión legacy/privada, en la misma transacción y con el mismo cerrojo,
// para que una importación no pueda colarse en claro en una cuenta que se está
// congelando (con la subida y el Email/import de antes, el .eml quedaba en S3 entre
// las dos peticiones, y un congelado en medio lo dejaba allí en claro).
//
// Lo que cambia es adónde se sella y un tope:
//
//   - roles es la cadena de buzones de sistema que se prueban EN ORDEN para el
//     `mailbox_id` del sobre sellado: el del papel pedido si lo tiene, y si no el
//     Archivo y luego la Entrada. Tiene que ser un buzón que la bóveda tenga seguro
//     —los de sistema se capturaron al congelar y no se pueden borrar—: un receptor
//     de antes de la importación privada guarda donde diga `mailbox_id` y, si ese
//     buzón no estuviera, la tarea fallaría una y otra vez (StoreMessage del núcleo).
//   - size acota lo que ESPERA en la cola: lo sellado y aún sin recibo de esa
//     persona, más este mensaje, no pasa de la cuota de su plan. La cuenta real de
//     la bóveda la lleva Drive (CipherUsage) y el servicio de correo no la ve; lo
//     que sí ve es lo que él mismo ha metido en la cola, y sin este tope importar un
//     buzón entero dejaría ahí gigas cifrados que ningún aparato podría guardar. El
//     SMTP no lo lleva: un correo que llega no se rechaza por lo que haya pendiente
//     de importar.
func (s *Store) AdmitImport(ctx context.Context, recipient ResolvedAddress, roles []domain.SpecialUse, size int64, legacy func(LegacyImport) error) (*PrivateInboundPlan, error) {
	if len(roles) == 0 || size < 0 || legacy == nil {
		return nil, domain.ErrNotFound
	}
	return s.admit(ctx, recipient, func(admission *InboundLegacyAdmission) error { return legacy(admission) }, func(ctx context.Context, tx pgx.Tx, scope storage.Scope, epoch uuid.UUID) (*PrivateInboundPlan, error) {
		return planPrivateInboundTx(ctx, tx, scope, epoch, recipient, roles, func(ctx context.Context, tx pgx.Tx) error {
			return pendingImportFits(ctx, tx, scope, epoch, recipient.AccountID, size)
		})
	})
}

// admit es el cuerpo común de AdmitInbound y AdmitImport: bloquea la cuenta, lee su
// modo bajo FOR SHARE y escribe en claro (legacy) o planifica la entrega cifrada
// (plan), sin soltar la transacción entre decidir y escribir.
func (s *Store) admit(ctx context.Context, recipient ResolvedAddress, legacy func(*InboundLegacyAdmission) error, plan func(context.Context, pgx.Tx, storage.Scope, uuid.UUID) (*PrivateInboundPlan, error)) (*PrivateInboundPlan, error) {
	tenant, err := tenancy.From(ctx)
	if err != nil || tenant.Slug != recipient.Tenant || recipient.AccountID == uuid.Nil || legacy == nil {
		return nil, domain.ErrNotFound
	}
	var result *PrivateInboundPlan
	err = s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		var owner, kind string
		var suprimida bool
		if err := tx.QueryRow(ctx, `SELECT subject,kind,erased_at IS NOT NULL FROM accounts WHERE tenant=$1 AND id=$2 FOR UPDATE`, tenant.Slug, recipient.AccountID).Scan(&owner, &kind, &suprimida); err != nil {
			return err
		}
		if owner != recipient.Subject {
			return domain.ErrNotFound
		}
		// Suprimida entre el RCPT y la entrega (mail 0047): sin esto, el guardián
		// volvería a crear su fila en `legacy` y el correo entraría en claro. La
		// dirección ya es desconocida; el remitente reintenta y recibe el 550.
		if suprimida {
			return domain.ErrNoSuchUser
		}
		if kind != "user" {
			return legacy(&InboundLegacyAdmission{tx: tx, recipient: recipient})
		}
		scope := storage.Scope{Tenant: tenant.Slug, Subject: owner, Product: "mail"}
		if !scope.Valid() {
			return domain.ErrNotFound
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('app.private_mail_owner',$1,true)`, owner); err != nil {
			return err
		}
		if err := pg.EnsurePrivateStorageState(ctx, tx, "mail_private_storage_states", scope.Tenant, owner, &recipient.AccountID); err != nil {
			return err
		}
		var mode string
		var epoch *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT mode,epoch FROM mail_private_storage_states WHERE tenant=$1 AND owner_sub=$2 AND account_id=$3 FOR SHARE`, scope.Tenant, owner, recipient.AccountID).Scan(&mode, &epoch); err != nil {
			return err
		}
		if mode == "legacy" {
			return legacy(&InboundLegacyAdmission{tx: tx, recipient: recipient})
		}
		if (mode != "frozen" && mode != "private") || epoch == nil || *epoch == uuid.Nil {
			return ErrPrivateStorageFrozen
		}
		result, err = plan(ctx, tx, scope, *epoch)
		return err
	})
	return result, err
}

func (s *Store) CommitPrivateInbound(ctx context.Context, plan PrivateInboundPlan, task ingress.Task, blobID string) error {
	if plan.Config.Scope.Product != "mail" || task.ID != plan.TaskID || task.Validate(plan.Config.Scope, plan.Config.Epoch.String()) != nil {
		return ingress.ErrContract
	}
	return s.privateTx(ctx, plan.Config.Scope.Subject, func(tx pgx.Tx) error {
		state, err := privateState(ctx, tx, plan.Config.Scope.Tenant, plan.Config.Scope.Subject)
		if err != nil {
			return err
		}
		if state.Epoch != plan.Config.Epoch.String() || (state.Mode != "frozen" && state.Mode != "private") {
			return ErrPrivateStorageEpoch
		}
		return pg.CommitPrivateIngressBody(ctx, tx, plan.Config, task, blobID)
	})
}

func planPrivateInboundTx(ctx context.Context, tx pgx.Tx, scope storage.Scope, epoch uuid.UUID, recipient ResolvedAddress, roles []domain.SpecialUse, check func(context.Context, pgx.Tx) error) (*PrivateInboundPlan, error) {
	cfg := privateInboundConfig(scope, epoch)
	if err := pg.BindPrivateIngressScope(ctx, tx, cfg); err != nil {
		return nil, err
	}
	var generation int64
	if err := tx.QueryRow(ctx, `SELECT key_generation FROM private_ingress_key_plans WHERE tenant=$1 AND owner_sub=$2 AND product=$3 AND epoch=$4 AND revoked_at IS NULL ORDER BY key_generation DESC LIMIT 1 FOR SHARE`, scope.Tenant, scope.Subject, scope.Product, epoch).Scan(&generation); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pg.ErrPrivateIngressMissing
		}
		return nil, err
	}
	plan, err := pg.ReadPrivateIngressKey(ctx, tx, cfg, generation)
	if err != nil {
		return nil, err
	}
	if check != nil {
		if err := check(ctx, tx); err != nil {
			return nil, err
		}
	}
	mailbox, err := firstMailboxByRoleTx(ctx, tx, recipient.AccountID, roles)
	if err != nil {
		return nil, err
	}
	taskID := uuid.NewString()
	if err := pg.PlanPrivateIngress(ctx, tx, cfg, plan, taskID, "mail.receive"); err != nil {
		return nil, err
	}
	return &PrivateInboundPlan{Config: cfg, Key: plan, TaskID: taskID, MailboxID: mailbox.ID, ReceivedAt: time.Now().UTC()}, nil
}

// firstMailboxByRoleTx devuelve el primer buzón de sistema de la cadena que exista.
// Solo el último ausente es error: los anteriores son preferencias («Enviados si
// está, y si no el Archivo»), no requisitos.
func firstMailboxByRoleTx(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, roles []domain.SpecialUse) (domain.Mailbox, error) {
	for i, role := range roles {
		mailbox, err := mailboxByRoleTx(ctx, tx, accountID, role)
		if errors.Is(err, domain.ErrNotFound) && i < len(roles)-1 {
			continue
		}
		return mailbox, err
	}
	return domain.Mailbox{}, domain.ErrNotFound
}

// pendingImportFits comprueba que lo sellado y aún sin recibo de esta persona, más
// size, cabe en la cuota de su cuenta. Corre después de BindPrivateIngressScope
// porque private_ingress_tasks va con RLS por dueño, producto y época: sin el
// alcance ligado, la suma sale 0 y el tope no protege nada.
//
// cipher_size es el tamaño CIFRADO, un poco mayor que el .eml, y size es el claro:
// la comparación es por lo bajo y nunca rechaza algo que cabría. Una cuota de 0 es
// «sin cuota» en esta tabla (accounts.quota_bytes DEFAULT 0), igual que en el resto
// del servicio.
func pendingImportFits(ctx context.Context, tx pgx.Tx, scope storage.Scope, epoch, accountID uuid.UUID, size int64) error {
	var quota int64
	if err := tx.QueryRow(ctx, `SELECT quota_bytes FROM accounts WHERE tenant=$1 AND id=$2`, scope.Tenant, accountID).Scan(&quota); err != nil {
		return err
	}
	if quota <= 0 {
		return nil
	}
	var pending int64
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(cipher_size),0) FROM private_ingress_tasks WHERE tenant=$1 AND owner_sub=$2 AND product=$3 AND epoch=$4 AND acknowledged_at IS NULL AND cipher_sha256 IS NOT NULL`, scope.Tenant, scope.Subject, scope.Product, epoch).Scan(&pending); err != nil {
		return err
	}
	if !importFits(pending, size, quota) {
		return domain.ErrQuotaExceeded
	}
	return nil
}

// importFits es la cuenta de pendingImportFits sin la base de datos, para probarla
// en unitario: lo pendiente más lo nuevo no pasa de la cuota, sin desbordar int64.
func importFits(pending, size, quota int64) bool {
	if quota <= 0 {
		return true
	}
	return pending >= 0 && size >= 0 && pending <= quota && size <= quota-pending
}

// PersistPrivateInbound sella un mensaje admitido como privado y lo deja en la cola:
// el sobre (metadatos de la tarea) y el MIME van cifrados para la bóveda con la
// clave pública retenida en el plan, y solo entonces se confirma la tarea. Lo usan
// el SMTP y la importación: el sobre es el mismo tipo en los dos para que el
// receptor del núcleo lo lea igual venga de donde venga.
func (s *Store) PersistPrivateInbound(ctx context.Context, objects objectstore.PrivateIngressObjects, plan PrivateInboundPlan, envelope model.InboundEnvelope, raw []byte) error {
	metadata, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	defer clear(metadata)
	if len(metadata) > ingress.MaxMetadataBytes {
		return ingress.ErrContract
	}
	task, blobID, err := objectstore.SealPrivateIngress(ctx, objects, plan.Key, plan.TaskID, "mail.receive", metadata, bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return err
	}
	return s.CommitPrivateInbound(ctx, plan, task, blobID)
}
