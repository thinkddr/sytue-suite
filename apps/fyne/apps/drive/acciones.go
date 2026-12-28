// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El «⋯» de un elemento y lo que hace cada acción
//
// `ActionsMenu` de FileBrowser.tsx, en el MISMO orden y con las mismas condiciones: sin
// red solo queda descargar, una carpeta se descarga como ZIP y un fichero sin id no se
// marca como favorito.
//
// Lo que NO está, y por qué:
//
//   - «Abrir en la aplicación»: la web lo esconde dentro de la app nativa (`inNativeShell`),
//     que es donde estamos.
//   - «Abrir en el editor» (WOPI): es una página web del despliegue, no una app de la
//     suite; en nativo no hay esquema al que llamar (ver `api.abre`).
//   - «Abrir en Docus/Calcus/Diapos»: en la web el rótulo va escrito a mano en castellano,
//     sin clave de catálogo; aquí pulsar la fila ya lo abre en su app.
//   - «Organizar páginas»: diferencia deliberada. En nativo
//     el PDF se abre en Sytue CertiPDF, que ya organiza las páginas
//     (`apps/certipdf/dialogos.go`); repetir el diálogo aquí sería una segunda copia.
//
// Las versiones van en la web detrás de «Compartir enlace» y delante de lo de PDF; aquí
// también, con «Copiar enlace» en medio. Detrás de lo de PDF van «Clasificar» y
// «Resumir», y luego «Adjuntar a un correo» y «Compartir en Rooms», que llaman a la otra
// app por su esquema (entreapps.go), juntas, como en la web.

// accionMenu es una fila del menú: su rótulo, su glifo y qué hace.
type accionMenu struct {
	texto   string
	cuerpo  string       // glifo propio de Drive (`glyphs.tsx`)
	icono   iconos.Icono // o uno del catálogo
	peligro bool
	hacer   func()
}

// AccionesDe son las acciones del «⋯» de un elemento de «Mi unidad», ya filtradas. Es
// una función pura del elemento, de la conexión y de si es favorito, para que el
// guardián compare la lista sin abrir ningún menú.
//
//nolint:gocyclo // La lista del «⋯» en el orden de la web, cada entrada con su condición: el guardián la compara entera.
func (p *Pantalla) AccionesDe(el Elemento, sinRed, favorito bool) []accionMenu {
	if p.enEquipo() {
		return p.accionesEnEquipo(el, favorito)
	}
	t := func(clave string) string { return p.tr.T(clave, nil) }
	var out []accionMenu
	add := func(si bool, a accionMenu) {
		if si {
			out = append(out, a)
		}
	}
	fichero := !el.Carpeta
	add(fichero, accionMenu{texto: t("action.download"), cuerpo: glifoDescargar, hacer: func() { go p.descargar(el) }})
	add(el.Carpeta && el.ID != "" && !sinRed, accionMenu{texto: t("action.downloadZip"), cuerpo: glifoDescargar, hacer: func() {
		go p.bajarZip(nil, []string{el.ID}, el.Nombre)
	}})
	// Solo en lo que cruza el árbol —una búsqueda, «Recientes», «Favoritos»—: en una
	// carpeta ya se está en la suya.
	add(p.explor.conUbicacion() && p.ubicable(el, sinRed), accionMenu{texto: t("action.showInFolder"), cuerpo: glifoCarpeta, hacer: func() { p.mostrarEnSuCarpeta(el) }})
	add(!sinRed, accionMenu{texto: t("action.rename"), cuerpo: glifoLapiz, hacer: func() { p.pedirRenombrar(el) }})
	add(!sinRed, accionMenu{texto: t("action.move"), cuerpo: glifoMover, hacer: func() { p.pedirMover(el) }})
	add(!sinRed, accionMenu{texto: t("action.copy"), cuerpo: glifoCopia, hacer: func() { go p.copiar(el) }})
	add(!sinRed, accionMenu{texto: t("action.shareLink"), cuerpo: glifoEnlace, hacer: func() { p.pedirCompartir(el) }})
	// «Copiar enlace» es el enlace de siempre, para quien YA tiene acceso: no abre nada a
	// nadie más, así que no es «Compartir enlace». No necesita red. Un fichero sin id no
	// tiene enlace estable.
	add(el.Carpeta || el.ID != "", accionMenu{texto: t("action.copyLink"), icono: iconos.Copias, hacer: func() { p.copiarEnlace(el) }})
	// El historial es LECTURA: la web lo ofrece también sin red.
	add(fichero && el.ID != "", accionMenu{texto: t("action.versions"), cuerpo: glifoReloj, hacer: func() { p.pedirVersiones(el) }})
	// «Detalles» (detalles.go), detrás del historial como en la web. Lo reúne el servicio
	// a partir del id: sin id no hay a quién preguntar, y sin red no hay servicio.
	add(conDetalles(el, sinRed), accionMenu{texto: t("details.action"), icono: iconos.Informacion, hacer: func() { p.pedirDetalles(el) }})
	add(p.puedeOrganizar(el, sinRed), accionMenu{texto: t("pdf.organize"), cuerpo: glifoCopia, hacer: func() { p.pedirOrganizar(el) }})
	// «Abrir en Sytue PDF» va con el verbo del producto: ahí se ve, se anota, se rellena
	// y se firma. El enlace lo arma `api.RutaDeApertura`, que es el de la web.
	add(!sinRed && fichero && Extension(el.Nombre) == "pdf",
		accionMenu{texto: t("pdf.openInPdf"), cuerpo: glifoLapiz, hacer: func() { p.abrirEnSuApp(el) }})
	// Clasificar dice la etiqueta que ya lleva: es lo primero que se quiere saber antes
	// de cambiarla.
	clasificar := t("action.classify")
	if el.Etiqueta != nil {
		clasificar = p.tr.T("action.classified", i18n.Vars{"name": el.Etiqueta.Name})
	}
	add(!sinRed && fichero && el.ID != "", accionMenu{texto: clasificar, cuerpo: glifoCandado, hacer: func() { p.pedirClasificar(el) }})
	// Resumir SOLO donde hay texto que leer: sobre un .xlsx sería un menú que promete y
	// luego falla.
	add(!sinRed && p.IA != nil && EsTexto(el), accionMenu{texto: t("ai.summarize"), icono: iconos.IA, hacer: func() { p.pedirResumen(el) }})
	// Llevarse el fichero a otro producto: van juntas porque son la misma idea.
	add(!sinRed && fichero && el.ID != "", accionMenu{texto: t("action.attachToMail"), cuerpo: glifoCorreo, hacer: func() { p.adjuntarACorreo(el) }})
	add(!sinRed && el.ID != "", accionMenu{texto: t("action.shareToRooms"), cuerpo: glifoUsuarios, hacer: func() { p.compartirEnRooms(el) }})
	// «Subir a Cast»: una COPIA en Sytue Cast (el fichero se queda aquí), solo para
	// vídeos. La pantalla de Cast enseña el fichero y pide confirmar.
	add(!sinRed && SubibleACast(el), accionMenu{texto: t("action.uploadToCast"), icono: iconos.Video, hacer: func() { p.subirACast(el) }})
	clave := "action.addFavorite"
	if favorito {
		clave = "action.removeFavorite"
	}
	add(!sinRed && el.ID != "", accionMenu{texto: t(clave), icono: iconos.DriveEstrella, hacer: func() { p.alternarFavorito(el, !favorito) }})
	out = append(out, p.accionesFijar(el)...)
	add(!sinRed, accionMenu{texto: t("action.delete"), cuerpo: glifoPapelera, peligro: true, hacer: func() { go p.aLaPapelera(el) }})
	return out
}

// conDetalles dice si el «⋯» ofrece «Detalles».
func conDetalles(el Elemento, sinRed bool) bool { return !sinRed && el.ID != "" }

// menuElemento abre el «⋯» colgado de su disparador.
func (p *Pantalla) menuElemento(el Elemento, disparador fyne.CanvasObject) {
	acciones := p.conCompartir(p.AccionesDe(el, p.explor.SinRed(), p.favoritos[el.ID]), el, disparador)
	m := ui.NuevoMenu(elementosMenu(acciones)...)
	m.Rotulo = p.tr.T("action.menu", i18n.Vars{"name": el.Nombre})
	m.Mostrar(disparador)
}

// elementosMenu convierte las acciones en filas del menú compartido. `ElementoMenu` no
// tiñe un glifo propio, así que va ya con la tinta del icono de su estado: `text-muted`,
// o `danger-text` en la de peligro (el hover no la cambia).
func elementosMenu(acciones []accionMenu) []fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	out := make([]fyne.CanvasObject, 0, len(acciones))
	for _, a := range acciones {
		e := ui.NuevoElementoMenu(a.texto, a.icono, a.hacer)
		if a.cuerpo != "" {
			tinta := "text-muted"
			if a.peligro {
				tinta = "danger-text"
			}
			e.Glifo = glifoCon(a.cuerpo, iconos.TallaSM, tema.Color(tinta, v))
		}
		e.Peligro = a.peligro
		out = append(out, e)
	}
	return out
}

// menuMas es el «⋯» de la cabecera: lo que se mira de todo el Drive y el listado de la
// carpeta. Los duplicados se buscan por la huella, que el disco no da en el listado.
func (p *Pantalla) menuMas(disparador fyne.CanvasObject) {
	t := func(clave string) string { return p.tr.T(clave, nil) }
	out := []fyne.CanvasObject{ui.NuevoElementoMenu(t("files.menu.space"), iconos.BaseDeDatos, func() { p.pedirEspacio(false) })}
	if !p.enEquipo() {
		out = append(out, ui.NuevoElementoMenu(t("files.menu.duplicates"), iconos.Copias, func() { p.pedirEspacio(true) }))
	}
	out = append(out, ui.NuevoElementoMenu(t("files.menu.exportCsv"), iconos.DriveHoja, p.exportarCSV))
	if len(imagenesDe(p.explor.Visibles())) > 1 && !p.explor.SinRed() {
		out = append(out, ui.NuevoElementoMenu(t("preview.slideshow"), iconos.Reproducir, func() { p.pasarFotos() }))
	}
	m := ui.NuevoMenu(out...)
	m.Rotulo = t("action.more")
	m.Mostrar(disparador)
}

// menuMasLote es el «Más» de la barra de selección.
func (p *Pantalla) menuMasLote(disparador fyne.CanvasObject) {
	m := ui.NuevoMenu(elementosMenu(p.accionesMasLote())...)
	m.Rotulo = p.tr.T("action.more", nil)
	m.Mostrar(disparador)
}

func (p *Pantalla) accionesMasLote() []accionMenu {
	t := func(clave string) string { return p.tr.T(clave, nil) }
	sel := p.seleccionados()
	favorito := "action.addFavorite"
	if p.todosFavoritos(sel) {
		favorito = "action.removeFavorite"
	}
	out := []accionMenu{
		{texto: t(favorito), icono: iconos.DriveEstrella, hacer: p.favoritosLote},
		{texto: t("action.rename"), cuerpo: glifoLapiz, hacer: func() {
			if len(sel) == 1 {
				p.pedirRenombrar(sel[0])
				return
			}
			p.pedirRenombrarVarios(sel)
		}},
	}
	// La carpeta nace en la que está abierta: en lo que cruza el árbol no se sabría dónde.
	if !p.explor.conUbicacion() {
		out = append(out, accionMenu{texto: t("files.selection.newFolder"), cuerpo: glifoCarpeta, hacer: p.pedirCarpetaConSeleccion})
	}
	return out
}

// menuNuevo es el desplegable de «Nuevo», colgado del «+» flotante y abriendo hacia
// arriba, que abajo no cabe: «Subir» delante, que es lo que más se hace; la carpeta; tras
// el separador, los tres tipos de Sytue Docs, y tras otro, la vista de Sytue Bases, en el
// orden de la web. Antes solo había «Nueva carpeta» y para empezar un documento había que
// salir a Docs.
func (p *Pantalla) menuNuevo(disparador fyne.CanvasObject) {
	m := ui.NuevoMenu(p.elementosNuevo()...)
	m.Rotulo = p.tr.T("files.new", nil)
	m.Arriba = true // `side="top"` del Dropdown de BotonFlotante.tsx
	m.Mostrar(disparador)
}

// elementosNuevo es lo que lleva «Nuevo». «Subir» va el primero: era el botón primario de
// la cabecera. «Subir carpeta» va junto a «Carpeta», como en la web, y solo donde hay
// selector de carpetas: en el móvil `ElegirCarpeta` es nil.
func (p *Pantalla) elementosNuevo() []fyne.CanvasObject {
	if p.enEquipo() {
		return p.elementosNuevoEnEquipo()
	}
	t := func(clave string) string { return p.tr.T(clave, nil) }
	out := []fyne.CanvasObject{
		ui.NuevoElementoMenu(t("files.upload"), iconos.Subir, p.elegirYSubir),
		ui.NuevoElementoMenu(t("files.new.folder"), iconos.DriveCarpeta, p.pedirCarpeta),
	}
	if p.ElegirCarpeta != nil {
		out = append(out, ui.NuevoElementoMenu(t("files.upload.folder"), iconos.Subir, p.elegirCarpetaYSubir))
	}
	return append(append(out, p.elementosTexto()...),
		ui.NuevoSeparadorMenu(),
		ui.NuevoElementoMenu(t("files.new.document"), iconos.DriveDocumento, func() { p.nuevoDoc(api.DocText) }),
		ui.NuevoElementoMenu(t("files.new.spreadsheet"), iconos.DriveHoja, func() { p.nuevoDoc(api.DocSheet) }),
		ui.NuevoElementoMenu(t("files.new.presentation"), iconos.DrivePresentacion, func() { p.nuevoDoc(api.DocSlides) }),
		ui.NuevoSeparadorMenu(),
		// El mismo glifo de hoja que la web: lo que llega es una tabla en CSV.
		ui.NuevoElementoMenu(t("files.new.bases"), iconos.DriveHoja, p.pedirVistaDeBases),
	)
}

// pedirVistaDeBases es «Nuevo → Vista de Sytue Bases» (`importarDeBases` de la web): pide
// el token de una conexión de solo lectura concedida a Sytue Drive y deja el CSV en la
// carpeta abierta. El campo es secreto y el token no se guarda en ningún sitio: refrescar
// la vista es volver a exportarla.
func (p *Pantalla) pedirVistaDeBases() {
	if p.win == nil || p.svc == nil || p.explor.SinRed() || p.ocupado.Load() {
		return
	}
	t := func(clave string) string { return p.tr.T(clave, nil) }
	carpeta := p.carpetaActual()
	d := ui.PreguntaCon(t("files.bases.prompt"), "", t("ui.cancel"), t("files.bases.confirm"), t("ui.required"),
		ui.OpcionesPregunta{Titulo: t("files.new.bases"), Secreto: true, Lienzo: p.win.Canvas().Size()},
		func(token string) {
			if token = strings.TrimSpace(token); token != "" {
				go p.exportarVistaDeBases(carpeta, token)
			}
		})
	d.Mostrar(p.win.Canvas())
}

// exportarVistaDeBases pide al servicio el CSV y lo dice. Corre fuera de la interfaz.
// Como la web, solo dos motivos se dicen con nombre: la conexión no vale (y la salida es
// pedir otra) o no cabe (y la salida es liberar espacio); lo demás es «no se pudo».
func (p *Pantalla) exportarVistaDeBases(carpeta, token string) {
	if !p.ocupar() {
		return
	}
	defer p.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	if carpeta == "" {
		raiz, err := p.svc.Root(ctx)
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("files.bases.failed", nil), "")
			return
		}
		carpeta = raiz.ID
	}
	f, err := p.svc.ExportBasesView(ctx, carpeta, token)
	if err != nil {
		clave := "files.bases.failed"
		var e *api.Error
		switch {
		case errors.As(err, &e) && e.Status == http.StatusUnprocessableEntity && e.Code() == api.CodigoBasesConexionInvalida:
			clave = "files.bases.invalid"
		case codigo(err) == http.StatusInsufficientStorage:
			clave = "files.bases.quota"
		}
		p.avisar(ui.AvisoPeligro, p.tr.T(clave, nil), "")
		return
	}
	p.avisar(ui.AvisoExito, p.tr.T("files.bases.done", i18n.Vars{"name": f.Name}), "")
	go p.recargarVista()
}

// TituloNuevoDoc es el título con el que nace un documento creado desde Drive: el
// `DEFAULT_TITLE` del BFF de la web (`pages/api/new-doc.ts`), literal. Es un DATO que se
// guarda en el servicio y no un rótulo de pantalla, y la web lo manda así en cualquier
// idioma; si aquí se tradujera, el mismo gesto dejaría documentos con nombres distintos
// según desde dónde se hizo.
var TituloNuevoDoc = map[api.DocKind]string{
	api.DocText:   "Documento sin título",
	api.DocSheet:  "Hoja sin título",
	api.DocSlides: "Presentación sin título",
}

// nuevoDoc es el elemento del menú: se comprueba la conexión aquí, en la rutina de la
// interfaz, y la petición va aparte.
func (p *Pantalla) nuevoDoc(k api.DocKind) {
	if p.Docs == nil || p.explor.SinRed() {
		return
	}
	go p.crearDoc(k)
}

// crearDoc da de alta el documento y lo abre en su editor. Corre en su propia rutina.
//
// El editor es la PÁGINA de la web de su producto (`/calcus/edit?id=`…), que es lo que abre la
// web en una pestaña nueva: las apps nativas de Docs abren ficheros de Drive en solo
// lectura (`api.ImportarDeDrive`) y no editan un documento del servicio.
func (p *Pantalla) crearDoc(k api.DocKind) {
	if !p.ocupar() {
		return
	}
	defer p.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	d, err := p.Docs.Create(ctx, k, TituloNuevoDoc[k])
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("files.doc.failed", nil), "")
		return
	}
	_ = api.AbrirFuera(p.abridor(), api.EnlaceDocumento(p.apex(), p.org(), d.ID, d.Kind))
	// Dónde quedó, porque no es donde se estaba: un documento de Docs no tiene carpeta
	// y, sin el aviso, «Nuevo → Documento» parece no haber hecho nada al volver.
	p.avisar(ui.AvisoExito, p.tr.T("files.doc.created", nil), p.tr.T("files.doc.createdWhere", nil))
}

// ocupar es el `busy` de la web: una operación a la vez, para que dos pulsaciones seguidas
// no manden dos veces lo mismo. Devuelve false si ya había una. Se llama desde cualquier
// rutina.
func (p *Pantalla) ocupar() bool {
	if !p.ocupado.CompareAndSwap(false, true) {
		return false
	}
	enHilo(func() { p.explor.Ocupado = true; p.Repintar() })
	return true
}

func (p *Pantalla) soltar() {
	p.ocupado.Store(false)
	enHilo(func() { p.explor.Ocupado = false; p.Repintar() })
}

// formCampo es un Modal de un solo campo: su título, la etiqueta, el primario y el de
// cancelar, el campo, la pista de debajo (puede no haber) y una nota tras el grupo.
type formCampo struct {
	titulo, etiqueta, cta, cancelar string
	campo                           *ui.Entrada
	pista                           *ui.PistaCampo
	nota                            *ui.Parrafo
}

// dialogoCampo es el Modal de un solo campo de la web —«Nueva carpeta», «Renombrar»—:
// talla md, la etiqueta encima del campo, Intro envía, el primario apagado mientras el
// campo esté vacío y girando mientras se envía. Se cierra SOLO si el envío sale bien:
// un nombre repetido deja el diálogo abierto para corregirlo, como en la web.
//
// `enviar` corre fuera de la rutina de la interfaz y dice si ha ido bien.
func (p *Pantalla) dialogoCampo(titulo, etiqueta, cta string, campo *ui.Entrada, enviar func(string) bool) *ui.Dialogo {
	return p.dialogoCampoCon(formCampo{
		titulo: titulo, etiqueta: etiqueta, cta: cta,
		cancelar: p.tr.T("files.cancel", nil), campo: campo,
	}, enviar)
}

// dialogoCampoCon es dialogoCampo con pista y nota (el «Nueva unidad» de equipo).
func (p *Pantalla) dialogoCampoCon(f formCampo, enviar func(string) bool) *ui.Dialogo {
	var d *ui.Dialogo
	var confirmar *ui.Boton
	campo := f.campo
	vacio := func(s string) bool { return strings.TrimSpace(s) == "" }
	mandar := func() {
		texto := strings.TrimSpace(campo.Texto())
		if texto == "" || confirmar.Cargando {
			return
		}
		confirmar.Cargando = true
		confirmar.Refresh()
		p.enSegundoPlano(func() {
			ok := enviar(texto)
			enHilo(func() {
				confirmar.Cargando = false
				confirmar.Refresh()
				if ok {
					d.Cerrar()
				}
			})
		})
	}
	cancelar := ui.NuevoBoton(f.cancelar, func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	confirmar = ui.NuevoBoton(f.cta, mandar).Con(ui.Primario, ui.TallaMD)
	confirmar.Inerte = vacio(campo.Texto())
	campo.AlCambiar(func(s string) {
		if confirmar.Inerte != vacio(s) {
			confirmar.Inerte = vacio(s)
			confirmar.Refresh()
		}
	})
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
			mandar()
			return true
		}
		return false
	}
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, confirmar)
	var debajo []fyne.CanvasObject
	if f.pista != nil {
		debajo = append(debajo, f.pista)
	}
	cuerpo := grupoCampo(f.etiqueta, campo, debajo...)
	if f.nota != nil {
		// `mt-3` de la nota tras el grupo.
		ancho := AnchoCuerpoDialogo(ui.DialogoMD, p.explor.Ventana)
		cuerpo = container.New(&pilaSeparada{separas: []float32{0, tema.Espacio(3)}, ancho: &ancho}, cuerpo, f.nota)
	}
	d = ui.NuevoDialogo(f.titulo, cuerpo).Con(ui.DialogoMD, pie)
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	return d
}

// pedirRenombrar abre «Renombrar» con el nombre de ahora ya escrito.
func (p *Pantalla) pedirRenombrar(el Elemento) {
	if p.win == nil {
		return
	}
	titulo := "files.rename.fileTitle"
	if el.Carpeta {
		titulo = "files.rename.folderTitle"
	}
	campo := ui.NuevaEntrada(el.Nombre)
	campo.PonerTexto(el.Nombre)
	d := p.dialogoCampo(p.tr.T(titulo, nil), p.tr.T("files.rename.label", nil), p.tr.T("files.rename.cta", nil),
		campo, func(nombre string) bool { return p.renombrar(el, nombre) })
	d.Mostrar(p.win.Canvas())
}

// renombrar pide el cambio. El mismo nombre no es un cambio y cierra sin preguntar.
func (p *Pantalla) renombrar(el Elemento, nombre string) bool {
	if nombre == el.Nombre {
		return true
	}
	if !p.ocupar() {
		return false
	}
	defer p.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := p.svc.Rename(ctx, claseDe(el), el.ID, nombre); err != nil {
		clave := "files.rename.failed"
		if codigo(err) == http.StatusConflict {
			clave = "files.rename.conflict"
		}
		p.avisar(ui.AvisoPeligro, p.tr.T(clave, i18n.Vars{"name": nombre}), "")
		return false
	}
	p.avisarCon(ui.AvisoExito, p.tr.T("files.rename.done", i18n.Vars{"name": nombre}), "",
		p.alDeshacer(cambio{el: el, nombreDe: el.Nombre, nombreA: nombre}))
	go p.recargarVista()
	return true
}

// copiar hace «una copia» en el servidor: no mueve bytes, apunta al mismo contenido. Una
// carpeta se copia con todo lo que lleva dentro; en la bóveda, que el servicio no ve, se
// copia desde aquí fichero a fichero y se puede cancelar.
func (p *Pantalla) copiar(el Elemento) {
	if el.ID == "" || !p.ocupar() {
		return
	}
	defer p.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	var err error
	if el.Carpeta {
		if _, err = p.svc.CopyFolder(ctx, el.ID); errors.Is(err, api.ErrPrivateDriveOperation) {
			largo, parar := context.WithTimeout(p.vida(), 60*time.Minute)
			defer parar()
			prog := NuevoProgreso(1)
			prog.Clave, prog.Cancelar = "files.copy.progress", parar
			quitar := p.conFranja(prog)
			err = p.copiarArbol(largo, el, prog)
			quitar()
		}
	} else {
		_, err = p.svc.CopyFile(ctx, el.ID)
	}
	if errors.Is(err, context.Canceled) {
		p.avisar(ui.AvisoInfo, p.tr.T("files.copy.canceled", nil), "")
		return
	}
	if err != nil {
		clave := "files.copy.failed"
		if codigo(err) == http.StatusInsufficientStorage {
			clave = "files.copy.noSpace"
		}
		p.avisar(ui.AvisoPeligro, p.tr.T(clave, nil), "")
		return
	}
	p.avisar(ui.AvisoExito, p.tr.T("files.copy.done", i18n.Vars{"name": el.Nombre}), "")
	go p.cargarCuota()
	p.recargarVista()
}

// aLaPapelera manda un elemento a la papelera SIN preguntar: es reversible, y un diálogo
// por cada fichero que se tira es una interrupción que no compra nada. Lo que sí compra
// es poder deshacerlo desde el mismo aviso. La confirmación se queda donde no hay vuelta
// atrás, que es la purga.
func (p *Pantalla) aLaPapelera(el Elemento) {
	if !p.ocupar() {
		return
	}
	defer p.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := p.svc.Delete(ctx, claseDe(el), el.ID); err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("files.delete.failed", nil), "")
		return
	}
	var volver func()
	// Sin id no hay a qué llamar para restaurar: la papelera trabaja por id.
	if el.ID != "" && !p.esRemoto(el) { // la papelera de una nube es la del proveedor
		volver = func() { p.deshacerPapelera(el) }
	}
	p.avisarCon(ui.AvisoExito, p.tr.T("files.delete.done", i18n.Vars{"name": el.Nombre}), "", volver)
	p.recargarVista()
}

// deshacerPapelera devuelve a su carpeta lo que se acaba de tirar.
func (p *Pantalla) deshacerPapelera(el Elemento) {
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := p.svc.Restore(ctx, claseDe(el), el.ID); err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("trash.restoreFailed", nil), "")
		return
	}
	p.avisar(ui.AvisoExito, p.dicho(ctx, el), "")
	p.recargarVista()
}

// copiarEnlace deja en el portapapeles el enlace del elemento (`enlaceDe`, el mismo que se
// publica en Rooms) y lo dice. Va en la rutina de la interfaz.
func (p *Pantalla) copiarEnlace(el Elemento) {
	fyne.CurrentApp().Clipboard().SetContent(p.enlaceDe(el))
	p.avisar(ui.AvisoExito, p.tr.T("action.linkCopied", nil), "")
}

// alternarFavorito pone o quita la estrella al momento y la devuelve si el servicio no
// la acepta: el menú no tiene que esperar a la red para decir lo que la persona pidió.
// Se llama en la rutina de la interfaz, que es la dueña del mapa.
func (p *Pantalla) alternarFavorito(el Elemento, quiere bool) {
	if el.ID == "" {
		return
	}
	p.ponerFavoritos([]Elemento{el}, quiere)
	p.enSegundoPlano(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		if err := p.svc.SetFavorite(ctx, claseDe(el), el.ID, quiere); err != nil {
			enHilo(func() { p.ponerFavoritos([]Elemento{el}, !quiere) })
			p.recargarFavoritos()
			p.avisar(ui.AvisoPeligro, p.tr.T("files.favorite.failed", nil), "")
		}
	})
}

// ponerFavoritos apunta la estrella y la enseña. En «Favoritos», lo que la pierde sale de la
// lista. Se llama en la rutina de la interfaz.
func (p *Pantalla) ponerFavoritos(els []Elemento, quiere bool) {
	e := p.explor
	fuera := map[string]bool{}
	for _, el := range els {
		p.favoritos[el.ID] = quiere
		fuera[el.ID] = !quiere
	}
	if e.Plana == Favoritos && !quiere {
		e.Elementos = slices.DeleteFunc(slices.Clone(e.Elementos), func(el Elemento) bool { return fuera[el.ID] })
		for id := range fuera {
			delete(e.Seleccion, id)
		}
		if e.Fase == Exito && len(e.Elementos) == 0 {
			e.Fase = Vacia
		}
	}
	p.Repintar()
}

// recargarFavoritos vuelve a pedir la lista si es lo que se mira: al quitar una estrella que
// el servicio no aceptó, la fila ya se había ido. Corre fuera de la interfaz.
func (p *Pantalla) recargarFavoritos() {
	mirando := false
	fyne.DoAndWait(func() { mirando = p.seccion == Favoritos })
	if mirando {
		p.cargarDestacados()
	}
}

// cargarFavoritos trae los ids con estrella una vez: el menú dice «Añadir» o «Quitar»
// sin pedir nada por fila. El explorador funciona igual sin ellos.
func (p *Pantalla) cargarFavoritos() {
	if p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	favs, err := p.svc.Favorites(ctx)
	if err != nil {
		return
	}
	enHilo(func() {
		for _, x := range favs {
			p.favoritos[x.ID] = true
		}
		p.Repintar() // la lista enseña la estrella junto al nombre
	})
}

// codigo es el estado HTTP del error del servicio, o 0 si no lo es.
func codigo(err error) int {
	if e, ok := errors.AsType[*api.Error](err); ok {
		return e.Status
	}
	return 0
}

// abridor es quien delega en el sistema: el de la pantalla o, si no hay, la app.
func (p *Pantalla) abridor() api.Abridor {
	if p.App != nil {
		return p.App
	}
	return fyne.CurrentApp()
}

// apex es el dominio de la suite; vacío es producción.
func (p *Pantalla) apex() string {
	if p.Apex == "" {
		return api.ApexProd
	}
	return p.Apex
}

// org es la organización activa de la sesión, o "" sin sesión y en el guardián.
func (p *Pantalla) org() string {
	if p.Org == nil {
		return ""
	}
	return p.Org()
}

// recargarVista vuelve a pedir lo que se está viendo tras una mutación: la búsqueda si
// es lo que hay delante, la carpeta si no. Corre en su propia rutina.
//
// Con la Papelera delante —el «Deshacer» de un aviso llega hasta 10 s después y en ese
// rato se puede haber ido a ella— lo que se pide es la papelera: dejarla como estaba
// enseñaba como borrado lo ya restaurado, y «Vaciar papelera» fallaba después con ello.
// La carpeta se vuelve a pedir igualmente al volver a Mi unidad (`cargadorDe`).
func (p *Pantalla) recargarVista() {
	var busqueda, enPapelera bool
	var consulta, carpeta string
	var plana func()
	fyne.DoAndWait(func() {
		if p.enExplorador() && p.explor.esPlana() {
			plana = p.cargadorDe(p.seccion)
		}
		busqueda, consulta, carpeta = p.explor.EnBusqueda, strings.TrimSpace(p.explor.Consulta), p.carpetaActual()
		enPapelera = p.seccion == Papelera
	})
	if enPapelera {
		p.cargarPapelera()
		return
	}
	if busqueda {
		p.ejecutarBusqueda(consulta)
		return
	}
	if plana != nil {
		plana()
		p.cargarFijadas()
		return
	}
	p.cargarCarpeta(carpeta)
	p.cargarFijadas()
}

// grupoCampo es el FieldGroup de la web con su ayuda debajo: ui.GrupoCampo pone la
// etiqueta y el control, y la PistaCampo va a continuación en la misma columna
// `gap-1.5`. No se le pasa como `ayuda` porque su rótulo no parte líneas y la ayuda de
// la web sí.
func grupoCampo(etiqueta string, control fyne.CanvasObject, debajo ...fyne.CanvasObject) fyne.CanvasObject {
	g := ui.GrupoCampo(etiqueta, false, control, "", "")
	if len(debajo) == 0 {
		return g
	}
	return container.New(ui.Columna{Hueco: ui.HuecoGrupoCampo}, append([]fyne.CanvasObject{g}, debajo...)...)
}
