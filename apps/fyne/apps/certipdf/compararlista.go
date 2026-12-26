// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La lista de lo que cambia entre dos documentos: el `CambiosComparados.tsx` de la web.

// trozoDicho es un trozo de lo que cambia, con su aspecto.
type trozoDicho struct {
	texto, token               string
	fuerte, tachado, subrayado bool
}

// tramos son lo que cambia y lo que lo rodea. Lo que dice el motor llega recortado y sin espacios
// en los bordes.
func (c *cambioVisto) tramos(t Traductor) (out []trozoDicho) {
	if c.Tipo == cambiaLaPagina {
		return []trozoDicho{{texto: c.enUnaFrase(t), token: "text"}}
	}
	if c.Campo != "" {
		out = append(out, trozoDicho{texto: c.Campo + ":", token: "text", fuerte: true})
	}
	if c.Antes != "" {
		out = append(out, trozoDicho{texto: "…" + c.Antes, token: "text"})
	}
	if c.Hace != seAnade && c.Hace != seMueve && c.A.Texto != "" {
		out = append(out, trozoDicho{texto: c.A.Texto, token: "danger-text", tachado: true})
	}
	if c.Hace != seQuita && c.B.Texto != "" {
		token := "success-text"
		if c.Hace == seMueve {
			token = "info-text"
		}
		out = append(out, trozoDicho{texto: c.B.Texto, token: token, subrayado: true})
	}
	if c.Despues != "" {
		out = append(out, trozoDicho{texto: c.Despues + "…", token: "text"})
	}
	return out
}

// medidorDeLetras mide letra a letra y se acuerda: con miles de cambios, medir cada línea entera se
// nota al abrir.
type medidorDeLetras [2]map[rune]float32

func (m *medidorDeLetras) ancho(s string, fuerte bool) (w float32) {
	i, peso := 0, ui.Normal
	if fuerte {
		i, peso = 1, ui.Medio
	}
	if m[i] == nil {
		m[i] = map[rune]float32{}
	}
	for _, r := range s {
		x, ok := m[i][r]
		if !ok {
			x = ui.Medir(string(r), tema.TextoXS, peso).Width
			m[i][r] = x
		}
		w += x
	}
	return w
}

// letrasPuestas es lo que va seguido en una línea con el mismo aspecto.
type letrasPuestas struct {
	trozoDicho
	x     float32
	linea int
}

// repartir reparte los tramos en líneas de ese ancho, con un espacio entre uno y otro; con tope, lo
// que no cabe se queda en puntos suspensivos.
func (m *medidorDeLetras) repartir(ts []trozoDicho, ancho float32, tope int) (out []letrasPuestas, lineas int) {
	var x float32
	linea := 0
	for _, t := range ts {
		espacio := m.ancho(" ", t.fuerte)
		sigue := false // la última puesta es de este trozo y de esta línea
		for _, w := range m.partidas(strings.Fields(t.texto), t.fuerte, ancho) {
			mide := m.ancho(w, t.fuerte)
			if x > 0 && x+espacio+mide > ancho {
				if linea+1 == tope {
					return m.conPuntos(out, ancho), tope
				}
				x, linea, sigue = 0, linea+1, false
			}
			if x > 0 {
				x += espacio
			}
			if sigue {
				out[len(out)-1].texto += " " + w
			} else {
				puesta := letrasPuestas{trozoDicho: t, x: x, linea: linea}
				puesta.texto = w
				out = append(out, puesta)
				sigue = true
			}
			x += mide
		}
	}
	return out, linea + 1
}

// partidas son las palabras, y en trozos la que no cabe en una línea: una dirección, o una lengua
// que no lleva espacios.
func (m *medidorDeLetras) partidas(palabras []string, fuerte bool, ancho float32) []string {
	out := make([]string, 0, len(palabras))
	for _, w := range palabras {
		if m.ancho(w, fuerte) <= ancho {
			out = append(out, w)
			continue
		}
		var trozo strings.Builder
		var x float32
		for _, r := range w {
			mide := m.ancho(string(r), fuerte)
			if x > 0 && x+mide > ancho {
				out = append(out, trozo.String())
				trozo.Reset()
				x = 0
			}
			trozo.WriteRune(r)
			x += mide
		}
		out = append(out, trozo.String())
	}
	return out
}

func (m *medidorDeLetras) conPuntos(out []letrasPuestas, ancho float32) []letrasPuestas {
	u := &out[len(out)-1]
	letras := []rune(strings.TrimSuffix(u.texto, "…"))
	for len(letras) > 0 && u.x+m.ancho(string(letras)+"…", u.fuerte) > ancho {
		letras = letras[:len(letras)-1]
	}
	u.texto = string(letras) + "…"
	return out
}

// ---- La lista ----

// renglonesPorCambio son los que se ven del que no se mira.
const renglonesPorCambio = 3

// listaDeCambios se recorre con las flechas y es una sola parada del tabulador. Puede haber miles:
// solo existen las filas que se ven.
type listaDeCambios struct {
	widget.BaseWidget
	v         *vistaComparada
	desplazar *container.Scroll
	dentro    *fyne.Container
	letras    medidorDeLetras
	ancho     float32
	// cuales son los que dejan ver los filtros, y cimas, dónde empieza cada uno y dónde acaba el
	// último.
	cuales []int
	cimas  []float32
	filas  map[int]*filaDeCambio
	// altos son los de las que no se miran, que no cambian al pasar de una a otra.
	altos    map[int]float32
	enfocada bool
}

var (
	_ fyne.Focusable  = (*listaDeCambios)(nil)
	_ fyne.Accessible = (*listaDeCambios)(nil)
)

func nuevaListaDeCambios(v *vistaComparada) *listaDeCambios {
	l := &listaDeCambios{v: v, filas: map[int]*filaDeCambio{}}
	l.dentro = container.New(altoDeLista{l})
	l.desplazar = container.NewVScroll(l.dentro)
	l.desplazar.OnScrolled = func(fyne.Position) { l.mirar() }
	l.ExtendBaseWidget(l)
	return l
}

type altoDeLista struct{ l *listaDeCambios }

func (a altoDeLista) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, a.l.alto()+2*tema.Espacio(1))
}
func (altoDeLista) Layout([]fyne.CanvasObject, fyne.Size) {}

func (l *listaDeCambios) alto() float32 {
	if len(l.cimas) == 0 {
		return 0
	}
	return l.cimas[len(l.cimas)-1]
}

func (l *listaDeCambios) CreateRenderer() fyne.WidgetRenderer {
	return &listaDeCambiosRenderer{l: l, dentro: container.NewThemeOverride(l.desplazar, temaVisor{})}
}

type listaDeCambiosRenderer struct {
	l      *listaDeCambios
	dentro fyne.CanvasObject
}

func (r *listaDeCambiosRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *listaDeCambiosRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.dentro} }
func (r *listaDeCambiosRenderer) Refresh()                     { canvas.Refresh(r.l) }
func (r *listaDeCambiosRenderer) Destroy()                     {}

func (r *listaDeCambiosRenderer) Layout(t fyne.Size) {
	r.dentro.Resize(t)
	if ancho := t.Width - 2*tema.Espacio(1); ancho > 0 && ancho != r.l.ancho {
		r.l.ancho = ancho
		r.l.alDia()
	} else {
		r.l.mirar()
	}
}

// alDia vuelve a hacer las filas: han cambiado los filtros, los documentos o el ancho.
func (l *listaDeCambios) alDia() {
	l.cuales, l.altos = l.v.visibles(), map[int]float32{}
	clear(l.filas)
	l.medir()
	l.aLaVista()
}

func (l *listaDeCambios) medir() {
	if l.ancho <= 0 {
		return
	}
	l.cimas = make([]float32, 1, len(l.cuales)+1)
	for i, cual := range l.cuales {
		alto, ok := l.altos[cual]
		if !ok || cual == l.v.actual {
			alto = l.nueva(cual).MinSize().Height
		}
		if cual != l.v.actual {
			l.altos[cual] = alto
		}
		l.cimas = append(l.cimas, l.cimas[i]+alto)
	}
	l.desplazar.Refresh()
}

// elegir pasa a otro: el de antes encoge y este se despliega.
func (l *listaDeCambios) elegir() {
	clear(l.filas)
	l.medir()
	l.aLaVista()
	l.Refresh()
}

func (l *listaDeCambios) puesto() int { return slices.Index(l.cuales, l.v.actual) }

// aLaVista desplaza lo justo para que se vea el que se mira.
func (l *listaDeCambios) aLaVista() {
	if i, alto := l.puesto(), l.desplazar.Size().Height; i >= 0 && i+1 < len(l.cimas) && alto > 0 {
		y := l.desplazar.Offset.Y
		m := 2 * tema.Espacio(1)
		if l.cimas[i+1]+m > y+alto {
			y = l.cimas[i+1] + m - alto
		}
		l.desplazar.ScrollToOffset(fyne.NewPos(0, min(y, l.cimas[i])))
	}
	l.mirar()
}

func (l *listaDeCambios) nueva(cual int) *filaDeCambio {
	f := &filaDeCambio{l: l, cual: cual}
	f.ExtendBaseWidget(f)
	f.montar()
	return f
}

func (l *listaDeCambios) mirar() {
	if l.ancho <= 0 || len(l.cimas) != len(l.cuales)+1 {
		return
	}
	y, alto := l.desplazar.Offset.Y, l.desplazar.Size().Height
	var objs []fyne.CanvasObject
	for i, cual := range l.cuales {
		if l.cimas[i+1] < y || l.cimas[i] > y+alto {
			delete(l.filas, cual)
			continue
		}
		f := l.filas[cual]
		if f == nil {
			f = l.nueva(cual)
			l.filas[cual] = f
		}
		f.Move(fyne.NewPos(tema.Espacio(1), tema.Espacio(1)+l.cimas[i]))
		f.Resize(fyne.NewSize(l.ancho, l.cimas[i+1]-l.cimas[i]))
		objs = append(objs, f)
		if len(f.mandos) > 0 {
			f.colocarMandos()
			objs = append(objs, f.mandos...)
		}
	}
	l.dentro.Objects = objs
	l.dentro.Refresh()
}

func (l *listaDeCambios) FocusGained() { l.enfocada = true; l.repintarElegida() }
func (l *listaDeCambios) FocusLost()   { l.enfocada = false; l.repintarElegida() }

func (l *listaDeCambios) repintarElegida() {
	if f := l.filas[l.v.actual]; f != nil {
		f.Refresh()
	}
}

func (l *listaDeCambios) TypedRune(r rune) { ui.SubirRuna(l.lienzo(), r) }

func (l *listaDeCambios) TypedKey(e *fyne.KeyEvent) {
	i := l.puesto()
	switch e.Name {
	case fyne.KeyDown:
		i++
	case fyne.KeyUp:
		i--
	case fyne.KeyHome:
		i = 0
	case fyne.KeyEnd:
		i = len(l.cuales) - 1
	default:
		if !ui.SubirEscape(l, e) {
			ui.SubirTecla(l.lienzo(), e)
		}
		return
	}
	if i >= 0 && i < len(l.cuales) {
		l.v.ir(l.cuales[i], nil)
	}
}

func (l *listaDeCambios) lienzo() fyne.Canvas {
	return fyne.CurrentApp().Driver().CanvasForObject(l)
}

// AccessibilityLabel dice cuál se mira: las flechas pasan de uno a otro sin mover el foco.
func (l *listaDeCambios) AccessibilityLabel() string {
	return l.v.p.t("pdf.compare.list") + ". " + l.v.dondeSeEsta()
}

func (l *listaDeCambios) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// ---- Una fila ----

type filaDeCambio struct {
	widget.BaseWidget
	l    *listaDeCambios
	cual int
	// letras y lineas son lo que cambia, ya repartido.
	letras []letrasPuestas
	lineas int
	// mandos van a donde estaba y a donde está, si no se ve de una vez.
	mandos []fyne.CanvasObject
	encima bool
}

var (
	_ fyne.Tappable     = (*filaDeCambio)(nil)
	_ fyne.Accessible   = (*filaDeCambio)(nil)
	_ desktop.Hoverable = (*filaDeCambio)(nil)
)

func (f *filaDeCambio) cambio() *cambioVisto { return &f.l.v.k.cambios[f.cual] }
func (f *filaDeCambio) elegida() bool        { return f.cual == f.l.v.actual }

var pxFilaDeCambio, pyFilaDeCambio = tema.Espacio(2), tema.Espacio(1.5)

func (f *filaDeCambio) montar() {
	l, c, p := f.l, f.cambio(), f.l.v.p
	tope := renglonesPorCambio
	if f.elegida() {
		tope = 0
	}
	f.letras, f.lineas = l.letras.repartir(c.tramos(p.t), l.ancho-2*pxFilaDeCambio, tope)
	if len(f.letras) == 0 {
		f.lineas = 0
	}
	if !f.elegida() || !c.enDosFilas() {
		return
	}
	for _, x := range []struct {
		lado  ladoComparado
		clave string
	}{{elPrimero, "pdf.compare.before"}, {elSegundo, "pdf.compare.after"}} {
		n := l.v.nombrePagina(x.lado, c.paginas(x.lado)[0])
		b := botonPanel(p.tv(x.clave, i18n.Vars{"n": n}), tema.TextoXS, tema.Espacio(1), func() { l.v.ir(f.cual, &x.lado) })
		b.FondoEncima, b.Sobre = "surface", "selected"
		f.mandos = append(f.mandos, paraElDedo(b))
	}
}

// altoDelCambio es lo que ocupa sin los mandos.
func (f *filaDeCambio) altoDelCambio() float32 {
	return ui.SueloTactil(tema.Texto2XS.Linea + float32(f.lineas)*tema.TextoXS.Linea + 2*pyFilaDeCambio)
}

func (f *filaDeCambio) reparto() ui.FilaAuto {
	return ui.FilaAuto{Hueco: tema.Espacio(1.5), Derecha: len(f.mandos), Partir: true, SaltoFila: tema.Espacio(1.5)}
}

func (f *filaDeCambio) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	alto := f.altoDelCambio()
	if len(f.mandos) > 0 {
		alto += f.reparto().AltoCon(f.mandos, f.l.ancho-2*pxFilaDeCambio) + tema.Espacio(2)
	}
	return fyne.NewSize(f.l.ancho, alto)
}

func (f *filaDeCambio) colocarMandos() {
	ancho := f.l.ancho - 2*pxFilaDeCambio
	f.reparto().Layout(f.mandos, fyne.NewSize(ancho, f.reparto().AltoCon(f.mandos, ancho)))
	for _, m := range f.mandos {
		m.Move(m.Position().Add(f.Position()).AddXY(pxFilaDeCambio, f.altoDelCambio()))
	}
}

func (f *filaDeCambio) Tapped(*fyne.PointEvent) {
	if c := f.l.lienzo(); c != nil && !ui.EsTactil() {
		c.Focus(f.l)
	}
	f.l.v.ir(f.cual, nil)
}

func (f *filaDeCambio) MouseIn(*desktop.MouseEvent)    { f.encima = true; f.Refresh() }
func (f *filaDeCambio) MouseMoved(*desktop.MouseEvent) {}
func (f *filaDeCambio) MouseOut()                      { f.encima = false; f.Refresh() }

func (f *filaDeCambio) AccessibilityLabel() string {
	return f.cambio().enUnaFrase(f.l.v.p.t) + ". " + f.donde()
}

func (f *filaDeCambio) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// donde es en qué página está.
func (f *filaDeCambio) donde() string {
	c, v := f.cambio(), f.l.v
	lado := c.principal()
	switch suyas := c.paginas(lado); len(suyas) {
	case 0:
		return ""
	case 1:
		return v.p.tv("pdf.page.n", i18n.Vars{"n": v.nombrePagina(lado, suyas[0])})
	default:
		return v.p.t("pdf.panel.pages") + ": " + strconv.Itoa(len(suyas))
	}
}

func (f *filaDeCambio) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaDeCambioRenderer{f: f, fondo: canvas.NewRectangle(color.Transparent), aro: ui.NuevoAro(tema.RadioMD, ui.SinHueco, v).Abierto()}
	r.fondo.CornerRadius = tema.RadioMD
	r.montar(v)
	r.Refresh()
	return r
}

type filaDeCambioRenderer struct {
	f     *filaDeCambio
	fondo *canvas.Rectangle
	aro   *ui.Aro
	// cabeza es qué le pasa, de qué es y dónde está; letras, lo que cambia.
	cabeza [3]*canvas.Text
	letras []*canvas.Text
	v      tema.Variante
}

func (r *filaDeCambioRenderer) montar(v tema.Variante) {
	c, t := r.f.cambio(), r.f.l.v.p.t
	marca, que := marcasDeCambio[c.Hace], ""
	if k := c.claveDeQue(); k != "" {
		que = t(k)
	}
	r.v = v
	r.cabeza = [3]*canvas.Text{
		ui.Texto(t(marca.clave), tema.Texto2XS, ui.SemiNegrita, tema.Color(marca.tinta, v)),
		ui.Texto(que, tema.Texto2XS, ui.Normal, tema.Color("text-muted", v)),
		ui.Texto(r.f.donde(), tema.Texto2XS, ui.Normal, tema.Color("text-muted", v)),
	}
	r.letras = r.letras[:0]
	for _, x := range r.f.letras {
		peso := ui.Normal
		if x.fuerte {
			peso = ui.Medio
		}
		o := ui.Texto(x.texto, tema.TextoXS, peso, tema.Color(x.token, v))
		o.TextStyle.Underline, o.TextStyle.Strikethrough = x.subrayado, x.tachado
		r.letras = append(r.letras, o)
	}
}

func (r *filaDeCambioRenderer) MinSize() fyne.Size { return r.f.MinSize() }
func (r *filaDeCambioRenderer) Destroy()           {}

func (r *filaDeCambioRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.fondo}
	for _, x := range r.cabeza {
		objs = append(objs, x)
	}
	for _, x := range r.letras {
		objs = append(objs, x)
	}
	return append(objs, r.aro.Objetos()...)
}

func (r *filaDeCambioRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.aro.Colocar(t)
	hueco, der := tema.Espacio(2), t.Width-pxFilaDeCambio
	donde := r.cabeza[2]
	xDonde := der - ui.Medir(donde.Text, tema.Texto2XS, ui.Normal).Width
	ui.ColocarTexto(donde, tema.Texto2XS, xDonde, pyFilaDeCambio)
	hace := r.cabeza[0]
	ui.ColocarTexto(hace, tema.Texto2XS, pxFilaDeCambio, pyFilaDeCambio)
	xQue := pxFilaDeCambio + ui.Medir(hace.Text, tema.Texto2XS, ui.SemiNegrita).Width + hueco
	que := ""
	if k := r.f.cambio().claveDeQue(); k != "" {
		que = r.f.l.v.p.t(k)
	}
	ui.Truncar(r.cabeza[1], que, tema.Texto2XS, ui.Normal, max(xDonde-hueco-xQue, 0))
	ui.ColocarTexto(r.cabeza[1], tema.Texto2XS, xQue, pyFilaDeCambio)
	for i, x := range r.f.letras {
		ui.ColocarTexto(r.letras[i], tema.TextoXS, pxFilaDeCambio+x.x, pyFilaDeCambio+tema.Texto2XS.Linea+float32(x.linea)*tema.TextoXS.Linea)
	}
}

func (r *filaDeCambioRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if v != r.v {
		r.montar(v)
	}
	r.fondo.Hidden = !r.f.elegida() && !r.f.encima
	r.fondo.FillColor = tema.Color("bg-subtle", v)
	if r.f.elegida() {
		r.fondo.FillColor = tema.Color("selected", v)
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.f.elegida() && r.f.l.enfocada)
	r.Layout(r.f.Size())
	canvas.Refresh(r.f)
}
