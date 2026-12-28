// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # «Organizar páginas…» de un PDF
//
// Es `OrganizePdfDialog` de FileBrowser.tsx, con PdfPageOrder.tsx dentro y el puente que
// allí hace el BFF (pages/api/pdf-inspect.ts y pdf-pages.ts): quedarse con unas páginas,
// cambiarlas de orden, quitarlas o girarlas, y numerar, poner marca de agua, encabezado o
// pie. El resultado es un fichero NUEVO junto al original, que no se toca.

const (
	// maxPaginasALaVista es el tope del índice de la web: de más páginas no se hacen filas;
	// se escriben en el campo.
	maxPaginasALaVista = 500
	// altoListaPDF es el `max-h-56` de las dos listas.
	altoListaPDF float32 = 56 * 0.25 * tema.Rem
)

// girosPDF son los grados de «Giro», en el orden del selector.
var girosPDF = []int{90, 180, 270}

type dialogoOrganizar struct {
	p     *Pantalla
	el    Elemento
	d     *ui.Dialogo
	ancho float32

	op string
	// datos es el PDF, bajado al abrir para leer su índice y reutilizado al crear.
	datos   []byte
	paginas []api.PDFPagina
	total   int
	// leido es que ya se sabe cómo ha ido la lectura; sinIndice, que no se han podido
	// listar las páginas: queda el campo de texto.
	leido, sinIndice bool
	dejarDeLeer      context.CancelFunc

	radios                            []*ui.Eleccion
	escritas, texto, desde, digitos   *ui.Entrada
	giro                              *ui.Selector
	elegibles                         []*filaPDF
	ninguna                           *ui.Boton
	orden                             *listaOrdenPDF
	operaciones, campos, reordenables *fyne.Container
	previa                            *fyne.Container
	resultado                         string
	cancelar, crear                   *ui.Boton
}

// puedeOrganizar: solo en un PDF de Drive, con el cliente que lo procesa. Ofrecerlo en
// cualquier fichero llevaría a un error después de rellenar el formulario.
func (p *Pantalla) puedeOrganizar(el Elemento, sinRed bool) bool {
	return !sinRed && p.pdf != nil && p.svc != nil && !el.Carpeta && el.ID != "" && Extension(el.Nombre) == "pdf"
}

// pedirOrganizar abre el diálogo y se pone a leer el documento. Se llama en la rutina de
// la interfaz.
func (p *Pantalla) pedirOrganizar(el Elemento) *dialogoOrganizar {
	if p.win == nil || p.pdf == nil {
		return nil
	}
	el.Padre = p.padreDe(el)
	o := p.dialogoOrganizar(el)
	o.d.Mostrar(p.win.Canvas())
	o.leer()
	return o
}

func (p *Pantalla) dialogoOrganizar(el Elemento) *dialogoOrganizar {
	t := func(k string) string { return p.tr.T(k, nil) }
	o := &dialogoOrganizar{
		p: p, el: el, op: operacionesPDF[0], ancho: AnchoCuerpoDialogo(ui.DialogoMD, p.explor.Ventana),
		operaciones: container.New(ui.Columna{Hueco: tema.Espacio(2)}),
		campos:      container.New(ui.Columna{Hueco: tema.Espacio(4)}), reordenables: container.NewStack(),
		previa: container.NewStack(),
	}
	campo := func(ejemplo string) *ui.Entrada {
		e := ui.NuevaEntrada(ejemplo)
		e.AlCambiar(func(string) { o.calcular() })
		e.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
				o.enviar()
				return true
			}
			return false
		}
		return e
	}
	o.escritas, o.texto, o.desde, o.digitos = campo("1,3,5-8"), campo(""), campo(""), campo("")
	o.desde.PonerTexto("1")
	o.digitos.PonerTexto("6")
	o.giro = ui.NuevoSelector([]string{t("pdf.degrees.90"), t("pdf.degrees.180"), t("pdf.degrees.270")}, func(int) { o.calcular() })
	o.giro.Rotulo = t("pdf.degrees")
	o.orden = nuevaListaOrdenPDF(o)
	for _, op := range operacionesPDF {
		r := ui.NuevoRadio(t("pdf.op."+op), func(si bool) {
			if si {
				o.elegir(op)
			}
		})
		r.Escalon = tema.TextoSM
		o.radios = append(o.radios, r)
	}

	o.cancelar = ui.NuevoBoton(t("files.cancel"), func() { o.d.Descartar() }).Con(ui.Fantasma, ui.TallaMD)
	o.crear = ui.NuevoBoton(t("pdf.submit"), o.enviar).Con(ui.Primario, ui.TallaMD)
	v := p.variante()
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(4)},
		ui.NuevoParrafo(p.tr.T("pdf.subtitle", i18n.Vars{"name": el.Nombre}), tema.TextoSM, ui.Normal, "text-muted", v).A(o.ancho),
		grupoCampo(t("pdf.op"), o.operaciones), o.campos, o.previa)
	o.d = ui.NuevoDialogo(t("pdf.title"), cuerpo).
		Con(ui.DialogoMD, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, o.cancelar, o.crear))
	o.d.RotuloCerrar = t("ui.close")
	o.d.AlCerrar = o.cerrar
	o.d.Foco = o.radios[0]
	o.elegir(o.op)
	return o
}

// leer baja el PDF y pide su índice: UNA vez, al abrir, porque describe el documento y no
// lo que se vaya a hacer con él. Que falle no impide trabajar.
func (o *dialogoOrganizar) leer() {
	p, el := o.p, o.el
	ctx, cancelar := context.WithTimeout(p.vida(), PlazoCombinar)
	o.dejarDeLeer = cancelar
	p.enSegundoPlano(func() {
		defer cancelar()
		var c api.PDFContenido
		datos, err := p.pdf.Descargar(ctx, el.ID)
		if err == nil {
			c, err = p.pdf.Contenido(ctx, api.PDFFichero{Nombre: el.Nombre, Datos: datos}, "")
		} else {
			datos = nil
		}
		enHilo(func() {
			if !o.d.Abierto() {
				clear(datos)
				return
			}
			o.datos, o.leido, o.sinIndice = datos, true, err != nil
			o.paginas, o.total = c.Paginas, max(c.Total, len(c.Paginas))
			o.pintarCampos()
		})
	})
}

// cerrar suelta el documento, salvo que se esté usando.
func (o *dialogoOrganizar) cerrar() {
	if o.dejarDeLeer != nil {
		o.dejarDeLeer()
	}
	if !o.crear.Cargando {
		clear(o.datos)
		o.datos = nil
	}
	o.d.Cerrar()
}

func (o *dialogoOrganizar) encargo() encargoPDF {
	return encargoPDF{
		op: o.op, paginas: o.escritas.Texto(), texto: o.texto.Texto(), total: o.total,
		desde: o.desde.Texto(), digitos: o.digitos.Texto(), grados: girosPDF[max(o.giro.Elegida, 0)],
	}
}

// elegir cambia de operación. Lo escrito se queda: quien pasa de «extraer» a «quitar» no
// tiene que volver a elegir las páginas.
func (o *dialogoOrganizar) elegir(op string) {
	o.op = op
	v := o.p.variante()
	cajas := make([]fyne.CanvasObject, len(o.radios))
	for i, r := range o.radios {
		si := operacionesPDF[i] == op
		if r.Marcada != si {
			r.Marcada = si
			r.Refresh()
		}
		// `border-border rounded-md border px-3 py-2 has-checked:border-primary
		// has-checked:bg-primary/5`. El alto va en el radio y no en el margen: toda la caja
		// se pulsa.
		relleno, borde := color.NRGBA{}, "border"
		if si {
			relleno, borde = ui.BordeConOpacidad("primary", 0.05, color.NRGBA{}, v), "primary"
		}
		cajas[i] = ui.DentroDeCaja(ui.NuevaCaja(relleno, tema.Color(borde, v), tema.RadioMD).ConTrazo(),
			ui.MargenXY(tema.Espacio(3), 0), container.New(altoEntre{Min: 9 * 0.25 * tema.Rem}, r))
	}
	o.operaciones.Objects = cajas
	o.operaciones.Refresh()
	o.pintarCampos()
}

// pintarCampos pone los de la operación elegida.
func (o *dialogoOrganizar) pintarCampos() {
	t := func(k string) string { return o.p.tr.T(k, nil) }
	v := o.p.variante()
	pista := func(k string) fyne.CanvasObject {
		return ui.NuevoParrafo(t(k), tema.TextoXS, ui.Normal, "text-muted", v).A(o.ancho)
	}
	var objs []fyne.CanvasObject
	if o.encargo().capa() {
		ayuda := "pdf.textHintHeader"
		switch o.op {
		case pdfMarcaAgua:
			ayuda = "pdf.textHintWatermark"
		case pdfBates:
			ayuda = "pdf.textHintBates"
		}
		o.texto.PonerMarcaDeAgua(ejemploCapaPDF[o.op])
		objs = append(objs, grupoCampo(t("pdf.text"), o.texto, pista(ayuda)))
		if o.op == pdfBates {
			objs = append(objs, container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(3)},
				grupoCampo(t("pdf.from"), o.desde), grupoCampo(t("pdf.digits"), o.digitos)))
		}
	} else {
		switch {
		case !o.leido:
			objs = append(objs, ui.NuevoParrafo(t("pdf.pickLoading"), tema.TextoSM, ui.Normal, "text-muted", v).A(o.ancho))
		case o.sinIndice:
			objs = append(objs, pista("pdf.pickFailed"))
		case len(o.paginas) > 0:
			objs = append(objs, o.eleccion(v))
		}
		rotulo := "pdf.pages"
		if len(o.paginas) > 0 {
			rotulo = "pdf.pickManual"
		}
		objs = append(objs, grupoCampo(t(rotulo), o.escritas, pista("pdf.pagesHint")))
		// El orden solo se ofrece donde significa algo: quitar y girar trabajan sobre un
		// conjunto, y una lista que se arrastra sin hacer nada es un mando roto.
		if o.op == api.PDFExtraer || o.op == pdfReordenar {
			objs = append(objs, o.reordenables)
		}
		if o.op == api.PDFRotar {
			objs = append(objs, grupoCampo(t("pdf.degrees"), o.giro))
		}
	}
	o.campos.Objects = objs
	o.campos.Refresh()
	o.calcular()
}

// eleccion es la lista de páginas para reconocerlas —número y primeras palabras— y marcarlas,
// con «Todas» y «Ninguna».
func (o *dialogoOrganizar) eleccion(v tema.Variante) fyne.CanvasObject {
	t := func(k string) string { return o.p.tr.T(k, nil) }
	visibles := o.paginas[:min(len(o.paginas), maxPaginasALaVista)]
	if len(o.elegibles) == 0 {
		for i, pg := range visibles {
			o.elegibles = append(o.elegibles, o.filaElegible(pg, i > 0, v))
		}
	}
	filas := make([]fyne.CanvasObject, len(o.elegibles))
	for i, f := range o.elegibles {
		filas[i] = f.caja
	}
	// «Todas»: ordenar un documento de veinte páginas empieza por elegirlas las veinte.
	todas := ui.NuevoBoton(t("pdf.pickAll"), func() {
		o.escribir(encargoPDF{op: pdfReordenar, total: o.total}.orden())
	}).Con(ui.Fantasma, ui.TallaXS)
	o.ninguna = ui.NuevoBoton(t("pdf.pickNone"), func() { o.escribir(nil) }).Con(ui.Fantasma, ui.TallaXS)
	hueco := tema.Espacio(1)
	cabe := max(o.ancho-todas.MinSize().Width-o.ninguna.MinSize().Width-2*hueco, 0)
	debajo := []fyne.CanvasObject{
		container.New(ui.FilaAuto{Hueco: hueco, Derecha: 1},
			ui.NuevoParrafo(t("pdf.pickHint"), tema.TextoXS, ui.Normal, "text-muted", v).A(cabe), todas, o.ninguna),
		listaPDF(filas, v),
	}
	if o.total > len(visibles) {
		debajo = append(debajo, ui.NuevoParrafo(o.p.tr.T("pdf.pickTruncated", i18n.Vars{"n": len(visibles)}),
			tema.TextoXS, ui.Normal, "text-muted", v).A(o.ancho))
	}
	return grupoCampo(t("pdf.pick"), debajo[0], debajo[1:]...)
}

// escribir deja esas páginas en el campo, que es lo único que manda.
func (o *dialogoOrganizar) escribir(paginas []int) {
	o.escritas.PonerTexto(escribirPaginas(paginas))
	o.calcular()
}

// calcular pone al día, con lo escrito, qué páginas están marcadas, su orden, la línea del
// resultado y si se puede crear.
func (o *dialogoOrganizar) calcular() {
	if o.d == nil {
		return
	}
	e := o.encargo()
	orden := e.orden()
	marcadas := make(map[int]bool, len(orden))
	for _, n := range expandirPaginas(e.paginas, e.total) {
		marcadas[n] = true
	}
	for _, f := range o.elegibles {
		f.marcar(marcadas[f.pagina])
	}
	if o.ninguna != nil {
		o.ninguna.Inerte = o.escritas.Texto() == ""
		o.ninguna.Refresh()
	}
	o.reordenables.Objects = nil
	// ponytail: con más páginas que filas hay a la vista, el orden se escribe en el campo.
	if len(o.paginas) > 0 && len(orden) >= 2 && len(orden) <= maxPaginasALaVista {
		o.orden.poner(orden)
		o.reordenables.Objects = []fyne.CanvasObject{o.orden.objeto}
	}
	o.reordenables.Hidden = len(o.reordenables.Objects) == 0
	o.reordenables.Refresh()
	o.pintarPrevia(e)
	o.crear.Inerte = !e.completo()
	o.crear.Refresh()
	o.d.Recolocar()
}

// pintarPrevia dice qué va a salir, justo encima del botón, y que es un fichero nuevo.
func (o *dialogoOrganizar) pintarPrevia(e encargoPDF) {
	resultado := ""
	if clave, vars := e.previa(); clave != "" {
		resultado = o.p.tr.T(clave, vars)
	}
	o.previa.Hidden = resultado == ""
	if resultado == o.resultado {
		return
	}
	o.resultado = resultado
	a := ui.NuevaAyudaEnLinea(o.p.tr.T("pdf.preview.safe", nil)).ConTitulo(resultado)
	a.Resize(ui.MedidaAyudaEnLinea(a, o.ancho)) // sin ancho, su mínimo es de una palabra por línea
	o.previa.Objects = []fyne.CanvasObject{a}
	o.previa.Refresh()
}

// ocupar pone o quita la rueda del primario; con ella, cancelar se apaga.
func (o *dialogoOrganizar) ocupar(si bool) {
	o.crear.Cargando, o.cancelar.Inerte = si, si
	o.crear.Texto = o.p.tr.T("pdf.submit", nil)
	if si {
		o.crear.Texto = o.p.tr.T("pdf.working", nil)
	}
	o.crear.Refresh()
	o.cancelar.Refresh()
	o.d.Recolocar()
}

// enviar crea el fichero nuevo. Si falla, el diálogo se queda como estaba.
func (o *dialogoOrganizar) enviar() {
	e := o.encargo()
	if o.crear.Cargando || !e.completo() {
		return
	}
	o.ocupar(true)
	p, el, datos := o.p, o.el, o.datos
	sufijo := p.tr.T("pdf.name."+e.op, nil)
	p.enSegundoPlano(func() {
		creado, err := p.organizarPDF(el, datos, e.campos(), sufijo)
		enHilo(func() {
			o.ocupar(false)
			if err == nil || !o.d.Abierto() {
				o.cerrar()
			}
		})
		if err != nil {
			// El motivo del motor es accionable —con contraseña, página que no existe—, y
			// va debajo de la frase traducida: está escrito en inglés, en el servicio.
			p.avisar(ui.AvisoPeligro, p.tr.T("pdf.failed", nil), api.PDFMensaje(err))
			return
		}
		p.avisar(ui.AvisoExito, p.tr.T("pdf.done", i18n.Vars{"name": creado.Name}),
			p.tr.T("pdf.doneWhere", i18n.Vars{"name": el.Nombre}))
		p.recargarVista()
	})
}

// organizarPDF hace la operación y deja el resultado junto al original, con un nombre que
// no pisa a ninguno. `datos` es el PDF si ya se había bajado.
func (p *Pantalla) organizarPDF(el Elemento, datos []byte, campos map[string]string, sufijo string) (api.File, error) {
	ctx, cancelar := context.WithTimeout(p.vida(), PlazoCombinar)
	defer cancelar()
	var err error
	if el.Padre == "" {
		if el.Padre, err = PadreDe(ctx, p.svc.File, p.svc.Folder, el); err != nil {
			return api.File{}, err
		}
	}
	if len(datos) == 0 {
		if datos, err = p.pdf.Descargar(ctx, el.ID); err != nil {
			return api.File{}, err
		}
		defer clear(datos)
	}
	sale, err := p.pdf.Motor(ctx, "/pdf/pages", campos, nil, api.PDFFichero{Nombre: el.Nombre, Datos: datos})
	if err != nil {
		return api.File{}, err
	}
	return p.pdf.GuardarCopia(ctx, api.File{ID: el.ID, FolderID: el.Padre, Name: el.Nombre}, sufijo, sale.Datos)
}

// ---- Las dos listas ----

// altoEntre pone un solo hijo a todo el ancho, con un alto entre Min y Max (0, sin tope);
// de un desplazamiento cuenta lo que lleva dentro, que es el `max-h-*` de la web.
type altoEntre struct{ Min, Max float32 }

func (a altoEntre) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, a.acotar(a.dentro(objs).MinSize().Height))
}

// AltoCon es el alto a ese ancho: un rótulo largo parte en líneas en un teléfono.
func (a altoEntre) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return a.acotar(ui.AltoA(a.dentro(objs), ancho))
}

func (a altoEntre) dentro(objs []fyne.CanvasObject) fyne.CanvasObject {
	if s, ok := objs[0].(*container.Scroll); ok {
		return s.Content
	}
	return objs[0]
}

func (a altoEntre) acotar(alto float32) float32 {
	if alto = max(alto, a.Min); a.Max > 0 {
		alto = min(alto, a.Max)
	}
	return alto
}

func (a altoEntre) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.Position{})
	objs[0].Resize(t)
}

// listaPDF mete las filas en su marco: hasta `max-h-56`, y a partir de ahí se desplaza.
func listaPDF(filas []fyne.CanvasObject, v tema.Variante) fyne.CanvasObject {
	return enMarcoPDF(container.NewVScroll(container.New(ui.Columna{}, filas...)), v)
}

func enMarcoPDF(s *container.Scroll, v tema.Variante) fyne.CanvasObject {
	return ui.DentroDeCaja(marcoLista(v, tema.RadioMD), ui.MargenXY(tema.Borde, tema.Borde),
		container.New(altoEntre{Max: altoListaPDF}, s))
}

// filaPDF es una fila de cualquiera de las dos: su fondo, la raya de arriba y lo de dentro.
type filaPDF struct {
	caja        *fyne.Container
	fondo, raya *canvas.Rectangle
	tic         *iconos.Dibujo
	pagina      int
	marcada     bool
}

func nuevaFilaPDF(dentro fyne.CanvasObject, conRaya bool, v tema.Variante) *filaPDF {
	f := &filaPDF{
		fondo: canvas.NewRectangle(ui.BordeConOpacidad("primary", 0.1, color.NRGBA{}, v)),
		raya:  canvas.NewRectangle(ui.BordeConOpacidad("border", 0.6, color.NRGBA{}, v)),
	}
	f.fondo.Hide()
	f.raya.Hidden = !conRaya
	f.caja = container.New(f, f.fondo, dentro, f.raya)
	return f
}

func (f *filaPDF) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objs[1].MinSize().Height)
}

func (f *filaPDF) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.Position{})
		o.Resize(t)
	}
	f.raya.Resize(fyne.NewSize(t.Width, tema.Borde))
}

func (f *filaPDF) marcar(si bool) {
	if f.marcada == si {
		return
	}
	f.marcada, f.fondo.Hidden = si, !si
	f.fondo.Refresh()
	if f.tic != nil {
		f.tic.Ver(si)
	}
}

// textosPDF son «Página 3» y sus primeras palabras.
func (o *dialogoOrganizar) textosPDF(pg api.PDFPagina) (pagina, extracto string) {
	extracto = pg.Extracto
	if extracto == "" {
		extracto = o.p.tr.T("pdf.pageNoText", nil)
	}
	return o.p.tr.T("pdf.pageN", i18n.Vars{"n": pg.Numero}), extracto
}

func (o *dialogoOrganizar) filaElegible(pg api.PDFPagina, conRaya bool, v tema.Variante) *filaPDF {
	pagina, extracto := o.textosPDF(pg)
	resto := ui.NuevoRotulo(extracto, tema.TextoXS, ui.Normal, "text-subtle")
	resto.Truncar = true
	tic := iconos.Trazo(iconos.Tic, 14, "primary-text", v)
	tic.Ver(false)
	dentro := container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: 3, Elastico: 2, Partir: true},
		ui.NuevoRotulo(pagina, tema.TextoSM, ui.Medio, "text"), resto, tic.Objeto())
	boton := ui.NuevaFilaPulsable(pagina+". "+extracto, dentro, func() {
		o.escritas.PonerTexto(alternarPagina(o.escritas.Texto(), pg.Numero, o.total))
		o.calcular()
	})
	boton.AltoMinimo = 9 * 0.25 * tema.Rem // `py-2` y una línea de `text-sm`
	f := nuevaFilaPDF(boton, conRaya, v)
	f.tic, f.pagina = tic, pg.Numero
	return f
}

// listaOrdenPDF es PdfPageOrder: las páginas elegidas en el orden en que van a salir. Se
// mueven arrastrando su asa, con las flechas sobre ella o con los botones de subir y bajar.
//
// Las filas son POSICIONES y no páginas: al mover una solo cambia lo que ponen las de en
// medio, y el foco se lleva a la fila en la que ha quedado.
type listaOrdenPDF struct {
	o       *dialogoOrganizar
	objeto  fyne.CanvasObject
	columna *fyne.Container
	scroll  *container.Scroll
	filas   []*filaOrdenPDF
	orden   []int
	auto    ui.AutoScrollArrastre
}

type filaOrdenPDF struct {
	*filaPDF
	asa              *ui.AsaArrastre
	rotulo, extracto *ui.Rotulo
	subir, bajar     *ui.Boton
}

func nuevaListaOrdenPDF(o *dialogoOrganizar) *listaOrdenPDF {
	l := &listaOrdenPDF{o: o, columna: container.New(ui.Columna{})}
	l.scroll = container.NewVScroll(l.columna)
	v := o.p.variante()
	l.objeto = grupoCampo(o.p.tr.T("pdf.order", nil),
		ui.NuevoParrafo(o.p.tr.T("pdf.orderHint", nil), tema.TextoXS, ui.Normal, "text-muted", v).A(o.ancho),
		enMarcoPDF(l.scroll, v))
	return l
}

// poner enseña ese orden.
func (l *listaOrdenPDF) poner(orden []int) {
	antes := len(l.orden)
	l.orden = orden
	for len(l.filas) < len(orden) {
		l.filas = append(l.filas, l.nuevaFila(len(l.filas)))
	}
	for i, n := range orden {
		l.filas[i].poner(l.o, i, n, len(orden))
	}
	if antes == len(orden) {
		return
	}
	l.columna.Objects = l.columna.Objects[:0]
	for _, f := range l.filas[:len(orden)] {
		l.columna.Add(f.caja)
	}
	l.columna.Refresh()
	l.scroll.Refresh()
}

func (f *filaOrdenPDF) poner(o *dialogoOrganizar, i, n, total int) {
	if f.pagina != n {
		f.pagina = n
		pg := api.PDFPagina{Numero: n}
		if n <= len(o.paginas) {
			pg = o.paginas[n-1]
		}
		f.rotulo.Texto, f.extracto.Texto = o.textosPDF(pg)
		f.asa.Rotulo = o.p.tr.T("pdf.order", nil) + " · " + f.rotulo.Texto
		f.subir.Texto = o.p.tr.T("pdf.order.up", i18n.Vars{"n": n})
		f.bajar.Texto = o.p.tr.T("pdf.order.down", i18n.Vars{"n": n})
		f.subir.Rotulo, f.bajar.Rotulo = f.subir.Texto, f.bajar.Texto
		f.caja.Refresh()
	}
	if primera, ultima := i == 0, i == total-1; f.subir.Inerte != primera || f.bajar.Inerte != ultima {
		f.subir.Inerte, f.bajar.Inerte = primera, ultima
		f.subir.Refresh()
		f.bajar.Refresh()
	}
}

func (l *listaOrdenPDF) nuevaFila(i int) *filaOrdenPDF {
	f := &filaOrdenPDF{
		asa:      ui.NuevaAsaArrastre(""),
		rotulo:   ui.NuevoRotulo("", tema.TextoSM, ui.Medio, "text"),
		extracto: ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text-subtle"),
	}
	f.extracto.Truncar = true
	mando := func(icono iconos.Icono, paso int) *ui.Boton {
		b := ui.NuevoBoton("", func() { l.moverConBoton(i, i+paso) }).Con(ui.Fantasma, ui.TallaSM).ConIcono(icono, 14)
		b.SoloIcono = true
		return b
	}
	f.subir, f.bajar = mando(iconos.ChevronArriba, -1), mando(iconos.ChevronAbajo, 1)
	f.asa.AlArrastrar = func(pos fyne.Position) { l.arrastrar(pos) }
	f.asa.AlCancelar = l.dejar
	f.asa.AlSoltar = func(pos fyne.Position) {
		hasta := l.bajo(pos)
		l.dejar()
		l.mover(i, hasta)
	}
	f.asa.AlTeclear = func(k *fyne.KeyEvent) bool {
		hasta, ok := map[fyne.KeyName]int{
			fyne.KeyUp: i - 1, fyne.KeyDown: i + 1, fyne.KeyHome: 0, fyne.KeyEnd: len(l.orden) - 1,
		}[k.Name]
		if ok && l.mover(i, hasta) {
			l.enfocar(l.filas[hasta].asa)
		}
		return ok
	}
	v := l.o.p.variante()
	y := tema.Espacio(1.5)
	if ui.EsTactil() {
		y = 0 // los mandos ya miden 44: más aire solo aleja las filas
	}
	posicion := ui.NuevoRotulo(strconv.Itoa(i+1), tema.TextoXS, ui.Normal, "text-subtle")
	f.filaPDF = nuevaFilaPDF(ui.DentroDeCaja(nil, ui.MargenXY(tema.Espacio(2), y),
		container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 6, Elastico: 4, Partir: true},
			f.asa, container.New(posicionPDF{}, posicion), f.rotulo, f.extracto, f.subir, f.bajar)), i > 0, v)
	return f
}

// posicionPDF es el `w-5 text-right` del número de orden: pegado a la derecha de una caja
// que crece si no cabe.
type posicionPDF struct{}

func (posicionPDF) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(max(m.Width, tema.Espacio(5)), m.Height)
}

func (posicionPDF) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(t.Width-m.Width, 0))
	objs[0].Resize(m)
}

// mover lleva una página a otra posición; false si no hay adónde.
func (l *listaOrdenPDF) mover(desde, hasta int) bool {
	if desde == hasta || hasta < 0 || hasta >= len(l.orden) {
		return false
	}
	l.o.escribir(moverPagina(l.orden, desde, hasta))
	return true
}

// moverConBoton deja el foco en el mismo botón de la fila nueva, para repetir; en un
// extremo ese botón se apaga y va al otro.
func (l *listaOrdenPDF) moverConBoton(desde, hasta int) {
	if !l.mover(desde, hasta) {
		return
	}
	f := l.filas[hasta]
	preferido, otro := f.subir, f.bajar
	if hasta > desde {
		preferido, otro = otro, preferido
	}
	if preferido.Inerte {
		preferido = otro
	}
	l.enfocar(preferido)
}

func (l *listaOrdenPDF) enfocar(f fyne.Focusable) {
	if l.o.p.win == nil {
		return
	}
	c := l.o.p.win.Canvas()
	ui.Enfocar(c, f)
	ui.MostrarFoco(l.scroll, c, 0)
}

// bajo es la posición que hay en ese punto del lienzo: por encima de la primera, la
// primera; por debajo de la última, la última. Todas las filas miden lo mismo.
func (l *listaOrdenPDF) bajo(pos fyne.Position) int {
	n, alto := len(l.orden), l.columna.Size().Height
	if n == 0 || alto <= 0 {
		return 0
	}
	y := pos.Y - fyne.CurrentApp().Driver().AbsolutePositionForObject(l.columna).Y
	return min(max(int(y/(alto/float32(n))), 0), n-1)
}

func (l *listaOrdenPDF) arrastrar(pos fyne.Position) {
	senalar := func() {
		destino := l.bajo(pos)
		for i, f := range l.filas {
			f.marcar(i == destino)
		}
	}
	senalar()
	l.auto.Actualizar(l.scroll, pos, func(_, dy float32) {
		l.scroll.ScrollToOffset(fyne.NewPos(0, l.scroll.Offset.Y+dy))
		senalar()
	})
}

func (l *listaOrdenPDF) dejar() {
	l.auto.Parar()
	for _, f := range l.filas {
		f.marcar(false)
	}
}
