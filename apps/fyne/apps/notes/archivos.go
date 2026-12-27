// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"cmp"
	"image"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// ARCHIVOS DEL CUADERNO (ArchivosDelCuaderno.tsx): lo adjunto a todas sus notas en un sitio, de
// la nota más reciente a la más antigua. Solo lee lo que ya hay en memoria: de un cuaderno
// cifrado, lo descifrado, y al bloquearlo se cierra con los demás diálogos.

const (
	// altoMiniatura es el `h-28` de cada archivo, y ladoMiniatura lo que se guarda de la
	// imagen: el doble de lo que se ve, para las pantallas densas.
	altoMiniatura = 28 * 0.25 * tema.Rem
	ladoMiniatura = 480
)

// archivoDeNota es un adjunto con la nota en la que está.
type archivoDeNota struct {
	adjunto Adjunto
	nota    Nota
	imagen  bool
}

// archivosDe son los adjuntos de `notas`.
func archivosDe(notas []Nota) []archivoDeNota {
	orden := slices.SortedStableFunc(slices.Values(notas), func(a, b Nota) int { return b.Crudo.UpdatedAt.Compare(a.Crudo.UpdatedAt) })
	var out []archivoDeNota
	for _, n := range orden {
		for _, a := range n.Adjuntos {
			out = append(out, archivoDeNota{adjunto: a, nota: n, imagen: esImagenEnLinea(a)})
		}
	}
	return out
}

// imagenDe es la imagen de un adjunto, o nil si no se puede leer.
func imagenDe(a Adjunto) image.Image {
	b, err := a.contenido()
	if err != nil {
		return nil
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return im
}

// miniaturaDe es la imagen a lo que se enseña: un cuaderno puede tener cientos, y enteras no
// caben en memoria.
func miniaturaDe(a Adjunto) image.Image {
	im := imagenDe(a)
	if im == nil {
		return nil
	}
	t := im.Bounds().Size()
	f := float64(ladoMiniatura) / float64(max(t.X, t.Y, 1))
	if f >= 1 {
		return im
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(int(float64(t.X)*f), 1), max(int(float64(t.Y)*f), 1)))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, im.Bounds(), xdraw.Src, nil)
	return dst
}

// dialogoArchivos los enseña, todos, solo las imágenes o solo lo demás.
func (p *Pantalla) dialogoArchivos() {
	v, t := p.variante(), p.tr.T
	todos := archivosDe(p.notas)
	if len(todos) == 0 {
		vacio := ui.NuevoVacio(t("files.empty", nil), t("files.emptyHint", nil))
		vacio.Compacto, vacio.Glifo = true, Dibujo(FicheroD, 32, "text-subtle", v)
		p.mostrar(ui.NuevoDialogo(t("notebook.files", nil), vacio).Con(ui.DialogoSM, nil))
		return
	}
	lista := container.New(ui.Columna{})
	var d *ui.Dialogo
	cerrado := false
	hechas := map[string]image.Image{}
	pintar := func(cuales int) {
		vistos := slices.DeleteFunc(slices.Clone(todos), func(x archivoDeNota) bool {
			return cuales == 1 && !x.imagen || cuales == 2 && x.imagen
		})
		lista.Objects = nil
		if len(vistos) == 0 {
			lista.Objects = []fyne.CanvasObject{fraseVacia(t("find.none", nil), v)}
			lista.Refresh()
			d.Refresh()
			return
		}
		var imagenes []imagenDeVisor
		cajas := make([]fyne.CanvasObject, len(vistos))
		var faltan []miniaturaPendiente
		for i, x := range vistos {
			var im *canvas.Image
			var ampliar func()
			if x.imagen {
				im = canvas.NewImageFromImage(hechas[x.adjunto.ID])
				im.FillMode, im.ScaleMode = canvas.ImageFillCover, canvas.ImageScaleSmooth
				if im.Image == nil {
					im.Hide() // sin imagen no se puede pintar; mientras, el glifo de debajo
					faltan = append(faltan, miniaturaPendiente{x.adjunto, im})
				}
				k := len(imagenes)
				imagenes = append(imagenes, imagenDeVisor{
					img: func() image.Image { return imagenDe(x.adjunto) }, alt: x.adjunto.Name, adjunto: new(x.adjunto),
				})
				ampliar = func() { p.verImagenes(imagenes, k) }
			}
			cajas[i] = p.cajaArchivo(x, im, ampliar, func() { d.AlCerrar(); p.llegarA(x.nota.ID); p.abrirNota(x.nota.ID) }, v)
		}
		columnas := 3
		if p.anchoVentana() < ui.CorteSM {
			columnas = 2
		}
		lista.Objects = []fyne.CanvasObject{container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(3)}, cajas...)}
		lista.Refresh()
		d.Refresh()
		p.traerMiniaturas(faltan, hechas, &cerrado)
	}
	filtro := ui.NuevoSegmentado(t("notebook.files", nil),
		[]string{t("files.all", nil), t("files.images", nil), t("files.other", nil)}, pintar)
	d = ui.NuevoDialogo(t("notebook.files", nil), container.New(ui.Columna{Hueco: tema.Espacio(3)}, container.New(ui.Fila{}, filtro), lista)).Con(ui.DialogoLG, nil)
	d.Foco, d.AlCerrar = filtro, func() {
		cerrado = true // las miniaturas que falten ya no hacen falta
		d.Cerrar()
	}
	pintar(0)
	p.mostrar(d)
}

type miniaturaPendiente struct {
	a  Adjunto
	im *canvas.Image
}

// traerMiniaturas las hace una detrás de otra y fuera del hilo: descodificarlas todas al abrir lo
// dejaría parado. `cerrado` y `hechas` son del hilo de la interfaz.
func (p *Pantalla) traerMiniaturas(faltan []miniaturaPendiente, hechas map[string]image.Image, cerrado *bool) {
	if len(faltan) == 0 {
		return
	}
	p.iniciar(func() {
		for _, f := range faltan {
			m, parar := miniaturaDe(f.a), false
			p.enHiloEsperar(func() {
				if parar = *cerrado; parar || m == nil {
					return
				}
				hechas[f.a.ID], f.im.Image = m, m
				f.im.Show()
				f.im.Refresh()
			})
			if parar {
				return
			}
		}
	})
}

// cajaArchivo es un archivo: la miniatura —que se amplía— o su glifo, el nombre, el tamaño y la
// nota, y abajo ir a ella y descargarlo.
func (p *Pantalla) cajaArchivo(x archivoDeNota, im *canvas.Image, ampliar, abrir func(), v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	nota := cmp.Or(p.resumenNota(x.nota), t("note.untitled", nil))
	fondo := canvas.NewRectangle(tema.Color("bg-subtle", v))
	fondo.TopLeftCornerRadius, fondo.TopRightCornerRadius = tema.RadioLG, tema.RadioLG
	arriba := container.NewStack(fondo, container.NewCenter(Glifo(FicheroD, 28, "text-subtle", v)))
	if im != nil {
		o := NuevaOpcion(t("note.openImage", nil)+": "+x.adjunto.Name, container.NewStack(im), ampliar)
		o.SinFondo, o.Radio = true, tema.RadioLG
		arriba.Add(o)
	}
	ir := enVozBaja(ui.NuevoBotonIcono(iconos.FlechaArribaDerecha, t("note.open", nil)+": "+nota, abrir))
	bajar := enVozBaja(ui.NuevoBotonIcono(iconos.Ninguno, t("note.downloadAttachment", nil)+": "+x.adjunto.Name, func() { p.descargarAdjunto(x.adjunto) }))
	bajar.Glifo = Dibujo(BajarD, GlifoAccion, "text-subtle", v)
	ir.TamIcono, bajar.TamIcono = GlifoAccion, GlifoAccion
	nombre := ui.NuevoParrafo(x.adjunto.Name, tema.TextoSM, ui.Medio, "text", v).Recortado(1)
	nombre.PartirPalabras = true // el nombre de un archivo suele ser una palabra sola
	caja := ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioLG)
	return ui.DentroDeCaja(caja, ui.MargenXY(tema.Borde, tema.Borde), container.New(ui.Columna{},
		container.New(ui.AltoFijo(altoMiniatura), arriba),
		container.New(ui.Margen{Izq: tema.Espacio(2.5), Der: tema.Espacio(2.5), Arr: tema.Espacio(2)}, container.New(ui.Columna{Hueco: tema.Espacio(0.5)},
			nombre,
			ui.NuevoParrafo(i18n.FormatBytes(p.loc, float64(x.adjunto.Size))+" · "+nota, tema.TextoXS, ui.Normal, "text-muted", v).Recortado(1))),
		container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
			container.New(ui.FilaAuto{Hueco: tema.Espacio(0.5), Derecha: 2}, ir, bajar))))
}
