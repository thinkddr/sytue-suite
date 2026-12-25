// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

// Contrapartida de `PanelTareas` y `PosponerModal` (components/Tareas.tsx) y de
// `verTareas`, `cambiarTarea` y `posponer` de NotesApp.tsx: las tareas de todos los
// cuadernos en una lista; se marcan, se cancelan y se posponen sin abrir su cuaderno.
// Se filtran por lo escrito (título o sitio), cada sitio lleva el color de su cuaderno
// y los días que ya pasaron se marcan «Atrasadas», con «Hoy» para traerlas.

import (
	"cmp"
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// estadoTareas es lo de la vista «Tareas».
type estadoTareas struct {
	fase   Fase
	estado string
	lista  []api.Tarea
}

// filtroDeTareas es el filtro de «Tareas»: lo escrito y su campo, el mismo de un
// repintado a otro para no quitarle el foco a quien escribe. Se queda al cambiar de
// pestaña, como en la web, y se vacía al entrar en la vista desde otra.
type filtroDeTareas struct {
	texto string
	campo *ui.Entrada
}

// estadosTarea son las tres pestañas, con el rótulo de cada una (el de los filtros del
// diario para las dos primeras, como la web).
var estadosTarea = [...][2]string{
	{api.TareaAbierta, "filter.unchecked"},
	{api.TareaHecha, "filter.checked"},
	{api.TareaCancelada, "tasks.cancelled"},
}

// verTareas abre la vista en un estado y la carga.
func (p *Pantalla) verTareas(estado string) {
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	p.vista, p.cajon = VistaTareas, false
	p.tareas = estadoTareas{fase: Cargando, estado: estado}
	p.Repintar()
	// Por valor: la carga es de la vista, no hereda el contexto de quien repinta.
	cargar := p.cargarTareas
	{
		notaFuncion := cargar
		notaArgumento0 := estado
		p.iniciar(func() { notaFuncion(notaArgumento0) })
	}
}

// cargarTareas trae las tareas de un estado. Fuera del hilo.
func (p *Pantalla) cargarTareas(estado string) {
	if p.svc == nil || !p.hayRed() {
		p.enHilo(func() { p.tareas.fase = SinConexion; p.Repintar() })
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	ls, err := p.svc.ListTasks(ctx, estado)
	p.enHilo(func() {
		if p.tareas.estado != estado {
			return // se ha cambiado de pestaña mientras llegaba
		}
		p.tareas.fase = FaseDe(err, p.hayRed(), len(ls))
		p.tareas.lista = ls
		p.Repintar()
	})
}

// cabeceraTareas son «Nueva tarea» y el segmentado de los tres estados, a la derecha del
// título. En un teléfono no caben con él: los estados bajan a su línea, como el `flex-wrap` de
// la web.
func (p *Pantalla) cabeceraTareas(v tema.Variante) (derecha, debajo fyne.CanvasObject) {
	estados := make([]fyne.CanvasObject, 0, len(estadosTarea))
	for _, e := range estadosTarea {
		estados = append(estados, segmento(p.tr.T(e[1], nil), "", p.tareas.estado == e[0], v, func() { p.verTareas(e[0]) }))
	}
	segmentos := container.New(filaCentro{hueco: HuecoSegmento}, estados...)
	if !p.hayRed() || p.svc == nil {
		return segmentos, nil
	}
	nueva := ui.NuevoBoton(p.tr.T("tasks.add", nil), p.dialogoNuevaTarea).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Mas, GlifoAccion)
	if p.anchoVentana() < ui.CorteSM {
		return nueva, segmentos
	}
	return container.New(filaCentro{hueco: tema.Espacio(2)}, nueva, segmentos), nil
}

// vistaTareas es la página: el título, el segmentado de los tres estados y las tareas
// agrupadas por el sitio donde viven (Tareas.tsx).
func (p *Pantalla) vistaTareas(v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	derecha, debajo := p.cabeceraTareas(v)
	var cuerpo fyne.CanvasObject
	switch p.tareas.fase {
	case Cargando:
		cuerpo = filasDeCarga(FilasEsqueletoTareas, 1)
	case Vacia:
		// El glifo del destino «Tareas» y, en las pendientes, de dónde salen: una tarea
		// escrita en cualquier cuaderno o día (Tareas.tsx).
		vacio := vacioPagina{glifo: iconos.Trazo(iconos.Tic, ui.LadoGlifoVacio, "text-subtle", v), frase: "tasks.empty." + p.tareas.estado}
		if p.tareas.estado == api.TareaAbierta {
			vacio.pista = "tasks.emptyHint"
		}
		cuerpo = vacioDePagina(p.tr, vacio)
	case Fallo:
		// Un fallo no es «no hay tareas»: lo dice, y se vuelve a pedir la misma pestaña.
		estado := p.tareas.estado
		cuerpo = falloDePagina(p.tr, func() { p.verTareas(estado) })
	case SinConexion:
		cuerpo = fraseVacia(t("offline.status", nil), v)
	case SinSesion:
		cuerpo = fraseVacia(t("error.sessionExpired", nil), v)
	case Prohibida:
		cuerpo = fraseVacia(t("forbidden.title", nil), v)
	case Exito:
		// Las de un mismo sitio —su día («Hoy», o la fecha) o su cuaderno— van bajo un
		// solo rótulo, en vez de repetirlo debajo de cada una.
		var grupos []fyne.CanvasObject
		filas := make([]fyne.CanvasObject, 0, len(p.tareas.lista))
		var primera api.Tarea
		donde := ""
		cerrar := func() {
			if len(filas) > 0 {
				grupos = append(grupos, container.New(ui.Columna{Hueco: tema.Espacio(1)}, p.rotuloTareas(donde, primera, v), filasDePagina(filas...)))
			}
			// Una rebanada NUEVA: el contenedor del grupo se queda con la anterior.
			filas = make([]fyne.CanvasObject, 0, 4)
		}
		for _, x := range p.tareas.lista {
			d := p.dondeEsta(x)
			// El filtro mira el título y el sitio, sin acentos ni mayúsculas.
			if !buscar.Contiene(x.Title, p.filtroTareas.texto) && !buscar.Contiene(d, p.filtroTareas.texto) {
				continue
			}
			if d != donde {
				cerrar()
				donde, primera = d, x
			}
			filas = append(filas, p.filaTarea(x, v))
		}
		cerrar()
		if len(grupos) == 0 {
			// Hay tareas y el filtro las oculta todas: se dice y se ofrece quitarlo.
			grupos = append(grupos, nadaConElFiltro(p.tr, "tasks.noMatches", p.vaciarFiltroTareas))
		}
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(4)}, p.filaFiltroTareas(v),
			container.New(ui.Columna{Hueco: tema.Espacio(6)}, grupos...))
	}
	if debajo != nil {
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(4)}, container.New(ui.Fila{}, debajo), cuerpo)
	}
	return paginaDe(t("tasks.title", nil), derecha, cuerpo, v)
}

// campoFiltroTareas es el campo del filtro: sin caja, sobre una raya, como el buscador
// y la captura del día.
func (p *Pantalla) campoFiltroTareas() *ui.Entrada {
	f := &p.filtroTareas
	if f.campo == nil {
		f.campo = campoDeFiltro(p.tr.T("tasks.filter", nil), &f.texto, p.Repintar)
	}
	return f.campo
}

// filaFiltroTareas es la lupa y el campo sobre su raya (`.notes-capture`).
func (p *Pantalla) filaFiltroTareas(v tema.Variante) fyne.CanvasObject {
	return filaDeFiltro(p.campoFiltroTareas(), v)
}

// campoDeFiltro es el campo del filtro de una página, que deja lo escrito en `texto`.
func campoDeFiltro(rotulo string, texto *string, repintar func()) *ui.Entrada {
	c := ui.NuevaEntrada(rotulo).ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(1), MargenY: (tema.Espacio(9) - 2*tema.Borde - tema.TextoBase.Linea) / 2,
		Texto: tema.TextoBase, Plano: true,
	})
	c.Rotulo = rotulo
	c.PonerTexto(*texto)
	c.AlCambiar(func(s string) {
		if s != *texto {
			*texto = s
			repintar()
		}
	})
	return c
}

func filaDeFiltro(campo *ui.Entrada, v tema.Variante) fyne.CanvasObject {
	fila := container.New(&filaElastica{hueco: tema.Espacio(1), elastico: 1},
		celdaFila(Icono(iconos.Buscar, 16, "text-subtle", v)), campo)
	return container.New(&subrayado{py: tema.Espacio(1)}, canvas.NewRectangle(tema.Color("border-subtle", v)), fila)
}

// vaciarFiltroTareas deja el filtro en blanco, también en el campo si ya existe.
func (p *Pantalla) vaciarFiltroTareas() {
	p.filtroTareas.texto = ""
	if c := p.filtroTareas.campo; c != nil {
		c.PonerTexto("")
	}
	p.Repintar()
}

// atrasada es una tarea pendiente de un día del diario que ya pasó: lo que se quedó
// sin hacer. Hecha o cancelada no lo está.
func (p *Pantalla) atrasada(x api.Tarea) bool {
	return p.tareas.estado == api.TareaAbierta && x.DailyDate != "" && x.DailyDate < time.Now().Format(time.DateOnly)
}

// rotuloTareas es el rótulo de un sitio: el punto del color de su cuaderno, si se
// conoce, el sitio y, si es un día que ya pasó, «Atrasadas» en tinta de aviso.
func (p *Pantalla) rotuloTareas(donde string, x api.Tarea, v tema.Variante) fyne.CanvasObject {
	piezas := make([]fyne.CanvasObject, 0, 3)
	elastico := 0
	if c, ok := p.colorDeCuaderno(x.NotebookID); ok {
		piezas = append(piezas, puntoCuaderno(c))
		elastico = 1
	}
	piezas = append(piezas, rotuloGrupo(donde, v))
	if p.atrasada(x) {
		piezas = append(piezas, lineaTok(p.tr.T("tasks.overdue", nil), tema.TextoXS, ui.Medio, "warning-text", v))
	}
	return container.New(&filaElastica{hueco: tema.Espacio(2), elastico: elastico, encoger: true}, piezas...)
}

// LadoPuntoCuaderno es el punto del color de un cuaderno en las filas de otras vistas
// (`h-2 w-2 rounded-full`).
const LadoPuntoCuaderno = 2 * 0.25 * tema.Rem

// puntoCuaderno es ese punto, del color del cuaderno.
func puntoCuaderno(c color.NRGBA) fyne.CanvasObject { return punto(LadoPuntoCuaderno, c) }

// colorDeCuaderno es el color con el que el lateral pinta un cuaderno, para el punto
// de Tareas, Fijadas y la búsqueda: así se reconoce de dónde es cada cosa. `false` si
// no está entre los cuadernos o no tiene color.
func (p *Pantalla) colorDeCuaderno(id string) (color.NRGBA, bool) {
	for _, c := range p.cuadernos {
		if c.ID == id {
			if tono, ok := tokens.TonoDeUsuario(c.Color); ok {
				return tono.NRGBA(), true
			}
			break
		}
	}
	return color.NRGBA{}, false
}

// dondeEsta es el día del diario de la tarea («Hoy», o la fecha) o, si no es de un
// diario, su cuaderno.
func (p *Pantalla) dondeEsta(x api.Tarea) string {
	if d, err := time.ParseInLocation(time.DateOnly, x.DailyDate, time.Local); err == nil {
		if x.DailyDate == time.Now().Format(time.DateOnly) {
			return p.tr.T("daily.today", nil)
		}
		return conMayuscula(i18n.FormatWeekdayDayMonth(p.loc, d))
	}
	if x.Notebook != "" {
		return x.Notebook
	}
	return p.tr.T("notebook.untitled", nil)
}

// filaTarea es una tarea de la página (`.notes-row`): la casilla en la columna del glifo,
// el título (que abre su cuaderno), cuántas veces se trasladó, «Mañana» si está pendiente
// y el «…».
func (p *Pantalla) filaTarea(x api.Tarea, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	n := DeNota(x.Note)
	// Por valor, como en verTareas: las escrituras no heredan el contexto del repintado.
	cambiar, posponer := p.cambiarTarea, p.posponer
	titulo := cmp.Or(n.Titulo, t("note.untitled", nil))
	casilla := ui.NuevaCasilla(titulo, func(m bool) {
		{
			notaFuncion := cambiar
			notaArgumento0 := x
			notaArgumento1 := Parche{Marcada: &m}
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
		}
	})
	casilla.SinEtiqueta, casilla.Marcada, casilla.Lado = true, x.Checked, LadoCasilla
	tinta := "text"
	if n.Terminada() {
		tinta = "text-muted"
	}
	boton := NuevoBotonTitulo(titulo, tinta, t("tasks.openNotebook", nil), func() { p.abrirTarea(x) }).ConLetra(tema.TextoBase, ui.Normal)
	boton.Tachada = n.Terminada()
	piezas := []fyne.CanvasObject{celdaFila(casilla), container.New(tituloDeFila{}, boton)}
	if n.Traslados > 0 && !n.Terminada() && p.anchoVentana() >= ui.CorteSM {
		piezas = append(piezas, lineaTok(t("task.carried", i18n.Vars{"count": n.Traslados}), tema.TextoXS, ui.Normal, "text-subtle", v))
	}
	if p.atrasada(x) {
		// Atrasada, lo que toca es traerla a hoy; «Mañana» la dejaría otro día atrás.
		hoy := botonDiario(t("daily.today", nil), ui.TallaXS, !p.hayRed(), func() {
			{
				notaFuncion := posponer
				notaArgumento0 := x.Note
				notaArgumento1 := time.Now().Format(time.DateOnly)
				p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
			}
		})
		hoy.Rotulo = t("task.toToday", nil)
		piezas = append(piezas, hoy)
	} else if p.tareas.estado == api.TareaAbierta {
		piezas = append(piezas, botonDiario(t("task.tomorrow", nil), ui.TallaXS, !p.hayRed(), func() {
			{
				notaFuncion := posponer
				notaArgumento0 := x.Note
				notaArgumento1 := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
				p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
			}
		}))
	}
	var mas *ui.BotonIcono
	mas = enVozBaja(ui.NuevoBotonIcono(iconos.Puntos, t("common.more", nil), func() {
		el := []fyne.CanvasObject{ui.NuevoElementoMenu(t("tasks.openNotebook", nil), iconos.Ninguno, func() { p.abrirTarea(x) })}
		if p.tareas.estado == api.TareaAbierta {
			el = append(el, ui.NuevoElementoMenu(t("task.postpone", nil), iconos.Ninguno, func() { p.dialogoPosponer(x.Note) }))
		}
		cancelar := "task.cancel"
		if n.Cancelada {
			cancelar = "task.reopen"
		}
		el = append(el, ui.NuevoElementoMenu(t(cancelar, nil), iconos.Ninguno, func() {
			{
				notaFuncion := cambiar
				notaArgumento0 := x
				notaArgumento1 := Parche{Cancelada: new(!n.Cancelada)}
				p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
			}
		}))
		m := ui.NuevoMenu(el...)
		m.Rotulo = t("common.more", nil)
		p.abrirMenu(mas, m)
	}))
	mas.Lado, mas.TamIcono = ui.SueloTactil(ui.LadoIconoSM), GlifoAccion
	piezas = append(piezas, mas)
	// `flex items-start gap-2 px-2 py-1.5`: el título es el que crece.
	// ponytail: en la web «Mañana» y «…» solo se ven al pasar por encima; aquí van
	// siempre, que una fila suelta no sabe cuándo tiene el puntero. Si molesta, hacerla
	// un widget con MouseIn/MouseOut como la Tarjeta.
	return container.New(ui.Margen{Arr: tema.Espacio(1.5), Abj: tema.Espacio(1.5), Izq: tema.Espacio(2), Der: tema.Espacio(2)},
		container.New(&filaElastica{hueco: tema.Espacio(2), elastico: 1}, piezas...))
}

// abrirTarea abre el cuaderno de la tarea con ella elegida.
func (p *Pantalla) abrirTarea(x api.Tarea) {
	p.conCuaderno(x.NotebookID, func(c Cuaderno) {
		p.abrirCuaderno(c)
		p.lienzo.Seleccionada = x.ID
		p.Repintar()
	})
}

// cambiarTarea marca, cancela o reactiva desde la vista: la nota ENTERA, como en su
// cuaderno. Al cambiar de estado sale de la lista. Fuera del hilo.
func (p *Pantalla) cambiarTarea(x api.Tarea, pa Parche) {
	if p.svc == nil {
		return
	}
	in := pa.sobre(x.Note).Input()
	in.Cancelled = pa.Cancelada
	ctx, cancelar := p.ctx()
	defer cancelar()
	if x.ContentCipher != "" {
		nb, err := p.svc.GetNotebook(ctx, x.NotebookID)
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), Motivo(err))
			return
		}
		in.ExpectedCrypto = nb.Crypto
	}
	actualizada, err := p.svc.UpdateNote(ctx, x.ID, x.NotebookID, in)
	p.enHilo(func() {
		if err != nil {
			p.fallo("note.saveFailed", err)
			return
		}
		estado, orden := p.tareas.estado, p.ordenDeTareas()
		p.quitarTarea(x.ID)
		p.Repintar()
		clave := "tasks.reopened"
		switch {
		case pa.Marcada != nil && *pa.Marcada:
			clave = "tasks.completed"
		case pa.Cancelada != nil && *pa.Cancelada:
			clave = "tasks.cancelledOne"
		}
		p.avisarConAccion(p.tr.T(clave, nil), "history.undo", func() {
			p.iniciar(func() { p.deshacerTarea(x, actualizada, estado, orden) })
		})
		if actualizada.RepeatedInto != nil {
			p.iniciar(func() { p.cargarTareas(estado) })
			p.iniciar(p.cargarRecordatorios)
		}
	})
}

// ordenDeTareas son los ids de la lista, en su orden: lo que hace falta para devolver una a su
// sitio aunque mientras tanto se hayan ido otras.
func (p *Pantalla) ordenDeTareas() []string {
	ids := make([]string, len(p.tareas.lista))
	for i, x := range p.tareas.lista {
		ids[i] = x.ID
	}
	return ids
}

// deshacerTarea la deja como estaba antes de marcarla, cancelarla o reactivarla. `ahora` es como
// la dejó ese cambio. Fuera del hilo.
func (p *Pantalla) deshacerTarea(x api.Tarea, ahora api.Note, estado string, orden []string) {
	in := ahora.Input()
	in.Checked, in.Cancelled = new(x.Checked), new(x.CancelledAt != nil)
	ctx, cancelar := p.ctx()
	defer cancelar()
	if x.ContentCipher != "" {
		nb, err := p.svc.GetNotebook(ctx, x.NotebookID)
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), Motivo(err))
			return
		}
		in.ExpectedCrypto = nb.Crypto
	}
	n, err := p.svc.UpdateNote(ctx, x.ID, x.NotebookID, in)
	p.enHilo(func() {
		if err != nil {
			p.fallo("note.saveFailed", err)
			return
		}
		x.Note = n
		p.devolverTarea(x, estado, orden)
		if ahora.RepeatedInto != nil {
			// El servicio retira la siguiente de una que se repite.
			p.iniciar(func() { p.cargarTareas(estado) })
			p.iniciar(p.cargarRecordatorios)
		}
	})
}

// devolverTarea la pone otra vez en la lista, delante de la primera que tenía detrás. Si ya se
// mira otra pestaña no es de ella, y si se ha salido de la vista no hay nada que pintar.
func (p *Pantalla) devolverTarea(x api.Tarea, estado string, orden []string) {
	if p.tareas.estado != estado {
		return
	}
	lista := slices.DeleteFunc(slices.Clone(p.tareas.lista), func(y api.Tarea) bool { return y.ID == x.ID })
	i := len(lista)
	if k := slices.Index(orden, x.ID); k >= 0 {
		for _, id := range orden[k+1:] {
			if j := slices.IndexFunc(lista, func(y api.Tarea) bool { return y.ID == id }); j >= 0 {
				i = j
				break
			}
		}
	}
	p.tareas.lista = slices.Insert(lista, i, x)
	if p.tareas.fase == Vacia {
		p.tareas.fase = Exito
	}
	p.Repintar()
}

// moverTareaA deja la tarea en la lista con su nuevo sitio: el diario de `dia`.
func (p *Pantalla) moverTareaA(id, dia string, nb api.Notebook) {
	for i, x := range p.tareas.lista {
		if x.ID == id {
			x.DailyDate, x.NotebookID, x.Notebook = dia, nb.ID, nb.Title
			p.tareas.lista[i] = x
		}
	}
}

// deshacerPosponer la devuelve a donde estaba: a su día o a su cuaderno, y en él a su sitio y a
// su grupo. Lo que cuelga de ella vuelve con ella. Fuera del hilo.
func (p *Pantalla) deshacerPosponer(x api.Tarea, estado string, orden []string) {
	ctx, cancelar := p.ctx()
	defer cancelar()
	var err error
	if d, sinDia := time.ParseInLocation(time.DateOnly, x.DailyDate, time.Local); sinDia == nil {
		_, err = p.svc.PostponeTask(ctx, x.ID, x.DailyDate, i18n.FormatDateLong(p.loc, d))
	} else {
		err = p.svc.MoveNoteToNotebook(ctx, x.ID, x.NotebookID)
	}
	if err == nil {
		err = p.svc.MoveNote(ctx, x.ID, posicionDe(x.Note))
	}
	p.enHilo(func() {
		if err != nil {
			p.fallo("task.postponeFailed", err)
			return
		}
		p.devolverTarea(x, estado, orden)
		if p.vista == VistaCuaderno && p.activo.ID == x.NotebookID {
			c := p.activo
			p.iniciar(func() { p.cargarNotas(c) })
		}
		p.iniciar(p.cargarCuadernos)
	})
}

func (p *Pantalla) quitarTarea(id string) {
	ls := make([]api.Tarea, 0, len(p.tareas.lista))
	for _, x := range p.tareas.lista {
		if x.ID != id {
			ls = append(ls, x)
		}
	}
	p.tareas.lista = ls
	if len(ls) == 0 && p.tareas.fase == Exito {
		p.tareas.fase = Vacia
	}
}

// posponer lleva la tarea, con lo que cuelga de ella, al diario de `dia`. Fuera del hilo.
func (p *Pantalla) posponer(n api.Note, dia string) {
	d, err := time.ParseInLocation(time.DateOnly, dia, time.Local)
	if err != nil || p.svc == nil {
		return
	}
	titulo := i18n.FormatDateLong(p.loc, d)
	// «Hoy» de una tarea atrasada: sigue pendiente y a la vista, solo cambia de sitio.
	aHoy := dia == time.Now().Format(time.DateOnly)
	// De dónde sale, para poder devolverla: su día, o su cuaderno si no era de ninguno.
	var antes api.Tarea
	var estado string
	var orden []string
	p.enHiloEsperar(func() {
		estado, orden = p.tareas.estado, p.ordenDeTareas()
		antes = api.Tarea{Note: n}
		if i := slices.Index(orden, n.ID); i >= 0 {
			antes = p.tareas.lista[i]
		} else if p.activo.ID == n.NotebookID {
			antes.DailyDate, antes.Notebook = p.activo.Crudo.DailyDate, p.activo.Titulo
		}
	})
	deshacer := func() { p.iniciar(func() { p.deshacerPosponer(antes, estado, orden) }) }
	ctx, cancelar := p.ctx()
	defer cancelar()
	nb, err := p.svc.PostponeTask(ctx, n.ID, dia, titulo)
	p.enHilo(func() {
		if err != nil {
			p.fallo("task.postponeFailed", err)
			return
		}
		if aHoy {
			p.moverTareaA(n.ID, dia, nb)
			p.avisarConAccion(p.tr.T("task.movedToday", nil), "history.undo", deshacer)
		} else {
			p.quitarTarea(n.ID)
			p.avisarConAccion(p.tr.T("task.postponed", i18n.Vars{"date": titulo}), "history.undo", deshacer)
		}
		// Lo que colgaba de ella se fue con ella: el cuaderno abierto se vuelve a leer.
		if p.vista == VistaCuaderno && p.activo.ID == n.NotebookID {
			{
				notaFuncion := p.cargarNotas
				notaArgumento0 := p.activo
				p.iniciar(func() { notaFuncion(notaArgumento0) })
			}
		}
		p.iniciar(p.cargarCuadernos)
		p.Repintar()
	})
}

// dialogoNuevaTarea es `NuevaTareaModal`: qué hay que hacer y dónde se apunta, en el diario de
// un día (hoy, de entrada) o en un cuaderno donde se pueda escribir sin clave.
func (p *Pantalla) dialogoNuevaTarea() {
	v, t := p.variante(), p.tr.T
	var destinos []Cuaderno
	rotulos := []string{t("tasks.inDay", nil)}
	for _, c := range enArbol(p.cuadernos) {
		if !c.Cifrado && !c.Crudo.ReadOnly && c.Crudo.DailyDate == "" && !esProvisional(c.ID) {
			destinos = append(destinos, c)
			rotulos = append(rotulos, cmp.Or(c.Titulo, t("notebook.untitled", nil)))
		}
	}
	titulo := ui.NuevaEntrada("")
	titulo.Rotulo = t("note.newTodo", nil)
	donde := ui.NuevoSelector(rotulos, nil)
	donde.Ancho = 0
	campo := ui.CampoFecha(ui.CampoMD)
	campo.PonerTexto(ui.EscribirFecha(time.Now()))
	grupoDia := grupoCampo(t("task.postponeDate", nil), campo, v)
	var d *ui.Dialogo
	var aceptar *ui.Boton
	guardando := false
	leer := func() (texto string, dia time.Time, vale bool) {
		texto = strings.TrimSpace(titulo.Texto())
		if donde.Elegida > 0 {
			return texto, dia, texto != ""
		}
		dia, vacia, ok := ui.LeerFecha(campo.Texto(), time.Local)
		return texto, dia, texto != "" && ok && !vacia
	}
	ver := func() {
		_, _, vale := leer()
		aceptar.Inerte = !vale || guardando
		aceptar.Refresh()
	}
	crear := func() {
		texto, dia, vale := leer()
		if !vale || guardando {
			return
		}
		var c Cuaderno
		if donde.Elegida > 0 {
			c = destinos[donde.Elegida-1]
		}
		guardando = true
		ver()
		p.iniciar(func() {
			hecha := p.crearTarea(texto, c.Crudo, dia)
			p.enHilo(func() {
				guardando = false
				if hecha {
					d.Cerrar()
					return
				}
				ver() // lo escrito se queda, para volver a intentarlo
			})
		})
	}
	aceptar = ui.NuevoBoton(t("capture.add", nil), crear)
	cancelar := ui.NuevoBoton(t("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	titulo.AlCambiar(func(s string) {
		if r := []rune(s); len(r) > MaxTituloTarea {
			titulo.PonerTexto(string(r[:MaxTituloTarea]))
		}
		ver()
	})
	titulo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		crear()
		return true
	}
	campo.AlCambiar(func(string) { ver() })
	donde.AlElegir = func(i int) {
		if i == 0 {
			grupoDia.Show()
		} else {
			grupoDia.Hide()
		}
		ver()
		d.Refresh()
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		grupoCampo(t("note.newTodo", nil), titulo, v), grupoCampo(t("tasks.where", nil), donde, v), grupoDia)
	d = ui.NuevoDialogo(t("tasks.add", nil), cuerpo).Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, aceptar))
	d.Foco = titulo
	ver()
	p.mostrar(d)
}

// crearTarea la apunta en `nb` o, sin él, en el diario de ese día, y vuelve a pedir las
// pendientes. Dice si ha entrado. Fuera del hilo.
func (p *Pantalla) crearTarea(titulo string, nb api.Notebook, dia time.Time) bool {
	ctx, cancelar := p.ctx()
	defer cancelar()
	var err error
	var creada api.Note
	if nb.ID == "" {
		nb, err = p.svc.DailyNotebook(ctx, dia.Format(time.DateOnly), i18n.FormatDateLong(p.loc, dia), false)
	}
	if err == nil {
		creada, err = p.svc.CreateNote(ctx, nb.ID, api.NoteInput{Kind: "todo", Title: titulo}.ConClientID(nuevoClientID()))
	}
	p.enHilo(func() {
		if err != nil {
			p.fallo("note.saveFailed", err)
			return
		}
		p.avisarConAccion(p.tr.T("tasks.added", i18n.Vars{"name": cmp.Or(nb.Title, p.tr.T("notebook.untitled", nil))}), "common.open", func() {
			p.dia.vista = VistaDia // la tarea se ve en el día, no en su semana
			p.abrirTarea(api.Tarea{Note: api.Note{ID: creada.ID, NotebookID: nb.ID}})
		})
		if p.vista == VistaTareas {
			p.verTareas(api.TareaAbierta)
		}
		p.iniciar(p.cargarCuadernos)
	})
	return err == nil
}

// dialogoPosponer es `PosponerModal`: los días de siempre con un clic, o el que se teclee.
func (p *Pantalla) dialogoPosponer(n api.Note) {
	v, t := p.variante(), p.tr.T
	manana := time.Now().AddDate(0, 0, 1)
	campo := ui.CampoFecha(ui.CampoMD)
	campo.PonerTexto(ui.EscribirFecha(manana))
	var d *ui.Dialogo
	posponer := p.posponer
	elegir := func(dia time.Time) {
		d.Cerrar()
		{
			notaFuncion := posponer
			notaArgumento0 := n
			notaArgumento1 := dia.Format(time.DateOnly)
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
		}
	}
	aceptar := ui.NuevoBoton(t("task.postponeAction", nil), func() {
		if dia, vacia, ok := ui.LeerFecha(campo.Texto(), time.Local); ok && !vacia {
			elegir(dia)
		}
	})
	cancelar := ui.NuevoBoton(t("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, aceptar)
	rapidas := make([]fyne.CanvasObject, 0, len(diasRapidos))
	for _, r := range diasRapidos {
		rapidas = append(rapidas, ui.NuevoBoton(t(r.clave, nil), func() { elegir(diaRapido(r.cual, time.Now())) }).Con(ui.Secundario, ui.TallaMD))
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		filaDeBotones(rapidas...),
		grupoCampo(t("task.postponeDate", nil), campo, v))
	d = ui.NuevoDialogo(t("task.postpone", nil), cuerpo).Con(ui.DialogoSM, pie)
	p.mostrar(d)
}
