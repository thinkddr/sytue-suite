// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"context"
	"image"
	"reflect"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Avance se acuerda de cómo quedó la foto justo antes de la capa que se está cambiando: con
// diez capas, mover un mando de la última pinta una. Uno por foto y tamaño, y no es para usarlo
// desde varias gorutinas.
type Avance struct {
	// Otras son las fotos de las capas que llevan una; sin ellas, esas capas no se pintan.
	Otras  *Otras
	otras  int
	fuente image.Image
	origen image.Point
	// fijos son los pasos que no son capas, y tandas, lo demás, como estaban la última vez.
	fijos  []domain.Paso
	tandas []tanda
	// img es lo pintado con las `hecho` primeras.
	img   *image.NRGBA
	hecho int
	// pintado es lo que ya se ha pintado con pincel.
	pintado pinturas
}

// maxAvance son los píxeles de la pantalla más grande. Con la foto entera, que se pinta una vez
// para guardarla, serían 160 MB de más.
const maxAvance = 10 << 20

// Capas hace lo que [Capas], con los mismos píxeles, y pone también las otras fotos: las que
// falten, no.
func (a *Avance) Capas(fuente image.Image, r domain.Receta, origen image.Point) image.Image {
	return a.hasta(sinParar, fuente, r, origen)
}

// CapasHasta es lo mismo para quien puede dejarlo a medias. Cancelado, lo que devuelve no vale.
func (a *Avance) CapasHasta(ctx context.Context, fuente image.Image, r domain.Receta, origen image.Point) image.Image {
	img := a.hasta(ctx.Err, fuente, r, origen)
	if ctx.Err() != nil {
		*a = Avance{Otras: a.Otras}
	}
	return img
}

// hasta es [Avance.CapasHasta] con quien dice cuándo dejarlo.
//
//nolint:contextcheck // las otras fotos de un editor ya están en memoria: no hay espera que cancelar.
func (a *Avance) hasta(parar parada, fuente image.Image, r domain.Receta, origen image.Point) image.Image {
	b := fuente.Bounds()
	_ = a.Otras.preparar(context.Background(), r, sitioEn(transformacionDe(origen.X, origen.Y, r), b.Dx(), b.Dy())) // de un editor: ya están en memoria
	if b.Dx()*b.Dy() > maxAvance {
		return conCapas(parar, enMemoria(), a.Otras, fuente, r, origen, false)
	}
	r = r.Clonar() // para la próxima: quien la manda puede cambiarla
	tandas := tandasDe(r.Pasos)
	if len(tandas) == 0 {
		return fuente
	}
	var fijos []domain.Paso
	for _, p := range r.Pasos {
		if !p.EsCapa() {
			fijos = append(fijos, p)
		}
	}
	iguales := 0
	if a.fuente == fuente && a.origen == origen && a.otras == a.Otras.version() && reflect.DeepEqual(a.fijos, fijos) {
		for iguales < min(len(tandas), len(a.tandas)) && reflect.DeepEqual(tandas[iguales], a.tandas[iguales]) {
			iguales++
		}
	}
	q := pintorDeFoto(parar, enMemoria(), a.Otras, transformacionDe(origen.X, origen.Y, r).enTamanyo(fuente.Bounds().Dx()), fuente.Bounds())
	q.pinturas = &a.pintado
	if r.MiraOriginal() {
		q.foto = NRGBA(fuente)
	}
	var img *image.NRGBA
	desde := 0
	if a.img != nil && a.hecho <= iguales && (a.hecho == len(tandas) || q.parte(tandas[a.hecho])) {
		img, desde = copia(a.img), a.hecho
	} else {
		img, a.img, a.hecho = propia(fuente, false), nil, 0
	}
	q.tandas(img, tandas[desde:], false, func(i int) {
		if i += desde; i <= desde || i > iguales {
			return
		}
		if a.img == nil {
			a.img = image.NewNRGBA(img.Rect)
		}
		copy(a.img.Pix, img.Pix)
		a.hecho = i
	})
	a.fuente, a.origen, a.fijos, a.tandas, a.otras = fuente, origen, fijos, tandas, a.Otras.version()
	return img
}

// AvanceDeRetoque se acuerda de cómo quedó la foto antes del último retoque: con veinte manchas
// quitadas, quitar otra da una. Uno por foto, y no es para usarlo desde varias gorutinas.
type AvanceDeRetoque struct {
	foto *image.NRGBA
	// img es la foto con `pasos`, que son todos menos la última tanda.
	pasos []domain.Paso
	img   *image.NRGBA
}

// Foto es la de partida con su retoque, todavía sin geometría. Sin nada que darle es la misma.
func (a *AvanceDeRetoque) Foto(ctx context.Context, foto *image.NRGBA, r domain.Receta) *image.NRGBA {
	var pasos []domain.Paso
	for _, p := range r.Clonar().Pasos {
		if p.EsDeRetoque() && seVe(p) {
			pasos = append(pasos, p)
		}
	}
	if len(pasos) == 0 {
		return foto
	}
	// Las pinceladas seguidas de licuar son un solo campo: no se cortan por la mitad.
	ultima := len(pasos) - 1
	for ultima > 0 && pasos[ultima].Tipo == domain.PasoLicuar && pasos[ultima-1].Tipo == domain.PasoLicuar {
		ultima--
	}
	con := func(img *image.NRGBA, pasos []domain.Paso) *image.NRGBA {
		return retocar(ctx.Err, copia(img), domain.Receta{Version: 1, Pasos: pasos})
	}
	n := len(a.pasos)
	if a.foto != foto || n > ultima || !reflect.DeepEqual(a.pasos, pasos[:n]) || (n > 0 && a.pasos[n-1].Tipo == domain.PasoLicuar && pasos[n].Tipo == domain.PasoLicuar) {
		a.foto, a.img, n = foto, foto, 0
	}
	if n < ultima {
		a.img = con(a.img, pasos[n:ultima])
	}
	a.pasos = pasos[:ultima]
	if ctx.Err() != nil {
		a.foto = nil // lo que hay está a medias
	}
	return con(a.img, pasos[ultima:])
}
