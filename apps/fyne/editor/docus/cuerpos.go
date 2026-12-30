// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"math"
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
)

// El cuerpo de cada herramienta que pide algo antes de actuar (`ribbon/docus/cuerpos.tsx`):
// enlace, marcadores, símbolos, ordenar y convertir tablas, numerar una lista, el número de
// página, el papel a medida y la autocorrección. La cinta los abre en un desplegable y la hoja
// del teléfono, en un diálogo: es el mismo formulario.

// fabricaCuerpo es un formulario de estos: `cerrar` recoge lo que lo contenga.
type fabricaCuerpo func(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject

// botonCuerpo es un botón de la cinta que abre uno en un desplegable.
func botonCuerpo(c *editor.Contexto, i iconos.Ed, clave string, cuerpo fabricaCuerpo) *editor.BotonCinta {
	return botonCuerpoDe(c, folioPuesto(c), i, clave, cuerpo)
}

func folioPuesto(c *editor.Contexto) *Folio {
	f, _ := c.Lienzo.(*Folio)
	return f
}

func botonCuerpoDe(c *editor.Contexto, f *Folio, i iconos.Ed, clave string, cuerpo fabricaCuerpo) *editor.BotonCinta {
	b := editor.NuevoBotonEmergente(i, c.Traducir(clave), func(cerrar func()) fyne.CanvasObject { return cuerpo(c, f, cerrar) })
	b.Inerte = c.SoloLectura || f == nil
	return b
}

// abrirCuerpo lo abre en un diálogo: es como sale en el teléfono.
func abrirCuerpo(c *editor.Contexto, f *Folio, clave string, cuerpo fabricaCuerpo) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(f)
	if lienzo == nil {
		return
	}
	var d *ui.Dialogo
	d = ui.NuevoDialogo(c.Traducir(clave), cuerpo(c, f, func() { d.Cerrar() }))
	d.RotuloCerrar = c.Traducir("ui.close")
	d.Mostrar(lienzo)
}

// AnchoCuerpo es el `w-64` de estos formularios.
var AnchoCuerpo = tema.Espacio(64)

// formulario apila sus filas al ancho de un cuerpo.
func formulario(filas ...fyne.CanvasObject) (fyne.CanvasObject, *fyne.Container) {
	col := container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...)
	return container.New(anchoFijo{AnchoCuerpo}, col), col
}

// rotulado es un campo con su rótulo encima, que es también su nombre accesible.
func rotulado(texto string, campo fyne.CanvasObject) fyne.CanvasObject {
	if e, ok := campo.(*ui.Entrada); ok {
		e.Rotulo = texto
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, ui.NuevoRotulo(texto, tema.TextoXS, ui.Medio, "text-muted"), campo)
}

// campoCuerpo es un campo de texto con su valor, que avisa al escribir y manda con Intro.
func campoCuerpo(marca, valor string, alCambiar func(string), alEnviar func()) *ui.Entrada {
	e := ui.NuevaEntrada(marca)
	if !ui.EsTactil() {
		e.Con(ui.CampoSM)
	}
	e.PonerTexto(valor)
	e.AlCambiar(alCambiar)
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if alEnviar == nil || (k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter) {
			return false
		}
		alEnviar()
		return true
	}
	return e
}

// enfocarCampo le da el foco en cuanto está en su ventana: sin él, lo tecleado seguiría yendo
// al documento.
func enfocarCampo(e *ui.Entrada) {
	fyne.Do(func() {
		if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil {
			c.Focus(e)
		}
	})
}

// filaDeAccion es una acción escrita, a todo lo ancho.
func filaDeAccion(texto string, fn func()) *ui.Boton {
	b := ui.NuevoBoton(texto, fn).Con(ui.Fantasma, ui.TallaSM)
	b.AlInicio = true
	return b
}

// fichaElegible es un `<button aria-pressed>` de estos formularios.
func fichaElegible(texto string, puesta bool, fn func()) *editor.BotonPequeno {
	b := editor.NuevoBotonPequeno(texto, fn)
	b.Opcion, b.Pulsado, b.Alto = true, puesta, ui.SueloTactil(tema.Espacio(8))
	return b
}

// rejilla reparte las piezas en filas de `cols`.
func rejilla[P fyne.CanvasObject](cols int, piezas ...P) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, 0, len(piezas)/cols+1)
	for i := 0; i < len(piezas); i += cols {
		fila := make([]fyne.CanvasObject, cols)
		for k := range fila {
			fila[k] = container.NewWithoutLayout()
			if i+k < len(piezas) {
				fila[k] = piezas[i+k]
			}
		}
		filas = append(filas, container.New(repartoIgual{hueco: tema.Espacio(1)}, fila...))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)
}

func rayaDeCuerpo() fyne.CanvasObject {
	r := canvas.NewRectangle(tema.Color("border", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	r.SetMinSize(fyne.NewSize(0, tema.Borde))
	return r
}

func notaDeCuerpo(texto string) fyne.CanvasObject {
	return ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(AnchoCuerpo)
}

// casillaDe es una casilla que recuerda ella misma si está marcada.
func casillaDe(texto string, marcada bool, fn func(bool)) *ui.Eleccion {
	var e *ui.Eleccion
	e = ui.NuevaCasilla(texto, func(v bool) {
		e.Marcada = v
		e.Refresh()
		fn(v)
	})
	e.Marcada, e.Escalon, e.AnchoEtiqueta = marcada, tema.TextoSM, AnchoCuerpo-ui.LadoEleccion-ui.HuecoEleccion
	return e
}

// botonAspa quita una fila de una lista.
func botonAspa(rotulo string, fn func()) *ui.BotonIcono {
	b := ui.NuevoBotonIcono(iconos.Cerrar, rotulo, fn)
	b.Lado, b.TamIcono = ui.SueloTactil(ui.LadoIconoSM), 16
	return b
}

// listaDeCuerpo es una lista que se desplaza pasado un alto.
func listaDeCuerpo(filas []fyne.CanvasObject, tope float32) fyne.CanvasObject {
	col := container.New(ui.Columna{}, filas...)
	s := container.NewVScroll(col)
	s.SetMinSize(fyne.NewSize(0, min(col.MinSize().Height, tope)))
	return s
}

// ---- el enlace ----

// cuerpoEnlace pone un enlace o, con el cursor en uno, lo cambia, lo abre o lo quita. El
// destino puede ser una dirección o un punto del propio documento.
func cuerpoEnlace(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	href, texto := "", f.textoSeleccionado()
	_, _, previo, hay := f.edicion(f.cur.b).Enlace(f.anc.antesDe(f.cur).p)
	if hay {
		href = previo
	}
	lugares := f.doc.Destinos()
	var url, visible *ui.Entrada
	var guardar *ui.Boton
	enviar := func() {
		destino := editor.NormalizarEnlace(href)
		if destino == "" {
			return
		}
		cerrar()
		if hay {
			c.Mandar(editor.EditarEnlace, destino)
			return
		}
		if texto = strings.TrimSpace(texto); texto == "" {
			texto = destino
		}
		c.Mandar(editor.InsertarEnlace, destino+"\n"+texto)
	}
	url = campoCuerpo(c.Traducir("insert.link.urlExample"), href, func(s string) {
		href = s
		guardar.Inerte = strings.TrimSpace(s) == ""
		guardar.Refresh()
	}, enviar)
	clave := "insert.link.insert"
	if hay {
		clave = "action.save"
	}
	guardar = ui.NuevoBoton(c.Traducir(clave), enviar).Con(ui.Primario, ui.TallaSM)
	guardar.Inerte = href == ""
	filas := []fyne.CanvasObject{rotulado("URL", url)}
	if len(lugares) > 0 {
		opciones := append(make([]editor.Opcion, 0, 1+len(lugares)), editor.Opcion{Valor: "-1", Rotulo: "—"})
		elegido := "-1"
		for i, d := range lugares {
			rotulo := "# " + d.ID
			if d.Nivel > 0 {
				rotulo = strings.Repeat("\u2003", d.Nivel-1) + d.Texto
			}
			opciones = append(opciones, editor.Opcion{Valor: strconv.Itoa(i), Rotulo: rotulo})
			if elegido == "-1" && d.ID != "" && href == "#"+d.ID {
				elegido = strconv.Itoa(i)
			}
		}
		filas = append(filas, rotulado(c.Traducir("link.place"),
			editor.NuevoSelectorCinta(c.Traducir("link.place"), AnchoCuerpo, opciones, elegido, func(v string) {
				i, _ := strconv.Atoi(v)
				if i < 0 {
					return
				}
				url.PonerTexto("#" + f.fijarDestino(lugares[i]))
				if visible != nil && strings.TrimSpace(texto) == "" {
					visible.PonerTexto(lugares[i].Texto)
				}
			})))
	}
	if !hay {
		visible = campoCuerpo(c.Traducir("insert.visibleText"), texto, func(s string) { texto = s }, enviar)
		filas = append(filas, rotulado(c.Traducir("insert.link.text"), visible))
	}
	filas = append(filas, guardar)
	if hay {
		filas = append(filas, rayaDeCuerpo(), container.New(ui.Columna{},
			filaDeAccion(c.Traducir("link.open"), func() { cerrar(); f.abrirDestino(previo) }),
			filaDeAccion(c.Traducir("link.remove"), func() { cerrar(); c.Mandar(editor.QuitarEnlace, "") })))
	}
	enfocarCampo(url)
	o, _ := formulario(filas...)
	return o
}

// antesDe es el que va primero de los dos.
func (p punto) antesDe(q punto) punto {
	if q.antes(p) {
		return q
	}
	return p
}

// fijarDestino da su ancla a un título que aún no la tenía, como cuando se hace el índice.
func (f *Folio) fijarDestino(d rico.Destino) string {
	if d.ID != "" {
		return d.ID
	}
	id := ""
	f.probar(func() bool { id = f.doc.Fijar(d); return true })
	return id
}

// ---- los marcadores ----

func cuerpoMarcadores(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	nombre := ""
	var campo *ui.Entrada
	var anadir *ui.Boton
	var pintar func()
	lista := container.New(ui.Columna{})
	valido := func() (string, bool) {
		id, vale := rico.NombreDeMarcador(nombre)
		return id, vale && !slices.ContainsFunc(f.doc.Marcadores(), func(d rico.Destino) bool { return d.ID == id })
	}
	enviar := func() {
		id, vale := valido()
		if !vale {
			return
		}
		c.Mandar(editor.PonerMarcador, id)
		campo.PonerTexto("")
		pintar()
	}
	campo = campoCuerpo("", "", func(s string) {
		if rs := []rune(s); len(rs) > 40 {
			campo.PonerTexto(string(rs[:40]))
			return
		}
		nombre = s
		_, vale := valido()
		anadir.Inerte = !vale
		anadir.Refresh()
	}, enviar)
	anadir = ui.NuevoBoton(c.Traducir("bookmark.add"), enviar).Con(ui.Primario, ui.TallaSM)
	anadir.Inerte = true
	pintar = func() {
		puestos := f.doc.Marcadores()
		if len(puestos) == 0 {
			lista.Objects = []fyne.CanvasObject{notaDeCuerpo(c.Traducir("bookmark.empty"))}
			lista.Refresh()
			return
		}
		filas := make([]fyne.CanvasObject, 0, len(puestos))
		for _, m := range puestos {
			ir := filaDeAccion(m.ID, func() {
				cerrar()
				f.abrirDestino("#" + m.ID)
			})
			quitar := botonAspa(c.Traducir("bib.source.delete", i18n.Vars{"name": m.ID}), func() {
				c.Mandar(editor.QuitarMarcador, m.ID)
				pintar()
			})
			filas = append(filas, container.New(filaElastica{}, ir, quitar))
		}
		lista.Objects = []fyne.CanvasObject{listaDeCuerpo(filas, tema.Espacio(48))}
		lista.Refresh()
	}
	pintar()
	enfocarCampo(campo)
	o, _ := formulario(rotulado(c.Traducir("common.name"), campo), notaDeCuerpo(c.Traducir("bookmark.hint")),
		anadir, rayaDeCuerpo(), lista)
	return o
}

// filaElastica es `flex items-center`: el primero crece y los demás van a su ancho.
type filaElastica struct{}

func (filaElastica) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var t fyne.Size
	for i, o := range objs {
		m := o.MinSize()
		if i > 0 {
			t.Width += m.Width
		}
		t.Height = max(t.Height, m.Height)
	}
	return t
}

func (filaElastica) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	x := t.Width
	for i := len(objs) - 1; i > 0; i-- {
		m := objs[i].MinSize()
		x -= m.Width
		objs[i].Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		objs[i].Resize(m)
	}
	h := min(objs[0].MinSize().Height, t.Height)
	objs[0].Move(fyne.NewPos(0, (t.Height-h)/2))
	objs[0].Resize(fyne.NewSize(max(x, 0), h))
}

// ---- el aspecto del texto ----

// espaciadosDeLetras son los que se ofrecen, en px: de apretado a muy suelto.
var espaciadosDeLetras = []float64{-1, -0.5, 0, 0.5, 1, 2, 3}

// cuerpoAspecto son las versalitas, las mayúsculas y el espaciado entre caracteres.
func cuerpoAspecto(c *editor.Contexto, f *Folio, _ func()) fyne.CanvasObject {
	a, b := f.orden()
	if a.b != b.b {
		b = punto{a.b, f.largo(a.b)}
	}
	est := f.edicion(a.b).Formato(a.p, b.p)
	actual := float64(est.Espaciado)
	valores := slices.Clone(espaciadosDeLetras)
	if !slices.Contains(valores, actual) {
		valores = append(valores, actual)
		slices.Sort(valores)
	}
	opciones := make([]editor.Opcion, len(valores))
	for i, v := range valores {
		rotulo := c.Traducir("style.normal")
		if v != 0 {
			rotulo = i18n.FormatNumber(c.Loc, v) + " px"
			if v > 0 {
				rotulo = "+" + rotulo
			}
		}
		opciones[i] = editor.Opcion{Valor: strconv.FormatFloat(v, 'f', -1, 64), Rotulo: rotulo}
	}
	o, _ := formulario(
		casillaDe(c.Traducir("format.smallCaps"), est.Versalitas, func(bool) { c.Mandar(editor.Versalitas, "") }),
		casillaDe(c.Traducir("format.allCaps"), est.Mayusculas, func(bool) { c.Mandar(editor.TodoMayusculas, "") }),
		rotulado(c.Traducir("format.letterSpacing"),
			editor.NuevoSelectorCinta(c.Traducir("format.letterSpacing"), AnchoCuerpo, opciones,
				strconv.FormatFloat(actual, 'f', -1, 64), func(v string) { c.Mandar(editor.EspaciadoLetras, v) })),
	)
	return o
}

// ---- el borde y el sombreado del párrafo ----

// ladosDeBorde son los cuatro, en el orden en que se ofrecen.
var ladosDeBorde = []struct{ valor, clave string }{
	{"top", "chart.legend.top"},
	{"bottom", "chart.legend.bottom"},
	{"left", "image.align.left"},
	{"right", "image.align.right"},
}

func cuerpoBordeParrafo(c *editor.Contexto, f *Folio, _ func()) fyne.CanvasObject {
	o, col := formulario()
	mandosDeBorde(c, f, col)()
	return o
}

// mandosDeBorde los pone en esa columna cada vez que se llama a lo que devuelve: el panel
// «Ajustes» los tiene abiertos mientras el cursor cambia de párrafo.
func mandosDeBorde(c *editor.Contexto, f *Folio, col *fyne.Container) (pintar func()) {
	pintar = func() {
		b, hayParrafo := f.bloqueAjustes()
		caja := b.Base.Caja
		puestos := 0
		fichas := make([]*editor.BotonPequeno, 0, len(ladosDeBorde)+2)
		mandar := func(v string) func() {
			return func() { c.Mandar(editor.BordeParrafo, v); pintar() }
		}
		for _, l := range ladosDeBorde {
			hay := caja.Bordes[slices.Index(rico.LadosDeCaja[:], l.valor)].Grosor > 0
			if hay {
				puestos++
			}
			fichas = append(fichas, fichaElegible(c.Traducir(l.clave), hay, mandar(l.valor)))
		}
		ninguno := fichaElegible(c.Traducir("sheet.borders.none"), false, mandar("none"))
		ninguno.Inerte = puestos == 0
		fichas = append(fichas, fichaElegible(c.Traducir("sheet.borders.all"), puestos == 4, mandar("box")), ninguno)
		fondo := "transparent"
		if caja.Fondo.A > 0 {
			fondo = hexDe(caja.Fondo)
		}
		muestra := editor.NuevaMuestraCinta(c, iconos.EdResaltado, c.Traducir("paragraph.shading"), fondo, editor.PaletaResaltado,
			func(v string) { c.Mandar(editor.SombreadoParrafo, v) })
		if c.SoloLectura || !hayParrafo {
			muestra.Inerte = true
			for _, x := range fichas {
				x.Inerte = true
			}
		}
		col.Objects = []fyne.CanvasObject{rejilla(2, fichas...), filaAjuste(c.Traducir("paragraph.shading"), muestra)}
		col.Refresh()
	}
	return pintar
}

// ---- los símbolos ----

// cuerpoSimbolos es el selector de caracteres: se busca por el nombre, por el propio carácter
// o por su código, e Intro pone el primero.
func cuerpoSimbolos(c *editor.Contexto, _ *Folio, cerrar func()) fyne.CanvasObject {
	tr := func(k string) string { return c.Traducir(k) }
	casan := editor.BuscarCaracteres("", tr)
	poner := func(x editor.Caracter) { cerrar(); c.Mandar(editor.InsertarTexto, x.C) }
	lista := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	desplaza := container.NewVScroll(lista)
	desplaza.SetMinSize(fyne.NewSize(0, tema.Espacio(64)))
	pintar := func() {
		var filas []fyne.CanvasObject
		for i := 0; i < len(casan); {
			g := casan[i].Grupo
			var fichas []fyne.CanvasObject
			for ; i < len(casan) && casan[i].Grupo == g; i++ {
				x := casan[i]
				fichas = append(fichas, botonDeCaracter(c, x, func() { poner(x) }))
			}
			var reparto fyne.Layout = editor.Envuelta{Ancho: AnchoCuerpo}
			if g == "espacios" {
				reparto = ui.Columna{}
			}
			filas = append(filas, ui.NuevoRotulo(c.Traducir("chars.group."+g), tema.TextoXS, ui.Medio, "text-muted"),
				container.New(reparto, fichas...))
		}
		if len(filas) == 0 {
			filas = []fyne.CanvasObject{notaDeCuerpo(c.Traducir("chars.empty"))}
		}
		lista.Objects = filas
		lista.Refresh()
		desplaza.ScrollToTop()
	}
	pintar()
	campo := campoCuerpo(c.Traducir("chars.search"), "", func(s string) {
		casan = editor.BuscarCaracteres(s, tr)
		pintar()
	}, func() {
		if len(casan) > 0 {
			poner(casan[0])
		}
	})
	campo.Rotulo = c.Traducir("chars.search")
	enfocarCampo(campo)
	o, _ := formulario(campo, desplaza)
	return o
}

// botonDeCaracter enseña el carácter; el que no se ve va con una muestra y su nombre.
func botonDeCaracter(c *editor.Contexto, x editor.Caracter, fn func()) fyne.CanvasObject {
	nombre := x.C
	if x.Nombre != "" {
		nombre = c.Traducir(x.Nombre)
		b := filaDeAccion(x.Muestra+"  "+nombre, fn)
		b.Rotulo = c.Traducir("insert.shape", i18n.Vars{"shape": nombre}) + " · " + x.Codigo()
		return b
	}
	b := ui.NuevoBoton(x.C, fn).Con(ui.Fantasma, ui.TallaSM)
	// Ocho por fila con el ratón y cinco con el dedo.
	b.Ancho = ui.SueloTactil((AnchoCuerpo - 1) / 8)
	b.Rotulo = c.Traducir("insert.shape", i18n.Vars{"shape": nombre}) + " · " + x.Codigo()
	return b
}

// ---- ordenar y convertir tablas ----

func cuerpoOrdenarTabla(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	celda := f.bloques[f.cur.b].Celda
	if celda == nil || celda.Tabla.Combinadas() {
		o, _ := formulario(notaDeCuerpo(c.Traducir("table.sort.merged")))
		return o
	}
	tipo, cabecera := "auto", celda.Tabla.ConCabecera()
	ordenar := func(sentido string) func() {
		return func() {
			con := "0"
			if cabecera {
				con = "1"
			}
			cerrar()
			c.Mandar(editor.TablaOrdenar, sentido+":"+tipo+":"+con)
		}
	}
	opciones := []editor.Opcion{
		{Valor: "auto", Rotulo: c.Traducir("chart.series.auto")},
		{Valor: "texto", Rotulo: c.Traducir("query.type.text")},
		{Valor: "numero", Rotulo: c.Traducir("query.type.number")},
		{Valor: "fecha", Rotulo: c.Traducir("query.type.date")},
	}
	o, _ := formulario(
		rotulado(c.Traducir("table.sort.kind"),
			editor.NuevoSelectorCinta(c.Traducir("table.sort.kind"), AnchoCuerpo, opciones, tipo, func(v string) { tipo = v })),
		casillaDe(c.Traducir("table.header"), cabecera, func(v bool) { cabecera = v }),
		ui.NuevoBoton(c.Traducir("query.sort.asc"), ordenar("asc")).Con(ui.Secundario, ui.TallaSM),
		ui.NuevoBoton(c.Traducir("query.sort.desc"), ordenar("desc")).Con(ui.Secundario, ui.TallaSM),
	)
	return o
}

// cuerpoConvertir es el separador de «Convertir»: elegirlo ES convertir.
func cuerpoConvertir(orden editor.Comando) fabricaCuerpo {
	return func(c *editor.Contexto, _ *Folio, cerrar func()) fyne.CanvasObject {
		type opcion struct{ valor, clave string }
		ops := []opcion{
			{rico.Separadores["tab"], "data.delim.tab"},
			{rico.Separadores["puntoYComa"], "data.delim.semicolon"},
			{rico.Separadores["coma"], "data.delim.comma"},
			{rico.Separadores["barra"], "table.separator.pipe"},
		}
		if orden == editor.TextoATabla {
			ops = append([]opcion{{"auto", "chart.series.auto"}}, ops...)
		} else {
			ops = append(ops, opcion{rico.EnParrafos, "wordcount.paragraphs"})
		}
		filas := make([]fyne.CanvasObject, len(ops))
		for i, o := range ops {
			filas[i] = filaDeAccion(c.Traducir(o.clave), func() { cerrar(); c.Mandar(orden, o.valor) })
		}
		o, _ := formulario(ui.NuevoRotulo(c.Traducir("table.separator"), tema.TextoXS, ui.Medio, "text-muted"),
			container.New(ui.Columna{}, filas...))
		return o
	}
}

// ---- la numeración de una lista ----

// enteroDe lee un número entero, de `desde` a 9999.
func enteroDe(s string, desde int) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n, err == nil && n >= desde && n <= 9999
}

func cuerpoLista(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	estilo, numero, numerada := f.bloques[f.cur.b].Numeracion()
	fichas := make([]fyne.CanvasObject, 0, len(rico.EstilosDeLista()))
	for _, id := range rico.EstilosDeLista() {
		muestra := rico.RotuloDeLista(1, id) + " " + rico.RotuloDeLista(2, id)
		fichas = append(fichas, fichaElegible(muestra, numerada && estilo == id, func() { cerrar(); c.Mandar(editor.EstiloLista, id) }))
	}
	filas := []fyne.CanvasObject{rejilla(3, fichas...)}
	if numerada {
		desde := strconv.Itoa(numero)
		mandar := func(v string) { cerrar(); c.Mandar(editor.ComienzoLista, v) }
		var campo *ui.Entrada
		aplicar := func() {
			if _, vale := enteroDe(desde, 1); vale {
				mandar(strings.TrimSpace(desde))
			}
		}
		campo = campoCuerpo("", desde, func(s string) {
			desde = s
			_, vale := enteroDe(s, 1)
			campo.Invalida = !vale
			campo.Refresh()
		}, aplicar)
		filas = append(filas, rayaDeCuerpo(), rotulado(c.Traducir("list.startAt"), campo),
			ui.NuevoBoton(c.Traducir("action.apply"), aplicar).Con(ui.Secundario, ui.TallaSM),
			container.New(ui.Columna{},
				filaDeAccion(c.Traducir("list.restart"), func() { mandar("1") }),
				filaDeAccion(c.Traducir("list.continue"), func() { mandar("continue") })))
	}
	o, _ := formulario(filas...)
	return o
}

// ---- el número de página ----

func apagar(e *ui.Entrada, si bool) {
	if si {
		e.Disable()
		return
	}
	e.Enable()
}

func cuerpoNumeroPagina(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	actual, hay := f.doc.FormatoDePagina()
	// La sección que no es la primera tiene su formato, y su cuenta puede seguir la de la anterior.
	i := f.seccionDelCursor()
	sigue := false
	if i > 0 {
		s := &f.secciones[i]
		if s.ConNumero() {
			actual.Formato = s.Formato()
		}
		if sigue = s.Desde == nil; sigue {
			actual.Desde = 1
		} else {
			actual.Desde = *s.Desde
		}
	}
	formato, desde := actual.Formato, strconv.Itoa(actual.Desde)
	fichas := make([]*editor.BotonPequeno, len(rico.FormatosPagina))
	for i, id := range rico.FormatosPagina {
		m := rico.FormatoPagina{Formato: id, Desde: 1}
		fichas[i] = fichaElegible(m.Escrito(1)+", "+m.Escrito(2)+", "+m.Escrito(3), formato == id, func() {
			formato = id
			for k, x := range fichas {
				x.Pulsado = rico.FormatosPagina[k] == id
				x.Refresh()
			}
		})
	}
	var campo *ui.Entrada
	var boton *ui.Boton
	aplicar := func() {
		n, vale := enteroDe(desde, 0)
		if !vale && !sigue {
			return
		}
		cerrar()
		if !hay { // sin número en el documento, se pone uno en el cursor y se le da el formato
			c.Mandar(editor.InsertarNumeroPagina, c.Traducir("status.pageOf"))
		}
		if sigue {
			c.Mandar(editor.FormatoNumeroPagina, formato+" sigue")
			return
		}
		c.Mandar(editor.FormatoNumeroPagina, formato+" "+strconv.Itoa(n))
	}
	revisar := func() {
		_, vale := enteroDe(desde, 0)
		campo.Invalida, boton.Inerte = !vale && !sigue, !vale && !sigue
		apagar(campo, sigue)
		campo.Refresh()
		boton.Refresh()
	}
	campo = campoCuerpo("", desde, func(s string) {
		desde = s
		revisar()
	}, aplicar)
	apagar(campo, sigue)
	clave := "action.insert"
	if hay {
		clave = "action.apply"
	}
	boton = ui.NuevoBoton(c.Traducir(clave), aplicar).Con(ui.Primario, ui.TallaSM)
	filas := []fyne.CanvasObject{rejilla(2, fichas...)}
	if i > 0 {
		filas = append(filas, casillaDe(c.Traducir("list.continue"), sigue, func(v bool) {
			sigue = v
			revisar()
		}))
	}
	o, _ := formulario(append(filas, rotulado(c.Traducir("list.startAt"), campo), boton)...)
	return o
}

// ---- el salto de sección ----

// cuerpoSaltoDeSeccion es dónde empieza la sección nueva, que se abre en el cursor.
func cuerpoSaltoDeSeccion(c *editor.Contexto, _ *Folio, cerrar func()) fyne.CanvasObject {
	saltos := [][2]string{{"pagina", "layout.sectionBreak.next"}, {"impar", "layout.sectionBreak.odd"}, {"par", "layout.sectionBreak.even"}}
	filas := make([]fyne.CanvasObject, 0, len(saltos))
	for _, s := range saltos {
		filas = append(filas, filaDeAccion(c.Traducir(s[1]), func() {
			cerrar()
			c.Mandar(editor.SaltoDeSeccion, s[0])
		}))
	}
	o, _ := formulario(container.New(ui.Columna{}, filas...))
	return o
}

// cuerpoSeccionMovil es el del teléfono: lleva además los tres interruptores de los encabezados, que
// en la cinta están en Insertar.
func cuerpoSeccionMovil(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	e := f.estadoDeSeccion()
	filas := []fyne.CanvasObject{cuerpoSaltoDeSeccion(c, f, cerrar), rayaDeCuerpo()}
	poner := func(clave string, puesta bool, orden editor.Comando) {
		filas = append(filas, casillaDe(c.Traducir(clave), puesta, func(bool) { c.Mandar(orden, "") }))
	}
	poner("insert.differentFirstPage", e.primera, editor.PrimeraPaginaDistinta)
	poner("sheet.hf.evenDiff", e.pares, editor.PaginasParesDistintas)
	if e.i > 0 {
		poner("insert.linkHeaders", e.vinculada, editor.VincularAlAnterior)
	}
	o, _ := formulario(filas...)
	return o
}

// ---- el papel y los márgenes a medida ----

// Los topes de `PAPEL_MM`, y lo que tiene que quedar para escribir a lo ancho y a lo alto.
const (
	papelMinimo, papelMaximo = 50, 600
	escribirMinimo           = 20
	pxPorMM                  = 96 / 25.4
)

// enMilimetros: un A4 de 794 px son 210 mm, no 210,1; lo que se mide en medias pulgadas sí
// lleva decimal.
func enMilimetros(px float64) float64 {
	entero := math.Round(px / pxPorMM)
	if math.Mod(px, 48) != 0 && math.Abs(entero*pxPorMM-px) < 0.5 {
		return entero
	}
	return math.Round(px/pxPorMM*10) / 10
}

func cuerpoPapel(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	p := f.Pagina()
	m := p.margenes()
	ancho, alto := p.medidas()
	var campos [6]*ui.Entrada
	var boton *ui.Boton
	var textos [6]string
	for i, px := range []float32{ancho, alto, m[0], m[1], m[2], m[3]} {
		textos[i] = i18n.FormatNumber(c.Loc, enMilimetros(float64(px)))
		textos[i] = strings.NewReplacer("\u00a0", "", "\u202f", "").Replace(textos[i])
	}
	leer := func() (n [6]float64, papel, cabe bool) {
		for i, s := range textos {
			v, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
			if err != nil {
				v = -1
			}
			n[i] = v
		}
		papel = min(n[0], n[1]) >= papelMinimo && max(n[0], n[1]) <= papelMaximo
		cabe = min(n[2], n[3], n[4], n[5]) >= 0 && n[5]+n[3] <= n[0]-escribirMinimo && n[2]+n[4] <= n[1]-escribirMinimo
		return n, papel, cabe
	}
	aplicar := func() {
		n, papel, cabe := leer()
		if !papel || !cabe {
			return
		}
		cerrar()
		px := func(mm float64) float32 { return float32(math.Round(mm*pxPorMM*100) / 100) }
		np := f.Pagina()
		np.Tamano, np.Ancho, np.Alto, np.Apaisada = "", px(n[0]), px(n[1]), n[0] > n[1]
		np.Margenes = [4]float32{px(n[2]), px(n[3]), px(n[4]), px(n[5])}
		np.Margen = np.Margenes[0]
		f.GuardarPagina(np)
		if c.Refrescar != nil {
			c.Refrescar()
		}
	}
	campo := func(i int, clave string) fyne.CanvasObject {
		campos[i] = campoCuerpo("", textos[i], func(s string) {
			textos[i] = s
			_, papel, cabe := leer()
			for k, e := range campos {
				if e == nil {
					return
				}
				e.Invalida = (k < 2 && !papel) || (k >= 2 && !cabe)
				e.Refresh()
			}
			boton.Inerte = !papel || !cabe
			boton.Refresh()
		}, aplicar)
		return rotulado(c.Traducir(clave)+" (mm)", campos[i])
	}
	boton = ui.NuevoBoton(c.Traducir("action.apply"), aplicar).Con(ui.Primario, ui.TallaSM)
	o, _ := formulario(
		rejilla(2, campo(0, "slides.size.width"), campo(1, "slides.size.height")),
		ui.NuevoRotulo(c.Traducir("layout.margins"), tema.TextoXS, ui.Medio, "text-muted"),
		rejilla(2, campo(2, "chart.legend.top"), campo(3, "image.align.right"),
			campo(4, "chart.legend.bottom"), campo(5, "image.align.left")),
		boton,
	)
	return o
}

// ---- la autocorrección ----

// CuerpoAutocorreccion es [editor.LienzoDeDocumento].
func (f *Folio) CuerpoAutocorreccion(cerrar func()) fyne.CanvasObject {
	return cuerpoAutocorreccion(f.ctx, f, cerrar)
}

func cuerpoAutocorreccion(c *editor.Contexto, _ *Folio, _ func()) fyne.CanvasObject {
	pref := PreferenciaAutocorreccion()
	fijar := func() { GuardarAutocorreccion(pref) }
	var hijas []*ui.Eleccion
	ver := func() {
		for _, h := range hijas {
			if pref.Activa {
				h.Enable()
			} else {
				h.Disable()
			}
		}
	}
	hija := func(clave string, donde *bool) fyne.CanvasObject {
		e := casillaDe(c.Traducir(clave), *donde, func(v bool) { *donde = v; fijar() })
		e.AnchoEtiqueta -= tema.Espacio(6)
		hijas = append(hijas, e)
		return container.New(sangrado{tema.Espacio(6)}, e)
	}
	var de, a string
	var campoDe, campoA *ui.Entrada
	var anadir *ui.Boton
	var pintar func()
	lista := container.New(ui.Columna{})
	enviar := func() {
		clave, por := strings.TrimSpace(de), strings.TrimSpace(a)
		if clave == "" || por == "" {
			return
		}
		if len(pref.Lista) >= TopeDeLista {
			if c.Notificar != nil {
				c.Notificar(ui.AvisoAdvertencia, c.Traducir("autocorrect.full", i18n.Vars{"n": TopeDeLista}))
			}
			return
		}
		resto := slices.DeleteFunc(slices.Clone(pref.Lista), func(x [2]string) bool { return x[0] == clave })
		pref.Lista = append([][2]string{{clave, por}}, resto...)
		fijar()
		campoDe.PonerTexto("")
		campoA.PonerTexto("")
		pintar()
	}
	alEscribir := func(donde *string) func(string) {
		return func(s string) {
			*donde = s
			anadir.Inerte = strings.TrimSpace(de) == "" || strings.TrimSpace(a) == ""
			anadir.Refresh()
		}
	}
	campoDe, campoA = campoCuerpo("", "", alEscribir(&de), enviar), campoCuerpo("", "", alEscribir(&a), enviar)
	anadir = ui.NuevoBoton(c.Traducir("action.add"), enviar).Con(ui.Secundario, ui.TallaSM)
	anadir.Inerte = true
	pintar = func() {
		filas := make([]fyne.CanvasObject, 0, len(pref.Lista))
		for _, par := range pref.Lista {
			quitar := botonAspa(c.Traducir("bib.source.delete", i18n.Vars{"name": par[0]}), func() {
				pref.Lista = slices.DeleteFunc(slices.Clone(pref.Lista), func(x [2]string) bool { return x[0] == par[0] })
				fijar()
				pintar()
			})
			filas = append(filas, container.New(filaElastica{}, textoCortado(par[0]+"  →  "+par[1]), quitar))
		}
		lista.Objects = nil
		if len(filas) > 0 {
			lista.Objects = []fyne.CanvasObject{listaDeCuerpo(filas, tema.Espacio(40))}
		}
		lista.Refresh()
	}
	pintar()
	o, _ := formulario(
		casillaDe(c.Traducir("autocorrect.enabled"), pref.Activa, func(v bool) { pref.Activa = v; fijar(); ver() }),
		hija("autocorrect.quotes", &pref.Comillas), hija("autocorrect.signs", &pref.Signos), hija("autocorrect.capital", &pref.Mayuscula),
		rayaDeCuerpo(), ui.NuevoRotulo(c.Traducir("autocorrect.list"), tema.TextoXS, ui.Medio, "text-muted"),
		rejilla(2, rotulado(c.Traducir("autocorrect.from"), campoDe), rotulado(c.Traducir("find.replace.label"), campoA)),
		anadir, lista,
	)
	ver()
	return o
}

func textoCortado(s string) fyne.CanvasObject {
	r := ui.NuevoRotulo(s, tema.TextoSM, ui.Normal, "text")
	r.Truncar = true
	return r
}

// sangrado es el `pl-6` de lo que depende de la casilla de arriba.
type sangrado struct{ x float32 }

func (s sangrado) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return objs[0].MinSize().Add(fyne.NewSize(s.x, 0))
}

func (s sangrado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(s.x, 0))
	objs[0].Resize(fyne.NewSize(t.Width-s.x, t.Height))
}
