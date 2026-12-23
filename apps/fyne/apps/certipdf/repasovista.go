// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

const (
	// formaDeTrozo es lo ancho por lo alto de lo que se enseña de la página, y escalaDeTrozo, a
	// cuántos píxeles por punto se dibuja: los de un escaneo corriente.
	formaDeTrozo  = 2.4
	escalaDeTrozo = 3
)

func (r *panelRepaso) t(clave string) string { return r.l.t(clave, nil) }

func (r *panelRepaso) vista() fyne.CanvasObject {
	r.mandos.empezar()
	partes := []fyne.CanvasObject{r.estado()}
	if r.elegida != nil && r.elegida.pagina < len(r.l.c.Paginas) {
		partes = append(partes, r.deLaPalabra()...)
	}
	if len(r.lista) > 0 {
		partes = append(partes, r.flechas())
	}
	r.cuerpo = apilar(tema.Espacio(3), append(partes, textoDeDialogo(r.t("pdf.ocr.review.help"), anchoUtil()))...)
	return r.cuerpo
}

// estado es en qué página va y cuántas quedan, o por qué no se ha podido leer.
func (r *panelRepaso) estado() fyne.CanvasObject {
	ancho, v := anchoUtil(), varianteDeAhora()
	if r.fallo != "" {
		otra := mandoDe(&r.mandos, "reintentar", func() *Accion {
			return paraElDedo(botonPanel(r.t("pdf.retry"), tema.TextoXS, tema.Espacio(1.5), func() { r.leer(0); r.rehacer() }))
		})
		return apilar(tema.Espacio(2), ui.NuevoParrafo(r.fallo, tema.TextoXS, ui.Normal, "danger-text", v).A(ancho), container.New(alPrincipio{}, otra))
	}
	texto := r.t("pdf.ocr.review.none")
	switch {
	case r.elegida != nil:
		quedan := strconv.Itoa(r.porMirar())
		if r.siguiente >= 0 {
			quedan += "+"
		}
		texto = r.l.t("pdf.page.n", i18n.Vars{"n": r.l.c.NombreDePagina(r.elegida.pagina + 1)}) + " · " + r.l.t("pdf.ocr.review.left", i18n.Vars{"n": quedan})
	case r.leyendo:
		texto = r.t("pdf.ai.working")
	}
	return ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text", v).A(ancho)
}

func (r *panelRepaso) deLaPalabra() []fyne.CanvasObject {
	ancho, hueco := anchoUtil(), tema.Espacio(2)
	w := r.elegida
	trozo := mandoDe(&r.mandos, "trozo", func() *trozoDeRepaso { return nuevoTrozoDeRepaso(r) })
	r.pedirDibujo(w.pagina + 1)
	trozo.Refresh()

	campo := r.campo()
	limpio := strings.TrimSpace(campo.Texto())
	bien := mandoDe(&r.mandos, "bien", func() *Accion {
		return paraElDedo(botonPrimario("", tema.TextoXS, tema.Espacio(2), tema.Espacio(1.5), r.decirLoDelCampo))
	})
	bien.Texto, bien.Inerte = r.t("pdf.ocr.review.right"), limpio == ""
	if limpio != w.texto {
		bien.Texto = r.t("pdf.dialog.capas.change")
	}
	bien.Nombre = bien.Texto
	no := mandoDe(&r.mandos, "no", func() *Accion {
		return paraElDedo(botonPanel(r.t("pdf.ocr.review.notText"), tema.TextoXS, tema.Espacio(1.5), func() { r.decir("") }))
	})
	no.Fondo = ""
	if w.dicho != nil && *w.dicho == "" {
		no.Fondo = "selected"
	}
	pagina := mandoDe(&r.mandos, "pagina", func() *Accion {
		return paraElDedo(botonPanel(r.t("pdf.ocr.review.page"), tema.TextoXS, tema.Espacio(1.5), r.darPorBuena))
	})
	bien.Ancho, no.Ancho, pagina.Ancho = (ancho-hueco)/2, (ancho-hueco)/2, ancho
	for _, b := range []*Accion{bien, no, pagina} {
		b.Envuelto = true
		b.Refresh()
	}
	return []fyne.CanvasObject{
		trozo,
		etiquetado(r.t("pdf.ocr.review.word"), ancho, campo),
		apilar(hueco, container.New(ui.Fila{Hueco: hueco}, bien, no), pagina),
	}
}

// campo es donde se dice lo que pone. Intro lo da por dicho, y las flechas pasan de palabra.
func (r *panelRepaso) campo() *ui.Entrada {
	e := mandoDe(&r.mandos, "campo", func() *ui.Entrada {
		e := nuevoCampoPanel("", tema.Espacio(1.5), tema.RadioMD, anchoUtil())
		if ui.EsTactil() {
			e.Propia.Tactil = true
		}
		e.Rotulo = r.t("pdf.ocr.review.word")
		e.AlCambiar(func(t string) { r.escribir(e, t) })
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			switch k.Name {
			case fyne.KeyReturn, fyne.KeyEnter:
				r.decirLoDelCampo()
			case fyne.KeyUp:
				r.ir(-1)
			case fyne.KeyDown:
				r.ir(1)
			default:
				return false
			}
			return true
		}
		return e
	})
	if quiere := valorDe(r.escrito, r.elegida.dice()); e.Texto() != quiere {
		e.PonerTexto(quiere)
	}
	return e
}

func (r *panelRepaso) escribir(e *ui.Entrada, t string) {
	if rs := []rune(t); len(rs) > letrasDePalabra {
		e.PonerTexto(string(rs[:letrasDePalabra]))
		return
	}
	if r.elegida == nil || r.escrito == nil && t == r.elegida.dice() {
		return
	}
	r.escrito = &t
	r.rehacer() // el botón dice si es la misma u otra
}

func (r *panelRepaso) decirLoDelCampo() {
	if r.elegida == nil {
		return
	}
	if t := strings.TrimSpace(valorDe(r.escrito, r.elegida.dice())); t != "" {
		r.decir(t)
	}
}

func (r *panelRepaso) flechas() fyne.CanvasObject {
	flecha := func(icono iconos.Icono, clave string, paso int) fyne.CanvasObject {
		b := mandoDe(&r.mandos, clave, func() *ui.BotonIcono {
			b := botonBarra(icono, r.t(clave), ui.LadoIconoSM, iconos.TallaXS, nil)
			b.AlPulsar = func() { r.ir(paso) } // sin soltar el foco: se pulsa varias veces
			return b
		})
		b.Inerte = r.haciaDonde(paso) == nil
		return b
	}
	return container.NewCenter(container.New(ui.Fila{Hueco: tema.Espacio(2)},
		flecha(iconos.ChevronIzquierda, "nav.previous", -1), flecha(iconos.ChevronDerecha, "nav.nextItem", 1)))
}

// trasComponer pone el teclado en el campo al empezar, y no lo pierde si lo que se pulsó ya no
// está. Con el dedo no: el teclado taparía lo que se mira.
func (r *panelRepaso) trasComponer() {
	if r == nil || r.l.on != PanelRepaso || r.cuerpo == nil {
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(r.cuerpo)
	if c == nil {
		return
	}
	campo, hay := r.mandos.puestos["campo"].(*ui.Entrada)
	switch f := c.Focused(); {
	case hay && !r.empezado:
		r.empezado = true
		if !ui.EsTactil() {
			ui.Enfocar(c, campo)
			campo.TypedShortcut(&fyne.ShortcutSelectAll{})
		}
	case hay && f == fyne.Focusable(campo) && r.escrito == nil:
		campo.TypedShortcut(&fyne.ShortcutSelectAll{}) // lo que se escriba la sustituye
	case r.mandos.perdido(f):
		if b, es := r.mandos.puestos["nav.previous"].(fyne.Focusable); es {
			ui.Enfocar(c, b)
		}
	}
}

// ---- El trozo de la página ----

// dibujoDeRepaso es la página de la palabra, dibujada para ampliarla.
type dibujoDeRepaso struct {
	pagina   int
	img      image.Image
	escala   float64
	pidiendo bool
}

// pedirDibujo trae esa página si no es la que hay. Corregir el texto no cambia lo que se ve, así
// que vale la misma.
func (r *panelRepaso) pedirDibujo(n int) {
	p := r.l.pant
	pag, hay := p.paginaDe(n)
	if r.dibujo.pidiendo || r.dibujo.pagina == n || !hay || p.doc == nil {
		return
	}
	r.dibujo.pidiendo = true
	doc, escala, sin := p.doc, acotarEscala(escalaDeTrozo, pag), p.sinComentarios
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		imgs, _ := doc.Vistas(ctx, n, n, escala, sin)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc {
				return
			}
			r.dibujo = dibujoDeRepaso{pagina: n, img: imgs[n], escala: escala}
			r.rehacer()
		})
	}()
}

// deLaPagina es esa caja de la página, con lo mejor que haya de ella.
func (r *panelRepaso) deLaPagina(n int, zona CajaSVG) image.Image {
	p := r.l.pant
	img, escala := r.dibujo.img, r.dibujo.escala
	if r.dibujo.pagina != n || img == nil {
		img, escala = p.imagenes[n], p.escalaDe(n)
	}
	if img == nil {
		return nil
	}
	return recorteDe(img, zona, escala)
}

// trozoDeRepaso enseña la palabra en la hoja. Pulsarlo lleva a ella.
type trozoDeRepaso struct {
	ui.Pulsable
	r *panelRepaso
}

func nuevoTrozoDeRepaso(r *panelRepaso) *trozoDeRepaso {
	x := &trozoDeRepaso{r: r}
	x.Nombre = r.t("pdf.view.reflow.onPage")
	x.AlPulsar = func() {
		if w := r.elegida; w != nil {
			r.l.pant.verZona(w.pagina, w.rect, false)
		}
	}
	x.ExtendBaseWidget(x)
	return x
}

func (x *trozoDeRepaso) MinSize() fyne.Size {
	x.ExtendBaseWidget(x)
	return fyne.NewSize(anchoUtil(), anchoUtil()/formaDeTrozo)
}

func (x *trozoDeRepaso) CreateRenderer() fyne.WidgetRenderer {
	v := varianteDeAhora()
	r := &trozoDeRepasoRenderer{
		x: x, aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, v).Abierto(), papel: canvas.NewRectangle(color.White),
		dibujo: &canvas.Image{FillMode: canvas.ImageFillStretch}, marca: canvas.NewRectangle(color.Transparent), borde: canvas.NewRectangle(color.Transparent),
	}
	r.marca.CornerRadius, r.marca.StrokeWidth, r.borde.StrokeWidth = 2, 2, tema.Borde
	r.Refresh()
	return r
}

type trozoDeRepasoRenderer struct {
	x            *trozoDeRepaso
	aro          *ui.Aro
	papel        *canvas.Rectangle
	dibujo       *canvas.Image
	marca, borde *canvas.Rectangle
	// donde es lo que ocupa la palabra, en partes del trozo.
	donde CajaSVG
}

func (r *trozoDeRepasoRenderer) MinSize() fyne.Size { return r.x.MinSize() }
func (r *trozoDeRepasoRenderer) Destroy()           {}
func (r *trozoDeRepasoRenderer) Objects() []fyne.CanvasObject {
	return r.aro.Antes(r.papel, r.dibujo, r.marca, r.borde)
}

func (r *trozoDeRepasoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.papel.Resize(t)
	r.dibujo.Resize(t)
	r.borde.Resize(t)
	const aire = 4
	r.marca.Move(fyne.NewPos(float32(r.donde.X)*t.Width-aire, float32(r.donde.Y)*t.Height-aire))
	r.marca.Resize(fyne.NewSize(float32(r.donde.Ancho)*t.Width+2*aire, float32(r.donde.Alto)*t.Height+2*aire))
}

func (r *trozoDeRepasoRenderer) Refresh() {
	v, p := varianteDeAhora(), r.x.r
	r.dibujo.Hidden = true
	if w := p.elegida; w != nil && w.pagina < len(p.l.c.Paginas) {
		palabra, zona := alrededorDe(p.l.c.Paginas[w.pagina], w.rect, formaDeTrozo)
		r.donde = CajaSVG{(palabra.X - zona.X) / zona.Ancho, (palabra.Y - zona.Y) / zona.Alto, palabra.Ancho / zona.Ancho, palabra.Alto / zona.Alto}
		if img := p.deLaPagina(w.pagina+1, zona); img != nil {
			r.dibujo.Image, r.dibujo.Hidden = img, false
		}
	}
	r.marca.StrokeColor, r.borde.StrokeColor = tema.Color("accent", tema.Claro), tema.Color("border", v)
	r.aro.Pintar(v)
	r.aro.Ver(r.x.Enfocado())
	r.Layout(r.x.Size())
	canvas.Refresh(r.x)
}
