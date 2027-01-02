// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mesa

import (
	"context"
	"image"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
)

// ladoDeZona es a lo que se mira la foto para rodear algo: con más, la línea no gana puntos.
const ladoDeZona = 1024

// Mascara es lo que coge la máscara de la última capa de la receta, que mira la foto como la dejan
// las de debajo.
func (m *Mesa) Mascara(ctx context.Context, id string, r domain.Receta, lado int) (*image.Alpha, error) {
	n := len(r.Pasos) - 1
	if n < 0 || r.Pasos[n].Mascara == nil {
		return nil, invalido("esa capa no tiene máscara")
	}
	k := r.Pasos[n].Mascara
	mira := r.MiraOriginal()
	r.Pasos = r.Pasos[:n:n]
	img, err := m.Pintar(ctx, id, r, lado)
	if err != nil {
		return nil, err
	}
	var foto *image.NRGBA
	if mira {
		sola := r
		sola.Pasos = slices.DeleteFunc(slices.Clone(r.Pasos), domain.Paso.EsCapa)
		if foto, err = m.Pintar(ctx, id, sola, lado); err != nil {
			return nil, err
		}
	}
	return render.Cobertura(img, foto, r, k, m.fotos[id].origen, m.otras), ctx.Err() //nolint:contextcheck // las otras fotos son las de la mesa: no hay a quién esperar
}

// Recorte es lo que se ve con una receta donde coge la máscara de la otra ([Mesa.Mascara]), sin lo que
// sobra alrededor: la forma de un pincel. Nil si no coge nada.
func (m *Mesa) Recorte(ctx context.Context, id string, r, coge domain.Receta, lado int) (*image.NRGBA, error) {
	k, err := m.Mascara(ctx, id, coge, lado)
	if err != nil {
		return nil, err
	}
	img, err := m.Pintar(ctx, id, r, lado)
	if err != nil {
		return nil, err
	}
	return puntas.Recortada(img, k), nil
}

// Contorno es la línea que rodea lo que coge esa máscara; false si no coge nada.
func (m *Mesa) Contorno(ctx context.Context, id string, r domain.Receta) (domain.Trazo, bool, error) {
	coge, err := m.Mascara(ctx, id, r, ladoDeZona)
	if err != nil {
		return domain.Trazo{}, false, err
	}
	z, hay := zona.Rodear(coge, zona.MaxPuntos)
	return z, hay, nil
}

// Los puntos de lo que sigue van en fracciones de la foto como se ve, ya recortada y girada.

// Sujeto es la línea de lo que más destaca.
func (m *Mesa) Sujeto(ctx context.Context, id string, r domain.Receta) (domain.Trazo, bool, error) {
	return m.rodeando(ctx, id, r, render.Sujeto)
}

// Objeto es la línea de lo que hay en una caja.
func (m *Mesa) Objeto(ctx context.Context, id string, r domain.Receta, de, a zona.Punto) (domain.Trazo, bool, error) {
	return m.rodeando(ctx, id, r, func(foto *image.NRGBA) *image.Alpha {
		en := func(p zona.Punto) image.Point {
			return image.Pt(int(p[0]*float64(foto.Rect.Dx())), int(p[1]*float64(foto.Rect.Dy())))
		}
		return render.Objeto(foto, image.Rectangle{Min: en(de), Max: en(a)}.Canon())
	})
}

// Pasada es la línea de lo que coge el pincel de seleccionar por ese camino.
func (m *Mesa) Pasada(ctx context.Context, id string, r domain.Receta, camino []zona.Punto, radio float64) (domain.Trazo, bool, error) {
	return m.rodeando(ctx, id, r, func(foto *image.NRGBA) *image.Alpha { return zona.Pasada(foto, camino, radio) })
}

func (m *Mesa) rodeando(ctx context.Context, id string, r domain.Receta, coger func(*image.NRGBA) *image.Alpha) (domain.Trazo, bool, error) {
	img, err := m.Pintar(ctx, id, r, ladoDeZona)
	if err != nil {
		return domain.Trazo{}, false, err
	}
	z, hay := zona.Rodear(coger(img), zona.MaxPuntos)
	return z, hay, ctx.Err()
}

// Iman es el camino por los bordes de la foto entre dos puntos.
func (m *Mesa) Iman(ctx context.Context, id string, r domain.Receta, de, a zona.Punto) ([]zona.Punto, error) {
	if clave := id + " " + r.Canonica(); m.iman == nil || m.imanDe != clave {
		img, err := m.Pintar(ctx, id, r, ladoDeZona)
		if err != nil {
			return nil, err
		}
		m.iman, m.imanDe = zona.NuevoIman(img), clave
	}
	return m.iman.Camino(de, a), nil
}
