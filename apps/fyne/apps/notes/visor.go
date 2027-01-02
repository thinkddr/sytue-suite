// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// EL VISOR DE IMÁGENES (VisorDeImagen.tsx): una imagen tan grande como quepa y, si hay más, las
// de al lado con sus botones, con ← y →, o deslizando el dedo. Sin dar la vuelta.

// deslizarVisor es cuánto hay que arrastrar el dedo de lado para pasar de imagen.
const deslizarVisor float32 = 48

// imagenDeVisor es una de las que se enseñan. `img` la da al llegar a ella —un cuaderno puede
// tener muchas—, y `adjunto` es lo que se descarga, si es un fichero de la nota.
type imagenDeVisor struct {
	img     func() image.Image
	alt     string
	adjunto *Adjunto
}

// fotoVisor es la imagen, que se pulsa para verla a su tamaño real, con las teclas y el dedo.
type fotoVisor struct {
	Opcion
	alTeclear  func(*fyne.KeyEvent) bool
	alDeslizar func(paso int)
	dx, dy     float32
}

func (f *fotoVisor) TypedKey(k *fyne.KeyEvent) {
	if !f.alTeclear(k) {
		f.Opcion.TypedKey(k)
	}
}

func (f *fotoVisor) Dragged(e *fyne.DragEvent) { f.dx, f.dy = f.dx+e.Dragged.DX, f.dy+e.Dragged.DY }

func (f *fotoVisor) DragEnd() {
	dx, dy := f.dx, f.dy
	f.dx, f.dy = 0, 0
	switch {
	case max(dy, -dy) > max(dx, -dx):
	case dx <= -deslizarVisor:
		f.alDeslizar(1)
	case dx >= deslizarVisor:
		f.alDeslizar(-1)
	}
}

// botonVisor es un botón del pie: con el foco en él, las flechas también pasan de imagen.
type botonVisor struct {
	ui.BotonIcono
	alTeclear func(*fyne.KeyEvent) bool
}

func (b *botonVisor) TypedKey(k *fyne.KeyEvent) {
	if !b.alTeclear(k) {
		b.BotonIcono.TypedKey(k)
	}
}

// ampliarImagen enseña una imagen del texto y, si su nota tiene más, deja pasar a ellas.
func (p *Pantalla) ampliarImagen(img image.Image, alt string) {
	lista, i := []imagenDeVisor{{img: func() image.Image { return img }, alt: alt}}, 0
	for _, l := range []*Lienzo{p.lienzo, p.comp.lienzo} {
		if l == nil {
			continue
		}
		for _, t := range l.vivas {
			if t.prosa == nil {
				continue
			}
			suyas := t.prosa.imagenesAmpliables(t.nota.Adjuntos)
			if k := slices.IndexFunc(suyas, func(x imagenDeVisor) bool { return x.img() == img }); k >= 0 {
				lista, i = suyas, k
			}
		}
	}
	p.verImagenes(lista, i)
}

// imagenesAmpliables son las del texto que se pulsan para verlas grandes, en su orden.
func (p *Prosa) imagenesAmpliables(adjuntos []Adjunto) []imagenDeVisor {
	if p.maq == nil {
		return nil
	}
	var out []imagenDeVisor
	for _, l := range p.maq.Lineas {
		for _, t := range l.Trozos {
			if t.img == nil || t.img.img == nil || t.estilo.href != "" {
				continue
			}
			x := imagenDeVisor{img: func() image.Image { return t.img.img }, alt: t.img.alt}
			if id, ok := IDDeAdjunto(t.img.src); ok {
				if k := slices.IndexFunc(adjuntos, func(a Adjunto) bool { return a.ID == id }); k >= 0 {
					x.adjunto = &adjuntos[k]
				}
			}
			out = append(out, x)
		}
	}
	return out
}

// flecha es hacia dónde mueve el contenido esa tecla.
func flecha(k fyne.KeyName) (dx, dy float32, ok bool) {
	switch k {
	case fyne.KeyLeft:
		dx = 1
	case fyne.KeyRight:
		dx = -1
	case fyne.KeyUp:
		dy = 1
	case fyne.KeyDown:
		dy = -1
	default:
		return 0, 0, false
	}
	return dx, dy, true
}

// verImagenes abre el visor en la imagen `i` de `lista`. Pulsarla la pone a su tamaño real, para
// leer un plano o una captura, y otra vez la ajusta.
func (p *Pantalla) verImagenes(lista []imagenDeVisor, i int) {
	if p.win == nil || i < 0 || i >= len(lista) || lista[i].img() == nil {
		return
	}
	t := p.tr.T
	caja := &cajaVisor{tope: p.win.Canvas().Size().Height * parteVisor}
	cuerpo := container.New(caja)
	d := ui.NuevoDialogo("", cuerpo).Con(ui.DialogoXL, nil)
	var (
		entera     bool
		scroll     *container.Scroll
		foto       *fotoVisor
		pintar, ir func(int)
		anterior   *botonVisor
		siguiente  *botonVisor
	)
	teclear := func(k *fyne.KeyEvent) bool {
		dx, dy, ok := flecha(k.Name)
		if !ok {
			return false
		}
		if entera { // a su tamaño, las flechas la mueven y no la cambian
			paso := tema.Espacio(16)
			scroll.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(dx*paso, dy*paso)})
			return true
		}
		if dx != 0 {
			ir(-int(dx))
		}
		return dx != 0
	}
	foto = &fotoVisor{alTeclear: teclear, alDeslizar: func(paso int) {
		if !entera {
			ir(paso)
		}
	}}
	im := canvas.NewImageFromImage(nil)
	im.FillMode, im.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
	foto.Opcion = Opcion{Contenido: im, Rotulo: t("note.imageRealSize", nil), Radio: tema.RadioMD}
	foto.Nombre, foto.AlPulsar = foto.Rotulo, func() { entera = !entera; pintar(i) }
	foto.ExtendBaseWidget(foto)
	d.Foco = foto

	botonDe := func(icono iconos.Icono, clave string, paso int) *botonVisor {
		b := &botonVisor{
			alTeclear: teclear, Icono: icono, Rotulo: t(clave, nil), AlPulsar: func() { ir(paso) },
			Lado: ui.SueloTactil(ui.LadoIconoMD), TamIcono: iconos.TallaSM, Radio: tema.Forma("radius-control"),
			Trazo: "text-muted", TrazoEncima: "text", FondoEncima: "bg-subtle", FondoPulsado: "bg-subtle",
		}
		b.ExtendBaseWidget(b)
		return b
	}
	anterior, siguiente = botonDe(iconos.ChevronIzquierda, "note.imagePrevious", -1), botonDe(iconos.ChevronDerecha, "note.imageNext", 1)

	pintar = func(k int) {
		i = k
		x := lista[i]
		img := x.img()
		if img == nil {
			img = image.NewRGBA(image.Rect(0, 0, 1, 1)) // una que no se lee: el hueco, y se puede seguir
		}
		tam := img.Bounds().Size()
		caja.natural = fyne.NewSize(float32(tam.X), float32(tam.Y))
		ponerFoto(im, img)
		im.SetMinSize(fyne.Size{})
		cuerpo.Objects = []fyne.CanvasObject{foto}
		if entera {
			im.SetMinSize(caja.natural)
			scroll = container.NewScroll(foto)
			cuerpo.Objects = []fyne.CanvasObject{scroll}
			p.conTodosSusPuntos(img, func(toda image.Image) {
				if entera && i == k {
					im.Image = toda
					im.Refresh()
				}
			})
		}
		d.Titulo = cmp.Or(x.alt, t("note.imageView", nil))
		d.CambiarPie(p.pieDeVisor(x, i, len(lista), anterior, siguiente))
		im.Refresh()
		cuerpo.Refresh()
		d.Refresh()
	}
	ir = func(paso int) {
		k := i + paso
		if k < 0 || k >= len(lista) {
			return
		}
		pintar(k)
		// El botón que se apaga no se queda con el foco.
		if (k == 0 && paso < 0) || (k == len(lista)-1 && paso > 0) {
			ui.Enfocar(p.win.Canvas(), foto)
		}
	}
	pintar(i)
	p.mostrar(d)
}

// conTodosSusPuntos lee entera una foto que en la nota va reducida (fotos.go).
func (p *Pantalla) conTodosSusPuntos(img image.Image, llega func(image.Image)) {
	f, ok := img.(*fotoAdjunta)
	if !ok || max(f.tam.X, f.tam.Y) <= ladoFoto {
		return
	}
	p.iniciar(func() {
		if toda, err := f.entera(0); err == nil {
			p.enHilo(func() { llega(toda) })
		}
	})
}

// pieDeVisor es lo de debajo de la imagen `i` de `total`: pasar a la de al lado y descargarla.
func (p *Pantalla) pieDeVisor(x imagenDeVisor, i, total int, anterior, siguiente *botonVisor) fyne.CanvasObject {
	t := p.tr.T
	var pie []fyne.CanvasObject
	if total > 1 {
		donde := t("find.count", i18n.Vars{"current": i + 1, "total": total})
		anterior.Rotulo, siguiente.Rotulo = t("note.imagePrevious", nil)+". "+donde, t("note.imageNext", nil)+". "+donde
		anterior.Inerte, siguiente.Inerte = i == 0, i == total-1
		anterior.Refresh()
		siguiente.Refresh()
		pie = append(pie, anterior, lineaTok(donde, tema.TextoSM, ui.Normal, "text-muted", p.variante()), siguiente)
	}
	if x.adjunto != nil {
		pie = append(pie, ui.NuevoBoton(t("note.downloadAttachment", nil), func() { p.descargarAdjunto(*x.adjunto) }).Con(ui.Secundario, ui.TallaSM))
	}
	if len(pie) == 0 {
		return nil
	}
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(pie), Partir: true, SaltoFila: tema.Espacio(1)}, pie...)
}
