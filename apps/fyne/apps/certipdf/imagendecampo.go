// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	photorender "git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

/*
Los campos de imagen (`imagenElegida.ts`, `ImagenDeCampo.tsx` de la web): un botón que, al
pulsarlo, deja elegir una imagen del equipo. Se ve encajada como quedará, y se guarda con lo
demás que se haya escrito.
*/

// imagenDeCampo es la elegida para un campo: lo que se manda y cómo se ve, ya derecha.
type imagenDeCampo struct {
	datos []byte
	vista image.Image
}

// ladoDeFoto es a lo más que llega el lado de una imagen que hay que reducir para que quepa.
const ladoDeFoto = 2048

// leerImagenDeCampo la deja tal cual si cabe en lo que admite el motor y, si no, más pequeña:
// la foto de un móvil no cabe.
func leerImagenDeCampo(datos []byte) (*imagenDeCampo, error) {
	defer miniatura.Turno()()
	img, err := miniatura.Decodificar(datos)
	if err != nil {
		return nil, err
	}
	md, _ := exif.Leer(datos)
	img = photorender.Orientar(img, model.OrientacionDe(int(md.Orientacion)))
	if len(datos) <= motor.MaxOperationFileBytes {
		return &imagenDeCampo{datos, img}, nil
	}
	for lado := ladoDeFoto; lado > 256; lado = lado * 3 / 4 {
		chica := miniatura.Reducir(img, lado)
		var b bytes.Buffer
		if chica.Opaque() {
			err = jpeg.Encode(&b, chica, &jpeg.Options{Quality: miniatura.CalidadJPEG})
		} else {
			err = png.Encode(&b, chica)
		}
		if err != nil {
			return nil, err
		}
		if b.Len() <= motor.MaxOperationFileBytes {
			return &imagenDeCampo{b.Bytes(), chica}, nil
		}
	}
	return nil, errors.New("certipdf: la imagen no cabe")
}

func todosSusSitios(x Campo) []SitioDeCampo { return slices.Concat(x.Sitios, x.Ocultos) }

// deImagen es un botón que, al pulsarlo, deja elegir una imagen y la enseña.
func deImagen(x Campo) bool {
	return slices.ContainsFunc(todosSusSitios(x), func(s SitioDeCampo) bool { return s.Imagen != nil })
}

// traeImagen dice si el documento ya trae la suya.
func traeImagen(x Campo) bool {
	return slices.ContainsFunc(todosSusSitios(x), func(s SitioDeCampo) bool { return s.Imagen != nil && s.Imagen.Hay })
}

// hayImagen dice si el campo la enseña ahora: la elegida o la del documento.
func (r *relleno) hayImagen(x Campo) bool {
	if im, puesta := r.imagenes[x.Nombre]; puesta {
		return im != nil
	}
	return traeImagen(x)
}

// ponerImagen pone la elegida; nil, le quita la que tenga.
func (r *relleno) ponerImagen(x Campo, im *imagenDeCampo) {
	if r.sigue != nil {
		r.sigue.ponerImagen(x, im)
		return
	}
	r.imagenes[x.Nombre] = im
	if im == nil && !traeImagen(x) {
		delete(r.imagenes, x.Nombre)
	}
	if r.rechazo != nil && r.rechazo.Campo == x.Nombre {
		r.rechazo = nil
	}
	r.avisar(x.Nombre)
}

// elegirImagenDe pide la de un campo y la enseña en él, aún sin guardar.
func (p *Pantalla) elegirImagenDe(x Campo) {
	doc := p.doc
	elegirImagen(p.t("pdf.fields.pickImage"), func(datos []byte) {
		go func() {
			im, err := leerImagenDeCampo(datos)
			fyne.Do(func() {
				switch {
				case p.doc != doc: // se ha abierto otro
				case err != nil:
					p.panel.respuestas().rechazar(&CampoRechazado{Campo: x.Nombre, Aviso: p.t("insert.msg.imageReadFailed")})
				default:
					p.panel.respuestas().ponerImagen(x, im)
				}
			})
		}()
	})
}

// dibujarImagen pone la elegida en su hueco, como quedará al guardar.
func (z *campoHoja) dibujarImagen(c *fyne.Container, tam fyne.Size, borde float32) {
	im := z.r.imagenes[z.x.Nombre]
	if im == nil {
		return
	}
	b := im.vista.Bounds()
	zoom := float32(z.h.zoom)
	// Los puntos del motor van desde abajo, y `c` ya está metido un borde.
	en := func(q [4]float64) (fyne.Position, fyne.Size) {
		x0, y0, x1, y1 := float32(q[0])*zoom, float32(q[1])*zoom, float32(q[2])*zoom, float32(q[3])*zoom
		return fyne.NewPos(x0, tam.Height-y1), fyne.NewSize(x1-x0, y1-y0)
	}
	desde, hueco := en(z.s.Imagen.En)
	pos, mide := en(z.s.Imagen.Caja(float64(b.Dx()), float64(b.Dy())))
	foto := canvas.NewImageFromImage(im.vista)
	foto.Move(pos.Subtract(desde))
	foto.Resize(mide)
	recorte := container.NewClip(container.NewWithoutLayout(foto))
	recorte.Move(desde.SubtractXY(borde, borde))
	recorte.Resize(hueco)
	c.Add(recorte)
}

// iconoDeImagen es el de un campo de imagen vacío.
func (z *campoHoja) iconoDeImagen(v tema.Variante) fyne.CanvasObject {
	c := z.h.cajaVista(z.s.Rect)
	ancho, alto := float32(c.Ancho*z.h.zoom), float32(c.Alto*z.h.zoom)
	lado := min(float32(24*z.h.zoom), 0.6*min(ancho, alto))
	d := iconos.Trazo(iconos.Imagen, lado, "accent-text", sobreElPapel(z.h.papel, v))
	d.Colocar((ancho-lado)/2, (alto-lado)/2, lado)
	return container.NewWithoutLayout(d.Objeto())
}

// campoDeImagen es el del panel: elegirla, verla y quitarla.
func (c *panelCampos) campoDeImagen(x Campo, ancho float32) (fyne.CanvasObject, func(string)) {
	r := c.l.respuestas()
	caja := container.New(ui.Columna{})
	ayuda, avisar := c.ayuda(x, ancho, func(bool) {})
	pintar := func(string) {
		caja.Objects = nil
		if im := r.imagenes[x.Nombre]; im != nil {
			foto := canvas.NewImageFromImage(im.vista)
			foto.FillMode = canvas.ImageFillContain
			foto.SetMinSize(fyne.NewSize(ancho, tema.Espacio(16)))
			caja.Add(container.New(ui.Margen{Abj: tema.Espacio(1)}, foto))
		}
		botones := []*Accion{botonPanel(c.t("pdf.fields.pickImage"), tema.TextoXS, tema.Espacio(1), func() {
			if p := c.l.pant; p != nil && !c.l.trabajando() {
				p.elegirImagenDe(x)
			}
		})}
		if r.hayImagen(x) {
			botones = append(botones, botonPanel(c.t("image.remove"), tema.TextoXS, tema.Espacio(1), func() { r.ponerImagen(x, nil) }))
		}
		for _, b := range botones {
			b.Inerte = x.SoloLectura
		}
		caja.Add(repartirFila(botones, 0, ancho, tema.Espacio(2)))
		avisar()
	}
	pintar("")
	return container.New(ui.Columna{}, caja, ayuda), func(string) {
		pintar("")
		c.vista.Refresh()
	}
}
