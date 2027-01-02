// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"net/http"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La ficha de un registro: todos sus campos en un formulario, uno debajo de otro.
//
// Rellenar una tabla celda a celda obliga a ir de lado por la rejilla, y en un teléfono
// eso es una columna a la vista y un doble toque por valor. La ficha pide cada campo con
// su control (fecha, casillas, opciones) y lo guarda todo de una vez. Se abre con el
// botón de cada fila y, al añadir un registro, sola: añadir es rellenar.

// fichaRegistro es lo que se lleva escrito en la ficha de un registro.
type fichaRegistro struct {
	p *Pantalla
	b *Base
	r api.BasesRecord
	// n es el número de la fila (desde 1), que da nombre al diálogo.
	n int
	// titulo es su nombre cuando el registro no es una fila de la rejilla.
	titulo      string
	nuevo       bool
	puedeEditar bool
	// campos son los de su tabla, que puede no ser la abierta (deOtra): la ficha de un
	// registro enlazado (enlazada) vuelve al cerrarse a la que la abrió (volver, o nil).
	campos           []api.BasesField
	enlazada, deOtra bool
	volver           *fichaRegistro
	fallo            string

	d            *ui.Dialogo
	botonGuardar *ui.Boton
	// Los controles, por id de campo. Son los MISMOS entre un rehacer y el siguiente:
	// avisar de un valor que no encaja no puede borrar lo ya escrito.
	entradas   map[string]*ui.Entrada
	casillas   map[string]*ui.Eleccion
	selectores map[string]*ui.Selector
	// opcionesDe son las de cada selector, en su orden ("" es la primera, vaciar).
	opcionesDe map[string][]string
	varios     map[string]*listaDeVarios
	invalidos  map[string]bool
	// subiendo y avisoAdjuntos son de los campos de adjuntos: si hay una subida en
	// curso, y lo último que ha pasado (un fallo, dónde ha quedado una descarga).
	subiendo      bool
	avisoAdjuntos string
	// comentarios es cuántos tiene el registro (-1 mientras no se sabe): el rótulo de
	// «Comentarios (n)».
	comentarios int
}

// abrirRegistro abre la ficha de un registro de la tabla abierta. `nuevo` es que se acaba
// de añadir.
func (p *Pantalla) abrirRegistro(r api.BasesRecord, nuevo bool) {
	b := p.abierta
	if b == nil || len(b.Campos) == 0 {
		return
	}
	f := &fichaRegistro{p: p, b: b, r: r, campos: b.Campos, nuevo: nuevo, puedeEditar: puedeEscribir(b.rol())}
	i := f.posicion()
	f.n = b.vent.primera*pagina + 1 + max(i, 0)
	if i < 0 && !nuevo { // no está entre los cargados: su número sería el de otro
		f.titulo = etiquetaDeRegistro(b.Campos, r)
	}
	p.montarFicha(f)
}

// montarFicha pone una ficha en la ventana, con sus controles de nuevo.
func (p *Pantalla) montarFicha(f *fichaRegistro) {
	f.entradas, f.casillas = map[string]*ui.Entrada{}, map[string]*ui.Eleccion{}
	f.selectores, f.opcionesDe = map[string]*ui.Selector{}, map[string][]string{}
	f.varios, f.invalidos, f.comentarios = map[string]*listaDeVarios{}, map[string]bool{}, -1
	f.armarControles()
	titulo := f.titulo
	if titulo == "" {
		titulo = p.t("grid.row", i18n.Vars{"n": f.n})
	}
	f.d = ui.NuevoDialogo(titulo, container.New(ui.Columna{})).Con(ui.DialogoMD, f.pie())
	f.d.RotuloCerrar = p.t("ui.close")
	f.d.AlCerrar = f.cerrar
	p.ficha = f
	for _, c := range f.campos { // el foco, en el primer campo que se escribe
		if e, ok := f.entradas[c.ID]; ok {
			f.d.Foco = e
			break
		}
	}
	f.rehacer()
	f.d.Mostrar(p.ventana.Canvas())
	if !f.nuevo {
		f.contarComentarios()
	}
}

// abrirEnlazado abre la ficha de un registro enlazado, desde su celda o desde la ficha de
// otro (`desde`), guardando antes lo cambiado en ella. Al cerrarse se vuelve a la que la
// abrió.
func (p *Pantalla) abrirEnlazado(campo api.BasesField, id string, desde *fichaRegistro) {
	if desde == nil || !desde.puedeEditar {
		p.traerEnlazado(campo, id, desde)
		return
	}
	datos, enlaces, vale := desde.cambios()
	switch {
	case !vale:
		desde.rehacer()
	case len(datos) == 0 && len(enlaces) == 0:
		p.traerEnlazado(campo, id, desde)
	default:
		p.cambiarY(desde.r, datos, enlaces, func(r api.BasesRecord, err error) {
			if err != nil {
				desde.fallar(p.mensajeDeError(err))
				return
			}
			desde.r = r
			p.traerEnlazado(campo, id, desde)
		})
	}
}

// traerEnlazado pide el registro y lo que sus propios enlaces necesitan para leerse: su
// tabla puede no ser la abierta, ni verse entera.
func (p *Pantalla) traerEnlazado(campo api.BasesField, id string, desde *fichaRegistro) {
	b := p.abierta
	tabla := api.BasesTable{ID: b.Activa, Fields: b.Campos}
	if i := slices.IndexFunc(b.Tablas, func(t api.BasesTable) bool { return t.ID == campo.LinkTableID }); i >= 0 && campo.LinkTableID != b.Activa {
		tabla = b.Tablas[i]
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		r, err := p.svc.GetRecord(ctx, id)
		var opciones map[string][]opcion
		if err == nil && tabla.ID != b.Activa {
			// Sin las opciones se abre igual: los enlaces salen con el principio de su id.
			opciones, _ = p.opcionesDeEnlaces(ctx, tabla.Fields)
		}
		enHilo(func() {
			if p.abierta != b || p.ficha != desde {
				return
			}
			if err != nil {
				mal := p.mensajeDeError(err)
				if estadoDe(err) == http.StatusNotFound {
					mal = p.t("record.linkGone")
				}
				if desde != nil {
					desde.fallar(mal)
					return
				}
				b.Fallo = mal
				p.Repintar()
				return
			}
			b.ponerOpciones(opciones)
			if desde != nil {
				desde.d.Cerrar()
			}
			f := &fichaRegistro{
				p: p, b: b, r: r, campos: tabla.Fields, volver: desde, enlazada: true,
				titulo: etiquetaDeRegistro(tabla.Fields, r), puedeEditar: puedeEscribir(b.rolEn(tabla)),
			}
			if f.deOtra = tabla.ID != b.Activa; f.deOtra {
				f.titulo = tabla.Name + " · " + f.titulo
			}
			p.montarFicha(f)
		})
	})
}

// fallar dice en la ficha lo que no ha salido, sin tocar lo escrito.
func (f *fichaRegistro) fallar(mensaje string) {
	f.fallo = mensaje
	f.rehacer()
}

// contarComentarios pide el hilo para saber cuántos hay, y lo pone en el botón.
func (f *fichaRegistro) contarComentarios() {
	p := f.p
	if p.svc == nil {
		return
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		lista, err := p.svc.ListComments(ctx, f.r.ID)
		enHilo(func() {
			if err == nil && p.ficha == f {
				f.comentarios = contarComentarios(lista)
				f.rehacer()
			}
		})
	})
}

// verComentarios abre el hilo encima de la ficha; al cambiar, la ficha cuenta de nuevo.
func (f *fichaRegistro) verComentarios() {
	f.p.abrirComentarios(f.r, etiquetaDeRegistro(f.campos, f.r), func(n int) {
		if f.p.ficha == f && n != f.comentarios {
			f.comentarios = n
			f.rehacer()
		}
	})
}

// rotuloComentarios es «Comentarios (n)», o «Comentarios» mientras no se sabe.
func (f *fichaRegistro) rotuloComentarios() string {
	r := f.p.t("record.comments")
	if f.comentarios >= 0 {
		r += " (" + strconv.Itoa(f.comentarios) + ")"
	}
	return r
}

// cerrar cierra la ficha: lo que se suelte después ya no va a este registro. La de uno
// enlazado devuelve a la que lo abrió.
func (f *fichaRegistro) cerrar() {
	f.d.Cerrar()
	if f.p.ficha != f {
		return
	}
	f.p.ficha = nil
	if f.volver != nil {
		f.volver.fallo = ""
		f.p.montarFicha(f.volver)
	}
}

// editable dice si el campo se escribe con «Guardar»: lo calculado no, y los adjuntos
// tampoco (se suben y se borran en el momento, grupoAdjuntos).
func (f *fichaRegistro) editable(c api.BasesField) bool {
	return f.puedeEditar && c.Kind != api.BasesKindFormula && c.Kind != api.BasesKindAttachment
}

// armarControles crea el control de cada campo que se puede cambiar, con su valor.
func (f *fichaRegistro) armarControles() {
	for _, c := range f.campos {
		if !f.editable(c) {
			continue
		}
		switch c.Kind {
		case api.BasesKindCheckbox:
			f.casillas[c.ID] = ui.NuevaCasilla(c.Name, nil)
			f.casillas[c.ID].Marcada = f.r.Data[c.ID] == true
		case api.BasesKindSelect:
			opciones := append([]string{""}, c.Choices...)
			actual, _ := f.r.Data[c.ID].(string)
			// Un valor que ya no es una opción se sigue ofreciendo: abrir y guardar la
			// ficha no puede borrarlo sin que nadie lo haya tocado.
			if actual != "" && !slices.Contains(opciones, actual) {
				opciones = append(opciones, actual)
			}
			rotulos := slices.Clone(opciones)
			rotulos[0] = "—"
			s := ui.NuevoSelector(rotulos, nil)
			s.Rotulo, s.Elegida = c.Name, max(slices.Index(opciones, actual), 0)
			f.selectores[c.ID], f.opcionesDe[c.ID] = s, opciones
		case api.BasesKindRating:
			// El `<select>` de estrellas de la web: «—» y de una a cinco.
			opciones, rotulos := []string{""}, []string{"—"}
			for n := 1; n <= maxValoracion; n++ {
				opciones, rotulos = append(opciones, strconv.Itoa(n)), append(rotulos, estrellas(n))
			}
			s := ui.NuevoSelector(rotulos, nil)
			s.Rotulo = c.Name
			s.Elegida = max(slices.Index(opciones, textoDeValor(f.r.Data[c.ID])), 0)
			f.selectores[c.ID], f.opcionesDe[c.ID] = s, opciones
		case api.BasesKindMultiselect, api.BasesKindLink:
			l := f.p.nuevaListaDeVarios(c, f.r)
			l.alCambiar = f.rehacer
			f.varios[c.ID] = l
		default:
			e := ui.NuevaEntrada("")
			if c.Kind == api.BasesKindDate {
				e = ui.CampoFecha(ui.CampoMD)
			}
			e.Rotulo = c.Name
			e.PonerTexto(textoParaEditar(c, f.r.Data[c.ID]))
			e.AlCambiar(func(string) {
				if f.invalidos[c.ID] {
					delete(f.invalidos, c.ID)
					e.Invalida = false
					e.Refresh()
				}
			})
			e.AlTeclear = func(k *fyne.KeyEvent) bool {
				if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
					return false
				}
				f.guardar(false)
				return true
			}
			f.entradas[c.ID] = e
		}
	}
}

// rehacer vuelve a armar el cuerpo con los controles de siempre y el aviso de ahora.
func (f *fichaRegistro) rehacer() {
	p := f.p
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := p.anchoDialogo(560)
	hijos := make([]fyne.CanvasObject, 0, len(f.campos))
	// Las flechas al registro de al lado, arriba a la derecha: revisar una tabla registro
	// a registro era cerrar, bajar una fila y volver a abrir (`onIr` de la ficha web).
	if !f.nuevo && !f.enlazada {
		i := f.posicion()
		ant := ui.NuevoBotonIcono(iconos.ChevronArriba, p.t("record.previous"), func() { f.ir(-1) })
		sig := ui.NuevoBotonIcono(iconos.ChevronAbajo, p.t("record.next"), func() { f.ir(1) })
		ant.Inerte, sig.Inerte = i <= 0, i < 0 || i >= len(f.b.vent.registros())-1
		hijos = append(hijos, container.New(ui.Margen{Arr: -tema.Espacio(2)},
			container.New(ui.FilaAuto{Hueco: tema.Espacio(1), AlFinal: true}, ant, sig)))
	}
	for _, c := range f.campos {
		hijos = append(hijos, f.grupo(c, v, ancho))
	}
	if f.fallo != "" {
		hijos = append(hijos, alerta(f.fallo, v))
	}
	// Los comentarios, para quien lee el registro: también el lector los ve.
	var acciones []fyne.CanvasObject
	if !f.nuevo {
		acciones = append(acciones, ui.NuevoBoton(f.rotuloComentarios(), f.verComentarios).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Comentario, 14))
	}
	if enlace := p.enlaceDeFicha(f.b.ID, f.r); enlace != "" && !f.nuevo {
		var copiar *ui.Boton
		copiar = ui.NuevoBoton(p.t("record.copyLink"), func() {
			copiar.Texto, copiar.Icono = p.t("err.generic"), iconos.Enlace
			if ui.Copiar(fyne.CurrentApp().Clipboard(), enlace) {
				copiar.Texto, copiar.Icono = p.t("formlink.copied"), iconos.Tic
			}
			copiar.Refresh()
		}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Enlace, 14)
		acciones = append(acciones, copiar)
	}
	// Duplicar: los mismos valores y enlaces en un registro nuevo; los adjuntos no, y el
	// rótulo de ayuda lo dice.
	if f.puedeEditar && !f.nuevo && !f.enlazada {
		dup := ui.NuevoBoton(p.t("record.duplicate"), func() {
			r := f.r
			f.cerrar()
			p.duplicarRegistro(r)
		}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Copias, 14)
		acciones = append(acciones, ui.NuevaPista(p.t("record.duplicateHelp"), dup))
	}
	// Borrar va al final del cuerpo y no en el pie: ahí, junto a «Guardar», un toque
	// de más se lleva el registro.
	if f.puedeEditar && !f.nuevo {
		rotulo := p.t("grid.deleteRecord", i18n.Vars{"n": f.n})
		if f.titulo != "" {
			rotulo = p.t("common.delete")
		}
		borrar := ui.NuevoBoton(rotulo, func() {
			f.cerrar()
			p.borrarRegistro(f.r)
		}).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Papelera, 14)
		acciones = append(acciones, borrar)
	}
	if len(acciones) > 0 {
		// `border-border border-t pt-4 flex flex-wrap gap-2` de FichaRegistro.tsx.
		filete := ui.NuevoLiso("border")
		filete.Minimo = fyne.NewSize(0, tema.Borde)
		hijos = append(hijos, container.New(ui.Columna{Hueco: tema.Espacio(4)},
			filete, container.New(ui.Flujo{Hueco: tema.Espacio(2), Ancho: ancho}, acciones...)))
	}
	f.d.CambiarCuerpo(container.New(ui.Columna{Hueco: tema.Espacio(4)}, hijos...))
}

// grupo es el rótulo de un campo y su control (o su valor, si no se cambia).
func (f *fichaRegistro) grupo(c api.BasesField, v tema.Variante, ancho float32) fyne.CanvasObject {
	p := f.p
	rotulo := c.Name
	errorDe := ""
	if f.invalidos[c.ID] {
		errorDe = p.t("grid.invalidValue")
	}
	if e, ok := f.entradas[c.ID]; ok {
		return ui.GrupoCampo(rotulo, false, e, "", errorDe)
	}
	if s, ok := f.selectores[c.ID]; ok {
		return ui.GrupoCampo(rotulo, false, s, "", "")
	}
	if x, ok := f.casillas[c.ID]; ok {
		return x // la casilla ya lleva el nombre del campo
	}
	if c.Kind == api.BasesKindAttachment {
		return f.grupoAdjuntos(c, v, ancho)
	}
	enlazados := f.botonesDeEnlaces(c, ancho)
	if l, ok := f.varios[c.ID]; ok {
		control := l.objeto(ancho)
		if enlazados != nil {
			control = container.New(ui.Columna{Hueco: tema.Espacio(2)}, enlazados, control)
		}
		return ui.GrupoCampo(rotulo, false, control, "", "")
	}
	if enlazados != nil {
		return ui.GrupoCampo(rotulo, false, enlazados, "", "")
	}
	// Lo que no se cambia aquí se lee: el valor, o una raya si no lo hay.
	if piezas := piezasDeOpciones(p.t, f.r, c); len(piezas) > 0 {
		chips := make([]fyne.CanvasObject, len(piezas))
		for i, x := range piezas {
			chips[i] = ui.NuevaInsignia(x.texto, x.tono)
		}
		return ui.GrupoCampo(rotulo, false, container.New(ui.Flujo{Hueco: huecoChips, Ancho: ancho}, chips...), "", "")
	}
	texto := textoDeCelda(f.r, c, f.b.etiquetas, p.tr.Locale())
	if c.Kind == api.BasesKindCheckbox {
		texto = p.t("view.unchecked")
		if f.r.Data[c.ID] == true {
			texto = p.t("view.checked")
		}
	}
	if texto == "" {
		texto = "—"
	}
	ayuda := ""
	if c.Kind == api.BasesKindFormula && f.puedeEditar {
		ayuda = p.t("grid.formulaReadOnly")
	}
	return ui.GrupoCampo(rotulo, false, ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v).A(ancho), ayuda, "")
}

// botonesDeEnlaces son los registros enlazados que tiene el campo, cada uno un botón que
// abre su ficha; nil si no hay ninguno o no es un enlace.
func (f *fichaRegistro) botonesDeEnlaces(c api.BasesField, ancho float32) fyne.CanvasObject {
	ids := f.r.Links[c.ID]
	if c.Kind != api.BasesKindLink || len(ids) == 0 {
		return nil
	}
	botones := make([]fyne.CanvasObject, len(ids))
	for i, nombre := range nombresDeEnlace(f.r, c, f.b.etiquetas) {
		x := botonSM(nombre, ui.Secundario, func() { f.p.abrirEnlazado(c, ids[i], f) })
		x.IconoDetras, x.TamIcono = iconos.ChevronDerecha, 14
		x.Rotulo = f.p.t("record.openLinked", i18n.Vars{"name": nombre})
		botones[i] = x
	}
	return container.New(ui.Flujo{Hueco: tema.Espacio(1.5), Ancho: ancho}, botones...)
}

// pie son los botones de la ficha. Quien solo lee, la cierra; quien escribe, guarda. En
// un registro recién creado, «Añadir registro» guarda y abre otro: se rellena una tabla
// sin volver a la rejilla entre uno y otro.
func (f *fichaRegistro) pie() fyne.CanvasObject {
	p := f.p
	if !f.puedeEditar {
		cerrar := ui.NuevoBoton(p.t("ui.close"), func() { f.cerrar() })
		return container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cerrar)
	}
	guardar := ui.NuevoBoton(p.t("common.save"), func() { f.guardar(false) })
	f.botonGuardar = guardar
	if f.nuevo {
		otro := ui.NuevoBoton(p.t("grid.addRecord"), func() { f.guardar(true) }).Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Mas, 14)
		return container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, otro, guardar)
	}
	cancelar := ui.NuevoBoton(p.t("common.cancel"), func() { f.cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	return container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, guardar)
}

// cambios son los valores que difieren de los del registro. `vale` falso: alguno no
// encaja en su campo, y queda marcado.
func (f *fichaRegistro) cambios() (datos map[string]any, enlaces map[string][]string, vale bool) {
	datos, enlaces, vale = map[string]any{}, map[string][]string{}, true
	for _, c := range f.campos {
		if c.Kind == api.BasesKindLink {
			if ids, hay := f.marcados(c); hay && !mismoValor(ids, valorDeCelda(f.r, c.ID, true), true) {
				enlaces[c.ID] = ids
			}
			continue
		}
		valor, hay, bien := f.valorDe(c)
		if !bien {
			vale = false
			continue
		}
		// Se compara como se lee: un 21 que se escribe «21» no es un cambio.
		if hay && textoDeValor(f.r.Data[c.ID]) != textoDeValor(valor) {
			datos[c.ID] = valor
		}
	}
	return datos, enlaces, vale
}

// valorDe es lo que dice el control de un campo (nil es vacío). `hay` falso: el campo no
// se cambia desde la ficha. `vale` falso: lo escrito no encaja, y el campo se marca.
func (f *fichaRegistro) valorDe(c api.BasesField) (valor any, hay, vale bool) {
	if e, ok := f.entradas[c.ID]; ok {
		valor, vale = valorEscrito(c, e.Texto())
		if !vale {
			f.invalidos[c.ID] = true
			e.Invalida = true
			e.Refresh()
		}
		return valor, true, vale
	}
	if s, ok := f.selectores[c.ID]; ok {
		if o := f.opcionesDe[c.ID][s.Elegida]; o != "" {
			valor = o
		}
		if c.Kind == api.BasesKindRating {
			valor, _ = valorDeTexto(c, f.opcionesDe[c.ID][s.Elegida]) // de las opciones: siempre vale
		}
		return valor, true, true
	}
	if x, ok := f.casillas[c.ID]; ok {
		if x.Marcada {
			valor = true
		}
		return valor, true, true
	}
	if ids, ok := f.marcados(c); ok {
		if len(ids) > 0 {
			valor = ids
		}
		return valor, true, true
	}
	return nil, false, true
}

// marcados son las opciones marcadas de una selección múltiple o de un enlace, en el
// orden de las opciones y no en el de los toques.
func (f *fichaRegistro) marcados(c api.BasesField) ([]string, bool) {
	l, ok := f.varios[c.ID]
	if !ok {
		return nil, false
	}
	return l.ids(), true
}

// posicion es dónde está el registro de la ficha entre los cargados (-1 si no está).
func (f *fichaRegistro) posicion() int {
	return slices.IndexFunc(f.b.vent.registros(), func(x api.BasesRecord) bool { return x.ID == f.r.ID })
}

// ir pasa la ficha al registro de al lado (-1 el de arriba, 1 el de abajo) guardando
// antes lo cambiado, como «Guardar». Un valor que no encaja no deja pasar: se corrige.
func (f *fichaRegistro) ir(paso int) {
	regs := f.b.vent.registros()
	i := f.posicion() + paso
	if f.posicion() < 0 || i < 0 || i >= len(regs) {
		return
	}
	if f.puedeEditar {
		datos, enlaces, vale := f.cambios()
		if !vale {
			f.rehacer()
			return
		}
		f.cerrar()
		if len(datos) > 0 || len(enlaces) > 0 {
			f.p.cambiar(f.r, datos, enlaces)
		}
	} else {
		f.cerrar()
	}
	f.p.abrirRegistro(regs[i], false)
}

// guardar envía lo cambiado y cierra. Con `otro`, añade además un registro y abre su
// ficha.
func (f *fichaRegistro) guardar(otro bool) {
	datos, enlaces, vale := f.cambios()
	if !vale {
		f.rehacer()
		return
	}
	hay := len(datos) > 0 || len(enlaces) > 0
	if f.enlazada && hay {
		f.guardarEnlazada(datos, enlaces)
		return
	}
	f.cerrar()
	if hay {
		f.p.cambiar(f.r, datos, enlaces)
	}
	if otro {
		f.p.nuevoRegistro()
	}
}

// guardarEnlazada guarda la ficha de un registro enlazado, y se cierra al acabar: su fallo,
// dicho en la página, no se vería con la otra ficha delante.
func (f *fichaRegistro) guardarEnlazada(datos map[string]any, enlaces map[string][]string) {
	p := f.p
	if f.botonGuardar.Cargando {
		return
	}
	f.botonGuardar.Cargando = true
	f.botonGuardar.Refresh()
	p.cambiarY(f.r, datos, enlaces, func(r api.BasesRecord, err error) {
		f.botonGuardar.Cargando = false
		f.botonGuardar.Refresh()
		// Su nombre se lee en la ficha a la que se vuelve y en las filas, que además pueden
		// calcular con sus valores.
		f.b.renombrarOpcion(r.TableID, opcion{r.ID, etiquetaDeRegistro(f.campos, r)})
		if f.deOtra {
			p.cargarRegistros("inicio")
		} else {
			p.ponerRejilla()
		}
		if err != nil {
			f.fallar(p.mensajeDeError(err))
			return
		}
		f.cerrar()
	})
}
