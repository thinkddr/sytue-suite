// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

// Sin marcador `paridad-web:` de `edit.astro` todavía: el editor abre, edita y guarda,
// pero a la cinta le faltan pestañas y al carril paneles (ver el informe de paridad).
// Declararlo portado sería fingir cobertura.

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
	"git.sytue.eu/sytue/one/apps/nucleo/coedicion"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// PausaGuardado es el `AUTOSAVE_MS`: el contenido se guarda 1,5 s después de la última
// edición. PausaReintento es el `RETRY_MS` tras un fallo de red.
const (
	PausaGuardado  = 1500 * time.Millisecond
	PausaReintento = 5 * time.Second
)

// App es Sytue Docus entero: la portada con los documentos de texto y, al abrir uno, el
// editor con el folio. Las dos son de ESTA app —en la web son `/docus/` y
// `/edit?id=` del mismo subdominio—, así que abrir un documento no lanza otra: cambia la
// pantalla de esta ventana.
type App struct {
	T     func(string, i18n.Vars) string
	loc   i18n.Locale
	Svc   *api.Docs
	Red   *offline.Monitor
	Plazo time.Duration
	// Drive son los dos Drive de la cuenta para «Guardar en Drive» (el del servidor y
	// el de la bóveda, ADR 0086); lo pone el binario al montar la cuenta del servicio.
	// nil: la entrada no sale.
	Drive *guardardrive.Destinos
	// Integraciones son las de la organización, de donde salen las conexiones de Power BI; nil, sin
	// «Insertar informe».
	Integraciones *api.Integraciones
	// Llamadas es «Llamar desde el documento»; nil, sin él.
	Llamadas *editor.Llamadas
	// Asistir es Sytue AI (`api.IA.Asistir`), con el token de la persona; nil, sin panel
	// «Asistente». Idioma es la lengua de la sesión, en la que contesta.
	Asistir func(context.Context, api.PeticionIA) (string, error)
	// AlTitulo avisa del título de la ventana: el del documento abierto, o vacío en la
	// portada (la ventana pone entonces el nombre de la app), como Calcus y Diapos.
	AlTitulo func(string)
	Idioma   string
	// EnVivo abre el canal en vivo de la coedición; sin él, lo de los demás llega por el
	// sondeo. Las pruebas lo apagan: no hay WebSocket en su servidor falso.
	EnVivo  bool
	portada *editor.Portada
	avisos  *ui.PilaAvisos
	raiz    *fyne.Container
	abierto *abierto
	// cierre son los documentos con algo sin guardar: los que espera la ventana al cerrarse.
	cierre editor.Cierre
	// lanzar corre una petición fuera del hilo de la interfaz; las pruebas la cambian
	// por una llamada directa.
	lanzar func(func())
	// programar corre f dentro de d en el hilo de la interfaz; las pruebas lo cambian.
	programar func(time.Duration, func()) func()
	// Ventana es la de la app, para «Pantalla completa». Puede ser nil (las pruebas).
	Ventana fyne.Window
	// EnlaceDoc y EnlacePublico escriben las direcciones de la web que copia «Compartir»:
	// la del documento y la de un enlace público por su token. Las pone el binario, que
	// sabe el dominio de la organización. nil: «Compartir» no sale.
	EnlaceDoc     func(id string) string
	EnlacePublico func(token string) string
	// Directorio resuelve a quién se comparte (ver editor.Compartir.Dir).
	Directorio *api.Directorio
	// AbrirArchivo es «Abrir un archivo» del menú Archivo; lo pone el binario, que es
	// quien tiene el `cargar` de «Abrir con» y el selector del sistema. nil: no sale.
	AbrirArchivo *editor.AbrirArchivo
	// Fichero son «Guardar» y «Guardar como…» en un fichero del disco: solo la edición
	// local (editor.Fichero). nil: no salen.
	Fichero *editor.Fichero
	// carpeta es dónde se dejan las descargas; las pruebas la cambian por una temporal.
	carpeta func() (string, error)
	// actor identifica esta sesión en el CRDT, como el `crypto.randomUUID()` de cada
	// pestaña de la web: el `dot` de cada guardado es (actor, contador).
	actor string
	// Reclamos dice quién ha entrado, para firmar las marcas del control de cambios
	// (`setTrackAuthor` de EditorApp.tsx). Lo pone el binario; nil, la reserva de la web.
	Reclamos func(context.Context) (autorizacion.Reclamos, error)
}

// abierto es el documento que hay en el editor: su contexto y su folio.
type abierto struct {
	app   *App
	id    string
	ctx   *editor.Contexto
	folio *Folio
	marco *editor.Marco
	// base es el registro de contenido tal y como se leyó o se guardó por última vez:
	// si en el servidor ya no es este, otro ha guardado entretanto y no se pisa.
	base api.DocContent
	// guardado son los cambios del folio que ya están en el servidor.
	guardado  int
	guardando bool
	fin       chan struct{} // se cierra al acabar el guardado en marcha
	conflicto bool
	cuenta    uint64
	cancelar  func()            // la pausa del guardado en marcha
	tit       editor.Renombrado // manda el título nuevo, tras su pausa o al salir

	comentarios *comentarios // el panel, una vez abierto

	// La coedición (`coedicion.go`): la secuencia, el reloj y la seq que se han visto, las
	// ops por carácter aún sin confirmar, quién más hay y el sondeo. forzar
	// pide guardar aunque el folio no haya cambiado: tras una fusión, el registro del
	// servidor aún tiene la vista del otro.
	co          *coedicion.CoEdicion
	lamport     uint64
	seq         int64
	pendientes  []coedicion.Op
	otros       []string
	nombres     map[string]string // los que se conocen, por identificador
	rondas      int
	sondeando   bool
	forzar      bool
	pararSondeo func()
	// El canal en vivo: cerrarlo, si está abierto (entonces no se sondea) y la última seq
	// vista, que lee la rutina del canal al reconectar.
	cerrarCanal  func()
	canalAbierto bool
	seqVista     atomic.Int64
	// Los cursores (`cursores_app.go`): el lado de escritura del canal, los de los demás
	// por su `sub`, y el ritmo del propio: cuándo salió el último y si hay uno en espera.
	canal          *api.CanalDoc
	genCanal       int
	pares          map[string]*parAjeno
	cursorEnviado  time.Time
	cursorEnEspera bool
}

// NuevaApp monta Docus. `svc` puede ser nil: la portada se pinta y no pide nada, que es
// lo que quieren los guardianes.
func NuevaApp(t func(string, i18n.Vars) string, loc i18n.Locale, svc *api.Docs) *App {
	semilla := make([]byte, 8)
	_, _ = rand.Read(semilla)
	a := &App{
		T: t, loc: loc, Svc: svc, Plazo: 30 * time.Second, EnVivo: true, avisos: ui.NuevaPilaAvisos(),
		lanzar: func(f func()) { go f() }, actor: "fyne-" + hex.EncodeToString(semilla),
	}
	a.carpeta = ficheros.Carpeta
	a.programar = func(d time.Duration, f func()) func() {
		t := time.AfterFunc(d, func() { fyne.Do(f) })
		return func() { t.Stop() }
	}
	a.cierre = editor.Cierre{Lanzar: func(f func()) { a.lanzar(f) }, Avisar: a.Avisar, Idioma: loc}
	a.portada = editor.NuevaPortada(editor.Documento, t, loc, svc)
	a.portada.Avisos = a.avisos
	a.portada.AlAbrir = a.Abrir
	a.portada.Carpeta = func() (string, error) { return a.carpeta() }
	a.raiz = container.NewStack(a.portada.Objeto(), a.avisos)
	return a
}

// Objeto es lo que se monta en la ventana.
func (a *App) Objeto() fyne.CanvasObject { return a.raiz }

// Portada es la portada, para quien necesite tocarla (la conectividad, el inicio de
// sesión).
func (a *App) Portada() *editor.Portada { return a.portada }

// Arrancar pide la primera página de la portada.
func (a *App) Arrancar() {
	editor.EngancharAtras(a.raiz, a.portada, func() bool { return a.abierto != nil }, a.Volver)
	// La tesela comparte con el mismo panel que la cabecera; los enlaces los pone quien
	// monta la app después de NuevaApp, así que se engancha aquí y no allí.
	a.portada.Compartir = nil
	if a.EnlaceDoc != nil {
		a.portada.Compartir = func(d api.Document, desde fyne.CanvasObject) {
			a.panelCompartir(d.ID, d.Title).Mostrar(desde)
		}
	}
	a.portada.Cargar()
}

func (a *App) t(clave string) string {
	if a.T == nil {
		return clave
	}
	return a.T(clave, nil)
}

// mostrar pone lo que se enseña. Al volver a la portada la barra de la suite tiene que
// saber que ya no hay barra de la app que acoger (el editor va en un armazón; la
// portada, no): sin el aviso, en el teléfono se quedaba sin su marca.
func (a *App) mostrar(o fyne.CanvasObject) {
	a.raiz.Objects[0] = o
	a.raiz.Refresh()
	ui.RecolocarBarraSuite(a.raiz)
}

// Volver cierra el documento y enseña la portada, con la lista al día: el título o la
// fecha pueden haber cambiado mientras estaba abierto.
func (a *App) Volver() {
	ab := a.abierto
	a.soltar()
	if ab != nil && ab.cerrarCanal != nil {
		// Ya, y no en la siguiente ronda del sondeo: los demás dejan de ver el cursor al salir.
		ab.cerrarCanal()
	}
	a.abierto = nil
	if ab != nil {
		editor.DejarDeEscucharRolDe(ab.ctx)
	}
	a.titulo("")
	a.mostrar(a.portada.Objeto())
	a.portada.Cargar()
}

// Desconectar corta el canal de coedición, la voz y el temporizador de guardado al
// desmontar la cuenta o cerrar la vista.
func (a *App) Desconectar() {
	CallarVoz()
	if ab := a.abierto; ab != nil {
		if ab.cancelar != nil {
			ab.cancelar()
			ab.cancelar = nil
		}
		if ab.cerrarCanal != nil {
			ab.cerrarCanal()
		}
		editor.DejarDeEscucharRolDe(ab.ctx)
	}
}

// DocumentoAbierto devuelve el id, el título y el volcado pendiente del documento abierto.
func (a *App) DocumentoAbierto() (id, titulo string, guardar func() error) {
	var ab *abierto
	fyne.DoAndWait(func() {
		ab = a.abierto
		if ab != nil {
			id, titulo = ab.id, ab.ctx.Titulo
		}
	})
	if ab == nil || id == "" {
		return "", "", nil
	}
	return id, titulo, a.guardarAntes(ab)
}

// soltar deja el documento abierto con lo que quede por guardar, su título incluido, guardándose:
// salir no es perderlo.
func (a *App) soltar() {
	CallarVoz()
	if a.abierto != nil {
		a.cierre.Soltar(a.abierto)
	}
}

// AntesDeCerrar guarda lo que falte antes de cerrar la ventana y dice si ya se puede
// ([editor.Cierre.Antes]).
func (a *App) AntesDeCerrar(seguir func()) bool {
	CallarVoz()
	return a.cierre.Antes(seguir)
}

// titulo pasa el título a la ventana, si alguien escucha.
func (a *App) titulo(s string) {
	if a.AlTitulo != nil {
		a.AlTitulo(s)
	}
}

// recargarPorRol vuelve a abrir el documento cuando el dueño me deja editarlo: el rol
// nuevo quita la franja y enciende la cinta y el guardado, sin que nadie recargue.
func (a *App) recargarPorRol(ab *abierto) {
	if a.abierto == ab {
		a.lanzar(func() { a.cargar(ab) })
	}
}

// Abrir enseña el editor con ese documento y lo pide al servicio.
func (a *App) Abrir(d api.Document) { a.AbrirID(d.ID, d.Title) }

// AbrirID abre por identificador, con el título que ya se sepa (puede ir vacío: llega
// con el documento).
func (a *App) AbrirID(id, titulo string) {
	a.soltar() // lo que hubiera abierto se guarda antes de cambiarlo por otro
	if a.AbrirArchivo.PerdioComentarios(id) {
		a.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, a.t("import.comments.title"), a.t("import.comments.description")))
	}
	a.titulo(titulo)
	ctx := &editor.Contexto{
		Tipo: editor.Documento, Documento: id, Titulo: titulo, Estado: editor.Cargando,
		Zoom: 100, Regla: true, ModoMovil: true, T: a.T, Loc: a.loc, Avisar: a.Avisar, IA: a.Asistir != nil,
	}
	folio := NuevoFolio(ctx)
	ctx.Lienzo = folio
	ctx.AjustarAlAncho = folio.AjustarAlAncho
	a.archivo(ctx)
	if w := a.Ventana; w != nil {
		ctx.PantallaCompleta = func() { w.SetFullScreen(!w.FullScreen()) }
		ctx.EnPantallaCompleta = w.FullScreen
	}
	if a.Integraciones != nil {
		ctx.ConexionesPowerBI = a.conexionesPowerBI
	}
	marco := editor.NuevoMarco(ctx, registroDocus(a.loc), a.Volver)
	ab := &abierto{id: id, ctx: ctx, folio: folio, marco: marco, app: a}
	ab.tit.Mandar = func(titulo string) error { return a.mandarTitulo(ab, titulo) }
	a.cierre.Vigilar(ab)
	delFolio := panelesDe(folio, a.T, a.loc)
	ctx.Paneles = func(p editor.Panel) fyne.CanvasObject {
		if p == editor.PanelComentarios && a.Svc != nil {
			return a.panelComentarios(ab)
		}
		if p == editor.PanelIA && a.Asistir != nil {
			return a.panelAsistente(ab)
		}
		return delFolio(p)
	}
	ctx.PanelAjustes = func() fyne.CanvasObject { return folio.PanelAjustes(a.T) }
	a.abierto = ab
	a.mostrar(marco.Montado())
	// «Reintentar» del error vuelve a pedir el mismo documento, con el título que ya se sepa.
	ab.ctx.Reintentar = func() { a.AbrirID(id, ab.ctx.Titulo) }
	if a.Svc == nil {
		return
	}
	anterior := a.cierre.Anterior(ab)
	a.lanzar(func() {
		anterior()
		a.cargar(ab)
	})
}

// archivo pone en el contexto lo que el menú Archivo ofrece en nativo: «Nuevo documento»
// (el mismo alta que «En blanco» de la portada) y «Abrir un archivo».
func (a *App) archivo(ctx *editor.Contexto) {
	if a.Svc != nil {
		ctx.Nuevo = a.portada.Crear
	}
	if a.AbrirArchivo != nil {
		ctx.Abrir = a.AbrirArchivo.Abrir
	}
}

// Avisar enseña un aviso de peligro en la pila de la ventana.
func (a *App) Avisar(titulo, texto string) {
	a.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, titulo, texto))
}

// AbrirConvertido enseña un fichero de Drive ya convertido —el enlace entrante—: sin id
// y en solo lectura, porque no es un documento de Docs y no hay dónde guardarlo.
// «Volver» lleva a la portada, como desde cualquier documento.
func (a *App) AbrirConvertido(titulo, html string) {
	a.soltar()
	o, cargar := pantallaConCarga(a.T, a.loc, a.Volver, a.archivo)
	cargar(titulo, html)
	a.abierto = nil
	a.mostrar(o)
}

// soltarCanal deja de escuchar los cambios de los demás.
func (a *App) soltarCanal(ab *abierto) {
	if ab.pararSondeo != nil {
		ab.pararSondeo()
	}
	if ab.cerrarCanal != nil {
		ab.cerrarCanal()
		ab.genCanal++      // lo que aún llegue de ese canal ya no es de este documento
		a.canalCerrado(ab) // y los cursores ajenos eran del texto de antes
	}
}

// cargar pide la ficha (título y papel) y el contenido. Corre en su propia rutina.
func (a *App) cargar(ab *abierto) {
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	doc, rol, err := a.Svc.Get(c, ab.id)
	var cont api.DocContent
	if err == nil {
		cont, err = a.Svc.Content(c, ab.id, ab.ctx.Tipo.ClaveContenido())
	}
	autor := a.autor(c)
	hayRed := a.Red == nil || a.Red.State() != offline.Offline
	fyne.Do(func() {
		if a.abierto != ab {
			return // se cerró mientras llegaba
		}
		ctx := ab.ctx
		if err != nil {
			ctx.Estado = editor.EstadoDe(err, hayRed, 1)
			// Como en la web (`status === 'error'`), un fallo al abrir cede la
			// pantalla entera al error con «Reintentar» y «Volver». Antes se recompone el
			// marco, que así quita el esqueleto de carga y para su pulso.
			ab.ctx.Refrescar()
			a.mostrar(editor.PantallaFallo(ab.ctx))
			return
		}
		ab.base = cont
		ab.base.Elementos = nil // la secuencia la lleva `co`: su JSON ocupa cien veces el texto
		ctx.Titulo = doc.Title
		a.titulo(doc.Title)
		ab.folio.Autor, ab.folio.Ajeno = autor, rol != "owner"
		ab.folio.AvisarAjena = func() {
			a.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, a.t("doc.msg.sectionProtected"), a.t("section.protect.blocked")))
		}
		if rol == "owner" {
			ab.folio.Editores = func(listo func([]Permitido)) { a.editores(ab.id, listo) }
			ab.folio.PorCorreo = a.personaPorCorreo
		}
		// Se escribe con permiso Y si el folio entiende el documento entero; si no, se
		// lee, y la franja dice por qué. El título se deja cambiar con permiso: no toca
		// el contenido.
		entendido := ab.folio.Cargar(cont.Value)
		ab.guardado, ab.conflicto, ab.forzar = 0, false, false // lo que hay en pantalla es lo del servidor
		ctx.Guardado = editor.Limpio
		a.soltarCanal(ab) // se vuelve a leer (restaurar una versión): la secuencia es otra
		if entendido && ctx.Tipo == editor.Documento {
			a.iniciarCoedicion(ab, cont)
		}
		ctx.SoloLectura = !api.CanWrite(rol) || !entendido
		if !api.CanWrite(rol) {
			// Sin permiso manda el permiso: la franja de siempre, con «Pedir acceso».
			ctx.SinMotivo()
		}
		ctx.EnLaWeb = nil
		if a.EnlaceDoc != nil {
			enlace := a.EnlaceDoc(ab.id)
			ctx.EnLaWeb = func() { _ = api.AbrirFuera(fyne.CurrentApp(), enlace) }
		}
		// La salida de la franja: pedir acceso, o concederlo si soy el dueño. El canal de
		// coedición ya está abierto para un texto entendido, y su `role` llega a `enVivo`.
		editor.EngancharPeticionEdicion(ctx, a.Svc, ab.id, rol, !entendido || ctx.Tipo != editor.Documento,
			ab.marco.Recomponer, func() { a.recargarPorRol(ab) })
		if api.CanWrite(rol) {
			ctx.AlRenombrar = func(s string) { a.renombrar(ab, s) }
		}
		ctx.EnRastreo = ab.folio.EnRastreo
		ctx.Notificar = func(tono ui.TonoAviso, titulo string) { a.avisos.Notificar(ui.NuevoAviso(tono, titulo, "")) }
		if !ctx.SoloLectura {
			ab.folio.AlEditar = func() { a.programarGuardado(ab) }
			ab.folio.AlGuardarYa = func() { a.guardarYa(ab) }
			ctx.GuardarYa = ab.folio.AlGuardarYa // el chip de la cabecera, en error
			ctx.AlternarRastreo = func() {
				ab.folio.AlternarRastreo()
				ab.marco.Recomponer()
			}
			ctx.ResolverCambios = ab.folio.ResolverCambios
			ctx.Comparar = a.comparador(ab)
		}
		// Descargar y guardar versión: con cualquier papel se descarga (la web lo deja al
		// lector); una versión la guarda quien escribe (el servicio pide editor).
		ctx.Exportar = func(f string) { a.exportar(ab, f) }
		ctx.ExportarPlantilla = func(f string) { a.exportarCon(ab, f, true) }
		// El texto sin formato se escribe aquí, del folio vivo, como en la web: vale sin red.
		ctx.DescargarTexto = func() {
			a.servicio().GuardarLocal(api.NombreDescarga(ctx.Titulo)+".txt", []byte(ab.folio.TextoPlano()))
		}
		ab.folio.GuardarFichero = a.servicio().GuardarLocal // el .svg y el .pdf de un dibujo
		ctx.Imprimir = func() { a.exportar(ab, editor.FormatoImprimir) }
		if api.CanWrite(rol) {
			ctx.Bloques = &editor.BloquesDoc{
				Svc: a.portada.Svc, Lanzar: a.lanzar, Idioma: string(a.portada.Loc),
				Colocar: func(contenido string) { ctx.Mandar(cmdBloque, contenido) },
			}
			ctx.GuardarVersion = func(etiqueta string) { a.servicio().GuardarVersion(ab.id, etiqueta) }
			ctx.RestaurarVersion = func(v api.DocVersion) { a.restaurarVersion(ab, v) }
		}
		ctx.Versiones = func(listo func([]api.DocVersion)) { a.servicio().Versiones(ab.id, listo) }
		// «Hacer una copia», con cualquier papel, como la web: guarda lo pendiente y la abre.
		ctx.HacerCopia = func(listo func()) {
			a.servicio().HacerCopia(api.Document{ID: ab.id, Kind: ctx.Tipo.Kind(), Title: ctx.Titulo}, a.guardarAntesDeCopiar(ab),
				func(d api.Document) { a.AbrirID(d.ID, d.Title) }, listo)
		}
		ctx.PlantillaOrg = &editor.PlantillaOrg{
			Servicio: a.servicio(), ID: ab.id, Idioma: string(a.portada.Loc),
			Antes: func() func() error { return a.guardarAntesDeCopiar(ab) },
		}
		a.Fichero.Enganchar(ctx, ab.id, func() func() error { return a.guardarAntesDeCopiar(ab) })
		if rol == "owner" {
			ctx.Actividad = func(antesDe int64, listo func(api.PaginaActividad, error)) {
				a.servicio().Actividad(ab.id, antesDe, listo)
			}
		}
		if a.EnlaceDoc != nil {
			ctx.Compartir = func(desde fyne.CanvasObject) { a.panelCompartir(ab.id, ab.ctx.Titulo).Mostrar(desde) }
		}
		a.servicio().EngancharGuardarEnDrive(ctx, editor.GuardarEnDrive{
			Destinos: a.Drive, ID: ab.id, Doc: editor.DocumentoDrive(doc, rol, ctx.Tipo),
			Antes:      func() func() error { return a.guardarAntesDeCopiar(ab) },
			Recomponer: ab.marco.Recomponer,
			Avisar: func(tono ui.TonoAviso, titulo, texto string) {
				a.avisos.Notificar(ui.NuevoAviso(tono, titulo, texto))
			},
		})
		a.configurarComentario(ab, rol)
		ctx.SinRed = !hayRed
		if ctx.Llamar == nil { // una vez, aunque se vuelva a leer
			a.Llamadas.Enganchar(ctx, ab.id, func() bool { return a.abierto == ab })
		}
		ctx.Estado = editor.Listo
		ab.marco.Recomponer()
	})
}

// editores busca a las personas y los grupos que editan el documento, para «Proteger sección».
func (a *App) editores(id string, listo func([]Permitido)) {
	a.lanzar(func() {
		c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
		defer cancelar()
		permisos, _, err := a.Svc.Sharing(c, id)
		if err != nil {
			return // quedan quienes ya figuran, y añadir por correo
		}
		var ids []string
		for _, p := range permisos {
			if p.Role == "editor" && p.PrincipalKind == "user" {
				ids = append(ids, p.PrincipalID)
			}
		}
		var nombres map[string]string
		if a.Directorio != nil {
			nombres = a.Directorio.Nombres(c, ids)
		}
		out := make([]Permitido, 0, len(permisos))
		for _, p := range permisos {
			switch {
			case p.Role != "editor":
			case p.PrincipalKind == "user":
				out = append(out, Permitido{ID: p.PrincipalID, Nombre: nombres[p.PrincipalID]})
			case p.PrincipalKind == "group":
				out = append(out, Permitido{ID: p.PrincipalID, Nombre: p.PrincipalID, Grupo: true})
			}
		}
		fyne.Do(func() { listo(out) })
	})
}

func (a *App) personaPorCorreo(correo string, listo func(Permitido, bool)) {
	if a.Directorio == nil || correo == "" {
		listo(Permitido{}, false)
		return
	}
	a.lanzar(func() {
		c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
		defer cancelar()
		p, err := a.Directorio.PorCorreo(c, correo)
		fyne.Do(func() { listo(Permitido{ID: p.ID, Nombre: cmp.Or(p.Nombre, p.Email)}, err == nil && p.ID != "") })
	})
}

// configurarComentario permite comentar a quien tiene ese papel, con la selección como ancla.
func (a *App) configurarComentario(ab *abierto, rol string) {
	ctx := ab.ctx
	if api.CanComment(rol) {
		// Como la web: el texto se pregunta en un diálogo y, con selección, el
		// comentario se ancla a ella con un `<mark data-comment-id>`.
		ctx.NuevoComentario = func() {
			a.nuevoComentario(ab).Preguntar(ab.marco, func(cuerpo string) { a.comentarAnclado(ab, cuerpo) })
		}
		if a.Svc.GuardaComentariosDeDibujos() {
			ab.folio.ComentarDibujo = func(id string, d destinoDibujo, cuerpo string, listo func(error)) {
				a.comentarDibujo(ab, id, d, cuerpo, listo)
			}
		}
	}
}

// autor es quien firma las marcas: el `name` y el `sub` de la sesión, con las reservas de
// `userFromClaims` (el correo, y si no «Usuario»). Sin sesión, el cero: el folio usa la
// reserva de la web.
func (a *App) autor(c context.Context) rico.Autor {
	if a.Reclamos == nil {
		return rico.Autor{}
	}
	r, err := a.Reclamos(c)
	if err != nil || r.Sub == "" {
		return rico.Autor{}
	}
	nombre := r.Name
	if nombre == "" {
		nombre = r.Email
	}
	if nombre == "" {
		nombre = "Usuario"
	}
	return rico.Autor{Nombre: nombre, ID: r.Sub}
}

// renombrar programa el cambio de título tras la pausa de la web. Un título en blanco
// no se manda (`setTitle` hace lo mismo): el documento se queda con el que tenía.
func (a *App) renombrar(ab *abierto, titulo string) {
	if titulo = strings.TrimSpace(titulo); titulo == "" {
		return
	}
	a.titulo(titulo)
	a.ponerGuardado(ab, editor.Sucio)
	ab.tit.Cambio(titulo)
}

// mandarTitulo es la petición que la pausa de renombrar deja para el final.
func (a *App) mandarTitulo(ab *abierto, titulo string) error {
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	err := a.Svc.Rename(c, ab.id, titulo)
	fyne.Do(func() {
		if err != nil {
			a.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, a.t("rename.error"), ""))
		}
		switch {
		case a.abierto != ab:
		case err != nil:
			a.ponerGuardado(ab, editor.FalloAlGuardar)
		case a.sinNadaPropio(ab):
			// «Guardado» solo si tampoco queda contenido por guardar (`useDocument.ts`).
			a.ponerGuardado(ab, editor.Limpio)
		}
	})
	return err
}

// ponerGuardado cambia el chip de la cabecera.
func (a *App) ponerGuardado(ab *abierto, g editor.Guardado) { ab.marco.PonerGuardado(g) }

// programarGuardado es el autoguardado: tras cada edición el chip dice «Cambios sin
// guardar» y el contenido sale [PausaGuardado] después de la última.
func (a *App) programarGuardado(ab *abierto) {
	if ab.conflicto {
		return
	}
	if !ab.guardando {
		a.ponerGuardado(ab, editor.Sucio)
	}
	if ab.cancelar != nil {
		ab.cancelar()
	}
	ab.cancelar = a.programar(PausaGuardado, func() { a.guardar(ab) })
}

// guardarYa es Ctrl/Cmd+S: adelanta el guardado programado, y el chip lo cuenta.
func (a *App) guardarYa(ab *abierto) {
	if ab.cancelar != nil {
		ab.cancelar()
		ab.cancelar = nil
	}
	a.guardar(ab)
}

// guardar manda el HTML por el camino de la web —un `set` del registro `doc:html`— con
// la comprobación de delante: si otro ha guardado entretanto, NO se pisa su trabajo; el
// chip dice que no se pudo guardar y lo escrito se queda en pantalla.
//
// autoritativo=true: es lo que manda la web cuando quien guarda no lleva la secuencia por
// carácter (`coedicion.ts`); sin la marca, un navegador abierto seguiría fusionando sobre
// un texto que ya no existe.
//
// Con la secuencia por carácter (`coedicion.go`) no hay conflicto que señalar: lo de los
// demás se fusiona. Este camino queda para un documento de antes con alguien más dentro,
// que no se puede sembrar a dos.
func (a *App) guardar(ab *abierto) {
	ab.cancelar = nil
	if enviar := a.preparar(ab); enviar != nil {
		a.lanzar(func() { _ = enviar() }) //nolint:errcheck // el resultado lo recoge guardadoHecho
	}
}

// preparar deja listo, en el hilo de la interfaz, el guardado de lo que falte y da el envío, que va
// fuera de él; nil si no hay nada que mandar o ya se está guardando.
func (a *App) preparar(ab *abierto) func() error {
	if a.Svc == nil || ab.guardando || ab.conflicto || ab.ctx.SoloLectura || a.sinNadaPropio(ab) {
		return nil
	}
	html, n := ab.folio.Serializar(), ab.folio.Cambios()
	ab.guardando, ab.forzar, ab.fin = true, false, make(chan struct{})
	a.ponerGuardado(ab, editor.Guardando)
	if ab.conCoedicion() {
		return a.loteCoedicion(ab, html, n)
	}
	ab.cuenta++
	dot, base := api.DocDot{Actor: a.actor, Counter: ab.cuenta}, ab.base
	return func() error {
		c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
		defer cancelar()
		res, err := a.Svc.SaveChecked(c, ab.id, ab.ctx.Tipo.ClaveContenido(), html, base, dot, true)
		fyne.Do(func() { a.guardadoHecho(ab, n, res, err) })
		return err
	}
}

// guardadoHecho recoge la respuesta del guardado en el hilo de la interfaz.
func (a *App) guardadoHecho(ab *abierto, n int, res api.DocContent, err error) {
	ab.guardando = false
	close(ab.fin)
	var rechazo *api.Error
	switch {
	case errors.Is(err, api.ErrDocConflicto):
		ab.conflicto = true
		a.ponerGuardado(ab, editor.FalloAlGuardar)
	case a.abierto == ab && errors.As(err, &rechazo) && rechazo.Code() == "protected":
		// Lo escrito toca una sección que solo editan otros: el servicio no se queda con nada,
		// así que se vuelve a lo suyo y se dice (`adoptarServidor`).
		a.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, a.t("doc.msg.sectionProtected"), a.t("doc.msg.sectionProtectedDesc")))
		a.recargarPorRol(ab)
	case err != nil:
		ab.forzar = true // lo fusionado de los demás tampoco ha llegado al registro
		a.ponerGuardado(ab, editor.FalloAlGuardar)
		if editor.Reintentable(err) {
			// También con el documento ya cerrado: lo escrito sigue sin guardar.
			ab.cancelar = a.programar(PausaReintento, func() { a.guardar(ab) })
		}
	default:
		ab.base, ab.guardado = res, n
		if ab.folio.Cambios() != n {
			// Se siguió escribiendo mientras se guardaba: lo nuevo sale en la próxima pausa.
			a.programarGuardado(ab)
			return
		}
		a.ponerGuardado(ab, editor.Limpio)
		a.fusionar(ab) // lo que llegó de los demás mientras se escribía
	}
}

// ID, Debe y Volcar son [editor.PorGuardar].
func (ab *abierto) ID() string { return ab.id }

// Debe suma lo del documento y lo del título.
func (ab *abierto) Debe() uint64 {
	if ab.ctx.SoloLectura || ab.app.sinNadaPropio(ab) {
		return ab.tit.Debe()
	}
	return uint64(ab.folio.Cambios()) + 1 + ab.tit.Debe() //nolint:gosec // G115: una cuenta de cambios
}

// Volcar guarda el documento y el título.
func (ab *abierto) Volcar() error { return errors.Join(ab.app.volcar(ab), ab.tit.Volcar()) }

// volcar guarda lo pendiente y espera, fuera del hilo de la interfaz. Con un guardado en marcha
// espera a que acabe: dos a la vez leerían la misma base y mandarían dos veces las mismas letras.
func (a *App) volcar(ab *abierto) error {
	for {
		var enviar func() error
		var fin chan struct{}
		var err error
		fyne.DoAndWait(func() {
			if ab.cancelar != nil {
				ab.cancelar()
				ab.cancelar = nil
			}
			switch enviar = a.preparar(ab); {
			case enviar != nil:
			case ab.guardando:
				fin = ab.fin
			case ab.conflicto && !a.sinNadaPropio(ab):
				err = errSinGuardar
			}
		})
		if fin == nil {
			if enviar != nil {
				err = enviar()
			}
			return err
		}
		<-fin
	}
}

// exportar es «Descargar como…»: guarda antes lo pendiente —el servicio serializa desde
// SU estado, y un autoguardado en cola exportaría una versión anterior a lo que se ve—,
// pide el formato y lo deja en la carpeta de descargas, sin pisar nada que ya esté allí.
func (a *App) exportar(ab *abierto, formato string) {
	a.exportarCon(ab, formato, false)
}

// errSinGuardar: hay cambios en pantalla que no se pueden guardar (un conflicto con otra persona).
var errSinGuardar = errors.New("docus: cambios sin guardar")

// guardarAntes es el guardado de lo pendiente antes de que el servicio lea el documento para
// descargarlo. Con un conflicto se descarga lo que tiene el servicio, que es lo que hay.
func (a *App) guardarAntes(ab *abierto) func() error {
	return func() error {
		if err := a.volcar(ab); !errors.Is(err, errSinGuardar) {
			return err
		}
		return nil
	}
}

// guardarAntesDeCopiar es guardarAntes para «Hacer una copia»: con un conflicto, lo
// escrito no llega al servicio y la copia saldría sin ello, así que no se copia y se
// avisa (`makeCopy` de la web: «copia: cambios sin guardar»).
func (a *App) guardarAntesDeCopiar(ab *abierto) func() error {
	return func() error { return a.volcar(ab) }
}

func (a *App) exportarCon(ab *abierto, formato string, plantilla bool) {
	if a.Svc == nil || ab.ctx.Exportando != "" {
		return
	}
	ab.ctx.Exportando = formato
	ab.marco.Recomponer()
	antes := a.guardarAntes(ab)
	descargar := a.servicio().Descargar
	if plantilla {
		descargar = a.servicio().DescargarPlantilla
	}
	descargar(ab.id, ab.ctx.Titulo, ab.ctx.Tipo, formato, antes, func() {
		ab.ctx.Exportando = ""
		ab.marco.Recomponer()
	})
}

// servicio son las acciones comunes de los editores contra el servicio de Docs.
func (a *App) servicio() editor.Servicio {
	return editor.Servicio{
		Svc: a.Svc, Dir: a.Directorio, Plazo: a.Plazo, T: a.T, Lanzar: a.lanzar, Carpeta: a.carpeta,
		Avisar: func(tono ui.TonoAviso, titulo string) { a.avisos.Notificar(ui.NuevoAviso(tono, titulo, "")) },
	}
}

// comparador es lo que «Comparar documentos» necesita de este documento.
func (a *App) comparador(ab *abierto) *editor.Comparador {
	c := &editor.Comparador{
		Servicio: a.servicio(), ID: ab.id,
		Ahora: func() (string, string) { return ab.folio.doc.HTML(), ab.folio.autor().Nombre },
		Poner: ab.folio.PonerComparacion,
	}
	if a.AbrirArchivo != nil {
		c.Importar, c.Elegir = a.AbrirArchivo.Importar, a.AbrirArchivo.Elegir
	}
	return c
}

// restaurarVersion devuelve el documento a esa versión y lo vuelve a leer. No destruye
// nada: el servicio añade las operaciones que llevan hasta ella, y el estado de ahora
// queda en el historial.
func (a *App) restaurarVersion(ab *abierto, v api.DocVersion) {
	if a.Svc == nil {
		return
	}
	a.servicio().RestaurarVersion(ab.id, v, func() {
		// Lo que hubiera sin guardar se descarta a propósito: se ha pedido volver a otra
		// versión, y guardarlo después la pisaría.
		if ab.cancelar != nil {
			ab.cancelar()
			ab.cancelar = nil
		}
		a.lanzar(func() { a.cargar(ab) })
	})
}

// panelCompartir es el panel de «Compartir» de un documento, el de la cabecera y el de
// la tesela de la portada.
func (a *App) panelCompartir(id, titulo string) *editor.Compartir {
	return &editor.Compartir{
		T: a.T, Svc: a.Svc, ID: id, Titulo: titulo,
		Enlace: a.EnlaceDoc(id), EnlacePublico: a.EnlacePublico,
		Avisos: a.avisos, Lanzar: a.lanzar, Plazo: a.Plazo, Dir: a.Directorio, Idioma: a.loc,
	}
}
