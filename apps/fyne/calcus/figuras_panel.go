// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"errors"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// Los comandos de las figuras, con el nombre y el valor de la web.
const (
	CmdImagen editor.Comando = "imageadd" // la imagen, como data: URL
	CmdForma  editor.Comando = "shapeadd" // la forma de la galería, o FormaTexto
)

// mandarFiguras ejecuta los dos. false si no es uno de ellos.
func (c *Lienzo) mandarFiguras(cmd editor.Comando, valor string) bool {
	if cmd == CmdImagen {
		return c.ponerImagen(valor)
	}
	x, y := c.esquinaActiva()
	return cmd == CmdForma && c.ponerFigura(nuevaForma(valor, x, y))
}

// figurasFijas dice si no se tocan: solo lectura, o la hoja protege sus objetos. No avisa, que se
// mira en cada pintado; quien va a cambiar algo pasa por objetosCerrados.
func (c *Lienzo) figurasFijas() bool {
	p := c.Libro.Proteccion()
	return c.Rejilla.SoloLectura || p != nil && !p.Objects
}

// esquinaActiva es la de la celda activa, en px de la hoja: donde nace una figura.
func (c *Lienzo) esquinaActiva() (x, y float64) {
	vw, s := c.Rejilla.vista(), c.Rejilla.sel
	return float64((vw.x(s.C)+vw.desX)/vw.z + vw.quitaX), float64((vw.y(s.F)+vw.desY)/vw.z + vw.quitaY)
}

// ponerImagen pone una imagen nueva, a su tamaño.
func (c *Lienzo) ponerImagen(src string) bool {
	img, ok := dibujo.Imagen(src)
	if !ok {
		return false
	}
	f := Figura{Kind: "image", Src: src}
	f.X, f.Y = c.esquinaActiva()
	b := img.Bounds()
	f.W, f.H = medidasImagen(float64(b.Dx()), float64(b.Dy()))
	return c.ponerFigura(f)
}

// ponerFigura la añade y la deja elegida, con el foco.
func (c *Lienzo) ponerFigura(f Figura) bool {
	id := c.Libro.AnadirFigura(f)
	if id == "" {
		return false
	}
	c.elegirFigura(id)
	c.trasCambio()
	if t := c.figuras[id]; t != nil {
		t.tomar()
	}
	return true
}

// cambiarFigura aplica un cambio a una figura.
func (c *Lienzo) cambiarFigura(id string, cambio func(*Figura)) {
	if !c.objetosCerrados() && c.Libro.CambiarFigura(id, cambio) {
		c.trasCambio()
	}
}

func (c *Lienzo) quitarFigura(id string) {
	if !c.objetosCerrados() && c.Libro.QuitarFigura(id) {
		c.trasCambio()
		c.Rejilla.recuperarFoco()
	}
}

// duplicarFigura pone la copia un poco más abajo y encima de todas.
func (c *Lienzo) duplicarFigura(id string) {
	f, ok := c.Libro.Figura(id)
	if !ok || c.objetosCerrados() {
		return
	}
	f.X, f.Y = f.X+2*PasoFigura, f.Y+2*PasoFigura
	c.ponerFigura(f)
}

// elegirFigura es la que enseña sus asas y su panel; "", ninguna.
func (c *Lienzo) elegirFigura(id string) {
	if c.figuraElegida == id {
		return
	}
	c.figuraElegida = id
	c.pieAlDia()
	c.Rejilla.Refresh()
}

// pedirImagen abre el selector del sistema y pasa a `usar` la imagen ya reducida.
func (c *Lienzo) pedirImagen(usar func(src string)) {
	if c.ElegirImagen == nil {
		return
	}
	editor.PedirImagen(c.ElegirImagen, func(src string, err error) {
		switch {
		case errors.Is(err, editor.ErrImagenGrande):
			c.advertir("sheet.msg.bookTooBig", "")
		case err != nil && c.AlAviso != nil:
			c.AlAviso(ui.AvisoPeligro, c.t("insert.msg.imageReadFailed", nil), "")
		case err == nil:
			usar(src)
		}
	})
}

// ---- el pie: el panel de la figura elegida y «Ir a especial» ----

// panelFigura es el estado del panel «Formato del objeto».
type panelFigura struct {
	// de es la figura que enseña, sin su sitio ni su texto, que no salen en él.
	de Figura
	// objeto es el panel; nil, sin figura elegida.
	objeto fyne.CanvasObject
	// pendiente es el campo con algo escrito sin guardar.
	pendiente *editor.CampoCorto
	// opacidad es la versión del libro tras mover el deslizador: si sigue siendo esa, el paso
	// siguiente es el mismo gesto y se deshace con él.
	opacidad uint64
}

func (c *Lienzo) figuraDelPanel() Figura {
	if c.figuraElegida == "" || c.figurasFijas() {
		return Figura{}
	}
	f, _ := c.Libro.Figura(c.figuraElegida)
	f.X, f.Y, f.W, f.H, f.Rot, f.Text = 0, 0, 0, 0, 0, ""
	return f
}

// pieAlDia rehace el pie si ha cambiado lo que enseña. Lo que el propio panel cambia mientras se
// usa no lo rehace: un deslizador que se arrastra no puede cambiar de objeto debajo del dedo.
func (c *Lienzo) pieAlDia() {
	f, otras := c.figuraDelPanel(), c.inspeccionAlDia()
	if f == c.panel.de {
		if otras {
			c.montarPie()
		}
		return
	}
	otra := f.ID != c.panel.de.ID
	c.panel.de = f
	if p := c.panel.pendiente; p != nil && otra {
		c.panel.pendiente = nil
		p.Confirmar() // al quitarlo de la vista no pierde el foco solo
	}
	c.panel.objeto = nil
	if f.ID != "" {
		c.panel.objeto = c.panelDe(f)
	}
	c.montarPie()
}

func (c *Lienzo) montarPie() {
	c.pieEspecial.Objects = nil
	if c.panel.objeto != nil {
		c.pieEspecial.Objects = append(c.pieEspecial.Objects, c.panel.objeto)
	}
	if c.inspeccion != nil {
		c.pieEspecial.Objects = append(c.pieEspecial.Objects, c.inspeccion.objeto)
	}
	if c.especial != nil {
		c.pieEspecial.Objects = append(c.pieEspecial.Objects, c.barraEspecial(c.especial))
	}
	c.recolocar()
}

// desdePanel cambia la figura sin rehacer el panel, que ya enseña el cambio.
func (c *Lienzo) desdePanel(id string, cambio func(*Figura)) {
	if c.objetosCerrados() || !c.Libro.CambiarFigura(id, cambio) {
		return
	}
	c.panel.de = c.figuraDelPanel()
	c.trasCambio()
}

// opacarFigura es el deslizador de la opacidad: un gesto entero se deshace de una vez.
func (c *Lienzo) opacarFigura(id string, v *float64) {
	antes := c.Libro.version
	c.desdePanel(id, func(f *Figura) { f.Opacity = v })
	if antes == c.panel.opacidad && c.Libro.version != antes {
		c.Libro.unirPaso()
	}
	c.panel.opacidad = c.Libro.version
}

// panelDe es `FiguraPanel`: el panel de Diapos, con los colores, el texto y el orden, que en
// Diapos están en otra barra.
func (c *Lienzo) panelDe(f Figura) fyne.CanvasObject {
	id := f.ID
	z := editor.PanelObjeto{
		Contexto: c.Rejilla.Contexto,
		T:        func(clave string) string { return c.t(clave, nil) }, Idioma: i18n.Locale(region.Idioma),
		Pendiente: func(campo *editor.CampoCorto, si bool) {
			if si {
				c.panel.pendiente = campo
			} else if c.panel.pendiente == campo {
				c.panel.pendiente = nil
			}
		},
	}
	poner := func(cambio func(*Figura)) { c.cambiarFigura(id, cambio) }
	orden := func(alFrente bool) func() {
		return func() {
			if !c.objetosCerrados() && c.Libro.OrdenarFigura(id, alFrente) {
				c.trasCambio()
			}
		}
	}
	boton := func(ic iconos.Ed, clave string, fn func()) fyne.CanvasObject {
		return editor.NuevoBotonPanel(ic, z.T(clave), z.T(clave), fn)
	}
	objs := []fyne.CanvasObject{
		ui.NuevoRotulo(z.T("slides.object.format"), tema.TextoXS, ui.SemiNegrita, "text"),
		boton(iconos.EdNinguno, "slides.order.front", orden(true)),
		boton(iconos.EdNinguno, "slides.order.back", orden(false)),
		boton(iconos.EdPapelera, "tile.delete", func() { c.quitarFigura(id) }),
	}
	if f.Kind == "image" {
		objs = append(objs, c.controlesImagen(z, f)...)
	} else {
		objs = append(objs, c.controlesForma(z, f, poner)...)
	}
	opacidad := 1.0
	if f.Opacity != nil {
		opacidad = *f.Opacity
	}
	objs = append(objs,
		z.Voltear(f.FlipH, f.FlipV, func(eje string) {
			poner(func(f *Figura) {
				if eje == "h" {
					f.FlipH = !f.FlipH
				} else {
					f.FlipV = !f.FlipV
				}
			})
		}),
		z.Opacidad(opacidad, func(v *float64) { c.opacarFigura(id, v) }),
		z.Sombra(f.Shadow, func(si bool) { poner(func(f *Figura) { f.Shadow = si }) }))
	objs = append(objs, z.Efectos(f.Glow, f.Soft,
		func(r string) { poner(func(f *Figura) { f.Glow = r }) }, func(n float64) { poner(func(f *Figura) { f.Soft = n }) })...)
	objs = append(objs, z.Reflejo(f.Reflect, func(r string) { poner(func(f *Figura) { f.Reflect = r }) }),
		z.Interior(f.Inner, func(v string) { poner(func(f *Figura) { f.Inner = v }) }),
		z.Bisel(f.Bevel, func(v string) { poner(func(f *Figura) { f.Bevel = v }) }),
		z.Enlace(f.Link, c.recolocar, func(href string) { c.desdePanel(id, func(f *Figura) { f.Link = href }) }))
	return editor.PanelEnFila(objs...)
}

// controlesImagen son reemplazarla, su texto alternativo, su recorte y sus correcciones.
func (c *Lienzo) controlesImagen(z editor.PanelObjeto, f Figura) []fyne.CanvasObject {
	id := f.ID
	cambiar := editor.NuevoBotonPanel(iconos.EdCambiarImagen, z.T("slides.image.replace"), z.T("slides.image.replace"), func() {
		c.pedirImagen(func(src string) { c.cambiarFigura(id, func(f *Figura) { f.Src, f.Crop = src, nil }) })
	})
	cambiar.Inerte = c.ElegirImagen == nil
	alt := z.CampoCorto(z.T("image.alt.label"), z.T("image.alt.placeholder"), f.Alt, tema.Espacio(48), false, func(s string) (string, bool) {
		s = dibujo.LimpiarAlt(s)
		c.desdePanel(id, func(f *Figura) { f.Alt = s })
		return s, true
	})
	recorte := z.Recorte(func() dibujo.Recorte {
		if f, _ := c.Libro.Figura(id); f.Crop != nil {
			return *f.Crop
		}
		return dibujo.Recorte{}
	}, func(r dibujo.Recorte) {
		img, ok := dibujo.Imagen(f.Src)
		if !ok {
			return
		}
		b := img.Bounds()
		c.desdePanel(id, func(f *Figura) {
			caja, crop := dibujo.Recortar(f.rect(), dibujo.Aspecto{Giro: f.Rot, VolteoH: f.FlipH, VolteoV: f.FlipV},
				f.Crop, float64(b.Dx()), float64(b.Dy()), r)
			*f = f.en(caja)
			f.Crop = crop
		})
	})
	objs := append([]fyne.CanvasObject{cambiar, alt.Campo}, recorte...)
	return append(objs, z.Correcciones(f.Tone, func(tono string) { c.desdePanel(id, func(f *Figura) { f.Tone = tono }) })...)
}

// paletaFigura es la de contenido y, al final, sin color.
var paletaFigura = append(slices.Clone(figuras.Paleta), transparente)

// controlesForma son los colores, el trazo y, si lleva, el texto.
func (c *Lienzo) controlesForma(z editor.PanelObjeto, f Figura, poner func(func(*Figura))) []fyne.CanvasObject {
	color := func(clave string, ic iconos.Ed, actual string, paleta []string, al func(f *Figura, color string)) fyne.CanvasObject {
		m := editor.NuevaMuestraCinta(c.Rejilla.Contexto, ic, z.T(clave), actual, paleta,
			func(v string) { poner(func(f *Figura) { al(f, v) }) })
		m.Degradados = clave == "shape.fill"
		return editor.CampoRotulado(z.T(clave), m)
	}
	var objs []fyne.CanvasObject
	if !f.esLinea() {
		objs = append(objs, editor.NuevoCambiarForma(c.Rejilla.Contexto, f.Shape, false, func(id string) {
			poner(func(f *Figura) { f.Shape = id })
		}), color("shape.fill", iconos.EdResaltado, cmp.Or(f.Fill, dibujo.RellenoForma), paletaFigura,
			func(f *Figura, v string) { f.Fill = v }))
	}
	objs = append(objs, color("shape.outline", iconos.EdRect, cmp.Or(f.Stroke, dibujo.TrazoForma), paletaFigura,
		func(f *Figura, v string) { f.Stroke = v }))
	objs = append(objs, z.Trazo(dibujo.GrosorDe(f.StrokeWidth, dibujo.GrosorDeSerie(f.Shape)), f.Dash, func(grosor *float64, raya *string) {
		poner(func(f *Figura) {
			if grosor != nil {
				f.StrokeWidth = grosor
			}
			if raya != nil {
				f.Dash = *raya
			}
		})
	})...)
	if f.esLinea() {
		return objs
	}
	alinear := func(ic iconos.Ed, clave, valor string) fyne.CanvasObject {
		return z.Alternable(ic, clave, f.Align == valor, func() { poner(func(f *Figura) { f.Align = valor }) })
	}
	letra := z.Selector(z.T("font.size"), editor.OpcionesPx(LetrasFigura, f.letra(), true), strconv.FormatFloat(f.letra(), 'f', -1, 64), func(v string) {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			poner(func(f *Figura) { f.Size = n })
		}
	})
	return append(objs,
		color("format.textColor", iconos.EdColorTexto, f.Tinta(), figuras.Paleta, func(f *Figura, v string) { f.Color = v }),
		editor.CampoRotulado(z.T("font.size"), letra),
		z.Alternable(iconos.EdNegrita, "format.bold", f.Bold, func() { poner(func(f *Figura) { f.Bold = !f.Bold }) }),
		alinear(iconos.EdAlinearIzq, "align.left", "left"),
		alinear(iconos.EdAlinearCentro, "align.center", ""),
		alinear(iconos.EdAlinearDer, "align.right", "right"),
		z.Vertical(cmp.Or(f.VAlign, "middle"), func(v string) { poner(func(f *Figura) { f.VAlign = v }) }),
	)
}

// ---- la cinta ----

// grupoFormas es el de «Formas» de la pestaña «Datos»: imagen, formas y cuadro de texto.
func (c *Lienzo) grupoFormas(ctx *editor.Contexto) fyne.CanvasObject {
	imagen := editor.NuevoBotonCinta(iconos.EdImagen, ctx.Traducir("insert.image"), func() {
		c.pedirImagen(func(src string) { ctx.Mandar(CmdImagen, src) })
	})
	formas := editor.NuevoBotonGaleria(ctx, iconos.EdOrganizar, "blocks.shapes", editor.GaleriaFormas{
		AlElegir: func(id string) { ctx.Mandar(CmdForma, id) },
	})
	texto := editor.NuevoBotonCinta(iconos.EdCajaTexto, ctx.Traducir("slides.textBox"), func() { ctx.Mandar(CmdForma, FormaTexto) })
	fijas := c.figurasFijas()
	imagen.Inerte, formas.Inerte, texto.Inerte = fijas || c.ElegirImagen == nil, fijas, fijas
	return editor.NuevoGrupo(ctx.Traducir("blocks.shapes"), imagen, formas, texto)
}
