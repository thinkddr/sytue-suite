// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// La receta de revelado de una foto: la lista ORDENADA de pasos que el editor aplica
// sin tocar el original. Aquí es la de [model], que es también la del servicio y la del
// motor; la otra es la de `editor/receta.ts`, en la web. La forma canónica y la huella
// tienen que salir byte a byte iguales en las dos, o el editor enseña una foto y se
// descarga otra (los vectores del test son los que imprimió Go).

// VersionReceta es el formato que entiende esta compilación.
const VersionReceta = model.VersionReceta

// Los tipos de paso que ponen los mandos nativos; los demás, en [model].
const (
	PasoRecorte     = model.PasoRecorte
	PasoGiro        = model.PasoGiro
	PasoEspejo      = model.PasoEspejo
	PasoEnderezar   = model.PasoEnderezar
	PasoExposicion  = model.PasoExposicion
	PasoContraste   = model.PasoContraste
	PasoSaturacion  = model.PasoSaturacion
	PasoTemperatura = model.PasoTemperatura
)

// PasoReceta es una operación con sus parámetros. Es EL MISMO tipo que usa el motor: con
// uno propio, copiarlo campo a campo perdía las máscaras y los modos de fusión que la web
// había puesto en cuanto una app nativa guardaba la foto.
type PasoReceta = model.Paso

// Receta es la lista de pasos. El orden importa: recortar y luego girar no da lo mismo
// que girar y luego recortar. Se pasa al motor convirtiéndola: `model.Receta(r)`.
type Receta model.Receta

// RecetaVacia es la de una foto sin editar, con su huella como cualquier otra: es con la
// que se pide el ORIGINAL (la derivada vigente lleva la receta horneada).
func RecetaVacia() Receta { return Receta(model.RecetaVacia()) }

// Canonica es la serialización estable de la que sale la huella.
func (r Receta) Canonica() string { return model.Receta(r).Canonica() }

// Huella identifica el RESULTADO de aplicar la receta: doce hexadecimales del SHA-256
// de la forma canónica. Con ella se nombran las derivadas.
func (r Receta) Huella() string {
	h, _ := model.Receta(r).Huella()
	return h
}

// Igual dice si dos recetas dan la misma imagen, que es lo que decide si hay algo sin
// guardar.
func (r Receta) Igual(o Receta) bool { return r.Canonica() == o.Canonica() }

// Clonar copia la receta para cambiarla sin tocar la de quien la tiene.
func (r Receta) Clonar() Receta { return Receta(model.Receta(r).Clonar()) }

// LeerReceta trae la receta vigente de una foto.
func (p *Photos) LeerReceta(ctx context.Context, id string) (Receta, error) {
	if p.data != nil {
		if recipes, ok := p.data.(PhotosRecipeData); ok {
			return recipes.LeerReceta(ctx, id)
		}
		return Receta{}, ErrPrivatePhotosOperation
	}
	r, err := JSON[struct {
		Recipe Receta `json:"recipe"`
	}](ctx, p.c, Request{Path: "/assets/" + url.PathEscape(id) + "/recipe"})
	if r.Recipe.Version == 0 {
		r.Recipe = RecetaVacia()
	}
	if r.Recipe.Pasos == nil {
		r.Recipe.Pasos = []PasoReceta{}
	}
	return r.Recipe, err
}

// GuardarReceta manda la receta ENTERA y devuelve la huella con la que el servicio
// nombra las derivadas nuevas.
func (p *Photos) GuardarReceta(ctx context.Context, id string, r Receta) (string, error) {
	return p.GuardarRecetaDesde(ctx, id, r, "")
}

// GuardarRecetaDesde keeps the observed base fixed across private retries.
// The legacy service retains its existing recipe payload.
func (p *Photos) GuardarRecetaDesde(ctx context.Context, id string, r Receta, base string) (string, error) {
	if p.data != nil {
		if recipes, ok := p.data.(PhotosRecipeData); ok {
			return recipes.GuardarRecetaDesde(ctx, id, r, base)
		}
		return "", ErrPrivatePhotosOperation
	}
	cuerpo, err := json.Marshal(map[string]any{"recipe": r})
	if err != nil {
		return "", err
	}
	g, err := JSON[struct {
		Fingerprint string `json:"fingerprint"`
	}](ctx, p.c, Request{
		Method: http.MethodPut, Path: "/assets/" + url.PathEscape(id) + "/recipe", Body: cuerpo,
		Header: http.Header{"Content-Type": {"application/json"}},
	})
	return g.Fingerprint, err
}

// EdicionPendiente reads a durable private attempt without resuming it.
func (p *Photos) EdicionPendiente(ctx context.Context, id string) (*EdicionPhotos, error) {
	if p.data == nil {
		return nil, nil //nolint:nilnil // Legacy HTTP has no private durable attempt to recover.
	}
	if recipes, ok := p.data.(PhotosRecipeData); ok {
		return recipes.EdicionPendiente(ctx, id)
	}
	return nil, ErrPrivatePhotosOperation
}
