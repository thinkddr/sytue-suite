// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Solo se montan las tarjetas que se ven
//
// Un cuaderno en columnas o en lista tenía TODAS sus tarjetas en el árbol: repintar uno
// de 1.000 notas eran ~30 ms aunque se reutilizaran, porque se colocaban, se medían y se
// recorrían las mil, y la memoria crecía con el cuaderno (medido el 2026-11-24,
// docs/roadmap.md). `columnaVirtual` es `columnaTarjetas` con las tarjetas REPARTIDAS
// todas —cada una con su alto, que la tarjeta recuerda por ancho aunque no esté montada
// (MedidaTarjetaNota)— y COLGADAS solo las que caen en el desplazador, más una vista por
// arriba y otra por abajo para que el tabulador y la rueda tengan adónde ir. Al desplazar
// entran las que llegan (Lienzo.alDesplazar) y las que salen se sueltan: su renderer lo
// tira Fyne cuando caduca.
//
// Las que se escriben, se renombran, se arrastran o tienen el foco van SIEMPRE colgadas:
// soltarlas les quitaría el foco y lo escrito (`Tarjeta.fija`).
//
// EL TABULADOR. El gestor de foco de Fyne solo recorre lo que está en el árbol, así que
// con lo colgado se paraba una vista más allá y daba la vuelta. Dos cosas lo arreglan:
// la tarjeta que se lleva el foco sin verse se trae a la vista (`mostrar`), y con ella
// se cuelga la vista siguiente; y la primera y la última de cada columna van siempre
// colgadas, para que el tabulador pase de la última de una columna a la PRIMERA de la
// siguiente (y Mayúsculas+Tab, al revés) aunque estén a una página de distancia.
//
// El mínimo de la columna es el de todas, así que el desplazador mide lo mismo que antes
// y la barra no cambia; y el ancho al que se mide, el de la última vez que se colocó
// (`Lienzo.anchos`), como lo medían las tarjetas con su tamaño de entonces.

// claveColumna es qué columna del lienzo es: la de cada columna de la vista en columnas,
// la de la lista o la del árbol que no llena el panel. Con ella se recuerda su ancho.
type claveColumna int

const (
	columnaLista claveColumna = -1 - iota
	columnaArbol
)

// columnaVirtual es el layout de la columna (ver arriba). c es su contenedor, cuyos
// objetos son las tarjetas colgadas.
type columnaVirtual struct {
	hueco float32
	// destino es la columna de la vista en columnas: vacía sigue siendo un destino
	// visible y alcanzable para el asa (16 de alto como mínimo).
	destino bool
	l       *Lienzo
	clave   claveColumna
	todas   []*Tarjeta
	c       *fyne.Container
	// ancho es el del último Layout (o el recordado, antes de él); ys y altos, dónde
	// cae y cuánto mide cada tarjeta a ese ancho.
	ancho     float32
	ys, altos []float32
}

var _ fyne.Layout = (*columnaVirtual)(nil)

// nuevaColumnaVirtual arma la columna con esas tarjetas, en ese orden.
func (l *Lienzo) nuevaColumnaVirtual(clave claveColumna, hueco float32, destino bool, tarjetas []*Tarjeta) *fyne.Container {
	cv := &columnaVirtual{hueco: hueco, destino: destino, l: l, clave: clave, todas: tarjetas, ancho: l.anchos[clave]}
	cv.c = container.NewWithoutLayout()
	cv.c.Layout = cv
	l.virtuales = append(l.virtuales, cv)
	for _, t := range tarjetas {
		t.alEnfocar = func() { cv.mostrar(t) }
	}
	if cv.ancho > 0 {
		// Lo que se colgaría al ancho de la última vez: el primer pintado de la columna
		// nueva no espera a su Layout para tener tarjetas.
		cv.medir(cv.ancho)
		cv.montar()
	} else {
		// Sin ancho todavía no se sabe qué se ve: todas, como antes, hasta el Layout.
		cv.c.Objects = objetosDe(tarjetas)
	}
	return cv.c
}

// anchoDe es el ancho al que va una tarjeta en una columna de ese ancho: las filas de
// una sublista entran `1.75rem` por nivel (Tarjeta.sangriaNivel).
func anchoDe(t *Tarjeta, ancho float32) (x, w float32) {
	x = min(t.sangriaNivel(), ancho/2)
	return x, ancho - x
}

// MinSize es el de la columna entera, como `ui.Columna`: cada tarjeta a su ancho.
func (cv *columnaVirtual) MinSize([]fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for i, t := range cv.todas {
		w := t.Size().Width
		if cv.ancho > 0 {
			_, w = anchoDe(t, cv.ancho)
		}
		m := MedidaTarjetaNota(t, w)
		if i > 0 {
			alto += cv.hueco
		}
		alto += m.Height
		ancho = max(ancho, m.Width)
	}
	if cv.destino {
		alto = max(alto, cv.altoVacia())
	}
	return fyne.NewSize(ancho, alto)
}

// altoVacia es lo que se reserva a una columna para soltar en ella. En el teléfono van una
// debajo de otra y, con un filtro que vacía las dos primeras, la única nota salía a media
// pantalla: basta con lo que coge el dedo (`max-md:min-h-11`).
func (cv *columnaVirtual) altoVacia() float32 {
	if w := cv.l.AnchoVentana; w > 0 && w < ui.Estrecho {
		return tema.Espacio(11)
	}
	return tema.Espacio(16)
}

// AltoCon es el alto de la columna entera A ESE ANCHO, sin esperar a su Layout: lo que
// pregunta quien la apila (`ui.AltoA`). Sin ancho, el mínimo de siempre.
func (cv *columnaVirtual) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	if ancho <= 0 {
		return cv.MinSize(nil).Height
	}
	var alto float32
	for i, t := range cv.todas {
		_, w := anchoDe(t, ancho)
		if i > 0 {
			alto += cv.hueco
		}
		alto += altoDe(t, w)
	}
	if cv.destino {
		alto = max(alto, cv.altoVacia())
	}
	return alto
}

// pilaColumna es el `Stack` de una columna con su marca de destino, que además dice su
// alto A UN ANCHO.
//
// La rejilla que apila las columnas en el teléfono y en la tableta pregunta el alto de
// cada una al ancho que le va a dar (`ui.AltoA`). Con un `Stack` pelado la respuesta era
// el mínimo de la columna, contado al ancho de la vez anterior —o sin repartir, la
// primera—: en cuanto el texto de una tarjeta partía en más líneas de las contadas, la
// columna de debajo se montaba encima de ella (a 360, «Cajas» sobre el estado de
// «Presupuesto»).
type pilaColumna struct{}

var _ fyne.Layout = pilaColumna{}

func (pilaColumna) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return layout.NewStackLayout().MinSize(objs)
}

func (pilaColumna) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	layout.NewStackLayout().Layout(objs, t)
}

// AltoCon es el de la columna, que va la primera.
func (pilaColumna) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	if len(objs) == 0 {
		return 0
	}
	return altoDe(objs[0], ancho)
}

// Layout reparte todas las tarjetas a ese ancho y coloca las que se ven.
func (cv *columnaVirtual) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	cv.ancho = t.Width
	if cv.l.anchos == nil {
		cv.l.anchos = map[claveColumna]float32{}
	}
	cv.l.anchos[cv.clave] = t.Width
	cv.medir(t.Width)
	cv.montar()
	cv.colocar()
}

// medir apunta dónde cae y cuánto mide cada tarjeta en una columna de ese ancho: el alto
// que pide A SU ANCHO (ver columnaTarjetas).
func (cv *columnaVirtual) medir(ancho float32) {
	cv.ys, cv.altos = cv.ys[:0], cv.altos[:0]
	var y float32
	for _, t := range cv.todas {
		_, w := anchoDe(t, ancho)
		alto := altoDe(t, w)
		cv.ys, cv.altos = append(cv.ys, y), append(cv.altos, alto)
		y += alto + cv.hueco
	}
}

// montar cuelga las tarjetas que caen en la vista (y las fijas) y suelta las demás.
// Devuelve si ha cambiado algo.
func (cv *columnaVirtual) montar() bool {
	if len(cv.ys) != len(cv.todas) {
		return false
	}
	desde, hasta, todo := cv.vista()
	objs := make([]fyne.CanvasObject, 0, len(cv.c.Objects)+1)
	ultima := len(cv.todas) - 1
	for i, t := range cv.todas {
		dentro := todo || (cv.ys[i]+cv.altos[i] >= desde && cv.ys[i] <= hasta) || t.fija() ||
			i == 0 || i == ultima // las del tabulador entre columnas (ver arriba)
		t.fuera = !dentro
		if dentro {
			objs = append(objs, t)
		}
	}
	if slices.Equal(objs, cv.c.Objects) {
		return false
	}
	cv.c.Objects = objs
	return true
}

// colocar pone cada tarjeta colgada en su sitio.
func (cv *columnaVirtual) colocar() {
	if len(cv.ys) != len(cv.todas) {
		return
	}
	for i, t := range cv.todas {
		if t.fuera {
			continue
		}
		x, w := anchoDe(t, cv.ancho)
		t.Move(fyne.NewPos(x, cv.ys[i]))
		t.Resize(fyne.NewSize(w, cv.altos[i]))
	}
}

// mostrar trae a la vista la tarjeta que se ha llevado el foco sin que se vea nada de
// ella: el tabulador la alcanzó porque estaba colgada (una vista más allá, o la primera
// o la última de la columna). Por arriba, su borde de arriba al de la vista; por abajo,
// su borde de abajo al de la vista, sin pasarse del de arriba si es más alta que ella.
// La que se ve aunque sea un poco no se mueve: un clic nunca desplaza.
func (cv *columnaVirtual) mostrar(t *Tarjeta) {
	s := cv.l.desplazador
	i := slices.Index(cv.todas, t)
	if s == nil || s.Content == nil || i < 0 || len(cv.ys) != len(cv.todas) {
		return
	}
	arriba, ok := dentroDe(s.Content, cv.c)
	if !ok {
		return
	}
	desde := arriba.Y + cv.ys[i]
	hasta := desde + cv.altos[i]
	if hasta <= s.Offset.Y || desde >= s.Offset.Y+s.Size().Height {
		cv.l.traer(desde, hasta, cv.hueco)
	}
}

// traer desplaza lo justo para que se vea entero lo que va de `desde` a `hasta`, con ese aire:
// el `scrollIntoView({block: 'nearest'})` de la web. De lo que no cabe se ve el principio.
func (l *Lienzo) traer(desde, hasta, aire float32) {
	s := l.desplazador
	alto, y := s.Size().Height, s.Offset.Y
	switch {
	case desde >= y && hasta <= y+alto, desde <= y && hasta >= y+alto:
		return
	case desde < y:
		y = desde - aire
	default:
		y = min(hasta-alto+aire, desde-aire)
	}
	y = max(min(y, s.Content.Size().Height-alto), 0)
	s.ScrollToOffset(fyne.NewPos(s.Offset.X, y))
	// ScrollToOffset no avisa a OnScrolled: las tarjetas que entran, a mano.
	l.alDesplazar()
}

// traerNota trae a la vista la tarjeta de esa nota, si está en el lienzo.
func (l *Lienzo) traerNota(id string) {
	t := l.vivas[id]
	if t == nil || l.desplazador == nil || l.desplazador.Content == nil {
		return
	}
	for _, cv := range l.virtuales {
		i := slices.Index(cv.todas, t)
		if i < 0 || len(cv.ys) != len(cv.todas) {
			continue
		}
		if arriba, ok := dentroDe(l.desplazador.Content, cv.c); ok {
			l.traer(arriba.Y+cv.ys[i], arriba.Y+cv.ys[i]+cv.altos[i], cv.hueco)
		}
		return
	}
	if arriba, ok := dentroDe(l.desplazador.Content, t); ok {
		l.traer(arriba.Y, arriba.Y+t.Size().Height, MargenLienzo)
	}
}

// alDesplazar cuelga lo que entra en la vista y suelta lo que sale.
func (cv *columnaVirtual) alDesplazar() {
	if cv.montar() {
		cv.colocar()
		cv.c.Refresh()
	}
}

// vista es lo que se ve de la columna, en sus coordenadas y con una vista de más por
// cada lado; todo, si la columna no está en el desplazador del lienzo (entonces no hay
// manera de saber qué se ve, y se cuelga entera, como antes).
func (cv *columnaVirtual) vista() (desde, hasta float32, todo bool) {
	s := cv.l.desplazador
	if s == nil || s.Content == nil {
		return 0, 0, true
	}
	arriba, ok := dentroDe(s.Content, cv.c)
	if !ok {
		return 0, 0, true
	}
	alto := s.Size().Height
	if alto <= 0 {
		alto = ventana([]fyne.CanvasObject{cv.c}).Height
	}
	y := s.Offset.Y - arriba.Y
	return y - alto, y + 2*alto, false
}

// dentroDe es dónde está o dentro de raíz, bajando solo por contenedores, que es todo lo
// que hay entre el contenido del desplazador y una columna del lienzo.
func dentroDe(raiz, o fyne.CanvasObject) (fyne.Position, bool) {
	if raiz == o {
		return fyne.Position{}, true
	}
	c, ok := raiz.(*fyne.Container)
	if !ok {
		return fyne.Position{}, false
	}
	for _, h := range c.Objects {
		if p, ok := dentroDe(h, o); ok {
			return h.Position().Add(p), true
		}
	}
	return fyne.Position{}, false
}

// alDesplazar es lo que hace el lienzo al moverse su desplazador: cada columna cuelga lo
// que entra en la vista.
func (l *Lienzo) alDesplazar() {
	for _, cv := range l.virtuales {
		cv.alDesplazar()
	}
}

// fija dice si la tarjeta va colgada aunque no se vea: soltarla le quitaría el foco, lo
// escrito o el arrastre.
func (t *Tarjeta) fija() bool {
	return t.Editor != nil || t.Renombrar != nil || t.arrastrando || t.enfocado ||
		(t.mas != nil && t.mas.enfoque) || (t.render != nil && t.render.asa != nil && t.render.asa.enfocada)
}
