// SPDX-License-Identifier: Apache-2.0
package photos

import (
	"context"
	"errors"
	"io"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	photorender "git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Export renders the authenticated original and retained recipe on this device.
// Only the requested image is loaded; no derivative or original is rewritten.
func (r *Repository) Export(parent context.Context, id, format string) (io.ReadCloser, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "jpg" {
		format = "jpeg"
	}
	if format != "jpeg" && format != "png" {
		return nil, model.ErrInvalidInput
	}
	ctx, done, err := r.engine.Start(parent)
	if err != nil {
		return nil, err
	}
	asset, err := r.asset(ctx, id)
	if err == nil && asset.Bytes > photorender.MaxOriginal {
		err = model.ErrInvalidInput
	}
	var recipe model.Receta
	if err == nil {
		recipe, err = r.retainedRecipe(ctx, id)
	}
	if err != nil {
		done()
		return nil, err
	}
	return storage.PipeRead(ctx, done, func(ctx context.Context, out io.Writer) error {
		return photorender.Exportar(r.withPhotos(ctx), out, func(ctx context.Context) ([]byte, error) { return r.exportOriginal(ctx, id) }, model.OrientacionDe(asset.Orientation), recipe, format)
	}), nil
}

// withPhotos lets a recipe paint other photos of this gallery.
func (r *Repository) withPhotos(ctx context.Context) context.Context {
	return ConOtrasFotos(ctx, func(ctx context.Context, id string) (model.AssetRow, func(context.Context) ([]byte, error), error) {
		asset, err := r.keptAsset(ctx, id)
		return asset, func(ctx context.Context) ([]byte, error) { return r.exportOriginal(ctx, id) }, err
	})
}

// ConOtrasFotos deja pintar en una receta otras fotos de la misma fototeca, que buscar da con
// su fila y cómo leerlas. Las de la papelera también: tirar una no le quita la capa a las que la
// llevan hasta que se borra para siempre, y entonces se pinta sin ella.
func ConOtrasFotos(ctx context.Context, buscar func(context.Context, string) (model.AssetRow, func(context.Context) ([]byte, error), error)) context.Context {
	noEsta := func(err error) error {
		if errors.Is(err, ErrNotFound) {
			return model.ErrNotFound
		}
		return err
	}
	return photorender.ConFotos(ctx, func(ctx context.Context, id string) (photorender.Original, error) {
		fila, leer, err := buscar(ctx, id)
		switch {
		case err != nil:
			return photorender.Original{}, noEsta(err)
		case fila.PurgedAt != nil:
			return photorender.Original{}, model.ErrNotFound
		case esVideo(fila.MediaType) || fila.Bytes > photorender.MaxOriginal:
			return photorender.Original{}, model.ErrInvalidInput
		}
		return photorender.Original{Orientacion: model.OrientacionDe(fila.Orientation), Cargar: func(ctx context.Context) ([]byte, error) {
			raw, err := leer(ctx)
			return raw, noEsta(err)
		}}, nil
	})
}

func (r *Repository) exportOriginal(ctx context.Context, id string) ([]byte, error) {
	body := storage.PipeRead(ctx, nil, func(ctx context.Context, out io.Writer) error { return r.Original(ctx, id, out) })
	defer func() { _ = body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(body, photorender.MaxOriginal+1))
	if err == nil && len(raw) > photorender.MaxOriginal {
		err = model.ErrInvalidInput
	}
	return raw, err
}
