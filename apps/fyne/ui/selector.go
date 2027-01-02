// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// medidaSelector es una fila de SELECT_SIZE en Form.tsx: la misma caja que un campo,
// con el hueco del chevron a la derecha.
//
// `pr-9`/`pr-5` es el relleno de la DERECHA, y `right-3`/`right-1` es lo que el chevron
// se separa del borde. El chevron encoge con la talla, o se come el texto.
type medidaSelector struct{ derecha, chevron, chevronX float32 }

var medidasSelector = [...]medidaSelector{
	CampoMD: {derecha: tema.Espacio(9), chevron: 16, chevronX: tema.Espacio(3)},
	CampoSM: {derecha: tema.Espacio(5), chevron: 12, chevronX: tema.Espacio(1)},
	// ponytail: la cabecera de vista no tiene NINGÚN selector en la web, así que esta
	// fila no está medida: hereda la de `sm` para que el índice no se salga del array
	// —`medidasSelector[t]` no comprueba nada— si alguien construye uno. En cuanto
	// aparezca un selector en el cromo, se mide y se sustituye.
	CampoCromo: {derecha: tema.Espacio(5), chevron: 12, chevronX: tema.Espacio(1)},
}

// MedidaSelector es lo que ocupa un selector: como un campo, con el hueco del chevron.
func MedidaSelector(t TallaCampo, ancho float32) fyne.Size {
	m, s := medidasCampo[t], medidasSelector[t]
	if ancho <= 0 {
		ancho = 2*tema.Borde + m.margen + s.derecha + tema.Rem
	}
	return fyne.NewSize(ancho, AltoCampo(t))
}

// Selector es `<Select>` de Form.tsx: la caja de un campo con el valor elegido y un
// chevron a la derecha.
//
// # La lista abierta no tiene referencia en la web, y hay que saberlo
//
// Un `<select>` despliega la lista del SISTEMA OPERATIVO, no una de la hoja: en macOS,
// en Windows y en GNOME se ve distinta, y no hay ningún número de CSS que copiar. Así
// que la lista de aquí se pinta con las medidas del OTRO desplegable de la suite, el
// que sí es nuestro (`Dropdown.tsx`): panel `rounded-lg` con borde y `p-1`, y filas
// `px-3 py-2 text-base` que se tiñen de `bg-subtle` al pasar por encima.
//
// ponytail: la lista no se desplaza ni busca por teclas. Techo: un selector de país con
// los 31 de la suite obliga a bajar con la rueda por una lista de 1.100 px. Se releva
// metiendo las filas en el panel con desplazamiento que traiga la familia de emergentes.
type Selector struct {
	widget.BaseWidget
	prefijo  prefijoLista
	Opciones []string
	Elegida  int
	Talla    TallaCampo
	// Ancho fija el ancho (en la web es `w-full`). Con 0, el mínimo.
	Ancho float32
	// Alto es un `h-*` de la clase sobre la talla (`<Select class="h-8">`): la caja
	// cambia de alto y el texto y el chevron siguen centrados. Con 0, el de la talla.
	Alto     float32
	Invalida bool
	AlElegir func(int)
	// AlEnfocar avisa de que el foco ha entrado o salido, para quien pinta alrededor de él
	// (el pelo de la fila «De» del redactor de Mail). Nil, a nadie.
	AlEnfocar func(bool)
	// Rotulo es el `aria-label`, YA traducido: el nombre del `<select>` cuando no lo da
	// una `<label>` («Canal para el bot»). Vacío: se anuncia el valor elegido.
	Rotulo string
	// Propio son las medidas de un `<select>` escrito a mano (ver SelectorPropio). Nil
	// es la talla.
	Propio *SelectorPropio
	// Ancla, si no es nil, es el objeto del que cuelga la lista en vez de este: el campo
	// de un PDF, que se ve como lo dibuja el documento y no como un selector.
	Ancla fyne.CanvasObject
	// Sobre es el token de lo que hay detrás del selector, contra lo que se compone al
	// apagarse. Vacío es `surface` (ver `Boton.Sobre`).
	Sobre string

	encima, enfocado, inerte bool
	abierto                  *Flotante
	r                        *selectorRenderer
	// alTocar, si no es nil, es lo que hace pulsar una de la lista (ver Sugerencias).
	alTocar func(int)
	// titulada es que la primera fila es el título de la lista, y conAccion, que la última
	// no es una opción: las dos, en gris (ver Sugerencias).
	titulada, conAccion bool
}

// apagada dice si esa fila no es una opción.
func (s *Selector) apagada(i int) bool {
	return s.titulada && i == 0 || s.conAccion && i == len(s.Opciones)-1
}

var (
	_ fyne.Widget       = (*Selector)(nil)
	_ fyne.Tappable     = (*Selector)(nil)
	_ fyne.Focusable    = (*Selector)(nil)
	_ fyne.Disableable  = (*Selector)(nil)
	_ fyne.Accessible   = (*Selector)(nil)
	_ desktop.Hoverable = (*Selector)(nil)
)

// AccessibilityLabel es el `aria-label` o, sin él, el valor elegido.
func (s *Selector) AccessibilityLabel() string {
	if s.Rotulo != "" {
		return s.Rotulo
	}
	return s.Valor()
}

// AccessibilityRole: un `<select>` cerrado es un botón que abre su lista (el «pop-up
// button» de macOS); Fyne no tiene el rol de combobox.
func (s *Selector) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// NuevoSelector crea un selector de talla md con esas opciones.
func NuevoSelector(opciones []string, alElegir func(int)) *Selector {
	s := &Selector{Opciones: opciones, AlElegir: alElegir}
	s.ExtendBaseWidget(s)
	return s
}

// Valor es el texto de la opción elegida, o vacío si no hay ninguna.
func (s *Selector) Valor() string {
	if s.Elegida < 0 || s.Elegida >= len(s.Opciones) {
		return ""
	}
	return s.Opciones[s.Elegida]
}

// Inerte es `disabled`.
func (s *Selector) Inerte(si bool) {
	s.inerte = si
	s.encima = false
	if si {
		s.prefijo = prefijoLista{}
		if s.abierto != nil {
			s.Alternar()
		}
	}
	s.Refresh()
}

// Disabled saca del tabulador el selector inerte.
func (s *Selector) Disabled() bool { return s.inerte }

// Enable y Disable completan fyne.Disableable: son [Selector.Inerte].
func (s *Selector) Enable() { s.Inerte(false) }

// Disable: ver Enable.
func (s *Selector) Disable() { s.Inerte(true) }

// Con devuelve el mismo selector con otra talla.
func (s *Selector) Con(t TallaCampo) *Selector { s.Talla = t; return s }

// SelectorPropio es un `<select>` que la web escribe A MANO con clases y deja con la
// flecha del navegador (`appearance: auto`): `border-border rounded border px-1 py-0.5
// text-2xs`, por ejemplo, el del estado de un comentario de CertiPDF. Su ancho, sin
// `w-*`, es la opción más ancha más el relleno, el borde y el hueco de la flecha.
//
// Medido en Chromium a raíz de 16px (2026-10-03, estados de CertiPDF, `text-2xs`
// con px-1): 87 de ancho con la opción más ancha en 56,47; 21 de alto —el `<select>` no
// respeta el `line-height` de la clase: usa el `normal` de la fuente—. La flecha y el
// hueco del texto son del NAVEGADOR, no de la clase, y salen iguales con `text-xs`
// (campos de CertiPDF, 26 de alto): el texto empieza 4 px más allá del relleno, y la
// flecha es un chevrón de 10×7 centrado a 9,25 del borde derecho.
type SelectorPropio struct {
	Campo CampoPropio
	// Alto es el que mide de verdad (el navegador no usa la caja de línea de la clase).
	Alto float32
}

// Las medidas de un `<select>` nativo de Chromium, medidas en CertiPDF.
const (
	// FlechaSelectNativo es lo que el ancho suma a la derecha del texto: el hueco de la
	// flecha más el del texto por la izquierda.
	FlechaSelectNativo float32 = 20.59
	// AltoSelectNativo2XS y AltoSelectNativoXS son los altos con `py-0.5 text-2xs` y
	// `py-1 text-xs`.
	AltoSelectNativo2XS float32 = 21
	AltoSelectNativoXS  float32 = 26
	// interiorSelectNativo es lo que el texto se separa del relleno por la izquierda.
	interiorSelectNativo float32 = 4
	// chevronSelectNativo es el lado del glifo que pinta la flecha a 10 de ancho, y
	// chevronXSelectNativo, lo que su caja se separa del borde derecho.
	chevronSelectNativo  float32 = 17
	chevronXSelectNativo float32 = 0.75
)

// La flecha de un `<select>` nativo NO es un chevrón de trazo: Chromium pinta un
// chevrón MACIZO, de brazos a 45° y 1,94 de grueso, que mide 9,31 × 6,03 y acaba a
// 4,375 del borde derecho, centrado en alto. No cambia con la letra: medido a 8
// aumentos (2026-09-25) con `text-2xs`, `text-xs` y `text-sm`, el mismo.
// flechaNativa es su contorno en la rejilla de 24 de los iconos, para un lado de 10.
const (
	flechaNativa        = "M3.3 0 0 3.3 11.175 14.475 22.35 3.3 19.05 0 11.175 7.875Z"
	ladoFlechaNativa    = 10
	anchoFlechaNativa   = 9.3125
	altoFlechaNativa    = 6.03
	derechaFlechaNativa = 4.375
)

// medidaPropia es el tamaño de un selector con medidas propias.
func (s *Selector) medidaPropia() fyne.Size {
	p := s.Propio
	ancho := s.Ancho
	if ancho <= 0 {
		opcion := s.masLarga(p.Campo.Texto)
		// Chromium da al `<select>` sin ancho un ancho ENTERO: medido 79 donde la
		// suma da 79,06 (estados de un comentario) y 64 donde da 64,42 (PNG/JPEG).
		ancho = float32(math.Round(float64(opcion + 2*p.Campo.MargenX + 2*tema.Borde + FlechaSelectNativo)))
	}
	return fyne.NewSize(ancho, p.Alto)
}

// masLarga es lo que ocupa su opción más larga.
func (s *Selector) masLarga(e tema.Escalon) (ancho float32) {
	for _, o := range s.Opciones {
		ancho = max(ancho, Medir(o, e, Normal).Width)
	}
	return ancho
}

// MinSize es la medida declarada.
func (s *Selector) MinSize() fyne.Size {
	s.ExtendBaseWidget(s)
	if s.Propio != nil {
		return s.medidaPropia()
	}
	m := MedidaSelector(s.Talla, s.Ancho)
	if s.Ancho <= 0 {
		// Sin ancho, un `<select>` mide su opción más larga.
		c, sel := medidasCampo[s.Talla], medidasSelector[s.Talla]
		for _, o := range s.Opciones {
			m.Width = max(m.Width, Medir(o, c.texto, Normal).Width+2*tema.Borde+c.margen+sel.derecha)
		}
	}
	if s.Alto > 0 {
		m.Height = s.Alto
	}
	return m
}

// Tapped abre y cierra la lista.
func (s *Selector) Tapped(*fyne.PointEvent) {
	if s.inerte {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(s); c != nil {
		enfocar(c, s)
	}
	s.Alternar()
}

func (s *Selector) ancla() fyne.CanvasObject {
	if s.Ancla != nil {
		return s.Ancla
	}
	return s
}

// Alternar abre la lista si está cerrada y la cierra si está abierta.
func (s *Selector) Alternar() {
	s.prefijo = prefijoLista{}
	if s.abierto != nil {
		s.abierto.Hide()
		s.abierto = nil
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(s.ancla())
	if c == nil || len(s.Opciones) == 0 || s.inerte {
		return
	}
	tactil := EsTactil()
	lista := s.listaConModo(tactil && enHoja(AreaUtil(c)))
	// Por `panel` y no por `s.abierto`, que al cerrarse es nil: a la capa se le puede pedir
	// sitio con la lista ya cerrada.
	panel := NuevoFlotante(lista, c)
	s.abierto = panel
	panel.AlCerrar(func() { s.abierto = nil })
	anchoInicial := lista.ancho
	var sitio SitioAncla
	panel.mostrarAnclado(tactil, func(ventana fyne.Size) (fyne.Position, fyne.Size) {
		hoja := tactil && enHoja(ventana)
		lista.cambiarModo(hoja)
		disponible := max(ventana.Height-tapadoEnCapa(c), 0)
		var pos fyne.Position
		var visible float32
		if hoja {
			lista.ancho = ventana.Width
			visible = min(lista.MinSize().Height, FraccionAltoHojaMenu*disponible)
			pos = fyne.NewPos(0, disponible-visible)
		} else {
			abs, mide := sitio.De(s.ancla())
			lista.ancho = min(max(anchoInicial, mide.Width), max(0, ventana.Width-2*MargenVentana))
			natural := lista.MinSize()
			var tope float32
			pos, tope = encajarMenu(abs, mide, natural, fyne.NewSize(ventana.Width, disponible), true, false, tema.Espacio(1))
			visible = min(natural.Height, tope)
		}
		if visible != lista.Size().Height {
			// Al cambiar el alto, mantenemos la elección a la vista sin
			// interceptar el desplazamiento del dedo en la misma geometría.
			lista.desplazado = lista.centrado(s.Elegida, visible)
		}
		return pos, fyne.NewSize(lista.ancho, visible)
	})
	if lista.hoja {
		panel.capa.entrar(c, DuracionHoja, lista.Size().Height, 1, 1)
	}
	// Con la lista abierta el teclado es de su capa: se enfoca el panel, que le pasa las
	// teclas al selector. Sin esto, tras abrirla con el ratón las flechas no llegaban.
	enfocar(c, lista)
}

// elegir fija la opción y avisa. Fuera de rango no hace nada: una lista vacía no tiene
// opción que elegir y un índice pasado es un fallo de quien lo pasa, no un estado.
func (s *Selector) elegir(i int) {
	if i < 0 || i >= len(s.Opciones) || i == s.Elegida || s.inerte {
		return
	}
	s.Elegida = i
	s.Refresh()
	if s.AlElegir != nil {
		s.AlElegir(i)
	}
}

// FocusGained enciende el aro.
func (s *Selector) FocusGained() { s.enfocado = true; s.Refresh(); s.avisarFoco() }

func (s *Selector) avisarFoco() {
	if s.AlEnfocar != nil {
		s.AlEnfocar(s.enfocado)
	}
}

// FocusLost lo apaga y cierra la lista: un desplegable abierto sin foco es un panel
// huérfano flotando sobre la pantalla.
func (s *Selector) FocusLost() {
	s.prefijo = prefijoLista{}
	s.enfocado = false
	if s.abierto != nil {
		s.abierto.Hide()
		s.abierto = nil
	}
	s.Refresh()
	s.avisarFoco()
}

// TypedRune busca la opción desde el teclado y conserva el espacio para abrir.
func (s *Selector) TypedRune(r rune) {
	if s.inerte {
		return
	}
	if r == ' ' {
		s.Alternar()
		return
	}
	i := s.prefijo.buscarDesde(r, s.Elegida, len(s.Opciones), func(i int) string {
		if s.apagada(i) {
			return ""
		}
		return s.Opciones[i]
	})
	if i >= 0 {
		s.elegir(i)
	}
}

func (s *Selector) elegirConTecla(i int) {
	s.prefijo = prefijoLista{}
	s.elegir(i)
}

// TypedKey mueve la elección con las flechas y abre o cierra con Intro y Escape, que es
// lo que hace un `<select>` con el teclado.
func (s *Selector) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyUp:
		s.elegirConTecla(s.Elegida - 1)
	case fyne.KeyDown:
		s.elegirConTecla(s.Elegida + 1)
	case fyne.KeyHome:
		s.elegirConTecla(0)
	case fyne.KeyEnd:
		s.elegirConTecla(len(s.Opciones) - 1)
	case fyne.KeyReturn, fyne.KeyEnter:
		s.Alternar()
	case fyne.KeyEscape, mobile.KeyBack:
		// Cerrado, Escape es del diálogo de encima: se lo tragaba, y con el foco en un
		// selector el diálogo no se cerraba.
		if s.abierto != nil {
			s.Alternar()
		} else {
			SubirEscape(s, e)
		}
	default: // el resto de teclas no son del selector; las atiende quien tenga el foco después
	}
}

// MouseIn y MouseOut son `hover:border-text-subtle`.
func (s *Selector) MouseIn(*desktop.MouseEvent) {
	if s.inerte {
		return
	}
	s.encima = true
	s.Refresh()
}

// MouseMoved no hace nada.
func (s *Selector) MouseMoved(*desktop.MouseEvent) {}

// MouseOut devuelve el borde a su reposo.
func (s *Selector) MouseOut() {
	if !s.encima {
		return
	}
	s.encima = false
	s.Refresh()
}

// CreateRenderer compone la caja, el aro, el rótulo y el chevron.
func (s *Selector) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relleno, borde, texto, pista := s.colores(v)
	c, m := s.medidas()
	s.r = &selectorRenderer{
		s:       s,
		aro:     NuevoAro(s.radio(), SinHueco, v),
		caja:    NuevaCaja(relleno, borde, s.radio()),
		rotulo:  Texto(s.Valor(), c.texto, Normal, texto),
		chevron: iconos.TrazoConTinta(iconos.ChevronAbajo, m.chevron, pista),
	}
	if s.Propio != nil {
		s.r.chevron = iconos.RellenoDeRuta(flechaNativa, ladoFlechaNativa, pista)
	}
	s.r.objetos = append(s.r.aro.Objetos(), s.r.caja.Objetos()...)
	s.r.objetos = append(s.r.objetos, s.r.rotulo, s.r.chevron.Objeto())
	return s.r
}

type selectorRenderer struct {
	s       *Selector
	aro     *Aro
	caja    *Caja
	rotulo  *canvas.Text
	chevron *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *selectorRenderer) MinSize() fyne.Size           { return r.s.MinSize() }
func (r *selectorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *selectorRenderer) Destroy()                     {}

func (r *selectorRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	c, m := r.s.medidas()
	// El texto se recorta con puntos suspensivos antes de la flecha: sin esto, una
	// opción larga (la del NAS de Drive a 360) se pintaba encima del chevrón.
	x := tema.Borde + c.margen
	Truncar(r.rotulo, r.s.Valor(), c.texto, Normal, max(t.Width-x-m.chevronX-m.chevron, 0))
	ColocarTexto(r.rotulo, c.texto, x, (t.Height-c.texto.Linea)/2)
	if r.s.Propio != nil {
		r.chevron.Colocar(t.Width-derechaFlechaNativa-anchoFlechaNativa, (t.Height-altoFlechaNativa)/2, ladoFlechaNativa)
		return
	}
	// `right-3` se mide desde la caja de BORDE, como el icono de un campo.
	r.chevron.Colocar(t.Width-m.chevronX-m.chevron, (t.Height-m.chevron)/2, m.chevron)
}

func (r *selectorRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relleno, borde, texto, pista := r.s.colores(v)
	r.caja.Pintar(relleno, borde)
	r.aro.Pintar(v)
	r.aro.Ver(r.s.enfocado)
	r.rotulo.Color = texto
	c, _ := r.s.medidas()
	r.rotulo.TextSize = c.texto.Tam
	r.Layout(r.s.Size()) // pone el texto, ya recortado al ancho
	r.rotulo.Refresh()
	r.chevron.TenirCon(pista)
}

// ---- la lista desplegada ----

// AltoOpcion es el alto de una fila de la lista: `py-2` arriba y abajo más la caja de
// línea de `text-base`, como un `MenuItem` de Dropdown.tsx.
var AltoOpcion = 2*tema.Espacio(2) + tema.TextoBase.Linea

// lista construye el panel con una fila por opción. Las medidas son las del panel de
// Dropdown.tsx: borde, `rounded-lg` y `p-1` (o hoja inferior `rounded-t-card` y `p-2`
// en móvil estrecho).
func (s *Selector) lista() *panelLista { return s.listaConModo(false) }

func (s *Selector) listaConModo(hoja bool) *panelLista {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := max(s.ancla().Size().Width, MedidaSelector(s.Talla, s.Ancho).Width)
	relleno := tema.Espacio(1)
	radio := tema.RadioLG
	if hoja {
		relleno = rellenoHojaMenu
		radio = tema.Forma("radius-card")
	}
	if s.Propio != nil && s.Ancho <= 0 {
		// Lo que cabe en el selector, con otra letra, puede no caber en la lista.
		ancho = max(ancho, float32(math.Ceil(float64(s.masLarga(tema.TextoBase)+2*(margenXOpcion+tema.Borde+relleno)))))
	}
	filas := make([]fyne.CanvasObject, len(s.Opciones))
	for i, o := range s.Opciones {
		filas[i] = nuevaOpcionConModo(s, i, o, ancho-2*(tema.Borde+relleno), hoja)
	}
	p := &panelLista{
		s:     s,
		hijos: filas,
		fondo: NuevaCaja(tema.Color("menu-surface", v), tema.Color("border", v), radio),
		ancho: ancho,
		hoja:  hoja,
	}
	p.ExtendBaseWidget(p)
	return p
}

// panelLista es el panel del desplegable: la caja con borde y las filas dentro, con el
// `p-1` de la hoja. Con más opciones de las que caben en su hueco —las cientos de zonas
// horarias del evento de Calendar, los veintiséis idiomas— se desplaza POR DENTRO, como
// un menú, y avisa de que queda más abajo.
type panelLista struct {
	widget.BaseWidget
	s     *Selector
	hijos []fyne.CanvasObject
	fondo *Caja
	ancho float32
	hoja  bool
	// desplazado es lo que las filas han subido dentro del panel.
	desplazado float32
	r          *panelRenderer
}

var (
	_ fyne.Scrollable = (*panelLista)(nil)
	_ fyne.Draggable  = (*panelLista)(nil)
	_ fyne.Focusable  = (*panelLista)(nil)
)

func (p *panelLista) cambiarModo(hoja bool) {
	if p.hoja == hoja {
		return
	}
	p.hoja = hoja
	for _, h := range p.hijos {
		if o, ok := h.(*opcion); ok {
			o.hoja = hoja
		}
	}
}

func (p *panelLista) margenInterior() float32 {
	if p.hoja {
		return tema.Borde + rellenoHojaMenu
	}
	return tema.Borde + tema.Espacio(1)
}

func (p *panelLista) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	if p.hoja {
		return fyne.NewSize(p.ancho, altoFilas(len(p.hijos))+2*rellenoHojaMenu+tema.Borde)
	}
	return fyne.NewSize(p.ancho, altoFilas(len(p.hijos))+2*(tema.Borde+tema.Espacio(1)))
}

func altoFilaSelector() float32 { return sueloTactil(AltoOpcion) }

func altoFilas(n int) float32 { return float32(n) * altoFilaSelector() }

// Scrolled desplaza las filas por dentro del panel, hasta el final.
func (p *panelLista) Scrolled(ev *fyne.ScrollEvent) {
	p.desplazar(p.desplazado-ev.Scrolled.DY, p.Size().Height)
}

// Dragged desplaza las filas con el dedo cuando el panel supera su hueco visible.
func (p *panelLista) Dragged(ev *fyne.DragEvent) {
	if ev == nil {
		return
	}
	p.desplazar(p.desplazado-ev.Dragged.DY, p.Size().Height)
}

// DragEnd termina el arrastre táctil del panel.
func (p *panelLista) DragEnd() {}

// desplazar pone el desplazamiento, acotado a lo que hay, para un panel de ese alto.
func (p *panelLista) desplazar(a, visible float32) {
	a = max(min(a, p.MinSize().Height-visible), 0)
	if a != p.desplazado {
		p.desplazado = a
		if p.r != nil {
			p.r.colocarFilas(p.Size())
			canvas.Refresh(p)
		}
	}
}

// centrado deja la fila elegida a mitad del panel, sin rebasar los extremos.
func (p *panelLista) centrado(i int, visible float32) float32 {
	h := altoFilaSelector()
	return max(0, min(p.margenInterior()+float32(i)*h-visible/2+h/2, p.MinSize().Height-visible))
}

// revelar trae la fila `i` a la vista si ha quedado fuera, sin mover nada si ya se ve.
func (p *panelLista) revelar(i int) {
	m := p.margenInterior()
	h := altoFilaSelector()
	arriba := m + float32(i)*h - p.desplazado
	switch alto := p.Size().Height; {
	case arriba < m:
		p.desplazar(p.desplazado-(m-arriba), alto)
	case arriba+h > alto-m:
		p.desplazar(p.desplazado+arriba+h-(alto-m), alto)
	}
}

// El panel se enfoca al abrirse y le pasa las teclas al selector, que es de quien son:
// las flechas mueven la elección, Intro y Escape cierran.
func (p *panelLista) FocusGained() {}
func (p *panelLista) FocusLost()   {}
func (p *panelLista) TypedRune(r rune) {
	antes := p.s.Elegida
	p.s.TypedRune(r)
	p.actualizarEleccion(antes)
}

func (p *panelLista) actualizarEleccion(antes int) {
	if p.s.abierto == nil || p.s.abierto.panel != p || p.s.Elegida == antes {
		return
	}
	p.revelar(p.s.Elegida)
	for _, i := range []int{antes, p.s.Elegida} {
		if i >= 0 && i < len(p.hijos) {
			p.hijos[i].Refresh()
		}
	}
}

// saltoPagina conserva una fila de referencia entre páginas consecutivas.
func saltoPagina(tecla fyne.KeyName, alto, fila float32) int {
	paso := max(1, int(alto/fila)-1)
	if tecla == fyne.KeyPageUp {
		return -paso
	}
	return paso
}

func (p *panelLista) TypedKey(e *fyne.KeyEvent) {
	antes := p.s.Elegida
	if e.Name == fyne.KeyPageUp || e.Name == fyne.KeyPageDown {
		paso := saltoPagina(e.Name, p.Size().Height-2*p.margenInterior(), altoFilaSelector())
		p.s.elegirConTecla(max(0, min(p.s.Elegida+paso, len(p.hijos)-1)))
	} else {
		p.s.TypedKey(e)
	}
	p.actualizarEleccion(antes)
}

func (p *panelLista) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	radio := tema.RadioLG
	if p.hoja {
		radio = tema.Forma("radius-card")
	}
	r := &panelRenderer{
		p:     p,
		marco: canvas.NewRectangle(color.NRGBA{}),
		aviso: nuevoMasAbajo(max(radio-tema.Borde, 0)),
	}
	// El borde otra vez, encima: las filas que se desplazan pasan por debajo de él.
	r.marco.StrokeWidth, r.marco.CornerRadius = tema.Borde, radio
	p.r = r
	r.objetos = slices.Concat(p.fondo.Objetos(), p.hijos, r.aviso.objetos(), []fyne.CanvasObject{r.marco})
	r.Refresh()
	return r
}

type panelRenderer struct {
	p       *panelLista
	marco   *canvas.Rectangle
	aviso   *masAbajo
	objetos []fyne.CanvasObject
}

// IsClip es el recorte del panel: las filas desplazadas no se salen de él.
func (r *panelRenderer) IsClip() {}

func (r *panelRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *panelRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *panelRenderer) Destroy() {
	if r.p.r == r {
		r.p.r = nil
	}
}

// Refresh repinta las filas: la elegida cambia con las flechas con la lista abierta.
func (r *panelRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// El panel puede seguir abierto al cambiar la apariencia desde otra app. La
	// caja y sus opciones deben cambiar juntas: tinta clara sobre papel oscuro, o
	// tinta oscura sobre el papel opaco del modo traslúcido.
	r.p.fondo.Pintar(tema.Color("menu-surface", v), tema.Color("border", v))
	for _, h := range r.p.hijos {
		h.Refresh()
	}
	r.Layout(r.p.Size())
}

func (r *panelRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.RadioLG
	if r.p.hoja {
		radio = tema.Forma("radius-card")
	}
	r.aviso.radio = max(radio-tema.Borde, 0)
	r.p.fondo.CambiarRadio(radio)
	r.marco.CornerRadius = radio
	abajo := radio
	if r.p.hoja {
		abajo = esquinaRecta
	}
	r.marco.BottomLeftCornerRadius, r.marco.BottomRightCornerRadius = abajo, abajo
	if r.p.hoja {
		r.p.fondo.CambiarRadioAbajo(abajo)
	} else {
		r.p.fondo.CambiarRadioAbajo(0) // las de arriba, y el relleno un borde por dentro
	}
	r.marco.StrokeColor = tema.Color("border", v)
	if r.p.hoja {
		b := tema.Borde
		r.p.fondo.Redimensionar(fyne.NewSize(t.Width+2*b, t.Height+b))
		for _, o := range r.p.fondo.Objetos() {
			o.Move(o.Position().SubtractXY(b, 0))
		}
		r.marco.Move(fyne.NewPos(-b, 0))
		r.marco.Resize(fyne.NewSize(t.Width+2*b, t.Height+b))
	} else {
		r.p.fondo.Redimensionar(t)
		r.marco.Move(fyne.Position{})
		r.marco.Resize(t)
	}
	r.colocarFilas(t)
}

// El desplazamiento conserva textos, colores y marcas. Solo se mueven las
// filas y cambia el aviso del borde inferior.
func (r *panelRenderer) colocarFilas(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.aviso.colocar(t, QuedaMasAbajo(r.p.MinSize().Height, r.p.desplazado, t.Height), v)
	m := r.p.margenInterior()
	alto := altoFilaSelector()
	for i, h := range r.p.hijos {
		h.Move(fyne.NewPos(m, m+float32(i)*alto-r.p.desplazado))
		h.Resize(fyne.NewSize(max(t.Width-2*m, 0), alto))
	}
}

// opcion es una fila de la lista: `px-3 py-2 text-base rounded-md`, con
// `hover:bg-menu-hover` y la elegida teñida de `menu-selected`.
type opcion struct {
	widget.BaseWidget
	s      *Selector
	i      int
	rotulo string
	ancho  float32
	hoja   bool
	encima bool
}

var (
	_ fyne.Tappable     = (*opcion)(nil)
	_ desktop.Hoverable = (*opcion)(nil)
)

// AccessibilityLabel conserva el nombre entero aunque se dibuje truncado.
func (o *opcion) AccessibilityLabel() string { return o.rotulo }

// AccessibilityRole distingue el título de las sugerencias de las filas pulsables.
func (o *opcion) AccessibilityRole() fyne.AccessibleRole {
	if o.s.titulada && o.i == 0 {
		return fyne.AccessibleRoleText
	}
	return fyne.AccessibleRoleButton
}

var margenXOpcion = tema.Espacio(3)

func nuevaOpcionConModo(s *Selector, i int, rotulo string, ancho float32, hoja bool) *opcion {
	o := &opcion{s: s, i: i, rotulo: rotulo, ancho: ancho, hoja: hoja}
	o.ExtendBaseWidget(o)
	return o
}

func (o *opcion) MinSize() fyne.Size {
	o.ExtendBaseWidget(o)
	return fyne.NewSize(o.ancho, altoFilaSelector())
}

func (o *opcion) Tapped(*fyne.PointEvent) {
	if o.s.inerte || (o.s.titulada && o.i == 0) {
		return
	}
	if o.s.alTocar != nil {
		o.s.alTocar(o.i)
		return
	}
	o.s.elegir(o.i)
	o.s.Alternar()
}

func (o *opcion) MouseIn(*desktop.MouseEvent)    { o.encima = true; o.Refresh() }
func (o *opcion) MouseMoved(*desktop.MouseEvent) {}
func (o *opcion) MouseOut()                      { o.encima = false; o.Refresh() }

func (o *opcion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &opcionRenderer{
		o:     o,
		fondo: canvas.NewRectangle(o.relleno(v)),
		texto: Texto(o.rotulo, tema.TextoBase, Normal, tema.Color("text", v)),
		tic:   iconos.TrazoConTinta(iconos.Tic, TamTicMenu, tema.Color("primary-text", v)),
	}
	r.fondo.CornerRadius = tema.RadioMD
	r.tic.Objeto().Hide()
	r.objetos = []fyne.CanvasObject{r.fondo, r.texto, r.tic.Objeto()}
	return r
}

func (o *opcion) relleno(v tema.Variante) color.NRGBA {
	switch {
	case o.i == o.s.Elegida:
		return tema.Color("menu-selected", v)
	case o.encima && (!o.s.titulada || o.i != 0):
		return tema.Color("menu-hover", v)
	}
	return color.NRGBA{}
}

type opcionRenderer struct {
	o       *opcion
	fondo   *canvas.Rectangle
	texto   *canvas.Text
	tic     *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *opcionRenderer) MinSize() fyne.Size           { return r.o.MinSize() }
func (r *opcionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *opcionRenderer) Destroy()                     {}

func (r *opcionRenderer) Layout(t fyne.Size) {
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	padX := margenXOpcion
	elegida := r.o.hoja && r.o.s != nil && r.o.i == r.o.s.Elegida
	anchoTexto := max(t.Width-2*padX, 0)
	if elegida {
		anchoTexto = max(anchoTexto-TamTicMenu-tema.Espacio(2), 0)
		r.tic.Colocar(t.Width-padX-TamTicMenu, (t.Height-TamTicMenu)/2, TamTicMenu)
		r.tic.Objeto().Show()
	} else {
		r.tic.Objeto().Hide()
	}
	Truncar(r.texto, r.o.rotulo, tema.TextoBase, Normal, anchoTexto)
	ColocarTexto(r.texto, tema.TextoBase, padX, (t.Height-tema.TextoBase.Linea)/2)
}

func (r *opcionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = r.o.relleno(v)
	r.fondo.Refresh()
	tinta := "text"
	if r.o.s.apagada(r.o.i) {
		tinta = "text-muted"
	}
	r.texto.Color = tema.Color(tinta, v)
	r.tic.TenirCon(tema.Color("primary-text", v))
	r.Layout(r.o.Size())
	r.texto.Refresh()
}

// medidas son las del campo y las de la flecha: las de la talla o las propias.
func (s *Selector) medidas() (medidaCampo, medidaSelector) {
	c, m := medidasCampo[s.Talla], medidasSelector[s.Talla]
	if p := s.Propio; p != nil {
		c.alto, c.margen, c.texto = p.Alto, p.Campo.MargenX+interiorSelectNativo, p.Campo.Texto
		m = medidaSelector{derecha: FlechaSelectNativo, chevron: chevronSelectNativo, chevronX: chevronXSelectNativo}
	}
	return c, m
}

// radio es el de la caja: `rounded-md` en Form.tsx; el propio de la clase si lo hay.
func (s *Selector) radio() float32 {
	if s.Propio != nil && s.Propio.Campo.Radio > 0 {
		return s.Propio.Campo.Radio
	}
	return tema.RadioMD
}

// colores son los del campo; con medidas propias, el borde es el de su token, fijo, y la
// tinta la que diga la clase.
func (s *Selector) colores(v tema.Variante) (relleno, borde, texto, pista color.NRGBA) {
	t := TintasDe(s, v)
	detras := t.Fondo(s.Sobre)
	relleno, borde, texto, _ = colorCampo(t, s.Invalida, s.encima, s.inerte, detras)
	// `text-primary-text` en la flecha. Es hermana del `<select>` y no hija, así que el
	// `disabled:opacity-50` no la alcanza: apagado, sigue con su color.
	pista = t.Color("primary-text")
	if p := s.Propio; p != nil {
		// La flecha del `<select>` nativo se pinta con `currentColor`: la tinta del texto
		// (medido en Chromium, en claro y en oscuro), no la pista tenue de Form.tsx.
		pista = texto
		if p.Campo.Borde != "" && !s.Invalida {
			borde = atenuar(t.Color(p.Campo.Borde), s.inerte, detras)
		}
		if p.Campo.Tinta != "" {
			texto = atenuar(t.Color(p.Campo.Tinta), s.inerte, detras)
			pista = texto
		}
		if p.Campo.Relleno != "" {
			relleno = atenuar(t.Color(p.Campo.Relleno), s.inerte, detras)
		}
	}
	return relleno, borde, texto, pista
}
