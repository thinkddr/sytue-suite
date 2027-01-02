// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los ESTILOS PROPIOS en el folio (`canvas/estilos.ts`) y su cuadro (`EstilosDialog.tsx`): crear uno
// de párrafo o de carácter con el formato de lo elegido, cambiarlo —y con él todo lo que lo usa—,
// basarlo en otro y borrarlo. También cambia los de siempre (Normal, Título 1…) en este documento, o
// los deja como venían. Ponerlos es cosa de la galería de la cinta y de la hoja del teléfono.

// ---- en el folio ----

// ponerEstilo da a la selección un estilo: a sus párrafos o, si es de carácter, a su texto, que lo
// pierde si ya lo llevaba todo.
func (f *Folio) ponerEstilo(valor string) {
	if s := f.doc.Estilos().De(valor); s != nil && s.Tipo == model.DeCaracter {
		f.enPalabra(func() {
			if f.estiloDeTexto() == valor {
				valor = ""
			}
			f.porTramos(func(e *rico.Edicion, d, h int) { e.PonerEstiloDeTexto(d, h, valor) })
		})
		return
	}
	a, b := f.orden()
	f.porBloques(a, b, func(_ rico.Bloque, e *rico.Edicion) bool { return e.CambiarTipo(valor) })
}

// estiloDeTexto es el estilo de carácter que lleva todo lo elegido, o "".
func (f *Folio) estiloDeTexto() string {
	if !f.haySeleccion() {
		return f.edicion(f.cur.b).EstiloDeTexto(f.cur.p, f.cur.p)
	}
	id, primero, igual := "", true, true
	f.tramos(func(i, d, h int) {
		if d >= h {
			return
		}
		este := f.edicion(i).EstiloDeTexto(d, h)
		igual = igual && (primero || este == id)
		id, primero = este, false
	})
	if !igual {
		return ""
	}
	return id
}

// formatoParaEstilo es el CSS de lo elegido con el que nace un estilo de ese tipo.
func (f *Folio) formatoParaEstilo(tipo string) string {
	a, b := f.orden()
	if !f.deTexto(a.b) {
		return ""
	}
	hasta := b.p
	if a.b != b.b {
		hasta = f.largo(a.b)
	}
	return f.edicion(a.b).FormatoParaEstilo(tipo, a.p, hasta)
}

// guardarEstilo pone o cambia un estilo del documento, y con él todo lo que lo usa. Con estrenar lo
// lleva además lo elegido; con tomado, el párrafo del que salió su formato deja de llevarlo a mano.
func (f *Folio) guardarEstilo(s model.EstiloPropio, estrenar, tomado bool) {
	if !f.editable() {
		return
	}
	if estrenar && s.Tipo == model.DeCaracter {
		f.enPalabra(func() {})
	}
	es := slices.Clone(f.doc.Estilos())
	if viejo := es.De(s.ID); viejo != nil {
		*viejo = s
	} else {
		es = append(es, s)
	}
	f.cambiarEstilos(model.LeerEstilos(es.JSON()), func() {
		a, _ := f.orden()
		if s.Tipo == model.DeCaracter {
			if estrenar && f.haySeleccion() {
				f.tramos(func(i, d, h int) { f.bloques[i].Editar().PonerEstiloDeTexto(d, h, s.ID) })
			}
			return
		}
		f.tramos(func(i, _, _ int) {
			if f.esAjena(f.bloques[i].Protegida) {
				return
			}
			e := f.bloques[i].Editar()
			if estrenar {
				e.CambiarTipo(s.ID)
			}
			if tomado && i == a.b && e.EstiloDeParrafo() == s.ID {
				e.Absorber()
			}
		})
	})
}

func (f *Folio) borrarEstilo(id string) {
	if f.editable() {
		f.cambiarEstilos(f.doc.Estilos().Sin(id), nil)
	}
}

// cambiarEstilos deja otros estilos en UN paso de deshacer. Los bloques y su texto son los mismos,
// así que la selección no se mueve.
func (f *Folio) cambiarEstilos(es model.EstilosPropios, despues func()) {
	f.antesDeCambiar(false)
	f.doc.PonerEstilos(es, f.esAjena)
	f.bloques, f.ed = f.doc.Bloques(), nil
	if despues != nil {
		despues()
	}
	f.reestructurado()
}

// ---- cómo se enseña uno ----

// letraDeEstilo es la que da un estilo a la muestra de su ficha y a la vista previa. La familia no: la
// app pinta el documento con la suya.
type letraDeEstilo struct {
	peso                         ui.Peso
	cursiva, subrayado, conTinta bool
	tinta                        color.NRGBA
	tam                          float32 // px
}

func letraDeEstiloPropio(es model.EstilosPropios, id string) letraDeEstilo {
	l := letraDeEstilo{tinta: rico.Tinta, tam: 16}
	switch v := es.Valor(id, "font-weight"); {
	case v == "bold" || v >= "700" && len(v) == 3:
		l.peso = ui.Negrita
	case v == "600":
		l.peso = ui.SemiNegrita
	}
	l.cursiva = es.Valor(id, "font-style") == "italic"
	l.subrayado = strings.Contains(es.Valor(id, "text-decoration"), "underline")
	if c, ok := editor.Hex(es.Valor(id, "color")); ok {
		l.tinta, l.conTinta = c, true
	}
	if pt, ok := puntosDe(es.Valor(id, "font-size")); ok {
		l.tam = float32(pt * pxPorPt)
	}
	return l
}

// puntosDe lee en puntos una medida de un estilo; la que va en em o con nombre no se sabe.
func puntosDe(v string) (float64, bool) {
	if v == "0" {
		return 0, true
	}
	for sufijo, pt := range map[string]float64{"pt": 1, "px": 1 / pxPorPt, "cm": 72 / 2.54} {
		num, ok := strings.CutSuffix(v, sufijo)
		if n, err := strconv.ParseFloat(num, 64); ok && err == nil {
			return n * pt, true
		}
	}
	return 0, false
}

// vistaDeEstilo es su nombre escrito con su letra sobre un trozo de papel, que es blanco también en
// el tema oscuro.
type vistaDeEstilo struct {
	papel, raya *canvas.Rectangle
	texto       *canvas.Text
	objeto      *fyne.Container
	nombre      string
	letra       letraDeEstilo
}

const altoVistaEstilo float32 = 56

func nuevaVistaDeEstilo(v tema.Variante) *vistaDeEstilo {
	x := &vistaDeEstilo{papel: canvas.NewRectangle(rico.Papel), raya: canvas.NewRectangle(rico.Tinta), texto: canvas.NewText("", rico.Tinta)}
	x.papel.CornerRadius, x.papel.StrokeWidth, x.papel.StrokeColor = tema.RadioSM, tema.Borde, tema.Color("border", v)
	x.objeto = container.New(x, x.papel, x.texto, x.raya)
	return x
}

func (x *vistaDeEstilo) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, altoVistaEstilo)
}

func (x *vistaDeEstilo) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	x.papel.Resize(t)
	esc := tema.Escalon{Tam: min(max(x.letra.tam, 8), 32)}
	esc.Linea = esc.Tam * 1.25
	cara := ui.Texto("", esc, x.letra.peso, x.letra.tinta)
	x.texto.TextSize, x.texto.FontSource, x.texto.Color = esc.Tam, cara.FontSource, x.letra.tinta
	if x.letra.cursiva {
		x.texto.FontSource = tema.Cursiva
	}
	margen := tema.Espacio(3)
	ancho := ui.Truncar(x.texto, x.nombre, esc, x.letra.peso, max(t.Width-2*margen, 0))
	y := (t.Height - esc.Linea) / 2
	ui.ColocarTexto(x.texto, esc, margen, y)
	x.raya.FillColor = x.letra.tinta
	x.raya.Resize(fyne.NewSize(ancho, max(esc.Tam/16, 1)))
	x.raya.Move(fyne.NewPos(margen, y+esc.Linea*0.92))
	x.raya.Hidden = !x.letra.subrayado
}

func (x *vistaDeEstilo) pintar(nombre string, l letraDeEstilo) {
	x.nombre, x.letra = nombre, l
	x.Layout(nil, x.objeto.Size())
	canvas.Refresh(x.objeto)
}

// ---- el cuadro ----

// dialogoEstilos es el cuadro abierto. `es` es una copia de los estilos con el que se edita dentro:
// así se sabe en cada momento lo que hereda.
type dialogoEstilos struct {
	c  *editor.Contexto
	f  *Folio
	es model.EstilosPropios
	id string
	// nuevo es que todavía no está en el documento; tomado, que su formato es el de lo elegido.
	nuevo, tomado bool

	d                              *ui.Dialogo
	columna, letra, talla, parrafo *fyne.Container
	cual, base, siguiente          *ui.Selector
	cuales, bases, siguientes      []string
	nombre                         *ui.Entrada
	tipo                           *ui.Segmentado
	fuente, interlineado           *editor.SelectorCinta
	negrita, cursiva, subrayado    *editor.BotonCinta
	color                          *editor.MuestraCinta
	alinear                        map[string]*editor.BotonCinta
	antes, despues                 *ui.Entrada
	vista                          *vistaDeEstilo
	borrar, guardar                *ui.Boton
}

// abrirEstilos abre el cuadro colgado de la ventana de `desde`.
func abrirEstilos(c *editor.Contexto, f *Folio, desde fyne.CanvasObject) *dialogoEstilos {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(desde)
	if lienzo == nil || !f.editable() {
		return nil
	}
	x := &dialogoEstilos{c: c, f: f}
	x.montar()
	cancelar := ui.NuevoBoton(c.Traducir("action.cancel"), func() { x.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	x.borrar = ui.NuevoBoton(c.Traducir("tile.delete"), func() { x.d.Cerrar(); f.borrarEstilo(x.id) }).Con(ui.Fantasma, ui.TallaMD)
	x.guardar = ui.NuevoBoton(c.Traducir("action.save"), x.hacer)
	x.d = ui.NuevoDialogo(c.Traducir("style.custom"), x.columna).
		Con(ui.DialogoMD, container.New(ui.PieAcciones{Hueco: tema.Espacio(2), Izquierda: 1}, x.borrar, cancelar, x.guardar))
	x.d.RotuloCerrar = c.Traducir("ui.close")
	// De entrada, el del cursor; si no lleva ninguno propio, uno nuevo con su formato.
	fmto := f.Formato()
	x.elegir("")
	for _, id := range []string{fmto.EstiloTexto, fmto.Titulo} {
		if f.doc.Estilos().De(id) != nil {
			x.elegir(id)
			break
		}
	}
	x.d.Mostrar(lienzo)
	return x
}

func (x *dialogoEstilos) tr(k string) string { return x.c.Traducir(k) }

// deFabrica dice si el que se edita es uno de los que trae el editor: su nombre, su base y su sitio no
// se cambian.
func (x *dialogoEstilos) deFabrica() bool { return model.EsDeSiempre(x.id) }

func (x *dialogoEstilos) montar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.cual = ui.NuevoSelector(nil, func(i int) { x.elegir(x.cuales[i]) })
	x.cual.Rotulo = x.tr("group.styles")
	x.nombre = ui.NuevaEntrada("")
	x.nombre.Rotulo = x.tr("common.name")
	x.nombre.AlCambiar(func(string) { x.repasar() })
	x.nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		x.hacer()
		return true
	}
	x.tipo = ui.NuevoSegmentado(x.tr("activity.kind"), []string{x.tr("group.paragraph"), x.tr("style.character")}, func(i int) {
		x.empezar([]string{model.DeParrafo, model.DeCaracter}[i])
	})
	x.tipo.Rejilla = 2
	x.base = ui.NuevoSelector(nil, func(i int) { x.actual().Base = x.bases[i]; x.pintar() })
	x.base.Rotulo = x.tr("style.basedOn")
	x.siguiente = ui.NuevoSelector(nil, func(i int) { x.actual().Siguiente = x.siguientes[i] })
	x.siguiente.Rotulo = x.tr("style.next")
	x.montarLetra()
	x.montarParrafo()
	x.vista = nuevaVistaDeEstilo(v)
	x.columna = container.New(ui.Columna{Hueco: tema.Espacio(4)})
}

func (x *dialogoEstilos) montarLetra() {
	x.fuente = editor.NuevoSelectorCinta(x.tr("font.family"), AnchoSelectorFuente, nil, "", func(v string) {
		x.poner("font-family", v)
	})
	marca := func(i iconos.Ed, clave, prop, si, no string) *editor.BotonCinta {
		return editor.NuevoBotonCinta(i, x.tr(clave), func() {
			if x.lleva(prop, si) {
				x.poner(prop, no)
			} else {
				x.poner(prop, si)
			}
		})
	}
	x.negrita = marca(iconos.EdNegrita, "format.bold", "font-weight", "700", "400")
	x.cursiva = marca(iconos.EdCursiva, "format.italic", "font-style", "italic", "normal")
	x.subrayado = marca(iconos.EdSubrayado, "format.underline", "text-decoration", "underline", "none")
	x.color = editor.NuevaMuestraCinta(x.c, iconos.EdColorTexto, x.tr("format.textColor"), "", nil, func(v string) { x.poner("color", v) })
	x.talla = container.New(ui.Fila{})
	x.letra = container.New(ui.Flujo{Hueco: tema.Espacio(1)}, x.fuente, x.talla, x.negrita, x.cursiva, x.subrayado, x.color)
}

func (x *dialogoEstilos) montarParrafo() {
	x.alinear = map[string]*editor.BotonCinta{}
	piezas := make([]fyne.CanvasObject, 0, 5)
	for _, a := range []struct {
		icono        iconos.Ed
		clave, valor string
	}{
		{iconos.EdAlinearIzq, "align.left", "left"},
		{iconos.EdAlinearCentro, "align.center", "center"},
		{iconos.EdAlinearDer, "align.right", "right"},
		{iconos.EdJustificar, "align.justify", "justify"},
	} {
		x.alinear[a.valor] = editor.NuevoBotonCinta(a.icono, x.tr(a.clave), func() { x.poner("text-align", a.valor) })
		piezas = append(piezas, x.alinear[a.valor])
	}
	x.interlineado = editor.NuevoSelectorCinta(x.tr("paragraph.lineHeight"), AnchoSelectorCorto, nil, "", func(v string) { x.poner("line-height", v) })
	margen := func(clave, prop string) *ui.Entrada {
		e := ui.NuevaEntrada("")
		e.Rotulo = x.tr(clave)
		e.AlCambiar(func(v string) {
			v = strings.ReplaceAll(strings.TrimSpace(v), ",", ".")
			if pt, err := strconv.ParseFloat(v, 64); err == nil && pt >= 0 && pt <= 96 {
				x.poner(prop, numero(pt, 1)+"pt")
			} else if v == "" {
				x.poner(prop, "")
			}
		})
		return e
	}
	x.antes = margen("settings.spacing.before", "margin-top")
	x.despues = margen("settings.spacing.after", "margin-bottom")
	x.parrafo = container.New(ui.Columna{Hueco: tema.Espacio(4)},
		container.New(ui.Flujo{Hueco: tema.Espacio(1)}, append(piezas, x.interlineado)...),
		container.New(repartoIgual{hueco: tema.Espacio(3)},
			ui.GrupoCampo(x.antes.Rotulo, false, x.antes, "", ""), ui.GrupoCampo(x.despues.Rotulo, false, x.despues, "", "")))
}

// actual es el estilo que se edita, dentro de la copia.
func (x *dialogoEstilos) actual() *model.EstiloPropio { return x.es.De(x.id) }

// elegir pasa a editar un estilo del documento; con "", uno nuevo con el formato de lo elegido.
func (x *dialogoEstilos) elegir(id string) {
	x.nuevo, x.tomado = id == "", false
	if x.nuevo {
		x.nombre.PonerTexto("")
		x.empezar(model.DeParrafo)
		return
	}
	x.es, x.id = slices.Clone(x.f.doc.Estilos()), id
	if x.actual() == nil {
		x.es = append(x.es, x.es.DeFabrica(id))
	}
	x.nombre.PonerTexto(x.nombreDeEstilo(id))
	x.pintar()
}

// empezar pone en la copia uno nuevo de ese tipo, basado en el del cursor.
func (x *dialogoEstilos) empezar(tipo string) {
	x.es = slices.Clone(x.f.doc.Estilos())
	x.id = x.es.NuevoID("")
	s := model.EstiloPropio{ID: x.id, Nombre: x.id, Tipo: tipo}
	if tipo == model.DeParrafo {
		s.Base = "p"
		if t := x.f.Formato().Titulo; x.es.De(t) != nil || slices.Contains(model.EstilosBase, t) {
			s.Base = t
		}
	}
	x.es = append(x.es, s)
	x.tomar()
}

// tomar le da al estilo el formato de lo elegido.
func (x *dialogoEstilos) tomar() {
	s := x.actual()
	s.CSS, x.tomado = x.es.Suyo(x.f.formatoParaEstilo(s.Tipo), s.ID), true
	x.pintar()
}

func (x *dialogoEstilos) poner(prop, v string) {
	x.actual().CSS = x.es.ConValor(x.id, prop, v)
	x.refrescar()
}

// lleva dice si una propiedad de sí o no está puesta: la negrita de 600 y el subrayado con tachado lo
// están.
func (x *dialogoEstilos) lleva(prop, si string) bool {
	v := x.es.Valor(x.id, prop)
	if prop == "font-weight" {
		return v >= "600" && len(v) == 3 || v == "bold"
	}
	return strings.Contains(v, si)
}

// nombreDeEstilo es como se llama en pantalla un estilo, propio o de siempre.
func (x *dialogoEstilos) nombreDeEstilo(id string) string {
	if s := x.es.De(id); s != nil && !model.EsDeSiempre(id) {
		return s.Nombre
	}
	i := slices.IndexFunc(estilosGaleria, func(e estiloGaleria) bool { return e.valor == id })
	return x.tr(estilosGaleria[max(i, 0)].clave)
}

// pintar rehace el cuadro para el estilo que se edita: sus campos son otros según el tipo.
func (x *dialogoEstilos) pintar() {
	s := x.actual()
	x.cuales, x.cual.Opciones = []string{""}, []string{x.tr("style.new")}
	for _, e := range x.f.doc.Estilos() {
		if !model.EsDeSiempre(e.ID) {
			x.cuales, x.cual.Opciones = append(x.cuales, e.ID), append(x.cual.Opciones, e.Nombre)
		}
	}
	for _, id := range model.EstilosBase {
		x.cuales, x.cual.Opciones = append(x.cuales, id), append(x.cual.Opciones, x.nombreDeEstilo(id))
	}
	x.cual.Elegida = 0
	if !x.nuevo {
		x.cual.Elegida = max(slices.Index(x.cuales, x.id), 0)
	}
	filas := []fyne.CanvasObject{ui.GrupoCampo(x.cual.Rotulo, false, x.cual, x.tr("style.custom.hint"), "")}
	if !x.deFabrica() {
		filas = append(filas, ui.GrupoCampo(x.nombre.Rotulo, true, x.nombre, "", ""))
	}
	if x.nuevo {
		x.tipo.Elegida = map[string]int{model.DeParrafo: 0, model.DeCaracter: 1}[s.Tipo]
		filas = append(filas, ui.GrupoCampo(x.tr("activity.kind"), false, x.tipo, "", ""))
	}
	x.referencias(s)
	if !x.deFabrica() {
		filas = append(filas, ui.GrupoCampo(x.base.Rotulo, false, x.base, "", ""))
		if s.Tipo == model.DeParrafo {
			filas = append(filas, ui.GrupoCampo(x.siguiente.Rotulo, false, x.siguiente, "", ""))
		}
	}
	filas = append(filas, x.letra)
	if s.Tipo == model.DeParrafo {
		filas = append(filas, x.parrafo)
	}
	filas = append(filas, container.New(ui.Fila{}, ui.NuevoBoton(x.tr("style.takeFormat"), x.tomar).Con(ui.Secundario, ui.TallaSM)),
		ui.GrupoCampo(x.tr("sheet.preview"), false, x.vista.objeto, "", ""))
	x.columna.Objects = filas
	ponMargen := func(e *ui.Entrada, prop string) {
		if pt, ok := puntosDe(x.es.Valor(x.id, prop)); ok {
			e.PonerTexto(i18n.FormatNumber(x.c.Loc, redondeado(pt)))
		} else {
			e.PonerTexto("")
		}
	}
	css := s.CSS // PonerTexto avisa como si se escribiera
	ponMargen(x.antes, "margin-top")
	ponMargen(x.despues, "margin-bottom")
	x.actual().CSS = css
	x.refrescar()
	x.columna.Refresh()
	if x.d != nil {
		x.borrar.Texto, x.borrar.Inerte = x.tr("tile.delete"), x.nuevo
		if x.deFabrica() {
			x.borrar.Texto, x.borrar.Inerte = x.tr("pdf.fields.reset"), x.f.doc.Estilos().De(x.id) == nil
		}
		x.borrar.Refresh()
		x.d.Recolocar()
	}
}

func redondeado(v float64) float64 {
	n, _ := strconv.ParseFloat(numero(v, 1), 64)
	return n
}

// referencias llena las listas de en qué se basa y cuál va detrás: los de siempre y los propios que
// no cierran un ciclo.
func (x *dialogoEstilos) referencias(s *model.EstiloPropio) {
	x.bases, x.siguientes = []string{""}, []string{""}
	nombres, detras := []string{x.tr("style.normal")}, []string{x.tr("style.next.same")}
	if s.Tipo == model.DeParrafo {
		x.bases, nombres = nil, make([]string, 0, len(model.EstilosBase)+len(x.es))
		for _, id := range model.EstilosBase {
			x.bases, nombres = append(x.bases, id), append(nombres, x.nombreDeEstilo(id))
		}
		x.siguientes, detras = append(x.siguientes, x.bases...), append(detras, nombres...)
	}
	for _, e := range x.es {
		if e.Tipo != s.Tipo || e.ID == s.ID || model.EsDeSiempre(e.ID) {
			continue
		}
		if x.es.ValeDeBase(s.ID, e.ID) {
			x.bases, nombres = append(x.bases, e.ID), append(nombres, e.Nombre)
		}
		x.siguientes, detras = append(x.siguientes, e.ID), append(detras, e.Nombre)
	}
	x.base.Opciones, x.base.Elegida = nombres, max(slices.Index(x.bases, s.Base), 0)
	x.siguiente.Opciones, x.siguiente.Elegida = detras, max(slices.Index(x.siguientes, s.Siguiente), 0)
	x.base.Refresh()
	x.siguiente.Refresh()
}

// refrescar pone en los mandos lo que vale ahora cada cosa.
func (x *dialogoEstilos) refrescar() {
	familia, _, _ := strings.Cut(x.es.Valor(x.id, "font-family"), ",")
	familia = strings.Trim(strings.TrimSpace(familia), `"'`)
	x.fuente.Opciones = []editor.Opcion{{Valor: "", Rotulo: x.tr("style.fromBase")}}
	for _, n := range Fuentes {
		x.fuente.Opciones = append(x.fuente.Opciones, editor.Opcion{Valor: familiaCSS(n), Rotulo: n})
	}
	if familia != "" && !contiene(Fuentes, familia) {
		x.fuente.Opciones = append(x.fuente.Opciones, editor.Opcion{Valor: familiaCSS(familia), Rotulo: familia})
	}
	x.fuente.Valor = familiaCSS(familia)
	pt, _ := puntosDe(x.es.Valor(x.id, "font-size"))
	x.talla.Objects = []fyne.CanvasObject{editor.NuevoCampoTalla(x.tr("font.size"), redondeado(pt), x.c.Loc, func(pt float64) {
		x.poner("font-size", editor.Talla(pt))
	})}
	x.negrita.Activo, x.cursiva.Activo = x.lleva("font-weight", ""), x.lleva("font-style", "italic")
	x.subrayado.Activo = x.lleva("text-decoration", "underline")
	x.color.Color = strings.ToLower(x.es.Valor(x.id, "color"))
	x.interlineado.Opciones = nil
	alto := x.es.Valor(x.id, "line-height")
	for _, v := range Interlineados {
		x.interlineado.Opciones = append(x.interlineado.Opciones, editor.Opcion{Valor: numero(v, 2), Rotulo: i18n.FormatNumber(x.c.Loc, v)})
	}
	if !slices.ContainsFunc(x.interlineado.Opciones, func(o editor.Opcion) bool { return o.Valor == alto }) {
		x.interlineado.Opciones = append(x.interlineado.Opciones, editor.Opcion{Valor: alto, Rotulo: alto})
	}
	x.interlineado.Valor = alto
	for valor, b := range x.alinear {
		b.Activo = x.es.Valor(x.id, "text-align") == valor
		b.Refresh()
	}
	for _, o := range []fyne.CanvasObject{x.fuente, x.talla, x.negrita, x.cursiva, x.subrayado, x.color, x.interlineado} {
		o.Refresh()
	}
	x.repasar()
}

// repasar enseña el nombre con la letra del estilo y dice si se puede guardar: falta el nombre, o ya
// es el de otro.
func (x *dialogoEstilos) repasar() {
	if x.vista == nil || x.id == "" {
		return
	}
	nombre := model.NombreDeEstilo(x.nombre.Texto())
	x.vista.pintar(muestraDeNombre(nombre), letraDeEstiloPropio(x.es, x.id))
	repetido := !x.deFabrica() && slices.ContainsFunc(x.es, func(e model.EstiloPropio) bool { return e.ID != x.id && strings.EqualFold(e.Nombre, nombre) })
	if x.nombre.Invalida != repetido {
		x.nombre.Invalida = repetido
		x.nombre.Refresh()
	}
	if x.guardar != nil {
		x.guardar.Inerte = nombre == "" || repetido
		x.guardar.Refresh()
	}
}

func muestraDeNombre(nombre string) string {
	if nombre == "" {
		return "AaBbCc"
	}
	return nombre
}

func (x *dialogoEstilos) hacer() {
	x.repasar()
	if x.guardar.Inerte {
		if x.nombre.Invalida && x.c.Notificar != nil {
			x.c.Notificar(ui.AvisoPeligro, x.tr("sheet.msg.nameTaken"))
		}
		return
	}
	s := *x.actual()
	if x.deFabrica() {
		x.d.Cerrar()
		if s.CSS == "" { // no cambia nada del que trae el editor
			x.f.borrarEstilo(s.ID)
		} else {
			x.f.guardarEstilo(s, false, x.tomado)
		}
		return
	}
	s.Nombre = model.NombreDeEstilo(x.nombre.Texto())
	if x.nuevo {
		s.ID = x.f.doc.Estilos().NuevoID(s.Nombre)
	}
	x.d.Cerrar()
	x.f.guardarEstilo(s, x.nuevo, x.tomado)
}
