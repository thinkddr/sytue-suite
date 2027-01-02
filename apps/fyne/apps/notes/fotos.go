// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"image/color"
	"slices"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// LAS FOTOS DE UNA NOTA. La de un teléfono tiene doce millones de puntos: descodificarla y
// reducirla al pintar dejaba la app parada en cada foto, y otra vez cada vez que la nota se
// guardaba. Aquí se lee su cabecera —con el tamaño ya se coloca el texto, que después no
// salta— y lo demás se hace aparte, una vez, a la medida a la que se ve.
//
// Y se pone DERECHA: un teléfono guarda la foto como la ve el sensor y apunta en el EXIF cómo
// girarla. El navegador lo hace solo; Go no.

const (
	// ladoFoto es el lado mayor de una foto dentro de una nota: lo que ocupa la nota más ancha
	// en una pantalla de dos puntos por píxel. El visor pide la entera.
	ladoFoto = 2048
	// puntosAlMomento es hasta dónde se descodifica en el acto: un icono o una captura pequeña
	// cuestan menos que un repintado.
	puntosAlMomento = 512 * 512
	// memoriaFotos es lo que se guarda por si se vuelve a pintar.
	memoriaFotos = 96 << 20
)

// fotoAdjunta es la imagen de un adjunto. Como image.Image dice su tamaño verdadero desde el
// principio; para enseñarla, ponerFoto.
type fotoAdjunta struct {
	de  Adjunto
	tam image.Point

	mu            sync.Mutex
	pedida, lista bool
	img           image.Image // nil si no se ha podido leer
	esperan       []func()
}

func (f *fotoAdjunta) Bounds() image.Rectangle { return image.Rectangle{Max: f.tam} }
func (f *fotoAdjunta) ColorModel() color.Model { return color.NRGBAModel }

// At es el punto de la foto reducida que cae ahí.
func (f *fotoAdjunta) At(x, y int) color.Color {
	img := f.reducida()
	if img == nil || !(image.Point{X: x, Y: y}).In(f.Bounds()) {
		return color.NRGBA{}
	}
	b := img.Bounds()
	return img.At(b.Min.X+x*b.Dx()/f.tam.X, b.Min.Y+y*b.Dy()/f.tam.Y)
}

// reducida es la que se enseña, o nil si no ha llegado o no se ha podido leer.
func (f *fotoAdjunta) reducida() image.Image {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.img
}

// leer la descodifica y avisa a quien la espera.
func (f *fotoAdjunta) leer() {
	img, _ := f.entera(ladoFoto)
	f.mu.Lock()
	f.img, f.lista = img, true
	esperan := f.esperan
	f.esperan = nil
	f.mu.Unlock()
	if len(esperan) > 0 {
		fyne.Do(func() {
			for _, avisar := range esperan {
				avisar()
			}
		})
	}
}

// entera la descodifica con ese lado como mucho; con 0, a su tamaño. Fuera del hilo de la interfaz.
func (f *fotoAdjunta) entera(lado int) (image.Image, error) {
	b, err := f.de.contenido()
	if err != nil {
		return nil, err
	}
	return leerFotoGrande(b, lado)
}

// alLlegar llama a `avisar` en el hilo de la interfaz cuando esté; false si ya está. Se lee al
// pintarla la primera vez: de un cuaderno largo solo se pinta lo que se ve.
func (f *fotoAdjunta) alLlegar(avisar func()) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.lista {
		return false
	}
	f.esperan = append(f.esperan, avisar)
	if !f.pedida {
		f.pedida = true
		go f.leer()
	}
	return true
}

// pesa es la memoria que ocupa, con el texto del que sale.
func (f *fotoAdjunta) pesa() int {
	an, al := miniatura.Dimensiones(f.tam.X, f.tam.Y, ladoFoto)
	return an*al*4 + len(f.de.DataURL)
}

// leerFotoGrande es leerFoto fuera del hilo de la interfaz: de una en una en todo el proceso, que
// varias a la vez no caben en un teléfono.
func leerFotoGrande(b []byte, lado int) (image.Image, error) {
	defer miniatura.Turno()()
	return leerFoto(b, lado)
}

// leerFoto descodifica una foto y la da derecha y con `lado` puntos de lado como mucho (0,
// entera).
func leerFoto(b []byte, lado int) (image.Image, error) {
	img, err := miniatura.Decodificar(b)
	if err != nil {
		return nil, err
	}
	if t := img.Bounds().Size(); lado > 0 && max(t.X, t.Y) > lado {
		img = miniatura.Reducir(img, lado)
	}
	return render.Orientar(img, orientacionDe(b)), nil
}

func orientacionDe(b []byte) model.Orientacion {
	m, _ := exif.Leer(b) // sin EXIF, derecha
	return model.OrientacionDe(int(m.Orientacion))
}

// memoria son las últimas fotos pedidas, de la más vieja a la más nueva. Una nota se vuelve a
// leer entera con cada cambio, y sin esto sus fotos se descodificarían otra vez.
var memoria struct {
	sync.Mutex
	fotos []*fotoAdjunta
}

// Las que se están viendo las tiene además la pantalla: esas se quedan.
func init() { sistema.AlSoltarMemoria(olvidarTodasLasFotos) }

// fotoDe es la foto de un adjunto, o nil si no es una imagen que se pueda enseñar.
func fotoDe(a Adjunto) *fotoAdjunta {
	memoria.Lock()
	defer memoria.Unlock()
	// Por lo que lleva dentro y no solo por su id, que lo pone quien escribió la nota.
	i := slices.IndexFunc(memoria.fotos, func(f *fotoAdjunta) bool { return f.de.ID == a.ID && f.de.DataURL == a.DataURL })
	var f *fotoAdjunta
	if i >= 0 {
		f = memoria.fotos[i]
		memoria.fotos = slices.Delete(memoria.fotos, i, i+1)
	} else {
		f = nuevaFoto(a)
	}
	memoria.fotos = append(memoria.fotos, f)
	total := 0
	for k, x := range slices.Backward(memoria.fotos) {
		if total += x.pesa(); total > memoriaFotos && x != f {
			memoria.fotos = slices.Delete(memoria.fotos, 0, k+1)
			break
		}
	}
	if f.tam == (image.Point{}) {
		return nil
	}
	return f
}

// nuevaFoto lee la cabecera y, si es pequeña, el resto. Sin tamaño, la que no se puede leer.
func nuevaFoto(a Adjunto) *fotoAdjunta {
	f := &fotoAdjunta{de: a}
	b, err := a.contenido()
	if err != nil {
		return f
	}
	cfg, _, err := miniatura.Cabecera(b)
	if err != nil || !miniatura.Cabe(cfg) {
		return f
	}
	f.tam = image.Pt(cfg.Width, cfg.Height)
	if orientacionDe(b).Transformacion().IntercambiaLados() {
		f.tam = image.Pt(cfg.Height, cfg.Width)
	}
	if cfg.Width*cfg.Height > puntosAlMomento {
		return f
	}
	if f.img, err = leerFoto(b, 0); err != nil {
		f.img, f.tam = nil, image.Point{} // la cabecera estaba bien y lo demás no
	}
	f.lista = true
	return f
}

// olvidarFotos suelta las de esos adjuntos.
func olvidarFotos(as ...Adjunto) {
	memoria.Lock()
	defer memoria.Unlock()
	memoria.fotos = slices.DeleteFunc(memoria.fotos, func(f *fotoAdjunta) bool {
		return slices.ContainsFunc(as, func(a Adjunto) bool { return a.ID == f.de.ID })
	})
}

// olvidarTodasLasFotos: al bloquear un cuaderno cifrado, al cambiar de cuaderno y al cerrar.
func olvidarTodasLasFotos() {
	memoria.Lock()
	memoria.fotos = nil
	memoria.Unlock()
}

// huecoFoto es lo que se ve mientras una foto llega, y si no se ha podido leer.
var huecoFoto = color.NRGBA{R: 128, G: 128, B: 128, A: 32}

// ponerFoto pone `img` en `im`, y dice si es otra que la que había. La de un adjunto que aún se
// está leyendo se cambia sola al llegar, si `im` no enseña ya otra cosa.
func ponerFoto(im *canvas.Image, img image.Image) (cambia bool) {
	f, ok := img.(*fotoAdjunta)
	if !ok {
		cambia = im.Image != img
		im.Image = img
		return cambia
	}
	hueco := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	hueco.Set(0, 0, huecoFoto)
	if f.alLlegar(func() {
		if lista := f.reducida(); lista != nil && im.Image == image.Image(hueco) {
			im.Image = lista
			im.Refresh()
		}
	}) {
		im.Image = hueco
		return true
	}
	lista := f.reducida()
	if lista == nil {
		lista = hueco
	}
	cambia = im.Image != lista
	im.Image = lista
	return cambia
}
