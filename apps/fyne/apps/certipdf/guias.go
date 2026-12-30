// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
Las reglas del visor, la cuadrícula y las guías que se sacan de ellas (`ReglasDelVisor.tsx` de la
web). Miden la página que se está mirando, desde su esquina de arriba a la izquierda. Las cuentas
están en `reglas.go`.
*/

const claveReglas = "pdfReglas"

// gruesoDeRegla es lo que mide la banda, y anchoDeGuia, de dónde se coge una guía con el ratón.
const (
	gruesoDeRegla float32 = 24
	anchoDeGuia   float32 = 9
	rayaDeGuia    float32 = 1.5
)

// La hoja no cambia con el tema, y su papel puede ser blanco o de noche: tonos que se ven en los
// dos, los de la web.
var (
	colorDeGuia       = color.NRGBA{R: 0x00, G: 0x83, B: 0x8f, A: 0xff}
	colorDeCuadricula = color.NRGBA{R: 0x6b, G: 0x77, B: 0x80, A: 0xff}
)

var letraDeRegla = tema.Escalon{Tam: 9, Linea: 11}

// conReglas es si se ven: con la vista girada, no.
func (p *Pantalla) conReglas() bool {
	return p.medidas.Reglas && p.giro == 0 && p.enColumna() == nil
}

// ponerMedidas cambia lo que se ve de las reglas. Se mide sobre la hoja derecha.
func (p *Pantalla) ponerMedidas(cambiar func(*vistaDeReglas)) {
	finas := p.medidas.Finas
	cambiar(&p.medidas)
	p.guardarJSON(claveReglas, p.medidas, false)
	if p.medidas.Finas != finas {
		p.redibujar()
		p.Recomponer()
		return
	}
	if p.giro != 0 {
		p.ponerGiro(0)
		return
	}
	p.refrescarGuias()
	p.relayout()
}

// refrescarGuias lleva a las hojas la cuadrícula, las cajas, las guías y con qué se ajusta lo que se
// arrastra en ellas.
func (p *Pantalla) refrescarGuias() {
	for h := range p.todasLasHojas() {
		var iman imanDeHoja
		var suyas []*guiaPuesta
		if p.giro == 0 {
			iman.paso = p.medidas.pasoDeAjuste()
			for _, g := range p.guias {
				if g.pagina != h.pagina.Numero {
					continue
				}
				suyas = append(suyas, h.guiaPuesta(p, g))
				if g.vertical {
					iman.verticales = append(iman.verticales, g.en)
				} else {
					iman.horizontales = append(iman.horizontales, g.en)
				}
			}
		}
		if !p.medidas.Ajustar {
			iman = imanDeHoja{}
		}
		cuadricula := unidad("")
		if p.medidas.Cuadricula && p.giro == 0 {
			cuadricula = p.medidas.Unidad
		}
		h.ponerGuias(suyas, iman, cuadricula)
		h.cajas = p.cajasPuestas(h.pagina)
	}
}

// ponerGuia añade una; con el foco, el teclado sigue en ella.
func (p *Pantalla) ponerGuia(g guia, conFoco bool) {
	p.guias = append(p.guias, &g)
	p.refrescarGuias()
	p.Recomponer() // «Quitar las guías»
	if !conFoco {
		return
	}
	for _, h := range p.hojas {
		for _, x := range h.guias {
			if x.g == &g {
				if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil {
					c.Focus(x)
				}
			}
		}
	}
}

func (p *Pantalla) quitarGuia(g *guia) {
	for i, x := range p.guias {
		if x == g {
			p.guias = append(p.guias[:i:i], p.guias[i+1:]...)
			break
		}
	}
	p.refrescarGuias()
	p.Recomponer()
}

// guiaEn es dónde queda una guía que se suelta ahí: a ella solo la llama la cuadrícula.
func (p *Pantalla) guiaEn(en float64) float64 {
	if !p.medidas.Ajustar {
		return en
	}
	return en + iman([]float64{en}, nil, p.medidas.pasoDeAjuste(), cercaDeGuia/max(p.Zoom, zoomMinimo))
}

// origenDeHoja es dónde empieza el papel de esa hoja, desde la esquina del desplazador.
func (p *Pantalla) origenDeHoja(h *Hoja) fyne.Position {
	return h.Position().Subtract(p.desplazar.Offset)
}

// hojaActual es la de la página que se mira.
func (p *Pantalla) hojaActual() *Hoja {
	for _, h := range p.hojas {
		if h.Numero() == p.PaginaActual {
			return h
		}
	}
	return nil
}

// botonesDeReglas son los de la cinta: las reglas, la cuadrícula, las cajas, si se ajusta, la
// unidad y quitar las guías.
func (b *Barra) botonesDeReglas() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	boton := func(ic iconos.Icono, clave, motivo string, cual func(*vistaDeReglas) *bool) fyne.CanvasObject {
		x := botonSimple(ic, b.t(clave), func() {
			p.ponerMedidas(func(v *vistaDeReglas) { *cual(v) = !*cual(v) })
		})
		x.FondoPulsado, x.Pulsado = "selected", *cual(&p.medidas)
		x.Inerte = b.EnColumna || motivo != "" // miden la página, y ahí no la hay
		return b.pista(x, cmp.Or(motivo, x.Rotulo))
	}
	nombres, elegida := make([]string, len(unidades)), 0
	for i, u := range unidades {
		nombres[i] = b.t("pdf.unit." + string(u))
		if u == p.medidas.Unidad {
			elegida = i
		}
	}
	quitar := accionBarra(b.t("pdf.guides.clear"), func() {
		p.guias = nil
		p.refrescarGuias()
		p.Recomponer()
	})
	quitar.Inerte = len(p.guias) == 0 || b.EnColumna
	sinCajas := ""
	if !p.conCajas() {
		sinCajas = b.t("pdf.view.boxes.none")
	}
	return []fyne.CanvasObject{
		boton(iconos.Regla, "view.ruler", "", func(v *vistaDeReglas) *bool { return &v.Reglas }),
		boton(iconos.Tabla, "sheet.gridlines", "", func(v *vistaDeReglas) *bool { return &v.Cuadricula }),
		boton(iconos.Cajas, "pdf.view.boxes", sinCajas, func(v *vistaDeReglas) *bool { return &v.Cajas }),
		boton(iconos.LineasFinas, "pdf.view.thinLines", "", func(v *vistaDeReglas) *bool { return &v.Finas }),
		boton(iconos.Iman, "pdf.snap", "", func(v *vistaDeReglas) *bool { return &v.Ajustar }),
		b.pista(ui.NuevoSelectorDeFranja(b.t("pdf.rulers.unit"), nombres, elegida, func(i int) {
			p.ponerMedidas(func(v *vistaDeReglas) { v.Unidad = unidades[i] })
		}), b.t("pdf.rulers.unit")),
		quitar,
	}
}

// ---- Las reglas ----

// alrededorDelVisor le deja sitio a las reglas y las pone, si se ven.
type alrededorDelVisor struct{}

func (alrededorDelVisor) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[1].MinSize() }

// Layout coloca [fondo, documento, regla de arriba, la de la izquierda, la esquina].
func (alrededorDelVisor) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	if len(objs) == 2 {
		objs[1].Move(fyne.Position{})
		objs[1].Resize(t)
		return
	}
	const g = gruesoDeRegla
	largo, alto := max(t.Width-g, 0), max(t.Height-g, 0)
	poner := func(i int, x, y, w, h float32) {
		objs[i].Move(fyne.NewPos(x, y))
		objs[i].Resize(fyne.NewSize(w, h))
	}
	poner(1, g, g, largo, alto)
	poner(2, g, 0, largo, ui.SueloTactil(g))
	poner(3, 0, g, ui.SueloTactil(g), alto)
	poner(4, 0, 0, g, g)
}

// conReglasAlrededor es el documento con sus reglas, si se ven.
func (p *Pantalla) conReglasAlrededor(objs ...fyne.CanvasObject) fyne.CanvasObject {
	if p.conReglas() {
		if p.bandas[0] == nil {
			p.bandas = [2]*reglaDelVisor{nuevaRegla(p, p.ventana, false), nuevaRegla(p, p.ventana, true)}
		}
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		esquina := container.NewStack(canvas.NewRectangle(tema.Color("bg-subtle", v)),
			container.NewCenter(ui.Texto(string(p.medidas.Unidad), letraDeRegla, ui.Normal, tema.Color("text-muted", v))))
		objs = append(objs, p.bandas[0], p.bandas[1], esquina)
	}
	return container.New(alrededorDelVisor{}, objs...)
}

// refrescarReglas corre las rayas a donde haya quedado la página.
func (p *Pantalla) refrescarReglas() {
	if !p.conReglas() || p.bandas[0] == nil {
		return
	}
	p.bandas[0].Refresh()
	p.bandas[1].Refresh()
}

// reglaDelVisor es una de las dos bandas. De la de arriba salen las guías horizontales y de la
// de la izquierda, las verticales: arrastrando o, con el teclado, con Intro.
type reglaDelVisor struct {
	widget.BaseWidget
	p *Pantalla
	v *ventana
	// vertical es la de la izquierda.
	vertical bool
	enfocada bool
	// saca es por dónde cae la que se está sacando, desde la esquina del desplazador.
	saca *float32
	// puesta es la guía que quedaría soltándola ahora.
	puesta *guia
}

var (
	_ fyne.Draggable     = (*reglaDelVisor)(nil)
	_ fyne.Focusable     = (*reglaDelVisor)(nil)
	_ desktop.Cursorable = (*reglaDelVisor)(nil)
)

func nuevaRegla(p *Pantalla, v *ventana, vertical bool) *reglaDelVisor {
	r := &reglaDelVisor{p: p, v: v, vertical: vertical}
	r.ExtendBaseWidget(r)
	return r
}

// AccessibilityLabel dice qué es y cómo se saca una guía.
func (r *reglaDelVisor) AccessibilityLabel() string {
	if r.vertical {
		return r.p.t("pdf.ruler.left")
	}
	return r.p.t("pdf.ruler.top")
}

// AccessibilityRole la anuncia como un botón: con Intro pone una guía.
func (r *reglaDelVisor) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// Cursor es el de llevar una raya de un lado a otro.
func (r *reglaDelVisor) Cursor() desktop.Cursor {
	if r.vertical {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}

// Dragged busca la página que hay debajo del puntero.
func (r *reglaDelVisor) Dragged(e *fyne.DragEvent) {
	x, y := e.Position.X, e.Position.Y-gruesoDeRegla
	if r.vertical {
		x, y = e.Position.X-gruesoDeRegla, e.Position.Y
	}
	r.saca, r.puesta = nil, nil
	p, t := r.p, r.p.desplazar.Size()
	for _, h := range p.hojas {
		o := p.origenDeHoja(h)
		ancho, alto := MedidaPapel(h.pagina, h.zoom)
		if x < max(o.X, 0) || y < max(o.Y, 0) || x > min(o.X+ancho, t.Width) || y > min(o.Y+alto, t.Height) {
			continue
		}
		suelta, origen := y-o.Y, o.Y
		if r.vertical {
			suelta, origen = x-o.X, o.X
		}
		g := guia{pagina: h.Numero(), vertical: r.vertical, en: p.guiaEn(float64(suelta) / h.zoom)}
		donde := origen + float32(g.en*h.zoom)
		r.saca, r.puesta = &donde, &g
	}
	r.Refresh()
}

// DragEnd la pone donde se suelta; fuera de una página, no pone ninguna.
func (r *reglaDelVisor) DragEnd() {
	g := r.puesta
	r.CancelarArrastre()
	if g != nil {
		r.p.ponerGuia(*g, false)
	}
}

// CancelarArrastre la deja sin sacar.
func (r *reglaDelVisor) CancelarArrastre() {
	r.saca, r.puesta = nil, nil
	r.Refresh()
}

// FocusGained la marca con el anillo.
func (r *reglaDelVisor) FocusGained() { r.enfocada = true; r.Refresh() }

// FocusLost le quita el anillo.
func (r *reglaDelVisor) FocusLost() { r.enfocada = false; r.Refresh() }

// TypedRune no hace nada.
func (r *reglaDelVisor) TypedRune(rune) {}

// TypedKey pone una guía en medio de lo que se ve de la página.
func (r *reglaDelVisor) TypedKey(e *fyne.KeyEvent) {
	h := r.p.hojaActual()
	if h == nil || e.Name != fyne.KeyReturn && e.Name != fyne.KeyEnter && e.Name != fyne.KeySpace {
		teclaAjena(r.p, r, e)
		return
	}
	ancho, alto := MedidaPapel(h.pagina, h.zoom)
	o, t := r.p.origenDeHoja(h), r.p.desplazar.Size()
	origen, largo, seVe := o.Y, alto, t.Height
	if r.vertical {
		origen, largo, seVe = o.X, ancho, t.Width
	}
	medio := (max(origen, 0)+min(origen+largo, seVe))/2 - origen
	r.p.ponerGuia(guia{pagina: h.Numero(), vertical: r.vertical, en: r.p.guiaEn(float64(medio) / h.zoom)}, true)
}

func (r *reglaDelVisor) CreateRenderer() fyne.WidgetRenderer {
	x := &reglaRenderer{r: r}
	x.rayas = canvas.NewRaster(x.pintar)
	x.rayas.ScaleMode = canvas.ImageScalePixels
	r.p.con(r.v, x.rehacer)
	return x
}

type reglaRenderer struct {
	r     *reglaDelVisor
	rayas *canvas.Raster
	objs  []fyne.CanvasObject
	// Lo que se pinta: dónde empieza la página, cuánto mide, cada cuánto va una raya y en
	// cuántas partes va lo que hay entre dos números. En píxeles.
	origen, largo, paso float64
	partes              int
	tinta               color.NRGBA
}

func (x *reglaRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (x *reglaRenderer) Objects() []fyne.CanvasObject { return x.objs }
func (x *reglaRenderer) Destroy()                     {}
func (x *reglaRenderer) Layout(fyne.Size)             { x.r.p.con(x.r.v, x.rehacer) }
func (x *reglaRenderer) Refresh() {
	x.r.p.con(x.r.v, x.rehacer)
	x.rayas.Refresh()
	canvas.Refresh(x.r)
}

// rehacer pone el fondo, el papel, las rayas, los números y lo que se esté sacando.
func (x *reglaRenderer) rehacer() {
	r, p := x.r, x.r.p
	x.objs = x.objs[:0]
	h := p.hojaActual()
	if h == nil || p.desplazar == nil {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	const g = gruesoDeRegla
	// En el móvil se coge desde más adentro de lo que se ve.
	banda := fyne.NewSize(r.Size().Width, g)
	ancho, alto := MedidaPapel(h.pagina, h.zoom)
	o, largo := p.origenDeHoja(h).X, ancho
	// cruz pone lo que mide `a` a lo largo desde `en`, y `b` a lo ancho desde `de`.
	cruz := func(q fyne.CanvasObject, en, a, de, b float32) {
		pos, tam := fyne.NewPos(en, de), fyne.NewSize(a, b)
		if r.vertical {
			pos, tam = fyne.NewPos(de, en), fyne.NewSize(b, a)
		}
		// Una vez: poner las rayas tumbadas y luego de pie las volvía a dibujar en cada colocación
		// y pedía otro fotograma, que las colocaba otra vez.
		q.Move(pos)
		q.Resize(tam)
		x.objs = append(x.objs, q)
	}
	seVe := banda.Width
	if r.vertical {
		banda = fyne.NewSize(g, r.Size().Height)
		o, largo, seVe = p.origenDeHoja(h).Y, alto, banda.Height
	}
	cruz(canvas.NewRectangle(tema.Color("bg-subtle", v)), 0, seVe, 0, g)
	desde, hasta := max(o, 0), min(o+largo, seVe)
	cruz(canvas.NewRectangle(tema.Color("surface", v)), desde, max(hasta-desde, 0), 0, g)
	cruz(canvas.NewRectangle(tema.Color("border", v)), 0, seVe, g-tema.Borde, tema.Borde)

	u := p.medidas.Unidad
	cada, partes := u.divisiones(h.zoom)
	x.tinta, x.origen, x.largo, x.partes = tema.Color("text-muted", v), float64(o), float64(largo), partes
	x.paso = float64(cada) * u.puntos() * h.zoom / float64(partes)
	cruz(x.rayas, 0, seVe, 0, g)
	entre := x.paso * float64(partes)
	for i := int(max(0, math.Floor(-x.origen/entre))); ; i++ {
		en := x.origen + float64(i)*entre
		if en > float64(hasta) {
			break
		}
		t := ui.Texto(strconv.Itoa(i*cada), letraDeRegla, ui.Normal, x.tinta)
		if r.vertical {
			ui.ColocarTexto(t, letraDeRegla, 2, float32(en)+1)
		} else {
			ui.ColocarTexto(t, letraDeRegla, float32(en)+3, 0)
		}
		if en > -float64(gruesoDeRegla) {
			x.objs = append(x.objs, t)
		}
	}
	if r.enfocada {
		q := canvas.NewRectangle(color.Transparent)
		q.StrokeColor, q.StrokeWidth = tema.Color("focus-ring", v), 2
		cruz(q, 1, seVe-2, 1, g-2)
	}
	if r.saca != nil {
		// Va a lo ancho de todo el visor: Fyne no recorta lo que se pinta fuera de la banda.
		t := p.desplazar.Size()
		q := canvas.NewRectangle(colorDeGuia)
		if r.vertical {
			q.Move(fyne.NewPos(g+*r.saca-rayaDeGuia/2, 0))
			q.Resize(fyne.NewSize(rayaDeGuia, t.Height))
		} else {
			q.Move(fyne.NewPos(0, g+*r.saca-rayaDeGuia/2))
			q.Resize(fyne.NewSize(t.Width, rayaDeGuia))
		}
		x.objs = append(x.objs, q)
	}
}

// pintar dibuja las rayas, que en un trazo por raya serían cientos de objetos.
func (x *reglaRenderer) pintar(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	a, fondo := w, h
	if x.r.vertical {
		a, fondo = h, w
	}
	if x.paso <= 0 || fondo <= 0 {
		return img
	}
	k := float64(fondo) / float64(gruesoDeRegla)
	fino := max(int(math.Round(k)), 1)
	for i := int(max(0, math.Ceil(-x.origen/x.paso))); ; i++ {
		en := int(math.Round((x.origen + float64(i)*x.paso) * k))
		if float64(i)*x.paso > x.largo+0.01 || en >= a {
			return img
		}
		alto := 6.0
		switch {
		case i%x.partes == 0:
			alto = float64(gruesoDeRegla)
		case i%x.partes*2 == x.partes:
			alto = 10
		}
		raya := image.Rect(en, fondo-int(alto*k), en+fino, fondo)
		if x.r.vertical {
			raya = image.Rect(fondo-int(alto*k), en, fondo, en+fino)
		}
		for y := raya.Min.Y; y < min(raya.Max.Y, h); y++ {
			for q := max(raya.Min.X, 0); q < min(raya.Max.X, w); q++ {
				img.SetNRGBA(q, max(y, 0), x.tinta)
			}
		}
	}
}

// ---- La cuadrícula ----

// generarCuadricula es el generador de su raster, a los píxeles que pide el lienzo.
func (h *Hoja) generarCuadricula(w, alto int) image.Image {
	h.mu.Lock()
	u, pag := h.cuadricula, h.pagina
	h.mu.Unlock()
	w, alto = acotarRaster(w, alto)
	img := image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(alto, 1)))
	if u == "" || w <= 0 || alto <= 0 {
		return img
	}
	paso, fuertes := u.cuadricula()
	tinta := colorDeCuadricula
	k := float64(w) / pag.Ancho
	raya := func(i int, r image.Rectangle) {
		c := tinta
		c.A = 51
		if i%fuertes == 0 {
			c.A = 115
		}
		for y := r.Min.Y; y < min(r.Max.Y, alto); y++ {
			for x := r.Min.X; x < min(r.Max.X, w); x++ {
				img.SetNRGBA(x, y, c)
			}
		}
	}
	fino := max(int(math.Round(k/max(h.zoom, zoomMinimo))), 1)
	for i := 1; float64(i)*paso < pag.Ancho; i++ {
		en := int(math.Round(float64(i) * paso * k))
		raya(i, image.Rect(en, 0, en+fino, alto))
	}
	for i := 1; float64(i)*paso < pag.Alto; i++ {
		en := int(math.Round(float64(i) * paso * k))
		raya(i, image.Rect(0, en, w, en+fino))
	}
	return img
}

// ---- Las guías ----

// ponerGuias cambia las de la hoja, con qué se ajusta y la cuadrícula («» es sin ella). La repinta
// quien llama.
func (h *Hoja) ponerGuias(g []*guiaPuesta, iman imanDeHoja, cuadricula unidad) {
	h.mu.Lock()
	h.iman, h.cuadricula = iman, cuadricula
	h.mu.Unlock()
	h.guias = g
}

// guiaPuesta es la que ya había de esa guía, que puede tener el teclado, o una nueva.
func (h *Hoja) guiaPuesta(p *Pantalla, g *guia) *guiaPuesta {
	for _, x := range h.guias {
		if x.g == g {
			return x
		}
	}
	x := &guiaPuesta{p: p, h: h, g: g}
	x.ExtendBaseWidget(x)
	return x
}

// guiaPuesta es una guía en su página: se arrastra, se mueve con las flechas y se quita con Supr o
// sacándola de la página.
type guiaPuesta struct {
	widget.BaseWidget
	p *Pantalla
	h *Hoja
	g *guia
	// Mientras se arrastra: dónde estaba y por dónde va el puntero.
	arrastrada    bool
	antes, puesta float64
	enfocada      bool
}

var (
	_ fyne.Draggable     = (*guiaPuesta)(nil)
	_ fyne.Focusable     = (*guiaPuesta)(nil)
	_ desktop.Cursorable = (*guiaPuesta)(nil)
)

// largo es hasta dónde puede ir.
func (x *guiaPuesta) largo() float64 {
	if x.g.vertical {
		return x.h.pagina.Ancho
	}
	return x.h.pagina.Alto
}

// colocar la pone en la hoja. Con el dedo se coge de un asa, por donde empieza a verse la
// página: la guía entera taparía media hoja al desplazarla.
func (x *guiaPuesta) colocar() {
	en := float32(x.g.en * x.h.zoom)
	ancho, alto := MedidaPapel(x.h.pagina, x.h.zoom)
	grueso := ui.SueloTactil(anchoDeGuia)
	desde, largo := float32(0), ancho
	if x.g.vertical {
		largo = alto
	}
	if ui.EsTactil() {
		var hasta float32
		desde, hasta = x.seVe()
		largo = min(hasta-desde, grueso)
	}
	if x.g.vertical {
		x.Move(fyne.NewPos(en-grueso/2, desde))
		x.Resize(fyne.NewSize(grueso, largo))
		return
	}
	x.Move(fyne.NewPos(desde, en-grueso/2))
	x.Resize(fyne.NewSize(largo, grueso))
}

// seVe es el trozo de la guía que asoma en el visor, en píxeles de la hoja.
func (x *guiaPuesta) seVe() (desde, hasta float32) {
	ancho, alto := MedidaPapel(x.h.pagina, x.h.zoom)
	var o fyne.Position
	var t fyne.Size
	x.p.enSuVentana(x.h, func() { o, t = x.p.origenDeHoja(x.h), x.p.desplazar.Size() })
	if x.g.vertical {
		return max(-o.Y, 0), max(min(alto, t.Height-o.Y), 0)
	}
	return max(-o.X, 0), max(min(ancho, t.Width-o.X), 0)
}

func (x *guiaPuesta) mover(en float64) {
	x.g.en = en
	x.colocar()
	x.Refresh()
}

// Dragged la lleva con el puntero.
func (x *guiaPuesta) Dragged(e *fyne.DragEvent) {
	if !x.arrastrada {
		x.arrastrada, x.antes, x.puesta = true, x.g.en, x.g.en
	}
	delta := e.Dragged.DY
	if x.g.vertical {
		delta = e.Dragged.DX
	}
	x.puesta += float64(delta) / x.h.zoom
	x.mover(x.p.guiaEn(x.puesta))
}

// DragEnd la deja ahí, o la quita si está fuera de la página.
func (x *guiaPuesta) DragEnd() {
	if !x.arrastrada {
		return
	}
	x.arrastrada = false
	if x.g.en < 0 || x.g.en > x.largo() {
		x.p.quitarGuia(x.g)
		return
	}
	x.p.refrescarGuias()
	x.Refresh()
}

// CancelarArrastre la devuelve a donde estaba.
func (x *guiaPuesta) CancelarArrastre() {
	if x.arrastrada {
		x.arrastrada = false
		x.mover(x.antes)
	}
}

// Cursor es el de llevar una raya de un lado a otro.
func (x *guiaPuesta) Cursor() desktop.Cursor {
	if x.g.vertical {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}

// FocusGained enseña dónde está.
func (x *guiaPuesta) FocusGained() { x.enfocada = true; x.Refresh() }

// FocusLost deja solo la raya.
func (x *guiaPuesta) FocusLost() { x.enfocada = false; x.Refresh() }

// TypedRune no hace nada.
func (x *guiaPuesta) TypedRune(rune) {}

// TypedKey la mueve con las flechas (de diez en diez con Mayúsculas) y la quita con Supr.
func (x *guiaPuesta) TypedKey(e *fyne.KeyEvent) {
	menos, mas := fyne.KeyUp, fyne.KeyDown
	if x.g.vertical {
		menos, mas = fyne.KeyLeft, fyne.KeyRight
	}
	paso := x.p.medidas.Unidad.flecha()
	if mayusculas() {
		paso *= 10
	}
	switch e.Name {
	case menos:
		x.mover(max(x.g.en-paso, 0))
		x.p.refrescarGuias()
	case mas:
		x.mover(min(x.g.en+paso, x.largo()))
		x.p.refrescarGuias()
	case fyne.KeyDelete, fyne.KeyBackspace:
		if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil {
			c.Unfocus() // las teclas vuelven a ser del documento
		}
		x.p.quitarGuia(x.g)
	default:
		teclaAjena(x.p, x, e)
	}
}

func (x *guiaPuesta) medida() string {
	return x.p.medidas.Unidad.medida(x.g.en, i18n.Locale(x.p.Idioma))
}

// AccessibilityLabel dice cuál es, dónde está y cómo se mueve.
func (x *guiaPuesta) AccessibilityLabel() string {
	clave := "pdf.guide.y"
	if x.g.vertical {
		clave = "pdf.guide.x"
	}
	return x.p.t(clave) + ", " + x.medida() + ". " + x.p.t("pdf.guide.keys")
}

func (x *guiaPuesta) CreateRenderer() fyne.WidgetRenderer {
	r := &guiaRenderer{x: x}
	r.rehacer()
	return r
}

type guiaRenderer struct {
	x    *guiaPuesta
	objs []fyne.CanvasObject
}

func (r *guiaRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *guiaRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *guiaRenderer) Destroy()                     {}
func (r *guiaRenderer) Layout(fyne.Size)             { r.rehacer() }
func (r *guiaRenderer) Refresh() {
	r.rehacer()
	canvas.Refresh(r.x)
}

// rehacer pinta la raya de lado a lado de la página y, mientras se lleva o se enfoca, dónde está.
func (r *guiaRenderer) rehacer() {
	x := r.x
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho, alto := MedidaPapel(x.h.pagina, x.h.zoom)
	pos, t := x.Position(), x.Size()
	raya := canvas.NewRectangle(colorDeGuia)
	desde, _ := x.seVe()
	var rotulo fyne.Position
	if x.g.vertical {
		raya.Move(fyne.NewPos((t.Width-rayaDeGuia)/2, -pos.Y))
		raya.Resize(fyne.NewSize(rayaDeGuia, alto))
		rotulo = fyne.NewPos(t.Width/2+4, desde-pos.Y+4)
	} else {
		raya.Move(fyne.NewPos(-pos.X, (t.Height-rayaDeGuia)/2))
		raya.Resize(fyne.NewSize(ancho, rayaDeGuia))
		rotulo = fyne.NewPos(desde-pos.X+4, t.Height/2+4)
	}
	r.objs = append(r.objs[:0], raya)
	if x.enfocada {
		q := canvas.NewRectangle(color.Transparent)
		q.StrokeColor, q.StrokeWidth, q.CornerRadius = tema.Color("focus-ring", v), 2, 2
		q.Resize(t)
		r.objs = append(r.objs, q)
	}
	if !x.enfocada && !x.arrastrada && !ui.EsTactil() {
		return
	}
	texto := ui.Texto(x.medida(), letraDeRegla, ui.Normal, tema.Color("text", v))
	m := ui.Medir(texto.Text, letraDeRegla, ui.Normal)
	fondo := canvas.NewRectangle(tema.Color("surface", v))
	fondo.StrokeColor, fondo.StrokeWidth, fondo.CornerRadius = tema.Color("border", v), tema.Borde, 3
	fondo.Move(rotulo)
	fondo.Resize(fyne.NewSize(m.Width+8, letraDeRegla.Linea+4))
	ui.ColocarTexto(texto, letraDeRegla, rotulo.X+4, rotulo.Y+2)
	r.objs = append(r.objs, fondo, texto)
}
