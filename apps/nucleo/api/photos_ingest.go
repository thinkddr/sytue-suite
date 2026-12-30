// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"io"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// PhotosDirectIngestData retains OS inputs and derives their media on the authorized
// device. job is one explicit import's stable UUID, not a path or filename.
type PhotosDirectIngestData interface {
	ImportarFoto(context.Context, string, string, string, io.Reader, int64) (Photo, error)
	ReanudarImportaciones(context.Context) ([]Photo, error)
}

func (p *Photos) CanImportPrivatePhotos() bool {
	if p == nil || p.data == nil {
		return false
	}
	_, ok := p.data.(PhotosDirectIngestData)
	return ok
}

// ImportarFoto never sends an original to the legacy Drive or Photos endpoints.
func (p *Photos) ImportarFoto(ctx context.Context, job, name, contentType string, input io.Reader, size int64) (Photo, error) {
	if p != nil && p.data != nil {
		if ingest, ok := p.data.(PhotosDirectIngestData); ok {
			return ingest.ImportarFoto(ctx, job, name, contentType, input, size)
		}
	}
	return Photo{}, ErrPrivatePhotosOperation
}

func (p *Photos) ReanudarImportaciones(ctx context.Context) ([]Photo, error) {
	if p != nil && p.data != nil {
		if ingest, ok := p.data.(PhotosDirectIngestData); ok {
			return ingest.ReanudarImportaciones(ctx)
		}
	}
	return nil, ErrPrivatePhotosOperation
}

// PhotosOriginalData reads the original of a private photo, as it was imported.
type PhotosOriginalData interface {
	Original(context.Context, string, io.Writer) error
}

// OtraIgual pone en la galería otra foto con el mismo original, sin nada de lo que se le haya hecho a
// esta. Una privada se vuelve a importar en el dispositivo; el fichero de las demás lo copia Drive junto
// al suyo, y le pone él el nombre.
func (p *Photos) OtraIgual(ctx context.Context, drive *Drive, foto Photo) (Photo, error) {
	if p != nil && p.data != nil {
		original, ok := p.data.(PhotosOriginalData)
		if !ok {
			return Photo{}, ErrPrivatePhotosOperation
		}
		suyo := storage.PipeRead(ctx, nil, func(ctx context.Context, out io.Writer) error { return original.Original(ctx, foto.ID, out) })
		defer func() { _ = suyo.Close() }()
		return p.ImportarFoto(ctx, uuid.NewString(), foto.Name, foto.ContentType, suyo, foto.SizeBytes)
	}
	if p == nil || drive == nil || foto.DriveFileID == "" {
		return Photo{}, ErrPrivatePhotosOperation
	}
	copia, err := drive.CopyFile(ctx, foto.DriveFileID)
	if err != nil {
		return Photo{}, err
	}
	return p.Indexar(ctx, copia.ID)
}
