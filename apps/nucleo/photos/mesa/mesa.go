// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package mesa es el motor de Photos para quien edita: guarda las fotos con las que trabaja y
// las pinta con una receta, al tamaño que se le pida. Es lo que hay detrás de
// `cmd/photos-wasm`; no sabe nada de JavaScript, y así se prueba como cualquier otro paquete.
package mesa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/formula"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
	"git.sytue.eu/sytue/one/apps/nucleo/reescalar"
)

// MaxLado es el de una foto en la mesa. El navegador trabaja con una previa de 2048 px; esto
// solo impide que un tamaño inventado pida gigas.
const MaxLado = 16384

// maxFotos son las que se guardan a la vez: la fuente, las de quien compara o une, y las que
// llevan sus capas.
const maxFotos = 16 + domain.MaxFotos

// DeOtra va delante del identificador de una foto de la galería que lleva una capa: las de la
// mesa se llaman como quiera el editor.
const DeOtra = "otra:"

type foto struct {
	img    *image.NRGBA
	origen image.Point
	// chicas son las copias reducidas: mientras se arrastra un mando se piden las mismas, la
	// del lienzo y la del histograma.
	chicas map[image.Point]*image.NRGBA
	// avances son lo que ya está pintado, en cada tamaño.
	avances map[image.Point]*render.Avance
	retoque render.AvanceDeRetoque
}

const maxChicas = 3

// maxCasillas son las de una malla que se enseña.
const maxCasillas = 200

// Mesa guarda las fotos. No es para usarla desde varias gorutinas: en el navegador hay una.
type Mesa struct {
	fotos map[string]*foto
	otras *render.Otras
	// iman es el del lazo magnético, de la foto y la receta que dice imanDe.
	iman   *zona.Iman
	imanDe string
}

// Nueva es una mesa vacía.
func Nueva() *Mesa {
	m := &Mesa{fotos: map[string]*foto{}}
	m.otras = render.OtrasDeEditar(func(_ context.Context, id string) (render.Original, error) {
		if f := m.fotos[DeOtra+id]; f != nil {
			return render.Original{Imagen: f.img}, nil
		}
		return render.Original{}, domain.ErrNotFound
	})
	return m
}

func invalido(que string) error { return fmt.Errorf("%w: %s", domain.ErrInvalidInput, que) }

// Poner guarda una foto, en RGBA sin premultiplicar. `origen` es el tamaño de la foto de
// partida: el de los píxeles, si aún no lleva geometría.
func (m *Mesa) Poner(id string, pix []byte, w, h int, origen image.Point) error {
	if w < 1 || h < 1 || w > MaxLado || h > MaxLado || len(pix) != 4*w*h {
		return invalido("esos píxeles no son una foto")
	}
	if origen.X < 1 || origen.Y < 1 || origen.X > MaxLado || origen.Y > MaxLado {
		return invalido("la foto de partida no tiene tamaño")
	}
	if _, hay := m.fotos[id]; !hay && len(m.fotos) >= maxFotos {
		return invalido("demasiadas fotos en la mesa")
	}
	m.fotos[id] = &foto{
		img:    &image.NRGBA{Pix: pix, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)},
		origen: origen,
		chicas: map[image.Point]*image.NRGBA{}, avances: map[image.Point]*render.Avance{},
	}
	m.cambiaOtra(id)
	return nil
}

func (m *Mesa) cambiaOtra(id string) {
	m.iman, m.imanDe = nil, ""
	if strings.HasPrefix(id, DeOtra) {
		m.otras.Olvidar()
	}
}

// Quitar la olvida.
func (m *Mesa) Quitar(id string) {
	delete(m.fotos, id)
	m.cambiaOtra(id)
}

// Receta lee y comprueba la que manda el editor.
func Receta(crudo []byte) (r domain.Receta, err error) {
	if err := json.Unmarshal(crudo, &r); err != nil {
		return r, invalido("la receta no se entiende")
	}
	return r, r.Valida()
}

// Paso lee y comprueba una capa suelta.
func Paso(crudo []byte) (p domain.Paso, err error) {
	if err := json.Unmarshal(crudo, &p); err != nil {
		return p, invalido("la capa no se entiende")
	}
	return p, p.Valida()
}

// Punta lee y comprueba la de un pincel.
func Punta(crudo []byte) (p domain.Punta, err error) {
	if err := json.Unmarshal(crudo, &p); err != nil {
		return p, invalido("el pincel no se entiende")
	}
	return p, p.Valida()
}

// en es la foto, reducida a `lado` como mucho; con cero, tal cual.
func (m *Mesa) en(id string, lado int) (*foto, *image.NRGBA, error) {
	f := m.fotos[id]
	if f == nil {
		return nil, nil, invalido("esa foto no está en la mesa")
	}
	w, h := f.img.Rect.Dx(), f.img.Rect.Dy()
	k := float64(lado) / float64(max(w, h))
	if lado <= 0 || k >= 1 {
		return f, f.img, nil
	}
	c := image.Pt(max(1, int(math.Round(float64(w)*k))), max(1, int(math.Round(float64(h)*k))))
	chica := f.chicas[c]
	if chica == nil {
		if len(f.chicas) >= maxChicas {
			clear(f.chicas)
		}
		chica = image.NewNRGBA(image.Rectangle{Max: c})
		reescalar.Bilineal(chica, f.img, f.img.Rect)
		f.chicas[c] = chica
	}
	return f, chica, nil
}

// Pintar pone las capas de la receta sobre la foto, que ya lleva su geometría y su retoque.
func (m *Mesa) Pintar(ctx context.Context, id string, r domain.Receta, lado int) (*image.NRGBA, error) {
	f, img, err := m.en(id, lado)
	if err != nil {
		return nil, err
	}
	a := f.avances[img.Rect.Size()]
	if a == nil {
		if len(f.avances) > maxChicas {
			clear(f.avances)
		}
		a = &render.Avance{Otras: m.otras}
		f.avances[img.Rect.Size()] = a
	}
	return render.NRGBA(a.Capas(img, r, f.origen)), ctx.Err() //nolint:contextcheck // las otras fotos son las de la mesa: no hay a quién esperar
}

// Retocar es la foto de partida con el retoque de la receta, todavía sin geometría.
func (m *Mesa) Retocar(ctx context.Context, id string, r domain.Receta) (*image.NRGBA, error) {
	f, img, err := m.en(id, 0)
	if err != nil {
		return nil, err
	}
	return f.retoque.Foto(ctx, img, r), ctx.Err()
}

// Encuadrar es la foto, que ya lleva su retoque, con los pasos de geometría de la receta. `origen` es lo
// que mide la de verdad, y `lado`, hasta qué largo hace falta; con cero, entera.
func (m *Mesa) Encuadrar(ctx context.Context, id string, r domain.Receta, origen image.Point, lado int) (*image.NRGBA, error) {
	_, img, err := m.en(id, 0)
	if err != nil {
		return nil, err
	}
	if origen.X < 1 || origen.Y < 1 || lado < 0 || lado > MaxLado {
		return nil, invalido("esa foto no tiene tamaño")
	}
	sola := domain.Receta{Version: r.Version, Pasos: slices.DeleteFunc(slices.Clone(r.Pasos), func(p domain.Paso) bool { return !p.EsDeGeometria() })}
	return render.NRGBA(render.Fuente(img, sola, render.Previa{Origen: origen, Lado: lado})), ctx.Err()
}

// Visible es la parte del marco que no es transparente con esa receta, en los píxeles que tiene sobre
// una foto que mide `foto`.
func (m *Mesa) Visible(ctx context.Context, id string, r domain.Receta, foto image.Point) (image.Rectangle, error) {
	img, err := m.Pintar(ctx, id, r, 0)
	if err != nil {
		return image.Rectangle{}, err
	}
	return encuadrar.Visible(img, encuadrar.Medidas(r, foto)), ctx.Err()
}

// DeFrente es la vista que edita una capa de proyección, con lo que hay debajo de ella, que es `r`, y lo
// que mide entera; con `lado`, reducida hasta él.
func (m *Mesa) DeFrente(ctx context.Context, id string, r domain.Receta, p domain.Paso, lado int) (*image.NRGBA, image.Point, error) {
	if p.Tipo != domain.PasoProyeccion {
		return nil, image.Point{}, invalido("esa capa no es una vista")
	}
	debajo, err := m.Pintar(ctx, id, r, 0)
	if err != nil {
		return nil, image.Point{}, err
	}
	img, mide, vale := render.DeFrente(debajo, r, p, m.fotos[id].origen, lado)
	if !vale {
		return nil, mide, invalido("eso no se puede ver de frente")
	}
	return img, mide, ctx.Err()
}

// Malla es la de los pasos de licuar de una receta, con esas casillas en el lado largo.
func (m *Mesa) Malla(id string, r domain.Receta, casillas int) (render.Malla, error) {
	_, img, err := m.en(id, ladoDeZona)
	if err != nil {
		return render.Malla{}, err
	}
	if casillas < 1 || casillas > maxCasillas {
		return render.Malla{}, invalido("esa malla no tiene sentido")
	}
	return render.MallaDe(img, r.Pasos, casillas), nil
}

// Espectro son las ondas que hay en la foto con esas capas, y cuántas caben de lado a lado de la
// imagen (véase [render.Encuadre.Ondas]).
func (m *Mesa) Espectro(ctx context.Context, id string, r domain.Receta, lado int) (*image.NRGBA, float64, error) {
	img, err := m.Pintar(ctx, id, r, lado)
	if err != nil {
		return nil, 0, err
	}
	return render.Espectro(img), render.EncuadreDe(m.fotos[id].origen, r).Ondas(img.Rect.Dx()), ctx.Err()
}

// RevisarFormula dice dónde está mal la de un paso, contando desde uno; con ceros, está bien.
func RevisarFormula(p domain.Paso) (linea, columna int) {
	_, err := render.LeerFormula(p)
	var mal *formula.Error
	if errors.As(err, &mal) {
		return mal.Linea, mal.Columna
	}
	return 0, 0
}
