// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # El marco de la app (Marco.tsx, Nav.tsx y MenuDeOpciones.tsx)
//
// El de las demás apps de la suite: el carril de navegación a la izquierda —un cajón en
// el teléfono—, la cabecera de la vista quieta arriba y las fotos pasando por debajo. Lo
// que no es mirar fotos vive en el «…» de la cabecera.

// destinos es el carril: mirar la galería y, aparte, las dos de ordenarla.
var destinos = [...][]Seccion{
	{SecFotos, SecFavoritas, SecAlbumes, SecCompartidos},
	{SecRepetidas, SecPapelera},
}

// Lateral es el carril con la sección en la que se está.
func Lateral(v Vista, activa Seccion, alIr func(Seccion)) fyne.CanvasObject {
	secciones := make([]fyne.CanvasObject, 0, len(destinos))
	for _, grupo := range destinos {
		filas := make([]fyne.CanvasObject, 0, len(grupo))
		for _, sec := range grupo {
			if v.SinServidor && sec == SecCompartidos {
				continue
			}
			f := ui.NuevaFilaLateral(v.Traduce(clavesNav[sec]), glifoDeSeccion(v, sec, sec == activa), func() {
				if alIr != nil {
					alIr(sec)
				}
			})
			f.Activa = sec == activa
			filas = append(filas, f)
		}
		secciones = append(secciones, ui.NuevaSeccionLateral("", filas...))
	}
	return ui.NuevoLateral(v.Traduce("ui.mainNav"), container.New(ui.Columna{}, secciones...))
}

func glifoDeSeccion(v Vista, s Seccion, activa bool) fyne.CanvasObject {
	tinta := "sidebar-fg-muted"
	if activa {
		tinta = "sidebar-fg"
	}
	if s == SecRepetidas {
		return iconos.TrazoDeRuta(glifoRepetidas, ui.GlifoMenu, tema.Color(tinta, v.Variante)).Objeto()
	}
	return iconos.Trazo(iconosNav[s], ui.GlifoMenu, tinta, v.Variante).Objeto()
}

// tituloDeSeccion es el de la cabecera de su página y el de la barra del teléfono.
func tituloDeSeccion(v Vista, s Seccion) string {
	if s == SecRepetidas {
		return v.Traduce("dup.title") // dice lo que son; «Repetidas» es para el carril
	}
	return v.Traduce(clavesNav[s])
}

// cabeceraDe es la de una sección: su título, que en el teléfono ya dice la barra.
func cabeceraDe(v Vista, s Seccion, acciones ...fyne.CanvasObject) *ui.CabeceraApp {
	c := ui.NuevaCabeceraApp(tituloDeSeccion(v, s), acciones...)
	c.RepiteLaBarra = true
	return c
}

// cabeceraConVuelta es la de una página que cuelga de otra: la flecha a ella delante.
func cabeceraConVuelta(v Vista, claveVolver string, alVolver func(), titulo, detalle string, acciones ...fyne.CanvasObject) *ui.CabeceraApp {
	c := ui.NuevaCabeceraApp(titulo, acciones...)
	c.Subtitulo = detalle
	volver := ui.EsAtras(ui.NuevoBotonIcono(iconos.ChevronIzquierda, v.Traduce(claveVolver), alVolver))
	volver.Lado = ui.LadoIconoLG
	c.Vuelta = volver
	return c
}

// conCabecera es la página de una vista. La cabecera se la lleva quien monta el marco, que
// la deja quieta encima del desplazamiento; sin él (los guardianes), va delante.
func conCabecera(v Vista, galeria bool, cab *ui.CabeceraApp, bloques ...ui.Bloque) *fyne.Container {
	pagina := Envolver(v, galeria, ui.PilaBloques(bloques...))
	if v.AlCabecera != nil {
		v.AlCabecera(cab)
		return pagina
	}
	return container.New(&cabeceraEncima{}, pagina, cab)
}

// cabeceraEncima pone la cabecera arriba y la página debajo. La página va primero para que
// lo que se pega arriba, al salir por su borde, pase por debajo de la cabecera.
type cabeceraEncima struct{ ancho float32 }

func (l *cabeceraEncima) alto(cab fyne.CanvasObject, ancho float32) float32 {
	if c, ok := cab.(*ui.CabeceraApp); ok && ancho > 0 {
		c.Ancho = ancho
	}
	return cab.MinSize().Height
}

func (l *cabeceraEncima) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.alto(objs[1], l.ancho)+objs[0].MinSize().Height)
}

func (l *cabeceraEncima) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.ancho = t.Width
	h := l.alto(objs[1], t.Width)
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(fyne.NewSize(t.Width, h))
	objs[0].Move(fyne.NewPos(0, h))
	objs[0].Resize(fyne.NewSize(t.Width, max(t.Height-h, 0)))
}

// menuDeOpciones es el «…» de una cabecera. Las opciones se arman al abrirlo.
func menuDeOpciones(v Vista, opciones func() []fyne.CanvasObject) *ui.BotonIcono {
	rotulo := v.Traduce("gallery.options")
	var b *ui.BotonIcono
	b = ui.NuevoBotonIcono(iconos.Puntos, rotulo, func() { mostrarMenu(rotulo, b, opciones()) })
	b.Lado = ui.LadoIconoLG
	return b
}

// opcionDeMenu es una de las opciones de un grupo del menú: está puesta o no.
type opcionDeMenu struct {
	rotulo string
	puesta bool
	al     func()
}

// grupoDeMenu son unas opciones con su rótulo encima.
func grupoDeMenu(v Vista, clave string, opciones ...opcionDeMenu) []fyne.CanvasObject {
	elems := append(make([]fyne.CanvasObject, 0, 1+len(opciones)), rotuloDeMenu(v, clave))
	for _, o := range opciones {
		elems = append(elems, marcable(o))
	}
	return elems
}

func marcable(o opcionDeMenu) *ui.ElementoMenu {
	e := ui.NuevoElementoMenu(o.rotulo, iconos.Ninguno, o.al)
	e.Marcada = o.puesta
	return e
}

// gruposConFilete junta los grupos que traen algo, con un filete entre ellos.
func gruposConFilete(grupos ...[]fyne.CanvasObject) []fyne.CanvasObject {
	var elems []fyne.CanvasObject
	for _, g := range grupos {
		if len(g) == 0 {
			continue
		}
		if len(elems) > 0 {
			elems = append(elems, ui.NuevoSeparadorMenu())
		}
		elems = append(elems, g...)
	}
	return elems
}

// AnchoBuscador es el `md:w-64` del buscador de una cabecera, y AnchoBuscadorAlbum el
// `md:w-56` del de un álbum, que lleva más mandos al lado.
const (
	AnchoBuscador      = 64 * 0.25 * tema.Rem
	AnchoBuscadorAlbum = 56 * 0.25 * tema.Rem
)

// buscadorDeCabecera le da su ancho al buscador: el suyo desde `md` y, en el teléfono, el
// de la pantalla menos el «…» (`w-[calc(100vw-5.25rem)]`), para que vayan en una línea.
func buscadorDeCabecera(v Vista, campo fyne.CanvasObject, ancho float32) fyne.CanvasObject {
	if v.Ventana > 0 && v.Ventana < ui.CorteMD {
		ancho = v.Ventana - 5.25*tema.Rem
	}
	return anchoFijo(campo, ancho)
}
