// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Lo que se arrastra encima del lienzo del editor
//
// El marco del recorte —moverlo, tirar de sus asas o dibujar otro—, la cortina de comparar y
// lo que hacen las herramientas (sobre_lienzo.go). Son del lienzo, que es quien sabe dónde está
// la foto; mandoLienzo es solo lo que recibe el foco, para hacer lo mismo con el teclado.

// Los gestos que no son un asa del marco (los de moverMarco, más el de dibujar otro).
const (
	gestoMover   = "mover"
	gestoDibujar = "dibujar"
	gestoCortina = "cortina"
)

// asa es de dónde se tira del marco: su gesto y dónde cae, en fracciones del marco.
type asa struct {
	gesto string
	x, y  float32
}

// asasMarco son los cuatro lados y las cuatro esquinas.
var asasMarco = [...]asa{
	{"n", 0.5, 0},
	{"s", 0.5, 1},
	{"e", 1, 0.5},
	{"o", 0, 0.5},
	{"no", 0, 0},
	{"ne", 1, 0},
	{"se", 1, 1},
	{"so", 0, 1},
}

const (
	ladosMarco = 4 // las primeras de asasMarco, que con proporción fija no valen
	// ladoAsa es el punto blanco (`size-2.5`) y ladoToqueAsa, lo que se acierta con ratón
	// (`size-6`); con el dedo son 44.
	ladoAsa      = 2.5 * 0.25 * tema.Rem
	ladoToqueAsa = 6 * 0.25 * tema.Rem
	// marcoNada: un toque sin arrastrar no es un marco.
	marcoNada = 0.01
	// pasoMarco y pasoCortina son lo que mueve cada flecha.
	pasoMarco   = 0.01
	pasoCortina = 0.05
	// sinQuerer es lo que se anda antes de que una pulsación sea arrastrar.
	sinQuerer = 3
)

// EmpezarRecorte pone el marco entero, o el mayor de la proporción que hubiera elegida.
func (l *LienzoEditor) EmpezarRecorte(proporcion float64) {
	entero := l.dejar(marcoEntero)
	l.Recortando, l.Marco = true, &entero
	l.AjustarProporcion(proporcion)
}

// limites es hasta dónde llega el marco.
func (l *LienzoEditor) limites() limites {
	if l.Fuera {
		return masAlla
	}
	return soloLaFoto
}

// dejar apunta el marco que ha dejado la persona, y mira si la foto tiene que encogerse para verlo.
func (l *LienzoEditor) dejar(m Marco) Marco {
	l.base, l.encaje = m, float32(m.encogida())
	return m
}

// AjustarProporcion pone el mayor marco de esa proporción que cabe en el que dejó la
// persona, en su centro. Probar proporciones parte SIEMPRE de ese: encajándolas una dentro
// de otra, el marco encogía con cada botón. También al girar la foto a medio recortar, que
// le cambia la forma y dejaría el 1:1 sin ser cuadrado.
func (l *LienzoEditor) AjustarProporcion(p float64) {
	l.Proporcion = p
	if l.Marco == nil || l.activo {
		return
	}
	m := l.base
	if w, h := l.Proporcionada(); p > 0 && w > 0 {
		m = conProporcion(l.base, p, float64(w), float64(h), l.base.X, l.base.Y, l.limites())
		m.X, m.Y = l.base.X+(l.base.W-m.W)/2, l.base.Y+(l.base.H-m.H)/2
	}
	l.Marco = &m
	l.Refresh()
}

// PonerCortina enciende o apaga la comparación; empieza por la mitad.
func (l *LienzoEditor) PonerCortina(puesta bool) {
	l.mu.Lock()
	if puesta && !l.cortina {
		l.division = 0.5
	}
	l.cortina = puesta
	l.mu.Unlock()
}

// Cortina es dónde está la división, de 0 a 1, y si se está comparando.
func (l *LienzoEditor) Cortina() (float64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.division, l.cortina && !l.Recortando && l.fuente != nil
}

func (l *LienzoEditor) mover(division float64) {
	l.mu.Lock()
	l.division = min(1, max(0, division))
	l.mu.Unlock()
	l.Refresh()
}

// medida es la foto en pantalla, para las cuentas del marco.
func (l *LienzoEditor) medida() (ancho, alto float64) {
	return float64(l.tamPx.Width), float64(l.tamPx.Height)
}

// rectMarco es el marco en puntos del lienzo.
func (l *LienzoEditor) rectMarco() (fyne.Position, fyne.Size) {
	m, t := *l.Marco, l.tamPx
	return l.caja.AddXY(float32(m.X)*t.Width, float32(m.Y)*t.Height), fyne.NewSize(float32(m.W)*t.Width, float32(m.H)*t.Height)
}

// asas son las que valen ahora: con proporción fija, solo las esquinas.
func (l *LienzoEditor) asas() []asa {
	if l.Proporcion > 0 {
		return asasMarco[ladosMarco:]
	}
	return asasMarco[:]
}

// gestoEn es lo que se hace arrastrando desde ese punto.
func (l *LienzoEditor) gestoEn(p fyne.Position) string {
	if l.Marco == nil {
		return gestoDibujar
	}
	pos, tam := l.rectMarco()
	medio, gesto, cerca := ui.SueloTactil(ladoToqueAsa)/2, "", float32(math.MaxFloat32)
	for _, a := range l.asas() {
		dx, dy := p.X-pos.X-a.x*tam.Width, p.Y-pos.Y-a.y*tam.Height
		if d := dx*dx + dy*dy; max(dx, -dx, dy, -dy) <= medio && d < cerca {
			gesto, cerca = a.gesto, d
		}
	}
	dentro := p.X >= pos.X && p.X <= pos.X+tam.Width && p.Y >= pos.Y && p.Y <= pos.Y+tam.Height
	switch {
	case gesto != "":
		return gesto
	case dentro && !l.Marco.entero():
		return gestoMover
	}
	return gestoDibujar
}

// esquina es dónde queda una de las del marco que se dibuja; con la forma fija, por donde vaya el puntero.
func (l *LienzoEditor) esquina(en fyne.Position) (x, y float64) {
	x, y = l.fraccion(en)
	if l.Proporcion == 0 && l.Obra != nil {
		return l.Obra.pegarEsquina(x, y)
	}
	return x, y
}

// enLaCortina dice si ese punto coge el asa de la cortina.
func (l *LienzoEditor) enLaCortina(p fyne.Position) bool {
	division, puesta := l.Cortina()
	x := l.caja.X + float32(division)*l.tamPx.Width
	return puesta && max(p.X-x, x-p.X) <= ui.SueloTactilBarra/2
}

// empezarGesto mira qué se ha cogido; false, nada que arrastrar.
func (l *LienzoEditor) empezarGesto(desde fyne.Position) bool {
	switch {
	case l.tamPx.Width <= 0 || l.tamPx.Height <= 0:
		return false
	case l.paseando():
		l.empezarPaseo(gestoCorrer)
	case l.Recortando:
		l.gesto, l.marcoAnterior = l.gestoEn(desde), nil
		if l.Marco != nil {
			anterior := *l.Marco
			l.marcoAnterior = &anterior
		}
		if l.gesto == gestoDibujar {
			l.dibujando[0], l.dibujando[1] = l.esquina(desde)
		}
	case l.enLaCortina(desde):
		l.gesto = gestoCortina
		l.divisionAnterior, _ = l.Cortina()
	case l.trabajando() && l.Obra.empezar(l.enMarco(desde), l.asaEn(desde), altPulsada() || l.conBoton()):
		l.gesto = gestoObra
	case l.Lupa:
		l.empezarPaseo(gestoLupa)
	case l.seSale():
		l.empezarPaseo(gestoCorrer)
	default:
		return false
	}
	l.activo, l.desde = true, desde
	return true
}

// conBoton dice si se tiene pulsado el del lápiz, que hace de Alt.
func (l *LienzoEditor) conBoton() bool { return l.lapiz != nil && l.lapiz.pulso.boton }

// Dragged lleva el marco o la cortina: el primero de cada arrastre dice qué se ha cogido. Con un
// lápiz apoyado no hace nada: es la mano que lo sujeta. Y después de pellizcar, tampoco.
func (l *LienzoEditor) Dragged(e *fyne.DragEvent) {
	if l.lapiz != nil || l.andando.pellizcado {
		return
	}
	if !l.apoyado {
		l.apoyado, l.seVa, l.apoyo = true, false, e.Position.Subtract(e.Dragged)
	}
	l.seVa = l.seVa || lejos(e.Position, l.apoyo) >= sinQuerer
	l.seguir(e.Position, true)
	if l.cancelado {
		return
	}
	if !l.activo && !l.empezarGesto(e.Position.Subtract(e.Dragged)) {
		// Cruzar un asa a medio arrastre no la coge, y lo que se hace de un toque ya está hecho.
		l.cancelado = l.Recortando || l.cortina || l.Obra != nil
		return
	}
	l.apuntar(e.Position)
	l.llevar(e.Position)
}

// llevar es arrastrar hasta ahí lo que se ha cogido.
func (l *LienzoEditor) llevar(a fyne.Position) {
	if l.gesto == gestoObra {
		l.Obra.seguir(l.enMarco(a))
		return
	}
	if l.seguirPaseo(a) {
		return
	}
	ancho, alto := l.medida()
	dx, dy := float64(a.X-l.desde.X)/ancho, float64(a.Y-l.desde.Y)/alto
	switch l.gesto {
	case gestoCortina:
		l.mover(l.divisionAnterior + dx)
		return
	case gestoDibujar:
		ax, ay := l.dibujando[0], l.dibujando[1]
		px, py := l.esquina(a)
		m := Marco{X: min(ax, px), Y: min(ay, py), W: math.Abs(px - ax), H: math.Abs(py - ay)}
		if l.Proporcion > 0 {
			m = conProporcion(m, l.Proporcion, ancho, alto, ax, ay, l.limites())
		}
		l.ponerMarco(&m)
	default:
		va := func(dx, dy float64) Marco {
			return moverMarco(*l.marcoAnterior, l.gesto, dx, dy, l.Proporcion, ancho, alto, l.limites())
		}
		m := va(dx, dy)
		if l.Obra != nil {
			m = va(l.Obra.pegarElMarco(*l.marcoAnterior, m, l.gesto, l.Proporcion))
		}
		l.ponerMarco(&m)
	}
}

// ponerMarco cambia el marco y avisa.
func (l *LienzoEditor) ponerMarco(m *Marco) {
	l.Marco = m
	l.Refresh()
	if l.AlMarco != nil {
		l.AlMarco()
	}
}

// DragEnd suelta.
func (l *LienzoEditor) DragEnd() {
	if l.lapiz != nil {
		return
	}
	l.andando.medio = false // el botón puede soltarse fuera
	l.andando.levantarTodos()
	toque := l.apoyado && !l.seVa && (!l.activo || !l.dePaseo())
	l.apoyado = false
	l.dejarDeSeguir()
	l.soltarGesto()
	switch {
	case !toque: // lo que se arrastra no es el primero de dos
		l.toque = toqueDado{}
	case l.trabajando(): // con el ratón, un toque que se mueve un píxel llega como un arrastre
		l.contarToque(l.apoyo)
	}
}

// soltarGesto lo acaba: el marco se queda hasta que se aplique o se cancele, y un toque que no ha
// dibujado nada no se lleva el que había.
func (l *LienzoEditor) soltarGesto() {
	if l.activo && l.gesto == gestoObra {
		l.activo, l.cancelado = false, false
		l.Obra.soltar()
		return
	}
	if l.activo && l.dePaseo() {
		l.activo, l.cancelado = false, false
		l.acabarPaseo()
		return
	}
	if l.activo && l.gesto != gestoCortina {
		if l.Obra != nil {
			l.Obra.soltarElMarco()
		}
		if m := l.Marco; m != nil && m.nada() {
			l.ponerMarco(l.marcoAnterior)
		}
		if l.Marco != nil {
			l.dejar(*l.Marco)
			l.Refresh() // si asoma, la foto se encoge para verlo entero
		}
	}
	if l.activo {
		l.enfocarMando()
	}
	l.activo, l.cancelado, l.marcoAnterior = false, false, nil
}

// SinAtras: el marco del recorte, la cortina de comparar y lo que se pinta llegan al borde de
// la pantalla.
func (l *LienzoEditor) SinAtras() bool {
	return l.Recortando || l.cortina || l.seSale() || l.trabajando() && (l.sobre.Activa || len(l.sobre.Asas) > 0 || l.sobre.Marco != nil || len(l.sobre.Tiradores) > 0 || l.sobre.Mirando != "" || l.sobre.Ayudas != nil && l.sobre.Ayudas.sueltas && len(l.sobre.Ayudas.guias) > 0 || l.sobre.Muestras.sueltas && len(l.sobre.Muestras.en) > 0)
}

// CancelarArrastre deja el marco, o la cortina, como estaba.
func (l *LienzoEditor) CancelarArrastre() {
	if !l.activo {
		return
	}
	l.activo, l.cancelado, l.seVa = false, true, true
	if l.gesto == gestoObra {
		l.Obra.anular()
		return
	}
	if l.dePaseo() { // hasta donde se haya llegado, se queda
		l.andando.marca = false
		l.Refresh()
		return
	}
	if l.gesto == gestoCortina {
		l.mover(l.divisionAnterior)
		return
	}
	if l.Obra != nil {
		l.Obra.soltarElMarco()
	}
	l.ponerMarco(l.marcoAnterior)
	l.marcoAnterior = nil
}

// Cursor dice qué se hará arrastrando desde donde está el puntero.
func (l *LienzoEditor) Cursor() desktop.Cursor {
	if l.paseando() || l.activo && l.gesto == gestoCorrer {
		return desktop.PointerCursor
	}
	if !l.Recortando {
		switch {
		case l.enLaCortina(l.raton):
			return desktop.HResizeCursor
		case !l.trabajando():
		case l.asaEn(l.raton) >= primeraMuestra:
			return desktop.PointerCursor
		case l.asaEn(l.raton) >= primeraGuia:
			return l.cursorDeGuia(l.asaEn(l.raton))
		case l.asaEn(l.raton) != sinAsa:
			return desktop.PointerCursor
		case l.sobre.Activa:
			return desktop.CrosshairCursor
		}
		if l.Lupa {
			return desktop.CrosshairCursor
		}
		if l.seSale() {
			return desktop.PointerCursor
		}
		return desktop.DefaultCursor
	}
	switch l.gestoEn(l.raton) {
	case gestoMover:
		return desktop.PointerCursor
	case "n", "s":
		return desktop.VResizeCursor
	case "e", "o":
		return desktop.HResizeCursor
	case "no", "se":
		return desktop.NWSEResizeCursor
	case "ne", "so":
		return desktop.NESWResizeCursor
	}
	return desktop.CrosshairCursor
}

// apuntar es dónde está el puntero: lo miran el cursor y el círculo del pincel.
func (l *LienzoEditor) apuntar(p fyne.Position) {
	l.raton = p
	if l.alPuntero != nil {
		l.alPuntero()
	}
}

// MouseIn, MouseMoved y MouseOut siguen al puntero.
func (l *LienzoEditor) MouseIn(e *desktop.MouseEvent) {
	l.encima = true
	l.apuntar(e.Position)
	l.seguir(e.Position, false)
}

// MouseMoved lo sigue.
func (l *LienzoEditor) MouseMoved(e *desktop.MouseEvent) {
	l.apuntar(e.Position)
	l.seguir(e.Position, false)
	if l.trabajando() {
		l.Obra.pasar(l.enMarco(e.Position))
	}
}

// MouseOut esconde el círculo del pincel.
func (l *LienzoEditor) MouseOut() {
	l.encima = false
	l.apuntar(l.raton)
	l.dejarDeSeguir()
	if l.Obra != nil {
		l.Obra.salir()
	}
}

// enfocarTirador lleva el foco al que se acaba de soltar, para seguir con las flechas.
func (l *LienzoEditor) enfocarTirador(i int) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(l); c != nil && i < len(l.puntos) && l.puntos[i].Visible() {
		c.Focus(l.puntos[i])
	}
}

// enfocarMando lleva el foco al marco o a la cortina, para seguir con las flechas.
func (l *LienzoEditor) enfocarMando() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(l); c != nil && l.mando.Visible() {
		c.Focus(l.mando)
	}
}

// mandoLienzo es lo que se enfoca encima de la foto: el marco del recorte, el de un texto o una
// forma, o el asa de la cortina. No recibe el puntero, que es del lienzo: solo el teclado y el
// lector de pantalla.
type mandoLienzo struct {
	widget.BaseWidget
	l        *LienzoEditor
	enfocado bool
	mayus    bool
	aro      *ui.Aro
}

var (
	_ fyne.Widget     = (*mandoLienzo)(nil)
	_ fyne.Focusable  = (*mandoLienzo)(nil)
	_ fyne.Accessible = (*mandoLienzo)(nil)
	_ desktop.Keyable = (*mandoLienzo)(nil)
)

func nuevoMandoLienzo(l *LienzoEditor) *mandoLienzo {
	m := &mandoLienzo{l: l}
	m.ExtendBaseWidget(m)
	m.Hide()
	return m
}

// AccessibilityRole: el `role="slider"` de la web no existe en el toolkit, y un botón es lo
// que lleva también ui.Deslizador.
func (m *mandoLienzo) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// AccessibilityLabel es «Marco del recorte» o «Posición de la cortina: 50 %».
func (m *mandoLienzo) AccessibilityLabel() string {
	if m.l.trabajando() && m.l.sobre.Marco != nil {
		return m.l.sobre.Marco.Nombre
	}
	if m.l.trabajando() && m.l.sobre.Mirando != "" {
		return m.l.sobre.Mirando
	}
	if m.l.Rotulo == nil {
		return ""
	}
	division, cortina := m.l.Cortina()
	return m.l.Rotulo(cortina, division)
}

// FocusGained enciende el aro.
func (m *mandoLienzo) FocusGained() { m.enfocado = true; m.Refresh() }

// FocusLost lo apaga, y suelta lo que se tuviera pulsado: su KeyUp ya no llegará.
func (m *mandoLienzo) FocusLost() {
	m.enfocado, m.mayus, m.l.andando.barra, m.l.andando.erre = false, false, false, false
	m.Refresh()
}

// TypedRune deja pasar los atajos del editor («r», «c», «\»).
func (m *mandoLienzo) TypedRune(r rune) {
	ui.SubirRuna(fyne.CurrentApp().Driver().CanvasForObject(m), r)
}

// KeyDown apunta Mayúsculas, que `TypedKey` no trae, y la barra, que aquí no pulsa nada.
func (m *mandoLienzo) KeyDown(e *fyne.KeyEvent) {
	switch e.Name { //nolint:exhaustive // solo importan los modificadores
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		m.mayus = true
	case fyne.KeySpace:
		m.l.andando.barra = true
	case fyne.KeyR:
		m.l.andando.erre = true
	}
}

// KeyUp la suelta.
func (m *mandoLienzo) KeyUp(e *fyne.KeyEvent) {
	switch e.Name { //nolint:exhaustive // solo importan los modificadores
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		m.mayus = false
	case fyne.KeySpace:
		m.l.andando.barra = false
	case fyne.KeyR:
		m.l.andando.erre = false
	case desktop.KeyAltLeft, desktop.KeyAltRight:
		if m.l.Obra != nil {
			m.l.Obra.sinAlt()
		}
	}
}

// TypedKey: las flechas mueven el marco (con Mayúsculas, su esquina de abajo a la derecha),
// la capa o la cortina, Intro aplica el recorte y Escape lo cancela.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay siete con sentido.
func (m *mandoLienzo) TypedKey(k *fyne.KeyEvent) {
	if ui.SubirEscape(m, k) {
		return
	}
	var dx, dy float64
	switch k.Name {
	case fyne.KeyLeft:
		dx = -1
	case fyne.KeyRight:
		dx = 1
	case fyne.KeyUp:
		dy = -1
	case fyne.KeyDown:
		dy = 1
	}
	l := m.l
	if division, cortina := l.Cortina(); cortina {
		switch k.Name {
		case fyne.KeyHome:
			l.mover(0)
		case fyne.KeyEnd:
			l.mover(1)
		default:
			l.mover(division + pasoCortina*(dx-dy)) // arriba suma, como en todo deslizador
		}
		return
	}
	if l.Marco == nil {
		if l.Obra == nil || !l.Obra.tecla(k.Name) {
			m.moverCapa(k.Name, dx, dy)
		}
		return
	}
	if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
		if l.AlAplicar != nil {
			l.AlAplicar()
		}
		return
	}
	if dx == 0 && dy == 0 {
		return
	}
	gesto := gestoMover
	if m.mayus {
		gesto = "se"
	}
	ancho, alto := l.medida()
	nuevo := l.dejar(moverMarco(*l.Marco, gesto, dx*pasoMarco, dy*pasoMarco, l.Proporcion, ancho, alto, l.limites()))
	l.ponerMarco(&nuevo)
}

// moverCapa lleva el texto o la forma con las flechas —con Mayúsculas, a zancadas— y lo borra
// con Supr.
func (m *mandoLienzo) moverCapa(tecla fyne.KeyName, dx, dy float64) {
	if m.l.Obra == nil || m.l.sobre.Marco == nil && m.l.sobre.Mirando == "" {
		return
	}
	paso := pasoCapa
	if m.mayus {
		paso *= 5
	}
	switch {
	case tecla == fyne.KeyDelete || tecla == fyne.KeyBackspace:
		m.l.Obra.borrarCapa()
	case dx != 0 || dy != 0:
		m.l.Obra.empujar(dx*paso, dy*paso)
	}
}

// CreateRenderer: solo el aro, abierto, que deja ver la foto.
func (m *mandoLienzo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m.aro = ui.NuevoAro(0, ui.SinHueco, v).Abierto()
	r := &mandoLienzoRenderer{m: m}
	r.Refresh()
	return r
}

type mandoLienzoRenderer struct{ m *mandoLienzo }

func (r *mandoLienzoRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *mandoLienzoRenderer) Objects() []fyne.CanvasObject { return r.m.aro.Objetos() }
func (r *mandoLienzoRenderer) Destroy()                     {}
func (r *mandoLienzoRenderer) Layout(t fyne.Size)           { r.m.aro.Colocar(t) }

func (r *mandoLienzoRenderer) Refresh() {
	r.m.aro.Pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.m.aro.Ver(r.m.enfocado)
	r.Layout(r.m.Size())
}

// svgCortina es el `swap` de la web girado un cuarto, en negro sobre el disco blanco.
const svgCortina = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#000000" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8H19M15 4l4 4-4 4M20 16H5M9 12l-4 4 4 4"/></svg>`

// ladoDiscoCortina es el `size-7` del asa y ladoIconoCortina, su icono de 14.
const (
	ladoDiscoCortina = 7 * 0.25 * tema.Rem
	ladoIconoCortina = 14
)

// colocarCortina pone la línea, el disco y el mando de la cortina.
func (r *lienzoEditorRenderer) colocarCortina(pos fyne.Position, tam fyne.Size) {
	division, puesta := r.l.Cortina()
	icono := r.iconoCortina.Objeto()
	for _, o := range []fyne.CanvasObject{r.sombraLinea, r.linea, r.disco, icono} {
		if puesta {
			o.Show()
		} else {
			o.Hide()
		}
	}
	if !puesta {
		return
	}
	x := pos.X + float32(division)*tam.Width
	pos, tam = r.l.aLaVista(pos, tam)
	if x < 0 || x > r.l.todo.Width {
		for _, o := range []fyne.CanvasObject{r.sombraLinea, r.linea, r.disco, icono} {
			o.Hide()
		}
	}
	// La línea blanca de 2 con su sombra: se ve sobre una foto clara y sobre una oscura.
	r.sombraLinea.Move(fyne.NewPos(x-2, pos.Y))
	r.sombraLinea.Resize(fyne.NewSize(4, tam.Height))
	r.linea.Move(fyne.NewPos(x-1, pos.Y))
	r.linea.Resize(fyne.NewSize(2, tam.Height))
	centro := pos.Y + tam.Height/2
	r.disco.Move(fyne.NewPos(x-ladoDiscoCortina/2, centro-ladoDiscoCortina/2))
	r.disco.Resize(fyne.NewSize(ladoDiscoCortina, ladoDiscoCortina))
	icono.Move(fyne.NewPos(x-ladoIconoCortina/2, centro-ladoIconoCortina/2))
	icono.Resize(fyne.NewSize(ladoIconoCortina, ladoIconoCortina))
	r.l.mando.Move(fyne.NewPos(x-ui.SueloTactilBarra/2, pos.Y))
	r.l.mando.Resize(fyne.NewSize(ui.SueloTactilBarra, tam.Height))
}

// colocarAsas pone los puntos del marco.
func (r *lienzoEditorRenderer) colocarAsas(pos fyne.Position, tam fyne.Size) {
	for i, o := range r.asas {
		o.Hidden = i < ladosMarco && r.l.Proporcion > 0
		o.Move(pos.AddXY(asasMarco[i].x*tam.Width-ladoAsa/2, asasMarco[i].y*tam.Height-ladoAsa/2))
		o.Resize(fyne.NewSize(ladoAsa, ladoAsa))
	}
}

// nuevaAsaPintada es un punto blanco con un filo oscuro, por si la foto es clara.
func nuevaAsaPintada() *canvas.Circle {
	c := canvas.NewCircle(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	pintarAsa(c, false)
	return c
}

// pintarAsa le pone su filo: el de la abierta en el panel es del color de la suite.
func pintarAsa(c *canvas.Circle, suya bool) {
	filo, grosor := color.NRGBA{A: 128}, float32(1)
	if suya {
		filo, grosor = tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())), 2
	}
	if c.StrokeColor != filo || c.StrokeWidth != grosor {
		c.StrokeColor, c.StrokeWidth = filo, grosor
		c.Refresh()
	}
}
