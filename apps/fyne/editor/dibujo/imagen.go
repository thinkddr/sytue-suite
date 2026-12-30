// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"encoding/base64"
	"image"
	"image/draw"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/nucleo/externo"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Imagen decodifica un `data:` URL. Es el caso real: `Insertar.tsx` reescala la
// imagen en el cliente y la guarda como dataURL de menos de ~700 KiB dentro del propio
// modelo, así que la presentación se pinta entera sin pedir nada a la red.
//
// Una URL http(s) NO se descarga aquí: un widget que hace peticiones al pintar es un
// widget que se cuelga al pintar. Sale como marcador.
var imagenes = struct {
	mu sync.Mutex
	m  map[string]image.Image
}{m: map[string]image.Image{}}

func Imagen(src string) (image.Image, bool) {
	imagenes.mu.Lock()
	cached, ok := imagenes.m[src]
	imagenes.mu.Unlock()
	if ok {
		return cached, cached != nil
	}
	coma := strings.IndexByte(src, ',')
	if !strings.HasPrefix(src, "data:") || coma < 0 || !strings.Contains(src[:coma], ";base64") {
		return nil, false
	}
	datos, err := base64.StdEncoding.DecodeString(src[coma+1:])
	if err != nil {
		return nil, false
	}
	// Con la barrera común de tamaño (FYE-04): una imagen incrustada de 20000×20000
	// comprime a pocos KiB y pedía 1,6 GiB al pintarla.
	img, err := externo.Decodificar(datos)
	if err != nil {
		return nil, false
	}
	if _, yaRGBA := img.(*image.RGBA); !yaRGBA {
		b := img.Bounds()
		dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
		img = dst
	}
	imagenes.mu.Lock()
	if len(imagenes.m) > 256 {
		imagenes.m = map[string]image.Image{}
	}
	imagenes.m[src] = img
	imagenes.mu.Unlock()
	return img, true
}

// Corregida es la imagen con sus correcciones (escena.Correccion), que se guarda como las enteras.
func Corregida(src, tono string) (image.Image, bool) {
	img, ok := Imagen(src)
	c, corrige := escena.LeerCorreccion(tono)
	if !ok || !corrige {
		return img, ok
	}
	clave := src + "\x00" + c.String()
	imagenes.mu.Lock()
	hecha := imagenes.m[clave]
	imagenes.mu.Unlock()
	if hecha != nil {
		return hecha, true
	}
	n := c.Corregir(img)
	dst := image.NewRGBA(n.Bounds()) // el pintor sube los RGBA sin copiarlos píxel a píxel
	draw.Draw(dst, dst.Bounds(), n, image.Point{}, draw.Src)
	imagenes.mu.Lock()
	imagenes.m[clave] = dst
	imagenes.mu.Unlock()
	return dst, true
}

// PintarImagen es la imagen `src`, con sus correcciones, dentro de una caja de `tam` en `pos`: entera y centrada
// (`object-contain`), o el trozo que deja su recorte. `k` son los px pintados por px de la
// caja. nil si no se puede leer.
func PintarImagen(src, tono string, r *Recorte, pos fyne.Position, tam fyne.Size, k float32) fyne.CanvasObject {
	img, ok := Corregida(src, tono)
	if !ok {
		return nil
	}
	if r = r.Limpio(); r == nil {
		i := canvas.NewImageFromImage(img)
		i.FillMode = canvas.ImageFillContain
		i.Resize(tam)
		i.Move(pos)
		return i
	}
	b := img.Bounds()
	ventana, _ := Encuadre(float64(b.Dx()), float64(b.Dy()), float64(tam.Width/k), float64(tam.Height/k), r)
	i := canvas.NewImageFromImage(recortada(src+"\x00"+tono, img, *r))
	i.FillMode = canvas.ImageFillStretch
	i.Resize(fyne.NewSize(float32(ventana.W)*k, float32(ventana.H)*k))
	i.Move(pos.AddXY(float32(ventana.X)*k, float32(ventana.Y)*k))
	return i
}

// claveRecorte es una imagen con lo que se le quita por cada lado.
type claveRecorte struct {
	src string
	r   Recorte
}

var recortes = struct {
	mu sync.Mutex
	m  map[claveRecorte]image.Image
}{m: map[claveRecorte]image.Image{}}

// recortada es el trozo de la imagen que se ve, en un mapa suyo: el pintor de Fyne no
// mira el salto de fila de un `SubImage`. Se guarda, que un arrastre repinta en cada paso.
func recortada(src string, img image.Image, r Recorte) image.Image {
	clave := claveRecorte{src, r}
	recortes.mu.Lock()
	defer recortes.mu.Unlock()
	if hecha, ok := recortes.m[clave]; ok {
		return hecha
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	x0, y0 := int(Redondo(r.L*w)), int(Redondo(r.T*h))
	x1, y1 := max(x0+1, int(Redondo((1-r.R)*w))), max(y0+1, int(Redondo((1-r.B)*h)))
	trozo := image.NewRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	draw.Draw(trozo, trozo.Bounds(), img, b.Min.Add(image.Pt(x0, y0)), draw.Src)
	if len(recortes.m) > 64 {
		recortes.m = map[claveRecorte]image.Image{}
	}
	recortes.m[clave] = trozo
	return trozo
}
