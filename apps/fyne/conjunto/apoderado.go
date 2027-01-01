// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # El apoderado: la ventana y el lienzo que ve cada sección
//
// Una sección recibe un fyne.Window ENTERO ([Ventana]) y se lo da a sus pantallas, a
// `cifrado`, a `soltar` y a la sesión como si fuera suyo. Dentro de un conjunto no lo
// es: la ventana es una y las ranuras que solo admiten un receptor —el título, lo
// soltado, el cierre, el menú, las teclas, las runas y los atajos— las pondría cada
// sección encima de la anterior. El apoderado las GUARDA por sección, y el anfitrión deja
// llegar a la ventana real las de la que está al frente:
//
//   - el título y el menú se copian a la ventana real al pasar al frente y cada vez que la
//     sección al frente los cambia;
//   - lo soltado, el cierre, las teclas, las runas y los atajos no se copian: la ventana
//     y el lienzo reales llevan desde el principio UN repartidor de cada uno, que pregunta
//     al apoderado de la sección al frente en el momento. Así no hay que quitar y poner
//     nada al cambiar, y lo que `ui` envuelve en el lienzo real (la «?» de la barra, el
//     Escape y el «atrás» de `asegurarTeclas`) envuelve al repartidor y sigue valiendo
//     para todas;
//   - el contenido (SetContent, Content) es el de la sección, que el anfitrión pone bajo la
//     barra de la suite;
//   - `driver.NativeWindow` solo responde con la sección al frente: es lo que mira `soltar`
//     para saber en qué ventana ha caído un texto, y así cae en la que se ve.
//
// Lo demás —el tamaño, el foco, el portapapeles, las capas, Close— pasa a la ventana real.

// ventana es el apoderado de la ventana real para una sección.
type ventana struct {
	fyne.Window // la real

	v      *viva
	lienzo *lienzo

	titulo      string
	contenido   fyne.CanvasObject
	soltado     func(fyne.Position, []fyne.URI)
	interceptar func()
	alCerrar    func()
	menu        *fyne.MainMenu
}

var (
	_ Ventana             = (*ventana)(nil)
	_ driver.NativeWindow = (*ventana)(nil)
)

func nuevaVentana(v *viva, deVerdad fyne.Window) *ventana {
	w := &ventana{Window: deVerdad, v: v}
	w.lienzo = &lienzo{Canvas: deVerdad.Canvas(), w: w, atajos: map[string]atajo{}}
	return w
}

// VentanaReal devuelve la ventana real subyacente del conjunto.
func (w *ventana) VentanaReal() fyne.Window { return w.Window }

// alFrente dice si la sección de este apoderado es la que se ve.
func (w *ventana) alFrente() bool { return w.v.h.frente == w.v }

// Title es el título de la sección, se vea o no.
func (w *ventana) Title() string { return w.titulo }

// SetTitle guarda el título de la sección y, si está al frente, lo pone en la ventana.
func (w *ventana) SetTitle(titulo string) {
	w.titulo = titulo
	if w.alFrente() {
		w.Window.SetTitle(titulo)
	}
}

// SetOnDropped guarda lo que hace la sección con los ficheros soltados.
func (w *ventana) SetOnDropped(f func(fyne.Position, []fyne.URI)) { w.soltado = f }

// SetCloseIntercept guarda el gesto de cerrar de la sección (ver anfitrion.cerrar).
func (w *ventana) SetCloseIntercept(f func()) { w.interceptar = f }

// SetOnClosed guarda lo que la sección hace cuando la ventana se cierra.
func (w *ventana) SetOnClosed(f func()) { w.alCerrar = f }

// MainMenu es el menú de la sección.
func (w *ventana) MainMenu() *fyne.MainMenu { return w.menu }

// SetMainMenu guarda el menú de la sección; al frente, la ventana lleva el suyo más
// «Secciones». El de la principal va siempre (anfitrion.ponerMenu).
func (w *ventana) SetMainMenu(m *fyne.MainMenu) {
	w.menu = m
	if w.alFrente() || w.v.principal {
		w.v.h.ponerMenu()
	}
}

// Resize no hace nada: el tamaño es de la ventana real, que es de todas las secciones
// y la pone el anfitrión. Lo que una sección pide suelta (ERP y Mail, al montarse) no
// cambia la ventana con otra al frente.
func (w *ventana) Resize(fyne.Size) {}

// Content es el contenido de la sección: lo que va bajo la barra cuando está al frente.
func (w *ventana) Content() fyne.CanvasObject { return w.contenido }

// SetContent cambia el contenido de la sección y, si está al frente, lo que se ve.
func (w *ventana) SetContent(o fyne.CanvasObject) {
	w.contenido = o
	w.v.objeto = o
	if w.alFrente() {
		w.v.h.barra.PonerContenido(o)
	}
}

// Canvas es el lienzo de la sección (siempre el mismo).
func (w *ventana) Canvas() fyne.Canvas { return w.lienzo }

// RunNative da la ventana nativa solo con la sección al frente.
func (w *ventana) RunNative(f func(any)) {
	if !w.alFrente() {
		return
	}
	if nw, es := w.Window.(driver.NativeWindow); es {
		nw.RunNative(f)
	}
}

// atajo es un atajo apuntado por una sección: el atajo y su receptor.
type atajo struct {
	s fyne.Shortcut
	f func(fyne.Shortcut)
}

// lienzo es el apoderado del lienzo real para una sección.
type lienzo struct {
	fyne.Canvas // el real

	w      *ventana
	tecla  func(*fyne.KeyEvent)
	runa   func(rune)
	atajos map[string]atajo // por ShortcutName
}

var (
	_ Lienzo             = (*lienzo)(nil)
	_ ui.LienzoApoderado = (*lienzo)(nil)
)

// LienzoReal es el lienzo de la ventana (ui.LienzoApoderado).
func (l *lienzo) LienzoReal() fyne.Canvas { return l.Canvas }

// SetContent es el de la ventana de la sección: el lienzo real lleva la barra de la
// suite y no se le cambia el contenido desde una sección. Content sí es el real, que es
// lo que `ui` lee (la barra montada, el armazón de la sección al frente).
func (l *lienzo) SetContent(o fyne.CanvasObject) { l.w.SetContent(o) }

// OnTypedKey es la ranura de teclas de la sección (Drive la encadena).
func (l *lienzo) OnTypedKey() func(*fyne.KeyEvent) { return l.tecla }

// SetOnTypedKey guarda las teclas de la sección.
func (l *lienzo) SetOnTypedKey(f func(*fyne.KeyEvent)) { l.tecla = f }

// OnTypedRune es la ranura de runas de la sección.
func (l *lienzo) OnTypedRune() func(rune) { return l.runa }

// SetOnTypedRune guarda las runas de la sección.
func (l *lienzo) SetOnTypedRune(f func(rune)) { l.runa = f }

// AddShortcut guarda el atajo de la sección y se asegura de que el lienzo real lo
// reparte.
func (l *lienzo) AddShortcut(s fyne.Shortcut, f func(fyne.Shortcut)) {
	if s == nil {
		return
	}
	l.atajos[s.ShortcutName()] = atajo{s, f}
	l.w.v.h.repartirAtajo(s)
}

// RemoveShortcut quita el atajo de la sección. El repartidor del lienzo real se queda:
// sin receptor al frente no hace nada.
func (l *lienzo) RemoveShortcut(s fyne.Shortcut) {
	if s != nil {
		delete(l.atajos, s.ShortcutName())
	}
}
