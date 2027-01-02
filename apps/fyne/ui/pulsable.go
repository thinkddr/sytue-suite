// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"
)

// pulsable es la CÁSCARA de los widgets de navegación: puntero, pulsación, foco de
// teclado y nombre accesible. No pinta nada; el renderer del widget que la embebe lee
// su estado y decide los colores.
//
// Existe por dos motivos medidos, y ninguno es la comodidad:
//
//   - **Sin cáscara no hay clics.** El repartidor de eventos de Fyne
//     (`internal/driver/util.go`) solo desciende por `*fyne.Container` y por
//     `fyne.Widget`. Un árbol de `canvas.Rectangle` y `canvas.Text` sueltos es decorado
//     mudo: se ve, y no se puede pulsar ni enfocar.
//   - **Un `*fyne.Container` se anuncia como «Container»** al lector de pantalla
//     (`container.go`: `AccessibilityLabel` devuelve la constante) y no se puede
//     cambiar. Una fila de menú tiene que anunciarse con su rótulo.
//
// La embeben las cuatro piezas interactivas de la navegación —FilaLateral,
// AccionLateral, Pestana y Miga—, que si no repetirían nueve métodos idénticos cuatro
// veces; y cuatro veces es donde una de ellas se deja el foco por el camino.
type pulsable struct {
	widget.BaseWidget

	// Nombre es el nombre accesible cuando el widget no tiene rótulo propio. Quien
	// tenga uno mejor sobreescribe AccessibilityLabel.
	Nombre string
	// Inerte es `disabled`: ni puntero, ni pulsación, ni foco.
	Inerte bool
	// AlPulsar es `onClick`. Lo dispara igual el ratón que Intro y Espacio.
	AlPulsar func()
	// AlEnfocar avisa de que el control ha ganado el foco: lo usa quien lo tiene dentro de
	// algo que se desplaza para llevarlo a la vista, que es lo que hace el navegador al
	// enfocar un botón recortado (la banda de la cinta). Mismo nombre que en Boton.
	AlEnfocar   func()
	mostrarFoco func()
	// SubeTeclas deja que las letras que el control no usa lleguen a la ventana
	// ([SubirRuna]), como en Eleccion. Ver [DejarSubirTeclas].
	SubeTeclas bool

	encima, pulsado, enfocado bool
	// pista es la ayuda que envuelve al control, para abrirla con el teclado.
	pista *Pista
	// alCambio avisa al padre de que el puntero o el foco han entrado o salido: es el
	// `group-hover`/`group-focus-within` de la web, que Fyne no tiene.
	alCambio func()
}

func (p *pulsable) avisar() {
	if p.alCambio != nil {
		p.alCambio()
	}
}

func (p *pulsable) ponerPista(x *Pista) { p.pista = x }

var (
	_ fyne.Tappable     = (*pulsable)(nil)
	_ fyne.Focusable    = (*pulsable)(nil)
	_ fyne.Accessible   = (*pulsable)(nil)
	_ desktop.Hoverable = (*pulsable)(nil)
	_ desktop.Mouseable = (*pulsable)(nil)
)

// Tapped es el clic del ratón y el toque del dedo. Si la pulsación elige algo, la pista
// que lo envuelve se cierra: hasta el 2026-11-25 solo lo hacía `BotonIcono`, y en los
// demás controles la burbuja abierta al pasar se quedaba encima del menú o de la vista
// que se acababa de abrir, hasta que el puntero saliera.
func (p *pulsable) Tapped(*fyne.PointEvent) {
	if p.Inerte || p.AlPulsar == nil {
		return
	}
	p.activar()
	p.pista.alPulsar()
}

func (p *pulsable) activar() {
	if p.Inerte || p.AlPulsar == nil {
		return
	}
	cerrarTecladoActivo()
	p.AlPulsar()
}

// MouseIn enciende `:hover`.
func (p *pulsable) MouseIn(*desktop.MouseEvent) {
	if p.Inerte || p.encima {
		return
	}
	p.encima = true
	p.pista.alPuntero(true)
	p.Refresh()
	p.avisar()
}

// MouseMoved no hace nada: el estado ya lo fijan MouseIn y MouseOut.
func (p *pulsable) MouseMoved(*desktop.MouseEvent) {}

// MouseOut devuelve el widget a su color de reposo.
func (p *pulsable) MouseOut() {
	if !p.encima {
		return
	}
	p.encima = false
	p.pista.alPuntero(false)
	p.Refresh()
	p.avisar()
}

// FocusGained enciende el anillo. Es `:focus-visible` y no `:focus`: Fyne solo da el
// foco por teclado, así que la distinción del navegador aquí se cumple sola.
func (p *pulsable) FocusGained() {
	if p.Inerte {
		return
	}
	p.enfocado = true
	p.pista.alFoco(true)
	p.Refresh()
	p.avisar()
	if p.AlEnfocar != nil {
		p.AlEnfocar()
	}
	if p.mostrarFoco != nil {
		p.mostrarFoco()
	}
}

func (p *pulsable) revelarAlFoco(f func()) { p.mostrarFoco = f }

// FocusLost apaga el anillo.
func (p *pulsable) FocusLost() {
	if !p.enfocado {
		return
	}
	p.enfocado = false
	p.pista.alFoco(false)
	p.Refresh()
	p.avisar()
}

// TypedRune activa con Espacio, que es la tecla que llega como runa y no como tecla.
func (p *pulsable) TypedRune(r rune) {
	switch {
	case r == ' ':
		p.activar()
	case p.SubeTeclas:
		SubirRuna(p.lienzo(), r)
	}
}

// TypedKey activa con Intro, las dos teclas que el navegador dispara sobre un `button`,
// y sube Escape a la capa de encima (`Descartar`).
//
// Lo que no es de un botón SUBE a la ventana ([SubirTecla]): en la web el `keydown`
// de un botón enfocado llega al del documento, y así Escape o Av Pág de un visor siguen
// funcionando con el foco en una miniatura o en una pestaña.
func (p *pulsable) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		p.activar()
		return
	case fyne.KeyEscape, mobile.KeyBack:
		p.pista.alEscape()
		if c := p.lienzo(); c != nil && Descartar(c) {
			return
		}
	default:
	}
	SubirTecla(p.lienzo(), e)
}

// SubirTecla entrega a la ranura de teclas sueltas de la ventana (`OnTypedKey`) la tecla
// que el control enfocado no usa, como sube un `keydown` al documento.
func SubirTecla(c fyne.Canvas, e *fyne.KeyEvent) {
	if c == nil {
		return
	}
	if f := c.OnTypedKey(); f != nil {
		f(e)
	}
}

// SubirRuna es la pareja de SubirTecla para las letras: entrega a la ranura de runas
// sueltas de la ventana (`OnTypedRune`) la que el control enfocado no usa. En la web un
// atajo de una letra llega al documento con un botón enfocado (`esAtajoDeApp` solo se
// la queda a un campo); en Fyne la ventana solo la recibe sin foco, así que el control
// que quiera dejar pasar los atajos de su app la sube con esto. La ranura sigue
// decidiendo (por ejemplo, ignorarla con un diálogo abierto).
//
// No la usa `pulsable` por defecto: subir TODAS las letras de todos los botones cambia
// lo que hace cada pantalla, y quien la quiera la pide (SubeTeclas, DejarSubirTeclas).
func SubirRuna(c fyne.Canvas, r rune) {
	if c == nil {
		return
	}
	if f := c.OnTypedRune(); f != nil {
		f(r)
	}
}

// DejarSubirTeclas enciende SubeTeclas en los controles que haya en `objs`: botones,
// filas y acciones del menú lateral y lo que embeba `Pulsable`, también dentro de un
// contenedor, un desplazador o una tira. Lo pide la app con atajos de una letra para lo
// que se queda con el foco sin escribir (una carpeta, «Filtros»); en lo que no sabe subir
// no hace nada.
func DejarSubirTeclas(objs ...fyne.CanvasObject) {
	for _, o := range objs {
		switch x := o.(type) {
		case nil:
		case *fyne.Container:
			DejarSubirTeclas(x.Objects...)
		case *container.Scroll:
			DejarSubirTeclas(x.Content)
		case interface{ subirTeclas() }:
			x.subirTeclas()
		}
	}
}

func (p *pulsable) subirTeclas()   { p.SubeTeclas = true }
func (b *Boton) subirTeclas()      { b.SubeTeclas = true }
func (b *BotonIcono) subirTeclas() { b.SubeTeclas = true }

func (t *TiraDeslizable) subirTeclas() { DejarSubirTeclas(t.Objetos...) }

func (l *Lateral) subirTeclas() { DejarSubirTeclas(l.Cabecera, l.Cuerpo, l.Pie) }

func (s *SeccionLateral) subirTeclas() {
	s.SubeTeclas = true
	DejarSubirTeclas(s.Delantero)
	DejarSubirTeclas(s.Acciones...)
	DejarSubirTeclas(s.Filas...)
}

func (f *FilaLateral) subirTeclas() {
	f.SubeTeclas = true
	if f.Accion != nil {
		f.Accion.SubeTeclas = true
	}
	if f.Rama != nil {
		DejarSubirTeclas(f.Rama.Pliegue)
	}
}

// Lienzo es el lienzo cuyo foco tiene este control, o nil. Es lo que necesita quien
// embebe `Pulsable` para llamar a SubirTecla o SubirRuna.
func (p *pulsable) Lienzo() fyne.Canvas { return p.lienzo() }

// lienzo es el lienzo que tiene este control enfocado. Se busca así porque un widget que
// embebe `pulsable` es, para Fyne, el de FUERA, y desde aquí dentro no se le conoce:
// `CanvasForObject(p)` no lo encuentra.
func (p *pulsable) lienzo() fyne.Canvas {
	a := fyne.CurrentApp()
	if a == nil {
		return nil
	}
	for _, w := range a.Driver().AllWindows() {
		if f, es := w.Canvas().Focused().(interface{ esPulsable() *pulsable }); es && f.esPulsable() == p {
			return w.Canvas()
		}
	}
	return nil
}

func (p *pulsable) esPulsable() *pulsable { return p }

// MouseDown y MouseUp son `:active`: el color de pulsado mientras el botón del ratón
// está abajo. No lo ponía nadie, y ningún `active:` de la suite llegaba a verse.
func (p *pulsable) MouseDown(*desktop.MouseEvent) {
	p.pulsacionDePuntero(true)
}

func (p *pulsable) MouseUp(*desktop.MouseEvent) {
	p.pulsacionDePuntero(false)
}

func (p *pulsable) pulsacionDisponible() bool { return !p.Inerte }

func (p *pulsable) pulsacionDePuntero(pulsado bool) {
	pulsado = pulsado && !p.Inerte
	if p.pulsado == pulsado {
		return
	}
	p.pulsado = pulsado
	p.Refresh()
	p.avisar()
}

// AccessibilityLabel es el nombre que se anuncia.
func (p *pulsable) AccessibilityLabel() string { return p.Nombre }

// AccessibilityRole: todo lo de esta familia se activa como un botón. Fyne 2.8 solo
// tiene cuatro roles (botón, contenedor, enlace y texto), así que una pestaña y una
// miga de pan se anuncian como botón, que es lo que hacen.
func (p *pulsable) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// Pulsable es la MISMA cáscara, exportada para que las aplicaciones escriban sus
// propios widgets sin volver a derivar los nueve métodos.
//
// Hace falta porque hay piezas que son de UNA app y no del catálogo compartido —la
// tesela del lanzador de Sytue Hub, la fila de triaje de Mail—: en la web tampoco
// están en `packages/ui`, viven en `apps/<app>/src/components`. Sin esto, cada app se
// copiaría estos nueve métodos, que es exactamente lo que `docs/CONVENTIONS.md` §13.2
// prohíbe.
//
// Es un ALIAS y no un tipo nuevo a propósito: así los widgets de este paquete siguen
// embebiendo `pulsable` sin tocar una línea.
type Pulsable = pulsable

// Encima es `:hover`: el puntero está sobre el widget.
func (p *pulsable) Encima() bool { return p.encima }

// Pulsado es `:active`: el botón del ratón sigue abajo.
func (p *pulsable) Pulsado() bool { return p.pulsado }

// Enfocado es `:focus-visible`. Fyne solo da el foco por teclado, así que la
// distinción del navegador se cumple sola.
func (p *pulsable) Enfocado() bool { return p.enfocado }

// AlCambiarEstado avisa a `f` cuando el puntero o el foco entran o salen de este
// control. Es el `group-hover`/`group-focus-within` de la web para un padre que vive
// fuera de este paquete: la fila de Calendar enseña su kebab mientras el foco o el
// puntero están en él, y sin el aviso lo escondía nada más llegarle el foco.
func (p *pulsable) AlCambiarEstado(f func()) { p.alCambio = f }

// nombreConDetalle distingue resultados homónimos sin recortar el
// contexto que solo cabe parcialmente en la fila visual.
func nombreConDetalle(nombre, detalle string) string {
	if detalle == "" || nombre == detalle {
		return nombre
	}
	return nombre + ", " + detalle
}
