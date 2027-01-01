// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"errors"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// ELEGIR VARIAS NOTAS del cuaderno para moverlas, etiquetarlas, fijarlas o eliminarlas de una
// vez (SeleccionDeNotas.tsx). Es la misma lista en las cuatro formas del cuaderno: con
// casillas, sin arrastres ni editor que se abran al querer marcar. Mayús + clic marca el tramo;
// Escape o el aspa de la barra salen.

// loteNotas es la elección en curso. Marcar no repinta la pantalla —se perdería el foco de la
// fila que se acaba de marcar con el teclado—: cambia las filas y la barra que ya están.
type loteNotas struct {
	marcadas map[string]bool
	ancla    int
	// ocupado apaga las acciones mientras una está en marcha.
	ocupado  bool
	notas    []Nota
	filas    []*Opcion
	casillas []*ui.Eleccion
	todas    *ui.Eleccion
	barra    *fyne.Container
	pila     *fyne.Container
}

// elegidas son las marcadas que se ven: lo que cuenta la barra es a lo que afecta.
func (l *loteNotas) elegidas() []Nota {
	return slices.DeleteFunc(slices.Clone(l.notas), func(n Nota) bool { return !l.marcadas[n.ID] })
}

func (p *Pantalla) empezarLote() {
	p.empezarLoteCon("")
}

// empezarLoteCon entra en el modo selección de notas; con `id` no vacío deja esa nota
// ya marcada y de ancla (mantener pulsada una nota en el móvil o clic derecho).
func (p *Pantalla) empezarLoteCon(id string) {
	if p.vista != VistaCuaderno || p.bloqueado || p.activo.ID == "" {
		return
	}
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	marcadas, ancla := map[string]bool{}, -1
	if id != "" {
		marcadas[id] = true
		ancla = slices.IndexFunc(p.lienzo.Notas, func(n Nota) bool { return n.ID == id })
	}
	p.lote, p.propia = &loteNotas{marcadas: marcadas, ancla: ancla}, sitioPropio{}
	p.Repintar()
}

func (p *Pantalla) acabarLote() {
	p.lote, p.propia = nil, sitioPropio{}
	p.Repintar()
}

// sitioPropio es lo desplazado que está lo que ocupa el sitio del lienzo, que se conserva de un
// repintado a otro.
type sitioPropio struct {
	scroll *container.Scroll
	lado   *ui.DesplazaLado
}

// enVistaPropia dice si en el sitio del lienzo están la elección o el tablero.
func (p *Pantalla) enVistaPropia() bool { return p.eligiendo() || p.enTablero() }

func (p *Pantalla) eligiendo() bool {
	return p.lote != nil && p.vista == VistaCuaderno && !p.bloqueado && p.activo.ID != ""
}

// vistaPropia es la que toque, o nil si toca el lienzo. Mientras las notas no han llegado, o si
// no llegan, lo dice el lienzo, que ya sabe hacerlo.
func (p *Pantalla) vistaPropia(v tema.Variante) fyne.CanvasObject {
	if p.lienzo.Fase != Exito && p.lienzo.Fase != Vacia {
		return nil
	}
	if p.eligiendo() {
		return p.vistaLote(v)
	}
	if tag, ok := p.tablero(); ok {
		return p.vistaTablero(tag, v)
	}
	return nil
}

// desplazarPropia mete `o` en el desplazador de la vista propia, en el sitio en que estaba.
func (p *Pantalla) desplazarPropia(o fyne.CanvasObject) fyne.CanvasObject {
	if p.propia.scroll == nil {
		p.propia.scroll = container.NewVScroll(o)
	}
	s := p.propia.scroll
	ponerEnDesplazador(s, o)
	refresco := p.refrescoNotas()
	refresco.Arriba = func() bool { return s.Offset.Y <= 0.5 }
	return ui.RefrescarAlTirar(s, &refresco)
}

// vistaLote es la barra de acciones y, debajo, la página con sus filas.
func (p *Pantalla) vistaLote(v tema.Variante) fyne.CanvasObject {
	t, l := p.tr.T, p.lote
	l.notas = slices.Clone(p.lienzo.Notas)
	l.filas, l.casillas = make([]*Opcion, len(l.notas)), make([]*ui.Eleccion, len(l.notas))
	l.todas = ui.NuevaCasilla(t("select.all", nil), func(bool) {
		si := len(l.elegidas()) < len(l.notas)
		clear(l.marcadas)
		if si {
			ui.MarcarRango(l.marcadas, l.notas, idDeNota, 0, len(l.notas)-1)
		}
		p.pintarLote()
	})
	filas := make([]fyne.CanvasObject, len(l.notas))
	for i, n := range l.notas {
		l.filas[i], l.casillas[i] = p.filaLote(i, n, v)
		filas[i] = l.filas[i]
	}
	l.barra, l.pila = container.New(ui.Columna{}), nil
	p.pintarLote()
	cuerpo := vacioDePagina(p.tr, vacioPagina{glifo: Dibujo(NotaD, ui.LadoGlifoVacio, "text-subtle", v), frase: "select.empty"})
	if len(filas) > 0 {
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(2)}, container.New(ui.Fila{}, l.todas), filasDePagina(filas...))
	}
	listo := ui.NuevoBoton(t("common.done", nil), p.acabarLote).Con(ui.Fantasma, ui.TallaSM)
	pagina := cuerpoDePagina(cmp.Or(p.activo.Titulo, t("notebook.untitled", nil)), listo, cuerpo, v)
	l.pila = container.New(pilaElastica{elastico: 1}, l.barra, p.desplazarPropia(pagina))
	return l.pila
}

func idDeNota(n Nota) string { return n.ID }

// filaLote es una nota: entera se pulsa para marcarla, y la casilla enseña si lo está.
func (p *Pantalla) filaLote(i int, n Nota, v tema.Variante) (*Opcion, *ui.Eleccion) {
	t, l := p.tr.T, p.lote
	titulo := cmp.Or(resumenNota(n.Titulo, n.Contenido, 140), t("note.untitled", nil))
	marcar := func() {
		l.ancla = ui.MarcarConTramo(l.marcadas, l.notas, idDeNota, i, l.ancla, ui.Mayus())
		p.pintarLote()
	}
	casilla := ui.NuevaCasilla(titulo, func(bool) { marcar() })
	casilla.SinEtiqueta, casilla.Lado = true, LadoCasilla
	casilla.EnElRecorrido(false) // la parada del tabulador es la fila
	texto := ui.NuevoParrafo(titulo, tema.TextoBase, ui.Normal, "text", v).Recortado(1)
	if n.Terminada() {
		texto = ui.NuevoParrafo(titulo, tema.TextoBase, ui.Normal, "text-muted", v).Recortado(1).Tachada()
	}
	piezas := []fyne.CanvasObject{celdaFila(casilla), texto}
	for _, s := range n.Estados {
		piezas = append(piezas, punto(tema.Espacio(2), tonoO(s.Color, tema.Color("text-subtle", v))))
	}
	if n.Protegida() {
		piezas = append(piezas, Icono(iconos.Candado, GlifoFijada, "text-subtle", v))
	}
	if n.Fijada {
		piezas = append(piezas, Glifo(FijarD, GlifoFijada, "primary-text", v))
	}
	o := filaDePagina(NuevaOpcion(titulo, container.New(&filaElastica{hueco: tema.Espacio(2.5), elastico: 1}, piezas...), marcar))
	o.PX, o.PY, o.Radio, o.Fila, o.FondoActivo = tema.Espacio(2), tema.Espacio(2), tema.RadioMD, true, tema.Color("selected", v)
	return o, casilla
}

// pintarLote pone al día las filas y la barra con lo marcado.
func (p *Pantalla) pintarLote() {
	l := p.lote
	if l == nil || l.barra == nil {
		return
	}
	n := len(l.elegidas())
	for i, x := range l.notas {
		si := l.marcadas[x.ID]
		if l.filas[i].Activa != si || l.casillas[i].Marcada != si {
			l.filas[i].Activa, l.casillas[i].Marcada = si, si
			l.filas[i].Refresh()
		}
	}
	l.todas.Marcada, l.todas.Parcial = n > 0 && n == len(l.notas), n > 0 && n < len(l.notas)
	l.todas.Refresh()
	l.barra.Objects = nil
	if n > 0 {
		l.barra.Objects = []fyne.CanvasObject{p.barraLote(n)}
		// Con dos elegidas o más, por qué «Juntar» sigue apagado no se ve en ellas.
		if n > 1 && !sePuedenJuntar(l.elegidas()) {
			v := p.variante()
			l.barra.Objects = append(l.barra.Objects, container.New(
				ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1)},
				ui.NuevoParrafo(p.tr.T("select.mergeHint", nil), tema.TextoXS, ui.Normal, "text-muted", v)))
		}
	}
	l.barra.Refresh()
	if l.pila != nil {
		l.pila.Refresh() // la barra ocupa sitio: lo de debajo se mueve
	}
}

func (p *Pantalla) barraLote(n int) *ui.BarraDeLote {
	t, l := p.tr.T, p.lote
	elegidas := l.elegidas()
	boton := func(clave string, f func()) *ui.Boton {
		b := ui.NuevoBoton(t(clave, nil), f).Con(ui.Fantasma, ui.TallaSM)
		b.Inerte = l.ocupado || !p.puedeEscribir()
		return b
	}
	var acciones []*ui.Boton
	if !p.activo.Cifrado && len(p.cuadernos) > 1 {
		acciones = append(acciones, boton("note.moveTo", func() {
			p.elegirDestino(func(c Cuaderno) error { return p.moverElegidas(l, elegidas, c) })
		}))
	}
	fijar := slices.ContainsFunc(elegidas, func(n Nota) bool { return !n.Fijada })
	claveFijar := "note.unpin"
	if fijar {
		claveFijar = "note.pin"
	}
	juntar := boton("select.merge", func() { p.iniciar(func() { p.juntarElegidas(l, elegidas) }) })
	if !sePuedenJuntar(elegidas) {
		juntar.Inerte, juntar.Rotulo = true, juntar.Texto+". "+t("select.mergeHint", nil)
	}
	if p.anchoVentana() < ui.Estrecho {
		juntar.Icono, juntar.SoloIcono, juntar.TamIcono = iconos.DosPaginas, true, 16
		juntar.Rotulo = cmp.Or(juntar.Rotulo, juntar.Texto)
	}
	acciones = append(acciones,
		juntar,
		boton("tags.apply", func() { p.etiquetarElegidas(l) }),
		boton(claveFijar, func() { p.iniciar(func() { p.fijarElegidas(l, elegidas, fijar) }) }),
		boton("common.delete", func() { p.iniciar(func() { p.borrarElegidas(l, elegidas) }) }),
	)
	return ui.NuevaBarraDeLote(t("select.count", i18n.Vars{"count": n}), t("ui.bulk.region", nil), t("ui.bulk.clear", nil), acciones, p.acabarLote).ConNumero(n)
}

// enLote hace algo con cada nota, vuelve a leer el cuaderno y dice cuántas no han podido.
// Devuelve las que sí. Fuera del hilo.
func (p *Pantalla) enLote(l *loteNotas, lista []Nota, hacer func(id string) error) []Nota {
	ocupar := func(si bool) { p.enHilo(func() { l.ocupado = si; p.pintarLote() }) }
	ocupar(true)
	defer ocupar(false)
	hechas, fallidas := ui.EnTandas(lista, func(n Nota) error { return hacer(n.ID) }, ui.EnParalelo)
	p.releer()
	if len(fallidas) > 0 {
		p.avisar(ui.AvisoPeligro, p.tr.T("select.failed", i18n.Vars{"count": len(fallidas)}), "")
	}
	return hechas
}

func (p *Pantalla) releer() {
	ctx, cancelar := p.ctx()
	defer cancelar()
	p.releerNotas(ctx)
}

// repetir es deshacer o rehacer un lote: lo mismo con cada nota. Que falle una lo dice el aviso
// del historial.
func (p *Pantalla) repetir(lista []Nota, hacer func(Nota) error) error {
	_, fallidas := ui.EnTandas(lista, hacer, ui.EnParalelo)
	p.releer()
	if len(fallidas) > 0 {
		return errors.New(p.tr.T("select.failed", i18n.Vars{"count": len(fallidas)}))
	}
	return nil
}

// registrarLote apunta el lote como UN paso de deshacer. Con `aviso`, lo dice ofreciendo
// deshacerlo y sale de la elección, que ya no está en el cuaderno.
func (p *Pantalla) registrarLote(l *loteNotas, etiqueta, aviso string, deshacer, rehacer func() error) {
	p.enHilo(func() {
		paso := p.hist.Registrar(Accion{Etiqueta: p.tr.T(etiqueta, nil), Deshacer: deshacer, Rehacer: rehacer}, "")
		if aviso != "" {
			if l != nil && p.lote == l {
				p.lote, p.propia = nil, sitioPropio{}
			}
			p.avisarConDeshacer(aviso, paso)
		}
		p.Repintar()
	})
}

func (p *Pantalla) moverNota(id, destino string) error {
	ctx, cancelar := p.ctx()
	defer cancelar()
	return p.svc.MoveNoteToNotebook(ctx, id, destino)
}

// moverElegidas las lleva a otro cuaderno. Lo agrupado bajo una nota va con ella: moverlo aparte
// lo sacaría de su grupo.
func (p *Pantalla) moverElegidas(l *loteNotas, elegidas []Nota, destino Cuaderno) error {
	var origen Cuaderno
	var notas []Nota
	p.enHiloEsperar(func() { origen, notas = p.activo, p.notas })
	raices := raicesDe(elegidas, notas)
	hechas := p.enLote(l, raices, func(id string) error { return p.moverNota(id, destino.ID) })
	if len(hechas) == 0 {
		return nil
	}
	cuantas := 0
	for _, n := range hechas {
		cuantas += len(familia(notas, n.ID))
	}
	contar := func(k int) { p.enHilo(func() { p.contar(origen.ID, -k); p.contar(destino.ID, k) }) }
	contar(cuantas)
	p.registrarLote(l, "history.move", p.tr.T("select.moved", i18n.Vars{"count": len(hechas), "name": destino.Titulo}),
		func() error {
			err := p.repetir(hechas, func(n Nota) error {
				if err := p.moverNota(n.ID, origen.ID); err != nil {
					return err
				}
				ctx, cancelar := p.ctx()
				defer cancelar()
				return p.svc.MoveNote(ctx, n.ID, posicionDe(n.Crudo)) // a su sitio y a su grupo
			})
			contar(-cuantas)
			return err
		},
		func() error {
			err := p.repetir(hechas, func(n Nota) error { return p.moverNota(n.ID, destino.ID) })
			contar(cuantas)
			return err
		})
	return nil
}

// raicesDe son las de `elegidas` que no cuelgan, a ningún nivel, de otra elegida.
func raicesDe(elegidas, notas []Nota) []Nota {
	grupo, dentro := map[string]string{}, map[string]bool{}
	for _, n := range notas {
		grupo[n.ID] = n.Grupo
	}
	for _, n := range elegidas {
		dentro[n.ID] = true
	}
	return slices.DeleteFunc(slices.Clone(elegidas), func(n Nota) bool {
		vistos := map[string]bool{}
		for g := n.Grupo; g != "" && !vistos[g]; g = grupo[g] {
			if dentro[g] {
				return true
			}
			vistos[g] = true
		}
		return false
	})
}

// borrarElegidas las manda a la papelera. Las protegidas se quedan, y se dice.
func (p *Pantalla) borrarElegidas(l *loteNotas, elegidas []Nota) {
	libres := slices.DeleteFunc(slices.Clone(elegidas), Nota.Protegida)
	if k := len(elegidas) - len(libres); k > 0 {
		p.avisar(ui.AvisoAdvertencia, p.tr.T("select.protectedKept", i18n.Vars{"count": k}), "")
	}
	borrar := func(id string) error {
		ctx, cancelar := p.ctx()
		defer cancelar()
		return p.svc.DeleteNote(ctx, id)
	}
	hechas := p.enLote(l, libres, borrar)
	if len(hechas) == 0 {
		return
	}
	p.registrarLote(l, "history.delete", p.tr.T("select.trashed", i18n.Vars{"count": len(hechas)}),
		func() error {
			return p.repetir(hechas, func(n Nota) error {
				ctx, cancelar := p.ctx()
				defer cancelar()
				return p.svc.RestoreNote(ctx, n.ID)
			})
		},
		func() error { return p.repetir(hechas, func(n Nota) error { return borrar(n.ID) }) })
}

// fijarElegidas las fija, o las suelta si ya lo estaban todas.
func (p *Pantalla) fijarElegidas(l *loteNotas, elegidas []Nota, fijar bool) {
	lista := slices.DeleteFunc(slices.Clone(elegidas), func(n Nota) bool { return n.Fijada == fijar })
	poner := func(si bool) func(string) error {
		return func(id string) error { return p.editar(id, Parche{Fijada: &si}, false) }
	}
	hechas := p.enLote(l, lista, poner(fijar))
	if len(hechas) == 0 {
		return
	}
	p.registrarLote(l, "history.edit", "",
		func() error { return p.repetir(hechas, func(n Nota) error { return poner(!fijar)(n.ID) }) },
		func() error { return p.repetir(hechas, func(n Nota) error { return poner(fijar)(n.ID) }) })
}

// etiquetarElegidas abre las etiquetas para todas a la vez. Las píldoras marcadas son las que
// llevan TODAS: pulsar una puesta se la quita a todas.
func (p *Pantalla) etiquetarElegidas(l *loteNotas) {
	p.dialogoPoner(func() Nota { return Nota{Estados: estadosComunes(l.elegidas())} },
		func(tag, estado string) {
			poner := func(id, estado string) error {
				ctx, cancelar := p.ctx()
				defer cancelar()
				return p.svc.SetNoteState(ctx, id, tag, estado)
			}
			// `hechas` son como estaban antes: con el estado al que hay que volver.
			hechas := p.enLote(l, l.elegidas(), func(id string) error { return poner(id, estado) })
			if len(hechas) == 0 {
				return
			}
			p.enHilo(func() {
				// Sin salir de la elección: el diálogo sigue abierto para poner otra.
				paso := p.hist.Registrar(Accion{
					Etiqueta: p.tr.T("history.tag", nil),
					Deshacer: func() error {
						return p.repetir(hechas, func(n Nota) error { return poner(n.ID, estadoPuesto(n, tag)) })
					},
					Rehacer: func() error { return p.repetir(hechas, func(n Nota) error { return poner(n.ID, estado) }) },
				}, "")
				p.avisarConDeshacer(p.tr.T("select.tagged", i18n.Vars{"count": len(hechas)}), paso)
			})
		})
}

// estadosComunes son los que llevan todas esas notas.
func estadosComunes(notas []Nota) []api.NoteState {
	if len(notas) == 0 {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(notas[0].Estados), func(s api.NoteState) bool {
		return slices.ContainsFunc(notas, func(n Nota) bool {
			return !slices.ContainsFunc(n.Estados, func(x api.NoteState) bool { return x.StateID == s.StateID })
		})
	})
}
