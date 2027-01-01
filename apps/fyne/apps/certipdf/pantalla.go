// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/certificados"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
La PANTALLA de CertiPDF (`PdfApp.tsx`): la cinta arriba y, debajo, el documento o el
estado que toque.

Los estados van en un solo sitio ([Pantalla.cuerpo]) y no repartidos por cada trozo.
Se reutiliza [editor.Estado] —los mismos seis, exportados y sin dependencias— para el
vocabulario, pero NO se pintan como el `EmptyState` del editor: la web de este producto
tiene los suyos, escritos a mano en `PdfApp.tsx`:

  - cargando: la rueda de 16 y `pdf.loading` en `text-sm text-text-muted`, centrados;
  - sin documento (error de apertura, sin conexión, sesión caducada): la frase en
    `text-danger-text`, «Reintentar» a un clic y la salida al lado;
  - contraseña: el formulario de `PideContrasena`;
  - certificado: el de `PideCertificado` (certificado.go).

Lo PESADO —las hojas, su desplazamiento, los dibujos que ya llegaron— se construye UNA
vez por documento y se conserva entre recomposiciones: elegir una herramienta rehace la
cinta, no el documento, y el desplazamiento no vuelve arriba.
*/

// TraductorVars es el traductor con variables (`{size}`, `{n}`): la misma firma que
// `(*i18n.Translator).T`, así que `cmd/` pasa el método tal cual.
type TraductorVars = func(clave string, vars i18n.Vars) string

// Pantalla es la vista completa de un PDF abierto.
type Pantalla struct {
	estadoVisor   // vista.go
	vistaDividida // ventanas.go

	t     Traductor
	tv    TraductorVars
	barra *Barra
	// panel es la columna lateral; se rehace cuando cambia el documento.
	panel *PanelLateral

	// Estado es cuál de los seis se pinta.
	Estado editor.Estado
	// PideClave enseña el formulario de contraseña, con ErrorClave debajo si la última
	// no valía.
	PideClave  bool
	ErrorClave string
	// PideCertificado enseña el de abrir con certificado (Adobe.PubSec), con el mismo
	// ErrorClave debajo; cert es lo que lleva entre recomposiciones (certificado.go).
	PideCertificado bool
	cert            *pideCertificado
	abriendoCert    bool
	// Contenido es lo que devolvió `op: contenido`. Nil mientras no haya llegado.
	Contenido *Contenido
	// Aviso es la franja verde de «hecho»; Error, la roja. Los dos YA traducidos.
	Aviso, Error string
	// borrarCompartido quita la copia temporal de lo último que se compartió.
	borrarCompartido func()
	// noEstaba es el aviso de la última página escrita que no existe.
	noEstaba string
	// porEnfocar es el turno, más uno, del campo de la página que coge el foco en cuanto se
	// dibuje: 0, ninguno. Y sinResaltar, que no se pinta de color lo que se puede rellenar.
	porEnfocar  int
	sinResaltar bool
	// relectura cuenta las veces que se ha pedido el documento: una de antes puede llegar después.
	relectura int
	// seguirEn es el campo de la página en el que se estaba al volver a leer el documento.
	seguirEn *campoHoja
	// preguntandoRespuestas es que ya se pregunta qué hacer con lo no guardado.
	preguntandoRespuestas bool
	// Copia es la ruta de la copia que dejó la última operación, para abrirla.
	Copia string
	// Trabajando es que hay una operación en vuelo; Progreso es el texto junto a la rueda
	// desde `sm:` (p. ej. preparar las páginas para imprimir).
	Trabajando bool
	Progreso   string
	// PanelAbierto es el cajón, que solo cuenta por debajo de [Estrecho].
	PanelAbierto bool

	// AlVolver es la salida de la cinta; AlAbrirRuta abre otro PDF de Drive (la copia);
	// AlReintentar vuelve a traer el fichero cuando ni siquiera llegó.
	AlVolver     func()
	AlAbrirRuta  func(ruta string)
	AlReintentar func()
	// AlTitulo dice cómo se llama el documento, para el título de la ventana.
	AlTitulo func(nombre string)
	// AlEntrar abre el inicio de sesión de Sytue ID (sin sesión). Nil: no se ofrece.
	AlEntrar func()
	// AlCrear crea un PDF en blanco y AlElegir abre uno del disco: la portada y el grupo
	// «Archivo» de la cinta. AlPlantilla crea uno desde una plantilla, AlEscanear convierte
	// fotos en un PDF, y AlPegar, lo copiado: solo en la portada. Nil: no se ofrecen.
	AlCrear, AlPlantilla, AlElegir, AlEscanear, AlPegar func()
	// AlAbrirLocal abre un PDF de la máquina como «Abrir un archivo»: por aquí vuelve el
	// firmado de la aplicación de firma. Nil: no vuelve solo.
	AlAbrirLocal func(ruta string)

	// paleta es en la que están sus funciones, y dejarPaleta las quita (funciones.go).
	paleta      *ui.PaletaDeLaSuite
	dejarPaleta func()

	// Portada es lo que se ve sin documento; la monta PonerPortada.
	Portada *Portada
	// dialogo es el diálogo de la cinta que se ve, si hay uno.
	dialogo *dialogoAbierto
	// peticion es la de firma que alguien me ha hecho sobre ESTE PDF y sigue
	// pendiente; sinEntregar, el firmado que no se llegó a entregar (pedirfirma.go).
	peticion    *api.PDFPeticionFirma
	sinEntregar string
	// bloqueando es la franja pidiendo confirmar «Bloquear» (ADR 0059).
	bloqueando bool
	// porEntregar es la petición del documento que se firmó FUERA (la aplicación
	// oficial): el firmado vuelve abriéndose como otro documento, y al abrirlo se entrega.
	porEntregar *api.PDFPeticionFirma
	// IA es el cliente del servicio de IA, el del Asistente. Nil: sus consultas dicen
	// que no se ha podido.
	IA *api.IA
	// Asistir es la IA que la persona configuró ella misma en ESTE equipo (la edición
	// local, apps/fyne/PLAN-EDICION-LOCAL.md P-08). Con ella, el Asistente la usa en vez
	// de IA y sin la barrera del documento privado: quien decide a quién se envía es la
	// persona. Nil: como siempre, IA.
	Asistir func(context.Context, api.PeticionIA) (string, error)
	// RutaDeReciente es la ruta con que se abre un PDF de la portada. Nil: el de la
	// carpeta «PDF» de Drive. En local, la ruta del fichero en el disco (P-11).
	RutaDeReciente func(api.File) string
	// Almacenes son los certificados del sistema con que se firma en dos pasos
	// (certificados.DelSistema). Nil: la firma con certificado es solo la de fichero.
	Almacenes func() []certificados.Almacen
	// SelloDeTiempo es la autoridad de sellado que elige la persona en la edición local
	// (P-05). Nil: la decide el servicio, como siempre.
	SelloDeTiempo *AjusteSello
	// Anclas son los certificados de confianza que la persona carga de una carpeta en la
	// edición local (P-06). Nil: los del despliegue, como siempre.
	Anclas *AjusteAnclas
	// Revocacion es si la persona quiere que la revocación que el PDF no trae se pregunte
	// en línea en la edición local (ADR 0093). Nil: lo decide el servicio, como siempre.
	Revocacion *AjusteRevocacion
	// NotaOCR dice, ya traducido, dónde se reconoce el texto en la edición local (el OCR
	// del equipo o el modelo de la persona). Nil o "": la nota del servicio.
	NotaOCR func() string
	// Rubrica es la firma dibujada que la persona pidió recordar en su cuenta («Recordar
	// mi firma»): se pone sola en el lienzo de «Firmar a mano», y firmar la guarda o la
	// olvida (firmar.go). Nil: no se ofrece; la edición local no tiene cuenta.
	Rubrica RubricaGuardada

	// Autor es el nombre de quien anota, que firma lo que pone (`autor` de la web).
	Autor string
	// Idioma es el de la interfaz, con el que se lee en voz alta.
	Idioma string

	doc        *Documento
	claveUsada string
	textos     [][]Fragmento

	// Lo marcado sobre las hojas y todavía sin aplicar, y el tipo del próximo campo.
	zonas   []ZonaCensura
	censura enCensura
	// comentarios son los elegidos en una página, en el orden en que se eligieron.
	comentarios []int
	// medio es el vídeo o el sonido elegido con su herramienta, y medioNuevo, la página, más uno,
	// del que se acaba de poner: se elige al volver a leer el documento.
	medio      string
	medioNuevo int
	// campos son los elegidos con la herramienta de campos, de una página.
	campos []campoElegido
	// duplicando: los que traiga de más el documento que se está leyendo se eligen.
	duplicando bool
	// puestas son las imágenes del documento, con su herramienta, y objetos, también sus formas,
	// con la suya; arrastre es lo que hace esa con el puntero.
	puestas, objetos objetosDelVisor
	// elegirVarios: cada toque suma a lo elegido, o quita de ello, hasta que se suelta todo.
	elegirVarios bool
	arrastre     arrastreDeObjetos
	// bloques son sus textos, con la suya; escribe, el que se está escribiendo, y ultima, la letra
	// del último que se cambió, con la que empieza otro.
	bloques puestosDelVisor[TextoPuesto]
	escribe *escritura
	ultima  TextoPuesto
	// marcoEnfocado: lo elegido tenía el teclado al volver a leer el documento.
	marcoEnfocado bool
	// propiedades es el panel abierto con cómo se ven los comentarios elegidos; nil, ninguno.
	propiedades *propiedadesDeComentarios
	// sugeridas es la lista de lo escrito en otros formularios (entradasdeformulario.go).
	sugeridas ui.Sugerencias
	// zonaEnfocada: lo tenía lo que se ha quitado, y le toca al que venía detrás.
	zonaEnfocada bool
	camposNuevos []CampoMarcado
	tipoCampo    string
	// tramos son los `<text>` de cada página ya pedida, para seleccionar (`seleccion.go`).
	tramos         map[int][]TramoTexto
	pidiendoTramos map[int]bool
	// versionTramos cambia cada vez que se tiran: lo que llegue de antes no vale.
	versionTramos int
	// copiable es el texto seleccionado con la mano, lo que copia Ctrl+C.
	copiable string

	// Lo que se conserva entre recomposiciones, además de las ventanas.
	//
	// comparada son dos documentos uno al lado del otro, que tapan el abierto.
	comparada *vistaComparada
	// sombraCajon es el `shadow-xl` del cajón en estrecho.
	sombraCajon *ui.Sombra
	// cajonCapa es la superposición a pantalla completa del panel lateral en estrecho
	// (`max-lg:fixed max-lg:inset-y-0 max-lg:left-0 max-lg:z-[var(--z-modal)]` en Paneles.tsx).
	cajonCapa      *ui.Flotante
	cajonContenido fyne.CanvasObject
	cajonPanelRef  *PanelLateral
	imagenes       map[int]image.Image
	viejas         map[int]image.Image // las de antes del último cambio, que se ven mientras llegan
	chicas         map[int]image.Image // las de lejos que no caben: dibujoslejanos.go
	encogiendo     bool
	fallidas       map[int]bool
	pidiendo       map[int]bool
	escala         float64 // la escala a la que están pedidas las imágenes: escalaDe dice la de cada una
	tanda          int     // cambia cuando se tiran y se piden otras
	ctxTanda       context.Context
	pararTanda     context.CancelFunc // nil si en esta tanda no se ha pedido nada
	visor          *fyne.Container
	raiz           *fyne.Container
	// dudosas son las palabras que hay que repasar en la copia que se acaba de reconocer, y
	// repasarEn, la que se abre para eso.
	dudosas   struct{ en, cuantas string }
	repasarEn string
	// enVarios es lo último buscado en varios documentos (buscarenvarios.go), y buscarEn, el
	// hallazgo suyo que se va a ver en el que se está abriendo.
	enVarios    *tandaBuscada
	buscarEn    *porBuscar
	indiceTexto *motor.IndiceDeTexto
	usarIndice  *bool
	// mismoDibujo es el documento al que se le ha cambiado algo que no se dibuja: lo dibujado vale.
	mismoDibujo *Documento
	leidos      destinosLeidos
	articulos   enArticulos
	// marco es la pantalla del documento: la cinta y el cuerpo. Es SIEMPRE el mismo y se
	// le cambian los hijos; uno nuevo en cada recomposición no se volvía a colocar hasta
	// el siguiente cambio de medida y las hojas se quedaban con el zoom de antes.
	marco *fyne.Container
	// portal es donde se pintan las pistas de la cinta, encima de todo (ver ui.Pista).
	portal *fyne.Container
	// ancho es el de la última colocación: decide si una franja parte en dos líneas.
	ancho float32
	// ctx es el de las peticiones al motor. Es de la PANTALLA y no de quien abrió el
	// documento: la apertura acaba y el documento sigue pidiendo páginas.
	ctx context.Context
	// atajos son los Ctrl+tecla registrados, por su tecla (los prueba el guardián sin
	// pasar por el lienzo, que en el de pruebas no despacha atajos).
	atajos map[fyne.KeyName]func()
	// dibujando es la hoja con algo a medio dibujar por puntos.
	dibujando *Hoja
	// altura es la del próximo volumen, como se escribe en campoAltura.
	altura      string
	campoAltura *ui.Entrada
	// medir guarda la escala por página (/VP y editadas) y la calibración en curso (medir.go).
	medir medicion
	// trasRed lo llama la pantalla al terminar de atender una respuesta del motor, ya en
	// el hilo de la interfaz. Es para las pruebas: esperar a él ordena la memoria.
	trasRed func()
}

// NuevaPantalla monta CertiPDF. `tv` traduce; no se guarda ningún texto a pelo.
func NuevaPantalla(tv TraductorVars) *Pantalla {
	t := func(clave string) string { return tv(clave, nil) }
	p := &Pantalla{t: t, tv: tv, Estado: editor.Cargando, vistaDividida: nuevaVistaDividida(), ctx: context.Background(), tipoCampo: "texto"}
	p.barra = NuevaBarra(t)
	p.portal = container.NewWithoutLayout()
	p.barra.Portal = p.portal
	p.barra.AlCambiar = func() {
		if p.barra.Herramienta == Goma {
			p.verComentarios(true) // no se borra lo que no se ve
		}
		p.Recomponer()
	}
	p.barra.AlCambiarEscala = p.ponerEscalaEscrita
	p.barra.AlConfirmarEscala = p.Recomponer
	p.barra.AlIrA, p.barra.AlNoEncontrar = p.irAEscrita, p.paginaDesconocida
	p.barra.AlZoom = p.CambiarZoom
	p.barra.AlAjuste, p.barra.AlPonerZoom = p.PonerAjuste, p.PonerZoom
	p.barra.AlDosPaginas = func(v bool) { p.DosPaginas = v; p.encuadrar() }
	p.barra.AlLeer = p.leer
	p.barra.AlVolver = func() {
		if p.AlVolver == nil {
			return
		}
		if !p.PreguntarSiHayRespuestas(p.AlVolver) {
			p.AlVolver()
		}
	}
	p.barra.AlPanel = func(v bool) { p.PanelAbierto = v; p.Recomponer() }
	p.barra.AlPulsarDialogo = p.abrirDialogo
	p.barra.AlDescargar, p.barra.AlImprimir = p.descargar, p.imprimir
	if ui.PuedeCompartir() {
		p.barra.AlCompartir = p.compartir
	}
	p.barra.AlDescargarTexto, p.barra.AlResumen, p.barra.AlCopiarPagina = p.descargarTexto, p.descargarResumen, p.copiarPagina
	p.montarVista()
	return p
}

// Barra es la cinta, para que quien monta la ventana pueda cablear sus diálogos.
func (p *Pantalla) Barra() *Barra { return p.barra }

// Cerrar detiene la voz, las tareas del documento abierto y cualquier renderizado en curso.
func (p *Pantalla) Cerrar() {
	p.Callar()
	p.dejarDocumento()
}

// Objeto es lo que se mete en la ventana.
func (p *Pantalla) Objeto() fyne.CanvasObject {
	if p.raiz == nil {
		p.raiz = container.NewStack()
		p.recomponer()
	}
	return p.raiz
}

// Recomponer rehace la pantalla. Lo llama cualquier cosa que cambie el estado.
func (p *Pantalla) Recomponer() {
	if p.raiz == nil {
		return
	}
	if e := p.escribe; e != nil && !e.saliendo && p.barra.Herramienta != EditarTexto {
		e.salir(nil)
	}
	p.pedirCensura()
	p.con(p.activa, p.recomponer)
	p.raiz.Refresh()
}

func (p *Pantalla) recomponer() {
	b := p.barra
	if c := p.Contenido; c != nil {
		b.Total, b.Rotulos = c.Total, c.rotulosQueDicen()
		// `puedeAnotar` de `Barra.tsx`, literal.
		b.PuedeAnotar = c.Permisos.Anotar || !c.Permisos.SoloConClaveDeDueno
		b.PuedeImprimir = puedeImprimir(c.Permisos)
	}
	b.SinImpresion = sinImpresion()
	p.alRecomponer()
	p.lecturaAlDia()
	p.alCambiarPaginaEscala()
	b.Pagina, b.Zoom, b.Ajuste, b.DosPaginas = p.PaginaActual, p.Zoom, p.Ajuste, p.DosPaginas
	b.EnColumna = p.enColumna() != nil
	if b.EnColumna {
		b.Zoom = p.letra()
	}
	b.Trabajando, b.Progreso, b.PanelAbierto, b.Ancho = p.Trabajando, p.Progreso, p.PanelAbierto, p.ancho
	b.AlNuevo, b.AlAbrir = p.AlCrear, p.AlElegir
	if !p.enDocumento() || !p.enCajon() {
		// Antes de recolocar el panel en la columna de escritorio (o de salir del
		// documento), se retira la capa del cajón para que el panel no cuelgue de dos
		// padres a la vez.
		p.cerrarCajon()
	}
	if p.comparada != nil && p.enDocumento() {
		p.raiz.Objects = []fyne.CanvasObject{p.comparada.raiz, p.portal}
		return
	}
	p.tintasAlDia()
	cuerpo := p.cuerpo()
	if p.enDocumento() {
		p.sincronizarHojas()
		p.etiquetasAlDia()
		p.seguirTintas()
		defer p.recogerFocoDeCensura()
		defer p.recogerFocoDeArticulos()
		// La cinta se acaba de rehacer: una pista que estuviera abierta es de un botón
		// que ya no está y no recibirá nunca su MouseOut.
		p.portal.Objects = nil
		if p.marco == nil {
			p.marco = container.New(&marcoPantalla{p: p})
		}
		p.marco.Objects = []fyne.CanvasObject{b.Objeto(), cuerpo}
		p.raiz.Objects = []fyne.CanvasObject{p.marco, p.portal}
		if p.soloLaHoja {
			p.raiz.Objects = []fyne.CanvasObject{p.marco, p.barritaDeLectura(), p.portal}
		}
		p.marco.Refresh()
		b.trasComponer()
		if p.enCajon() {
			p.abrirCajon()
		}
		return
	}
	// Sin documento no hay cinta: `PdfApp` devuelve el estado a pantalla completa.
	p.raiz.Objects = []fyne.CanvasObject{cuerpo}
}

// enDocumento es si hay un documento que enseñar, con su cinta.
func (p *Pantalla) enDocumento() bool {
	return !p.PideClave && !p.PideCertificado && p.Contenido != nil
}

// ClavesDelEstado son las claves de catálogo que pinta un estado: el título y la
// descripción, esta vacía si no la hay. Es la MISMA tabla que se pinta, así que el
// guardián no puede quedarse mirando una copia.
func ClavesDelEstado(e editor.Estado) (titulo, descripcion string) {
	switch e {
	case editor.Cargando:
		return "pdf.loading", ""
	case editor.Vacio:
		return "pdf.list.heading", "pdf.list.empty"
	case editor.Error:
		// `pdf.retry` es la salida, y la tiene que haber: casi todo lo que trae aquí
		// es pasajero —la red, el servicio—.
		return "pdf.error.open", "pdf.retry"
	case editor.SinConexion:
		// «Sin conexión» y «la sesión ha caducado» piden cosas OPUESTAS: esperar, o
		// volver a entrar. Por eso no comparten frase.
		return "pdf.error.offline", "pdf.retry"
	case editor.SinPermiso:
		// El 403: hay sesión, pero no para ESTE fichero. Volver a entrar no lo arregla.
		return "forbidden.title", "pdf.retry"
	case editor.SinSesion:
		// El 401: la web redirige al inicio de sesión; aquí se ofrece el botón.
		return "pdf.error.session", "account.signIn"
	case editor.Listo:
	}
	return "", ""
}

// cuerpo son los estados. Un estado que se pinta igual que otro es un estado que no
// existe para quien lo mira.
func (p *Pantalla) cuerpo() fyne.CanvasObject {
	if p.PideClave {
		return nuevoFormularioClave(p.t, p.ErrorClave, p.enviarClave)
	}
	if p.PideCertificado {
		return p.formularioCertificado()
	}
	if p.Contenido != nil {
		return p.documento()
	}
	titulo, _ := ClavesDelEstado(p.Estado)
	switch p.Estado {
	case editor.Cargando:
		return p.cargando()
	case editor.Vacio:
		if p.Portada != nil {
			return p.Portada.Objeto()
		}
		return ui.NuevoVacio(p.t("pdf.list.heading"), p.t("pdf.list.empty"))
	case editor.Error, editor.SinConexion, editor.SinPermiso, editor.SinSesion:
		frase := p.Error
		if frase == "" {
			frase = p.t(titulo)
		}
		return p.sinDocumento(frase)
	case editor.Listo:
	}
	return ui.NuevoVacio(p.t("pdf.list.heading"), p.t("pdf.list.empty"))
}

// cargando es `flex h-full items-center justify-center gap-3 text-sm text-text-muted`
// con la rueda de 16 delante del rótulo.
func (p *Pantalla) cargando() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return container.New(centradoEnTodo{},
		container.New(filaCentrada{hueco: tema.Espacio(3)},
			ui.NuevaRueda(16, "text-muted", v),
			ui.NuevoRotulo(p.t("pdf.loading"), tema.TextoSM, ui.Normal, "text-muted")))
}

// sinDocumento es el `!contenido` de `PdfApp.tsx`: la frase en `text-danger-text
// max-w-sm text-sm`, y debajo «Reintentar» (`bg-primary text-on-primary rounded-md px-3
// py-1.5 text-sm font-medium`) y la salida (`text-accent-text text-sm underline`), con
// `gap-3` entre todo. Era `bg-accent text-accent-text`: los dos son la tinta oscura de
// la casa (800 y 700), y el rótulo no se leía (1,3:1).
func (p *Pantalla) sinDocumento(frase string) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	reintentar := NuevaAccion(p.t("pdf.retry"), p.Reintentar)
	if p.Estado == editor.SinSesion && p.AlEntrar != nil {
		// Sin sesión, reintentar da el mismo 401: lo que sirve es entrar, y al volver
		// se reintenta solo.
		reintentar = NuevaAccion(p.t("account.signIn"), p.AlEntrar)
	}
	reintentar.Escalon, reintentar.PX, reintentar.PY = tema.TextoSM, tema.Espacio(3), tema.Espacio(1.5)
	reintentar.Fondo, reintentar.FondoEncima, reintentar.Tinta = "primary", "primary-hover", "on-primary"
	reintentar.Inerte = p.Estado == editor.Cargando
	volver := "pdf.back"
	if p.barra.DesdeDrive {
		volver = "pdf.backToDrive"
	}
	salida := ui.NuevoEnlace(p.t(volver), tema.TextoSM, ui.Normal, "accent-text", p.barra.AlVolver)
	// `max-w-sm`: 24rem con raíz16, 384 px.
	texto := ui.NuevoParrafo(frase, tema.TextoSM, ui.Normal, "danger-text", v).A(24 * tema.Rem)
	return container.New(centradoEnTodo{relleno: tema.Espacio(6)},
		container.New(ui.Columna{Hueco: tema.Espacio(3), Encaja: true},
			texto, container.New(filaCentrada{hueco: tema.Espacio(3)}, reintentar, salida)))
}

// centradoEnTodo pone su único hijo centrado en el hueco, a su tamaño mínimo, con un
// relleno alrededor (`p-6`).
type centradoEnTodo struct{ relleno float32 }

func (c centradoEnTodo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+2*c.relleno, m.Height+2*c.relleno)
}

func (c centradoEnTodo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
	objs[0].Resize(m)
}

// documento es el visor: las franjas de aviso, y debajo el panel y las hojas.
func (p *Pantalla) documento() fyne.CanvasObject {
	if p.visor == nil {
		p.montarVisor()
	}
	partes := []fyne.CanvasObject{}
	for _, f := range append([]fyne.CanvasObject{p.franjaAviso(), p.franjaPeticion(), p.franjaRespuestas(), p.franjaCampos(), p.franjaTextos(), p.franjaImagenes(), p.franjaMedios(), p.franjaObjetos(), p.franjaCensura(), p.franjaMedir(), p.franjaDibujo()}, p.franjasDeVista()...) {
		if f != nil {
			partes = append(partes, f)
		}
	}
	p.panel.PaginaActual = p.PaginaActual
	// Con el cajón abierto en estrecho, el panel está en el cajón: un objeto no puede
	// estar en dos sitios, así que en la columna queda un hueco (que ahí no se ve).
	var columna fyne.CanvasObject = canvas.NewRectangle(color.Transparent)
	if !p.enCajon() {
		columna = p.panel.Objeto()
	}
	// El desplazador va sin la sombra que Fyne pinta en el borde cuando queda contenido
	// por ver: la web no la tiene (medido en la lámina: una franja gris al pie).
	var visor fyne.CanvasObject
	if c := p.enColumna(); c != nil {
		// Sin reglas ni lupa: miden y amplían la página, y aquí no la hay.
		visor = container.NewStack(c.fondo(), container.NewThemeOverride(c.desplazar, temaVisor{}))
	} else {
		visor = p.lasVentanas()
	}
	principal := container.New(&conPanel{p: p}, columna, visor)
	partes = append(partes, principal)
	return container.New(ui.Pila{Elastico: len(partes) - 1}, partes...)
}

// montarVisor construye lo que se conserva: las hojas, su rejilla y el panel.
func (p *Pantalla) montarVisor() {
	c := p.Contenido
	if p.panel != nil && p.panel.rell != nil {
		p.panel.rell.enPagina = map[string][]func(){} // los de las hojas de antes
	}
	p.articulos.numeros.empezar()
	p.censura.pulsables.empezar()
	p.enCada(p.montarHojas)
	p.visor = container.NewStack()
	// El panel se CONSERVA al volver a leer el documento tras un cambio: la pestaña
	// abierta, lo buscado y el filtro siguen donde estaban, como el componente montado
	// de la web.
	if p.panel != nil && p.panel.pant == p {
		p.panel.PonerContenido(c)
		p.panel.Imagen = p.imagenDe
		return
	}
	p.panel = NuevoPanelLateral(p.tv, c)
	p.panel.pant = p
	p.panel.AlIrA = func(n int) {
		p.IrA(n)
		// En un móvil el panel tapa el documento: llevar a una página y dejarlo
		// abierto encima es enseñar la página que no se ve.
		if p.PanelAbierto {
			p.PanelAbierto = false
			p.Recomponer()
		}
	}
	p.panel.Imagen = p.imagenDe
}

// montarHojas construye las de una ventana.
func (p *Pantalla) montarHojas() {
	v, c := p.ventana, p.Contenido
	p.hojas = make([]*Hoja, 0, len(c.Paginas))
	for _, pag := range c.Paginas {
		h := NuevaHoja(pag, p.Zoom, HojaCargando, p.t("pdf.page.loading"), p.marcasDe(pag))
		h.nombre = c.NombreDePagina(pag.Numero)
		h.PonerEnlaces(p.enlacesDe(pag))
		h.editables = p.enlacesEditables(pag)
		h.numeros, h.censuras = p.numerosDeZonas(pag), p.censurasPulsables(pag)
		h.comentables = p.comentablesDe(pag)
		h.puestos = p.camposPuestos(h)
		h.medios = p.mediosDeLaHoja(pag)
		if p.enLaActiva() {
			h.marco = p.marcoPara(h)
		}
		h.papel, h.giro = p.papel, p.giro
		p.entintar(h)
		p.hojas = append(p.hojas, h)
	}
	objs := make([]fyne.CanvasObject, len(p.hojas))
	for i, h := range p.hojas {
		objs[i] = h
	}
	p.refrescarGuias()
	p.rejilla = container.New(&rejillaHojas{p: p, v: v}, objs...)
	p.desplazar = container.NewScroll(p.rejilla)
	p.desplazar.OnScrolled = func(fyne.Position) { p.con(v, p.alDesplazar) }
}

// imagenDe es el dibujo de la página `n`: el de ahora o, mientras no llega, el de antes o el pequeño.
func (p *Pantalla) imagenDe(n int) image.Image {
	if img := p.imagenes[n]; img != nil {
		return img
	}
	if img := p.viejas[n]; img != nil {
		return img
	}
	if img := p.chicas[n]; img != nil {
		return img
	}
	return nil
}

// ponerDibujos lleva los que haya a las hojas y las miniaturas que se acaban de montar.
func (p *Pantalla) ponerDibujos() {
	for _, h := range p.hojas {
		if img := p.imagenDe(h.Numero()); img != nil {
			p.ponerDibujo(h, img)
			p.panel.RefrescarMiniatura(h.Numero())
		}
	}
}

func (p *Pantalla) ponerDibujo(h *Hoja, img image.Image) {
	h.PonerImagen(img, "", "")
	p.ponerCampos(h)
	p.refrescarEtiquetas(h.Numero() - 1)
}

// PonerContenido deja listo el documento: el panel, las hojas y el primer lote. Si ya
// había uno —se acaba de aplicar un cambio—, el desplazamiento se conserva: en la web los
// nodos de las hojas siguen donde estaban y la vista no salta al principio.
func (p *Pantalla) PonerContenido(c *Contenido) {
	antes := map[*ventana]fyne.Position{}
	habia := p.desplazar != nil && p.Contenido != nil
	if habia {
		p.enCada(func() { antes[p.ventana] = p.desplazar.Offset })
	}
	p.elegirLosDuplicados(c)
	p.elegirElMedioNuevo(c)
	seParece := p.Contenido != nil && slices.EqualFunc(p.Contenido.Paginas, c.Paginas, Pagina.comoLaOtra)
	if hay := p.Contenido; hay != nil && (hay.Total != c.Total || hay.Articulos != c.Articulos) {
		p.olvidarArticulo()
	}
	p.Contenido = c
	if v := p.columna; v != nil {
		v.otroDocumento()
	}
	p.Estado = editor.Listo
	p.marcoEnfocado = p.marcoEnfocado || slices.ContainsFunc(p.hojas, func(h *Hoja) bool { return h.marco != nil && h.marco.enfocado })
	p.seguirEn = p.campoEnfocado()
	p.visor = nil
	p.enCada(func() {
		p.hojas = nil
		if p.PaginaActual < 1 || p.PaginaActual > c.Total {
			p.PaginaActual = 1
		}
	})
	p.sincronizarEscalasDeContenido(c)
	// El texto de las páginas puede haber cambiado con el documento.
	p.olvidarTramos()
	p.olvidarLoPuesto()
	p.fallidas = map[int]bool{}
	if p.mismoDibujo != p.doc || p.doc == nil {
		p.olvidarDibujos()
	}
	if !seParece {
		p.viejas, p.chicas = nil, nil
		if v := p.tintas(); v != nil {
			v.hojas = map[int]*hojaSeparada{}
		}
	}
	p.mismoDibujo = nil
	p.avisarTitulo()
	p.Recomponer()
	p.enCada(p.ponerDibujos)
	if habia {
		p.enCada(func() { p.desplazar.ScrollToOffset(antes[p.ventana]) })
		p.pedirHallazgos() // lo buscado puede estar en otro sitio
	} else {
		p.volverAlSitio()
	}
	p.propiedades.releer()
	p.pedirLote(1)
	p.enCada(func() {
		if p.PaginaActual > 1 {
			p.pedirLote(max(1, p.PaginaActual-1))
		}
	})
	p.seguirTintas()
}

// olvidarTramos tira el texto leído de las páginas y lo que hubiera a medio dibujar: el
// documento ha cambiado.
func (p *Pantalla) olvidarTramos() {
	p.tramos, p.pidiendoTramos, p.copiable, p.dibujando = nil, nil, "", nil
	p.versionTramos++
}

// ponerImagen entrega a la hoja `n` su dibujo, o dice que no se pudo.
func (p *Pantalla) ponerImagen(n int, img image.Image) {
	if p.imagenes == nil {
		p.imagenes = map[int]image.Image{}
	}
	if img != nil {
		p.imagenes[n] = img
	}
	delete(p.viejas, n)
	delete(p.chicas, n)
	p.enCada(func() {
		for _, h := range p.hojas {
			switch {
			case h.Numero() != n:
			case img != nil:
				p.ponerDibujo(h, img)
			case p.fallidas[n]:
				h.PonerImagen(nil, p.t("pdf.page.failed"), "")
			}
		}
		p.alLlegarElDibujo(n)
	})
	if p.panel != nil {
		p.panel.RefrescarMiniatura(n)
	}
}

// marcasDe son las marcas que caen en esa página, en el orden de la capa de la web: lo
// marcado para censurar, los campos sin crear y las anotaciones. El motor numera las
// páginas de las anotaciones desde 0 y las páginas desde 1.
func (p *Pantalla) marcasDe(pag Pagina) []Marca {
	out := p.halla.marcas(pag, func(z ZonaEncontrada) bool { return !p.sinComentarios || !p.enUnComentario(z) })
	out = append(out, p.marcasDeCensura(pag)...)
	for _, c := range p.camposNuevos {
		if c.Pagina == pag.Numero-1 {
			out = append(out, Marca{Rect: c.Rect, Clase: MarcaCampo, Titulo: c.Nombre})
		}
	}
	for _, a := range p.Contenido.Anotaciones {
		if a.Pagina == pag.Numero-1 && !esRespuesta(a) && (!p.sinComentarios || a.Tipo == "Redact") {
			titulo := a.Texto
			if titulo == "" {
				titulo = a.Tipo
			}
			out = append(out, Marca{Rect: a.Rect, Clase: MarcaAnotacion, Titulo: titulo})
		}
	}
	return slices.Concat(out, p.marcasDeMultimedia(pag), p.marcasDeEtiquetas(pag), p.marcaDeSitio(pag), p.marcasDeArticulo(pag))
}

// enlacesDe son las zonas pulsables de esa página: un salto interno lleva a su página y
// uno externo se abre fuera. El servidor YA filtra las direcciones (http, https, mailto).
func (p *Pantalla) enlacesDe(pag Pagina) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	for _, e := range slices.Concat(p.Contenido.Enlaces, p.Contenido.Direcciones) {
		if e.Pagina != pag.Numero-1 {
			continue
		}
		if e.URL != "" {
			dir := e.URL
			out = append(out, nuevoEnlaceHoja(e, p.tv("pdf.link.external", i18n.Vars{"url": dir}), func() {
				abrirFuera(dir)
			}))
			continue
		}
		destino := e.Destino + 1
		out = append(out, nuevoEnlaceHoja(e, p.tv("pdf.link.internal", i18n.Vars{"n": p.Contenido.NombreDePagina(destino)}), func() {
			p.IrA(destino)
		}))
	}
	return append(out, p.zonasDeMultimedia(pag)...)
}

// conPanel coloca [panel, documento]: el panel a su ancho fijo a la izquierda y el
// documento en el resto. Por debajo de [Estrecho] el panel sale del flujo y, si está
// abierto, lo pinta el marco como cajón por encima de todo.
type conPanel struct{ p *Pantalla }

func (c *conPanel) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return objs[1].MinSize()
}

func (c *conPanel) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if t.Width < Estrecho || c.p.soloLaHoja {
		objs[0].Hide()
		objs[1].Move(fyne.NewPos(0, 0))
		objs[1].Resize(t)
		c.medir(t)
		return
	}
	objs[0].Show()
	ancho := AnchoPanel
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(ancho, t.Height))
	objs[1].Move(fyne.NewPos(ancho, 0))
	resto := fyne.NewSize(max(t.Width-ancho, 0), t.Height)
	objs[1].Resize(resto)
	c.medir(resto)
}

// medir ajusta el zoom al hueco. Con la vista dividida lo hace [repartoDeVentanas].
func (c *conPanel) medir(t fyne.Size) {
	if c.p.division == sinDividir {
		c.p.medirVentana(t)
	}
}

// marcoPantalla apila la cinta arriba, con su alto fijo, y le da el resto al cuerpo.
type marcoPantalla struct{ p *Pantalla }

var _ fyne.Layout = (*marcoPantalla)(nil)

func (m *marcoPantalla) MinSize(objs []fyne.CanvasObject) fyne.Size {
	c := objs[1].MinSize()
	return fyne.NewSize(max(objs[0].MinSize().Width, c.Width), m.alto()+c.Height)
}

// alto es lo que ocupa la cinta, que en el modo lectura no se ve.
func (m *marcoPantalla) alto() float32 {
	if m.p.soloLaHoja {
		return 0
	}
	return m.p.barra.Alto()
}

// hayFranja dice si bajo la cinta hay alguna franja.
func (p *Pantalla) hayFranja() bool {
	return p.Error != "" || p.Aviso != "" || p.conFranjaDeCensura() || p.conFranjaDeCampos() || p.conFranjaDeImagenes() || p.conFranjaDeMedios() || p.conFranjaDeObjetos() || p.conFranjaDeTextos() || p.conFranjaDeMedir() || p.hayEnElFormulario() || p.conMandos()
}

func (m *marcoPantalla) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	p := m.p
	if p.ancho != t.Width {
		// El ancho decide si una franja parte en dos líneas —y eso cambia su alto— y si
		// el panel va en columna o en cajón: se recompone con el ancho nuevo, fuera de
		// esta pasada de colocación.
		cruza := (p.ancho < Estrecho) != (t.Width < Estrecho)
		franja := p.hayFranja()
		// Por debajo de `md` la banda de la cinta encoge sin rótulos de grupo, y su alto
		// depende del ancho: también se recompone, incluida la PRIMERA vez que se sabe.
		estrecho := t.Width < md || (p.ancho > 0 && p.ancho < md)
		necesitaCajon := p.PanelAbierto && t.Width < Estrecho && (p.cajonCapa == nil || !p.cajonCapa.Visible())
		sobraCajon := t.Width >= Estrecho && p.cajonCapa != nil && p.cajonCapa.Visible()
		cambia := (p.ancho > 0 && (franja || (cruza && p.PanelAbierto))) || estrecho || necesitaCajon || sobraCajon
		p.ancho = t.Width
		if cambia {
			fyne.Do(p.Recomponer)
		}
	}
	if p.soloLaHoja {
		objs[0].Hide()
	} else {
		objs[0].Show()
	}
	alto := m.alto()
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	objs[1].Move(fyne.NewPos(0, alto))
	objs[1].Resize(fyne.NewSize(t.Width, max(t.Height-alto, 0)))
}

// enCajon es si el panel va en el cajón: abierto y en ventana estrecha.
func (p *Pantalla) enCajon() bool {
	return p.PanelAbierto && p.enEstrecho()
}

// enEstrecho dice si el panel no cabe al lado de la página.
func (p *Pantalla) enEstrecho() bool { return p.ancho > 0 && p.ancho < Estrecho }

// abrirCajon presenta el panel lateral como superposición a pantalla completa
// (`max-lg:fixed max-lg:inset-y-0 max-lg:left-0 max-lg:z-[var(--z-modal)]` en Paneles.tsx),
// cubriendo también la barra de la suite igual que en la web.
func (p *Pantalla) abrirCajon() {
	if p.panel == nil || p.raiz == nil {
		return
	}
	if p.cajonCapa != nil && p.cajonCapa.Visible() {
		if p.cajonPanelRef == p.panel {
			if p.cajonContenido != nil {
				p.cajonContenido.Refresh()
			}
			return
		}
		p.cerrarCajon()
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		return
	}
	contenido := p.panelCajon()
	fl := ui.NuevoFlotante(contenido, c)
	fl.AlCerrar(func() {
		p.cajonCapa, p.cajonContenido, p.cajonPanelRef = nil, nil, nil
		if p.PanelAbierto {
			p.PanelAbierto = false
			p.Recomponer()
		}
	})
	p.cajonCapa, p.cajonContenido, p.cajonPanelRef = fl, contenido, p.panel
	fl.MostrarEnHoja(func(ventana fyne.Size) (fyne.Position, fyne.Size) {
		return fyne.NewPos(0, 0), fyne.NewSize(min(AnchoPanel, ventana.Width), ventana.Height)
	})
}

// cerrarCajon retira la superposición del cajón si está abierta.
func (p *Pantalla) cerrarCajon() {
	if p.cajonCapa == nil {
		return
	}
	fl := p.cajonCapa
	p.cajonCapa, p.cajonContenido, p.cajonPanelRef = nil, nil, nil
	fl.Hide()
}

// panelCajon es la columna del cajón en estrecho: cabecera `lg:hidden` (`border-b pr-1
// pl-3`, título `text-xs font-medium` y aspa `h-11 w-11`), el panel lateral debajo y el
// `max-lg:shadow-xl` detrás.
func (p *Pantalla) panelCajon() fyne.CanvasObject {
	cerrar := func() {
		p.PanelAbierto = false
		p.Recomponer()
	}
	aspa := ui.NuevoBotonIcono(iconos.Cerrar, p.t("pdf.close"), cerrar)
	aspa.Lado, aspa.TamIcono, aspa.Radio = tema.Espacio(11), 18, 0.25*tema.Rem
	aspa.Trazo, aspa.TrazoEncima, aspa.FondoEncima = "text-muted", "text", ""
	titulo := ui.NuevoRotulo(p.t("pdf.panel.title"), tema.TextoXS, ui.Medio, "text")
	cabecera := container.New(cabeceraCajon{}, filetePanel(), titulo, aspa)
	fondo := ui.NuevoLiso(fondoPanel)
	if p.sombraCajon == nil {
		// `max-lg:shadow-xl` de Paneles.tsx: la utilidad, que en oscuro es la del claro.
		p.sombraCajon = ui.NuevaSombraUtilidad(tema.SombraXL, 0).SinInterior()
	}
	cuerpo := container.NewStack(fondo, container.New(ui.Pila{Elastico: 1}, cabecera, p.panel.Objeto()))
	return container.New(cajonConSombra{s: p.sombraCajon}, p.sombraCajon.Objeto(), cuerpo)
}

// cajonConSombra ajusta el `shadow-xl` detrás de la columna del cajón.
type cajonConSombra struct{ s *ui.Sombra }

func (c cajonConSombra) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[1].MinSize() }

func (c cajonConSombra) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	c.s.Ajustar(fyne.NewPos(0, 0), t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(t)
}

// cabeceraCajon coloca [línea, título, aspa]: el título a `pl-3` y el aspa pegada al
// `pr-1`, los dos centrados en el alto del aspa, y la línea al pie.
type cabeceraCajon struct{}

func (cabeceraCajon) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(AnchoPanel, objs[2].MinSize().Height+tema.Borde)
}

func (cabeceraCajon) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	a := objs[2].MinSize()
	objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	m := objs[1].MinSize()
	objs[1].Move(fyne.NewPos(tema.Espacio(3), (a.Height-m.Height)/2))
	objs[1].Resize(m)
	objs[2].Move(fyne.NewPos(t.Width-tema.Espacio(1)-a.Width, 0))
	objs[2].Resize(a)
}

// confirmar es `confirmarEnEditor` con `tone: 'danger'` —las cuatro confirmaciones de
// CertiPDF destruyen algo—: el diálogo de confirmación de la casa con el mensaje
// en `text-sm leading-relaxed`, el rótulo del botón también de título y «Cancelar».
func (p *Pantalla) confirmar(mensaje, confirmar string, si func()) {
	p.confirmarCon(confirmar, mensaje, confirmar, si)
}

func (p *Pantalla) confirmarO(mensaje, confirmar string, si, no func()) {
	p.confirmarConO(confirmar, mensaje, confirmar, si, no)
}

// confirmarCon es confirmar con un título propio (el `titulo` de la web): «Quitar» a
// secas no decía qué se quitaba.
func (p *Pantalla) confirmarCon(titulo, mensaje, confirmar string, si func()) {
	p.confirmarConO(titulo, mensaje, confirmar, si, nil)
}

func (p *Pantalla) confirmarConO(titulo, mensaje, confirmar string, si, no func()) {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		if no != nil {
			no()
		}
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(mensaje, tema.Escalon{Tam: tema.TextoSM.Tam, Linea: tema.TextoSM.Tam * 1.625}, ui.Normal, "text", v)
	var d *ui.Dialogo
	d = ui.Confirmacion(titulo, p.t("ui.cancel"), confirmar, true, cuerpo,
		func() {
			d.Cerrar()
			if no != nil {
				no()
			}
		}, func() { d.Cerrar(); si() })
	d.Mostrar(c)
}
