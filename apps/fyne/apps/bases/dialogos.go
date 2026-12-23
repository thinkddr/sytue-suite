// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los diálogos de una base abierta (Dialogos.tsx y DialogoVista.tsx): elegir varios
// valores, crear un campo y crear una vista. Todos son el Dialogo de la suite con
// «Cancelar» y su acción en el pie.

// anchoDialogo es lo que queda dentro de un diálogo de ese ancho máximo (560 el `md`,
// 400 el `sm`): `ui.AnchoCuerpoTalla`, la cuenta del propio diálogo. Era una copia que
// restaba el margen de la ventana también en la hoja del teléfono, que va a todo el ancho
// y sin filetes (310 en 390 en vez de 342), y no restaba los filetes en el escritorio.
func (p *Pantalla) anchoDialogo(maximo float32) float32 {
	talla := ui.DialogoMD
	if maximo <= 400 {
		talla = ui.DialogoSM
	}
	return ui.AnchoCuerpoTalla(talla, p.tam)
}

// campoConAyuda es un campo con su ayuda debajo, partida a ese ancho: la de `ui.GrupoCampo`
// es de una sola línea y en un teléfono se sale del diálogo.
func campoConAyuda(rotulo string, obligatorio bool, control fyne.CanvasObject, ayuda string, ancho float32) *fyne.Container {
	g := ui.GrupoCampo(rotulo, obligatorio, control, "", "")
	if ayuda != "" {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		g.Add(ui.NuevoParrafo(ayuda, tema.TextoXS, ui.Normal, "text-muted", v).A(ancho))
	}
	return g
}

// dialogo arma un diálogo `md` con «Cancelar» y la acción, y lo devuelve con el botón de
// la acción para poder apagarlo mientras falte algo.
func (p *Pantalla) dialogo(titulo string, cuerpo fyne.CanvasObject, rotulo string, accion func()) (*ui.Dialogo, *ui.Boton) {
	var d *ui.Dialogo
	cancelar := ui.NuevoBoton(p.t("common.cancel"), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	hacer := ui.NuevoBoton(rotulo, accion)
	d = ui.NuevoDialogo(titulo, cuerpo).Con(ui.DialogoMD, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, hacer))
	d.RotuloCerrar = p.t("ui.close")
	return d, hacer
}

// enDialogo lanza la escritura de un diálogo: si sale bien lo cierra y sigue; si no, le
// deja el mensaje al diálogo, que sigue abierto.
func (p *Pantalla) enDialogo(d *ui.Dialogo, f func() error, fallo func(string), despues func()) {
	d.Ocupado(true)
	p.fondo(func() {
		err := f()
		enHilo(func() {
			d.Ocupado(false)
			if err != nil {
				fallo(p.mensajeDeError(err))
				return
			}
			d.Cerrar()
			despues()
		})
	})
}

// dialogoVarios es elegir varios: las opciones de una selección múltiple o los registros
// de un enlace.
func (p *Pantalla) dialogoVarios(r api.BasesRecord, campo api.BasesField) {
	l := p.nuevaListaDeVarios(campo, r)
	var d *ui.Dialogo
	d, _ = p.dialogo(campo.Name, l.objeto(p.anchoDialogo(560)), p.t("common.save"), func() {
		d.Cerrar()
		ids := l.ids()
		if campo.Kind == api.BasesKindLink {
			p.cambiar(r, nil, map[string][]string{campo.ID: ids})
			return
		}
		var valor any
		if len(ids) > 0 {
			valor = ids
		}
		p.cambiar(r, map[string]any{campo.ID: valor}, nil)
	})
	l.alCambiar = func() { d.CambiarCuerpo(l.objeto(p.anchoDialogo(560))) }
	if l.conBusqueda() {
		d.Foco = l.buscar
	}
	d.Mostrar(p.ventana.Canvas())
}

// tiposDeCampo son los del selector de «Añadir campo», en el orden de la web.
var tiposDeCampo = []string{
	api.BasesKindText, api.BasesKindNumber, api.BasesKindDate, api.BasesKindCheckbox, api.BasesKindSelect,
	api.BasesKindMultiselect, api.BasesKindLink, api.BasesKindFormula, api.BasesKindAttachment,
	api.BasesKindURL, api.BasesKindEmail, api.BasesKindPhone, api.BasesKindCurrency, api.BasesKindRating,
}

// formCampo es lo que se lleva escrito en «Añadir campo», o en «Editar fórmula…» de
// un campo que ya existe (editar): entonces solo se pide la expresión.
type formCampo struct {
	p      *Pantalla
	b      *Base
	editar *api.BasesField
	otras  []api.BasesTable
	tipos  []string
	d      *ui.Dialogo
	crear  *ui.Boton
	nombre *ui.Entrada
	// opciones son las de una elección (una por línea) y formula, la expresión con nombres.
	opciones, formula                *ui.AreaTexto
	tipo, destino, resultado, moneda *ui.Selector
	fallo                            string
}

// dialogoCampo es crear un campo nuevo (solo el propietario).
func (p *Pantalla) dialogoCampo() {
	b := p.abierta
	f := &formCampo{p: p, b: b}
	for _, t := range b.Tablas {
		if t.ID != b.Activa {
			f.otras = append(f.otras, t)
		}
	}
	// Un enlace necesita otra tabla a la que apuntar: sin ella, el tipo no se ofrece.
	f.tipos = slices.DeleteFunc(slices.Clone(tiposDeCampo), func(k string) bool { return k == api.BasesKindLink && len(f.otras) == 0 })
	rotulos := make([]string, len(f.tipos))
	for i, k := range f.tipos {
		rotulos[i] = p.t("field.kind." + k)
	}
	destinos := make([]string, len(f.otras))
	for i, t := range f.otras {
		destinos[i] = t.Name
	}
	f.nombre = ui.NuevaEntrada("")
	f.nombre.Rotulo = p.t("field.name")
	f.opciones = ui.NuevaAreaTexto("")
	f.opciones.Rotulo = p.t("field.choices")
	f.formula = ui.NuevaAreaTexto("")
	f.formula.Rotulo, f.formula.Filas = p.t("field.kind.formula"), 3
	f.tipo = ui.NuevoSelector(rotulos, func(int) { f.rehacer() })
	f.tipo.Rotulo = p.t("field.type")
	f.destino = ui.NuevoSelector(destinos, nil)
	f.destino.Rotulo = p.t("field.linkTo")
	f.resultado = ui.NuevoSelector([]string{p.t("field.kind.number"), p.t("field.kind.text")}, nil)
	f.resultado.Rotulo = p.t("field.formulaResult")
	f.moneda = ui.NuevoSelector(monedas, nil)
	f.moneda.Rotulo = p.t("field.currency")
	f.d, f.crear = p.dialogo(p.t("field.add"), container.New(ui.Columna{}), p.t("field.create"), f.enviar)

	f.nombre.AlCambiar(func(string) { f.ajustar() })
	f.opciones.AlCambiar(func(string) { f.ajustar() })
	f.vigilarFormula()
	f.d.Foco = f.nombre
	f.rehacer()
	f.d.Mostrar(p.ventana.Canvas())
}

// vigilarFormula hace que el aviso de «ese campo no existe» salga y se vaya según se
// escribe la fórmula.
func (f *formCampo) vigilarFormula() {
	hayAviso := f.formulaDesconocida()
	f.formula.AlCambiar(func(string) {
		if aviso := f.formulaDesconocida(); aviso != hayAviso {
			hayAviso = aviso
			f.rehacer()
			return
		}
		f.ajustar()
	})
}

// formulaDesconocida dice si la fórmula escrita nombra un campo que no existe.
func (f *formCampo) formulaDesconocida() bool {
	_, ok := formulaAIds(f.formula.Texto(), f.b.Campos, f.b.Tablas)
	return !ok && strings.TrimSpace(f.formula.Texto()) != ""
}

// campo es el campo que se crearía con lo escrito, y si ya se puede crear.
func (f *formCampo) campo() (api.BasesNewField, bool) {
	c := api.BasesNewField{Name: strings.TrimSpace(f.nombre.Texto()), Kind: f.tipos[f.tipo.Elegida]}
	vale := c.Name != ""
	switch c.Kind {
	case api.BasesKindSelect, api.BasesKindMultiselect:
		c.Choices = listaDeOpciones(f.opciones.Texto())
		vale = vale && len(c.Choices) > 0
	case api.BasesKindLink:
		c.LinkTableID = f.otras[f.destino.Elegida].ID
	case api.BasesKindFormula:
		// Se escribe con nombres y se envía con ids.
		ids, ok := formulaAIds(f.formula.Texto(), f.b.Campos, f.b.Tablas)
		c.Formula, c.Result = ids, []string{api.BasesKindNumber, api.BasesKindText}[f.resultado.Elegida]
		vale = vale && ok && strings.TrimSpace(f.formula.Texto()) != ""
	case api.BasesKindCurrency:
		c.Currency = monedas[f.moneda.Elegida]
	}
	return c, vale
}

func (f *formCampo) ajustar() {
	var vale bool
	if f.editar != nil {
		_, _, vale = formulaEditada(f.formula.Texto(), *f.editar, f.b.Campos, f.b.Tablas)
	} else {
		_, vale = f.campo()
	}
	f.crear.Inerte = !vale
	f.crear.Refresh()
}

// rehacer vuelve a armar el cuerpo: lo que se pide depende del tipo elegido.
func (f *formCampo) rehacer() {
	p := f.p
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var hijos []fyne.CanvasObject
	if f.editar != nil {
		hijos = f.editorFormula(v)
	} else {
		hijos = []fyne.CanvasObject{
			ui.GrupoCampo(p.t("field.name"), true, f.nombre, "", ""),
			ui.GrupoCampo(p.t("field.type"), false, f.tipo, "", ""),
		}
		switch f.tipos[f.tipo.Elegida] {
		case api.BasesKindSelect, api.BasesKindMultiselect:
			hijos = append(hijos, campoConAyuda(p.t("field.choices"), false, f.opciones, p.t("field.choicesHelp"), p.anchoDialogo(560)))
		case api.BasesKindLink:
			hijos = append(hijos, ui.GrupoCampo(p.t("field.linkTo"), false, f.destino, "", ""))
		case api.BasesKindCurrency:
			hijos = append(hijos, ui.GrupoCampo(p.t("field.currency"), false, f.moneda, "", ""))
		case api.BasesKindFormula:
			hijos = append(hijos, f.editorFormula(v)...)
			hijos = append(hijos, ui.GrupoCampo(p.t("field.formulaResult"), false, f.resultado, "", ""))
		}
	}
	if f.fallo != "" {
		hijos = append(hijos, alerta(f.fallo, v))
	}
	f.d.CambiarCuerpo(container.New(ui.Columna{Hueco: tema.Espacio(4)}, hijos...))
	f.ajustar()
}

// editorFormula es la expresión con su ayuda y las referencias que se pueden escribir:
// lo mismo al crear un campo de fórmula que al cambiar la de uno que ya existe.
func (f *formCampo) editorFormula(v tema.Variante) []fyne.CanvasObject {
	p := f.p
	desconocido := ""
	if f.formulaDesconocida() {
		desconocido = p.t("field.formulaUnknown")
	}
	return []fyne.CanvasObject{
		container.New(ui.Columna{Hueco: tema.Espacio(1.5)},
			ui.GrupoCampo(p.t("field.kind.formula"), true, f.formula, "", desconocido),
			ui.NuevoParrafo(p.t("field.formulaHelp"), tema.TextoXS, ui.Normal, "text-muted", v).A(p.anchoDialogo(560))),
		ui.NuevoParrafo(strings.Join(referenciasDeFormula(f.b.Campos, f.b.Tablas), "  "), tema.TextoXS, ui.Mono, "text-muted", v).A(p.anchoDialogo(560)),
	}
}

func (f *formCampo) enviar() {
	if f.editar != nil {
		f.enviarFormula()
		return
	}
	c, vale := f.campo()
	if !vale {
		return
	}
	p, tabla := f.p, f.b.Activa
	p.enDialogo(f.d, func() error {
		ctx, cancelar := p.ctx()
		defer cancelar()
		_, err := p.svc.CreateField(ctx, tabla, c)
		return err
	}, func(m string) { f.fallo = m; f.rehacer() }, func() {
		p.cargarEstructura()
		p.cargarRegistros("inicio")
	})
}

// enviarFormula guarda la expresión de un campo de fórmula que ya existe.
func (f *formCampo) enviarFormula() {
	ids, _, cambia := formulaEditada(f.formula.Texto(), *f.editar, f.b.Campos, f.b.Tablas)
	if !cambia {
		return
	}
	p, campo := f.p, f.editar.ID
	p.enDialogo(f.d, func() error {
		ctx, cancelar := p.ctx()
		defer cancelar()
		return p.svc.SetFieldFormula(ctx, campo, ids)
	}, func(m string) { f.fallo = m; f.rehacer() }, p.recargarCampos)
}

// formVista es lo que se lleva escrito en «Añadir vista» o «Editar vista».
type formVista struct {
	p *Pantalla
	b *Base
	// editada es la vista que se edita (nil: se crea una). Su tipo queda fijo: el
	// servicio no lo cambia, porque de él cuelgan enlaces de formulario y conexiones.
	editada *api.BasesView
	// Los campos por lo que valen: una fórmula se filtra y se ordena como su resultado.
	selecciones, ordenables, filtrables []api.BasesField
	tipos                               []string
	borrador                            borradorVista
	d                                   *ui.Dialogo
	crear                               *ui.Boton
	nombre                              *ui.Entrada
	// Los controles del diálogo, por su rótulo: cada uno es el MISMO objeto de un rehacer al
	// siguiente. Elegir una opción o subir un campo rehace el cuerpo, y el foco tiene que
	// seguir en el control que se acaba de usar, no en uno que ya no está en la ventana.
	selectores map[string]*ui.Selector
	casillas   map[string]*ui.Eleccion
	iconos     map[string]*ui.BotonIcono
	// valores son los campos de texto de cada condición, por su fila.
	valores []*ui.Entrada
	fallo   string
}

// dialogoVista es crear una vista guardada: rejilla o galería (con un filtro y un orden
// opcionales), tablero (por un campo de selección) o formulario (con los campos que pide).
func (p *Pantalla) dialogoVista() { p.dialogoDeVista(nil) }

// editarVista abre el mismo diálogo con la vista que se mira, para cambiar su nombre,
// sus filtros, su orden o los campos que pide.
func (p *Pantalla) editarVista() {
	if v := p.abierta.vista(); v != nil {
		copia := *v
		p.dialogoDeVista(&copia)
	}
}

func (p *Pantalla) dialogoDeVista(editada *api.BasesView) {
	b := p.abierta
	f := &formVista{
		p: p, b: b, editada: editada,
		selectores: map[string]*ui.Selector{}, casillas: map[string]*ui.Eleccion{}, iconos: map[string]*ui.BotonIcono{},
		borrador: borradorVista{tipo: api.BasesGrid},
		// Un tablero necesita un campo de elección única: sin él, el tipo no se ofrece.
		tipos: []string{api.BasesGrid, api.BasesGallery, api.BasesForm},
	}
	for _, c := range b.Campos {
		c = efectivo(c)
		if c.Kind == api.BasesKindSelect {
			f.selecciones = append(f.selecciones, c)
		}
		if c.Kind != api.BasesKindLink && c.Kind != api.BasesKindMultiselect && c.Kind != api.BasesKindAttachment {
			f.ordenables = append(f.ordenables, c)
		}
		if len(operadoresDe(c)) > 0 {
			f.filtrables = append(f.filtrables, c)
		}
	}
	if len(f.selecciones) > 0 {
		f.tipos = []string{api.BasesGrid, api.BasesKanban, api.BasesGallery, api.BasesForm}
	}
	if p.SinFormularios {
		f.tipos = slices.DeleteFunc(f.tipos, func(t string) bool { return t == api.BasesForm })
	}
	titulo, accion := p.t("view.add"), p.t("view.create")
	if editada != nil {
		f.borrador, f.tipos = borradorDeVista(*editada, b.Campos), []string{editada.Kind}
		titulo, accion = p.t("view.edit"), p.t("view.save")
	}
	f.nombre = ui.NuevaEntrada("")
	f.nombre.Rotulo = p.t("view.name")
	f.nombre.PonerTexto(f.borrador.nombre)
	f.d, f.crear = p.dialogo(titulo, container.New(ui.Columna{}), accion, f.enviar)
	f.nombre.AlCambiar(func(string) { f.ajustar() })
	f.d.Foco = f.nombre
	f.rehacer()
	f.d.Mostrar(p.ventana.Canvas())
}

func (f *formVista) ajustar() {
	f.borrador.nombre = strings.TrimSpace(f.nombre.Texto())
	_, vale := configDeBorrador(f.borrador, f.b.Campos)
	f.crear.Inerte = !vale || f.borrador.nombre == ""
	f.crear.Refresh()
}

// selector es el del diálogo con ese rótulo, con sus opciones de ahora.
func (f *formVista) selector(rotulo string, opciones []string, elegida int, alElegir func(int)) *ui.Selector {
	s := f.selectores[rotulo]
	if s == nil {
		s = ui.NuevoSelector(nil, nil)
		s.Rotulo, f.selectores[rotulo] = rotulo, s
	}
	s.Opciones, s.Elegida = opciones, max(elegida, 0)
	s.AlElegir = func(i int) { alElegir(i); f.rehacer() }
	s.Refresh()
	return s
}

// icono es el botón de icono del diálogo con ese rótulo.
func (f *formVista) icono(cual iconos.Icono, rotulo string, inerte bool, pulsar func()) *ui.BotonIcono {
	x := f.iconos[rotulo]
	if x == nil {
		x = ui.NuevoBotonIcono(cual, rotulo, nil)
		x.Lado, x.TamIcono = ui.SueloTactil(ui.LadoIconoSM), 14
		f.iconos[rotulo] = x
	}
	x.Inerte, x.AlPulsar = inerte, func() { pulsar(); f.rehacer() }
	x.Refresh()
	return x
}

// numerado es «Condición 2»: con varias filas iguales, el lector de pantalla tiene que
// distinguirlas.
func (f *formVista) numerado(clave string, i int) string {
	if i == 0 {
		return f.p.t(clave)
	}
	return fmt.Sprintf("%s %d", f.p.t(clave), i+1)
}

func (f *formVista) titulo(clave string) fyne.CanvasObject {
	return ui.NuevoRotulo(f.p.t(clave), tema.TextoSM, ui.SemiNegrita, "text")
}

// nombresDe son los nombres de esos campos, tras las opciones que vayan delante.
func nombresDe(campos []api.BasesField, delante ...string) []string {
	out := slices.Clone(delante)
	for _, c := range campos {
		out = append(out, c.Name)
	}
	return out
}

func indiceDe(campos []api.BasesField, id string) int {
	return slices.IndexFunc(campos, func(c api.BasesField) bool { return c.ID == id })
}

// rehacer vuelve a armar el cuerpo: lo que se pide depende del tipo de vista.
func (f *formVista) rehacer() {
	p := f.p
	rotulosTipo := make([]string, len(f.tipos))
	for i, k := range f.tipos {
		rotulosTipo[i] = p.t("view.kind." + k)
	}
	tipo, ayudaTipo := f.selector(p.t("view.kind"), rotulosTipo, slices.Index(f.tipos, f.borrador.tipo), func(i int) {
		// Lo que se elige con un tipo (los campos, la agrupación) no vale tal cual en otro.
		f.borrador.tipo, f.borrador.campos, f.borrador.agrupar = f.tipos[i], nil, ""
		if f.tipos[i] == api.BasesKanban {
			f.borrador.agrupar = f.selecciones[0].ID
		}
	}), ""
	if f.editada != nil {
		tipo.Inerte(true)
		ayudaTipo = p.t("view.kindFixed")
	} else if f.borrador.tipo == api.BasesGallery {
		ayudaTipo = p.t("view.galleryHelp")
	}
	hijos := []fyne.CanvasObject{
		ui.GrupoCampo(p.t("view.name"), true, f.nombre, "", ""),
		campoConAyuda(p.t("view.kind"), false, tipo, ayudaTipo, p.anchoDialogo(560)),
	}
	if f.borrador.tipo == api.BasesKanban {
		hijos = append(hijos, campoConAyuda(p.t("view.groupBy"), false,
			f.selector(p.t("view.groupBy"), nombresDe(f.selecciones), indiceDe(f.selecciones, f.borrador.agrupar),
				func(i int) { f.borrador.agrupar = f.selecciones[i].ID }), p.t("view.groupByHelp"), p.anchoDialogo(560)))
	} else if f.borrador.tipo == api.BasesGrid && len(f.selecciones) > 0 {
		hijos = append(hijos, campoConAyuda(p.t("view.groupBy"), false,
			f.selector(p.t("view.groupBy"), nombresDe(f.selecciones, p.t("view.none")), indiceDe(f.selecciones, f.borrador.agrupar)+1,
				func(i int) {
					f.borrador.agrupar = ""
					if i > 0 {
						f.borrador.agrupar = f.selecciones[i-1].ID
					}
				}), p.t("view.groupRowsHelp"), p.anchoDialogo(560)))
	}
	if f.borrador.tipo == api.BasesForm {
		hijos = append(hijos, f.camposDelFormulario())
	} else {
		hijos = append(hijos, f.camposDeLaVista(), f.filtros(), f.orden())
	}
	if f.fallo != "" {
		hijos = append(hijos, alerta(f.fallo, tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	}
	f.d.CambiarCuerpo(container.New(ui.Columna{Hueco: tema.Espacio(4)}, hijos...))
	f.ajustar()
}

// camposDelFormulario son las casillas de los campos que pedirá el formulario.
func (f *formVista) camposDelFormulario() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	campos := camposDeFormulario(f.b.Campos)
	grupo := make([]fyne.CanvasObject, 0, 2+len(campos))
	grupo = append(grupo, f.titulo("view.formFields"),
		ui.NuevoParrafo(f.p.t("view.formFieldsHelp"), tema.TextoXS, ui.Normal, "text-muted", v).A(f.p.anchoDialogo(560)))
	for _, c := range campos {
		// Cada campo, y a su lado si es obligatorio: solo se puede pedir lo que el
		// formulario enseña, así que la segunda casilla se apaga sin la primera.
		obligatoria := ui.NuevaCasilla(f.p.t("view.required"), func(si bool) {
			f.borrador.obligatorios = slices.DeleteFunc(f.borrador.obligatorios, func(id string) bool { return id == c.ID })
			if si {
				f.borrador.obligatorios = append(f.borrador.obligatorios, c.ID)
			}
			f.ajustar()
		})
		casilla := ui.NuevaCasilla(c.Name, func(si bool) {
			f.borrador.campos = slices.DeleteFunc(f.borrador.campos, func(id string) bool { return id == c.ID })
			if si {
				f.borrador.campos = append(f.borrador.campos, c.ID)
			}
			if si {
				obligatoria.Enable()
			} else {
				obligatoria.Disable()
			}
			obligatoria.Marcada = si && slices.Contains(f.borrador.obligatorios, c.ID)
			obligatoria.Refresh()
			f.ajustar()
		})
		casilla.Marcada = slices.Contains(f.borrador.campos, c.ID)
		obligatoria.Marcada = casilla.Marcada && slices.Contains(f.borrador.obligatorios, c.ID)
		if !casilla.Marcada {
			obligatoria.Disable()
		}
		grupo = append(grupo, container.New(ui.Flujo{Hueco: tema.Espacio(4)}, casilla, obligatoria))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, grupo...)
}

// camposDeLaVista son los campos que enseña la vista y en qué orden: los visibles primero,
// con sus flechas, y detrás los ocultos. Ocultar no protege nada (el servicio devuelve el
// registro entero): es para mirar lo que toca.
func (f *formVista) camposDeLaVista() fyne.CanvasObject {
	p, b, campos := f.p, &f.borrador, f.b.Campos
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ayuda := "view.cardFieldsHelp"
	if b.tipo == api.BasesGrid {
		ayuda = "view.columnsHelp"
	}
	grupo := make([]fyne.CanvasObject, 0, 2+len(campos))
	grupo = append(grupo, f.titulo("view.columns"),
		ui.NuevoParrafo(p.t(ayuda), tema.TextoXS, ui.Normal, "text-muted", v).A(p.anchoDialogo(560)))
	visibles := camposVisibles(campos, b.campos)
	todos := slices.Clone(visibles)
	for _, c := range campos {
		if !existeCampo(visibles, c.ID) {
			todos = append(todos, c)
		}
	}
	for i, c := range todos {
		visible := i < len(visibles)
		x := f.casillas[c.ID]
		if x == nil {
			x = ui.NuevaCasilla(c.Name, nil)
			f.casillas[c.ID] = x
		}
		x.AlCambiar = func(bool) { b.campos = alternarVisible(campos, b.campos, c.ID); f.rehacer() }
		x.Marcada = visible
		if visible && len(visibles) == 1 {
			x.Disable()
		} else {
			x.Enable()
		}
		fila := []fyne.CanvasObject{x}
		if visible {
			de := i18n.Vars{"name": c.Name}
			fila = append(fila,
				f.icono(iconos.ChevronArriba, p.t("view.moveUp", de), i == 0, func() { b.campos = moverVisible(campos, b.campos, c.ID, -1) }),
				f.icono(iconos.ChevronAbajo, p.t("view.moveDown", de), i == len(visibles)-1, func() { b.campos = moverVisible(campos, b.campos, c.ID, 1) }))
		}
		grupo = append(grupo, container.New(extremos{Centro: true}, fila...))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, grupo...)
}

// filtroDe es una condición nueva sobre un campo: con «es» si su tipo lo tiene; si no, con
// la primera suya.
func filtroDe(c api.BasesField) filtroBorrador {
	x := filtroBorrador{campo: c.ID, op: "eq"}
	if ops := operadoresDe(c); !slices.Contains(ops, "eq") {
		x.op = ops[0]
	}
	if c.Kind == api.BasesKindCheckbox {
		x.valor = "true"
	}
	return x
}

// columnasDeFila son las de una condición o un orden: `sm:grid-cols-2`.
func (f *formVista) columnasDeFila() ui.Rejilla {
	if f.p.tam.Width > 0 && f.p.tam.Width < ui.CorteSM {
		return ui.Rejilla{Fijas: 1, Hueco: tema.Espacio(2)}
	}
	return ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(2)}
}

func (f *formVista) anadir(clave string, pulsar func()) fyne.CanvasObject {
	x := botonSM(f.p.t(clave), ui.Secundario, func() { pulsar(); f.rehacer() })
	x.Icono = iconos.Mas
	return container.New(ui.Fila{}, x)
}

// filtros son las condiciones de la vista: un registro sale si las cumple todas.
func (f *formVista) filtros() fyne.CanvasObject {
	p, b := f.p, &f.borrador
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	hijos := []fyne.CanvasObject{f.titulo("view.filter")}
	if len(b.filtros) > 1 {
		hijos = append(hijos, ui.NuevoParrafo(p.t("view.filterAll"), tema.TextoXS, ui.Normal, "text-muted", v).A(p.anchoDialogo(560)))
	}
	for i := range b.filtros {
		hijos = append(hijos, f.filaDeFiltro(i, v))
	}
	if len(b.filtros) < maxFiltros && len(f.filtrables) > 0 {
		hijos = append(hijos, f.anadir("view.addFilter", func() { b.filtros = append(b.filtros, filtroDe(f.filtrables[0])) }))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, hijos...)
}

// filaDeFiltro es una condición: el campo, qué se le pide y, si hace falta, con qué se
// compara.
func (f *formVista) filaDeFiltro(i int, v tema.Variante) fyne.CanvasObject {
	p, x := f.p, &f.borrador.filtros[i]
	de := indiceDe(f.filtrables, x.campo)
	campo := f.selector(f.numerado("view.filterField", i), nombresDe(f.filtrables), de, func(j int) { *x = filtroDe(f.filtrables[j]) })
	var cuerpo fyne.CanvasObject = campo
	if de >= 0 {
		c := f.filtrables[de]
		ops := operadoresDe(c)
		rotulos := make([]string, len(ops))
		for j, op := range ops {
			rotulos[j] = p.t("view.op." + op)
		}
		linea := []fyne.CanvasObject{f.selector(f.numerado("view.filterOp", i), rotulos, slices.Index(ops, x.op), func(j int) {
			// Pasar a «últimos N días» desde una fecha deja un valor que no es un número: se
			// propone 7 en vez de dejar el filtro sin guardar, como la web.
			if slices.Contains(opsConDias, ops[j]) && !slices.Contains(opsConDias, x.op) {
				x.valor = "7"
			}
			x.op = ops[j]
		})}
		if !slices.Contains(opsSinValor, x.op) {
			linea = append(linea, f.valorDelFiltro(i, c))
		}
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(2)}, campo, container.New(f.columnasDeFila(), linea...))
	}
	quitar := f.icono(iconos.Cerrar, f.numerado("view.removeFilter", i), false, func() {
		f.borrador.filtros = slices.Delete(f.borrador.filtros, i, i+1)
	})
	return caja(color.NRGBA{}, tema.RadioMD, tema.Espacio(2), v,
		container.New(extremos{Hueco: tema.Espacio(2), Centro: true}, cuerpo, quitar))
}

// valorDelFiltro es con qué se compara: una de las opciones, marcada o sin marcar, o lo
// que se escriba.
func (f *formVista) valorDelFiltro(i int, c api.BasesField) fyne.CanvasObject {
	p, x := f.p, &f.borrador.filtros[i]
	rotulo := f.numerado("view.filterValue", i)
	conDias := slices.Contains(opsConDias, x.op)
	switch {
	case conDias: // un número de días, sea cual sea el campo
	case c.Kind == api.BasesKindSelect || c.Kind == api.BasesKindMultiselect:
		opciones := append([]string{""}, c.Choices...)
		return f.selector(rotulo, opciones, slices.Index(opciones, x.valor), func(j int) { x.valor = opciones[j] })
	case c.Kind == api.BasesKindCheckbox:
		marcas := []string{"true", "false"}
		return f.selector(rotulo, []string{p.t("view.checked"), p.t("view.unchecked")},
			slices.Index(marcas, x.valor), func(j int) { x.valor = marcas[j] })
	}
	for len(f.valores) <= i {
		n, e := len(f.valores), ui.NuevaEntrada("")
		e.AlCambiar(func(s string) {
			if n < len(f.borrador.filtros) {
				f.borrador.filtros[n].valor = s
				f.ajustar()
			}
		})
		f.valores = append(f.valores, e)
	}
	e := f.valores[i]
	e.Rotulo = rotulo
	marca := ""
	if conDias {
		e.Rotulo = f.numerado("view.days", i)
	} else if c.Kind == api.BasesKindDate {
		marca = "2026-12-31" // viaja en ISO, como el `type="date"` de la web
	}
	e.PonerMarcaDeAgua(marca)
	if e.Texto() != x.valor {
		e.PonerTexto(x.valor)
	}
	return e
}

// orden son los criterios de orden de la vista, el primero manda: cada uno, su campo y el
// sentido.
func (f *formVista) orden() fyne.CanvasObject {
	p, b := f.p, &f.borrador
	hijos := []fyne.CanvasObject{f.titulo("view.sort")}
	libres := func(menos string) []api.BasesField { // ordenar dos veces por el mismo no dice nada
		return slices.DeleteFunc(slices.Clone(f.ordenables), func(c api.BasesField) bool {
			return c.ID != menos && slices.ContainsFunc(b.orden, func(o ordenBorrador) bool { return o.campo == c.ID })
		})
	}
	sentidos := []string{"asc", "desc"}
	for i := range b.orden {
		o := &b.orden[i]
		campos := libres(o.campo)
		linea := container.New(f.columnasDeFila(),
			f.selector(f.numerado("view.sortField", i), nombresDe(campos), indiceDe(campos, o.campo), func(j int) { o.campo = campos[j].ID }),
			f.selector(f.numerado("view.sortDir", i), []string{p.t("view.asc"), p.t("view.desc")}, slices.Index(sentidos, o.dir),
				func(j int) { o.dir = sentidos[j] }))
		quitar := f.icono(iconos.Cerrar, f.numerado("view.removeSort", i), false, func() { b.orden = slices.Delete(b.orden, i, i+1) })
		hijos = append(hijos, container.New(extremos{Hueco: tema.Espacio(2), Centro: true}, linea, quitar))
	}
	if len(b.orden) < min(maxOrden, len(f.ordenables)) {
		hijos = append(hijos, f.anadir("view.addSort", func() {
			b.orden = append(b.orden, ordenBorrador{libres("")[0].ID, "asc"})
		}))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, hijos...)
}

func (f *formVista) enviar() {
	p, b := f.p, f.b
	cfg, vale := configDeBorrador(f.borrador, b.Campos)
	if !vale || f.borrador.nombre == "" {
		return
	}
	if f.editada != nil {
		f.guardarEdicion(cfg)
		return
	}
	tabla, creada := b.Activa, api.BasesView{}
	var vistas []api.BasesView
	p.enDialogo(f.d, func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		if creada, err = p.svc.CreateView(ctx, tabla, f.borrador.nombre, f.borrador.tipo, cfg); err != nil {
			return err
		}
		vistas, err = p.svc.ListViews(ctx, tabla)
		return err
	}, func(m string) { f.fallo = m; f.rehacer() }, func() {
		if p.abierta == b && b.Activa == tabla {
			b.Vistas = vistas
			p.elegirVista(creada.ID)
			p.recordarSitio()
		}
	})
}

// guardarEdicion manda la vista editada y, si sigue abierta, la pone en su sitio de la
// lista y vuelve a pedir los registros: el id no cambia, pero sí los filtros y el orden.
func (f *formVista) guardarEdicion(cfg api.BasesViewConfig) {
	p, b, id := f.p, f.b, f.editada.ID
	var nueva api.BasesView
	p.enDialogo(f.d, func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		nueva, err = p.svc.UpdateView(ctx, id, f.borrador.nombre, cfg)
		return err
	}, func(m string) { f.fallo = m; f.rehacer() }, func() {
		if p.abierta != b {
			return
		}
		if i := slices.IndexFunc(b.Vistas, func(v api.BasesView) bool { return v.ID == id }); i >= 0 {
			b.Vistas[i] = nueva
		}
		if b.VistaID == id {
			p.elegirVista(id)
		} else {
			p.Repintar()
		}
	})
}
