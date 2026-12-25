// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/limits"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const (
	migrationKindV2 = "org.sytue.mail.migration.v2"
	importNamespace = "mail-private-source-import-v1"
)

// Source is a consistent retained HISTORICAL snapshot. It says nothing about
// later SMTP/IMAP deliveries, queue execution or verified retirement of originals.
// The original authenticated API client implements it; the private facade cannot.
type Source interface {
	PrivateStorageCapabilities(context.Context, storage.Scope) (storage.AppMigrationState, error)
	PrivateStorageState(context.Context, storage.Scope) (storage.LegacyMigrationState, error)
	PrivateStorageSourcePage(context.Context, storage.Scope, string, storage.LegacySourceCursor) (storage.StreamSourcePage, error)
	OpenPrivateStorageSource(context.Context, storage.Scope, string, storage.StreamSourceRow) (io.ReadCloser, error)
}

// ImportedSource authenticates every original's exact bytes and links its
// operational projection. Unimplemented domain rows remain available as private
// archived originals instead of disappearing during migration.
type ImportedSource struct {
	Source     storage.StreamSourceRow `json:"source"`
	Archive    storage.Reference       `json:"archive"`
	Projection *storage.Reference      `json:"projection,omitempty"`
}
type importIntent struct {
	Version int                          `json:"v"`
	State   storage.LegacyMigrationState `json:"state"`
	Target  storage.PublicationTarget    `json:"target"`
	Items   []importItem                 `json:"items"`
}
type importItem struct {
	Source     storage.StreamSourceRow `json:"source"`
	Archive    *storage.Reference      `json:"archive,omitempty"`
	Projection *storage.Reference      `json:"projection,omitempty"`
	Staged     *offline.StagedFile     `json:"staged,omitempty"`
	Revision   string                  `json:"revision,omitempty"`
	File       *storage.Reference      `json:"file,omitempty"`
	// Verified: su archivo ya se descargó entero y dio exactamente los bytes de la
	// fuente en ESTE dispositivo. Al retomar basta con su compromiso (checkArchive):
	// volver a bajar cada original en cada intento no terminaba nunca en un buzón grande.
	Verified bool `json:"verified,omitempty"`
}

func sameSource(a, b storage.LegacyMigrationState) bool {
	return a.SameRetainedSource(b)
}

func sourceArchive(row storage.StreamSourceRow) (string, string) {
	if row.Kind == "mime_message" {
		return "mime", row.ID
	}
	return "source", digest([]byte(row.Kind + "\x00" + row.ID))
}

func sourceKind(kind string) bool {
	switch kind {
	case "account", "alias", "mailbox", "message", "thread", "outbound", "label", "filter", "vacation", "vacation_log", "acl", "request", "smime_identity", "mime_message", "mime_outbound":
		return true
	default:
		return false
	}
}
func privateBody(row storage.StreamSourceRow) bool { return strings.HasPrefix(row.Kind, "mime_") }
func checkSourcePlan(state storage.LegacyMigrationState, items []importItem) error {
	var rows, bodies int64
	last := storage.LegacySourceCursor{}
	for _, item := range items {
		row := item.Source
		if !sourceKind(row.Kind) || row.Validate() != nil || last.Kind != "" && (row.Kind < last.Kind || row.Kind == last.Kind && row.ID <= last.ID) {
			return ErrRecord
		}
		if privateBody(row) {
			bodies++
		} else {
			rows++
		}
		last = storage.LegacySourceCursor{Kind: row.Kind, ID: row.ID}
	}
	if rows != state.Rows || bodies != state.Blobs || rows == 0 {
		return ErrNotReady
	}
	available := map[storage.LegacySourceCursor]bool{}
	for _, item := range items {
		available[storage.LegacySourceCursor{Kind: item.Source.Kind, ID: item.Source.ID}] = true
	}
	for _, item := range items {
		kind := item.Source.Kind
		switch kind {
		case "message", "outbound":
			kind = "mime_" + kind
		case "mime_message", "mime_outbound":
			kind = strings.TrimPrefix(kind, "mime_")
		default:
			continue
		}
		if !available[storage.LegacySourceCursor{Kind: kind, ID: item.Source.ID}] {
			return ErrNotReady
		}
	}
	return nil
}

// archiveVersion es la versión aceptada del archivo de row en ref, con la cabecera de
// esa fila. No mira sus bytes: eso es verifyArchive.
func (r *Repository) archiveVersion(s storage.AtomicCatalogSnapshot, row storage.StreamSourceRow, ref storage.Reference) (storage.ObjectVersion, error) {
	entry, ok := s.Entries[ref]
	if !ok {
		return storage.ObjectVersion{}, ErrNotReady
	}
	version, found, err := storage.AcceptedAtomicObject(s, r.cfg.Scope, entry.Record.ObjectID, "", &ref)
	if err != nil || !found {
		return storage.ObjectVersion{}, ErrRecord
	}
	typ, id := sourceArchive(row)
	h, err := decodeHeader(version)
	if err != nil || h.Type != typ || h.ID != id {
		return storage.ObjectVersion{}, ErrRecord
	}
	return version, nil
}

// checkArchive es verifyArchive sin bajar los originales MIME: de esos comprueba el
// compromiso autenticado de su manifiesto (tamaño y SHA-256 del contenido en claro),
// el mismo que publishImportArchive mira antes de indexar. Sus bloques se autentican
// cada vez que se leen. Las filas pequeñas se leen y comparan enteras, como siempre.
//
// Lo usa todo lo que se repite: retomar una importación, validar el recibo y abrir el
// buzón. Antes, cada apertura bajaba TODOS los originales del buzón antes de abrir la
// puerta, y en un buzón grande no llegaba a abrirse.
func (r *Repository) checkArchive(ctx context.Context, s storage.AtomicCatalogSnapshot, row storage.StreamSourceRow, ref storage.Reference) ([]byte, error) {
	if !privateBody(row) {
		return r.verifyArchive(ctx, s, row, ref)
	}
	version, err := r.archiveVersion(s, row, ref)
	if err != nil {
		return nil, err
	}
	return nil, r.verifyArchiveCommitment(ctx, version, row)
}

func (r *Repository) verifyArchiveCommitment(ctx context.Context, version storage.ObjectVersion, row storage.StreamSourceRow) error {
	pointer := version.Commit.Content
	if version.Commit.State != "live" || pointer == nil || pointer.Kind != "file" {
		return ErrRecord
	}
	info, sum, err := r.cfg.Files.Commitment(ctx, pointer.Reference, version.ObjectID, pointer.RevisionID)
	if err != nil {
		return err
	}
	if info.Validate(r.cfg.Scope) != nil || info.ObjectID != version.ObjectID || info.RevisionID != pointer.RevisionID || info.SizeBytes != row.Size || sum != row.SHA256 {
		return ErrRecord
	}
	return nil
}

func (r *Repository) verifyArchive(ctx context.Context, s storage.AtomicCatalogSnapshot, row storage.StreamSourceRow, ref storage.Reference) ([]byte, error) {
	version, err := r.archiveVersion(s, row, ref)
	if err != nil {
		return nil, err
	}
	return r.verifyArchiveVersion(ctx, version, row)
}

// verifyArchiveVersion es verifyArchive con la versión ya resuelta (archiveVersion). No
// mira el catálogo, así que se puede llamar sin el repositorio cogido: la lista de lo
// retenido resuelve las versiones dentro y lee fuera (retenidosPendientes).
func (r *Repository) verifyArchiveVersion(ctx context.Context, version storage.ObjectVersion, row storage.StreamSourceRow) ([]byte, error) {
	if privateBody(row) {
		return nil, r.verifyArchiveStream(ctx, version, row)
	}
	if pointer := version.Commit.Content; pointer != nil && pointer.Kind == "file" && version.Commit.State == "live" {
		return r.bajarArchivoDeFila(ctx, version, row)
	}
	raw, err := r.readDocument(ctx, version)
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) != row.Size || digest(raw) != row.SHA256 {
		clear(raw)
		return nil, ErrRecord
	}
	return raw, nil
}

// bajarArchivoDeFila baja el archivo de una fila de la fuente que no es un MIME con
// un solo viaje al almacén. readDocument pide antes su Info para saber cuánto ocupa y
// comprobar que no cambia al bajarlo; aquí lo dice el recibo, que es autenticado: el
// tamaño y el SHA-256 de la fila. Se baja hasta ese tamaño, y lo bajado tiene que ser
// exactamente eso. La lista de lo retenido lee así los metadatos de cada envío del
// historial (en la web, una cuenta con miles), y también la importación y la
// validación del recibo.
func (r *Repository) bajarArchivoDeFila(ctx context.Context, version storage.ObjectVersion, row storage.StreamSourceRow) ([]byte, error) {
	if _, err := decodeHeader(version); err != nil {
		return nil, err
	}
	if row.Size > r.messageLimit() {
		return nil, api.ErrMailTooLarge
	}
	pointer := version.Commit.Content
	var out bytes.Buffer
	actual, err := r.cfg.Files.Download(ctx, pointer.Reference, version.ObjectID, pointer.RevisionID, filaAcotada{buffer: &out, limit: row.Size})
	if err != nil {
		clear(out.Bytes())
		return nil, err
	}
	if actual.Validate(r.cfg.Scope) != nil || actual.ObjectID != version.ObjectID || actual.RevisionID != pointer.RevisionID || actual.SizeBytes != row.Size || int64(out.Len()) != row.Size || digest(out.Bytes()) != row.SHA256 {
		clear(out.Bytes())
		return nil, ErrRecord
	}
	return out.Bytes(), nil
}

// filaAcotada guarda lo bajado hasta el tamaño de la fila: un byte más no es la fila
// (ErrRecord, como cualquier otro desacuerdo con el recibo).
type filaAcotada struct {
	buffer *bytes.Buffer
	limit  int64
}

func (w filaAcotada) Write(data []byte) (int, error) {
	if int64(w.buffer.Len()) > w.limit-int64(len(data)) {
		return 0, ErrRecord
	}
	return w.buffer.Write(data)
}

type sourceHashWriter struct {
	hash    io.Writer
	size, n int64
}

func (w *sourceHashWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.size-w.n {
		return 0, ErrRecord
	}
	n, err := w.hash.Write(p)
	w.n += int64(n)
	return n, err
}

func (r *Repository) verifyArchiveStream(ctx context.Context, version storage.ObjectVersion, row storage.StreamSourceRow) error {
	pointer := version.Commit.Content
	if version.Commit.State != "live" || pointer == nil || pointer.Kind != "file" {
		return ErrRecord
	}
	info, err := r.cfg.Files.Info(ctx, pointer.Reference, version.ObjectID, pointer.RevisionID)
	if err != nil {
		return err
	}
	if info.Validate(r.cfg.Scope) != nil || info.ObjectID != version.ObjectID || info.RevisionID != pointer.RevisionID || info.SizeBytes != row.Size {
		return ErrRecord
	}
	hash := sha256.New()
	writer := &sourceHashWriter{hash: hash, size: row.Size}
	actual, err := r.cfg.Files.Download(ctx, pointer.Reference, version.ObjectID, pointer.RevisionID, writer)
	if err != nil {
		return err
	}
	before, _ := json.Marshal(info)
	after, _ := json.Marshal(actual)
	if writer.n != row.Size || hex.EncodeToString(hash.Sum(nil)) != row.SHA256 || !bytes.Equal(before, after) {
		return ErrRecord
	}
	return nil
}

func importMIME(items []ImportedSource) map[string]storage.Reference {
	out := map[string]storage.Reference{}
	for _, item := range items {
		if item.Source.Kind == "mime_message" {
			out[item.Source.ID] = item.Archive
		}
	}
	return out
}

type projection struct {
	typ, id string
	payload []byte
}

func projectSource(row storage.StreamSourceRow, raw []byte, mimes map[string]storage.Reference) (projection, error) {
	var out projection
	switch row.Kind {
	case "mailbox", "label":
		var value struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &value) != nil || value.ID != row.ID {
			return out, ErrRecord
		}
		return projection{typ: row.Kind, id: row.ID, payload: bytes.Clone(raw)}, nil
	case "account":
		var value struct {
			ID        string `json:"id"`
			Signature string `json:"signature"`
		}
		if json.Unmarshal(raw, &value) != nil || value.ID != row.ID {
			return out, ErrRecord
		}
		payload, _ := json.Marshal(value.Signature)
		return projection{typ: "signature", id: "signature", payload: payload}, nil
	case "message":
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil {
			return out, ErrRecord
		}
		var id string
		if json.Unmarshal(fields["id"], &id) != nil || id != row.ID {
			return out, ErrRecord
		}
		// Retain soft-deleted originals without resurfacing them in the live inbox.
		if deleted, ok := fields["deleted_at"]; ok && !bytes.Equal(deleted, []byte("null")) {
			return out, nil
		}
		mime, ok := mimes[row.ID]
		if !ok {
			return out, ErrNotReady
		}
		for _, rename := range [][2]string{{"rfc822_msg_id", "message_id"}, {"from_addr", "from"}, {"to_addrs", "to"}, {"cc_addrs", "cc"}, {"bcc_addrs", "bcc"}, {"snippet", "preview"}, {"size_bytes", "size"}, {"flags", "keywords"}, {"has_attach", "has_attachment"}, {"sent_at", "date"}} {
			if value, ok := fields[rename[0]]; ok {
				fields[rename[1]] = value
				delete(fields, rename[0])
			}
		}
		// SQL stores a missing thread as null; the existing client uses an empty ID.
		if bytes.Equal(fields["thread_id"], []byte("null")) {
			fields["thread_id"] = json.RawMessage(`""`)
		}
		envelope, err := json.Marshal(fields)
		if err != nil {
			return out, err
		}
		defer clear(envelope)
		payload, err := json.Marshal(MessageDocument{Kind: messageKind, Envelope: envelope, MIME: mime})
		return projection{typ: "message", id: row.ID, payload: payload}, err
	default:
		if !privateBody(row) && !json.Valid(raw) {
			return out, ErrRecord
		}
		return out, nil
	}
}

// ImportRetainedSource is explicit and resumable. It freezes no account and
// removes no original. The complete descriptor plan is encrypted locally BEFORE
// publishing anything; retry never re-enumerates SQL pages after effects exist.
// Source files precede projections; all bytes/projections are checked before the
// sole completion receipt is published. Target changes or any mismatch fail shut.
func (r *Repository) ImportRetainedSource(parent context.Context, source Source) error {
	if source == nil {
		return ErrRecord
	}
	err := r.run(parent, false, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		r.ready = false
		if err := r.checkSourceState(ctx, source); err != nil {
			return err
		}
		if _, err := r.cfg.Crypto.PrepareStorage(ctx, r.cfg.Scope); err != nil {
			return err
		}
		if err := r.cfg.Files.Prepare(ctx); err != nil {
			return err
		}
		owner := r.cfg.Scope.Tenant + "\x00" + r.cfg.Scope.Subject + "\x00mail"
		key := r.cfg.MigrationState.Epoch
		return r.cfg.Journal.Exclusive(ctx, owner, importNamespace, key, func() error {
			// El catálogo se lee CON EL CERROJO YA COGIDO. Antes se leía fuera: un
			// segundo importador del mismo dispositivo (otra pestaña, otra app de la
			// suite) esperaba aquí con la foto de antes de que el primero publicara, y
			// al entrar volvía a publicar lo mismo con otra revisión. Eso son dos
			// cabezas, y la importación no terminaba nunca (ver duplicados.go).
			s, err := r.cargar(ctx)
			if err != nil {
				return err
			}
			return r.importSnapshot(ctx, source, s, owner, key)
		})
	})
	if err != nil {
		return err
	}
	return r.Initialize(parent)
}

func (r *Repository) checkSourceState(ctx context.Context, source Source) error {
	current, err := source.PrivateStorageCapabilities(ctx, r.cfg.Scope)
	if err != nil {
		return err
	}
	maximum, err := limits.MessageBytes(current.MaxBodyBytes)
	if err != nil || current.Validate(r.cfg.Scope) != nil || current.Shared || !current.PrivateIngressReady || maximum != r.messageLimit() || !sameSource(current.LegacyMigrationState, r.cfg.MigrationState) {
		return ErrNotReady
	}
	return nil
}

func (r *Repository) importSnapshot(ctx context.Context, source Source, s storage.AtomicCatalogSnapshot, owner, key string) error {
	if len(heads(s, objectID("migration", key))) > 0 {
		// Limpieza, no condición: si falla, el buzón abre igual y se reintenta la próxima.
		_ = r.forgetImportIntent(owner, key)
		return nil
	}
	// Lo que dos importadores publicaron dos veces se une antes de decidir nada: con
	// una sola cabeza de más, ni se retomaba sin diario ni cuadraba el recibo.
	s, err := r.unirDuplicados(ctx, s)
	if err != nil {
		return fallo.En("duplicados", err)
	}
	// Cada «no» con su paso (paquete fallo): «importar.conflicto» a secas no decía si
	// era el catálogo con datos sin su diario, una cabeza inesperada o un recibo doble.
	work, err := r.loadImportIntent(ctx, source, s, owner, key)
	if err != nil {
		return fallo.En("intencion", err)
	}
	if err := r.cfg.Crypto.CheckStoragePublicationTarget(work.Target); err != nil {
		return fallo.En("destino", err)
	}
	s, err = r.importArchives(ctx, source, s, owner, key, &work)
	if err != nil {
		return fallo.En("archivos", err)
	}
	receipt, s, err := r.importProjections(ctx, s, owner, key, &work)
	if err != nil {
		return fallo.En("proyecciones", err)
	}
	if err := r.validateSourceReceipt(ctx, s, receipt); err != nil {
		return fallo.En("recibo", err)
	}
	if err := currentImportHeads(s, receipt.Records); err != nil {
		return fallo.En("cabezas", err)
	}
	if err := r.checkSourceState(ctx, source); err != nil {
		return fallo.En("estado_origen", err)
	}
	payload, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	defer clear(payload)
	if err := r.writeDocument(ctx, s, "migration", key, payload, "live"); err != nil {
		return err
	}
	if err := r.checkSourceState(ctx, source); err != nil {
		return err
	}
	return r.cfg.Journal.Delete(owner, importNamespace, key)
}

// forgetImportIntent: la importación ya la terminó otro importador (otro navegador,
// la app nativa u otro dispositivo), así que lo que este diario tuviera a medias ya
// no sirve. Sin esto se quedaba para siempre como trabajo pendiente, con sus
// originales preparados ocupando el dispositivo.
func (r *Repository) forgetImportIntent(owner, key string) error {
	var work importIntent
	found, err := r.cfg.Journal.Read(owner, importNamespace, key, &work)
	if err != nil || !found {
		return err
	}
	for _, item := range work.Items {
		if item.Staged != nil {
			if err := r.cfg.Journal.DeleteStagedFile(owner, importStageNamespace, *item.Staged); err != nil {
				return err
			}
		}
	}
	return r.cfg.Journal.Delete(owner, importNamespace, key)
}

func (r *Repository) loadImportIntent(ctx context.Context, source Source, s storage.AtomicCatalogSnapshot, owner, key string) (importIntent, error) {
	var work importIntent
	found, err := r.cfg.Journal.Read(owner, importNamespace, key, &work)
	if err != nil {
		return work, err
	}
	if !found {
		if len(s.Entries) != 0 {
			// El catálogo ya tiene datos y este diario no sabe de ninguna importación:
			// una importación a medias cuyo diario se perdió (otro navegador o
			// dispositivo, un cierre de sesión, los datos del sitio borrados). Se retoma
			// solo si lo que hay es EXACTAMENTE lo que ella misma habría escrito.
			work, err = r.adoptImport(ctx, source, s, key)
			if err != nil {
				return work, err
			}
		} else {
			work = importIntent{Version: 1, State: r.cfg.MigrationState, Target: s.Binding.Target, Items: []importItem{}}
			work.Items, err = r.enumerateSource(ctx, source, key)
			if err != nil {
				return work, err
			}
		}
		if err := r.cfg.Journal.Write(owner, importNamespace, key, work); err != nil {
			return work, err
		}
	}
	if work.Version != 1 || !sameSource(work.State, r.cfg.MigrationState) || checkSourcePlan(work.State, work.Items) != nil || work.Target != s.Binding.Target {
		return work, fallo.En("diario_distinto", ErrRecord)
	}
	return work, nil
}

// adoptImport retoma, sin su diario, una importación cortada de esta misma época.
//
// La intención de importar vive en el diario del dispositivo, pero lo importado va al
// catálogo compartido: si el diario se perdía a medias, la cuenta se quedaba en
// `importar.conflicto` para siempre, desde cualquier dispositivo (Mail no abría sus
// datos cifrados, v4.0.5). Aquí se rehace el plan con la fuente congelada y se
// adopta lo ya publicado, con la misma regla de no mezclar nunca con datos ajenos:
// cada cabeza del catálogo tiene que ser el archivo de una fila de la fuente o la
// proyección idéntica de una; si sobra una sola, es conflicto. No hay recibo (lo
// garantiza importSnapshot), así que nada de esto llegó a usarse como buzón.
//
// De un archivo solo se mira aquí que su cabecera sea la de su fila: los bytes de
// TODO lo adoptado los verifica después importArchives, como al retomar con diario,
// y un MIME no se descarga dos veces.
func (r *Repository) adoptImport(ctx context.Context, source Source, s storage.AtomicCatalogSnapshot, key string) (importIntent, error) {
	work := importIntent{Version: 1, State: r.cfg.MigrationState, Target: s.Binding.Target}
	items, err := r.enumerateSource(ctx, source, key)
	if err != nil {
		return work, err
	}
	explained := map[storage.Reference]bool{}
	for i := range items {
		item := &items[i]
		typ, id := sourceArchive(item.Source)
		versions := heads(s, objectID(typ, id))
		if len(versions) == 0 {
			continue
		}
		if len(versions) != 1 {
			return work, fallo.En("archivo_doble", ErrConflict)
		}
		if _, err := r.archiveVersion(s, item.Source, versions[0].Reference); err != nil {
			return work, fallo.En("archivo_ajeno", ErrConflict)
		}
		ref := versions[0].Reference
		item.Archive = &ref
		explained[ref] = true
	}
	adopted := []ImportedSource{}
	for _, item := range items {
		if item.Archive != nil {
			adopted = append(adopted, ImportedSource{Source: item.Source, Archive: *item.Archive})
		}
	}
	mimes := importMIME(adopted)
	for i := range items {
		item := &items[i]
		// Un original MIME no tiene proyección propia; su mensaje sí, y la tiene su fila.
		if item.Archive == nil || privateBody(item.Source) {
			continue
		}
		raw, err := r.verifyArchive(ctx, s, item.Source, *item.Archive)
		if err != nil {
			return work, fallo.En("archivo_ajeno", ErrConflict)
		}
		projected, err := projectSource(item.Source, raw, mimes)
		clear(raw)
		if errors.Is(err, ErrNotReady) {
			// Su MIME aún no estaba publicado, así que tampoco su proyección: los
			// archivos van todos antes que cualquier proyección.
			continue
		}
		if err != nil {
			return work, err
		}
		if projected.typ == "" {
			continue
		}
		versions := heads(s, objectID(projected.typ, projected.id))
		if len(versions) == 0 {
			clear(projected.payload)
			continue
		}
		err = r.checkImportContent(ctx, s, projected.typ, projected.id, projected.payload)
		clear(projected.payload)
		if err != nil {
			return work, fallo.En("proyeccion_ajena", ErrConflict)
		}
		ref := versions[0].Reference
		item.Projection = &ref
		explained[ref] = true
	}
	for _, head := range s.Heads {
		if !explained[head.Reference] {
			return work, fallo.En("catalogo_con_datos", ErrConflict)
		}
	}
	work.Items = items
	return work, nil
}

func (r *Repository) enumerateSource(ctx context.Context, source Source, epoch string) ([]importItem, error) {
	items := []importItem{}
	after := storage.LegacySourceCursor{}
	for {
		page, err := source.PrivateStorageSourcePage(ctx, r.cfg.Scope, epoch, after)
		if err != nil {
			return nil, err
		}
		if page.Validate(r.cfg.Scope, epoch, after) != nil {
			return nil, ErrRecord
		}
		for _, row := range page.Rows {
			items = append(items, importItem{Source: row})
		}
		if int64(len(items)) > r.cfg.MigrationState.Rows+r.cfg.MigrationState.Blobs {
			return nil, ErrRecord
		}
		if page.Next == nil {
			break
		}
		after = *page.Next
	}
	if err := checkSourcePlan(r.cfg.MigrationState, items); err != nil {
		return nil, err
	}
	return items, nil
}

const importStageNamespace = "mail-private-source-stage-v1"

// verifiedBatch: cada cuántas verificaciones al retomar se apunta el diario. Cada
// escritura guarda el plan entero, así que una por archivo sería cuadrática en un
// buzón grande; cortarse a medias solo cuesta repetir las de la última tanda.
const verifiedBatch = 64

func (r *Repository) importArchives(ctx context.Context, source Source, s storage.AtomicCatalogSnapshot, owner, key string, work *importIntent) (storage.AtomicCatalogSnapshot, error) {
	unsaved := 0
	// Las cabezas por objeto, de una vez: preguntar por cada fila recorriéndolas todas
	// era cuadrático con el buzón. Solo cambian cuando esta importación publica.
	cabezas := indexarCabezas(s)
	for i := range work.Items {
		item := &work.Items[i]
		changed, err := r.reuseImportArchive(ctx, s, cabezas, owner, item)
		if err != nil {
			return s, err
		}
		if changed {
			unsaved++
			if unsaved == verifiedBatch {
				if err := r.cfg.Journal.Write(owner, importNamespace, key, work); err != nil {
					return s, err
				}
				unsaved = 0
			}
			continue
		}
		if item.Archive != nil {
			continue
		}
		if s, err = r.importArchive(ctx, source, s, owner, key, work, item); err != nil {
			return s, err
		}
		cabezas = indexarCabezas(s)
		unsaved = 0 // finishImportArchive ya escribió el plan entero
	}
	if unsaved > 0 {
		return s, r.cfg.Journal.Write(owner, importNamespace, key, work)
	}
	return s, nil
}

// reuseImportArchive: lo ya publicado no se sube otra vez. Uno de este diario se
// comprueba entero solo si en este dispositivo no se verificó nunca (adoptado sin
// diario, o de un diario de antes de `Verified`); si no, basta su compromiso. Uno sin
// archivo en este diario puede haberlo publicado otro importador. Dice si cambió el
// plan, que se apunta por tandas.
func (r *Repository) reuseImportArchive(ctx context.Context, s storage.AtomicCatalogSnapshot, cabezas map[string][]storage.ObjectVersion, owner string, item *importItem) (bool, error) {
	if item.Archive == nil {
		adopted, err := r.adoptPublishedArchive(ctx, s, cabezas, owner, item)
		if err != nil {
			return false, fallo.En("archivo_publicado", err)
		}
		return adopted, nil
	}
	check := r.verifyArchive
	if item.Verified {
		check = r.checkArchive
	}
	// El de este diario ya no es la cabeza: otro importador publicó el suyo y las dos
	// se unieron (unirDuplicados), o lo publicó después. El recibo solo admite
	// cabezas, así que se adopta la que hay si es exactamente esta fila.
	typ, id := sourceArchive(item.Source)
	versions := cabezas[objectID(typ, id)]
	if len(versions) > 1 {
		return false, fallo.En("archivo_doble", ErrConflict)
	}
	if len(versions) == 1 && versions[0].Reference != *item.Archive {
		ref := versions[0].Reference
		raw, err := check(ctx, s, item.Source, ref)
		clear(raw)
		if errors.Is(err, ErrRecord) {
			return false, fallo.En("archivo_unido", fallo.En("ajeno", ErrConflict))
		}
		if err != nil {
			return false, err
		}
		item.Archive = &ref
		item.Verified = true
		return true, nil
	}
	raw, err := check(ctx, s, item.Source, *item.Archive)
	clear(raw)
	if err != nil || item.Verified {
		return false, err
	}
	item.Verified = true
	return true, nil
}

// adoptPublishedArchive: el archivo de esta fila ya lo publicó OTRO importador de la
// misma época, con su propio diario y su propia revisión: otro navegador, la app
// nativa u otro dispositivo, que siguieron la importación mientras este diario se
// quedaba atrás. Antes, este dispositivo lo subía otra vez y chocaba con esa cabeza
// en `archivos.cabeza_archivo.conflicto`, en cada apertura y para siempre (v4.0.9).
//
// Se adopta si es exactamente esta fila: su cabecera y, bajado entero, sus bytes
// (tamaño y SHA-256 de la fuente). Lo que este diario hubiera preparado para ella se
// descarta. Si ya lo había subido, esa subida queda sin indexar: nadie la usa.
func (r *Repository) adoptPublishedArchive(ctx context.Context, s storage.AtomicCatalogSnapshot, cabezas map[string][]storage.ObjectVersion, owner string, item *importItem) (bool, error) {
	typ, id := sourceArchive(item.Source)
	versions := cabezas[objectID(typ, id)]
	if len(versions) == 0 {
		return false, nil
	}
	if len(versions) != 1 {
		return false, fallo.En("cabezas_varias", ErrConflict)
	}
	if item.Revision != "" && versions[0].RevisionID == item.Revision+"_index" {
		// La de este diario, con el acuse perdido: la retoma publishImportArchive.
		return false, nil
	}
	ref := versions[0].Reference
	raw, err := r.verifyArchive(ctx, s, item.Source, ref)
	clear(raw)
	if errors.Is(err, ErrRecord) {
		return false, fallo.En("ajeno", ErrConflict)
	}
	if err != nil {
		return false, err
	}
	if item.Staged != nil {
		if err := r.cfg.Journal.DeleteStagedFile(owner, importStageNamespace, *item.Staged); err != nil {
			return false, err
		}
	}
	*item = importItem{Source: item.Source, Archive: &ref, Verified: true}
	return true, nil
}

func (r *Repository) importArchive(ctx context.Context, source Source, s storage.AtomicCatalogSnapshot, owner, key string, work *importIntent, item *importItem) (storage.AtomicCatalogSnapshot, error) {
	if err := r.stageImportSource(ctx, source, owner, key, work, item); err != nil {
		return s, err
	}
	if err := r.publishImportArchive(ctx, s, owner, key, work, item); err != nil {
		return s, err
	}
	s, err := r.cargar(ctx)
	if err != nil {
		return s, err
	}
	if s.Binding.Target != work.Target {
		return s, ErrRecord
	}
	// La única descarga entera de cada original: justo después de subirlo.
	raw, err := r.verifyArchive(ctx, s, item.Source, *item.Archive)
	clear(raw)
	if err != nil {
		return s, err
	}
	item.Verified = true
	return s, r.finishImportArchive(ctx, owner, key, work, item)
}

func (r *Repository) stageImportSource(ctx context.Context, source Source, owner, key string, work *importIntent, item *importItem) error {
	if item.Staged == nil {
		body, err := source.OpenPrivateStorageSource(ctx, r.cfg.Scope, key, item.Source)
		if err != nil {
			return err
		}
		staged, captureErr := r.cfg.Journal.StageFile(ctx, owner, importStageNamespace, body, item.Source.Size)
		closeErr := body.Close()
		if err := errors.Join(captureErr, closeErr); err != nil {
			if captureErr == nil {
				_ = r.cfg.Journal.DeleteStagedFile(owner, importStageNamespace, staged)
			}
			return err
		}
		if staged.SizeBytes != item.Source.Size || staged.SHA256 != item.Source.SHA256 {
			_ = r.cfg.Journal.DeleteStagedFile(owner, importStageNamespace, staged)
			return ErrRecord
		}
		item.Staged = &staged
		item.Revision = uuid.NewString()
		if err := r.cfg.Journal.Write(owner, importNamespace, key, work); err != nil {
			_ = r.cfg.Journal.DeleteStagedFile(owner, importStageNamespace, staged)
			return err
		}
	}
	if !storage.Identifier(item.Revision) || item.Staged.SizeBytes != item.Source.Size || item.Staged.SHA256 != item.Source.SHA256 {
		return ErrRecord
	}
	return nil
}

func importArchiveJob(epoch string, item *importItem) string {
	return "mail_source_" + digest([]byte(epoch+"\x00"+item.Source.Kind+"\x00"+item.Source.ID)) + "_" + item.Revision
}

func (r *Repository) publishImportArchive(ctx context.Context, s storage.AtomicCatalogSnapshot, owner, key string, work *importIntent, item *importItem) error {
	typ, id := sourceArchive(item.Source)
	object := objectID(typ, id)
	job := importArchiveJob(key, item)
	if item.File == nil {
		reader, err := r.cfg.Journal.OpenStagedFile(ctx, owner, importStageNamespace, *item.Staged)
		if err != nil {
			return err
		}
		ref, uploadErr := r.cfg.Files.Upload(ctx, job, work.Target, storage.FileRequest{ObjectID: object, RevisionID: item.Revision, SizeBytes: item.Source.Size, Metadata: []byte(`{"kind":"org.sytue.mail.source.v1"}`)}, reader)
		_ = reader.Close()
		if uploadErr != nil {
			return uploadErr
		}
		if !ref.Valid() || ref.RoomID != work.Target.RoomID {
			return ErrRecord
		}
		item.File = &ref
		if err := r.cfg.Journal.Write(owner, importNamespace, key, work); err != nil {
			return err
		}
	}
	info, sum, err := r.cfg.Files.Commitment(ctx, *item.File, object, item.Revision)
	if err != nil {
		return err
	}
	if info.Validate(r.cfg.Scope) != nil || info.ObjectID != object || info.RevisionID != item.Revision || info.SizeBytes != item.Source.Size || sum != item.Source.SHA256 {
		return ErrRecord
	}
	metadata, _ := json.Marshal(header{Kind: kind, Type: typ, ID: id})
	commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: "live", Metadata: metadata, Content: &storage.ContentPointer{Kind: "file", RevisionID: item.Revision, Reference: *item.File}}
	if err := expectedImportHead(s, object, item.Revision+"_index", commit); err != nil {
		return fallo.En("cabeza_archivo", err)
	}
	index, err := r.cfg.Crypto.PutStorageObjectAt(ctx, work.Target, job+"_index", object, item.Revision+"_index", commit)
	if err != nil {
		return err
	}
	expected, _ := json.Marshal(commit)
	actual, _ := json.Marshal(index.Commit)
	if index.ObjectID != object || index.RevisionID != item.Revision+"_index" || !index.Reference.Valid() || index.Reference.RoomID != work.Target.RoomID || !bytes.Equal(expected, actual) {
		return ErrRecord
	}
	item.Archive = &index.Reference
	return r.cfg.Journal.Write(owner, importNamespace, key, work)
}

func expectedImportHead(s storage.AtomicCatalogSnapshot, object, revision string, commit storage.ObjectCommit) error {
	versions := heads(s, object)
	if len(versions) == 0 {
		return nil
	}
	// Cada «no» con su nombre: `cabeza_archivo.conflicto` a secas no decía si eran dos
	// importadores a la vez, otra revisión o la misma con otro contenido.
	if len(versions) != 1 {
		return fallo.En("cabezas_varias", ErrConflict)
	}
	if versions[0].RevisionID != revision {
		return fallo.En("otra_revision", ErrConflict)
	}
	expected, _ := json.Marshal(commit)
	actual, _ := json.Marshal(versions[0].Commit)
	if !bytes.Equal(expected, actual) {
		return fallo.En("otro_contenido", ErrConflict)
	}
	return nil
}

func (r *Repository) finishImportArchive(ctx context.Context, owner, key string, work *importIntent, item *importItem) error {
	if err := r.cfg.Files.Acknowledge(ctx, importArchiveJob(key, item), *item.Archive); err != nil && !errors.Is(err, storage.ErrUploadMissing) {
		return err
	}
	if item.Staged != nil {
		if err := r.cfg.Journal.DeleteStagedFile(owner, importStageNamespace, *item.Staged); err != nil {
			return err
		}
		item.Staged = nil
	}
	return r.cfg.Journal.Write(owner, importNamespace, key, work)
}

func (r *Repository) importProjections(ctx context.Context, s storage.AtomicCatalogSnapshot, owner, key string, work *importIntent) (ImportReceipt, storage.AtomicCatalogSnapshot, error) {
	receipt := ImportReceipt{Kind: migrationKindV2, Epoch: key, Records: []storage.Reference{}, Sources: []ImportedSource{}}
	originales := map[string]storage.StreamSourceRow{}
	for _, item := range work.Items {
		receipt.Sources = append(receipt.Sources, ImportedSource{Source: item.Source, Archive: *item.Archive})
		if item.Source.Kind == "mime_message" {
			originales[item.Source.ID] = item.Source
		}
	}
	mimes := importMIME(receipt.Sources)
	cabezas := indexarCabezas(s)
	sinApuntar := 0
	for i := range work.Items {
		item := &work.Items[i]
		antes := len(s.Entries)
		var adoptada bool
		var err error
		s, adoptada, err = r.importProjection(ctx, s, cabezas, owner, key, work, item, mimes, originales)
		if err != nil {
			return receipt, s, err
		}
		if len(s.Entries) != antes {
			cabezas = indexarCabezas(s)
			sinApuntar = 0 // quien publica apunta el plan entero
		}
		if adoptada {
			// Adoptar no publica nada: el plan se apunta por tandas, como al verificar.
			sinApuntar++
			if sinApuntar == verifiedBatch {
				if err := r.cfg.Journal.Write(owner, importNamespace, key, work); err != nil {
					return receipt, s, err
				}
				sinApuntar = 0
			}
		}
		receipt.Sources[i].Projection = item.Projection
		receipt.Records = append(receipt.Records, *item.Archive)
		if item.Projection != nil {
			receipt.Records = append(receipt.Records, *item.Projection)
		}
	}
	if sinApuntar > 0 {
		if err := r.cfg.Journal.Write(owner, importNamespace, key, work); err != nil {
			return receipt, s, err
		}
	}
	return receipt, s, nil
}

// indexarCabezas: las cabezas del catálogo por objeto. heads() las recorre todas en
// cada consulta, y aquí se pregunta una vez por fila de la fuente.
func indexarCabezas(s storage.AtomicCatalogSnapshot) map[string][]storage.ObjectVersion {
	out := make(map[string][]storage.ObjectVersion, len(s.Heads))
	for _, version := range s.Heads {
		out[version.ObjectID] = append(out[version.ObjectID], version)
	}
	return out
}

// importProjection publica la proyección de una fila, o adopta la que ya está
// publicada. Dice si adoptó sin publicar (el plan cambió y aún no está apuntado).
func (r *Repository) importProjection(ctx context.Context, s storage.AtomicCatalogSnapshot, cabezas map[string][]storage.ObjectVersion, owner, key string, work *importIntent, item *importItem, mimes map[string]storage.Reference, originales map[string]storage.StreamSourceRow) (storage.AtomicCatalogSnapshot, bool, error) {
	// Un original MIME no proyecta nada (projectSource no da tipo): bajarlo aquí solo
	// para descartarlo era otra descarga entera del buzón.
	if privateBody(item.Source) {
		if item.Projection != nil {
			return s, false, ErrRecord
		}
		return s, false, nil
	}
	raw, err := r.verifyArchive(ctx, s, item.Source, *item.Archive)
	if err != nil {
		return s, false, err
	}
	projected, err := projectSource(item.Source, raw, mimes)
	clear(raw)
	if err != nil {
		return s, false, err
	}
	defer clear(projected.payload)
	if projected.typ == "" {
		if item.Projection != nil {
			return s, false, ErrRecord
		}
		return s, false, nil
	}
	object := objectID(projected.typ, projected.id)
	versions := cabezas[object]
	if item.Projection != nil {
		if len(versions) == 1 && versions[0].Reference == *item.Projection {
			return s, false, nil
		}
		// Lo que este diario apuntó ya no es la cabeza: otro importador publicó la suya
		// (y se unieron) o la reescribió. El recibo solo admite cabezas, así que se
		// decide otra vez con lo que hay.
		item.Projection = nil
	}
	iguales, err := r.proyeccionesPublicadas(ctx, s, versions, projected, originales)
	if err != nil {
		return s, false, fallo.En("contenido", err)
	}
	switch {
	case len(versions) == 1 && iguales == 1:
		// Ya publicada e idéntica (este diario sin su acuse, u otro importador): se
		// adopta sin publicar ni releer el catálogo.
		item.Projection = &versions[0].Reference
		return s, true, nil
	case len(versions) > 1:
		// Varias cabezas y todas son esta proyección: una sola, con este contenido si
		// alguna llevaba el archivo de otro importador.
		payload := projected.payload
		if iguales == len(versions) {
			payload = nil
		}
		if err := r.unirCabezas(ctx, work.Target, versions, union{payload: payload}); err != nil {
			return s, false, fallo.En("contenido", fallo.En("unir", err))
		}
	default:
		if err := r.writeDocument(ctx, s, projected.typ, projected.id, projected.payload, "live"); err != nil {
			return s, false, err
		}
	}
	s, err = r.cargar(ctx)
	if err != nil {
		return s, false, err
	}
	if s.Binding.Target != work.Target {
		return s, false, ErrRecord
	}
	versions = heads(s, object)
	if len(versions) != 1 {
		return s, false, fallo.En("cabezas_proyeccion", ErrConflict)
	}
	item.Projection = &versions[0].Reference
	return s, false, r.cfg.Journal.Write(owner, importNamespace, key, work)
}

// proyeccionesPublicadas comprueba que todo lo ya publicado de una proyección es esa
// misma proyección —idéntica, o la misma con el archivo MIME que publicó otro
// importador para la misma fila— y dice cuántas son idénticas. Cualquier otra cosa es
// de otro y no se toca. Cada «no» con su nombre: `contenido.conflicto` a secas no
// decía si eran dos cabezas o un documento distinto (v4.0.12).
func (r *Repository) proyeccionesPublicadas(ctx context.Context, s storage.AtomicCatalogSnapshot, versions []storage.ObjectVersion, projected projection, originales map[string]storage.StreamSourceRow) (int, error) {
	iguales := 0
	for _, version := range versions {
		igual, equivalente, err := r.proyeccionPublicada(ctx, s, version, projected, originales)
		if err != nil {
			return 0, err
		}
		switch {
		case igual:
			iguales++
		case !equivalente && len(versions) > 1:
			return 0, fallo.En("cabezas_varias", ErrConflict)
		case !equivalente:
			return 0, fallo.En("otro_contenido", ErrConflict)
		}
	}
	return iguales, nil
}

// proyeccionPublicada compara una versión ya publicada con la proyección de su fila.
// igual: los mismos bytes. equivalente: la misma proyección publicada por otro
// importador de la misma época —el mismo sobre, y su original MIME es una versión
// aceptada del archivo de ESA fila (cada importador sube el suyo)—, o el mismo mensaje
// con sus campos en otro orden. Lo demás no es ni lo uno ni lo otro.
func (r *Repository) proyeccionPublicada(ctx context.Context, s storage.AtomicCatalogSnapshot, version storage.ObjectVersion, projected projection, originales map[string]storage.StreamSourceRow) (bool, bool, error) {
	h, err := decodeHeader(version)
	if err != nil || h.Type != projected.typ || h.ID != projected.id || version.Commit.State != "live" {
		return false, false, nil
	}
	actual, err := r.readDocument(ctx, version)
	if err != nil {
		return false, false, soloSiNoEsElDocumento(err)
	}
	defer clear(actual)
	if bytes.Equal(actual, projected.payload) {
		return true, true, nil
	}
	if projected.typ != "message" {
		return false, false, nil
	}
	if sameProjectionPayload(projected.typ, actual, projected.payload) {
		return false, true, nil
	}
	var publicada, esperada MessageDocument
	if json.Unmarshal(actual, &publicada) != nil || json.Unmarshal(projected.payload, &esperada) != nil {
		return false, false, nil
	}
	defer clear(publicada.Envelope)
	defer clear(esperada.Envelope)
	original, ok := originales[projected.id]
	if !ok || publicada.MIME == esperada.MIME {
		return false, false, nil
	}
	if _, err := r.archiveVersion(s, original, publicada.MIME); err != nil {
		return false, false, nil
	}
	// Con el archivo de este importador en su sitio tiene que ser exactamente esta.
	publicada.MIME = esperada.MIME
	rehecha, err := json.Marshal(publicada)
	if err != nil {
		return false, false, nil
	}
	defer clear(rehecha)
	return false, sameProjectionPayload(projected.typ, rehecha, projected.payload), nil
}

func (r *Repository) validateSourceReceipt(ctx context.Context, s storage.AtomicCatalogSnapshot, receipt ImportReceipt) error {
	sizes, err := r.receiptStructure(receipt)
	if err != nil {
		return err
	}
	mimes := importMIME(receipt.Sources)
	_, refs, mailboxes, err := r.receiptInventory(s, receipt)
	if err != nil {
		return err
	}
	if len(mailboxes) == 0 {
		return ErrNotReady
	}
	faltan := sinContenido(s, "")
	for _, item := range receipt.Sources {
		// Lo que se importó y después se eliminó del todo no tiene ya qué comprobar: ni su
		// archivo ni su proyección.
		if faltan[item.Archive] || item.Projection != nil && faltan[*item.Projection] {
			continue
		}
		if err := r.validateSourceMapping(ctx, s, item, mimes, sizes, refs, mailboxes); err != nil {
			return err
		}
	}
	return nil
}

// receiptStructure es lo que se comprueba de un recibo v2 sin leer nada: que su plan
// de fuentes es el de la época, cada archivo y cada proyección una sola vez, y que
// sus registros son exactamente esos. Devuelve el tamaño de cada original de mensaje.
func (r *Repository) receiptStructure(receipt ImportReceipt) (map[string]int64, error) {
	if receipt.Kind != migrationKindV2 || receipt.Epoch != r.cfg.MigrationState.Epoch {
		return nil, ErrRecord
	}
	items := make([]importItem, len(receipt.Sources))
	expected := map[storage.Reference]bool{}
	sizes := map[string]int64{}
	for i, item := range receipt.Sources {
		items[i] = importItem{Source: item.Source}
		if !item.Archive.Valid() || expected[item.Archive] {
			return nil, ErrRecord
		}
		expected[item.Archive] = true
		if item.Source.Kind == "mime_message" {
			sizes[item.Source.ID] = item.Source.Size
		}
	}
	if err := checkSourcePlan(r.cfg.MigrationState, items); err != nil {
		return nil, err
	}
	for _, item := range receipt.Sources {
		if item.Projection != nil {
			if expected[*item.Projection] {
				return nil, ErrRecord
			}
			expected[*item.Projection] = true
		}
	}
	if len(expected) != len(receipt.Records) {
		return nil, ErrRecord
	}
	for _, ref := range receipt.Records {
		if !expected[ref] {
			return nil, ErrRecord
		}
		delete(expected, ref)
	}
	if len(expected) != 0 {
		return nil, ErrRecord
	}
	return sizes, nil
}

func (r *Repository) validateSourceMapping(ctx context.Context, s storage.AtomicCatalogSnapshot, item ImportedSource, mimes map[string]storage.Reference, sizes map[string]int64, refs map[storage.Reference]bool, mailboxes map[string]bool) error {
	raw, err := r.checkArchive(ctx, s, item.Source, item.Archive)
	if err != nil {
		return err
	}
	projected, err := projectSource(item.Source, raw, mimes)
	clear(raw)
	if err != nil {
		return err
	}
	defer clear(projected.payload)
	if projected.typ == "" {
		if item.Projection != nil {
			return ErrRecord
		}
		return nil
	}
	if item.Projection == nil || !item.Projection.Valid() {
		return ErrRecord
	}
	if projected.typ == "message" {
		if err := validateProjectedMIME(projected, sizes); err != nil {
			return err
		}
	}
	entry, ok := s.Entries[*item.Projection]
	if !ok {
		return ErrNotReady
	}
	version, found, err := storage.AcceptedAtomicObject(s, r.cfg.Scope, entry.Record.ObjectID, "", item.Projection)
	if err != nil || !found {
		return ErrRecord
	}
	h, err := decodeHeader(version)
	if err != nil || h.Type != projected.typ || h.ID != projected.id {
		return ErrRecord
	}
	actual, err := r.readDocument(ctx, version)
	if err != nil {
		return err
	}
	defer clear(actual)
	if !sameProjectionPayload(projected.typ, actual, projected.payload) {
		return ErrRecord
	}
	return r.validateImportedDocument(s, h, actual, refs, mailboxes)
}

// Rewriting a message's SDK MIME reference may reorder its outer JSON fields.
// Compare that object using RawMessage values; the envelope is base64 bytes and
// remains exact, including original whitespace, extension fields and integers.
// Every other archived projection still requires its original byte sequence.
func sameProjectionPayload(typ string, actual, expected []byte) bool {
	if bytes.Equal(actual, expected) {
		return true
	}
	if typ != "message" {
		return false
	}
	var left, right map[string]json.RawMessage
	if json.Unmarshal(actual, &left) != nil || json.Unmarshal(expected, &right) != nil || left == nil || right == nil {
		return false
	}
	a, err := json.Marshal(left)
	if err != nil {
		return false
	}
	defer clear(a)
	b, err := json.Marshal(right)
	if err != nil {
		return false
	}
	defer clear(b)
	return bytes.Equal(a, b)
}

func validateProjectedMIME(projected projection, sizes map[string]int64) error {
	message, document, err := decodeMessage(projected.payload, projected.id)
	defer clear(document.Envelope)
	if err != nil {
		return err
	}
	size, ok := sizes[projected.id]
	if !ok || size != message.Size {
		return ErrRecord
	}
	return nil
}

func (r *Repository) checkImportContent(ctx context.Context, s storage.AtomicCatalogSnapshot, typ, id string, payload []byte) error {
	versions := heads(s, objectID(typ, id))
	if len(versions) == 0 {
		return nil
	}
	if len(versions) != 1 {
		return ErrConflict
	}
	raw, err := r.readDocument(ctx, versions[0])
	if err != nil {
		return err
	}
	same := bytes.Equal(raw, payload)
	clear(raw)
	if !same {
		return ErrConflict
	}
	return nil
}

func currentImportHeads(s storage.AtomicCatalogSnapshot, refs []storage.Reference) error {
	// Cada «no» con su nombre: `cabezas.conflicto` a secas no decía si sobraba una
	// cabeza, de qué, o si faltaba una del recibo (v4.0.12).
	expected := map[storage.Reference]bool{}
	for _, ref := range refs {
		expected[ref] = true
	}
	for _, head := range s.Heads {
		if expected[head.Reference] {
			delete(expected, head.Reference)
			continue
		}
		// Una cabeza que no es del recibo. Su tipo dice de qué: `source` o `mime`, un
		// archivo; `message`, `mailbox`…, una proyección.
		tipo := "ilegible"
		if h, err := decodeHeader(head); err == nil {
			tipo = h.Type
		} else if errors.Is(err, errTipoDesconocido) {
			tipo = "desconocido"
		}
		return fallo.En("sobra", fallo.En(tipo, ErrConflict))
	}
	if len(expected) != 0 {
		return fallo.En("falta", ErrConflict)
	}
	return nil
}
