// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// Principal es la clave de la ventana de la app; las demás se llaman por lo que son
// («llamada», «pip»). Las de presentar no se recuerdan: van a pantalla completa.
const Principal = "principal"

// Marco es dónde y cómo estaba una ventana.
type Marco struct {
	// X e Y son las del contenido en las coordenadas del escritorio, y solo valen con
	// Situada: en Wayland una ventana no sabe dónde está.
	X       int  `json:"x"`
	Y       int  `json:"y"`
	Situada bool `json:"situada"`
	// Ancho y Alto van en unidades de Fyne, y no en píxeles: la misma ventana en un
	// monitor con otra escala mide lo mismo a la vista.
	Ancho float32 `json:"ancho"`
	Alto  float32 `json:"alto"`
	// Maximizada: lo demás es a donde vuelve al dejar de estarlo.
	Maximizada bool `json:"maximizada"`
}

// Rect es el sitio útil de un monitor (sin la barra de menús ni la de tareas), en las
// coordenadas del escritorio. Escala es cuántas de ellas hace una unidad de Fyne.
type Rect struct {
	X, Y, Ancho, Alto int
	Escala            float32
}

const (
	// altoTitulo es lo que se reserva encima del contenido para la barra de título, que
	// es por donde se coge la ventana. Un poco más que la de cualquiera de los tres.
	altoTitulo = 40
	// anchoAsa es el trozo de título que basta para cogerla con el ratón.
	anchoAsa = 120
	// ladoMinimo: por debajo, lo guardado no es de una ventana de verdad.
	ladoMinimo = 80
	// casiEntera: la ventana que ocupa esta parte del ancho y del alto del monitor ya no se
	// distingue de una maximizada.
	casiEntera = 0.95
	// restaurada es la parte del monitor que ocupa esa ventana al dejar de estarlo.
	restaurada = 0.8
)

// colocar dice dónde se abre una ventana que se quedó en `guardada`, con los monitores de
// ahora (el primero es el principal). false: no hay nada guardado que valga, y va la de
// por defecto. Se queda como estaba si cabe en un monitor y se puede coger por el título;
// si no —el monitor ya no está, o es más pequeño—, entera en el que más la tenía o, si
// ninguno la tiene, centrada en el principal.
func colocar(guardada Marco, monitores []Rect) (Marco, bool) {
	m := guardada
	if m.Ancho < ladoMinimo || m.Alto < ladoMinimo {
		return Marco{}, false
	}
	if len(monitores) == 0 {
		m.Situada = false // sin saber dónde hay sitio, la pone el sistema
		return m, true
	}
	mejor, tiene := suMonitor(m, monitores)
	ancho, alto := mejor.unidades()
	cabe := m.Ancho <= ancho && m.Alto <= alto
	m.Ancho, m.Alto = min(m.Ancho, ancho), min(m.Alto, alto)
	if !m.Situada || (cabe && tiene > 0 && seCoge(guardada, monitores)) {
		return m, true
	}
	if tiene == 0 {
		return mejor.centrar(m), true
	}
	an, al, tit := mejor.pixeles(m.Ancho), mejor.pixeles(m.Alto), mejor.pixeles(altoTitulo)
	m.X = min(max(m.X, mejor.X), mejor.X+mejor.Ancho-an)
	m.Y = min(max(m.Y, mejor.Y+tit), mejor.Y+mejor.Alto-al)
	return m, true
}

// suMonitor es el monitor que más ventana tiene, y cuánta; si ninguno tiene nada o no se
// sabe dónde está la ventana, el principal y cero.
func suMonitor(m Marco, monitores []Rect) (mejor Rect, tiene int) {
	mejor = monitores[0]
	if m.Situada {
		for _, r := range monitores {
			if s := r.comun(m); s > tiene {
				mejor, tiene = r, s
			}
		}
	}
	return mejor, tiene
}

// llena dice si la ventana ocupa casi todo su monitor. macOS no siempre la da entonces por
// maximizada: la que se agranda con «Rellenar» (el menú del botón verde, arrastrarla al
// borde de arriba o, según los ajustes, el doble clic en la barra de título) no lo está.
func llena(m Marco, monitores []Rect) bool {
	if len(monitores) == 0 {
		return false
	}
	r, _ := suMonitor(m, monitores)
	ancho, alto := r.unidades()
	return m.Ancho >= ancho*casiEntera && m.Alto >= alto*casiEntera
}

// conVuelta le da a la ventana un tamaño al que volver al dejar de estar maximizada. La que
// llena el monitor se abre maximizada, que se ve igual, y restaurada mide menos.
//
// Sin esto, el doble clic en la barra de título no hacía nada en macOS en la ventana que se
// abría así: porque 1280×800 no cabía en la pantalla, o porque se guardó «rellenada».
func conVuelta(m Marco, monitores []Rect) Marco {
	if !llena(m, monitores) {
		return m
	}
	r, _ := suMonitor(m, monitores)
	ancho, alto := r.unidades()
	m.Ancho, m.Alto, m.Maximizada = ancho*restaurada, alto*restaurada, true
	if m.Situada {
		m = r.centrar(m)
	}
	return m
}

// deFabrica es cómo se abre una ventana de tamaño `t` que nadie ha movido: recortada al
// monitor principal si no cabe.
func deFabrica(t fyne.Size, monitores []Rect) Marco {
	m := Marco{Ancho: t.Width, Alto: t.Height}
	if len(monitores) > 0 {
		ancho, alto := monitores[0].unidades()
		m.Ancho, m.Alto = min(m.Ancho, ancho), min(m.Alto, alto)
	}
	return conVuelta(m, monitores)
}

// centrar pone la ventana en medio del monitor, contando su título.
func (r Rect) centrar(m Marco) Marco {
	tit := r.pixeles(altoTitulo)
	m.X = r.X + (r.Ancho-r.pixeles(m.Ancho))/2
	m.Y = r.Y + tit + (r.Alto-tit-r.pixeles(m.Alto))/2
	return m
}

// unidades es la ventana más grande que cabe, con su título.
func (r Rect) unidades() (ancho, alto float32) {
	return float32(r.Ancho) / r.escala(), float32(r.Alto)/r.escala() - altoTitulo
}

func (r Rect) pixeles(u float32) int { return int(u * r.escala()) }

func (r Rect) escala() float32 {
	if r.Escala <= 0 {
		return 1
	}
	return r.Escala
}

// comun es cuánta ventana cae en el monitor.
func (r Rect) comun(m Marco) int {
	dx := min(m.X+r.pixeles(m.Ancho), r.X+r.Ancho) - max(m.X, r.X)
	dy := min(m.Y+r.pixeles(m.Alto), r.Y+r.Alto) - max(m.Y, r.Y)
	return max(dx, 0) * max(dy, 0)
}

// seCoge dice si en algún monitor se ve bastante barra de título como para mover la
// ventana. Una que cuelga por un lado o pisa dos monitores se deja como la persona la puso.
func seCoge(m Marco, monitores []Rect) bool {
	for _, r := range monitores {
		tit := r.pixeles(altoTitulo) / 2 // con que se vea media, se coge
		dx := min(m.X+r.pixeles(m.Ancho), r.X+r.Ancho) - max(m.X, r.X)
		if dx >= r.pixeles(anchoAsa) && m.Y-tit >= r.Y && m.Y <= r.Y+r.Alto {
			return true
		}
	}
	return false
}

// recordada es una ventana que se recuerda.
type recordada struct {
	clave string
	donde string // la preferencia en que se guarda
	// ultima es lo último que se sabe de ella (al principio, lo guardado o lo de por
	// defecto) y escrita lo que hay en las preferencias.
	ultima, escrita Marco
	repuesta        bool // salió con lo guardado y no con lo de por defecto
	// cerrar es lo mismo que pulsar su X; nil hasta que existe la ventana nativa.
	cerrar func()
}

// recordadas solo se toca en el hilo de la interfaz.
var recordadas = map[fyne.Window]*recordada{}

// Recordar abre `w` donde y como la persona la dejó, y si nunca la ha movido, con el tamaño
// `porDefecto`. Va en el sitio de `w.Resize`, antes de enseñarla. Se guarda al perder el
// foco y al cerrarla. En el móvil no hay ventana que mover y solo pone el tamaño.
func Recordar(w fyne.Window, clave string, porDefecto fyne.Size) {
	if a := fyne.CurrentApp(); a == nil || a.Driver().Device().IsMobile() {
		w.Resize(porDefecto)
		return
	}
	pantallas := monitores(w)
	r := &recordada{clave: clave, donde: preferencia(clave), ultima: deFabrica(porDefecto, pantallas)}
	if v, ok := w.(interface{ DeApp() string }); ok && v.DeApp() != "" {
		r.donde += "_" + v.DeApp() // varias apps en un binario (conjunto)
	}
	recordadas[w] = r
	_ = json.Unmarshal([]byte(fyne.CurrentApp().Preferences().String(r.donde)), &r.escrita)
	if m, ok := colocar(r.escrita, pantallas); ok {
		r.ultima, r.repuesta = conVuelta(m, pantallas), true
	}
	w.Resize(fyne.NewSize(r.ultima.Ancho, r.ultima.Alto))
	if d, ok := w.(desktop.Window); ok && r.ultima.Situada {
		d.RequestPosition(r.ultima.X, r.ultima.Y)
	}
	seguir(w, r)
}

// PorDefecto cambia el tamaño de por defecto de una ventana que otro ya recuerda: una
// sección que prefiere otras medidas que las del `main`. Si la persona la dejó de un
// tamaño, ese manda.
func PorDefecto(w fyne.Window, t fyne.Size) {
	r := recordadas[w]
	if r != nil && r.repuesta {
		return
	}
	if r != nil {
		r.ultima = deFabrica(t, monitores(w))
		t = fyne.NewSize(r.ultima.Ancho, r.ultima.Alto)
	}
	w.Resize(t)
}

// Cerrada guarda cómo se queda una ventana secundaria y deja de seguirla. Va en su
// `SetOnClosed`, cuando la ventana todavía existe: cerrarla desde un botón propio no pasa
// por la X ni le quita antes el foco.
func Cerrada(w fyne.Window) {
	guardar(w)
	delete(recordadas, w)
}

// guardar apunta cómo está la ventana, si ha cambiado.
func guardar(w fyne.Window) {
	r := recordadas[w]
	if r == nil {
		return
	}
	ahora, ok := medir(w)
	if !ok || w.FullScreen() {
		return
	}
	r.ultima = quedaAsi(r.ultima, ahora, monitores(w))
	if r.ultima == r.escrita {
		return
	}
	datos, err := json.Marshal(r.ultima)
	if err != nil {
		return
	}
	r.escrita = r.ultima
	fyne.CurrentApp().Preferences().SetString(r.donde, string(datos))
}

// quedaAsi es lo que se guarda: de una maximizada, o de una que llena el monitor, solo que
// lo está. Sus medidas son las del monitor, y con ellas «Restaurar» la dejaría igual de
// grande.
func quedaAsi(antes, ahora Marco, monitores []Rect) Marco {
	if ahora.Maximizada || llena(ahora, monitores) {
		antes.Maximizada = true
		return antes
	}
	return ahora
}

// preferencia es dónde se guarda. Con guion bajo y no con punto: una clave con punto se
// lee como un texto sin traducir (el guardián de `catalogos`).
func preferencia(clave string) string { return "ventana_" + clave }
