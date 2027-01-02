// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/compartir"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Paridad web: `PanelCompartidas` (Compartidas.tsx) y «Compartir con personas» de
// NotesApp.tsx.
//
// «Compartido conmigo» son las notas SUELTAS que otras personas me han compartido; los
// cuadernos compartidos salen en el árbol como cualquier otro. Abierta, la nota va en su
// tarjeta de siempre: con «puede ver», en solo lectura; con «puede editar», se cambia su
// título y su contenido y nada más —sin el «…», porque fijarla, moverla o borrarla es de
// su dueña, y el servicio tampoco lo deja—.

// estadoCompartidas es lo de la vista.
type estadoCompartidas struct {
	fase    Fase
	notas   []api.NotaCompartida
	nombres map[string]string
	// abierta es la nota que se enseña; vacío, la lista.
	abierta string
	lienzo  *Lienzo
	// cache conserva el *Documento de cada nota compartida abierta (con sus desplegables
	// alternados al leer) mientras no cambie su contenido.
	cache map[string]Nota
	// pendientes es lo cambiado de cada una que aún no ha llegado al servicio.
	pendientes map[string]*pendienteCompartida
}

// cargarCompartidas trae las notas y quién compartió cada una. Fuera del hilo.
func (p *Pantalla) cargarCompartidas() {
	if p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	ns, err := p.svc.Compartidas(ctx)
	nombres := map[string]string{}
	if err == nil && p.Directorio != nil {
		for _, n := range ns {
			if _, ya := nombres[n.Por]; ya {
				continue
			}
			if per, e := p.Directorio.PorID(ctx, n.Por); e == nil {
				nombres[n.Por] = per.Nombre
				if per.Nombre == "" {
					nombres[n.Por] = per.Email
				}
			}
		}
	}
	p.enHilo(func() {
		p.comp.fase = FaseDe(err, p.hayRed(), len(ns))
		if err == nil {
			p.comp.notas, p.comp.nombres = ns, nombres
		}
		p.Repintar()
	})
}

// abrirCompartida abre una nota de la lista (o vuelve a ella con "").
func (p *Pantalla) abrirCompartida(id string) {
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	p.comp.abierta = id
	p.comp.lienzo.Renombrando, p.comp.lienzo.CampoTitulo = "", nil
	p.Repintar()
}

func (p *Pantalla) compartida(id string) (api.NotaCompartida, bool) {
	for _, n := range p.comp.notas {
		if n.ID == id {
			return n, true
		}
	}
	return api.NotaCompartida{}, false
}

// recargarCompartidas vuelve a pedir la lista desde cero: al entrar en la vista y en el
// «Reintentar» de su fallo.
func (p *Pantalla) recargarCompartidas() {
	p.comp.abierta, p.comp.fase = "", Cargando
	p.Repintar()
	p.iniciar(p.cargarCompartidas)
}

// vistaCompartidas es la página: la lista, o la nota abierta.
func (p *Pantalla) vistaCompartidas(v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	if p.comp.fase == Cargando {
		// La página ya tiene su título mientras llegan: filas de carga con las dos líneas
		// de cada fila (título y quién la compartió), no una rueda en medio de la nada.
		return paginaDe(t("sharedWithMe.title", nil), nil, filasDeCarga(FilasEsqueletoCompartidas, 2), v)
	}
	vacio := vacioPagina{glifo: iconos.Trazo(iconos.Usuarios, ui.LadoGlifoVacio, "text-subtle", v), frase: "sharedWithMe.empty"}
	if o, ok := estadoDeFase(p.tr, p.comp.fase, "sharedWithMe.title", vacio, p.recargarCompartidas, v); ok {
		return o
	}
	if n, ok := p.compartida(p.comp.abierta); ok {
		return p.notaCompartida(n, v)
	}
	filas := make([]fyne.CanvasObject, 0, len(p.comp.notas))
	for _, n := range p.comp.notas {
		filas = append(filas, p.filaCompartida(n, v))
	}
	return paginaDe(t("sharedWithMe.title", nil), nil, filasDePagina(filas...), v)
}

// porQuien es «Compartido por …», con «alguien de tu organización» si no se sabe.
func (p *Pantalla) porQuien(n api.NotaCompartida) string {
	nombre := p.comp.nombres[n.Por]
	if nombre == "" {
		nombre = p.tr.T("sharePeople.someone", nil)
	}
	return p.tr.T("sharedWithMe.by", i18n.Vars{"name": nombre})
}

func (p *Pantalla) nivel(n api.NotaCompartida) string {
	if n.Permiso == api.NivelEditar {
		return p.tr.T("sharePeople.write", nil)
	}
	return p.tr.T("sharePeople.read", nil)
}

// filaCompartida es una nota de la lista (`.notes-row`): su glifo, su título —o su texto,
// si no lo tiene— y debajo quién la compartió y con qué nivel.
func (p *Pantalla) filaCompartida(n api.NotaCompartida, v tema.Variante) fyne.CanvasObject {
	titulo := n.Title
	if titulo == "" {
		titulo = resumenNota("", n.Content, maxResumen)
	}
	if titulo == "" {
		titulo = p.tr.T("note.untitled", nil)
	}
	texto := container.New(ui.Columna{},
		lineaTok(titulo, tema.TextoBase, ui.Normal, "text", v),
		lineaTok(p.porQuien(n)+" · "+p.nivel(n), tema.TextoXS, ui.Normal, "text-subtle", v))
	dentro := container.New(&filaElastica{hueco: tema.Espacio(2), elastico: 1, arriba: true}, glifoDeHit(n.Kind, v), texto)
	o := NuevaOpcion(titulo, dentro, func() { p.abrirCompartida(n.ID) })
	o.PX, o.PY = tema.Espacio(2), tema.Espacio(1.5)
	filaDePagina(o)
	return o
}

// notaCompartida es la nota abierta: la vuelta, quién, «Solo lectura» si toca, y su
// tarjeta.
func (p *Pantalla) notaCompartida(n api.NotaCompartida, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	volver := ui.EsAtras(ui.NuevoBoton(t("sharedWithMe.title", nil), func() { p.abrirCompartida("") }))
	volver.Variante, volver.Talla, volver.Icono = ui.Fantasma, ui.TallaSM, iconos.ChevronIzquierda
	derecha := []fyne.CanvasObject{volver, lineaTok(p.porQuien(n), tema.TextoSM, ui.Normal, "text-muted", v)}
	if n.Permiso != api.NivelEditar {
		derecha = append(derecha, ui.NuevaInsignia(t("sharedWithMe.readOnly", nil), ui.InsigniaNeutra))
	}
	// `ml-auto` en quién: el primero crece y empuja a los demás a la derecha.
	cabecera := container.New(&filaElastica{hueco: HuecoBarra}, derecha...)
	l := p.comp.lienzo
	l.Cuaderno = Cuaderno{ID: n.NotebookID, Vista: Lista}
	nota := p.notaCompartidaCacheada(p.vistaCompartida(n.Note))
	l.Notas, l.Fase, l.Seleccionada = []Nota{nota}, Exito, n.ID
	l.Llenar, l.SinMenu, l.Tamano = true, true, factorTexto(p.recuerdos.texto)
	l.SoloLectura = n.Permiso != api.NivelEditar || !p.hayRed()
	return container.NewVScroll(conMargen(container.New(&acotado{ancho: AnchoLectura},
		container.New(ui.Columna{Hueco: 3 * 0.25 * tema.Rem}, cabecera, l.Objeto(v)))))
}

// notaCompartidaCacheada devuelve la Nota interpretada conservando su `*Documento`
// (y con él el estado abierto/cerrado de sus desplegables) mientras el contenido no cambie.
func (p *Pantalla) notaCompartidaCacheada(n api.Note) Nota {
	if p.comp.cache == nil {
		p.comp.cache = map[string]Nota{}
	}
	if prev, ok := p.comp.cache[n.ID]; ok && prev.Contenido == n.Content && prev.Titulo == n.Title {
		actual := p.deNota(n)
		actual.Doc = prev.Doc
		p.comp.cache[n.ID] = actual
		return actual
	}
	actual := p.deNota(n)
	p.comp.cache[n.ID] = actual
	return actual
}

func (p *Pantalla) recolocarCompartida() {
	if p.comp.lienzo != nil {
		for _, cv := range p.comp.lienzo.virtuales {
			if cv != nil && cv.c != nil {
				cv.c.Refresh()
			}
		}
	}
	if d := p.pagina.scroll; d != nil && d.Content != nil {
		if c, ok := d.Content.(*fyne.Container); ok && c.Layout != nil {
			c.Layout.Layout(c.Objects, c.Size())
		}
		d.Content.Refresh()
		d.Refresh()
	}
}

// engancharCompartidas cuelga del lienzo de la nota compartida lo que hace con ella.
func (p *Pantalla) engancharCompartidas() {
	l := NuevoLienzo(p.tr)
	l.AlEnlace = p.seguirEnlace
	l.AlImagen, l.AlCopiarCodigo = p.ampliarImagen, p.copiarCodigo
	l.AlEditar = p.abrirEditorCompartida
	l.AlRenombrar = p.renombrarCompartida
	l.AlMarcar = func(n Nota, m bool) {
		p.lanzar(p.prepararCompartida(n.ID, Parche{Marcada: &m}))
	}
	l.AlPlegarLista = func(n Nota, i int) {
		if n.Doc == nil {
			return
		}
		d := n.Doc.copia()
		if !d.AlternarPlegado(i) {
			return
		}
		html := d.ParaGuardar()
		p.lanzar(p.prepararCompartida(n.ID, Parche{Contenido: &html}))
	}
	l.AlMarcarTarea = func(n Nota, bloque int, marcada bool) {
		if n.Doc == nil {
			return
		}
		d := n.Doc.copia()
		d.MarcarTarea(bloque, marcada)
		html := d.ParaGuardar()
		p.lanzar(p.prepararCompartida(n.ID, Parche{Contenido: &html}))
	}
	l.Previa = p.previaDe
	l.AlCambiarAlto = p.recolocarCompartida
	p.comp = estadoCompartidas{lienzo: l, fase: Cargando}
}

// abrirEditorCompartida es `abrirEditor` para una nota que me han compartido con edición.
func (p *Pantalla) abrirEditorCompartida(n Nota) {
	if s := p.edicion; s != nil && s.nota == n.ID {
		p.enfocar(s.editor.Zona())
		return
	}
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	if nc, ok := p.compartida(n.ID); !ok || nc.Permiso != api.NivelEditar || !n.Editable(!p.hayRed(), false) {
		return
	}
	ed := NuevoEditorNota(p.tr, n.Doc, p.tr.T("note.placeholder", nil))
	ed.AutoformatoEnLinea = true
	ed.conPie()
	s := &sesionEdicion{
		nota: n.ID, editor: ed, compartida: true,
		fusion: n.ID + ":" + strconv.FormatInt(time.Now().UnixNano(), 36),
	}
	s.html = ed.HTML()
	s.guardado = s.html
	ed.AlCambiar = func(html string) { p.alEscribir(s, html) }
	ed.AlTerminar = p.cerrarEditor
	ed.AlCrecer = p.recolocarCompartida
	ed.AlEnlazar = func(d fyne.CanvasObject) { p.herramientaEnlace(ed, d) }
	ed.AlCopiar = p.copiarNota
	ed.portal = p.portal
	ed.ponerCursorEn(p.comp.lienzo.pulsado)
	p.edicion = s
	p.comp.lienzo.Editando, p.comp.lienzo.Editor = n.ID, ed
	p.Repintar()
	p.enfocar(ed.Zona())
}

// renombrarCompartida es `renombrar` para una nota compartida conmigo con edición.
func (p *Pantalla) renombrarCompartida(n Nota) {
	l := p.comp.lienzo
	c := NuevoCampoEnLinea(n.Titulo, p.tr.T("note.titlePlaceholder", nil), PYCampoTarjeta, "surface", TopeTitulo)
	cerrar := func() {
		l.Renombrando, l.CampoTitulo = "", nil
		p.Repintar()
	}
	c.AlConfirmar = func(s string) {
		nuevo := strings.TrimSpace(s)
		cerrar()
		if nuevo != n.Titulo {
			p.lanzar(p.prepararCompartida(n.ID, Parche{Titulo: &nuevo}))
		}
	}
	c.AlCancelar = cerrar
	l.Renombrando, l.CampoTitulo = n.ID, c
	p.Repintar()
	p.enfocar(c.Editor())
}

// pendienteCompartida es lo cambiado en una nota compartida conmigo que no ha llegado: los
// cambios juntos y la nota del servicio sobre la que se hicieron.
type pendienteCompartida struct {
	pa   Parche
	base api.Note
	// cambio numera los apuntes: si ha habido otro mientras salía uno, sigue pendiente.
	cambio int
	// fallido: el último intento no llegó, y nadie lo está mandando.
	fallido bool
}

// guardarCompartida guarda un cambio de una nota compartida conmigo: el PUT de siempre,
// que el servicio recorta a título y contenido. Fuera del hilo.
func (p *Pantalla) guardarCompartida(id string, pa Parche) error {
	guardar := func() error { return nil }
	p.enHiloEsperar(func() { guardar = p.prepararCompartida(id, pa) })
	return guardar()
}

// prepararCompartida pinta el cambio, le da turno detrás de los de la misma nota y devuelve lo
// que lo manda, que corre fuera del hilo. En el hilo de la interfaz.
func (p *Pantalla) prepararCompartida(id string, pa Parche) func() error {
	nc, ok := p.compartida(id)
	if !ok || p.svc == nil {
		return func() error { return nil }
	}
	if p.comp.pendientes == nil {
		p.comp.pendientes = map[string]*pendienteCompartida{}
	}
	q := p.comp.pendientes[id]
	if q == nil {
		q = &pendienteCompartida{base: nc.Note}
		p.comp.pendientes[id] = q
	}
	q.pa, q.fallido = q.pa.mas(pa), false
	q.cambio++
	p.apuntes++
	t, hecho := p.versiones.pedirTurno(id), p.saleAlgo()
	p.Repintar()
	return func() error {
		defer hecho()
		defer t.soltar()
		ctx, cancelar := p.ctx()
		defer cancelar()
		if err := t.esperar(ctx); err != nil {
			return err
		}
		return p.mandarCompartida(ctx, id)
	}
}

// mandarCompartida guarda lo que la nota tenga pendiente. Con el turno cogido, fuera del hilo.
func (p *Pantalla) mandarCompartida(ctx context.Context, id string) error {
	var q pendienteCompartida
	p.enHiloEsperar(func() {
		if x := p.comp.pendientes[id]; x != nil {
			q = *x
		}
	})
	if q.base.ID == "" {
		return nil // lo ha llevado el de delante
	}
	hecha, otra, err := p.subirCompartida(ctx, &q)
	//nolint:contextcheck // Rendering installs future actions that use the retained presenter lifetime.
	p.enHilo(func() {
		x := p.comp.pendientes[id]
		if x == nil {
			return
		}
		switch {
		case otra != nil:
			x.fallido = true
			mia := x.pa.sobre(x.base)
			if !p.abrirConflicto(&conflictoAbierto{id: id, cuaderno: otra.NotebookID, vista: x.base, in: mia.Input(), mia: mia, otra: *otra, compartida: true}) {
				p.fallo("note.saveFailed", errEnConflicto)
			}
		case err != nil:
			if x.cambio == q.cambio {
				x.pa, x.fallido = x.pa.soloTexto(), true
				if !x.pa.escribe() {
					delete(p.comp.pendientes, id)
				}
			}
			p.avisarFalloCompartida(id, err)
		default:
			p.quitarAvisoDeFallo(id)
			p.ponerCompartida(hecha)
			if x.cambio == q.cambio {
				delete(p.comp.pendientes, id)
			} else {
				x.base = hecha
			}
		}
		p.Repintar()
	})
	if otra != nil {
		return errEnConflicto
	}
	// Una tarea que repite: la siguiente también se comparte conmigo (editarCon).
	if err == nil && hecha.RepeatedInto != nil {
		p.cargarCompartidas() //nolint:contextcheck // la lista se pide con su propio plazo, no con lo que quede del guardado
		p.cargarRecordatoriosConContexto(ctx)
	}
	return err
}

// subirCompartida manda lo pendiente. Si la nota ha cambiado y no en lo que se guarda, sigue
// sobre la versión nueva, que deja en `q`; si no, la devuelve en `otra`.
func (p *Pantalla) subirCompartida(ctx context.Context, q *pendienteCompartida) (hecha api.Note, otra *api.Note, err error) {
	for intento := 0; ; intento++ {
		hecha, err = p.svc.UpdateNote(ctx, q.base.ID, q.base.NotebookID, sinPosicion(q.pa.sobre(q.base).Input()))
		if !esConflicto(err) || intento == 2 {
			return hecha, nil, err
		}
		ahora, ok := p.leerCompartida(ctx, q.base.ID)
		if !ok {
			return hecha, nil, err
		}
		// El servicio solo deja cambiar el título y el texto: lo demás no puede chocar.
		if ahora.Title != q.base.Title || ahora.Content != q.base.Content {
			return hecha, &ahora, nil
		}
		q.base = ahora
	}
}

func (p *Pantalla) avisarFalloCompartida(id string, err error) {
	p.quitarAvisoDeFallo(id)
	a := ui.NuevoAviso(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), p.motivo(err))
	if x := p.comp.pendientes[id]; x != nil && x.fallido {
		a.RotuloAccion = p.tr.T("common.retry", nil)
		a.AlPulsarAccion = func() { p.reintentarCompartida(id) }
	}
	p.apuntarAvisoDeFallo(id, a)
}

func (p *Pantalla) reintentarCompartida(id string) {
	if x := p.comp.pendientes[id]; x != nil && x.fallido {
		p.lanzar(p.prepararCompartida(id, Parche{}))
	}
}

func (p *Pantalla) reintentarCompartidas() {
	if !p.hayRed() {
		return
	}
	for _, id := range slices.Sorted(maps.Keys(p.comp.pendientes)) {
		if !p.aplazados[id] {
			p.reintentarCompartida(id)
		}
	}
}

// ponerCompartida cambia la nota por la que ha devuelto el servicio.
func (p *Pantalla) ponerCompartida(n api.Note) {
	for i := range p.comp.notas {
		if p.comp.notas[i].ID == n.ID {
			p.comp.notas[i].Note = n
		}
	}
}

// resolverCompartida deja la nota como se ha elegido en su conflicto.
func (p *Pantalla) resolverCompartida(n api.Note) {
	delete(p.comp.pendientes, n.ID)
	p.quitarAvisoDeFallo(n.ID)
	p.ponerCompartida(n)
	p.Repintar()
}

// vistaCompartida es la nota como se ve: con lo que aún no ha llegado encima.
func (p *Pantalla) vistaCompartida(n api.Note) api.Note {
	if x := p.comp.pendientes[n.ID]; x != nil {
		return x.pa.sobre(n)
	}
	return n
}

// leerCompartida es la versión del servicio de una nota compartida conmigo.
func (p *Pantalla) leerCompartida(ctx context.Context, id string) (api.Note, bool) {
	lista, err := p.svc.Compartidas(ctx)
	if err != nil {
		return api.Note{}, false
	}
	for _, x := range lista {
		if x.ID == id {
			return x.Note, true
		}
	}
	return api.Note{}, false
}

// ---- Compartir lo mío ----

// esMio: lo escribió o es el dueño quien pregunta.
func (p *Pantalla) esMio(dueno string) bool {
	return p.Yo != nil && dueno != "" && dueno == p.Yo()
}

// puedeCompartirNota: la escribí, su cuaderno no está cifrado y hay con qué. Es la misma
// regla que la web (`compartirNota` de NotesApp.tsx).
func (p *Pantalla) puedeCompartirNota(n Nota) bool {
	return p.Directorio != nil && p.svc != nil && p.hayRed() && !p.activo.Cifrado && p.esMio(n.Crudo.OwnerSub)
}

// compartirConPersonas abre el diálogo común sobre lo que se comparte.
func (p *Pantalla) compartirConPersonas(nombre string, personas api.Personas) {
	if p.win == nil {
		return
	}
	compartir.Abrir(p.win.Canvas(), compartir.Opciones{
		T: p.tr, V: p.variante(), Nombre: nombre,
		Niveles:  []string{api.NivelVer, api.NivelEditar},
		Personas: personas, Directorio: p.Directorio,
		Avisar: func(exito bool, texto string) {
			tono := ui.AvisoExito
			if !exito {
				tono = ui.AvisoPeligro
			}
			p.avisos.Notificar(ui.NuevoAviso(tono, texto, ""))
		},
	})
}

func (p *Pantalla) compartirNota(n Nota) {
	nombre := n.Titulo
	if nombre == "" {
		nombre = p.tr.T("note.untitled", nil)
	}
	p.compartirConPersonas(nombre, p.svc.PersonasDeNota(n.ID))
}

func (p *Pantalla) compartirCuaderno() {
	p.compartirConPersonas(p.activo.Titulo, p.svc.PersonasDeCuaderno(p.activo.ID))
}
