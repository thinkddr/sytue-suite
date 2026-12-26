// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El editor de capítulos de Gestionar (EditorDeCapitulos.tsx). Los capítulos SON líneas de
// la descripción: esto las escribe en el campo, que se guarda con el Guardar de siempre, y
// no toca ninguna otra línea.

// descripcionMax es lo que admite el servicio.
const descripcionMax = 5000

// EditorCapitulos son los datos del editor.
type EditorCapitulos struct {
	Lista []Capitulo
	// Campos es el título de cada uno; viven en App para no perder el foco al repintar.
	Campos []*ui.Entrada
	// Nuevo es el título del que se añade en el momento de ahora. AlAnadir nil: no hay
	// reproductor que diga por dónde va.
	Nuevo    *ui.Entrada
	Largo    bool // no cabe en la descripción
	AlAnadir func()
	AlIr     func(time.Duration)
	AlQuitar func(Capitulo)
}

func editorCapitulos(v Vista, d EditorCapitulos) fyne.CanvasObject {
	bloques := []ui.Bloque{
		{Obj: Parrafo(v, v.Traduce("watch.chapters"), tema.TextoSM, ui.SemiNegrita, "text"), Margen: tema.Espacio(0.5)},
		{Obj: Parrafo(v, v.Traduce("chapters.hint"), tema.TextoXS, ui.Normal, "text-muted"), Margen: tema.Espacio(3)},
	}
	for i, c := range d.Lista {
		quitar := ui.NuevoBotonIcono(iconos.Papelera, v.Traduce("chapters.remove", i18n.Vars{"title": c.Titulo}), func() { d.AlQuitar(c) })
		quitar.Lado = max(ui.LadoIconoSM, ui.SueloTactil(ui.LadoIconoSM))
		bloques = append(bloques, ui.Bloque{
			Obj: container.New(ui.FilaAuto{Hueco: HuecoFila, Derecha: 3, Elastico: 2, Partir: true},
				enlaceMinuto(v, c.Inicio, d.AlIr), d.Campos[i], quitar),
			Margen: tema.Espacio(2),
		})
	}
	if len(d.Lista) > 0 && !indiceValido(d.Lista) {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("chapters.invalid"), tema.TextoXS, ui.Normal, "warning-text"), Margen: tema.Espacio(2)})
	}
	if d.AlAnadir != nil {
		anadir := ui.NuevoBoton(v.Traduce("chapters.addHere"), d.AlAnadir).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Mas, iconos.TallaSM)
		anadir.Inerte = strings.TrimSpace(d.Nuevo.Texto()) == ""
		var fila fyne.CanvasObject = container.New(ui.FilaAuto{Hueco: HuecoFila, Derecha: 2, Elastico: 1, Partir: true}, d.Nuevo, anadir)
		if v.Ventana > 0 && v.Ventana < ui.CorteSM {
			fila = ui.PilaBloques(ui.Bloque{Obj: d.Nuevo, Margen: HuecoFila}, ui.Bloque{Obj: Fila(anadir)})
		}
		bloques = append(bloques, ui.Bloque{Obj: fila, Margen: tema.Espacio(1)})
	}
	if d.Largo {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("chapters.tooLong"), tema.TextoXS, ui.Normal, "danger-text")})
	}
	return ui.PilaBloques(bloques...)
}

// indiceValido dice si esas líneas forman un índice (CapitulosDe): si no, en la página del
// vídeo no saldría ninguno, y hay que decirlo donde se escriben.
func indiceValido(caps []Capitulo) bool {
	lineas := make([]string, len(caps))
	for i, c := range caps {
		lineas[i] = Duracion(c.Inicio) + " " + c.Titulo
	}
	return len(CapitulosDe(strings.Join(lineas, "\n"))) > 0
}

// ---- En la app ----

// datosCapitulos son los del editor; nil en un directo que aún no se ha grabado, que no
// tiene minutos.
func (a *App) datosCapitulos() *EditorCapitulos {
	vid := a.ges.video
	if vid.Kind == "live" && vid.Status != "ready" {
		return nil
	}
	lista := LineasDeCapitulo(a.gDescripcion.Texto())
	a.ges.capitulos = lista
	d := &EditorCapitulos{Lista: lista, Nuevo: a.gCapitulo, Largo: a.ges.capituloLargo, AlQuitar: func(c Capitulo) {
		a.escribirDescripcion(QuitarCapitulo(a.gDescripcion.Texto(), c.Inicio))
	}, AlIr: a.irAlMinuto}
	if a.visor != nil && a.visor.Mando != nil {
		d.AlAnadir = a.anadirCapitulo
	}
	for i, c := range lista {
		if i == len(a.gCapitulos) {
			a.gCapitulos = append(a.gCapitulos, a.campoCapitulo(i))
		}
		campo := a.gCapitulos[i]
		campo.PonerMarcaDeAgua(a.v.Traduce("chapters.titleField", i18n.Vars{"time": Duracion(c.Inicio)}))
		if !campo.Enfocado() && campo.Texto() != c.Titulo {
			campo.PonerTexto(c.Titulo)
		}
		d.Campos = append(d.Campos, campo)
	}
	return d
}

// campoCapitulo es el título de la fila i. Se escribe en la descripción al salir de él o
// con Intro, no a cada letra: a medias dejaría un capítulo sin título.
func (a *App) campoCapitulo(i int) *ui.Entrada {
	e := ui.NuevaEntrada("").Con(tallaCampo())
	dejar := func() {
		if a.ruta != RutaGestionar || i >= len(a.ges.capitulos) {
			return
		}
		c, titulo := a.ges.capitulos[i], strings.TrimSpace(e.Texto())
		if titulo == "" || titulo == c.Titulo {
			e.PonerTexto(c.Titulo)
			return
		}
		a.escribirDescripcion(PonerCapitulo(a.gDescripcion.Texto(), c.Inicio, titulo, a.v.Traduce("chapters.start")))
	}
	e.AlTeclear = alIntro(dejar)
	e.AlEnfocar = func(si bool) {
		if !si {
			dejar()
		}
	}
	return e
}

func (a *App) anadirCapitulo() {
	titulo := strings.TrimSpace(a.gCapitulo.Texto())
	if titulo == "" || a.visor == nil || a.visor.Mando == nil {
		return
	}
	en := a.visor.Mando.Posicion()
	if a.escribirDescripcion(PonerCapitulo(a.gDescripcion.Texto(), en, titulo, a.v.Traduce("chapters.start"))) {
		a.gCapitulo.PonerTexto("")
		a.pintar()
	}
}

// escribirDescripcion pone la descripción nueva en su campo si cabe; si no, lo dice y deja
// la que había entera.
func (a *App) escribirDescripcion(nueva string) bool {
	a.ges.capituloLargo = utf8.RuneCountInString(nueva) > descripcionMax
	if !a.ges.capituloLargo {
		a.gDescripcion.PonerTexto(nueva)
	}
	a.pintar()
	return !a.ges.capituloLargo
}

// descripcionTecleada repinta cuando lo escrito a mano cambia los capítulos.
func (a *App) descripcionTecleada(s string) {
	if a.ruta == RutaGestionar && a.ges.video.ID != "" && !slices.Equal(LineasDeCapitulo(s), a.ges.capitulos) {
		a.pintar()
		return
	}
	a.pintarSiGestionar()
}
