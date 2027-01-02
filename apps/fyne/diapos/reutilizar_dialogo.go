// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/anfitrion"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// OtrasPresentaciones son las de la persona, de las que se reutilizan diapositivas: las pone la app
// al abrir una presentación. Sin ellas quedan los ficheros.
type OtrasPresentaciones struct {
	// Listar las busca, sin la abierta.
	Listar func(ctx context.Context, q, cursor string) (api.PaginaSuite, error)
	// Leer es el contenido de una, y Medios, los audios de su narración.
	Leer   func(ctx context.Context, id string) (string, error)
	Medios func(id string) *Medios
	// Comentarios son los hilos abiertos de una, y Traer los guarda en la abierta. Pueden faltar.
	Comentarios func(ctx context.Context, id string) ([]api.DocComment, error)
	Traer       func(ctx context.Context, cs []api.ImportadoComentario) error
	AlTraer     func()
}

// presentacionLeida es la que se ha leído, sin interpretar.
type presentacionLeida struct {
	titulo, contenido string
	medios            *Medios
	comentarios       []api.DocComment
}

// dialogoReutilizar es `ReutilizarDialog.tsx`: de dónde salen y qué diapositivas.
type dialogoReutilizar struct {
	e        *Editor
	c        fyne.Canvas
	dlg      *ui.Dialogo
	otra     *Modelo
	titulo   string
	medios   *Medios
	marcadas map[int]bool
	conserva bool
	leyendo  bool
	// Las secciones y los comentarios de la otra se traen solo si se pide, y solo se ofrecen si
	// los tiene: quien los escribió no los escribió para esta.
	comentarios                  []api.DocComment
	conSecciones, conComentarios bool

	fuentes, aviso, lista *fyne.Container
	insertar              *ui.Boton
	todas                 *ui.Eleccion
	casillas              []*ui.Eleccion
}

// ReutilizarDiapositivas abre el diálogo «Reutilizar diapositivas».
func (e *Editor) ReutilizarDiapositivas() {
	c := fyne.CurrentApp().Driver().CanvasForObject(e.raiz)
	if c == nil || e.ctx.SoloLectura || e.patron {
		return
	}
	e.TerminarEscritura()
	d := &dialogoReutilizar{
		e: e, c: c, marcadas: map[int]bool{},
		fuentes: container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 9, Partir: true, SaltoFila: tema.Espacio(2)}),
		aviso:   container.New(ui.Columna{}),
		lista:   container.New(ui.Columna{Hueco: tema.Espacio(2)}),
	}
	d.insertar = ui.NuevoBoton(e.t("action.insert"), func() {
		is := make([]int, 0, len(d.marcadas))
		for i := range d.marcadas {
			is = append(is, i)
		}
		d.traer(is)
	})
	d.insertar.Inerte = true
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
		ui.NuevoBoton(e.t("action.cancel"), func() { d.dlg.Cerrar() }).Con(ui.Fantasma, ui.TallaMD), d.insertar)
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		ui.NuevoParrafo(e.t("slides.reuse.intro"), tema.TextoSM, ui.Normal, "text-muted", e.variante()), d.fuentes, d.aviso, d.lista)
	d.aviso.Hide()
	d.lista.Hide()
	d.pintarFuentes()
	d.dlg = ui.NuevoDialogo(e.t("slides.reuse"), cuerpo).Con(ui.DialogoLG, pie)
	d.dlg.RotuloCerrar = e.t("ui.close")
	d.dlg.Mostrar(c)
	e.reutiliza = d
}

// pintarFuentes son los dos botones de dónde y, mientras se lee, la rueda.
func (d *dialogoReutilizar) pintarFuentes() {
	e := d.e
	boton := func(clave string, f func()) *ui.Boton {
		b := ui.NuevoBoton(e.t(clave), f).Con(ui.Secundario, ui.TallaMD)
		b.Inerte = d.leyendo
		return b
	}
	d.fuentes.Objects = nil
	if e.Otras != nil {
		d.fuentes.Add(boton("list.heading.presentation", d.elegirSuya))
	}
	d.fuentes.Add(boton("list.new.open", func() {
		editor.ElegirDelSistema(func(rutas []string) { d.deFichero(rutas[0]) })
	}))
	if d.leyendo {
		r := ui.NuevaRueda(16, "text-muted", e.variante())
		r.Rotulo = e.t("editor.opening")
		d.fuentes.Add(r)
	}
	d.fuentes.Refresh()
}

// elegirSuya abre el selector de la suite con las presentaciones de la persona.
func (d *dialogoReutilizar) elegirSuya() {
	e := d.e
	sel := &ui.SelectorSuite{
		Origen: api.ElegirDocs, Locale: e.Idioma, GlifoElemento: "M3.5 5h17v11h-17Z M12 16v3.5 M8.5 19.5h7",
		Textos: ui.TextosSelector{
			Titulo: e.t("list.heading.presentation"), Buscar: e.t("list.filter.placeholder"),
			Vacio: e.t("list.empty.title"), Fallo: e.t("list.error.title"), Reintentar: e.t("list.retry"),
			MasResultados: e.t("ribbon.more"), Cancelar: e.t("action.cancel"), Cerrar: e.t("ui.close"),
		},
		Cargar: func(ctx context.Context, _, q, cursor string) (api.PaginaSuite, error) {
			return e.Otras.Listar(ctx, q, cursor)
		},
		AlElegir: func(x api.Elegible) {
			d.leer(func(ctx context.Context) (presentacionLeida, error) {
				s, err := e.Otras.Leer(ctx, x.ID)
				o := presentacionLeida{titulo: x.Nombre, contenido: s}
				if e.Otras.Medios != nil {
					o.medios = e.Otras.Medios(x.ID)
				}
				if e.Otras.Comentarios != nil && err == nil {
					o.comentarios, _ = e.Otras.Comentarios(ctx, x.ID) // sin ellos se reutiliza igual
				}
				return o, err
			})
		},
	}
	sel.Mostrar(d.c)
}

// deFichero lee un .pptx o un .odp del equipo, en el equipo.
func (d *dialogoReutilizar) deFichero(ruta string) {
	d.leer(func(context.Context) (presentacionLeida, error) {
		nombre, datos, err := anfitrion.LeerLocal(storage.NewFileURI(ruta).String())
		if err != nil {
			return presentacionLeida{}, err
		}
		res, err := model.ImportWithComments(nombre, datos)
		if err != nil {
			return presentacionLeida{}, err
		}
		if res.Kind != model.KindPresentation {
			return presentacionLeida{}, errSinDiapositivas
		}
		o := presentacionLeida{titulo: res.Title, contenido: res.Content, medios: mediosDeFichero(res.Media)}
		if d.e.Otras != nil && d.e.Otras.Traer != nil {
			o.comentarios = comentariosDeFichero(res.Comments)
		}
		return o, nil
	})
}

// traer mete las elegidas. La voz de cada una se copia antes a este documento, fuera del hilo de
// la interfaz; la que no se pueda, entra sin ella y se dice.
func (d *dialogoReutilizar) traer(indices []int) {
	otra, voces := d.otra, vocesDe(d.otra, indices)
	meter := func(o *Modelo) {
		ids := d.e.insertarReutilizadas(o, d.titulo, indices, d.conserva, d.conSecciones)
		if ids == nil {
			return
		}
		d.dlg.Cerrar()
		if d.conComentarios {
			d.e.traerComentarios(d.comentarios, ids)
		}
	}
	if len(voces) == 0 {
		meter(otra)
		return
	}
	d.ocupar(true)
	d.e.lanzar()(func() {
		faltan := copiarVoces(d.medios, d.e.Medios, voces)
		fyne.Do(func() {
			d.ocupar(false)
			if len(faltan) > 0 {
				otra = otra.sinVoces(faltan)
				d.e.avisar("slides.narration.importFailed", "slides.narration.importFailed.detail")
			}
			meter(otra)
		})
	})
}

// ocupar apaga los botones y enseña la rueda mientras se espera.
func (d *dialogoReutilizar) ocupar(si bool) {
	d.leyendo = si
	d.pintarFuentes()
	d.contar()
	d.dlg.Recolocar()
}

// leer trae otra presentación fuera del hilo de la interfaz y la enseña.
func (d *dialogoReutilizar) leer(traer func(context.Context) (presentacionLeida, error)) {
	if d.leyendo {
		return
	}
	d.aviso.Hide()
	d.ocupar(true)
	d.e.lanzar()(func() {
		ctx, cancelar := context.WithTimeout(context.Background(), time.Minute)
		defer cancelar()
		leida, err := traer(ctx)
		var otra *Modelo
		if err == nil {
			otra, err = leerOtra(leida.contenido)
		}
		fyne.Do(func() {
			d.leyendo = false
			d.pintarFuentes()
			if err != nil {
				slog.Warn("diapos: no se pudo leer la presentación de la que reutilizar", "error", err)
				d.aviso.Objects = []fyne.CanvasObject{ui.NuevaAyudaEnLinea(d.e.t("import.error.title")).ConTono(ui.AyudaPeligro)}
				d.aviso.Show()
				d.contar()
				d.dlg.Recolocar()
				return
			}
			d.otra, d.titulo, d.medios, d.marcadas = otra, leida.titulo, leida.medios, map[int]bool{}
			d.comentarios = leida.comentarios
			d.pintarLista()
		})
	})
}

// pintarLista son las diapositivas de la otra, cada una con su casilla.
func (d *dialogoReutilizar) pintarLista() {
	e := d.e
	d.casillas = make([]*ui.Eleccion, len(d.otra.Diapos))
	celdas := make([]fyne.CanvasObject, len(d.otra.Diapos))
	for i, x := range d.otra.Diapos {
		partes := []string{e.ctx.Traducir("slides.number", i18n.Vars{"n": i + 1}), TituloCast(x)}
		k := ui.NuevaCasilla(strings.Join(slices.DeleteFunc(partes, func(s string) bool { return s == "" }), ": "), func(bool) { d.marcar(i) })
		k.Escalon, k.AnchoEtiqueta = tema.TextoSM, anchoCeldaReutil-tema.Espacio(6)
		d.casillas[i] = k
		l := NuevoLienzo(d.otra, i)
		l.ConPasos, l.Paso, l.Variante, l.AlTema = true, Pasos(x), e.variante(), true
		l.Rotulo = func(c string) string { return e.t(c) }
		celdas[i] = container.New(ui.Columna{Hueco: tema.Espacio(1)}, nuevaMiniQueMarca(l, func() { d.marcar(i) }), k)
	}
	d.todas = ui.NuevaCasilla(e.t("slides.present.grid"), func(bool) {
		todas := len(d.marcadas) == len(d.otra.Diapos)
		clear(d.marcadas)
		for i := range d.otra.Diapos {
			if !todas {
				d.marcadas[i] = true
			}
		}
		d.contar()
	})
	quiere := container.New(ui.FilaAuto{Hueco: tema.Espacio(4), Derecha: 9, Partir: true, SaltoFila: tema.Espacio(1)},
		d.todas, casillaDe(e.t("slides.reuse.keepTheme"), &d.conserva))
	if len(d.otra.Secciones()) > 0 {
		quiere.Add(casillaDe(e.t("slides.reuse.sections"), &d.conSecciones))
	}
	if slices.ContainsFunc(d.comentarios, func(c api.DocComment) bool { _, es := c.AnclaDiapo(); return es }) {
		quiere.Add(casillaDe(e.t("slides.reuse.comments"), &d.conComentarios))
	}
	rejilla := container.New(ui.Rejilla{Min: anchoCeldaReutil, Hueco: tema.Espacio(3)}, celdas...)
	ancho := ui.AnchoCuerpoTalla(ui.DialogoLG, d.c.Size())
	s := container.NewVScroll(ui.AlAnchoFluido(ancho, rejilla))
	s.SetMinSize(fyne.NewSize(0, min(ui.AltoA(rejilla, ancho), altoListaReutil)))
	d.lista.Objects = []fyne.CanvasObject{
		ui.NuevoParrafo(cmp.Or(d.titulo, e.t("slides.reuse")), tema.TextoSM, ui.SemiNegrita, "text", e.variante()).Recortado(1),
		quiere,
	}
	if d.otra.Proteccion.bloquea() {
		d.lista.Add(ui.NuevaAyudaEnLinea(e.t("slides.reuse.locks")))
	}
	d.lista.Add(s)
	d.lista.Show()
	d.contar()
	d.dlg.Recolocar()
}

// casillaDe es una casilla que pone y quita `valor`.
func casillaDe(rotulo string, valor *bool) *ui.Eleccion {
	var k *ui.Eleccion
	k = ui.NuevaCasilla(rotulo, func(bool) {
		*valor = !*valor
		k.Marcada = *valor
		k.Refresh()
	})
	k.Marcada = *valor
	return k
}

func (d *dialogoReutilizar) marcar(i int) {
	if d.marcadas[i] {
		delete(d.marcadas, i)
	} else {
		d.marcadas[i] = true
	}
	d.contar()
}

// contar pone cada casilla y el botón según lo marcado.
func (d *dialogoReutilizar) contar() {
	for i, k := range d.casillas {
		k.Marcada = d.marcadas[i]
		k.Refresh()
	}
	if d.todas != nil {
		d.todas.Marcada = len(d.marcadas) == len(d.casillas)
		d.todas.Parcial = len(d.marcadas) > 0 && !d.todas.Marcada
		d.todas.Refresh()
	}
	d.insertar.Inerte = len(d.marcadas) == 0 || d.leyendo
	d.insertar.Refresh()
}

// Medidas de la lista: celdas de `minmax(10rem, 1fr)` y `max-h-96`.
var (
	anchoCeldaReutil float32 = 160
	altoListaReutil          = tema.Espacio(96)
)

// miniQueMarca es la miniatura de una diapositiva, que marca su casilla al pulsarla. El foco y el
// nombre los lleva la casilla.
type miniQueMarca struct {
	widget.BaseWidget
	lienzo   *Lienzo
	alPulsar func()
}

var _ fyne.Tappable = (*miniQueMarca)(nil)

func nuevaMiniQueMarca(l *Lienzo, alPulsar func()) *miniQueMarca {
	m := &miniQueMarca{lienzo: l, alPulsar: alPulsar}
	m.ExtendBaseWidget(m)
	return m
}

func (m *miniQueMarca) Tapped(*fyne.PointEvent) { m.alPulsar() }

// AltoPara es el alto de la diapositiva a ese ancho (ui.AltoA).
func (m *miniQueMarca) AltoPara(ancho float32) float32 { return ancho / m.lienzo.M.Proporcion() }

func (m *miniQueMarca) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(ui.NuevoLiso("border"), container.New(ui.Margen{Izq: tema.Borde, Arr: tema.Borde, Der: tema.Borde, Abj: tema.Borde}, m.lienzo)))
}
