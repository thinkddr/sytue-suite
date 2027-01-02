// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # Una figura en la hoja
//
// Es `FiguraDeHoja` de `sheets/Figura.tsx`: se arrastra para moverla y, elegida, enseña las asas
// de tamaño y de giro; con el foco, las flechas la mueven, con Mayús la agrandan, Intro escribe
// en ella y Supr la quita. Lo que se arrastra se guarda al soltar, de una vez.

// Medidas de las asas: `h-2.5 w-2.5`, centradas en la esquina y a `-top-6` del borde de arriba.
// Miden lo mismo a cualquier zoom, que son para agarrarlas.
const (
	ladoAsaFigura      float32 = 10
	agarreAsaFigura    float32 = 16
	separacionAsaGiro  float32 = 19
	interlineadoFigura         = 1.3
)

// Los gestos de una figura, tras los de un gráfico.
const (
	gestoGirar = gestoTamano + 1 + iota
	gestoAjuste
)

// TarjetaFigura es UNA figura de la hoja activa, por su id. Ocupa la envolvente de su caja
// girada; lo que se pulsa en ella fuera de la caja es de la rejilla.
type TarjetaFigura struct {
	widget.BaseWidget
	lz *Lienzo
	id string

	// El arrastre en curso: qué se hace, cuánto se ha movido el puntero (px de la hoja) y cómo
	// queda la figura.
	modo      int
	dx, dy    float64
	viva      Figura
	cancelado bool
	// ajeno dice que el gesto en curso es de la rejilla.
	ajeno    bool
	enfocada bool
	// escribe es el editor de su texto, mientras se escribe en ella.
	escribe *ui.EditorPlano

	tamano, giro *asaFigura
	// amarillos son los que retocan la forma, y ajuste, el que mueve el que se arrastra.
	amarillos []*asaAmarilla
	ajuste    int
	// espejo es la imagen de otra en un panel que no es el activo (`division.go`).
	espejo bool
}

var (
	_ fyne.Widget         = (*TarjetaFigura)(nil)
	_ fyne.Draggable      = (*TarjetaFigura)(nil)
	_ desktop.Mouseable   = (*TarjetaFigura)(nil)
	_ fyne.Tappable       = (*TarjetaFigura)(nil)
	_ fyne.DoubleTappable = (*TarjetaFigura)(nil)
	_ fyne.Focusable      = (*TarjetaFigura)(nil)
	_ fyne.Disableable    = (*TarjetaFigura)(nil)
	_ fyne.Shortcutable   = (*TarjetaFigura)(nil)
	_ fyne.Accessible     = (*TarjetaFigura)(nil)
)

func nuevaTarjetaFigura(lz *Lienzo, id string) *TarjetaFigura {
	t := &TarjetaFigura{lz: lz, id: id}
	t.tamano, t.giro = nuevaAsaFigura(t, gestoTamano), nuevaAsaFigura(t, gestoGirar)
	t.ExtendBaseWidget(t)
	return t
}

// figura es la que se ve: con lo que lleve el arrastre en curso.
func (t *TarjetaFigura) figura() Figura {
	if t.modo != gestoNada {
		return t.viva
	}
	f, _ := t.lz.Libro.Figura(t.id)
	return f
}

func (t *TarjetaFigura) elegida() bool { return !t.espejo && t.lz.figuraElegida == t.id }

// colocar la pone en la hoja, y sus asas si es la elegida, y da lo que hay que pintar.
func (t *TarjetaFigura) colocar(vw vista) []fyne.CanvasObject {
	f, z := t.figura(), vw.z
	env := dibujo.Envolvente(fyne.NewSize(float32(f.W)*z, float32(f.H)*z), f.Rot)
	centro := vw.flota(float32(f.X+f.W/2), float32(f.Y+f.H/2))
	cx, cy := centro.X, centro.Y
	t.Move(fyne.NewPos(cx-env.Width/2, cy-env.Height/2))
	t.Resize(env)
	t.Refresh()
	if !t.elegida() || t.escribe != nil || t.lz.figurasFijas() {
		return []fyne.CanvasObject{t}
	}
	poner := func(a *asaFigura, x, y float64) {
		gx, gy := dibujo.Girar(x*float64(z), y*float64(z), f.Rot)
		if a.modo == gestoGirar { // su distancia al borde no sigue al zoom
			sx, sy := dibujo.Girar(0, -float64(separacionAsaGiro), f.Rot)
			gx, gy = gx+sx, gy+sy
		}
		lado := ui.SueloTactil(agarreAsaFigura)
		a.Move(fyne.NewPos(cx+float32(gx)-lado/2, cy+float32(gy)-lado/2))
		a.Resize(fyne.NewSquareSize(lado))
	}
	poner(t.tamano, f.W/2, f.H/2)
	poner(t.giro, 0, -f.H/2)
	objs := []fyne.CanvasObject{t, t.tamano, t.giro}
	for i, x := range f.retocable().Tiradores() {
		if i == len(t.amarillos) {
			t.amarillos = append(t.amarillos, nuevaAsaAmarilla(t))
		}
		a := t.amarillos[i]
		a.ajuste = x.N
		poner(&a.asaFigura, x.X, x.Y)
		objs = append(objs, a)
	}
	return objs
}

// retocable es la forma con sus tiradores amarillos; una imagen no tiene.
func (f Figura) retocable() dibujo.Retocable {
	return dibujo.Retocable{Forma: f.Shape, W: f.W, H: f.H, Grosor: f.StrokeWidth, Giro: f.Rot, VolteoH: f.FlipH, VolteoV: f.FlipV}
}

// ---- gestos ----

// enRejilla es ese punto de la tarjeta, visto desde la rejilla, y si le toca a ella: cae fuera de
// la caja girada.
func (t *TarjetaFigura) enRejilla(p fyne.Position) (fyne.Position, bool) {
	f, z, tam := t.figura(), float64(t.lz.Rejilla.z()), t.Size()
	x, y := dibujo.Girar(float64(p.X-tam.Width/2), float64(p.Y-tam.Height/2), -f.Rot)
	fuera := math.Abs(x) > f.W*z/2 || math.Abs(y) > f.H*z/2
	return p.Add(t.Position()), fuera
}

// tomar la elige y le da el foco. Lo que se estuviera escribiendo en la hoja se guarda antes.
func (t *TarjetaFigura) tomar() {
	t.lz.guardarEdicion()
	t.lz.elegirFigura(t.id)
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
}

func (t *TarjetaFigura) MouseDown(e *desktop.MouseEvent) {
	pos, ajeno := t.enRejilla(e.Position)
	if t.ajeno = ajeno; ajeno {
		en := *e
		en.Position = pos
		t.lz.Rejilla.MouseDown(&en)
		return
	}
	if t.escribe != nil {
		return
	}
	t.tomar()
	// Con Ctrl/⌘ se abre su enlace, como en una celda.
	if e.Button == desktop.MouseButtonPrimary && e.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0 {
		t.abrirEnlace()
	}
}

func (t *TarjetaFigura) abrirEnlace() {
	if href := t.figura().Link; href != "" {
		t.lz.Rejilla.abrirDestino(href)
	}
}

func (t *TarjetaFigura) MouseUp(e *desktop.MouseEvent) {
	if t.ajeno {
		t.lz.Rejilla.MouseUp(e)
	}
}

func (t *TarjetaFigura) Tapped(e *fyne.PointEvent) {
	if pos, ajeno := t.enRejilla(e.Position); ajeno {
		t.lz.Rejilla.Tapped(&fyne.PointEvent{Position: pos, AbsolutePosition: e.AbsolutePosition})
		return
	}
	if !t.enfocada && t.escribe == nil { // con el dedo no hay MouseDown
		t.tomar()
	}
}

// DoubleTapped escribe en la forma.
func (t *TarjetaFigura) DoubleTapped(e *fyne.PointEvent) {
	if pos, ajeno := t.enRejilla(e.Position); ajeno {
		t.lz.Rejilla.DoubleTapped(&fyne.PointEvent{Position: pos, AbsolutePosition: e.AbsolutePosition})
		return
	}
	t.escribir()
}

// Dragged la mueve. Con el dedo, primero hay que elegirla: si no, el gesto desplaza la hoja.
func (t *TarjetaFigura) Dragged(e *fyne.DragEvent) {
	if t.modo == gestoNada && !t.cancelado {
		_, ajeno := t.enRejilla(e.Position.Subtract(e.Dragged))
		t.ajeno = ajeno || esMovil() && !t.elegida()
	}
	if t.ajeno {
		en := *e
		en.Position = e.Position.Add(t.Position())
		t.lz.Rejilla.Dragged(&en)
		return
	}
	t.arrastrar(gestoMover, e.Dragged)
}

func (t *TarjetaFigura) DragEnd() {
	if t.ajeno {
		t.ajeno = false
		t.lz.Rejilla.DragEnd()
		return
	}
	t.soltar()
}

// arrastrar sigue un gesto: `d` es lo que se ha movido el puntero, en px de la pantalla.
func (t *TarjetaFigura) arrastrar(modo int, d fyne.Delta) {
	ini, ok := t.lz.Libro.Figura(t.id)
	if !ok || t.cancelado || t.escribe != nil || t.lz.figurasFijas() {
		return
	}
	if t.modo == gestoNada {
		t.modo, t.dx, t.dy = modo, 0, 0
	}
	z := float64(t.lz.Rejilla.z())
	t.dx, t.dy = t.dx+float64(d.DX)/z, t.dy+float64(d.DY)/z
	mayus := t.lz.Rejilla.mayus()
	t.viva = ini
	switch t.modo {
	case gestoMover:
		t.viva = ini.en(dibujo.Rect{X: ini.X + t.dx, Y: ini.Y + t.dy, W: ini.W, H: ini.H})
	case gestoGirar:
		// Desde el asa, que está encima de la figura: el ángulo del puntero es ya el giro.
		x, y := dibujo.Girar(0, -ini.H/2-float64(separacionAsaGiro)/z, ini.Rot)
		t.viva.Rot = dibujo.AnguloDelPuntero(0, 0, x+t.dx, y+t.dy)
		if mayus {
			t.viva.Rot = dibujo.Giro(dibujo.Redondo(t.viva.Rot/dibujo.PasoGiro) * dibujo.PasoGiro)
		}
	case gestoAjuste:
		t.viva.Shape = ini.retocable().Retocar(t.ajuste, t.dx, t.dy)
	case gestoTamano:
		// Una imagen guarda la proporción y una forma no; con Mayús, al revés, como en Excel.
		var proporcion float64
		if (ini.Kind == "image") != mayus {
			proporcion = ini.H / ini.W
		}
		t.viva = ini.en(dibujo.RedimensionarGirada(ini.rect(), ini.Rot, t.dx, t.dy, FiguraMin, FiguraMin, proporcion))
	}
	t.lz.Rejilla.Refresh()
}

// soltar guarda cómo ha quedado.
func (t *TarjetaFigura) soltar() {
	t.cancelado = false
	if t.modo == gestoNada {
		return
	}
	t.modo = gestoNada
	v := t.viva
	t.lz.cambiarFigura(t.id, func(f *Figura) {
		f.X, f.Y, f.W, f.H, f.Rot, f.Shape = v.X, v.Y, v.W, v.H, v.Rot, v.Shape
	})
	t.lz.Rejilla.Refresh()
}

// CancelarArrastre la deja como estaba.
func (t *TarjetaFigura) CancelarArrastre() {
	if t.modo == gestoNada {
		return
	}
	t.modo, t.cancelado = gestoNada, true
	t.lz.Rejilla.Refresh()
}

// ---- teclado ----

// Disabled saca del recorrido del foco a la imagen de un panel (`division.go`).
func (t *TarjetaFigura) Disabled() bool { return t.espejo }

// Enable y Disable no hacen nada: están por fyne.Disableable.
func (t *TarjetaFigura) Enable() {}

// Disable no hace nada.
func (t *TarjetaFigura) Disable() {}

func (t *TarjetaFigura) FocusGained() {
	t.enfocada = true
	t.lz.elegirFigura(t.id)
	t.Refresh()
}

func (t *TarjetaFigura) FocusLost() {
	t.enfocada = false
	t.CancelarArrastre()
	t.cancelado = false
	t.Refresh()
}

func (t *TarjetaFigura) TypedRune(rune) {}

func (t *TarjetaFigura) TypedKey(k *fyne.KeyEvent) {
	if ui.SubirEscape(t, k) {
		return
	}
	if k.Name == fyne.KeyEscape {
		t.lz.Rejilla.recuperarFoco()
		return
	}
	if t.lz.figurasFijas() {
		return
	}
	switch k.Name {
	case fyne.KeyDelete, fyne.KeyBackspace:
		t.lz.quitarFigura(t.id)
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeyF2:
		t.escribir()
	default:
		c, f := direccion(k.Name)
		if c == 0 && f == 0 {
			return
		}
		dx, dy, mayus := float64(c*PasoFigura), float64(f*PasoFigura), t.lz.Rejilla.mayus()
		t.lz.cambiarFigura(t.id, func(f *Figura) {
			if mayus {
				f.W, f.H = f.W+dx, f.H+dy
			} else {
				f.X, f.Y = f.X+dx, f.Y+dy
			}
		})
	}
}

// TypedShortcut son abrir su enlace, deshacer, rehacer y duplicar; lo demás es del editor (guardar, imprimir…).
func (t *TarjetaFigura) TypedShortcut(s fyne.Shortcut) {
	ctrl := fyne.KeyModifierShortcutDefault
	switch a := s.(type) {
	case *fyne.ShortcutUndo:
		t.lz.Deshacer(false)
	case *fyne.ShortcutRedo:
		t.lz.Deshacer(true)
	case *desktop.CustomShortcut:
		switch {
		case a.Modifier == fyne.KeyModifierAlt && (a.KeyName == fyne.KeyReturn || a.KeyName == fyne.KeyEnter):
			t.abrirEnlace()
		case a.Modifier == ctrl && a.KeyName == fyne.KeyD:
			t.lz.duplicarFigura(t.id)
		case a.Modifier == ctrl|fyne.KeyModifierShift && a.KeyName == fyne.KeyZ:
			t.lz.Deshacer(true)
		default:
			t.lz.Rejilla.Contexto.AtajoDelEditor(a)
		}
	}
}

// AccessibilityLabel es `rotuloFigura`: qué es, y lo que dice o lo que se ve en ella.
func (t *TarjetaFigura) AccessibilityLabel() string {
	f := t.figura()
	clase := t.lz.t("slides.box.image", nil)
	if x, ok := editor.FormaDe(f.Shape); ok && f.Kind == "shape" {
		clase = t.lz.t(x.Clave, nil)
	}
	dice := f.Alt
	if dice == "" {
		r := []rune(strings.Join(strings.Fields(f.Text), " "))
		dice = string(r[:min(len(r), 60)])
	}
	if dice == "" {
		return clase
	}
	return clase + ": " + dice
}

func (t *TarjetaFigura) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// ---- escribir en ella ----

// escribir abre su texto; Escape o salir de él lo guarda. Se escribe en derecho aunque la forma
// esté girada, como en PowerPoint.
func (t *TarjetaFigura) escribir() {
	f, ok := t.lz.Libro.Figura(t.id)
	if !ok || !f.conTexto() || t.escribe != nil || t.lz.figurasFijas() {
		return
	}
	t.lz.elegirFigura(t.id)
	ed := ui.NuevoEditorPlanoMultilinea(f.escalon(t.lz.Rejilla.z()), func(si bool) {
		if !si {
			t.guardarTexto()
		}
	})
	ed.Tecla = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyEscape {
			return false
		}
		t.guardarTexto()
		t.tomar()
		return true
	}
	ed.PonerTexto(f.Text)
	ed.AlCambiar(func(string) { t.Refresh() })
	t.escribe = ed
	t.lz.Rejilla.Refresh()
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(ed)
		ed.Seleccionar(0, len([]rune(f.Text)))
	}
}

func (t *TarjetaFigura) guardarTexto() {
	ed := t.escribe
	if ed == nil {
		return
	}
	t.escribe = nil
	t.lz.cambiarFigura(t.id, func(f *Figura) { f.Text = ed.Texto() })
	t.lz.Rejilla.Refresh()
}

// ---- pintar ----

// claveFigura es lo que decide el dibujo: si no cambia, no se rehace. El sitio no cuenta.
type claveFigura struct {
	f                          Figura
	z                          float32
	elegida, enfocada, escribe bool
	v                          tema.Variante
}

type figuraRenderer struct {
	t       *TarjetaFigura
	clave   claveFigura
	objetos []fyne.CanvasObject
}

func (t *TarjetaFigura) CreateRenderer() fyne.WidgetRenderer {
	r := &figuraRenderer{t: t}
	r.Refresh()
	return r
}

func (r *figuraRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *figuraRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *figuraRenderer) Destroy()                     {}
func (r *figuraRenderer) Layout(fyne.Size)             {}

func (r *figuraRenderer) Refresh() {
	t := r.t
	k := claveFigura{
		f: t.figura(), z: t.lz.Rejilla.z(), elegida: t.elegida(), enfocada: t.enfocada, escribe: t.escribe != nil,
		v: tema.De(fyne.CurrentApp().Settings().ThemeVariant()),
	}
	k.f.X, k.f.Y = 0, 0
	if k != r.clave {
		r.clave = k
		r.objetos = t.dibujo(k)
		canvas.Refresh(t)
	}
	if t.escribe != nil {
		t.colocarEditor(k)
	}
}

// dibujo son las primitivas de la figura, en coordenadas de la tarjeta.
func (t *TarjetaFigura) dibujo(k claveFigura) []fyne.CanvasObject {
	f := k.f
	if f.Kind == "" { // ya no está
		return nil
	}
	tam := fyne.NewSize(float32(f.W)*k.z, float32(f.H)*k.z)
	env := dibujo.Envolvente(tam, f.Rot)
	pos := fyne.NewPos((env.Width-tam.Width)/2, (env.Height-tam.Height)/2)
	opacidad := 1.0
	if f.Opacity != nil {
		opacidad = *f.Opacity
	}
	objs := dibujo.Aplicar(t.cuerpo(f, pos, tam, k), pos, tam, dibujo.Aspecto{
		Giro: f.Rot, VolteoH: f.FlipH, VolteoV: f.FlipV, Sombra: f.Shadow, Resplandor: f.Glow, Suave: f.Soft, Reflejo: f.Reflect, Interior: f.Inner, Bisel: f.Bevel, Opacidad: opacidad, K: k.z,
	})
	if t.escribe != nil {
		objs = append(objs, t.escribe.Objeto())
	} else {
		// El texto gira con la forma, pero no se voltea.
		objs = append(objs, dibujo.Aplicar(f.texto(pos, tam, k.z), pos, tam, dibujo.Aspecto{Giro: f.Rot, Reflejo: f.Reflect, Opacidad: opacidad, K: k.z})...)
	}
	if k.elegida {
		objs = append(objs, contorno(f, env, tam, k)...)
	}
	return objs
}

// cuerpo es la imagen o la forma, sin girar.
func (t *TarjetaFigura) cuerpo(f Figura, pos fyne.Position, tam fyne.Size, k claveFigura) []fyne.CanvasObject {
	if f.Kind == "shape" {
		d := iconos.DeSVG(dibujo.Forma{Forma: f.Shape, Relleno: f.Fill, Trazo: f.Stroke, Raya: f.Dash, Grosor: f.StrokeWidth}.SVG(f.W, f.H), tam).Objeto()
		d.Resize(tam)
		d.Move(pos)
		return []fyne.CanvasObject{d}
	}
	if o := dibujo.PintarImagen(f.Src, f.Tone, f.Crop, pos, tam, k.z); o != nil {
		return []fyne.CanvasObject{o}
	}
	// Una imagen que no se sabe leer (un SVG incrustado): su sitio, y qué va ahí.
	caja := ui.NuevaCaja(colorPapel("bg-subtle"), colorPapel("border"), tema.RadioSM)
	caja.Redimensionar(tam)
	objs := caja.Objetos()
	for _, o := range objs {
		o.Move(o.Position().Add(pos))
	}
	e := tema.Escalon{Tam: tema.TextoXS.Tam * k.z, Linea: tema.TextoXS.Linea * k.z}
	rotulo := t.lz.t("slides.box.image", nil)
	x := ui.Texto(rotulo, e, ui.Medio, colorPapel("text-muted"))
	ui.ColocarTexto(x, e, pos.X+(tam.Width-ui.Medir(rotulo, e, ui.Medio).Width)/2, pos.Y+(tam.Height-e.Linea)/2)
	return append(objs, x)
}

func (f Figura) escalon(z float32) tema.Escalon {
	tam := float32(f.letra()) * z
	return tema.Escalon{Tam: tam, Linea: tam * interlineadoFigura}
}

func (f Figura) peso() ui.Peso {
	if f.Bold {
		return ui.Negrita.Documento()
	}
	return ui.Normal.Documento()
}

// texto son las líneas del texto de la forma, sin girar: las que caben en su caja, y una siempre.
func (f Figura) texto(pos fyne.Position, tam fyne.Size, z float32) []fyne.CanvasObject {
	if f.Text == "" {
		return nil
	}
	e, peso, tinta := f.escalon(z), f.peso(), colorDe(f.Tinta())
	aire := AireFigura * z
	ancho, alto := max(tam.Width-2*aire, 1), tam.Height-2*aire
	var lineas []string
	for ln := range strings.SplitSeq(f.Text, "\n") {
		partes := ui.LineasDe(&ui.Parrafo{Texto: ln, Escalon: e, Peso: peso, PartirPalabras: true}, ancho)
		if len(partes) == 0 {
			partes = []string{""}
		}
		lineas = append(lineas, partes...)
	}
	lineas, baja := aspecto.Caben(lineas, float64(alto), float64(e.Linea), f.VAlign)
	y := pos.Y + aire + float32(baja)
	objs := make([]fyne.CanvasObject, 0, len(lineas))
	for i, ln := range lineas {
		x := pos.X + aire
		switch f.Align {
		case "left":
		case "right":
			x += ancho - ui.Medir(ln, e, peso).Width
		default:
			x += (ancho - ui.Medir(ln, e, peso).Width) / 2
		}
		o := ui.Texto(ln, e, peso, tinta)
		ui.ColocarTexto(o, e, x, y+float32(i)*e.Linea)
		objs = append(objs, o)
	}
	return objs
}

// colocarEditor pone el editor del texto en su sitio, tan alto como lo escrito.
func (t *TarjetaFigura) colocarEditor(k claveFigura) {
	f, z, env, ed := k.f, k.z, t.Size(), t.escribe
	ed.Escalon(f.escalon(z))
	tinta := colorDe(f.Tinta())
	ed.Tinta(tinta, tinta)
	aire := AireFigura * z
	ancho, alto := max(float32(f.W)*z-2*aire, 1), max(float32(f.H)*z-2*aire, 1)
	x, y := (env.Width-ancho)/2, (env.Height-alto)/2
	ed.Colocar(fyne.NewPos(x, y), fyne.NewSize(ancho, alto)) // el alto sale de cómo reparta en ese ancho
	cabe := min(ed.AltoTexto(), alto)
	switch f.VAlign {
	case "top":
	case "bottom":
		y += alto - cabe
	default:
		y += (alto - cabe) / 2
	}
	ed.Colocar(fyne.NewPos(x, y), fyne.NewSize(ancho, cabe))
}

// contorno es el `outline` de la elegida, girado con ella, y el palo de su asa de giro. Con el
// foco del teclado se ve más.
func contorno(f Figura, env, tam fyne.Size, k claveFigura) []fyne.CanvasObject {
	tinta := tema.Color("primary", k.v)
	punto := func(x, y float32) fyne.Position {
		gx, gy := dibujo.Girar(float64(x), float64(y), f.Rot)
		return fyne.NewPos(env.Width/2+float32(gx), env.Height/2+float32(gy))
	}
	raya := func(a, b fyne.Position, grosor float32) fyne.CanvasObject {
		l := canvas.NewLine(tinta)
		l.StrokeWidth, l.Position1, l.Position2 = grosor, a, b
		return l
	}
	w, h := tam.Width/2, tam.Height/2
	grosor := tema.Borde
	if k.enfocada {
		grosor = 2 * tema.Borde
	}
	esquinas := []fyne.Position{punto(-w, -h), punto(w, -h), punto(w, h), punto(-w, h)}
	objs := make([]fyne.CanvasObject, 0, 5)
	for i, p := range esquinas {
		objs = append(objs, raya(p, esquinas[(i+1)%4], grosor))
	}
	if !k.escribe {
		objs = append(objs, raya(punto(0, -h), punto(0, -h-separacionAsaGiro+ladoAsaFigura/2), tema.Borde))
	}
	return objs
}

// ---- las asas ----

// asaFigura es el asa de tamaño, la de giro o lo común de una amarilla.
type asaFigura struct {
	widget.BaseWidget
	t            *TarjetaFigura
	modo, ajuste int
}

var (
	_ fyne.Draggable     = (*asaFigura)(nil)
	_ desktop.Mouseable  = (*asaFigura)(nil)
	_ fyne.Tappable      = (*asaFigura)(nil)
	_ desktop.Cursorable = (*asaFigura)(nil)
	_ fyne.Accessible    = (*asaFigura)(nil)
)

func nuevaAsaFigura(t *TarjetaFigura, modo int) *asaFigura {
	a := &asaFigura{t: t, modo: modo}
	a.ExtendBaseWidget(a)
	return a
}

// MouseDown y Tapped se quedan el clic, que si no sería de la celda de debajo.
func (a *asaFigura) MouseDown(*desktop.MouseEvent) { a.t.tomar() }
func (a *asaFigura) MouseUp(*desktop.MouseEvent)   {}
func (a *asaFigura) Tapped(*fyne.PointEvent)       {}
func (a *asaFigura) DragEnd()                      { a.t.soltar() }
func (a *asaFigura) CancelarArrastre()             { a.t.CancelarArrastre() }
func (a *asaFigura) Cursor() desktop.Cursor        { return desktop.PointerCursor }

func (a *asaFigura) Dragged(e *fyne.DragEvent) {
	a.t.ajuste = a.ajuste
	a.t.arrastrar(a.modo, e.Dragged)
}

func (a *asaFigura) AccessibilityLabel() string {
	switch a.modo {
	case gestoGirar:
		return a.t.lz.t("slides.box.rotate", nil)
	case gestoAjuste:
		return a.t.lz.t("slides.shape.adjust", i18n.Vars{"n": a.ajuste + 1})
	}
	return a.t.lz.t("slides.box.resize", nil)
}

func (a *asaFigura) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (a *asaFigura) CreateRenderer() fyne.WidgetRenderer {
	radio := float32(2)
	if a.modo != gestoTamano {
		radio = ladoAsaFigura / 2
	}
	r := &asaFiguraRenderer{a: a, caja: canvas.NewRectangle(Papel)}
	r.caja.StrokeWidth, r.caja.CornerRadius = 1.5, radio
	r.Refresh()
	return r
}

// asaAmarilla es un tirador amarillo. Coge el foco con el tabulador, desde la figura, y las flechas lo
// mueven, como en la web; lo demás del teclado es de la figura.
type asaAmarilla struct {
	asaFigura
	enfocada bool
}

var (
	_ fyne.Focusable    = (*asaAmarilla)(nil)
	_ fyne.Shortcutable = (*asaAmarilla)(nil)
)

func nuevaAsaAmarilla(t *TarjetaFigura) *asaAmarilla {
	a := &asaAmarilla{asaFigura: asaFigura{t: t, modo: gestoAjuste}}
	a.ExtendBaseWidget(a)
	return a
}

func (a *asaAmarilla) FocusGained()                  { a.enfocada = true; a.Refresh() }
func (a *asaAmarilla) FocusLost()                    { a.enfocada = false; a.Refresh() }
func (a *asaAmarilla) TypedRune(rune)                {}
func (a *asaAmarilla) TypedShortcut(s fyne.Shortcut) { a.t.TypedShortcut(s) }

func (a *asaAmarilla) TypedKey(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyEscape {
		a.t.tomar()
		return
	}
	forma, ok := a.t.figura().retocable().Empujar(a.ajuste, k.Name, a.t.lz.Rejilla.mayus())
	if !ok {
		a.t.TypedKey(k)
		return
	}
	if !a.t.lz.figurasFijas() {
		a.t.lz.cambiarFigura(a.t.id, func(f *Figura) { f.Shape = forma })
	}
}

func (a *asaAmarilla) CreateRenderer() fyne.WidgetRenderer {
	r := &asaAmarillaRenderer{asaFiguraRenderer: asaFiguraRenderer{a: &a.asaFigura, caja: canvas.NewRectangle(Papel)}, amarilla: a}
	r.caja.CornerRadius = ladoAsaFigura / 2
	r.Refresh()
	return r
}

type asaAmarillaRenderer struct {
	asaFiguraRenderer
	amarilla *asaAmarilla
}

// Refresh le pone un aro más grueso, del color del foco, si lo tiene.
func (r *asaAmarillaRenderer) Refresh() {
	r.asaFiguraRenderer.Refresh()
	if r.amarilla.enfocada {
		r.caja.StrokeColor, r.caja.StrokeWidth = tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())), 2*tema.Borde
		r.caja.Refresh()
	}
}

type asaFiguraRenderer struct {
	a    *asaFigura
	caja *canvas.Rectangle
}

func (r *asaFiguraRenderer) MinSize() fyne.Size           { return fyne.NewSquareSize(ladoAsaFigura) }
func (r *asaFiguraRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.caja} }
func (r *asaFiguraRenderer) Destroy()                     {}

func (r *asaFiguraRenderer) Layout(t fyne.Size) {
	r.caja.Resize(fyne.NewSquareSize(ladoAsaFigura))
	r.caja.Move(fyne.NewPos((t.Width-ladoAsaFigura)/2, (t.Height-ladoAsaFigura)/2))
}

func (r *asaFiguraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.caja.StrokeColor = tema.Color("primary", v)
	if r.a.modo == gestoAjuste {
		r.caja.FillColor, r.caja.StrokeColor, r.caja.StrokeWidth = tema.Color("card-solid-amber", v), tema.Color("on-card-solid-amber", v), tema.Borde
	}
	r.caja.Refresh()
}
