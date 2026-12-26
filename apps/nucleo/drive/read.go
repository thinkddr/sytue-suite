// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

func (r *Repository) version(ctx context.Context, kind, id string) (storage.ObjectVersion, error) {
	view, err := r.currentObservation(ctx)
	if err != nil {
		return storage.ObjectVersion{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return storage.ObjectVersion{}, ErrClosed
	}
	if !r.ready {
		return storage.ObjectVersion{}, ErrNotReady
	}
	var versions []storage.ObjectVersion
	object := objectID(kind, id)
	for _, version := range view.snapshot.Heads {
		if version.ObjectID == object {
			versions = append(versions, version)
		}
	}
	if len(versions) == 0 {
		return storage.ObjectVersion{}, ErrNotFound
	}
	if len(versions) != 1 {
		return storage.ObjectVersion{}, ErrConflict
	}
	if versions[0].Commit.State == "deleted" {
		return storage.ObjectVersion{}, ErrNotFound
	}
	return versions[0], nil
}

// ReadRaw returns the complete original JSON, retaining domain integer bytes.
func (r *Repository) ReadRaw(parent context.Context, kind, id string) ([]byte, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return nil, err
	}
	defer done()
	return r.readRaw(ctx, kind, id)
}

func (r *Repository) readRaw(ctx context.Context, kind, id string) ([]byte, error) {
	version, err := r.version(ctx, kind, id)
	if err != nil {
		return nil, err
	}
	_, _, raw, err := r.readEntry(ctx, version)
	return raw, err
}

func (r *Repository) Root(parent context.Context) (api.Folder, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return api.Folder{}, err
	}
	defer done()
	view, err := r.currentObservation(ctx)
	if err != nil {
		return api.Folder{}, err
	}
	r.mu.Lock()
	if !r.ready {
		r.mu.Unlock()
		return api.Folder{}, ErrNotReady
	}
	versions := []storage.ObjectVersion{}
	for _, head := range view.snapshot.Heads {
		item, err := decodeSummary(head)
		if err == nil && item.SourceKind == "folder" && item.IsRoot && head.Commit.State == "live" {
			versions = append(versions, head)
		}
	}
	r.mu.Unlock()
	if len(versions) == 0 {
		return api.Folder{}, ErrNotFound
	}
	if len(versions) != 1 {
		return api.Folder{}, ErrConflict
	}
	return r.folderRow(ctx, versions[0])
}

// fileRow es la fila de un fichero. Si su contenido no se va a poder leer nunca, lo que
// dice de él su versión del catálogo, que se validó entera: sigue en su sitio y con su
// nombre, y es al abrirlo cuando falla. Antes, uno así no dejaba abrir su carpeta.
func (r *Repository) fileRow(ctx context.Context, version storage.ObjectVersion) (api.File, error) {
	item, _, raw, err := r.readEntry(ctx, version)
	defer clear(raw)
	if err == nil {
		var file api.File
		if file, err = fileView(raw, item.SourceID); err == nil {
			return file, nil
		}
	}
	if item, err = catalogRow(ctx, version, err); err != nil {
		return api.File{}, err
	}
	return api.File{ID: item.SourceID, FolderID: item.ParentID, OwnerSub: r.cfg.Scope.Subject, Name: item.Name, SizeBytes: item.SizeBytes, ContentType: item.ContentType, Checksum: item.Checksum, Version: item.Version, UpdatedAt: item.UpdatedAt, DeletedAt: item.DeletedAt}, nil
}

func (r *Repository) folderRow(ctx context.Context, version storage.ObjectVersion) (api.Folder, error) {
	item, _, raw, err := r.readEntry(ctx, version)
	defer clear(raw)
	if err == nil {
		var folder api.Folder
		if json.Unmarshal(raw, &folder) == nil && folder.ID == item.SourceID {
			return folder, nil
		}
		err = ErrSource
	}
	if item, err = catalogRow(ctx, version, err); err != nil {
		return api.Folder{}, err
	}
	folder := api.Folder{ID: item.SourceID, OwnerSub: r.cfg.Scope.Subject, Name: item.Name, IsRoot: item.IsRoot, UpdatedAt: item.UpdatedAt, DeletedAt: item.DeletedAt}
	if item.ParentID != "" {
		folder.ParentID = &item.ParentID
	}
	return folder, nil
}

// catalogRow es la ficha del catálogo de algo cuyo contenido no se deja leer; con otro
// fallo —sin red, sin entrar, cerrándose—, ese fallo.
func catalogRow(ctx context.Context, version storage.ObjectVersion, err error) (summary, error) {
	if ctx.Err() != nil || !errors.Is(err, ErrSource) && !pqvault.Unreadable(err) {
		return summary{}, err
	}
	return decodeSummary(version)
}

func (r *Repository) Folder(parent context.Context, id string) (api.Folder, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return api.Folder{}, err
	}
	defer done()
	version, err := r.version(ctx, "folder", id)
	if err != nil {
		return api.Folder{}, err
	}
	folder, err := r.folderRow(ctx, version)
	if err != nil {
		return api.Folder{}, err
	}
	if err := r.liveFolder(ctx, id, ""); err != nil {
		return api.Folder{}, err
	}
	return folder, nil
}

func (r *Repository) File(parent context.Context, id string) (api.File, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return api.File{}, err
	}
	defer done()
	raw, err := r.readRaw(ctx, "file", id)
	defer clear(raw)
	if err != nil {
		return api.File{}, err
	}
	file, err := fileView(raw, id)
	if err != nil {
		return api.File{}, err
	}
	if file.DeletedAt != nil {
		return api.File{}, ErrNotFound
	}
	if err := r.liveFolder(ctx, file.FolderID, ""); err != nil {
		return api.File{}, err
	}
	return file, nil
}

func (r *Repository) Children(parent context.Context, id, cursor string) (api.Children, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return api.Children{}, err
	}
	defer done()
	version, err := r.version(ctx, "folder", id)
	if err != nil {
		return api.Children{}, err
	}
	folder, err := r.folderRow(ctx, version)
	if err != nil {
		return api.Children{}, err
	}
	if folder.DeletedAt != nil {
		return api.Children{}, ErrNotFound
	}
	if err := r.liveFolder(ctx, id, ""); err != nil {
		return api.Children{}, err
	}
	after, err := r.childrenCursor(ctx, id, cursor)
	if err != nil {
		return api.Children{}, err
	}
	candidates, err := r.childVersions(ctx, id)
	if err != nil {
		return api.Children{}, err
	}
	return r.readChildren(ctx, id, after, candidates)
}

func (r *Repository) childrenCursor(ctx context.Context, id, cursor string) (string, error) {
	if cursor == "" {
		return "", nil
	}
	if len(cursor) > 4096 {
		return "", ErrSource
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return "", ErrSource
	}
	var pin struct{ Folder, After string }
	if json.Unmarshal(raw, &pin) != nil || pin.Folder != id {
		return "", ErrSource
	}
	version, err := r.version(ctx, "file", pin.After)
	if err != nil {
		return "", err
	}
	last, err := decodeSummary(version)
	if err != nil || last.ParentID != id {
		return "", ErrSource
	}
	return childKey(last), nil
}

func childKey(item summary) string { return strings.ToLower(item.Name) + "\x00" + item.SourceID }

func (r *Repository) childVersions(ctx context.Context, id string) ([]storage.ObjectVersion, error) {
	view, err := r.currentObservation(ctx)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if view.hijos == nil {
		view.hijos = indexarHijos(view.snapshot.Heads)
	}
	if view.hijos.conflicto[id] {
		return nil, ErrConflict
	}
	return append([]storage.ObjectVersion{}, view.hijos.porPadre[id]...), nil
}

// indiceHijos son los hijos vivos de cada carpeta de una observación, ya en el orden
// del listado (carpetas primero, luego por childKey), y las carpetas con un hijo en
// conflicto (un objeto con más de una cabeza).
//
// Listar una carpeta recorría y descodificaba TODAS las cabezas del Drive, y lo hacía
// con el cerrojo del repositorio cogido. Recorrer el árbol entero —lo que hace la copia
// a «En mi iPhone» de iOS (documentos.ServirIOS) y cualquier recorrido de carpetas— era
// carpetas × ficheros descodificaciones, y en un Drive grande dejaba a la pantalla
// esperando el cerrojo. La observación no cambia, así que el índice se hace una vez.
type indiceHijos struct {
	porPadre  map[string][]storage.ObjectVersion
	conflicto map[string]bool
}

func indexarHijos(heads []storage.ObjectVersion) *indiceHijos {
	indice := &indiceHijos{porPadre: map[string][]storage.ObjectVersion{}, conflicto: map[string]bool{}}
	cabezas := map[string]int{}
	for _, version := range heads {
		cabezas[version.ObjectID]++
	}
	type hijo struct {
		version storage.ObjectVersion
		item    summary
	}
	porPadre := map[string][]hijo{}
	for _, head := range heads {
		item, err := decodeSummary(head)
		if err != nil || item.SourceKind != "folder" && item.SourceKind != "file" || head.Commit.State != "live" {
			continue
		}
		if cabezas[head.ObjectID] != 1 {
			indice.conflicto[item.ParentID] = true
			continue
		}
		porPadre[item.ParentID] = append(porPadre[item.ParentID], hijo{version: head, item: item})
	}
	for padre, hijos := range porPadre {
		slices.SortFunc(hijos, func(a, b hijo) int {
			if a.item.SourceKind != b.item.SourceKind {
				if a.item.SourceKind == "folder" {
					return -1
				}
				return 1
			}
			return strings.Compare(childKey(a.item), childKey(b.item))
		})
		versiones := make([]storage.ObjectVersion, len(hijos))
		for i, h := range hijos {
			versiones[i] = h.version
		}
		indice.porPadre[padre] = versiones
	}
	return indice
}

func (r *Repository) readChildren(ctx context.Context, id, after string, candidates []storage.ObjectVersion) (api.Children, error) {
	output := api.Children{Folders: []api.Folder{}, Files: []api.File{}}
	for _, version := range candidates {
		item, err := decodeSummary(version)
		if err != nil {
			return api.Children{}, err
		}
		if item.SourceKind == "file" {
			if childKey(item) <= after {
				continue
			}
			if len(output.Files) == 500 {
				last := output.Files[len(output.Files)-1]
				encoded, _ := json.Marshal(struct{ Folder, After string }{Folder: id, After: last.ID})
				output.NextCursor = base64.RawURLEncoding.EncodeToString(encoded)
				break
			}
		}
		if err := r.appendChild(ctx, &output, version, item.SourceKind); err != nil {
			return api.Children{}, err
		}
	}
	return output, nil
}

func (r *Repository) appendChild(ctx context.Context, output *api.Children, version storage.ObjectVersion, kind string) error {
	if kind == "folder" {
		child, err := r.folderRow(ctx, version)
		if err != nil {
			return err
		}
		output.Folders = append(output.Folders, child)
		return nil
	}
	file, err := r.fileRow(ctx, version)
	if err != nil {
		return err
	}
	output.Files = append(output.Files, file)
	return nil
}

func (r *Repository) Download(parent context.Context, id string) (io.ReadCloser, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return nil, err
	}
	version, err := r.version(ctx, "file", id)
	if err != nil {
		done()
		return nil, err
	}
	item, data, raw, err := r.readEntry(ctx, version)
	clear(raw)
	if err != nil {
		done()
		return nil, err
	}
	if version.Commit.State != "live" || data.Binary == nil {
		done()
		return nil, ErrNotFound
	}
	if err := r.requireLive(ctx, item); err != nil {
		done()
		return nil, err
	}
	return r.streamBody(ctx, done, data.observation, item, *data.Binary), nil
}

func (r *Repository) streamBody(ctx context.Context, done func(), view *observation, item summary, pointer bodyPointer) io.ReadCloser {
	return r.stream(ctx, done, func(ctx context.Context, out io.Writer) error {
		return r.readBody(ctx, view, pointer, item, "binary", out)
	})
}

func (*Repository) stream(ctx context.Context, done func(), write func(context.Context, io.Writer) error) io.ReadCloser {
	return storage.PipeRead(ctx, done, write)
}
