// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

// Dos cambios a la vez sobre lo mismo (dos equipos, o uno que retoma tarde lo que dejó a
// medias) dejan un objeto con dos cabezas. El servidor no puede evitarlo: solo ve
// registros cifrados. Antes eso era ErrConflict y no se podía abrir ni la carpeta, ni
// Recientes, ni la Papelera, y nada lo deshacía.
//
// Ahora se enseña una y, en cuanto hay red, se publica una revisión que las une a todas
// sin tirar nada: cada campo vale lo que diga quien lo cambió (el último, si fueron
// varios); lo que alguien dejó fuera de la papelera se queda fuera; y si las dos traían
// contenido, manda el más nuevo y el otro queda en «Versiones anteriores». Gemelo de
// `private-drive-forks.ts` en la web.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El tope de padres de una revisión. Con más cabezas se unen las más antiguas, y en la
// siguiente escritura las que queden.
const maxForkHeads, maxForkAncestors = 16, 256

type forkHead struct {
	item    summary
	version storage.ObjectVersion
}

// Lo que se cambia desde Drive; el resto de filas solo las escribe la importación.
func forkKind(kind string) bool { return kind == "file" || kind == "folder" || kind == "favorite" }

// forkHeads son las cabezas de un objeto si son de un cambio a la vez que se puede unir.
func forkHeads(versions []storage.ObjectVersion) []forkHead {
	if len(versions) < 2 {
		return nil
	}
	heads := make([]forkHead, len(versions))
	for i, version := range versions {
		item, err := decodeSummary(version)
		if err != nil || !forkKind(item.SourceKind) || version.Commit.State == "deleted" {
			return nil
		}
		heads[i] = forkHead{item, version}
	}
	return heads
}

// El orden no puede depender del dispositivo: dos que unen lo mismo a la vez dicen lo mismo.
func laterHead(a, b forkHead) int {
	return cmp.Or(a.item.UpdatedAt.Compare(b.item.UpdatedAt), strings.Compare(a.version.Reference.RoomID, b.version.Reference.RoomID), strings.Compare(a.version.Reference.EventID, b.version.Reference.EventID))
}

func newerHead(a, b forkHead) int {
	return cmp.Or(cmp.Compare(a.item.Version, b.item.Version), laterHead(a, b))
}

// La que se enseña mientras no se unen: fuera de la papelera, y con el contenido más nuevo.
func shownHead(a, b forkHead) int {
	alive := func(head forkHead) int {
		if head.item.DeletedAt == nil {
			return 1
		}
		return 0
	}
	return cmp.Or(cmp.Compare(alive(a), alive(b)), newerHead(a, b))
}

// oneHeadEach deja en `heads` una cabeza de cada objeto que se cambió en dos sitios a la
// vez. Lo que no se sabe unir se queda como estaba: sigue siendo un conflicto.
func oneHeadEach(heads []storage.ObjectVersion) []storage.ObjectVersion {
	shown, objects := map[string]storage.Reference{}, map[string][]storage.ObjectVersion{}
	for _, version := range heads {
		objects[version.ObjectID] = append(objects[version.ObjectID], version)
	}
	for object, versions := range objects {
		if found := forkHeads(versions); found != nil {
			shown[object] = slices.MaxFunc(found, shownHead).version.Reference
		}
	}
	if len(shown) == 0 {
		return heads
	}
	return slices.DeleteFunc(heads, func(head storage.ObjectVersion) bool {
		reference, forked := shown[head.ObjectID]
		return forked && reference != head.Reference
	})
}

// untangle une lo que se cambió a la vez. Con el cerrojo de escritura (writeReady). Cada
// objeto por su cuenta: uno que ahora no se pueda unir se sigue viendo, y no impide
// escribir en los demás.
func (r *Repository) untangle(ctx context.Context) error {
	for _, object := range r.duplicatedObjects() {
		if heads := forkHeads(r.versions(object)); heads != nil {
			slices.SortFunc(heads, laterHead)
			_ = r.joinFork(ctx, heads[:min(len(heads), maxForkHeads)])
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}
	for _, orphan := range r.orphans() {
		_ = r.toRoot(ctx, orphan)
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	for _, loop := range r.folderLoops() {
		// Sale la última que se movió, para que dos equipos saquen la misma.
		_ = r.toRoot(ctx, slices.MaxFunc(loop, laterHead))
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	for _, twin := range r.twins() {
		_ = r.renameTwin(ctx, twin)
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

// lineage es todo lo que hay detrás de una cabeza, ella primero, de lo más cercano a lo
// más lejano.
func (r *Repository) lineage(view *observation, head forkHead) ([]forkHead, error) {
	found := []forkHead{head}
	seen := map[storage.Reference]bool{head.version.Reference: true}
	for at := 0; at < len(found); at++ {
		for _, parent := range found[at].version.Commit.Parents {
			if seen[parent] || len(found) >= maxForkAncestors {
				continue
			}
			seen[parent] = true
			version, ok, err := storage.AcceptedAtomicObject(view.snapshot, r.cfg.Scope, head.version.ObjectID, "", &parent)
			if err != nil || !ok {
				return nil, ErrSource
			}
			item, err := decodeSummary(version)
			if err != nil {
				return nil, err
			}
			found = append(found, forkHead{item, version})
		}
	}
	return found, nil
}

func inLine(line []forkHead, ref storage.Reference) bool {
	return slices.ContainsFunc(line, func(node forkHead) bool { return node.version.Reference == ref })
}

// commonBase es lo último que las dos partes tenían igual, o nil.
func commonBase(lines [][]forkHead) *forkHead {
	for i, node := range lines[0] {
		if !slices.ContainsFunc(lines, func(line []forkHead) bool { return !inLine(line, node.version.Reference) }) {
			return &lines[0][i]
		}
	}
	return nil
}

// lostContents cuenta los contenidos cuyo número de versión es otro en la línea de la que
// gana: se les deja sitio detrás para que sigan en «Versiones anteriores».
func lostContents(lines [][]forkHead, main []forkHead) (lost, top int) {
	seen := map[string]bool{}
	for _, node := range slices.Concat(lines...) {
		top = max(top, node.item.Version)
		key := strconv.Itoa(node.item.Version) + "\x00" + node.item.Checksum
		if seen[key] || inLine(main, node.version.Reference) {
			continue
		}
		number := slices.ContainsFunc(main, func(other forkHead) bool { return other.item.Version == node.item.Version })
		content := slices.ContainsFunc(main, func(other forkHead) bool { return other.item.Checksum == node.item.Checksum })
		if number && !content {
			seen[key] = true
			lost++
		}
	}
	return lost, top
}

// joinFork publica la unión de las cabezas de UN objeto.
func (r *Repository) joinFork(parent context.Context, heads []forkHead) error {
	ctx, release, err := r.temporaryObservation(parent)
	if err != nil {
		return err
	}
	defer release()
	view, err := r.currentObservation(ctx)
	if err != nil {
		return err
	}
	slices.SortFunc(heads, laterHead)
	lines := make([][]forkHead, len(heads))
	for i, head := range heads {
		if lines[i], err = r.lineage(view, head); err != nil {
			return err
		}
	}
	at := 0
	for i := range heads {
		if newerHead(heads[i], heads[at]) > 0 {
			at = i
		}
	}
	patch, err := r.changesSinceBase(ctx, heads, commonBase(lines))
	if err != nil {
		return err
	}
	if slices.ContainsFunc(heads, func(head forkHead) bool { return head.item.DeletedAt == nil }) {
		patch["deleted_at"] = json.RawMessage("null")
	}
	patch["updated_at"], _ = json.Marshal(heads[len(heads)-1].item.UpdatedAt)
	if heads[at].item.SourceKind == "file" {
		if lost, top := lostContents(lines, lines[at]); lost > 0 {
			patch["version"], _ = json.Marshal(min(top+lost+1, 0x7fffffff))
		}
	}
	return r.publishJoined(ctx, heads[at], heads, patch)
}

// Van juntos: describen un contenido, y salen todos de la misma cabeza.
func ownedField(key string) bool {
	switch key {
	case "id", "deleted_at", "updated_at", "size_bytes", "content_type", "checksum", "version", "author_sub":
		return true
	}
	return false
}

// changesSinceBase son los campos que cada parte cambió desde `base`, de la más antigua a
// la más nueva: si dos cambiaron lo mismo, queda la última.
func (r *Repository) changesSinceBase(ctx context.Context, heads []forkHead, base *forkHead) (map[string]json.RawMessage, error) {
	patch := map[string]json.RawMessage{}
	if base == nil {
		return patch, nil
	}
	before, err := r.rowFields(ctx, base.version)
	if err != nil {
		return nil, err
	}
	for _, head := range heads {
		row, err := r.rowFields(ctx, head.version)
		if err != nil {
			return nil, err
		}
		for _, key := range slices.Concat(slices.Collect(maps.Keys(before)), slices.Collect(maps.Keys(row))) {
			if ownedField(key) || sameField(row[key], before[key]) {
				continue
			}
			patch[key] = json.RawMessage("null")
			if value := row[key]; value != nil {
				patch[key] = value
			}
		}
	}
	return patch, nil
}

func (r *Repository) rowFields(ctx context.Context, version storage.ObjectVersion) (map[string]json.RawMessage, error) {
	_, _, raw, err := r.readEntry(ctx, version)
	defer clear(raw)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, ErrSource
	}
	return fields, nil
}

// sameField compara lo que dicen, no cómo está escrito: la web y Go no escapan igual.
func sameField(a, b json.RawMessage) bool {
	value := func(raw json.RawMessage) (out any) {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		_ = decoder.Decode(&out)
		return out
	}
	return reflect.DeepEqual(value(a), value(b))
}

// publishJoined publica una revisión con lo de `chosen` y esos cambios, con todas las
// cabezas por padres.
func (r *Repository) publishJoined(ctx context.Context, chosen forkHead, heads []forkHead, patch map[string]json.RawMessage) error {
	item, data, raw, err := r.readEntry(ctx, chosen.version)
	defer func() { clear(raw) }()
	if err != nil {
		return err
	}
	var current map[string]json.RawMessage
	if json.Unmarshal(raw, &current) != nil {
		return ErrSource
	}
	changes := map[string]any{}
	for key, value := range patch {
		if !sameField(value, current[key]) {
			changes[key] = value
		}
	}
	// Dos copias iguales se unen tal cual: siguen siendo lo que eran.
	if len(changes) > 0 {
		updated, err := patchRaw(raw, changes)
		if err != nil {
			return err
		}
		clear(raw)
		raw = updated
		next, err := summarize(storage.LegacySourceRow{Kind: item.SourceKind, ID: item.SourceID, Payload: raw}, item.Epoch)
		if err != nil {
			return err
		}
		next.Seed, next.BaselineSHA256 = false, item.BaselineSHA256
		item = next
	}
	binding, err := r.cfg.Crypto.StorageBindings(ctx)
	if err != nil {
		return err
	}
	if !binding.Valid() || binding.Scope != r.cfg.Scope {
		return ErrSource
	}
	parents := make([]storage.Reference, len(heads))
	key := chosen.version.ObjectID
	for i, head := range heads {
		parents[i] = head.version.Reference
		key += "\x00" + parents[i].RoomID + "\x00" + parents[i].EventID
	}
	// La misma revisión en todos los dispositivos nativos que unan esto mismo.
	revision := "join_native_" + digest([]byte(key))
	work := rowWork{}
	found, err := r.cfg.Journal.Read(r.owner(), migrationNamespace, revision, &work)
	if err != nil {
		return err
	}
	if !found || !work.matches(r.cfg.Scope, item) || work.Revision != revision || !slices.Equal(work.Parents, parents) || r.cfg.Crypto.CheckStoragePublicationTarget(work.Target) != nil {
		work = rowWork{V: 1, Scope: r.cfg.Scope, Epoch: item.Epoch, SourceKind: item.SourceKind, SourceID: item.SourceID, RawSHA256: item.RawSHA256, Revision: revision, Target: binding.Target, Bodies: map[string]*fileWork{}, Parents: parents, ParentsSet: true}
	}
	written, err := r.commitEntry(ctx, revision, &work, item, raw, data.Binary)
	clear(written)
	if err != nil {
		return err
	}
	return r.cfg.Journal.Delete(r.owner(), migrationNamespace, revision)
}

// folderLoops son las carpetas vivas que, subiendo de una a otra, vuelven a ellas mismas:
// una metida dentro de otra en un equipo mientras en otro se hacía al revés. Ninguna
// cuelga ya de «Mi unidad», y con ellas desaparecía todo lo que llevan dentro.
func (r *Repository) folderLoops() [][]forkHead {
	folders := map[string]forkHead{}
	r.mu.Lock()
	for _, version := range r.snapshot.Heads {
		if version.Commit.State != "live" || !bytes.Contains(version.Commit.Metadata, []byte(`"folder"`)) {
			continue
		}
		if item, err := decodeSummary(version); err == nil && item.SourceKind == "folder" {
			folders[item.SourceID] = forkHead{item, version}
		}
	}
	r.mu.Unlock()
	loops, done := [][]forkHead{}, map[string]bool{}
	for start := range folders {
		path := []string{}
		at := start
		for folder, live := folders[at]; live && !done[at]; folder, live = folders[at] {
			done[at] = true
			path = append(path, at)
			at = folder.item.ParentID
		}
		if from := slices.Index(path, at); from >= 0 {
			loop := []forkHead{}
			for _, id := range path[from:] {
				loop = append(loop, folders[id])
			}
			loops = append(loops, loop)
		}
	}
	return loops
}

// orphans son los que cuelgan de una carpeta eliminada del todo —otro equipo los metió ahí
// mientras se eliminaba— o que no está en este Drive: la importación trae lo que es de la
// persona, y lo suyo que estaba dentro de la carpeta de otra llega sin ella. No salían en
// ningún sitio. Sin el recibo de la importación entera no se llega aquí (writeReady), así
// que una carpeta que falta no está por llegar. La que está y no se entiende (strangeHead)
// no cuenta: puede entenderla una versión más nueva.
func (r *Repository) orphans() []forkHead {
	gone, inside := map[string]bool{}, []forkHead{}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, version := range r.snapshot.Heads {
		item, err := decodeSummary(version)
		if err != nil || item.SourceKind != "file" && item.SourceKind != "folder" {
			continue
		}
		if version.Commit.State != "deleted" {
			inside = append(inside, forkHead{item, version})
		} else if item.SourceKind == "folder" {
			gone[item.SourceID] = true
		}
	}
	return slices.DeleteFunc(inside, func(node forkHead) bool {
		_, there := r.heads[objectID("folder", node.item.ParentID)]
		return node.item.IsRoot || there && !gone[node.item.ParentID]
	})
}

// toRoot saca a «Mi unidad», con un nombre libre, algo cuya carpeta no lleva a ella.
func (r *Repository) toRoot(parent context.Context, node forkHead) error {
	ctx, release, err := r.temporaryObservation(parent)
	if err != nil {
		return err
	}
	defer release()
	root, err := r.liveOrRoot(ctx, node.item.ParentID)
	if err != nil {
		return err
	}
	name, err := r.freeSibling(ctx, node.item, root)
	if err != nil {
		return err
	}
	patch := map[string]json.RawMessage{}
	patch[parentField(node.item.SourceKind)], _ = json.Marshal(root)
	patch["name"], _ = json.Marshal(name)
	return r.publishJoined(ctx, node, []forkHead{node}, patch)
}

// landed remata lo que se acaba de poner en `folder`. Si entretanto otro dispositivo la tiró
// o la eliminó, sale a «Mi unidad», y se avisa: ahí dentro no lo encontraría quien lo ha
// puesto. Devuelve cómo quedó, o nil si está donde se puso. Ya está publicado: que ahora no
// se pueda mover no es un fallo de lo que se pidió. Sin `folder` (al restaurar) no avisa:
// quien restaura mira dónde ha quedado y lo dice.
func (r *Repository) landed(ctx context.Context, kind, id, folder string) []byte {
	raw, gone, err := r.whereabouts(ctx, kind, id, folder)
	if errors.Is(err, errStranded) {
		raw, gone, err = r.whereabouts(ctx, kind, id, folder)
	}
	if err != nil {
		clear(raw)
		return nil
	}
	if gone {
		r.tellDisplaced()
	}
	return raw
}

// errStranded dice que lo que se buscaba colgaba de una carpeta que ya no está, y que ya
// se ha sacado de ella.
var errStranded = errors.New("drive: moved out of a deleted folder")

// whereabouts dice cómo quedó algo si no está en `folder`, y si es porque ella ya no está.
func (r *Repository) whereabouts(parent context.Context, kind, id, folder string) ([]byte, bool, error) {
	ctx, release, err := r.temporaryObservation(parent)
	if err != nil {
		return nil, false, err
	}
	defer release()
	version, err := r.version(ctx, kind, id)
	if err != nil {
		return nil, false, err
	}
	item, err := decodeSummary(version)
	if err != nil {
		return nil, false, err
	}
	if errors.Is(r.liveFolder(ctx, item.ParentID, ""), ErrNotFound) {
		return nil, false, cmp.Or(r.toRoot(parent, forkHead{item, version}), errStranded)
	}
	if folder == "" || item.ParentID == folder {
		return nil, false, nil
	}
	raw, err := r.readRaw(ctx, kind, id)
	home, lost := r.liveOrRoot(ctx, folder)
	return raw, home != folder && home == item.ParentID, cmp.Or(err, lost)
}

func (r *Repository) landedFile(ctx context.Context, file api.File, folder string) api.File {
	raw := r.landed(ctx, "file", file.ID, folder)
	defer clear(raw)
	if moved, err := fileView(raw, file.ID); err == nil {
		return moved
	}
	return file
}

func (r *Repository) tellDisplaced() {
	r.mu.Lock()
	tell := r.displaced
	r.mu.Unlock()
	if tell != nil {
		tell()
	}
}

// twins son los que comparten carpeta, tipo y nombre con otro porque dos equipos los
// crearon a la vez. Se queda con el nombre el que más versiones lleva o el más antiguo; los
// demás, un nombre libre: por la ruta no se podía abrir ninguno.
func (r *Repository) twins() []forkHead {
	first, later := map[[3]string]forkHead{}, []forkHead{}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, version := range r.snapshot.Heads {
		if version.Commit.State != "live" {
			continue
		}
		item, err := decodeSummary(version)
		if err != nil || item.SourceKind != "file" && item.SourceKind != "folder" || item.IsRoot {
			continue
		}
		head, key := forkHead{item, version}, [3]string{item.SourceKind, item.ParentID, item.Name}
		other, taken := first[key]
		if taken && cmp.Or(cmp.Compare(item.Version, other.item.Version), other.item.UpdatedAt.Compare(item.UpdatedAt), strings.Compare(other.item.SourceID, item.SourceID)) > 0 {
			head, other = other, head
			first[key] = other
		}
		if taken {
			later = append(later, head)
		} else {
			first[key] = head
		}
	}
	return later
}

func (r *Repository) renameTwin(parent context.Context, twin forkHead) error {
	ctx, release, err := r.temporaryObservation(parent)
	if err != nil {
		return err
	}
	defer release()
	name, err := r.freeSibling(ctx, twin.item, twin.item.ParentID)
	if err != nil {
		return err
	}
	value, err := json.Marshal(name)
	if err != nil {
		return err
	}
	return r.publishJoined(ctx, twin, []forkHead{twin}, map[string]json.RawMessage{"name": value})
}

// liveOrRoot es esa carpeta, o «Mi unidad» si ella o alguna de las suyas ya no está.
func (r *Repository) liveOrRoot(ctx context.Context, id string) (string, error) {
	err := ErrNotFound
	if id != "" {
		err = r.liveFolder(ctx, id, "")
	}
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrCycle) {
		return "", err
	}
	view, err := r.currentObservation(ctx)
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, head := range view.snapshot.Heads {
		if head.Commit.State != "live" || !bytes.Contains(head.Commit.Metadata, []byte(`"is_root"`)) {
			continue
		}
		if item, err := decodeSummary(head); err == nil && item.SourceKind == "folder" && item.IsRoot {
			return item.SourceID, nil
		}
	}
	return "", ErrNotFound
}

// freeSibling es el nombre de `item`, o el siguiente libre, entre lo que hay en `parent`
// de su mismo tipo.
func (r *Repository) freeSibling(ctx context.Context, item summary, parent string) (string, error) {
	view, err := r.currentObservation(ctx)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, head := range view.snapshot.Heads {
		other, err := decodeSummary(head)
		if err == nil && other.SourceKind == item.SourceKind && other.SourceID != item.SourceID && other.ParentID == parent && head.Commit.State == "live" {
			taken[other.Name] = true
		}
	}
	return storage.FreeDriveName(item.Name, func(name string) bool { return taken[name] }), nil
}

// retained lee lo que un corte dejó a medias, si todavía parte de lo que hay. Si no
// —después se cambió otra cosa, aquí o en otro equipo—, lo olvida: quien llama lo hace de
// nuevo sobre lo de ahora, que es lo que la persona acaba de pedir. Seguir con lo viejo
// publicaba una segunda cabeza.
func (r *Repository) retained(key string, work *rowWork) (bool, error) {
	found, err := r.cfg.Journal.Read(r.owner(), migrationNamespace, key, work)
	if err != nil || !found || !r.superseded(*work) {
		return found, err
	}
	err = r.abandon(key, *work)
	work.clear()
	*work = rowWork{}
	return false, err
}

func (r *Repository) superseded(work rowWork) bool {
	versions := r.versions(objectID(work.SourceKind, work.SourceID))
	if len(versions) == 0 || slices.ContainsFunc(versions, func(version storage.ObjectVersion) bool { return version.RevisionID == work.Revision+"_index" }) {
		return false
	}
	return !slices.ContainsFunc(versions, func(version storage.ObjectVersion) bool { return slices.Contains(work.Parents, version.Reference) })
}
