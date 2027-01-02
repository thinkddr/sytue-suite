// SPDX-License-Identifier: Apache-2.0
package render

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"slices"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// MaxOriginal is the retained compressed-source limit already used by Photos.
const (
	MaxOriginal        = 96 << 20
	CalidadExportacion = 92
)

// Imagen applies the existing EXIF and ordered recipe to a guarded decode.
// Callers hold miniatura's shared turn throughout load, processing and encoding.
// Other photos in the recipe come from [ConFotos].
func Imagen(ctx context.Context, raw []byte, orientation model.Orientacion, recipe model.Receta) (image.Image, error) {
	return deOriginal(ctx, Original{Bytes: raw, Orientacion: orientation}, recipe, 0)
}

// deOriginal is the image of an original shown at `side` pixels at most; 0 keeps every pixel.
func deOriginal(ctx context.Context, original Original, recipe model.Receta, side int) (image.Image, error) {
	otras := otrasDe(ctx)
	defer otras.cerrar()
	return otras.pintar(ctx, original, recipe, func(int, int) int { return side })
}

// reducidaPara es la foto al tamaño justo para que, con la receta aplicada, el marco mida
// `lado`. Es lo mismo que hace la previa del editor, y las capas cuestan por píxel: sobre los
// 24 Mpx del original, una miniatura con claridad pedía 640 MB. Con solo geometría no toca
// nada: girar y luego reducir sale más nítido. El lienzo ya se reduce solo ([geometria]).
func reducidaPara(src image.Image, r model.Receta, lado int) image.Image {
	if lado <= 0 || !slices.ContainsFunc(r.Pasos, func(p model.Paso) bool { return !p.EsDeGeometria() && !p.Oculto }) {
		return src
	}
	b := src.Bounds()
	hace := haceFalta(b.Size(), r, lado)
	if hace >= max(b.Dx(), b.Dy()) {
		return src
	}
	return reducirA(src, hace)
}

// reducirA deja la imagen en ese largo como mucho.
func reducirA(src image.Image, largo int) image.Image {
	b := src.Bounds()
	w, h := miniatura.Dimensiones(b.Dx(), b.Dy(), largo)
	return reducirEn(src, w, h)
}

// reducirEn la deja de ese tamaño justo.
func reducirEn(src image.Image, w, h int) image.Image {
	b := src.Bounds()
	if w == b.Dx() && h == b.Dy() {
		return src
	}
	// Transform y no Scale (miniatura.Reducir): Scale guarda una tabla de 32 bytes por cada
	// columna de salida y fila de entrada, 760 MB si la foto se reduce poco.
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	kx, ky := float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy())
	xdraw.BiLinear.Transform(dst, f64.Aff3{kx, 0, -kx * float64(b.Min.X), 0, ky, -ky * float64(b.Min.Y)}, src, b, xdraw.Src, nil)
	return dst
}

// Exportar waits before loading one owned private source buffer, then clears it.
// It never writes an original, recipe or retained derivative.
func Exportar(ctx context.Context, out io.Writer, load func(context.Context) ([]byte, error), orientation model.Orientacion, recipe model.Receta, format string) error {
	if err := recipe.Valida(); err != nil {
		return err
	}
	release, err := miniatura.TurnoConContexto(ctx)
	if err != nil {
		return err
	}
	defer release()
	img, err := deOriginal(ctx, Original{Cargar: load, Orientacion: orientation}, recipe, 0)
	if err != nil {
		return err
	}
	if ppp := recipe.PPP(); ppp > 0 {
		// Se dicen al principio del fichero: hay que tenerlo entero para ponerlos.
		var entero bytes.Buffer
		if err = codificar(&entero, img, format); err == nil {
			_, err = out.Write(ConPPP(entero.Bytes(), ppp))
		}
	} else {
		err = codificar(out, img, format)
	}
	if err != nil {
		return fmt.Errorf("photos: encode export: %w", err)
	}
	return ctx.Err()
}

func codificar(out io.Writer, img image.Image, format string) error {
	if format == "png" {
		return png.Encode(out, img)
	}
	return jpeg.Encode(out, AplanarSobreBlanco(img), &jpeg.Options{Quality: CalidadExportacion})
}

// AplanarSobreBlanco preserves the Photos JPEG background and transparency rule.
func AplanarSobreBlanco(src image.Image) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Over)
	return dst
}
