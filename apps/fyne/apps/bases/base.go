// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

// paridad-web: apps/frontend/apps/bases/src/pages/base/[id].astro

import (
	"errors"
	"net/http"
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
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Base es una base abierta (BaseApp.tsx): sus tablas y la que se está mirando.
type Base struct {
	ID string
	// Datos es la base; con Role vacío, quien mira solo accede a alguna de sus tablas.
	Datos    api.BasesBase
	Tablas   []api.BasesTable
	Activa   string
	Cargando bool
	// irA es la tabla y el registro que pide abrir un enlace: el aviso de un comentario
	// abre la ficha con su hilo; el copiado de una ficha (`ficha`), solo la ficha. Se abren
	// cuando llega la tabla.
	irA struct {
		tabla, registro string
		ficha           bool
	}
	Fallo string
	// Aviso es cómo acabó un trabajo de muchas filas o una copia: se queda hasta que se
	// cierra, que una recarga limpia Fallo y Estado.
	Aviso string
	// Estado es lo último que ha pasado (el `role="status"` de la web): un registro
	// añadido, qué registros se ven tras cargar otra ventana, un valor pisado, dónde ha
	// quedado lo exportado. En la web solo lo oye un lector de pantalla; aquí se lee.
	Estado string

	// La tabla activa (tabla.go): sus campos, las ventanas de registros en memoria, el
	// rol que el servicio dice para ella y si le quedan fórmulas por recalcular.
	Campos       []api.BasesField
	vent         ventanas
	RolTabla     string
	Recalculando bool
	// Vistas son las guardadas de la tabla; VistaID, la que se mira ("" = todos los
	// registros, en rejilla).
	Vistas  []api.BasesView
	VistaID string
	// lectura es la búsqueda y el orden de un momento encima de la vista (lectura.go);
	// busqueda, su campo, el mismo entre repintados, y espera, el reloj de lo tecleado.
	lectura  lectura
	busqueda *ui.Entrada
	espera   *time.Timer
	// opciones y etiquetas son los registros de cada tabla enlazada, por id de tabla.
	opciones  map[string][]opcion
	etiquetas map[string]map[string]string
	// La rejilla y su desplazamiento de lado son los MISMOS entre repintados: el foco,
	// la celda que se edita y lo desplazado no se pierden al guardar.
	rejilla *rejilla
	lado    *ui.DesplazaLado
	// pegada es la barra de lo marcado con la rejilla debajo; nil, sin nada marcado.
	pegada *barraPegada

	// Lo que este dispositivo recuerda de la base y de la tabla abierta (recuerdos.go).
	baseRec  recuerdosBase
	tablaRec recuerdosTabla
	// marcadas son las filas marcadas para hacer algo con todas a la vez (lotes.go), y
	// marcada, la última: desde ella marca el tramo Mayús+clic.
	marcadas map[string]bool
	marcada  string
	// hechos y rehechos son los cambios de celda que se pueden deshacer y rehacer, el
	// último al final: cada paso, las celdas que tocó (deshacer.go).
	hechos, rehechos [][]cambioDeCelda
	// lote es el trabajo de muchas filas en marcha (lote.go), con su línea y su barra.
	lote      *loteEnMarcha
	lineaLote *ui.Rotulo
	barraLote *ui.BarraProgreso

	// Los enlaces públicos de la vista de formulario que se mira (compartir.go): los que
	// hay, el cupo del que se va a crear y la dirección del recién creado, que solo se
	// enseña esa vez.
	enlaces       []api.BasesFormLink
	cupo          *ui.Entrada
	enlaceNuevo   string
	enlaceCopiado bool
	falloEnlaces  string

	// portadas son las miniaturas de la vista de galería (galeria.go).
	portadas portadas
	// resumen son los totales de lo que se mira (resumen.go); nil sin pedir o si fallan.
	resumen *api.BasesSummary
	// rt es el tiempo real de la base (tiemporeal.go); nil sin servicio. propias son las
	// operaciones de celda lanzadas desde aquí, para no volver a pedir su eco.
	rt      *enVivo
	propias opsPropias
}

// tabla es la tabla activa, o nil.
func (b *Base) tabla() *api.BasesTable {
	for i := range b.Tablas {
		if b.Tablas[i].ID == b.Activa {
			return &b.Tablas[i]
		}
	}
	return nil
}

// Abrir abre una base por su id y pide su estructura.
func (p *Pantalla) Abrir(id string) { p.abrirEn(id, "", "", false) }

// AbrirEnlace abre una base y, si llegan, la tabla y el registro de un aviso de
// comentario (`?table=&record=`): la ficha de ese registro con su hilo abierto. Si la
// tabla no se ve, se queda en la primera, como en la web.
func (p *Pantalla) AbrirEnlace(id, tabla, registro string) { p.abrirEn(id, tabla, registro, false) }

// AbrirFicha abre la ficha de un registro: el enlace que se copia desde ella
// (`?table=&record=&open=record`). Es AbrirEnlace sin ponerle el hilo de comentarios delante.
func (p *Pantalla) AbrirFicha(id, tabla, registro string) { p.abrirEn(id, tabla, registro, true) }

func (p *Pantalla) abrirEn(id, tabla, registro string, ficha bool) {
	p.dejarDeSeguir(p.abierta)
	p.abierta = &Base{
		ID: id, Cargando: true, vent: sinVentanas(),
		opciones: map[string][]opcion{}, etiquetas: map[string]map[string]string{}, cupo: ui.NuevaEntrada(""),
	}
	p.abierta.cupo.Rotulo, p.abierta.cupo.Ancho = p.t("formlink.cupo"), 8*tema.Rem
	p.abierta.cupo.PonerTexto("500")
	if tabla != "" && registro != "" {
		p.abierta.irA.tabla, p.abierta.irA.registro, p.abierta.irA.ficha = tabla, registro, ficha
	}
	p.abierta.baseRec = baseDe(p.recordado(claveBase + id))
	p.seguir(p.abierta)
	p.Repintar()
	p.cargarEstructura()
}

// AbrirTabla abre la base en una de sus tablas (lo pide el Hub de Sytue Office). Es
// AbrirEnlace sin registro, que deja la tabla de siempre: aquí se elige esa tabla una sola
// vez, al llegar la estructura.
func (p *Pantalla) AbrirTabla(id, tabla string) {
	p.Abrir(id)
	if p.abierta != nil && tabla != "" {
		p.abierta.irA.tabla = tabla
	}
}

// cargarEstructura pide la base y sus tablas. Quien solo accede a alguna tabla no puede
// leer la base (404): se queda con las tablas, como en la web.
func (p *Pantalla) cargarEstructura() {
	b := p.abierta
	if b == nil || p.svc == nil {
		return
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		datos, err := p.svc.GetBase(ctx, b.ID)
		var e *api.Error
		parcial := errors.As(err, &e) && e.Status == http.StatusNotFound
		var tablas []api.BasesTable
		if err == nil || parcial {
			var errTablas error
			if tablas, errTablas = p.svc.ListTables(ctx, b.ID); errTablas == nil && parcial {
				datos, err = api.BasesBase{ID: b.ID}, nil
			} else if errTablas != nil && !parcial {
				err = errTablas
			}
		}
		enHilo(func() {
			if p.abierta != b {
				return // se ha vuelto a la lista o se ha abierto otra mientras tanto
			}
			b.Cargando = false
			if err != nil {
				b.Fallo = p.mensajeDeError(err)
				p.Repintar()
				return
			}
			b.Datos, b.Tablas, b.Fallo = datos, tablas, ""
			activa := b.tablaInicial()
			if activa != b.Activa || b.rejilla == nil {
				p.elegirTabla(activa)
				return
			}
			p.ponerRejilla() // un renombrado cambia el nombre accesible de la rejilla
			p.Repintar()
		})
	})
}

// tablaInicial es la tabla que se abre al llegar la estructura: la del enlace si se
// ve, la activa si sigue existiendo, la última que se miró en este dispositivo, o la
// primera. Un enlace a una tabla que no se ve se olvida, para no abrir la ficha de otro
// registro.
func (b *Base) tablaInicial() string {
	if slices.ContainsFunc(b.Tablas, func(t api.BasesTable) bool { return t.ID == b.irA.tabla }) {
		t := b.irA.tabla
		if b.irA.registro == "" {
			b.irA.tabla = "" // solo la tabla (AbrirTabla): una vez, no en cada recarga
		}
		return t
	}
	b.irA.tabla, b.irA.registro = "", ""
	for _, id := range []string{b.Activa, b.baseRec.Tabla} {
		if slices.ContainsFunc(b.Tablas, func(t api.BasesTable) bool { return t.ID == id }) {
			return id
		}
	}
	if len(b.Tablas) > 0 {
		return b.Tablas[0].ID
	}
	return ""
}

// hacer lanza una escritura y, si falla, enseña su mensaje en la base abierta.
func (p *Pantalla) hacer(f func() error, despues func()) {
	b := p.abierta
	p.fondo(func() {
		err := f()
		enHilo(func() {
			if err != nil {
				if p.abierta == b && b != nil {
					b.Fallo = p.mensajeDeError(err)
					p.Repintar()
				}
				return
			}
			despues()
		})
	})
}

// confirmar es `useConfirm`: el título es el rótulo del botón, que va en rojo.
func (p *Pantalla) confirmar(mensaje, rotulo string, si func()) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(mensaje, tema.TextoSM, ui.Normal, "text", v).A(p.anchoDialogo(400))
	var d *ui.Dialogo
	d = ui.Confirmacion(rotulo, p.t("ui.cancel"), rotulo, true, cuerpo, func() { d.Cerrar() }, func() { d.Cerrar(); si() })
	d.RotuloCerrar = p.t("ui.close")
	d.Mostrar(p.ventana.Canvas())
}

// preguntar es `usePrompt`: devuelve lo escrito ya recortado, y nada si queda vacío.
func (p *Pantalla) preguntar(mensaje, valor, rotulo string, alAceptar func(string)) {
	d := ui.Pregunta(mensaje, valor, p.t("ui.cancel"), rotulo, p.t("ui.required"), func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			alAceptar(s)
		}
	})
	d.RotuloCerrar = p.t("ui.close")
	d.Mostrar(p.ventana.Canvas())
}

func (p *Pantalla) renombrarBase() {
	b := p.abierta
	p.preguntar(p.t("base.namePrompt"), b.Datos.Name, p.t("ui.save"), func(nombre string) {
		if nombre == b.Datos.Name {
			return
		}
		p.hacer(func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.UpdateBase(ctx, b.ID, nombre, b.Datos.Description)
		}, p.cargarEstructura)
	})
}

func (p *Pantalla) borrarBase() {
	b := p.abierta
	p.confirmar(p.t("base.deleteConfirm", i18n.Vars{"name": b.Datos.Name}), p.t("common.delete"), func() {
		p.hacer(func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			return p.svc.DeleteBase(ctx, b.ID)
		}, p.volverALista)
	})
}

// objetoBase es BaseApp.tsx: la cabecera de una sola fila con volver, icono (>= sm),
// título (hasta dos líneas < sm), «Compartir» (solo icono < sm) y el menú «⋯», con su
// filete inferior; y debajo sus tablas en pestañas.
func (p *Pantalla) objetoBase(v tema.Variante) fyne.CanvasObject {
	b := p.abierta
	nombre := b.Datos.Name
	if nombre == "" {
		nombre = p.t("nav.title")
	}
	estrecha := p.tam.Width > 0 && p.tam.Width < ui.CorteSM
	volver := ui.EsAtras(ui.NuevoBotonIcono(iconos.ChevronIzquierda, p.t("base.back"), p.volverALista))
	volver.Lado, volver.TamIcono = ui.SueloTactil(ui.LadoIconoLG), 18

	izq := []fyne.CanvasObject{volver}
	if !estrecha {
		izq = append(izq, iconoCabeceraBase(b.ID, v))
	}

	var titulo fyne.CanvasObject
	if estrecha {
		titulo = ui.NuevoParrafo(nombre, tema.TextoLG, ui.SemiNegrita, "text", v).Recortado(2)
	} else {
		r := ui.NuevoRotulo(nombre, tema.Texto2XL, ui.SemiNegrita, "text")
		r.Truncar = true
		titulo = r
	}

	var der []fyne.CanvasObject
	if puedeEsquema(b.Datos.Role) {
		if !p.SinServidor {
			comp := ui.NuevoBoton(p.t("share.open"), p.dialogoCompartir).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Usuarios, 15)
			comp.SoloIcono = estrecha
			comp.Rotulo = p.t("share.open")
			der = append(der, comp)
		}
		der = append(der, p.menuMas(p.t("actions.more")+" · "+nombre, p.menuDeBase))
	}

	huecoCab := tema.Espacio(3)
	if estrecha {
		huecoCab = tema.Espacio(2)
	}
	cabObjs := make([]fyne.CanvasObject, 0, len(izq)+1+len(der))
	cabObjs = append(cabObjs, izq...)
	cabObjs = append(cabObjs, titulo)
	cabObjs = append(cabObjs, der...)
	filaCab := container.New(&encabezadoBaseLayout{
		nIzq:  len(izq),
		hueco: huecoCab,
		ancho: p.anchoContenido(),
	}, cabObjs...)
	fileteCab := ui.NuevoLiso("border-subtle")
	fileteCab.Minimo = fyne.NewSize(0, tema.Borde)
	cabecera := container.New(ui.Columna{Hueco: tema.Espacio(3)}, filaCab, fileteCab)
	hijos := []fyne.CanvasObject{cabecera}
	if d := strings.TrimSpace(b.Datos.Description); d != "" {
		// `line-clamp-3 max-w-3xl`: la descripción, bajo el nombre.
		hijos = append(hijos, ui.NuevoParrafo(d, tema.TextoSM, ui.Normal, "text-muted", v).
			A(min(p.anchoContenido(), 48*tema.Rem)).Recortado(3))
	}
	if b.Fallo != "" {
		hijos = append(hijos, alerta(b.Fallo, v))
	}
	if b.Aviso != "" {
		hijos = append(hijos, p.avisoDeBase(b, v))
	}
	hijos = append(hijos, p.objetoEnVivo(b, v)...)
	// Arriba, con el fallo: al pie de una rejilla de cien filas no lo vería nadie.
	if b.Estado != "" {
		hijos = append(hijos, ui.NuevoParrafo(b.Estado, tema.TextoSM, ui.Normal, "text-muted", v).A(p.anchoContenido()))
	}
	switch {
	case b.Cargando:
		hijos = append(hijos, ui.NuevoEsqueleto(0, 12*tema.Rem))
	case b.Fallo != "" && b.Datos.ID == "":
		// No ha llegado: ya lo dice el fallo de arriba, y no se sabe si tiene tablas.
	case len(b.Tablas) == 0:
		// Sin tablas, añadir la primera (o importarla) es lo único que hay que hacer: va
		// a la vista, y no solo en el menú.
		vc := vacioDe(sinTablas, permisos{esquema: puedeEsquema(b.Datos.Role), escribir: puedeEscribir(b.Datos.Role)}, false)
		hijos = append(hijos, p.vacioGuiado(vc, map[accionVacio]func(){
			crearTabla:  p.nuevaTabla,
			importarCsv: p.importarCSV,
		}, false))
	default:
		hijos = append(hijos, container.New(ui.Columna{Hueco: tema.Espacio(4)}, p.pestanasDeTablas(), p.objetoTabla(v)))
	}
	if b.Recalculando {
		hijos = append(hijos, ui.NuevoRotulo(p.t("grid.recalculating"), tema.TextoSM, ui.Normal, "text-muted"))
	}

	huecoPagina := tema.Espacio(3)
	if estrecha {
		huecoPagina = tema.Espacio(2)
	}
	return container.New(acotado{Margen: p.margenPagina()},
		container.New(ui.Columna{Hueco: huecoPagina}, hijos...))
}

// menuDeBase son las acciones del «⋯» de la base abierta.
func (p *Pantalla) menuDeBase() []fyne.CanvasObject {
	borrar := ui.NuevoElementoMenu(p.t("base.delete"), iconos.Papelera, p.borrarBase)
	borrar.Peligro = true
	menu := []fyne.CanvasObject{
		ui.NuevoElementoMenu(p.t("base.rename"), iconos.Lapiz, p.renombrarBase),
		ui.NuevoElementoMenu(p.t("base.editDescription"), iconos.Texto, p.editarDescripcion),
	}
	if !p.SinServidor || p.ActividadLocal {
		menu = append(menu, ui.NuevoElementoMenu(p.t("activity.open"), iconos.Reloj, func() { p.abrirActividad() }))
	}
	menu = append(menu, ui.NuevoElementoMenu(p.t("table.add"), iconos.Mas, p.nuevaTabla))
	if p.Elegir != nil {
		menu = append(menu, ui.NuevoElementoMenu(p.t("import.open"), iconos.Subir, p.importarCSV))
	}
	if !p.SinServidor && p.abierta.tabla() != nil {
		menu = append(menu, ui.NuevoElementoMenu(p.t("conn.open"), iconos.Enlace, func() { p.dialogoConexiones() }))
	}
	return append(menu, ui.NuevoSeparadorMenu(), borrar)
}

// avisoDeBase es el aviso de la base abierta, con su aspa para cerrarlo.
func (p *Pantalla) avisoDeBase(b *Base, v tema.Variante) fyne.CanvasObject {
	cerrar := ui.NuevoBotonIcono(iconos.Cerrar, p.t("common.close"), func() { b.Aviso = ""; p.Repintar() })
	cerrar.Lado = ui.SueloTactil(ui.LadoIconoSM)
	ancho := p.anchoContenido() - 2*(tema.Espacio(2)+tema.Borde) - cerrar.MinSize().Width - tema.Espacio(2)
	return caja(tema.Color("bg-subtle", v), tema.RadioMD, tema.Espacio(2), v,
		container.New(extremos{Hueco: tema.Espacio(2), Centro: true},
			ui.NuevoParrafo(b.Aviso, tema.TextoSM, ui.Normal, "text", v).A(ancho), cerrar))
}

// iconoCabeceraBase es el `CardIcon size="md"` (`h-9 w-9 rounded-lg`) de BaseApp.tsx.
func iconoCabeceraBase(id string, v tema.Variante) fyne.CanvasObject {
	relleno, tinta := ui.TonoSolido(tonoDeBase(id), v)
	fondo := canvas.NewRectangle(relleno)
	fondo.CornerRadius = tema.RadioLG
	glifo := iconos.TrazoConTinta(iconos.BaseDeDatos, 20, tinta)
	return container.New(&iconoBaseLayout{glifo: glifo}, fondo, glifo.Objeto())
}

type iconoBaseLayout struct{ glifo *iconos.Dibujo }

func (*iconoBaseLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSquareSize(tema.Espacio(9))
}

func (l *iconoBaseLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	l.glifo.Colocar((t.Width-20)/2, (t.Height-20)/2, 20)
}

// encabezadoBaseLayout coloca [izq..., titulo, der...] en una sola fila, dando al título
// todo el espacio central entre los fijos de izquierda y derecha.
type encabezadoBaseLayout struct {
	nIzq  int
	hueco float32
	ancho float32
}

func (e *encabezadoBaseLayout) reparto(objs []fyne.CanvasObject, ancho float32) (xTitulo, wTitulo, alto float32) {
	var wIzq, wDer float32
	for i := range e.nIzq {
		m := objs[i].MinSize()
		if i > 0 {
			wIzq += e.hueco
		}
		wIzq += m.Width
		alto = max(alto, m.Height)
	}
	for i := e.nIzq + 1; i < len(objs); i++ {
		m := objs[i].MinSize()
		if i > e.nIzq+1 {
			wDer += e.hueco
		}
		wDer += m.Width
		alto = max(alto, m.Height)
	}
	if e.nIzq > 0 {
		xTitulo = wIzq + e.hueco
	}
	libre := ancho - xTitulo
	if wDer > 0 {
		libre -= e.hueco + wDer
	}
	wTitulo = max(libre, 0)
	tit := objs[e.nIzq]
	if par, ok := tit.(*ui.Parrafo); ok && wTitulo > 0 {
		alto = max(alto, ui.MedidaParrafo(par, wTitulo).Height)
	} else {
		alto = max(alto, tit.MinSize().Height)
	}
	return xTitulo, wTitulo, alto
}

func (e *encabezadoBaseLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	_, _, alto := e.reparto(objs, e.ancho)
	return fyne.NewSize(0, alto)
}

func (e *encabezadoBaseLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	xTitulo, wTitulo, _ := e.reparto(objs, t.Width)
	x := float32(0)
	for i := range e.nIzq {
		m := objs[i].MinSize()
		objs[i].Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		objs[i].Resize(m)
		x += m.Width + e.hueco
	}
	tit := objs[e.nIzq]
	var hTit float32
	if par, ok := tit.(*ui.Parrafo); ok {
		hTit = ui.MedidaParrafo(par, max(wTitulo, 1)).Height
	} else {
		hTit = tit.MinSize().Height
	}
	tit.Move(fyne.NewPos(xTitulo, (t.Height-hTit)/2))
	tit.Resize(fyne.NewSize(wTitulo, hTit))
	xr := t.Width
	for i := len(objs) - 1; i > e.nIzq; i-- {
		m := objs[i].MinSize()
		xr -= m.Width
		objs[i].Move(fyne.NewPos(xr, (t.Height-m.Height)/2))
		objs[i].Resize(m)
		xr -= e.hueco
	}
}

// pestanasDeTablas es el `Tabs` con una pestaña por tabla; el contenido es de la activa.
func (p *Pantalla) pestanasDeTablas() fyne.CanvasObject {
	b := p.abierta
	rotulos := make([]string, len(b.Tablas))
	activa := 0
	for i, x := range b.Tablas {
		rotulos[i] = x.Name
		if x.ID == b.Activa {
			activa = i
		}
	}
	pest := ui.NuevasPestanas(rotulos, nil)
	pest.Nombre = p.t("base.tables")
	pest.Activa = activa
	pest.AlCambiar = func(i int) {
		p.elegirTabla(b.Tablas[i].ID)
		p.recordarSitio()
	}
	return pest
}

// menuMas es el botón «⋯» que despliega un menú de acciones. Los elementos se arman al
// abrirlo: cada uno lleva su menú, y un menú no se vuelve a mostrar.
func (p *Pantalla) menuMas(rotulo string, elementos func() []fyne.CanvasObject) *ui.BotonIcono {
	var b *ui.BotonIcono
	b = ui.NuevoBotonIcono(iconos.Puntos, rotulo, func() {
		m := ui.NuevoMenu(elementos()...)
		m.Rotulo = rotulo
		m.Mostrar(b)
	})
	// A la altura de los botones de la barra y con el glifo entero de la rejilla (24): a
	// 16, los tres puntos de «⋯» eran motas de 1,7 px que apenas se veían junto a
	// «Compartir»; así son de 2,5 y en la tinta del texto, no en la del enlace.
	b.Lado, b.TamIcono = ui.LadoIconoLG, iconos.TallaXL
	b.Trazo, b.TrazoEncima = "text-muted", "text"
	return b
}
