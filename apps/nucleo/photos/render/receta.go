// SPDX-License-Identifier: Apache-2.0
package render

import (
	"context"
	"image"
	"image/draw"
	"math"
	"slices"

	"golang.org/x/image/math/f64"

	xdraw "golang.org/x/image/draw"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// AplicarReceta produce la imagen que describe la receta. ES EL MISMO CÁLCULO que hace el
// navegador (`editor/capas.ts`): si difieren, lo que se descarga no es lo que se vio.
//
// Primero el retoque, sobre la foto tal como vino; luego la geometría; y al final las
// capas. Dentro de cada familia, en el orden de la receta. Las capas que solo miran su
// píxel se acumulan en UNA pasada, recortando a 0..1 solo al terminar; las que miran
// alrededor empiezan otra.
//
// Con `ctx` cancelado lo deja a medias entre un paso y otro: quien llama mira ctx.Err(). El
// servicio procesa las fotos de una en una, y una exportación abandonada seguía ocupándolo.
func AplicarReceta(ctx context.Context, src image.Image, r domain.Receta) image.Image {
	return otrasDe(ctx).aplicar(ctx, src, r, Previa{})
}

// parada dice, con un error, que ya no hace falta seguir: el Err de un contexto.
type parada func() error

// sinParar es la de quien pinta para la pantalla, que es rápido y siempre quiere el final.
func sinParar() error { return nil }

// Fuente es la foto retocada y con su geometría, sin las capas: lo que no cambia mientras
// se mueve un deslizador. Sin pasos de esos es la misma imagen.
func Fuente(src image.Image, r domain.Receta, de Previa) image.Image {
	return conFuente(sinParar, src, r, de)
}

func conFuente(parar parada, src image.Image, r domain.Receta, de Previa) image.Image {
	img := src
	if slices.ContainsFunc(r.Pasos, func(p domain.Paso) bool { return p.EsDeRetoque() && !p.Oculto }) {
		img = retocar(parar, propia(img, false), r)
	}
	return geometria(parar, img, r, de)
}

// Capas pinta las capas de la receta sobre `fuente`, que puede ser una copia reducida de lo
// que dio [Fuente]; `origen` es el tamaño de la foto de partida. Las que llevan otra foto no se
// pintan: para eso hay que saber de dónde salen ([Avance]).
func Capas(fuente image.Image, r domain.Receta, origen image.Point) image.Image {
	return conCapas(sinParar, enMemoria(), nil, fuente, r, origen, false)
}

// conCapas pinta sobre `fuente` misma si es `nuestra`: en una foto de 24 Mpx cada copia son
// 96 MB, y el servicio tiene 512.
func conCapas(parar parada, lienzos *almacen, otras *Otras, fuente image.Image, r domain.Receta, origen image.Point, nuestra bool) image.Image {
	if !slices.ContainsFunc(r.Pasos, func(p domain.Paso) bool { return p.EsCapa() && !p.Oculto && opacidadDe(p) > 0 }) {
		return fuente
	}
	t := transformacionDe(origen.X, origen.Y, r).enTamanyo(fuente.Bounds().Dx())
	img := propia(fuente, nuestra)
	q := pintorDeFoto(parar, lienzos, otras, t, img.Rect)
	if r.MiraOriginal() {
		foto, soltar := lienzos.copia(img, img.Rect)
		defer soltar()
		q.foto = foto
	}
	q.lista(img, r.Pasos, false)
	return img
}

// propia es la imagen como NRGBA y en píxeles que se pueden cambiar: los suyos si ya son
// nuestros, y si no, una copia.
func propia(src image.Image, nuestra bool) *image.NRGBA {
	m := NRGBA(src)
	if nuestra {
		return m
	}
	switch s := src.(type) {
	case *image.NRGBA:
		if s == m {
			return copia(m)
		}
	case *image.RGBA:
		if len(m.Pix) > 0 && &s.Pix[0] == &m.Pix[0] {
			return copia(m)
		}
	}
	return m // de otro tipo, NRGBA ya la ha copiado
}

// NRGBA devuelve la imagen como NRGBA con origen en 0,0, copiándola si hace falta.
func NRGBA(src image.Image) *image.NRGBA {
	b := src.Bounds()
	switch m := src.(type) {
	case *image.NRGBA:
		if b.Min == (image.Point{}) {
			return m
		}
	case *image.RGBA:
		// Sin transparencia son los mismos bytes: enderezar no paga una conversión.
		if b.Min == (image.Point{}) && m.Opaque() {
			return &image.NRGBA{Pix: m.Pix, Stride: m.Stride, Rect: m.Rect}
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// recortar toma la fracción [x,y,ancho,alto] de la imagen, redondeada a píxel
// igual que el navegador (Math.round), y nunca menos de 1×1.
func recortar(src image.Image, x, y, ancho, alto float64) image.Image {
	b := src.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	sx := int(math.Round(x * w))
	sy := int(math.Round(y * h))
	sw := max(1, int(math.Round(ancho*w)))
	sh := max(1, int(math.Round(alto*h)))
	dst := image.NewNRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(dst, dst.Bounds(), src, image.Pt(b.Min.X+sx, b.Min.Y+sy), draw.Src)
	return dst
}

// CajaEnderezada es lo que queda de una foto de w×h al girarla `grados`: el mayor
// rectángulo de su misma proporción que cabe dentro sin enseñar las esquinas vacías. La
// misma cuenta que `cajaEnderezada` de `editor/transformacion.ts`, con los mismos casos
// (`apps/fyne/apps/photos/testdata/enderezar.json`).
func CajaEnderezada(w, h int, grados float64) (int, int) {
	if grados == 0 || w <= 0 || h <= 0 {
		return w, h
	}
	rad := math.Abs(grados) * math.Pi / 180
	fw, fh := float64(w), float64(h)
	k := math.Cos(rad) + math.Sin(rad)*max(fw/fh, fh/fw)
	// Hacia abajo: redondear hacia arriba dejaría una esquina vacía.
	return max(1, int(math.Floor(fw/k+1e-6))), max(1, int(math.Floor(fh/k+1e-6)))
}

// Enderezar gira la foto unos grados (en sentido horario, los positivos) y la recorta a
// [CajaEnderezada], sin ampliar nada. A 0 devuelve la misma imagen.
func Enderezar(src image.Image, grados float64) image.Image {
	if grados == 0 {
		return src
	}
	b := src.Bounds()
	ow, oh := CajaEnderezada(b.Dx(), b.Dy(), grados)
	sen, cos := math.Sincos(grados * math.Pi / 180)
	cx, cy := float64(b.Min.X)+float64(b.Dx())/2, float64(b.Min.Y)+float64(b.Dy())/2
	dst := image.NewRGBA(image.Rect(0, 0, ow, oh))
	xdraw.ApproxBiLinear.Transform(dst, f64.Aff3{
		cos, -sen, float64(ow)/2 - cos*cx + sen*cy,
		sen, cos, float64(oh)/2 - sen*cx - cos*cy,
	}, src, b, xdraw.Src, nil)
	return dst
}

// luminancia Rec.709, la misma que el navegador.
func luminancia(r, g, b float64) float64 { return 0.2126*r + 0.7152*g + 0.0722*b }

// a8 recorta a 0..1 y redondea a 8 bits (Math.round en el navegador).
func a8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(math.Round(v * 255))
}
