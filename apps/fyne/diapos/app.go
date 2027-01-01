// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// App es Sytue Diapos entero: la portada con las presentaciones (`DocList.tsx` con
// `?kind=presentation`, la del cromo compartido) y, al abrir una, el editor. En la web
// son `/diapos/` y `/diapos/edit?id=` del mismo subdominio, así que abrir no lanza
// otra ventana: cambia la pantalla de esta.
type App struct {
	T      func(string, i18n.Vars) string
	Idioma i18n.Locale
	// Slides abre y guarda las presentaciones; nil, la app solo enseña lo que le den.
	Slides *api.Slides
	Plazo  time.Duration
	// Drive son los dos Drive de la cuenta para «Guardar en Drive» (el del servidor y
	// el de la bóveda, ADR 0086); lo pone el binario al montar la cuenta del servicio.
	// nil: la entrada no sale.
	Drive *guardardrive.Destinos
	// Llamadas es «Llamar desde el documento»; nil, sin él.
	Llamadas *editor.Llamadas
	// ElegirImagen y ElegirMedio son los selectores del sistema que se le pasan al
	// editor: el de «Imagen» y el de «Subir fichero…» de Multimedia.
	ElegirImagen editor.SelectorImagen
	ElegirMedio  func(listo func(nombre string, datos []byte, grande bool))
	// AlTitulo avisa del título del documento abierto (la ventana lo pone).
	AlTitulo func(string)
	// AbrirArchivo es «Abrir un archivo» del menú Archivo y de la portada; lo pone el
	// binario, que es quien sabe abrir el selector y convertir.
	AbrirArchivo *editor.AbrirArchivo
	// Fichero son «Guardar» y «Guardar como…» en un fichero del disco: solo la edición
	// local (editor.Fichero). nil: no salen.
	Fichero *editor.Fichero
	// Carpeta es dónde se dejan las descargas; nil, la del sistema.
	Carpeta func() (string, error)
	// EnlaceDoc y EnlacePublico escriben las direcciones de la web que copia «Compartir»,
	// y Directorio resuelve a quién se comparte: los mismos que Docus y Calcus. Sin
	// EnlaceDoc no hay «Compartir».
	EnlaceDoc     func(id string) string
	EnlacePublico func(token string) string
	Directorio    *api.Directorio
	// Asistir es Sytue AI (`api.IA.Asistir`), con el token de la persona; nil, sin panel
	// «Asistente».
	Asistir func(context.Context, api.PeticionIA) (string, error)
	// Cast es «Presentar con Cast»: el cliente de Sytue Cast y cómo se abre su página de
	// emisión (el `DocID` lo pone la app al abrir). Nil, sin esa orden en la cinta.
	Cast *Cast
	// Almacen guarda lo que la web deja en `localStorage` (el tamaño de las notas del
	// moderador), por persona; lo cumple `sesion.PorPersona`. Nil, no se recuerda.
	Almacen Almacen

	portada *editor.Portada
	avisos  *ui.PilaAvisos
	raiz    *fyne.Container
	abierta *abierta
	// lanzar corre una petición fuera del hilo de la interfaz; las pruebas la cambian
	// por una llamada directa.
	lanzar func(func())
	// cierre son las presentaciones con algo sin guardar: las que espera la ventana al cerrarse.
	cierre editor.Cierre
}

// abierta es la presentación del editor, con lo que hace falta para guardarla.
type abierta struct {
	id    string // "" si no vive en el servicio
	ctx   *editor.Contexto
	ed    *Editor
	marco *editor.Marco
	doc   *Documento // nil si no vive en el servicio (un fichero, una conversión)
	auto  *Autoguardado
	// cambios cuenta los cambios y guardados, los que había al empezar el último guardado que
	// no ha fallado. Solo los toca el hilo de la interfaz: un guardado que termina con cambios
	// nuevos detrás deja el chip en «sin guardar», como la web («si se tecleó durante el
	// vuelo, sigue dirty»).
	cambios, guardados uint64
	// sobre son las contraseñas de protección que lleva el guardado en marcha: se leen con el
	// modelo, para que la de una protección recién puesta no salga antes que ella y se pierda.
	sobre model.Proteccion
	// tit manda el título nuevo, tras su pausa o al salir.
	tit editor.Renombrado
	// comentarios es el panel, una vez abierto, y orden, el de las diapositivas que nombra.
	comentarios *editor.Comentarios
	orden       []string
}

// ID, Debe y Volcar son [editor.PorGuardar].
func (ab *abierta) ID() string { return ab.id }

// sinGuardar cuenta los cambios de la presentación si alguno no está guardado, o se está
// guardando ahora.
func (ab *abierta) sinGuardar() uint64 {
	if ab.auto == nil || ab.cambios == ab.guardados && ab.ctx.Guardado != editor.Guardando {
		return 0
	}
	return ab.cambios + 1
}

// Debe suma lo de la presentación y lo del título.
func (ab *abierta) Debe() uint64 { return ab.sinGuardar() + ab.tit.Debe() }

// Volcar guarda la presentación y el título.
func (ab *abierta) Volcar() error {
	var auto *Autoguardado
	fyne.DoAndWait(func() {
		if ab.sinGuardar() > 0 {
			auto = ab.auto
		}
	})
	var err error
	if auto != nil {
		err = auto.Volcar()
	}
	return errors.Join(err, ab.tit.Volcar())
}

// NuevaApp monta Diapos. `docs` y `slides` pueden ser nil: la portada se pinta y no pide
// nada, que es lo que quieren los guardianes.
func NuevaApp(t func(string, i18n.Vars) string, loc i18n.Locale, docs *api.Docs, slides *api.Slides) *App {
	a := &App{
		T: t, Idioma: loc, Slides: slides, Plazo: 30 * time.Second, avisos: ui.NuevaPilaAvisos(),
		lanzar: func(f func()) { go f() },
	}
	a.cierre = editor.Cierre{Lanzar: func(f func()) { a.lanzar(f) }, Avisar: a.Avisar, Idioma: loc}
	a.portada = editor.NuevaPortada(editor.Presentacion, t, loc, docs)
	a.portada.Avisos = a.avisos
	a.portada.AlAbrir = func(d api.Document) { a.AbrirID(d.ID, d.Title) }
	a.portada.Carpeta = func() (string, error) {
		if a.Carpeta == nil {
			return ficheros.Carpeta()
		}
		return a.Carpeta()
	}
	a.raiz = container.NewStack(a.portada.Objeto(), a.avisos)
	return a
}

// Objeto es lo que se monta en la ventana.
func (a *App) Objeto() fyne.CanvasObject { return a.raiz }

// Portada es la portada, para quien la tenga que tocar (el inicio de sesión).
func (a *App) Portada() *editor.Portada { return a.portada }

// Editor es el lienzo de la presentación abierta, o nil en la portada.
func (a *App) Editor() *Editor {
	if a.abierta == nil {
		return nil
	}
	return a.abierta.ed
}

// Contexto es el del editor abierto, o nil en la portada.
func (a *App) Contexto() *editor.Contexto {
	if a.abierta == nil {
		return nil
	}
	return a.abierta.ctx
}

// Arrancar pide la primera página de la portada.
func (a *App) Arrancar() {
	editor.EngancharAtras(a.raiz, a.portada, func() bool { return a.abierta != nil }, a.Volver)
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

// mostrar pone lo que se enseña. Al volver a la portada la barra de la suite tiene que
// saber que ya no hay barra de la app que acoger (el editor va en un armazón; la
// portada, no): sin el aviso, en el teléfono se quedaba sin su marca.
func (a *App) mostrar(o fyne.CanvasObject) {
	a.raiz.Objects[0] = o
	a.raiz.Refresh()
	ui.RecolocarBarraSuite(a.raiz)
}

func (a *App) titulo(t string) {
	if a.AlTitulo != nil {
		a.AlTitulo(t)
	}
}

// Volver cierra la presentación —guardando lo que quedara— y enseña la portada, con la
// lista al día.
func (a *App) Volver() {
	ab := a.abierta
	a.soltar()
	a.abierta = nil
	if ab != nil {
		editor.DejarDeEscucharRolDe(ab.ctx)
	}
	a.titulo("")
	a.mostrar(a.portada.Objeto())
	a.portada.Cargar()
}

// Desconectar detiene escuchas y autoguardados al desmontar la cuenta o cerrar la vista.
func (a *App) Desconectar() {
	if ab := a.abierta; ab != nil {
		if ab.auto != nil {
			ab.auto.Parar()
		}
		editor.DejarDeEscucharRolDe(ab.ctx)
	}
}

// DocumentoAbierto devuelve el id, el título y el volcado pendiente de la presentación abierta.
func (a *App) DocumentoAbierto() (id, titulo string, guardar func() error) {
	fyne.DoAndWait(func() {
		if ab := a.abierta; ab != nil {
			id, titulo = ab.id, ab.ctx.Titulo
			guardar = a.guardarAntes(ab)
		}
	})
	return id, titulo, guardar
}

// soltar termina lo que se escribía en la presentación abierta y adelanta su guardado:
// lo último no se pierde por cerrarla —o cambiarla por otra— antes del reloj.
func (a *App) soltar() {
	if ab := a.abierta; ab != nil {
		ab.ed.TerminarEscritura()
		a.cierre.Soltar(ab)
	}
}

// AntesDeCerrar guarda lo que falte antes de cerrar la ventana, lo que se esté escribiendo incluido,
// y dice si ya se puede ([editor.Cierre.Antes]).
func (a *App) AntesDeCerrar(seguir func()) bool {
	if a.abierta != nil {
		a.abierta.ed.TerminarEscritura()
	}
	return a.cierre.Antes(seguir)
}

// Avisar enseña un aviso de peligro en la pila de la ventana.
func (a *App) Avisar(titulo, texto string) {
	a.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, titulo, texto))
}

// nueva monta el cromo del editor con el lienzo de Diapos, «cargando».
func (a *App) nueva(id, titulo string) *abierta {
	a.soltar() // lo que hubiera abierto se guarda antes de cambiarlo por otra
	ctx := &editor.Contexto{Tipo: editor.Presentacion, Titulo: titulo, Estado: editor.Cargando, Zoom: 100, T: a.T}
	// El menú Archivo en nativo: «Nuevo» es el mismo alta que «En blanco» de la portada
	// (una presentación vacía, con el tema por defecto de la web) y «Abrir…» el del
	// binario.
	if a.portada.Svc != nil {
		ctx.Nuevo = a.portada.Crear
	}
	if a.AbrirArchivo != nil {
		ctx.Abrir = a.AbrirArchivo.Abrir
	}
	ed := NuevoEditor(ctx)
	ed.Idioma = a.Idioma
	ed.Almacen, ed.Lanzar = a.Almacen, a.lanzar
	ed.ElegirImagen, ed.ElegirMedio, ed.ElegirSubtitulos = a.ElegirImagen, a.ElegirMedio, ElegirSubtitulos
	ctx.Lienzo = ed
	ctx.Notificar = func(tono ui.TonoAviso, titulo string) { ed.Avisos().Notificar(ui.NuevoAviso(tono, titulo, "")) }
	ab := &abierta{id: id, ctx: ctx, ed: ed}
	// El «Asistente» del carril: el panel de los editores sobre la presentación, si hay
	// Sytue AI detrás (sin ella la web no lo ofrece).
	ctx.IA = a.Asistir != nil
	ia := docus.PanelIA{Ctx: ctx, Asistir: a.Asistir, Idioma: string(a.Idioma), Lanzar: a.lanzar}
	ctx.Paneles = panelesDe(ed, func(p editor.Panel) fyne.CanvasObject {
		switch {
		case p == editor.PanelIA && ctx.IA:
			return ia.Objeto(ed)
		case p == editor.PanelComentarios && id != "" && a.portada.Svc != nil:
			return a.panelComentarios(ab)
		}
		return nil
	})
	marco := editor.NuevoMarco(ctx, Registro(ed), a.Volver)
	cromo := ctx.Refrescar
	ctx.Refrescar = func() { cromo(); ed.Refrescar() }
	ab.marco = marco
	ab.tit.Mandar = func(titulo string) error { return a.mandarTitulo(ab, titulo) }
	a.cierre.Vigilar(ab)
	a.abierta = ab
	a.mostrar(container.NewStack(marco.Montado(), ed.Avisos()))
	return ab
}

// AbrirID abre la presentación `id` del servicio: el enlace `sytue-slides:/edit?id=…`
// y lo que se pulse en la portada.
func (a *App) AbrirID(id, titulo string) {
	ab := a.nueva(id, titulo)
	// «Reintentar» del error vuelve a pedir la misma presentación.
	ab.ctx.Reintentar = func() { a.AbrirID(id, titulo) }
	if a.Slides == nil {
		return
	}
	anterior := a.cierre.Anterior(ab)
	a.lanzar(func() {
		anterior()
		c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
		defer cancelar()
		ap, err := Abrir(c, a.Slides, id)
		fyne.Do(func() {
			if a.abierta != ab {
				return // se cerró mientras llegaba
			}
			if err != nil {
				slog.Warn("diapos: no se pudo abrir la presentación", "id", id, "error", err)
				ab.ctx.Estado = EstadoDe(err)
				ab.ctx.Refrescar()
				return
			}
			a.configurarAbierta(ab, id, ap)
		})
	})
}

func (a *App) configurarAbierta(ab *abierta, id string, ap Apertura) {
	ab.doc = ap.Doc
	if ap.Escribir {
		ab.ctx.Bloques = &editor.BloquesDoc{
			Svc: a.portada.Svc, Lanzar: a.lanzar, Idioma: string(a.Idioma), Colocar: ab.ed.InsertarBloque,
		}
		ab.ctx.Temas = &editor.TemasDoc{
			Svc: a.portada.Svc, Lanzar: a.lanzar, DocID: id,
			Guardar: func() error {
				fyne.DoAndWait(ab.ed.TerminarEscritura)
				if ab.auto != nil {
					return ab.auto.Volcar()
				}
				return nil
			},
			Recargar: func() {
				if ab.auto != nil {
					ab.auto.Parar()
				}
				a.AbrirID(id, ap.Titulo)
			},
		}
	}
	if a.Cast != nil {
		ab.ed.Cast = &Cast{Cliente: a.Cast.Cliente, DocID: id, Abrir: a.Cast.Abrir}
	}
	ab.ed.Otras = a.otras(ab)
	ab.ed.Medios = mediosDelDocumento(a.Slides.Docs(), id)
	if api.CanComment(ap.Rol) {
		ab.ctx.NuevoComentario = func() { a.preguntarComentario(ab) }
	}
	ab.ctx.EnLaWeb = nil
	if a.EnlaceDoc != nil {
		enlace := a.EnlaceDoc(id)
		ab.ctx.EnLaWeb = func() { _ = api.AbrirFuera(fyne.CurrentApp(), enlace) }
	}
	// Antes de cargar: el dueño toca lo bloqueado de una presentación protegida.
	ab.ed.Propietario = ap.Rol == "owner"
	a.poner(ab, ap.Titulo, ap.Contenido, ap.Escribir, func(modelo string) error { return a.guardarModelo(ab, modelo) })
	if ap.Escribir {
		ab.ctx.AlRenombrar = func(s string) { a.renombrar(ab, s) }
	}
	a.archivo(ab, id, ap.Escribir)
	if ap.Rol == "owner" {
		ab.ctx.Actividad = func(antesDe int64, listo func(api.PaginaActividad, error)) {
			a.servicio().Actividad(id, antesDe, listo)
		}
	}
	a.servicio().EngancharGuardarEnDrive(ab.ctx, editor.GuardarEnDrive{
		Destinos: a.Drive, ID: id,
		Doc:        guardardrive.Documento{Ancla: ap.Ancla, EsDueno: ap.Rol == "owner", Titulo: ap.Titulo, Kind: api.DocSlides},
		Antes:      func() func() error { return a.guardarAntes(ab) },
		Recomponer: ab.ctx.Refrescar,
		Avisar: func(tono ui.TonoAviso, titulo, texto string) {
			a.avisos.Notificar(ui.NuevoAviso(tono, titulo, texto))
		},
	})
	// La salida de la franja. Diapos no coedita: el canal se abre solo para oír
	// que el rol ha cambiado, y entonces se vuelve a abrir la presentación.
	editor.EngancharPeticionEdicion(ab.ctx, a.portada.Svc, id, ap.Rol, true, ab.ctx.Refrescar, func() {
		if a.abierta == ab {
			a.AbrirID(id, ap.Titulo)
		}
	})
}

// guardarAntes es lo que hay que guardar antes de que el servicio lea la presentación
// (exportar, hacer una copia): nil si no hay nada pendiente. También tras un guardado
// fallido, que deja lo último sin guardar, o con uno en marcha; y si vuelve a fallar
// devuelve el error, para que no salga una copia sin los últimos cambios que parezca buena
// (como Calcus y como `makeCopy` de la web).
func (a *App) guardarAntes(ab *abierta) func() error {
	ab.ed.TerminarEscritura()
	if ab.sinGuardar() == 0 {
		return nil
	}
	return ab.auto.Volcar
}

// guardarAhora vuelca lo pendiente; corre fuera del hilo de la interfaz.
func (a *App) guardarAhora(ab *abierta) {
	if ab.auto != nil {
		ab.auto.Ahora()
	}
}

// archivo engancha lo que el menú Archivo y Colaboración piden al servicio, con la
// pieza común de los editores (`editor.Servicio`): descargar con cualquier papel, como
// la web; guardar y restaurar versiones quien escribe; y el historial.
func (a *App) archivo(ab *abierta, id string, escribe bool) {
	if a.portada.Svc == nil {
		return
	}
	ctx := ab.ctx
	srv := a.servicio()
	ctx.Exportar = func(f string) { a.exportar(ab, id, f) }
	ctx.ExportarPlantilla = func(f string) { a.exportarCon(ab, id, f, true, model.ImpresionDiapos{}) }
	ctx.Imprimir = func() { a.preguntarImpresion(ab, id) }
	// Las notas del orador se escriben aquí, del modelo vivo, como en la web: valen sin red.
	ctx.DescargarNotas = func() {
		texto := NotasComoTexto(ab.ed.Modelo().Diapos, func(n int) string {
			return ctx.Traducir("slides.number", i18n.Vars{"n": n})
		})
		srv.GuardarLocal(api.NombreDescarga(ctx.Titulo)+".txt", []byte(texto))
	}
	ctx.Versiones = func(listo func([]api.DocVersion)) { srv.Versiones(id, listo) }
	// «Hacer una copia», con cualquier papel, como la web: guarda lo pendiente y la abre.
	ctx.HacerCopia = func(listo func()) {
		srv.HacerCopia(api.Document{ID: id, Kind: api.DocSlides, Title: ctx.Titulo}, a.guardarAntes(ab),
			func(d api.Document) { a.AbrirID(d.ID, d.Title) }, listo)
	}
	ctx.PlantillaOrg = &editor.PlantillaOrg{
		Servicio: srv, ID: id, Idioma: string(a.Idioma), Antes: func() func() error { return a.guardarAntes(ab) },
	}
	a.Fichero.Enganchar(ctx, id, func() func() error { return a.guardarAntes(ab) })
	a.Llamadas.Enganchar(ctx, id, func() bool { return a.abierta == ab })
	if escribe {
		ctx.GuardarVersion = func(etiqueta string) { srv.GuardarVersion(id, etiqueta) }
		ctx.RestaurarVersion = func(v api.DocVersion) {
			// Lo que hubiera sin guardar se descarta a propósito: se ha pedido volver a
			// otra versión, y guardarlo después la pisaría.
			if ab.auto != nil {
				ab.auto.Parar()
			}
			srv.RestaurarVersion(id, v, func() { a.AbrirID(id, ctx.Titulo) })
		}
	}
	if a.EnlaceDoc != nil {
		ctx.Compartir = func(desde fyne.CanvasObject) { a.panelCompartir(id, ctx.Titulo).Mostrar(desde) }
	}
}

// panelCompartir es el panel de «Compartir» de un documento, el de la cabecera y el de
// la tesela de la portada.
func (a *App) panelCompartir(id, titulo string) *editor.Compartir {
	return &editor.Compartir{
		T: a.T, Svc: a.portada.Svc, ID: id, Titulo: titulo,
		Enlace: a.EnlaceDoc(id), EnlacePublico: a.EnlacePublico,
		Avisos: a.avisos, Lanzar: a.lanzar, Plazo: a.Plazo, Dir: a.Directorio, Idioma: a.Idioma,
	}
}

// servicio son las acciones compartidas de los editores, con la pila de avisos de aquí.
func (a *App) servicio() editor.Servicio {
	return editor.Servicio{
		Svc: a.portada.Svc, Dir: a.Directorio, Plazo: a.Plazo, T: a.T, Lanzar: a.lanzar, Carpeta: a.Carpeta,
		Avisar: func(tono ui.TonoAviso, titulo string) { a.avisos.Notificar(ui.NuevoAviso(tono, titulo, "")) },
	}
}

// exportar es «Descargar como…»: guarda antes lo que falte —el servicio exporta desde
// SU estado— y apaga las descargas del menú mientras se genera.
func (a *App) exportar(ab *abierta, id, formato string) {
	a.exportarCon(ab, id, formato, false, model.ImpresionDiapos{})
}

// exportarCon exporta como plantilla o, el PDF, con lo elegido en «Imprimir la presentación».
func (a *App) exportarCon(ab *abierta, id, formato string, plantilla bool, que model.ImpresionDiapos) {
	if ab.ctx.Exportando != "" {
		return
	}
	ab.ctx.Exportando = formato
	ab.marco.Recomponer()
	antes := a.guardarAntes(ab)
	srv := a.servicio()
	srv.Diapos = que
	descargar := srv.Descargar
	if plantilla {
		descargar = srv.DescargarPlantilla
	}
	descargar(id, ab.ctx.Titulo, editor.Presentacion, formato, antes, func() {
		ab.ctx.Exportando = ""
		ab.marco.Recomponer()
	})
}

// AbrirImportado enseña la presentación que el servicio ha convertido de un fichero —un
// .odp o un .pptx pulsado en Drive, o uno de la máquina— en SOLO LECTURA: es una
// conversión y no un documento de Docs, y lo escrito encima no tendría dónde guardarse.
// Dice que no, sin tocar la pantalla, si lo convertido no es una presentación; quien
// llama cae entonces a la web.
func (a *App) AbrirImportado(imp api.Importado) error {
	if imp.Kind != api.DocSlides {
		return fmt.Errorf("diapos: %q no es una presentación (%s)", imp.Title, imp.Kind)
	}
	fyne.Do(func() {
		a.AbrirContenido(imp.Title, imp.Content, false, nil)
		a.abierta.ed.Medios = mediosDeFichero(imp.Media)
	})
	return nil
}

// AbrirContenido enseña una presentación que no viene del servicio: un fichero del
// disco (que se guarda con `guardar`) o una conversión de Drive (sin dónde guardarse:
// `guardar` nil y en solo lectura).
func (a *App) AbrirContenido(titulo, contenido string, escribir bool, guardar func(string) error) {
	ab := a.nueva("", titulo)
	a.poner(ab, titulo, contenido, escribir, guardar)
}

// Fallo deja el editor en el estado de un fallo al abrir (sin permiso, sin conexión…).
func (a *App) Fallo(e editor.Estado) {
	ab := a.nueva("", "")
	ab.ctx.Estado = e
	ab.ctx.Refrescar()
}

// poner enseña el contenido y engancha el autoguardado. `escribir` es el permiso; el
// lienzo añade el suyo: lo que no entiende entero no se deja tocar.
func (a *App) poner(ab *abierta, titulo, contenido string, escribir bool, guardar func(string) error) {
	entendido := ab.ed.Cargar(contenido)
	ab.ctx.Titulo, ab.ctx.Estado, ab.ctx.Guardado = titulo, editor.Listo, editor.Limpio
	ab.ctx.SoloLectura = !entendido || !escribir || guardar == nil
	// Con permiso y sin entenderla, la franja dice qué no sabe editar y lleva a la web; sin
	// permiso, o sin dónde guardar (una conversión), la de siempre.
	if !entendido && escribir && guardar != nil {
		ab.ctx.NoSabeEditar("diapos", ab.ed.NoEntendido())
	} else {
		ab.ctx.SinMotivo()
	}
	a.titulo(titulo)
	if ab.ctx.SoloLectura {
		// Lo que no se puede guardar no arma reloj ni cuenta cambios.
		ab.ed.AlCambiar, ab.auto, ab.ctx.GuardarYa = nil, nil, nil
		ab.ctx.Refrescar()
		return
	}
	// El chip de la cabecera, en error: guarda ya, fuera del hilo de la interfaz.
	ab.ctx.GuardarYa = func() { a.lanzar(func() { a.guardarAhora(ab) }) }
	ab.guardados = ab.cambios
	var antes uint64
	ab.auto = &Autoguardado{
		Espera: AutoguardadoMS * time.Millisecond,
		Guardar: func() error {
			// El modelo se lee en el hilo de la interfaz, que es el único que lo toca;
			// la red va aquí, fuera de él.
			var modelo string
			fyne.DoAndWait(func() {
				modelo, antes, ab.guardados = ab.ed.Serializar(), ab.guardados, ab.cambios
				ab.sobre = ab.ed.Sobre()
				ab.marco.PonerGuardado(editor.Guardando)
			})
			return guardar(modelo)
		},
		AlTerminar: func(err error) {
			fyne.Do(func() {
				switch {
				case err != nil:
					slog.Warn("diapos: no se pudo guardar", "error", err)
					// Sigue pendiente: se reintenta solo, y al volver, descargar o cerrar.
					ab.guardados = antes
					ab.marco.PonerGuardado(editor.FalloAlGuardar)
					if editor.Reintentable(err) {
						ab.auto.En(editor.ReintentoMS * time.Millisecond)
					}
				case ab.cambios > ab.guardados:
					ab.marco.PonerGuardado(editor.Sucio)
				default:
					ab.marco.PonerGuardado(editor.Limpio)
				}
			})
		},
	}
	ab.ed.AlCambiar = func() {
		ab.cambios++
		ab.auto.Cambio()
	}
	ab.ctx.Refrescar()
}

// guardarModelo manda la presentación con las contraseñas de su protección, que se olvidan al
// llegar; si el servidor la rechaza por ella, se vuelve a lo que él tiene.
func (a *App) guardarModelo(ab *abierta, modelo string) error {
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	err := ab.doc.Guardar(model.ConProteccion(c, &ab.sobre), modelo)
	if codigo := editor.RechazoProteccion(err); codigo != "" {
		return a.adoptarServidor(ab, codigo)
	}
	if err == nil {
		fyne.DoAndWait(func() { ab.ed.sobre.Olvidar(ab.sobre) })
	}
	return err
}

// adoptarServidor es el de `useDocument` de la web: el servidor rechazó el cambio por la
// protección, así que lo que el lienzo enseña ya no es el documento. Se olvida la contraseña,
// se vuelve a lo que tiene el servidor y se dice por qué. Si no se puede releer, el error deja
// el cambio sin guardar y el siguiente intento lo vuelve a probar.
func (a *App) adoptarServidor(ab *abierta, codigo string) error {
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	contenido, err := ab.doc.Releer(c)
	if err != nil {
		return err
	}
	fyne.DoAndWait(func() {
		if a.abierta == ab {
			ab.ed.Adoptar(contenido)
			ab.guardados = ab.cambios
		}
		titulo := "slides.msg.protected"
		if codigo == "protection_password" {
			titulo = "sheet.msg.wrongPassword"
		}
		a.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, a.T(titulo, nil), a.T("sheet.msg.protectionDenied", nil)))
	})
	return nil
}

// renombrar programa el cambio de título tras la pausa de la web. Un título en blanco
// no se manda (`setTitle` hace lo mismo): el documento se queda con el que tenía.
func (a *App) renombrar(ab *abierta, titulo string) {
	if titulo = strings.TrimSpace(titulo); titulo == "" || ab.doc == nil {
		return
	}
	ab.ctx.Titulo = titulo
	ab.marco.PonerGuardado(editor.Sucio)
	ab.tit.Cambio(titulo)
}

func (a *App) mandarTitulo(ab *abierta, titulo string) error {
	c, cancelar := context.WithTimeout(context.Background(), a.Plazo)
	defer cancelar()
	err := ab.doc.Renombrar(c, titulo)
	fyne.Do(func() {
		if err != nil {
			a.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, a.T("rename.error", nil), ""))
		}
		if a.abierta != ab {
			return
		}
		switch {
		case err != nil:
			ab.ctx.Guardado = editor.FalloAlGuardar
		case ab.ctx.Guardado == editor.Sucio && ab.cambios == ab.guardados:
			// «Guardado» solo si tampoco queda contenido por guardar (`useDocument.ts`).
			ab.ctx.Guardado = editor.Limpio
		}
		a.titulo(titulo)
		ab.ctx.Refrescar()
	})
	return err
}
