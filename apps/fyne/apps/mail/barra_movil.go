// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Medidas de las píldoras de categoría y de la barra flotante inferior móvil (estilo modernized).
const (
	AltoChipCategoria      float32 = 36
	padXChipCategoria      float32 = 14
	huecoChipCategoria     float32 = 8
	tamIconoChipCategoria  float32 = 16
	ladoPuntoCategoria     float32 = 7
	ladoHaloPuntoCategoria float32 = 10
	huecoChipsCategoria    float32 = 8

	ladoBotonFlotanteMovil float32 = 48
	huecoDockMovil         float32 = 10
	tamIconoDockMovil      float32 = 20
	altoInsigniaNoLeidos   float32 = 28
	minAnchoInsignia       float32 = 36
	padXInsigniaNoLeidos   float32 = 10
	reservaDockMovil       float32 = 92
)

var (
	tallaChipCategoria   = tema.Escalon{Tam: 14, Linea: 18}
	tallaPildoraNoLeidos = tema.Escalon{Tam: 15, Linea: 20}
	tallaInsigniaDock    = tema.Escalon{Tam: 13, Linea: 16}
)

// colorSuperficieFlotante y colorBordeFlotante delegan en la superficie modernized común de ui.
func colorSuperficieFlotante(v tema.Variante, pulsado, encima bool) color.NRGBA {
	return ui.ColorSuperficieFlotante(v, pulsado, encima)
}

func colorBordeFlotante(v tema.Variante) color.NRGBA {
	return ui.ColorBordeFlotante(v)
}

// chipCategoria es una píldora redondeada de la franja horizontal móvil (Principal,
// Social, Promociones, Boletines, Destacados, Con adjuntos).
type chipCategoria struct {
	widget.BaseWidget

	Texto    string
	Activo   bool
	ConPunto bool
	AlPulsar func()

	d       string
	ico     iconos.Icono
	encima  bool
	pulsado bool
}

var (
	_ fyne.Widget       = (*chipCategoria)(nil)
	_ fyne.Tappable     = (*chipCategoria)(nil)
	_ desktop.Hoverable = (*chipCategoria)(nil)
	_ fyne.Accessible   = (*chipCategoria)(nil)
)

func nuevoChipCategoriaGlifo(texto, d string, alPulsar func()) *chipCategoria {
	c := &chipCategoria{Texto: texto, d: d, AlPulsar: alPulsar}
	c.ExtendBaseWidget(c)
	return c
}

func nuevoChipCategoriaIcono(texto string, ico iconos.Icono, alPulsar func()) *chipCategoria {
	c := &chipCategoria{Texto: texto, ico: ico, AlPulsar: alPulsar}
	c.ExtendBaseWidget(c)
	return c
}

func (c *chipCategoria) AccessibilityLabel() string { return c.Texto }

func (c *chipCategoria) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (c *chipCategoria) Tapped(*fyne.PointEvent) {
	if c.AlPulsar != nil {
		c.AlPulsar()
	}
}

func (c *chipCategoria) MouseIn(*desktop.MouseEvent)    { c.encima = true; c.Refresh() }
func (c *chipCategoria) MouseMoved(*desktop.MouseEvent) {}
func (c *chipCategoria) MouseOut()                      { c.encima = false; c.Refresh() }

func (c *chipCategoria) peso() ui.Peso {
	if c.Activo {
		return ui.SemiNegrita
	}
	return ui.Normal
}

// altoChipCategoria es el del chip: 36, y 44 con el dedo.
func altoChipCategoria() float32 { return ui.SueloTactil(AltoChipCategoria) }

func (c *chipCategoria) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	wTexto := ui.Medir(c.Texto, tallaChipCategoria, c.peso()).Width
	return fyne.NewSize(2*padXChipCategoria+tamIconoChipCategoria+huecoChipCategoria+wTexto, altoChipCategoria())
}

func (c *chipCategoria) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// `rounded-control`, no píldora (2026-12-20). `ui.Caja` y no un trazo: el de Fyne sale
	// del rectángulo y la tira, del alto justo del chip, le recortaba el filete de abajo.
	fondo := ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border-subtle", v), tema.Forma("radius-control"))

	var dib *iconos.Dibujo
	if c.d != "" {
		dib = Glifo(c.d, tamIconoChipCategoria, "text-muted", v)
	} else {
		dib = iconos.Trazo(c.ico, tamIconoChipCategoria, "text-muted", v)
	}
	r := &chipCategoriaRenderer{
		c:      c,
		fondo:  fondo,
		dibujo: dib,
		lleno:  GlifoRelleno(EstrellaD, tamIconoChipCategoria, "on-primary", v),
		halo:   canvas.NewCircle(tema.Color("surface-raised", v)),
		punto:  canvas.NewCircle(tema.Color("primary", v)),
		texto:  ui.Texto(c.Texto, tallaChipCategoria, c.peso(), tema.Color("text-muted", v)),
	}
	r.objetos = append(fondo.Objetos(), r.dibujo.Objeto(), r.lleno.Objeto(), r.halo, r.punto, r.texto)
	r.Refresh()
	return r
}

type chipCategoriaRenderer struct {
	c       *chipCategoria
	fondo   *ui.Caja
	dibujo  *iconos.Dibujo
	lleno   *iconos.Dibujo // la estrella de «Destacados» cuando filtra
	halo    *canvas.Circle
	punto   *canvas.Circle
	texto   *canvas.Text
	objetos []fyne.CanvasObject
}

func (r *chipCategoriaRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *chipCategoriaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *chipCategoriaRenderer) Destroy()                     {}

func (r *chipCategoriaRenderer) Layout(t fyne.Size) {
	r.fondo.Redimensionar(t)
	r.fondo.CambiarRadio(tema.Forma("radius-control"))
	ix := padXChipCategoria
	iy := (t.Height - tamIconoChipCategoria) / 2
	r.dibujo.Colocar(ix, iy, tamIconoChipCategoria)
	r.lleno.Colocar(ix, iy, tamIconoChipCategoria)
	px := ix + tamIconoChipCategoria - ladoPuntoCategoria + 1
	py := iy - 1
	r.halo.Move(fyne.NewPos(px-(ladoHaloPuntoCategoria-ladoPuntoCategoria)/2, py-(ladoHaloPuntoCategoria-ladoPuntoCategoria)/2))
	r.halo.Resize(fyne.NewSize(ladoHaloPuntoCategoria, ladoHaloPuntoCategoria))
	r.punto.Move(fyne.NewPos(px, py))
	r.punto.Resize(fyne.NewSize(ladoPuntoCategoria, ladoPuntoCategoria))
	tx := ix + tamIconoChipCategoria + huecoChipCategoria
	ui.ColocarTexto(r.texto, tallaChipCategoria, tx, (t.Height-tallaChipCategoria.Linea)/2)
}

func (r *chipCategoriaRenderer) Refresh() {
	c := r.c
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.texto.Text = c.Texto
	r.texto.FontSource = c.peso().Cara()
	if c.Activo {
		r.fondo.Pintar(tema.Color("primary", v), tema.Color("primary", v))
		r.texto.Color = tema.Color("on-primary", v)
		r.dibujo.Tenir("on-primary", v)
	} else {
		r.fondo.Pintar(tema.Color("surface-raised", v), tema.Color("border-subtle", v))
		tinta := "text-muted"
		if c.encima || c.pulsado {
			tinta = "text"
		}
		r.texto.Color = tema.Color(tinta, v)
		r.dibujo.Tenir(tinta, v)
	}
	lleno := c.Activo && c.d == EstrellaD
	r.lleno.Tenir("on-primary", v)
	r.lleno.Ver(lleno)
	r.dibujo.Ver(!lleno)
	verPunto := !c.Activo && c.ConPunto
	r.halo.FillColor = tema.Color("surface-raised", v)
	r.punto.FillColor = tema.Color("primary", v)
	verlo(r.halo, verPunto)
	verlo(r.punto, verPunto)
	r.halo.Refresh()
	r.punto.Refresh()
	r.texto.Refresh()
	r.Layout(c.Size())
}

// pildoraNoLeidos es la píldora flotante izquierda «No leídos [99+]» del muelle móvil.
type pildoraNoLeidos struct {
	widget.BaseWidget

	Texto    string
	NoLeidos int
	Activo   bool
	AlPulsar func()

	encima  bool
	pulsado bool
}

var (
	_ fyne.Widget       = (*pildoraNoLeidos)(nil)
	_ fyne.Tappable     = (*pildoraNoLeidos)(nil)
	_ desktop.Hoverable = (*pildoraNoLeidos)(nil)
	_ fyne.Accessible   = (*pildoraNoLeidos)(nil)
)

func nuevaPildoraNoLeidos(texto string, alPulsar func()) *pildoraNoLeidos {
	p := &pildoraNoLeidos{Texto: texto, AlPulsar: alPulsar}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pildoraNoLeidos) AccessibilityLabel() string { return p.Texto }
func (p *pildoraNoLeidos) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (p *pildoraNoLeidos) Tapped(*fyne.PointEvent) {
	if p.AlPulsar != nil {
		p.AlPulsar()
	}
}

func (p *pildoraNoLeidos) MouseIn(*desktop.MouseEvent)    { p.encima = true; p.Refresh() }
func (p *pildoraNoLeidos) MouseMoved(*desktop.MouseEvent) {}
func (p *pildoraNoLeidos) MouseOut()                      { p.encima = false; p.Refresh() }

func (p *pildoraNoLeidos) anchoInsignia() float32 {
	if p.NoLeidos <= 0 {
		return 0
	}
	w := ui.Medir(FormatoContadorNoLeidos(p.NoLeidos), tallaInsigniaDock, ui.SemiNegrita).Width + 2*padXInsigniaNoLeidos
	return max(w, minAnchoInsignia)
}

func (p *pildoraNoLeidos) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	wTexto := ui.Medir(p.Texto, tallaPildoraNoLeidos, ui.SemiNegrita).Width
	ancho := 16 + wTexto + 16
	if wBadge := p.anchoInsignia(); wBadge > 0 {
		ancho = 16 + wTexto + 10 + wBadge + 10
	}
	return fyne.NewSize(ancho, ladoBotonFlotanteMovil)
}

func (p *pildoraNoLeidos) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := canvas.NewRectangle(colorSuperficieFlotante(v, false, false))
	fondo.CornerRadius = ladoBotonFlotanteMovil / 2
	fondo.StrokeWidth = tema.Borde
	fondo.StrokeColor = colorBordeFlotante(v)
	insignia := canvas.NewRectangle(tema.Color("primary", v))
	insignia.CornerRadius = altoInsigniaNoLeidos / 2
	r := &pildoraNoLeidosRenderer{
		p:        p,
		sombra:   ui.NuevaSombra(tema.SombraLG, ladoBotonFlotanteMovil/2),
		fondo:    fondo,
		texto:    ui.Texto(p.Texto, tallaPildoraNoLeidos, ui.SemiNegrita, tema.Color("text", v)),
		insignia: insignia,
		numero:   ui.Texto("", tallaInsigniaDock, ui.SemiNegrita, tema.Color("on-primary", v)),
	}
	r.objetos = []fyne.CanvasObject{r.sombra.Objeto(), r.fondo, r.texto, r.insignia, r.numero}
	r.Refresh()
	return r
}

type pildoraNoLeidosRenderer struct {
	p        *pildoraNoLeidos
	sombra   *ui.Sombra
	fondo    *canvas.Rectangle
	texto    *canvas.Text
	insignia *canvas.Rectangle
	numero   *canvas.Text
	objetos  []fyne.CanvasObject
}

func (r *pildoraNoLeidosRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *pildoraNoLeidosRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pildoraNoLeidosRenderer) Destroy()                     {}

func (r *pildoraNoLeidosRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	r.fondo.Resize(t)
	r.fondo.CornerRadius = t.Height / 2
	wBadge := r.p.anchoInsignia()
	maxTexto := t.Width - 32
	if wBadge > 0 {
		maxTexto = t.Width - 16 - 10 - wBadge - 10
	}
	wTexto := ui.Truncar(r.texto, r.p.Texto, tallaPildoraNoLeidos, ui.SemiNegrita, max(maxTexto, 0))
	ui.ColocarTexto(r.texto, tallaPildoraNoLeidos, 16, (t.Height-tallaPildoraNoLeidos.Linea)/2)
	if wBadge > 0 {
		bx := 16 + wTexto + 10
		by := (t.Height - altoInsigniaNoLeidos) / 2
		r.insignia.Move(fyne.NewPos(bx, by))
		r.insignia.Resize(fyne.NewSize(wBadge, altoInsigniaNoLeidos))
		r.insignia.CornerRadius = altoInsigniaNoLeidos / 2
		wNum := ui.Medir(r.numero.Text, tallaInsigniaDock, ui.SemiNegrita).Width
		ui.ColocarTexto(r.numero, tallaInsigniaDock, bx+(wBadge-wNum)/2, by+(altoInsigniaNoLeidos-tallaInsigniaDock.Linea)/2)
	}
}

func (r *pildoraNoLeidosRenderer) Refresh() {
	p := r.p
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.texto.Text = p.Texto
	if p.Activo {
		r.fondo.FillColor = tema.Color("primary", v)
		r.fondo.StrokeColor = tema.Color("primary", v)
		r.texto.Color = tema.Color("on-primary", v)
		// Al revés que en reposo: la insignia clara y el número del color del fondo. Un velo
		// de `on-primary` aclaraba el petróleo y dejaba el número a 3,5:1.
		r.insignia.FillColor = tema.Color("on-primary", v)
		r.numero.Color = tema.Color("primary", v)
	} else {
		r.fondo.FillColor = colorSuperficieFlotante(v, p.pulsado, p.encima)
		r.fondo.StrokeColor = colorBordeFlotante(v)
		r.texto.Color = tema.Color("text", v)
		r.insignia.FillColor = tema.Color("primary", v)
		r.numero.Color = tema.Color("on-primary", v)
	}
	r.numero.Text = FormatoContadorNoLeidos(p.NoLeidos)
	hay := p.NoLeidos > 0
	verlo(r.insignia, hay)
	verlo(r.numero, hay)
	r.fondo.Refresh()
	r.insignia.Refresh()
	r.texto.Refresh()
	r.numero.Refresh()
	r.Layout(p.Size())
}

// botonFlotanteCircular es cada uno de los dos botones redondos flotantes a la derecha
// del muelle inferior móvil: buscar (lupa) y redactar (cuadro con lápiz).
type botonFlotanteCircular struct {
	widget.BaseWidget

	Rotulo   string
	AlPulsar func()

	d       string
	ico     iconos.Icono
	encima  bool
	pulsado bool
}

var (
	_ fyne.Widget       = (*botonFlotanteCircular)(nil)
	_ fyne.Tappable     = (*botonFlotanteCircular)(nil)
	_ desktop.Hoverable = (*botonFlotanteCircular)(nil)
	_ fyne.Accessible   = (*botonFlotanteCircular)(nil)
)

func nuevoBotonFlotanteGlifo(rotulo, d string, alPulsar func()) *botonFlotanteCircular {
	b := &botonFlotanteCircular{Rotulo: rotulo, d: d, AlPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

func nuevoBotonFlotanteIcono(rotulo string, ico iconos.Icono, alPulsar func()) *botonFlotanteCircular {
	b := &botonFlotanteCircular{Rotulo: rotulo, ico: ico, AlPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonFlotanteCircular) AccessibilityLabel() string { return b.Rotulo }
func (b *botonFlotanteCircular) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (b *botonFlotanteCircular) Tapped(*fyne.PointEvent) {
	if b.AlPulsar != nil {
		b.AlPulsar()
	}
}

func (b *botonFlotanteCircular) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *botonFlotanteCircular) MouseMoved(*desktop.MouseEvent) {}
func (b *botonFlotanteCircular) MouseOut()                      { b.encima = false; b.Refresh() }

func (b *botonFlotanteCircular) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSize(ladoBotonFlotanteMovil, ladoBotonFlotanteMovil)
}

func (b *botonFlotanteCircular) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := canvas.NewRectangle(colorSuperficieFlotante(v, false, false))
	fondo.CornerRadius = ladoBotonFlotanteMovil / 2
	fondo.StrokeWidth = tema.Borde
	fondo.StrokeColor = colorBordeFlotante(v)
	var dib *iconos.Dibujo
	if b.d != "" {
		dib = Glifo(b.d, tamIconoDockMovil, "text", v)
	} else {
		dib = iconos.Trazo(b.ico, tamIconoDockMovil, "text", v)
	}
	r := &botonFlotanteCircularRenderer{
		b:       b,
		sombra:  ui.NuevaSombra(tema.SombraLG, ladoBotonFlotanteMovil/2),
		fondo:   fondo,
		dibujo:  dib,
		objetos: []fyne.CanvasObject{nil, fondo, dib.Objeto()},
	}
	r.objetos[0] = r.sombra.Objeto()
	r.Refresh()
	return r
}

type botonFlotanteCircularRenderer struct {
	b       *botonFlotanteCircular
	sombra  *ui.Sombra
	fondo   *canvas.Rectangle
	dibujo  *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *botonFlotanteCircularRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonFlotanteCircularRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonFlotanteCircularRenderer) Destroy()                     {}

func (r *botonFlotanteCircularRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	r.fondo.Resize(t)
	r.fondo.CornerRadius = t.Height / 2
	r.dibujo.Colocar((t.Width-tamIconoDockMovil)/2, (t.Height-tamIconoDockMovil)/2, tamIconoDockMovil)
}

func (r *botonFlotanteCircularRenderer) Refresh() {
	b := r.b
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = colorSuperficieFlotante(v, b.pulsado, b.encima)
	r.fondo.StrokeColor = colorBordeFlotante(v)
	r.dibujo.Tenir("text", v)
	r.fondo.Refresh()
	r.Layout(b.Size())
}

// capaFlotanteMail reparte el «+» clásico en escritorio (≥768) y los tres controles
// flotantes estilo modernized («No leídos», buscar y redactar) en móvil (<768), dejando
// libre el hueco central para que los toques y el scroll lleguen a la lista.
type capaFlotanteMail struct {
	p        *Pantalla
	fab      *ui.BotonFlotante
	pildora  *pildoraNoLeidos
	buscar   *botonFlotanteCircular
	redactar *botonFlotanteCircular
}

var _ fyne.Layout = (*capaFlotanteMail)(nil)

func (*capaFlotanteMail) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (c *capaFlotanteMail) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	movil := t.Width > 0 && t.Width < ui.Estrecho
	m, canto := c.fab.MinSize(), ui.MargenFlotanteEn(t.Width)
	fab := fyne.NewPos(t.Width-canto-m.Width, t.Height-canto-m.Height)
	c.p.colocarMinimizado(t, movil, fab.X, fab.Y+m.Height/2)
	if !movil {
		c.pildora.Hide()
		c.buscar.Hide()
		c.redactar.Hide()
		// En Ajustes el «+» no es la acción de la página y tapaba su última fila: como la
		// barra del teléfono, se va (`!enAjustes` en MailApp.tsx).
		if c.p.Ajustes != nil {
			c.fab.Hide()
			return
		}
		c.fab.Show()
		c.fab.Move(fab)
		c.fab.Resize(m)
		return
	}
	c.fab.Hide()
	if c.p.ocultarBarraInferiorMovil() {
		c.pildora.Hide()
		c.buscar.Hide()
		c.redactar.Hide()
		return
	}
	c.p.sincronizarDockMovil()
	margen := tema.Espacio(4)
	y := max(t.Height-margen-ladoBotonFlotanteMovil, 0)
	rx := max(t.Width-margen-ladoBotonFlotanteMovil, 0)
	bx := max(rx-huecoDockMovil-ladoBotonFlotanteMovil, 0)
	c.redactar.Show()
	c.redactar.Move(fyne.NewPos(rx, y))
	c.redactar.Resize(fyne.NewSize(ladoBotonFlotanteMovil, ladoBotonFlotanteMovil))
	c.buscar.Show()
	c.buscar.Move(fyne.NewPos(bx, y))
	c.buscar.Resize(fyne.NewSize(ladoBotonFlotanteMovil, ladoBotonFlotanteMovil))
	pw := min(c.pildora.MinSize().Width, max(bx-margen-huecoDockMovil, 0))
	c.pildora.Show()
	c.pildora.Move(fyne.NewPos(margen, y))
	c.pildora.Resize(fyne.NewSize(pw, ladoBotonFlotanteMovil))
}
