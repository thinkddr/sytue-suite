// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// galeriaDelEditor es de dónde salen las otras fotos que se le pueden poner a la que se edita
// (`galeriaDelEditor.ts`). Una del servicio lleva solo fotos del servicio, que es quien la pinta
// al exportar; una cifrada, solo cifradas, que se abren aquí y no salen del dispositivo. Se usa
// fuera del hilo de la interfaz.
type galeriaDelEditor interface {
	// abrir da los píxeles de una sin editar, o errSinFoto.
	abrir(c context.Context, id string) (*image.NRGBA, error)
	// una es ella y lo que tiene hecho ahora, o errSinFoto.
	una(c context.Context, id string) (api.Photo, []api.PasoReceta, error)
	pagina(c context.Context, cli *api.Photos, texto, cursor string) (paginaDeFotos, error)
	// subir deja un fichero en la galería y dice cuál es.
	subir(c context.Context, ruta string) (string, error)
	// otraCon deja en ella otra como esa, con esa edición y sin la que tuviera.
	otraCon(c context.Context, foto api.Photo, receta model.Receta) error
}

var (
	// errSinFoto: ya no está en la galería.
	errSinFoto = errors.New("photos: esa foto ya no está")
	// errEnLaBoveda: lo que se suba ahora iría cifrado, y el servicio no podría pintarlo.
	errEnLaBoveda = errors.New("photos: el Drive está en la bóveda")
)

// noSubida es un fichero que no ha entrado en la galería.
type noSubida struct {
	nombre string
	err    error
}

func (e *noSubida) Error() string { return e.err.Error() }
func (e *noSubida) Unwrap() error { return e.err }

// porQue es un fallo de esas fotos dicho para la persona.
func (a *App) porQue(err error) string {
	switch n := (*noSubida)(nil); {
	case errors.Is(err, errSinFoto):
		return a.v.Traduce("editor.photoMissing")
	case errors.Is(err, errEnLaBoveda):
		return a.v.Traduce("editor.photoVault")
	case motivoSubida(err) != "":
		return a.v.Traduce(motivoSubida(err))
	case errors.As(err, &n):
		return a.v.T.T("gallery.uploadFailed", i18n.Vars{"name": n.nombre})
	}
	return a.textoDeFallo(err)
}

// porQueNoOtra es por qué no se ha podido hacer otra foto de la que se edita.
func (a *App) porQueNoOtra(err error) string {
	if errors.Is(err, errEnLaBoveda) || motivoSubida(err) != "" {
		return a.porQue(err)
	}
	return a.v.Traduce("editor.snapshotPhotoFailed")
}

// paginaDeLaGaleria es una de la línea de tiempo del servicio, buscando.
func paginaDeLaGaleria(c context.Context, cli *api.Photos, texto, cursor string) (paginaDeFotos, error) {
	fotos, siguiente, err := cli.Timeline(c, cursor, 100, false, texto)
	return paginaDeFotos{fotos, siguiente}, err
}

// previaSinEditar es la foto tal como vino, reducida. La derivada vigente lleva la receta
// horneada, y volver a aplicársela enseñaría cada ajuste dos veces: el original se pide por la
// huella de la receta vacía.
func previaSinEditar(c context.Context, cli *api.Photos, id string) (*image.NRGBA, error) {
	return sinEditar(c, cli, id, api.PhotoPreview)
}

// sinEditar es una de las copias que guarda el servicio, sin lo que se le haya hecho.
func sinEditar(c context.Context, cli *api.Photos, id, variante string) (*image.NRGBA, error) {
	cuerpo, err := cli.VariantDe(c, id, variante, api.RecetaVacia().Huella())
	if err != nil {
		return nil, err
	}
	defer func() { _ = cuerpo.Close() }()
	datos, err := io.ReadAll(io.LimitReader(cuerpo, maxPrevia))
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	return render.NRGBA(img), nil
}

// ---- La del servicio ----

type galeriaDelServicio struct{ a *App }

func siEsta(err error) error {
	if api.EsNoEncontrado(err) {
		return errSinFoto
	}
	return err
}

func (g galeriaDelServicio) abrir(vida context.Context, id string) (*image.NRGBA, error) {
	c, fin := ctx(vida)
	defer fin()
	img, err := previaSinEditar(c, g.a.cli, id)
	return img, siEsta(err)
}

func (g galeriaDelServicio) una(vida context.Context, id string) (api.Photo, []api.PasoReceta, error) {
	c, fin := ctx(vida)
	defer fin()
	foto, err := g.a.cli.Photo(c, id)
	if err != nil {
		return foto, nil, siEsta(err)
	}
	receta, err := g.a.cli.LeerReceta(c, id)
	return foto, receta.Pasos, siEsta(err)
}

func (g galeriaDelServicio) pagina(c context.Context, cli *api.Photos, texto, cursor string) (paginaDeFotos, error) {
	p, err := paginaDeLaGaleria(c, cli, texto, cursor)
	p.fotos = slices.DeleteFunc(p.fotos, api.Photo.EsVideo)
	return p, err
}

func (g galeriaDelServicio) subir(vida context.Context, ruta string) (string, error) {
	if g.a.driveEnBoveda(vida) {
		return "", errEnLaBoveda
	}
	id, err := g.a.subirUna(vida, nil, ruta)
	if errors.Is(err, ErrEnBoveda) {
		return "", errEnLaBoveda
	}
	if err != nil {
		return "", &noSubida{filepath.Base(ruta), err}
	}
	return id, nil
}

func (g galeriaDelServicio) otraCon(vida context.Context, foto api.Photo, receta model.Receta) error {
	if g.a.driveEnBoveda(vida) {
		return errEnLaBoveda
	}
	c, fin := context.WithTimeout(vida, PlazoSubida(foto.SizeBytes))
	defer fin()
	otra, err := g.a.cli.OtraIgual(c, g.a.Drive, foto)
	if err != nil {
		return err
	}
	_, err = g.a.cli.GuardarRecetaDesde(c, otra.ID, api.Receta(receta), api.RecetaVacia().Huella())
	return err
}

// ---- La cifrada ----

// galeriaDeLaBoveda es la del índice que había al pedirla, más lo subido desde el editor, que el
// índice aún no tiene por qué saber.
type galeriaDeLaBoveda struct {
	a     *App
	g     *galeriacifrada.Galeria
	fotos []galeriacifrada.Foto
	otras *otrasFotos
	fecha func(time.Time) string
}

func (g galeriaDeLaBoveda) hallar(id string) (galeriacifrada.Foto, error) {
	es := func(f galeriacifrada.Foto) bool { return f.Fichero.ID == id }
	if i := slices.IndexFunc(g.fotos, es); i >= 0 {
		return g.fotos[i], nil
	}
	if f, hay := g.otras.subida(es); hay {
		return f, nil
	}
	return galeriacifrada.Foto{}, errSinFoto
}

func (g galeriaDeLaBoveda) abrir(vida context.Context, id string) (*image.NRGBA, error) {
	f, err := g.hallar(id)
	if err != nil {
		return nil, err
	}
	c, fin := context.WithTimeout(vida, PlazoSubida(f.Fichero.SizeBytes))
	defer fin()
	img, _, err := previaCifrada(c, g.g, f.Fichero)
	return img, siEsta(err)
}

// una: editar una cifrada guarda otra versión de ella, así que no hay pasos que copiar.
func (g galeriaDeLaBoveda) una(_ context.Context, id string) (api.Photo, []api.PasoReceta, error) {
	f, err := g.hallar(id)
	return FotoDeLinea(f), nil, err
}

func (g galeriaDeLaBoveda) pagina(_ context.Context, _ *api.Photos, texto, cursor string) (paginaDeFotos, error) {
	const cuantas = 100
	var todas []api.Photo
	for _, f := range galeriacifrada.Buscar(g.fotos, texto, g.fecha) {
		if p := FotoDeLinea(f); f.Fichero.SizeBytes <= render.MaxOriginal && !p.EsVideo() {
			todas = append(todas, p)
		}
	}
	desde, _ := strconv.Atoi(cursor)
	hasta := min(len(todas), desde+cuantas)
	p := paginaDeFotos{fotos: todas[min(desde, hasta):hasta]}
	if hasta < len(todas) {
		p.siguiente = strconv.Itoa(hasta)
	}
	return p, nil
}

func (g galeriaDeLaBoveda) subir(vida context.Context, ruta string) (string, error) {
	s, _, err := g.a.subirFichero(vida, nil, ruta)
	if err != nil {
		return "", &noSubida{filepath.Base(ruta), err}
	}
	g.otras.apuntarSubida(galeriacifrada.Foto{Fichero: api.File{ID: s.ID, Name: s.Nombre}})
	return s.ID, nil
}

func (g galeriaDeLaBoveda) otraCon(vida context.Context, foto api.Photo, receta model.Receta) error {
	esta, err := g.hallar(enLaReceta(foto.ID))
	if err != nil {
		return err
	}
	c, fin := context.WithTimeout(vida, 2*PlazoSubida(esta.Fichero.SizeBytes))
	defer fin()
	nueva, err := g.g.OtraCon(c, esta, receta)
	if err != nil {
		return err
	}
	g.otras.apuntarSubida(galeriacifrada.Foto{Fichero: nueva})
	return nil
}

// galeriaDelEditor es la de la foto que se edita. En el hilo de la interfaz.
func (a *App) galeriaDelEditor(e *estadoEditor) galeriaDelEditor {
	if e.cifrada == nil {
		return galeriaDelServicio{a}
	}
	locale := a.v.T.Locale()
	return galeriaDeLaBoveda{
		a: a, g: a.cif.galeria, fotos: slices.Clone(a.cif.indice.Fotos), otras: e.otras,
		fecha: func(t time.Time) string { return i18n.FormatMonthYear(locale, t) },
	}
}

// enLaReceta es el identificador con que va una foto en ella; en la galería, el de una cifrada
// lleva un prefijo.
func enLaReceta(id string) string { return strings.TrimPrefix(id, prefijoCifrada) }
