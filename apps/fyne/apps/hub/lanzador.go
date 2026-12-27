// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// paridad-web: apps/frontend/apps/portal/src/pages/index.astro

package hub

import (
	"net/url"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El lanzador: la portada de Sytue Hub (`Launcher.tsx` dentro de `index.astro`).
//
// Medido en producción a 1280×800 (`medidas/portal/inicio.ancho.json`), de arriba
// abajo y con la topbar ya descontada:
//
//	caja de contenido   x = 21, ancho 1238 (`max-w-[1280px] px-6 py-8`)
//	cabecera            1238 × 56, y = 28
//	sección de apps     1238 × 395,17 — rótulo 14 + `mb-4` 14 + rejilla 367,17
//	rejilla             5 columnas de 239,188 con `gap-3`, teselas de 115,39
//	«Hoy»               398,66 × 147,25
//	«Accesos rápidos»   398,67 × 432,5
//	«Reciente…»         818,3 × 413
//
// Entre bloques hay `mb-8` (28) y entre las tres tarjetas `gap-6` (21).
//
// Las tarjetas van en DOS columnas desde el PR #834 de la web: a la izquierda (1/3) «Hoy»
// y debajo «Accesos rápidos»; a la derecha (`lg:col-span-2`) lo reciente. Antes eran
// tres columnas con dos tarjetas —un hueco vacío de 420 × 433 a la derecha— y lo
// reciente bajaba a lo ancho, fuera de la primera pantalla. Medido en el frontal a
// 1280×800: Hoy en (21, 535), Accesos en (21, 688) y Reciente en (441, 535). Por debajo
// de `lg` todo va en una columna, en el mismo orden.
const (
	// MargenSeccion es el `mb-8` entre la cabecera, la rejilla y las tarjetas.
	MargenSeccion float32 = 8 * 0.25 * tema.Rem
	// MargenRotulo es el `mb-4` entre el rótulo «Aplicaciones» y la rejilla.
	MargenRotulo float32 = 4 * 0.25 * tema.Rem
	// HuecoRejilla es el `gap-3` de la rejilla de teselas.
	HuecoRejilla float32 = 3 * 0.25 * tema.Rem
	// HuecoTarjetas es el `gap-6` de la rejilla de tarjetas.
	HuecoTarjetas float32 = 6 * 0.25 * tema.Rem
	// AnchoAviso es el `max-w-3xl` del aviso de privacidad del pie.
	AnchoAviso float32 = 48 * tema.Rem
	// MargenAviso es su `pt-2`.
	MargenAviso float32 = 2 * 0.25 * tema.Rem
	// HuecoEsqueleto es el `gap-2` entre los dos esqueletos de la tarjeta «Hoy».
	HuecoEsqueleto float32 = 2 * 0.25 * tema.Rem
	// AltoParrafoHoy es el `py-3` del párrafo de estado de «Hoy».
	AltoParrafoHoy float32 = 3 * 0.25 * tema.Rem
)

// # La forma Marco: «Bienvenida y tablero»
//
// En Marco la portada es otra (las variantes `marco:` de `Launcher.tsx`): un saludo por
// la hora en vez de «Tus aplicaciones»; las apps en teselas compactas, tres columnas
// desde 1024; y «Hoy» y «Reciente» apiladas en una columna a su derecha. Los accesos
// rápidos dejan su tarjeta y pasan a píldoras bajo el saludo. En Carril, la de siempre.
//
// Las píldoras son cuatro y un «Más» que despliega las otras tres; «Buscar» no está,
// que ya lo lleva la barra. «Reciente» enseña las tres últimas. Y con seis apps o menos
// —dos filas—, en dos columnas, «Reciente» baja a la de las apps y al lado queda «Hoy».
//
// Medido por la web a 1280 (hoja de 1260, caja de 1212): columnas de 784 y 412 con 16
// entre ellas; teselas de 62 de alto con 10 de separación; «Hoy» y «Reciente» a 10.
const (
	// MargenYMarco es el `marco:py-5` de la página y MargenCabeceraMarco el
	// `marco:lg:mb-3` de la cabecera; en una columna, el `mb-8` de las secciones.
	MargenYMarco        float32 = 5 * 0.25 * tema.Rem
	MargenCabeceraMarco float32 = 3 * 0.25 * tema.Rem
	// MargenPildoras es el `mt-4` de las píldoras bajo el saludo y HuecoPildoras su
	// `gap-2`, a lo ancho y entre líneas.
	MargenPildoras float32 = 4 * 0.25 * tema.Rem
	HuecoPildoras  float32 = 2 * 0.25 * tema.Rem
	// RecientesMarco son las entradas de «Reciente» que se pintan: `RECIENTES_EN_MARCO`
	// de `lib/reciente.ts`.
	RecientesMarco = 3
	// PocasApps es el `apps.length <= 6` con el que «Reciente» baja a la columna de las
	// apps: dos filas de tres.
	PocasApps = 6
	// cabenRecientes son las que caben en Carril sin contar las fijadas: el `CABEN`.
	cabenRecientes = 6
	// HuecoColumnasMarco es el `marco:lg:gap-4` entre lo principal y el lado.
	HuecoColumnasMarco float32 = 4 * 0.25 * tema.Rem
	// FraccionPrincipalMarco y MinimoLadoMarco son el
	// `grid-cols-[minmax(0,1.9fr)_minmax(260px,1fr)]` del cuerpo.
	FraccionPrincipalMarco float32 = 1.9
	MinimoLadoMarco        float32 = 260
	// HuecoTeselasMarco es el `marco:gap-2.5` de la rejilla de apps y MinimoTeselaMarco
	// el `minmax(160px,1fr)` de sus columnas por debajo de 1024.
	HuecoTeselasMarco float32 = 2.5 * 0.25 * tema.Rem
	MinimoTeselaMarco float32 = 160
	// ColumnasTeselasMarco es el `marco:lg:grid-cols-3`.
	ColumnasTeselasMarco = 3
	// HuecoTarjetasMarco es el `marco:gap-2.5` entre «Hoy» y «Reciente».
	HuecoTarjetasMarco float32 = 2.5 * 0.25 * tema.Rem
)

// MomentoDelDia es `momentoDelDia` de la web: de 5 a 12, mañana; de 12 a 20, tarde; lo
// demás, noche. Devuelve el final de la clave `launcher.greeting.*`.
func MomentoDelDia(hora int) string {
	switch {
	case hora >= 5 && hora < 12:
		return "morning"
	case hora >= 12 && hora < 20:
		return "afternoon"
	}
	return "evening"
}

// columnasMarco reparte el cuerpo en lo principal y el lado: 1,9 a 1, con el lado en 260
// como poco, que es entonces lo que se le quita a lo principal.
func columnasMarco(ancho float32) (principal, lado float32) {
	libre := max(ancho-HuecoColumnasMarco, 0)
	lado = max(libre/(FraccionPrincipalMarco+1), MinimoLadoMarco)
	return max(libre-lado, 0), lado
}

// Cortes de la rejilla de teselas y de la de tarjetas, tal cual están en el JSX.
var (
	cortesApps     = ui.Cortes{2, 3, 0, 5, 0, 0} // grid-cols-2 sm:grid-cols-3 lg:grid-cols-5
	cortesTarjetas = ui.Cortes{1, 0, 0, 3, 0, 0} // grid gap-6 lg:grid-cols-3
)

// EventoDeHoy es lo que la tarjeta «Hoy» enseña de un evento. Es api.EventoDeHoy: el
// widget del Hub lee la misma agenda y no puede decir otra cosa.
type EventoDeHoy = api.EventoDeHoy

// OrdenarEventos es el `ordenarEventos` de `lib/hoy.ts`: todo el día delante y el
// resto por hora de inicio. No muta la lista que recibe.
func OrdenarEventos(in []EventoDeHoy) []EventoDeHoy {
	out := append([]EventoDeHoy(nil), in...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && antes(out[j], out[j-1]); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func antes(a, b EventoDeHoy) bool {
	if a.TodoElDia != b.TodoElDia {
		return a.TodoElDia
	}
	return a.Inicio.Before(b.Inicio)
}

// Agenda es la mitad izquierda de la tarjeta «Hoy». Las dos fuentes fallan por su
// lado —así lo hace el BFF de la web, con un `Promise.all` de dos `catch`—: un Mail
// caído no deja la agenda a oscuras.
type Agenda struct {
	Estado  Estado
	Eventos []EventoDeHoy
	// Total son los eventos que tiene el día (la tarjeta enseña MaxEventosHoy): lo que
	// pasa de Eventos es el «+N más en el calendario» del pie.
	Total int
	// Parcial dice que algún calendario no contestó: la tarjeta lo avisa en una línea.
	Parcial bool
	// HayCorreo dice si el buzón contestó; con false no se pinta el pie.
	HayCorreo bool
	SinLeer   int
	// Ultimos son los últimos sin leer; con el correo en el almacenamiento privado el
	// servicio no puede leerlos y queda solo el número.
	Ultimos []CorreoDeHoy
}

// EventosDeMas es el `eventosDeMas` de `lib/hoy.ts`: cuántos eventos del día no caben
// en la tarjeta. Sin Total (una agenda de antes) no inventa un «+N».
func (a Agenda) EventosDeMas() int {
	return max(a.Total-len(a.Eventos), 0)
}

// Reciente es la tarjeta de abajo: la actividad cross-app que sirve el Hub.
type Reciente struct {
	Estado Estado
	Items  []api.HubHit
	// SinLeer son los productos cuya actividad vive en su repositorio privado y este
	// dispositivo no ha leído (api.HubBusqueda.SinLeer): la tarjeta lo dice en una línea,
	// como «Hoy» con un calendario que no contestó, y enseña lo demás.
	SinLeer []string
}

// Lanzador es la portada.
type Lanzador struct {
	pagina

	T *i18n.Translator
	// Ahora es la fecha del sobretítulo y la que decide qué evento ha pasado ya. Se
	// inyecta para que el guardián de píxeles no dependa del reloj.
	Ahora time.Time
	// Nombre es el de pila de quien ha entrado, para el saludo de la forma Marco. Sin
	// él, el saludo solo.
	Nombre string
	// Apps son los productos a enseñar, ya filtrados por lo desplegado (y, dentro de
	// Sytue One, por lo que el binario lleva dentro: Vista.ConContenidos) y SIN el Hub,
	// que es donde ya estás.
	Apps []Producto
	// Apagados son las claves de producto que esta cuenta no puede usar (SyERP en
	// una cuenta personal).
	Apagados map[string]bool
	// Sustitutos son los productos que la organización ha dado a una aplicación de
	// terceros: la tesela lo dice en su descripción y abre ESA aplicación, y los
	// accesos rápidos y los enlaces de las tarjetas también (el `productMap` de la web).
	Sustitutos map[string]api.Sustituto
	// Conectadas son las aplicaciones de terceros activas de la organización: van en
	// su propia rejilla, «Conectado», debajo de la de productos.
	Conectadas []api.AppConectada
	// PuedeAdmin dice si se pinta la tesela de Sytue Admin: el `puedeAdmin` que la web
	// decide en el servidor. Arranca en falso, como allí: una puerta que va a dar 403
	// no se ofrece, ni siquiera mientras se averigua.
	PuedeAdmin bool
	// These entries are independent of the paid Admin tile: personal free accounts
	// can connect storage, and Drive still authorizes availability on its API.
	PuedeConectarAlmacen bool
	PuedeConectarApps    bool
	AlConectarAlmacen    func()
	AlConectarApps       func()

	Agenda   Agenda
	Reciente Reciente
	// Alcance es lo que enseña «Hoy»: el día, mañana o lo que queda de semana.
	Alcance api.AlcanceDeAgenda
	// Apex es el dominio de la suite, para reconocer las salas de Rooms.
	Apex string

	// Orden, Relojes y Mios son lo que la persona ha elegido en este equipo (Personal).
	Orden   OrdenDeApps
	Relojes []string
	Mios    RecientesMios
	// AvisosPorApp son los avisos sin leer de cada producto, y HayMasAvisos que hay más de
	// los cargados: la insignia de su tesela.
	AvisosPorApp map[string]int
	HayMasAvisos bool
	// Cuota es el espacio de Drive; nil, no se enseña.
	Cuota *api.DriveQuota
	// Levantados son los productos de la instalación, estén o no en la rejilla; nil, aún no
	// se sabe.
	Levantados []Producto

	AlCambiarAlcance func(api.AlcanceDeAgenda)
	// AlUnirse abre la videollamada de un evento.
	AlUnirse         func(enlace string)
	AlOrdenar        func(OrdenDeApps)
	AlPonerRelojes   func([]string)
	AlPonerRecientes func(RecientesMios)
	AlCopiarEnlace   func(direccion string)
	// AlQuitarReciente lo dice con «Deshacer».
	AlQuitarReciente func(h api.HubHit, deshacer func())

	// Pasos son los «Primeros pasos» que le quedan a esta persona (`api.PrimerosPasos`);
	// sin ninguno, ni oculta, no hay tarjeta. RecuperacionFija dice que la cuenta es
	// personal: «Ocultar» deja el paso de recuperación y sin otros pasos no hay botón.
	// AlOcultarPasos la quita para siempre y AlAbrirPaso lleva a donde se arregla cada uno.
	Pasos            []api.PasoPendiente
	RecuperacionFija bool
	AlOcultarPasos   func()
	AlAbrirPaso      func(api.PasoPendiente)

	// AlAbrir salta a otro producto: es una acción del SISTEMA, no una pantalla.
	AlAbrir func(p Producto, ruta string)
	// AlIr navega dentro de esta aplicación.
	AlIr func(Destino)
	// AlAbrirURL abre una dirección de fuera (el enlace de descargas apunta al sitio
	// público, igual que en la web).
	AlAbrirURL func(string)
	// AlAbrirHit abre una fila de «Reciente»: lo leído del repositorio privado va a la
	// app de su producto (Vista.AbrirHit). Sin él, AlAbrirURL con su enlace.
	AlAbrirHit func(api.HubHit)
	// AlReintentar vuelve a pedir la actividad reciente.
	AlReintentar func()
}

var _ fyne.Widget = (*Lanzador)(nil)

// NuevoLanzador crea la portada.
func NuevoLanzador(t *i18n.Translator, ahora time.Time) *Lanzador {
	l := &Lanzador{T: t, Ahora: ahora, Apagados: map[string]bool{}, Apex: api.ApexProd, Alcance: api.AgendaDeHoyMismo}
	l.ExtendBaseWidget(l)
	return l
}

// Resize recuerda el ancho de ventana: el alto de la portada depende de él (cuántas
// columnas tiene la rejilla, y por tanto cuántas filas).
func (l *Lanzador) Resize(s fyne.Size) {
	if l.recordar(s) {
		l.BaseWidget.Resize(s)
		l.Refresh()
		return
	}
	l.BaseWidget.Resize(s)
}

// AccessibilityRole: la portada agrupa.
func (l *Lanzador) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// CreateRenderer construye la portada entera.
func (l *Lanzador) CreateRenderer() fyne.WidgetRenderer {
	r := &lanzadorRenderer{
		l: l, alcance: nuevoAlcance(l),
		fondo: ui.NuevoFondoSuite(tema.De(fyne.CurrentApp().Settings().ThemeVariant())),
	}
	r.rehacer()
	return r
}

type lanzadorRenderer struct {
	l *Lanzador
	v tema.Variante
	// La forma con que se construyeron los objetos. Fyne puede pedir Layout antes
	// de Refresh al cambiar el tema; Marco y Carril llevan tarjetas distintas.
	marco bool

	// atajosConexiones son las tarjetas de conectar (conectar.go), apiladas con su
	// `mb-4` cada una; nil si no hay ninguna.
	atajosConexiones fyne.CanvasObject
	fondo            *ui.FondoSuite
	cabecera         *cabecera
	rotulo           *ui.Versal
	teselas          []*TeselaApp
	// personalizar es el enlace de al lado de «Aplicaciones»; sinApps, lo que se dice con
	// todas ocultas.
	personalizar *ui.Enlace
	sinApps      *ui.Parrafo
	// relojes son los de otras zonas con su botón, ya repartidos, y altoRelojes lo suyo.
	relojes     fyne.CanvasObject
	altoRelojes float32
	// rotuloCon y conectadas son la rejilla de aplicaciones conectadas; sin ninguna,
	// la sección no existe.
	rotuloCon  *ui.Versal
	conectadas []*TeselaConectada
	accesos    []*FilaAcceso
	// pildoras son las acciones del día de Marco; tiraPildoras, ellas ya repartidas en
	// líneas al ancho de la página, y altoPildoras lo que ocupan.
	pildoras     []fyne.CanvasObject
	tiraPildoras fyne.CanvasObject
	altoPildoras float32
	// menu es el último que desplegó «Más»: lo mira el guardián.
	menu *ui.Menu

	hoy      *tarjeta
	tAccesos *tarjeta
	// alcance es el control de hoy, mañana y la semana: el mismo siempre (nuevoAlcance).
	alcance       *ui.Segmentado
	fileteAlcance *canvas.Rectangle
	filasHoy      []fyne.CanvasObject // filas de evento y, al final, el pie («+N» y correo)
	textoHoy      *canvas.Text        // el párrafo de «no hay nada» / «no disponible»
	// avisoHoy es el párrafo de «agenda incompleta» y fileteAviso su `border-b`.
	avisoHoy    *ui.Parrafo
	fileteAviso *canvas.Rectangle
	// anchoAvisoHoy es lo que le queda al texto del aviso en la tarjeta: lo deja
	// `medirCabecerasTarjetas`, antes de preguntar el alto.
	anchoAvisoHoy float32
	esqueleto     []fyne.CanvasObject
	cargaHoy      *ui.BloquesEsqueleto // el grupo de `esqueleto`

	recientes *tarjeta
	filas     []*FilaReciente
	// conMenu son esas filas con su menú al lado, que es lo que se coloca.
	conMenu         []fyne.CanvasObject
	restaurar       *ui.Enlace // «Volver a mostrar N»
	fileteRestaurar *canvas.Rectangle
	almacen         *tarjetaAlmacen
	filetesRec      []*canvas.Rectangle
	filetesHoy      []*canvas.Rectangle
	avisoRec        *ui.Vacio
	// avisoPriv es la línea de «falta la actividad de …» (Reciente.SinLeer), filetePriv
	// su `border-b` y anchoAvisoPriv lo que le queda al texto, como el aviso de «Hoy».
	avisoPriv      *ui.Parrafo
	filetePriv     *canvas.Rectangle
	anchoAvisoPriv float32
	esqRec         []fyne.CanvasObject
	cargaRec       *ui.BloquesEsqueleto // el grupo de `esqRec`
	// fraccRec son las dos fracciones de cada fila de carga: las de la web, de la
	// columna de texto.
	fraccRec   []float32
	privacidad []*canvas.Text
	// pasos es la tarjeta «Primeros pasos», encima de las apps; nil si no queda nada.
	pasos *TarjetaPasos

	objetos []fyne.CanvasObject
}

func (r *lanzadorRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, r.alto(r.l.Ancho()))
}

func (r *lanzadorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *lanzadorRenderer) Destroy()                     {}

// Refresh rehace la portada con los datos de ahora y la vuelve a colocar.
//
// Rehacer y no solo repintar: lo que cambia entre un estado y otro es CUÁNTOS objetos
// hay —cuatro esqueletos, seis filas o un estado vacío—, y eso no se arregla cambiando
// colores. Y Fyne solo llama a Layout cuando cambia el tamaño, así que hay que
// llamarlo aquí o la portada se queda con la disposición anterior.
func (r *lanzadorRenderer) Refresh() {
	foco := ui.RecordarFoco(r.l, r.Objects()) // sigue en su widget rehecho (ui/foco_estable.go)
	r.rehacer()
	r.Layout(r.l.Size())
	canvas.Refresh(r.l)
	foco.Devolver(r.Objects())
}

//nolint:gocyclo // rehacer lays out launcher UI blocks with dense options.
func (r *lanzadorRenderer) rehacer() {
	l := r.l
	r.marco = tema.EsMarco()
	r.v = tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	v, t := r.v, l.T
	_, ancho := CajaContenido(l.Ancho())

	r.fondo.PonerVariante(v)
	r.cabecera = nuevaCabecera(v, i18n.FormatWeekdayDayMonth(t.Locale(), l.Ahora), l.titulo(), "")
	r.cabecera.preparar(v, ancho)
	r.atajosConexiones = nil
	r.pasos = nil
	if len(l.Pasos) > 0 {
		r.pasos = NuevaTarjetaPasos(t, l.Pasos, l.Ancho())
		r.pasos.RecuperacionFija = l.RecuperacionFija
		r.pasos.AlOcultar = l.AlOcultarPasos
		r.pasos.AlAbrir = l.AlAbrirPaso
	}
	var conexiones []ui.Bloque
	tarjeta := func(i iconos.Icono, titulo, descripcion string, hacer func()) {
		conexiones = append(conexiones, ui.Bloque{Obj: nuevaTarjetaConectar(i, titulo, descripcion, hacer), Margen: MargenConectar})
	}
	if l.PuedeConectarAlmacen {
		tarjeta(iconos.Enlace, t.T("storage.connectTitle", nil), t.T("storage.connectDescription", nil), l.AlConectarAlmacen)
	}
	if l.PuedeConectarApps {
		tarjeta(iconos.Rejilla, t.T("apps.connect", nil), "", l.AlConectarApps)
	}
	if len(conexiones) > 0 {
		r.atajosConexiones = ui.PilaBloques(conexiones...)
	}
	r.rotulo = ui.NuevoVersal(t.T("launcher.apps", nil), tema.TextoXS, ui.SemiNegrita,
		tema.Color("text-muted", v))

	visibles, ocultas := l.visibles()
	r.personalizar = r.enlaceDePersonalizar(ocultas)
	r.teselas, r.sinApps = r.teselasDe(visibles), nil
	if len(visibles) == 0 && ocultas > 0 {
		r.sinApps = ui.NuevoParrafo(t.T("launcher.allHidden", nil), tema.TextoSM, ui.Normal, "text-muted", v)
	}
	r.relojes, r.altoRelojes = r.relojesDe(ancho)
	r.rotuloCon, r.conectadas = nil, nil
	if len(l.Conectadas) > 0 {
		r.rotuloCon = ui.NuevoVersal(t.T("launcher.connected", nil), tema.TextoXS, ui.SemiNegrita,
			tema.Color("text-muted", v))
		for _, a := range l.Conectadas {
			href := a.Href
			rotulo := t.T("launcher.appAria", i18n.Vars{"name": a.Name, "description": a.Description})
			tesela := NuevaTeselaConectada(a, rotulo, func() {
				if l.AlAbrirURL != nil {
					l.AlAbrirURL(href)
				}
			})
			tesela.Vecina = r.vecina
			r.conectadas = append(r.conectadas, tesela)
		}
	}
	// En Marco los accesos rápidos no llevan tarjeta (`marco:hidden`): son las píldoras
	// de bajo el saludo (`carril:hidden`).
	r.accesos, r.tAccesos, r.pildoras, r.tiraPildoras, r.altoPildoras = nil, nil, nil, nil, 0
	if tema.EsMarco() {
		r.pildoras = r.pildorasDe(v)
		r.tiraPildoras, r.altoPildoras = repartirPildoras(r.pildoras, ancho, l.Ancho() < ui.CorteSM)
	} else {
		r.accesos = r.accesosDe()
		r.tAccesos = nuevaTarjeta(v, t.T("launcher.quickActions", nil), nil)
		r.tAccesos.margen = MargenAccesos
	}
	r.hacerHoy(v)
	r.hacerReciente(v)
	r.privacidad = nil
	for _, linea := range ui.Repartir(t.T("privacy.notice", nil), tema.TextoXS, ui.Normal,
		min(ancho-2*MargenX, AnchoAviso-2*MargenX)) {
		r.privacidad = append(r.privacidad,
			ui.Texto(linea, tema.TextoXS, ui.Normal, tema.Color("text-muted", v)))
	}
	r.recomponer()
}

// recomponer junta en orden lo que `rehacer` ha construido.
func (r *lanzadorRenderer) recomponer() {
	r.objetos = []fyne.CanvasObject{r.fondo}
	r.objetos = append(r.objetos, r.cabecera.objetos()...)
	r.objetos = append(r.objetos, r.relojes)
	if r.tiraPildoras != nil {
		r.objetos = append(r.objetos, r.tiraPildoras)
	}
	if r.pasos != nil {
		r.objetos = append(r.objetos, r.pasos)
	}
	if r.atajosConexiones != nil {
		r.objetos = append(r.objetos, r.atajosConexiones)
	}
	r.objetos = append(r.objetos, r.rotulo.Objetos()...)
	r.objetos = append(r.objetos, r.personalizar)
	if r.sinApps != nil {
		r.objetos = append(r.objetos, r.sinApps)
	}
	for _, x := range r.teselas {
		r.objetos = append(r.objetos, x)
	}
	if r.rotuloCon != nil {
		r.objetos = append(r.objetos, r.rotuloCon.Objetos()...)
	}
	for _, x := range r.conectadas {
		r.objetos = append(r.objetos, x)
	}
	r.objetos = append(r.objetos, r.hoy.objetos()...)
	r.objetos = append(r.objetos, r.alcance, r.fileteAlcance)
	r.objetos = conCarga(r.objetos, r.cargaHoy)
	if r.avisoHoy != nil {
		r.objetos = append(r.objetos, r.fileteAviso, r.avisoHoy)
	}
	if r.textoHoy != nil {
		r.objetos = append(r.objetos, r.textoHoy)
	}
	r.objetos = append(r.objetos, r.filasHoy...)
	for _, f := range r.filetesHoy {
		r.objetos = append(r.objetos, f)
	}
	if r.tAccesos != nil {
		r.objetos = append(r.objetos, r.tAccesos.objetos()...)
	}
	for _, a := range r.accesos {
		r.objetos = append(r.objetos, a)
	}
	r.objetos = append(r.objetos, r.recientes.objetos()...)
	r.objetos = conCarga(r.objetos, r.cargaRec)
	if r.avisoPriv != nil {
		r.objetos = append(r.objetos, r.filetePriv, r.avisoPriv)
	}
	if r.avisoRec != nil {
		r.objetos = append(r.objetos, r.avisoRec)
	}
	r.objetos = append(r.objetos, r.conMenu...)
	for _, f := range r.filetesRec {
		r.objetos = append(r.objetos, f)
	}
	if r.restaurar != nil {
		r.objetos = append(r.objetos, r.fileteRestaurar, r.restaurar)
	}
	if r.almacen != nil {
		r.objetos = append(r.objetos, r.almacen)
	}
	for _, p := range r.privacidad {
		r.objetos = append(r.objetos, p)
	}
}

// titulo es el H1 de la portada: en Carril, «Tus aplicaciones»; en Marco, el saludo por
// la hora LOCAL, con el nombre de pila si se sabe.
func (l *Lanzador) titulo() string {
	if !tema.EsMarco() {
		return l.T.T("launcher.heading", nil)
	}
	saludo := l.T.T("launcher.greeting."+MomentoDelDia(l.Ahora.Hour()), nil)
	if l.Nombre == "" {
		return saludo
	}
	return saludo + ", " + l.Nombre
}

// dosColumnas dice si el cuerpo de Marco va en dos columnas: desde 1024 de VENTANA
// (`marco:lg:`). La portada mide lo que la hoja, que a ese ancho se separa del borde por
// los dos lados.
func (l *Lanzador) dosColumnas() bool {
	return tema.EsMarco() && l.Ancho()+2*tema.Forma("sheet-gap") >= ui.CorteLG
}

// rejillaApps es la rejilla de teselas de la forma en vigor: en Carril, los cortes de
// siempre; en Marco, tres columnas desde 1024 y, por debajo, las que quepan de 160.
func (r *lanzadorRenderer) rejillaApps(ventana float32) ui.Rejilla {
	switch {
	case !tema.EsMarco():
		return ui.RejillaTarjetas(ventana, HuecoRejilla, cortesApps)
	case r.l.dosColumnas():
		return ui.Rejilla{Fijas: ColumnasTeselasMarco, Hueco: HuecoTeselasMarco}
	}
	return ui.Rejilla{Min: MinimoTeselaMarco, Hueco: HuecoTeselasMarco}
}

// teselasDe construye la rejilla con esos productos.
func (r *lanzadorRenderer) teselasDe(visibles []Producto) []*TeselaApp {
	l, t := r.l, r.l.T
	out := make([]*TeselaApp, 0, len(visibles))
	for _, p := range visibles {
		desc := t.T(p.ClaveDescripcion(), nil)
		// Una tesela sustituida lleva el nombre de la aplicación en su descripción:
		// quien la pulsa tiene que saber ANTES que sale a otro producto.
		if sub, ok := l.Sustitutos[p.Marca.Clave()]; ok {
			desc += " · " + sub.Name
		}
		apagada := l.Apagados[p.Marca.Clave()]
		rotulo := t.T("launcher.appAria", i18n.Vars{"name": p.Nombre, "description": desc})
		if apagada {
			// Como la tesela desactivada de la web (`TeselaProducto`): en el sitio de la
			// descripción va el PORQUÉ, a la vista, y no solo en el rótulo accesible.
			desc = t.T("launcher.orgOnlyReason", nil)
			rotulo = p.Nombre + " — " + desc + " (" + t.T("launcher.disabled", nil) + ")"
		}
		sinLeer := insigniaDe(l.AvisosPorApp[p.Marca.Clave()], l.HayMasAvisos)
		if sinLeer != "" && !apagada {
			// El nombre accesible sustituye a lo de dentro: el número va también aquí.
			rotulo += ". " + t.T("inbox.unreadFilter", i18n.Vars{"count": l.AvisosPorApp[p.Marca.Clave()]})
		}
		tesela := NuevaTeselaApp(p, desc, rotulo, r.abrir(p))
		if !apagada {
			tesela.SinLeer = sinLeer
		}
		tesela.Vecina = r.vecina
		tesela.Deshabilitada = apagada
		tesela.Inerte = apagada
		if apagada {
			tesela.RotuloDeshabilitada = t.T("launcher.disabled", nil)
			tesela.RotuloAyuda = t.T("launcher.orgOnlyHelp", nil)
			tesela.NombreAyuda = t.T("launcher.orgOnlyHelpAria", i18n.Vars{"name": p.Nombre})
			ayudaURL := AyudaSoloOrganizaciones(p.Marca.Clave(), t.Locale())
			tesela.AlAyuda = func() {
				if l.AlAbrirURL != nil {
					l.AlAbrirURL(ayudaURL)
				}
			}
		}
		out = append(out, tesela)
	}
	return out
}

// vecina es el destino de una flecha, Inicio o Fin desde la tesela `t`, con el criterio
// de `navegarProducto` (web): solo las teselas que se pueden abrir (`a[href]`: la
// apagada no tiene), de las DOS rejillas —la de producto y la de apps conectadas, que
// la web junta en `[data-hub-galeria]`—; en horizontal la anterior o la siguiente en
// ese orden, y en vertical la de la fila más cercana por arriba o por abajo y, dentro
// de ella, la de columna más próxima. Se mira la posición ya colocada, igual que la web
// mira `getBoundingClientRect`, para que valga con 2, 3 o 5 columnas y en Marco.
func (r *lanzadorRenderer) vecina(t fyne.Focusable, tecla fyne.KeyName) fyne.Focusable {
	activas := r.galeria()
	i := -1
	for j, x := range activas {
		if fyne.Focusable(x) == t {
			i = j
		}
	}
	if i < 0 {
		return nil
	}
	switch tecla {
	case fyne.KeyHome:
		return activas[0]
	case fyne.KeyEnd:
		return activas[len(activas)-1]
	case fyne.KeyLeft:
		if i > 0 {
			return activas[i-1]
		}
	case fyne.KeyRight:
		if i+1 < len(activas) {
			return activas[i+1]
		}
	case fyne.KeyUp:
		return enOtraFila(activas, i, -1)
	case fyne.KeyDown:
		return enOtraFila(activas, i, 1)
	default:
	}
	return nil
}

// enGaleria es una tesela de cualquiera de las dos rejillas.
type enGaleria interface {
	fyne.Focusable
	fyne.CanvasObject
}

// galeria son las teselas que se pueden abrir, en orden: las de producto y, detrás,
// las de apps conectadas.
func (r *lanzadorRenderer) galeria() []enGaleria {
	activas := make([]enGaleria, 0, len(r.teselas)+len(r.conectadas))
	for _, x := range r.teselas {
		if !x.Inerte {
			activas = append(activas, x)
		}
	}
	for _, x := range r.conectadas {
		activas = append(activas, x)
	}
	return activas
}

// enOtraFila es la tesela de la fila más cercana por arriba (dir -1) o por abajo
// (dir 1) de `activas[i]` y, dentro de ella, la de columna más próxima; nil si no hay.
func enOtraFila(activas []enGaleria, i int, dir float32) fyne.Focusable {
	abs := func(f float32) float32 { return max(f, -f) }
	p := activas[i].Position()
	var mejor enGaleria
	var dy, dx float32
	for _, c := range activas {
		q := c.Position()
		if (q.Y-p.Y)*dir <= 1 {
			continue
		}
		cy, cx := abs(q.Y-p.Y), abs(q.X-p.X)
		if mejor == nil || cy < dy || (cy == dy && cx < dx) {
			mejor, dy, dx = c, cy, cx
		}
	}
	if mejor == nil {
		return nil // sin esto, un nil con tipo: el foco iría a ninguna parte
	}
	return mejor
}

func (r *lanzadorRenderer) abrir(p Producto) func() {
	return func() { r.l.abrirProducto(p.Marca.Clave(), "") }
}

// abrirProducto salta a un producto por su clave o, si la organización se lo ha dado a
// una aplicación de terceros, a ESA aplicación, sin la ruta: la de Sytue no existe en
// la otra y pegarla daría un enlace roto.
func (l *Lanzador) abrirProducto(clave, ruta string) {
	if sub, ok := l.Sustitutos[clave]; ok {
		if l.AlAbrirURL != nil {
			l.AlAbrirURL(sub.Href)
		}
		return
	}
	if p, ok := ProductoDe(clave); ok && l.AlAbrir != nil {
		l.AlAbrir(p, ruta)
	}
}

// tiene dice si se puede ofrecer algo de un producto: está en la instalación y esta cuenta
// lo puede usar.
func (l *Lanzador) tiene(clave string) bool {
	return !l.Apagados[clave] && (l.Levantados == nil ||
		slices.ContainsFunc(l.Levantados, func(p Producto) bool { return p.Marca.Clave() == clave }))
}

// ofrece dice si sale un acceso rápido: si su app se puede usar y, con ella sustituida,
// solo los del día, que llevan a la aplicación elegida. Los demás abren un alta que en la
// otra no existe.
func (l *Lanzador) ofrece(clave string) bool {
	s, sale := saltosAcceso[clave]
	if !sale {
		return true
	}
	_, sustituido := l.Sustitutos[s.producto]
	return l.tiene(s.producto) && (!sustituido || slices.Contains(AccionesDelDia, clave))
}

// acciones son los accesos rápidos, en el orden de `QUICK_ACTIONS`. De aquí salen
// la tarjeta de Carril y las píldoras de Marco: una sola lista, como en la web.
func (r *lanzadorRenderer) acciones() []accion {
	l := r.l
	ir := func(d Destino) func() {
		return func() {
			if l.AlIr != nil {
				l.AlIr(d)
			}
		}
	}
	saltar := func(acceso string) func() {
		s := saltosAcceso[acceso]
		return func() { l.abrirProducto(s.producto, s.ruta) }
	}
	// El destino de cada uno es el de la web, ruta a ruta. `quick.download` apunta al
	// sitio público y no a la pantalla de descargas de esta app: en la web tampoco
	// van al mismo sitio, y la paridad es de pantallas, no de criterio.
	todas := []accion{
		{"quick.search", GlifoAcceso{Icono: iconos.Buscar}, ir(ABuscar)},
		{"quick.compose", GlifoAcceso{Ruta: GlifoCorreo}, saltar("quick.compose")},
		{"quick.newDoc", GlifoAcceso{Ruta: GlifoFichero}, saltar("quick.newDoc")},
		{"quick.upload", GlifoAcceso{Ruta: GlifoSubir}, saltar("quick.upload")},
		{"quick.newEvent", GlifoAcceso{Ruta: GlifoAgenda}, saltar("quick.newEvent")},
		{"quick.newContact", GlifoAcceso{Icono: iconos.Usuario}, saltar("quick.newContact")},
		{"quick.newNote", GlifoAcceso{Icono: iconos.Lapiz}, saltar("quick.newNote")},
		{"quick.newChannel", GlifoAcceso{Icono: iconos.Comentario}, saltar("quick.newChannel")},
		{"quick.download", GlifoAcceso{Ruta: GlifoDescarga}, r.abrirWeb()},
		{"quick.devices", GlifoAcceso{Ruta: GlifoTelefono}, ir(ADispositivos)},
		{"quick.data", GlifoAcceso{Ruta: GlifoArchivo}, ir(ADatos)},
	}
	return slices.DeleteFunc(todas, func(a accion) bool { return !l.ofrece(a.clave) })
}

// accesosDe son esos en la tarjeta «Accesos rápidos» de Carril.
func (r *lanzadorRenderer) accesosDe() []*FilaAcceso {
	acciones := r.acciones()
	out := make([]*FilaAcceso, 0, len(acciones))
	for _, e := range acciones {
		f := NuevaFilaAcceso(r.l.T.T(e.clave, nil), e.glifo, e.pulsar)
		f.Tono = tonosAcceso[len(out)%len(tonosAcceso)]
		out = append(out, f)
	}
	return out
}

func (r *lanzadorRenderer) abrirWeb() func() {
	return func() {
		if r.l.AlAbrirURL != nil {
			r.l.AlAbrirURL("https://www." + api.ApexProd + "/downloads")
		}
	}
}

// conCarga añade el grupo de carga, si lo hay: un `*ui.BloquesEsqueleto` nil dentro de
// la lista sería un objeto que no es nil y que Fyne intentaría pintar.
func conCarga(objs []fyne.CanvasObject, g *ui.BloquesEsqueleto) []fyne.CanvasObject {
	if g == nil {
		return objs
	}
	return append(objs, g)
}

// hacerHoy monta la tarjeta «Hoy» con el estado en el que esté la agenda.
func (r *lanzadorRenderer) hacerHoy(v tema.Variante) {
	l, t := r.l, r.l.T
	abrir := enlace(t.T("today.openCalendar", nil), ui.Medio, func() { l.abrirProducto("calendar", "") })
	r.hoy = nuevaTarjeta(v, t.T("today.title", nil), nil, abrir)
	r.filasHoy, r.textoHoy, r.esqueleto, r.cargaHoy = nil, nil, nil, nil
	r.avisoHoy, r.fileteAviso = nil, nil
	r.alcance.Elegida = max(slices.Index(api.AlcancesDeAgenda, l.Alcance), 0)
	r.alcance.Refresh()
	r.fileteAlcance = canvas.NewRectangle(tema.Color("border", v))
	if l.Agenda.Parcial && (l.Agenda.Estado == Listo || l.Agenda.Estado == SinNada) {
		// Un calendario que no contestó deja la agenda a medias: se dice encima, para
		// que un día «tranquilo» no lo parezca (`text-warning-text text-xs`), entero.
		r.avisoHoy = ui.NuevoParrafo(t.T("today.partial", nil), tema.TextoXS, ui.Normal, "warning-text", v)
		r.fileteAviso = canvas.NewRectangle(tema.Color("border", v))
	}

	switch l.Agenda.Estado {
	case Cargando:
		// «filas Skeleton con la geometría real de la lista»: dos rótulos de
		// `0.875rem` al 70 % y al 55 %, en un `flex-col gap-2 p-4`, de un solo grupo.
		g := ui.NuevosBloquesEsqueleto()
		r.esqueleto = []fyne.CanvasObject{g.Bloque(0, tema.TextoRaiz.Tam), g.Bloque(0, tema.TextoRaiz.Tam)}
		r.cargaHoy = g.AMano()
	case SinNada:
		r.textoHoy = ui.Texto(t.T(vacioDe(l.Alcance), nil), tema.TextoSM, ui.Normal,
			tema.Color("text-muted", v))
	case Fallo, SinConexion, Prohibido:
		// La web enseña UNA línea apagada y no un estado vacío entero: la tarjeta es
		// de 398 px y el correo de abajo tiene que seguir viéndose.
		r.textoHoy = ui.Texto(t.T("today.unavailable", nil), tema.TextoSM, ui.Normal,
			tema.Color("text-muted", v))
	case Listo:
		r.filasHoy = r.filasDeEventos(v)
	}
	// El pie lleva su propio `border-t`, así que no cuenta para el `divide-y`.
	r.filetesHoy = Divisores(v, len(r.filasHoy))
	if n := l.Agenda.EventosDeMas(); n > 0 && l.Agenda.Estado == Listo {
		// La tarjeta enseña seis: lo que no cabe se cuenta y lleva a Calendar.
		r.filasHoy = append(r.filasHoy, NuevaFilaPie(iconos.Calendar,
			t.T("today.more", i18n.Vars{"count": n}), func() { l.abrirProducto("calendar", "") }))
	}
	if l.Agenda.HayCorreo && l.Agenda.Estado != Cargando {
		r.filasHoy = append(r.filasHoy, r.pieCorreo(v))
		if _, otra := l.Sustitutos["mail"]; !otra {
			for i, c := range l.Agenda.Ultimos {
				f := nuevaFilaUltimo(t, c, func() { l.abrirProducto("mail", "/?thread="+url.QueryEscape(c.Hilo)) })
				f.ultima = i == len(l.Agenda.Ultimos)-1
				r.filasHoy = append(r.filasHoy, f)
			}
		}
	}
}

// filasDeEventos son las de la agenda; en la semana, cortadas por día.
func (r *lanzadorRenderer) filasDeEventos(v tema.Variante) []fyne.CanvasObject {
	l := r.l
	dias := []diaDeAgenda{{Eventos: OrdenarEventos(l.Agenda.Eventos)}}
	if l.Alcance == api.AgendaDeSemana {
		dias = agendaPorDias(l.Agenda.Eventos, l.Ahora)
	}
	var enOrden []EventoDeHoy
	for _, d := range dias {
		enOrden = append(enOrden, d.Eventos...)
	}
	marcas := api.MarcasDeLaAgenda(enOrden, l.Ahora)
	if l.Alcance == api.AgendaDeManana {
		// «Siguiente» es el próximo de verdad: mirando solo mañana no se sabe si hoy queda
		// alguno.
		marcas = make([]api.EstadoDeEvento, len(enOrden))
	}
	var out []fyne.CanvasObject
	filas := make([]*FilaEvento, 0, len(enOrden))
	horas := make([]string, 0, len(enOrden))
	for _, d := range dias {
		if d.Dia != "" {
			out = append(out, nuevaFilaDia(l.rotuloDelDia(d.Dia)))
		}
		for _, e := range d.Eventos {
			f, o := r.filaDeEvento(v, e, marcas[len(filas)])
			filas, horas, out = append(filas, f), append(horas, f.Hora), append(out, o)
		}
	}
	// La hora es una columna de la lista: todas las filas, la del rótulo más ancho.
	columna := AnchoColumnaHora(horas)
	for _, f := range filas {
		f.AnchoHora = columna
	}
	return out
}

// pieCorreo es la línea de abajo de «Hoy»: la marca de Mail y el número de no leídos.
func (r *lanzadorRenderer) pieCorreo(v tema.Variante) fyne.CanvasObject {
	t := r.l.T
	texto := t.T("today.inboxZero", nil)
	if r.l.Agenda.SinLeer > 0 {
		texto = t.T("today.unread", i18n.Vars{"count": r.l.Agenda.SinLeer})
	}
	f := NuevaFilaCorreo(texto, func() { r.l.abrirProducto("mail", "") })
	_ = v
	return f
}

// hacerReciente monta la tarjeta «Reciente en toda la suite».
func (r *lanzadorRenderer) hacerReciente(v tema.Variante) {
	l, t := r.l, r.l.T
	verTodo := enlace(t.T("recent.viewAll", nil)+" →", ui.SemiNegrita, func() {
		if l.AlIr != nil {
			l.AlIr(AActividad)
		}
	})
	r.recientes = nuevaTarjeta(v, t.T("launcher.recentAll", nil), nil, verTodo)
	r.filas, r.avisoRec, r.esqRec, r.cargaRec, r.fraccRec = nil, nil, nil, nil, nil
	r.conMenu, r.restaurar, r.fileteRestaurar = nil, nil, nil
	r.almacen = nuevaTarjetaAlmacen(t, l.Cuota, func() { l.abrirProducto("drive", "") })
	r.avisoPriv, r.filetePriv = nil, nil
	if len(l.Reciente.SinLeer) > 0 && (l.Reciente.Estado == Listo || l.Reciente.Estado == SinNada) {
		r.avisoPriv = ui.NuevoParrafo(TextoSinLeer(t, l.Reciente.SinLeer), tema.TextoXS, ui.Normal, "warning-text", v)
		r.filetePriv = canvas.NewRectangle(tema.Color("border", v))
	}

	switch l.Reciente.Estado {
	case Cargando:
		// Las cuatro filas son UN grupo, que se anuncia con `recent.loading` como el
		// `role="status"` de la web.
		g := ui.NuevosBloquesEsqueleto()
		for i := range 4 {
			ancho1, ancho2 := float32(0.6), float32(0.35)
			if i%2 == 1 {
				ancho1, ancho2 = 0.45, 0.7
			}
			punto := g.Bloque(10, 10)
			punto.CornerRadius = 5 // `circle`
			r.esqRec = append(r.esqRec,
				punto,
				g.Bloque(0, tema.TextoRaiz.Tam),
				g.Bloque(0, tema.TextoXS.Tam),
				g.Bloque(3*tema.Rem, tema.TextoXS.Tam))
			r.fraccRec = append(r.fraccRec, ancho1, ancho2)
		}
		r.cargaRec = g.AMano().ConRotulo(t.T("recent.loading", nil))
	case Fallo, SinConexion, Prohibido:
		// Los fijados salen aunque el Hub no conteste: están en este equipo.
		r.filasReciente(nil)
		r.avisoRec = Aviso(t, v, l.Reciente.Estado, textosReciente, l.AlReintentar)
	case SinNada, Listo:
		if quitados := r.filasReciente(l.Reciente.Items); quitados > 0 {
			// Lo quitado se puede recuperar siempre, no solo mientras dura el aviso.
			r.restaurar = r.pieReciente(quitados)
			r.fileteRestaurar = canvas.NewRectangle(tema.Color("border", v))
		} else if len(r.filas) == 0 {
			r.avisoRec = Aviso(t, v, SinNada, textosReciente, func() { l.abrirProducto("drive", "") })
		}
	}
	r.filetesRec = Divisores(v, len(r.filas))
}

// filasReciente pone los fijados y, detrás, lo reciente; dice cuántos de estos se han
// quitado.
func (r *lanzadorRenderer) filasReciente(items []api.HubHit) (quitados int) {
	fijados, resto, quitados := r.l.Mios.Componer(items)
	for _, h := range fijados {
		r.conMenu = append(r.conMenu, r.filaConMenu(h, true))
	}
	caben := cabenRecientes
	if tema.EsMarco() { // `recientesVisibles`: el resto está en «Ver todo»
		caben = RecientesMarco
	}
	for _, h := range hasta(resto, caben) {
		r.conMenu = append(r.conMenu, r.filaConMenu(h, false))
	}
	return quitados
}

// TextoSinLeer es la línea que dice de qué productos falta la actividad porque vive en
// su repositorio privado y no se ha leído aquí: sus nombres, como el aviso de orígenes
// caídos de la búsqueda.
func TextoSinLeer(t *i18n.Translator, productos []string) string {
	nombres := make([]string, 0, len(productos))
	for _, c := range productos {
		if p, ok := ProductoDe(c); ok {
			nombres = append(nombres, p.Nombre)
			continue
		}
		nombres = append(nombres, c)
	}
	return t.T("recent.onDevice", i18n.Vars{"sources": strings.Join(nombres, t.T("search.partialJoin", nil))})
}

// textosReciente son las claves propias de la tarjeta de actividad. El vacío lleva su
// propia llamada a la acción («Empieza en Drive»), que la web pinta como enlace de
// verdad y no como botón que navega.
var textosReciente = Textos{
	Vacio:       "launcher.noActivity",
	VacioCuerpo: "recent.emptyBody",
	Accion:      "recent.emptyCta",
	Fallo:       "launcher.activityError",
	FalloCuerpo: "recent.hubDown",
	Ilustracion: new(iconos.VacioBusqueda),
}

func (r *lanzadorRenderer) filaDe(it api.HubHit) *FilaReciente {
	p, ok := ProductoDe(it.Source)
	f := NuevaFilaReciente(it.Title, ui.DetalleHit(r.l.T.Locale(), it), func() {
		switch {
		case r.l.AlAbrirHit != nil:
			r.l.AlAbrirHit(it)
		case r.l.AlAbrirURL != nil:
			r.l.AlAbrirURL(it.URL)
		}
	})
	f.Conocido = ok
	if ok {
		f.Marca, f.Origen = p.Marca, p.NombreCorto()
	} else {
		f.Origen = it.Source
	}
	if it.Timestamp != nil {
		f.Cuando = i18n.FormatTimeAgo(r.l.T.Locale(), *it.Timestamp, r.l.Ahora)
	}
	return f
}

// ---- Disposición ----

// alto es lo que ocupa la portada entera a ese ancho de ventana. Es la ÚNICA cuenta:
// `Layout` recorre lo mismo y el guardián compara contra ella.
func (r *lanzadorRenderer) alto(ventana float32) float32 {
	if r.marco != tema.EsMarco() {
		r.rehacer()
	}
	_, ancho := CajaContenido(ventana)
	r.medirCabecerasTarjetas(ventana, ancho)
	if tema.EsMarco() {
		return r.altoMarco(ventana, ancho)
	}
	y := MargenY
	y += r.cabecera.alto(ancho) + MargenRelojes + r.altoRelojes + MargenSeccion + r.altoPasos(ventana, ancho) + r.altoConexiones(ancho)
	y += r.altoRotuloApps(ancho) + MargenRotulo + r.altoRejilla(ventana, ancho) + MargenSeccion
	if len(r.conectadas) > 0 {
		y += tema.TextoXS.Linea + MargenRotulo + r.altoConectadas(ventana, ancho) + MargenSeccion
	}

	rt := ui.RejillaTarjetas(ventana, HuecoTarjetas, cortesTarjetas)
	altoHoy := r.hoy.alto(r.altoCuerpoHoy())
	altoAcc := r.tAccesos.alto(r.altoCuerpoAccesos())
	if rt.Columnas(ancho) == 1 {
		y += altoHoy + HuecoTarjetas + altoAcc + HuecoTarjetas + r.altoColumnaReciente(ancho)
	} else {
		anchoRec := ancho - rt.Paso(ancho)
		y += max(altoHoy+HuecoTarjetas+altoAcc, r.altoColumnaReciente(anchoRec))
	}
	return y + r.altoPie()
}

// medirCabecerasTarjetas da a SectionHeader el ancho que tendrá su tarjeta antes de
// preguntar el alto. Con ancho cero medía una fila, pero al pintar en el teléfono
// envolvía las acciones: las últimas filas quedaban fuera de la superficie de Card.
func (r *lanzadorRenderer) medirCabecerasTarjetas(ventana, ancho float32) {
	hoy, accesos, reciente := ancho, ancho, ancho
	if tema.EsMarco() {
		if r.l.dosColumnas() {
			principal, lado := columnasMarco(ancho)
			hoy, reciente = lado, lado
			if r.pocas() {
				reciente = principal
			}
		}
	} else {
		rejilla := ui.RejillaTarjetas(ventana, HuecoTarjetas, cortesTarjetas)
		if rejilla.Columnas(ancho) > 1 {
			hoy = rejilla.AnchoColumna(ancho)
			accesos, reciente = hoy, ancho-rejilla.Paso(ancho)
		}
	}
	for _, c := range []struct {
		tarjeta *tarjeta
		ancho   float32
	}{{r.hoy, hoy}, {r.tAccesos, accesos}, {r.recientes, reciente}} {
		if c.tarjeta != nil {
			c.tarjeta.medirCabecera(c.ancho)
		}
	}
	// Y al aviso de «Hoy», el suyo: va entero, y sus líneas cuentan para el alto.
	if r.hoy != nil {
		_, _, dentro := r.hoy.dentro(0, 0, hoy)
		r.anchoAvisoHoy = max(dentro-2*MargenEvento, 0)
	}
	if r.recientes != nil {
		_, _, dentro := r.recientes.dentro(0, 0, reciente)
		r.anchoAvisoPriv = max(dentro-2*MargenReciente, 0)
	}
}

// altoRejilla es lo que ocupa la rejilla de teselas: el alto de cada fila es el de su
// tesela más alta, como hace una fila implícita de CSS grid.
func (r *lanzadorRenderer) altoRejilla(ventana, ancho float32) float32 {
	if r.sinApps != nil {
		return ui.AltoParrafo(r.sinApps, ancho)
	}
	rj := r.rejillaApps(ventana)
	cols := rj.Columnas(ancho)
	anchoCol := rj.AnchoColumna(ancho)
	var alto float32
	for i := 0; i < len(r.teselas); i += cols {
		if i > 0 {
			alto += rj.Hueco
		}
		alto += r.altoFila(i, cols, anchoCol, ventana)
	}
	return alto
}

func (r *lanzadorRenderer) altoFila(desde, cols int, anchoCol, ventana float32) float32 {
	telefono := ventana < ui.CorteSM
	var alto float32
	for i := desde; i < len(r.teselas) && i < desde+cols; i++ {
		alto = max(alto, r.teselas[i].AltoEn(anchoCol, telefono))
	}
	if tema.EsMarco() {
		return max(alto, AltoTeselaCompacta)
	}
	return alto
}

// filasConectadas son los altos de las filas de la rejilla de aplicaciones conectadas:
// cada una lo que su tesela más alta, como las de producto.
func (r *lanzadorRenderer) filasConectadas(ventana, ancho float32) (cols int, col float32, filas []float32) {
	rj := r.rejillaApps(ventana)
	cols, col = rj.Columnas(ancho), rj.AnchoColumna(ancho)
	for i := 0; i < len(r.conectadas); i += cols {
		alto := AltoTeselaCompacta // Marco: como las propias (altoFila)
		for c := i; tema.EsMarco() && c < len(r.conectadas) && c < i+cols; c++ {
			alto = max(alto, AltoTeselaCompactaCon(LineasCompacta(r.conectadas[c].App.Description, col, ventana < ui.CorteSM)))
		}
		if !tema.EsMarco() {
			alto = 0
			for c := i; c < len(r.conectadas) && c < i+cols; c++ {
				alto = max(alto, AltoTesela(LineasDe(r.conectadas[c].App.Description, col)))
			}
		}
		filas = append(filas, alto)
	}
	return cols, col, filas
}

func (r *lanzadorRenderer) altoConectadas(ventana, ancho float32) float32 {
	_, _, filas := r.filasConectadas(ventana, ancho)
	alto := float32(max(len(filas)-1, 0)) * r.rejillaApps(ventana).Hueco
	for _, f := range filas {
		alto += f
	}
	return alto
}

func (r *lanzadorRenderer) colocarConectadas(x, y, ventana, ancho float32) float32 {
	rj := r.rejillaApps(ventana)
	cols, col, filas := r.filasConectadas(ventana, ancho)
	for f, alto := range filas {
		for c := range cols {
			i := f*cols + c
			if i >= len(r.conectadas) {
				break
			}
			r.conectadas[i].Move(fyne.NewPos(x+rj.X(ancho, c), y))
			r.conectadas[i].Resize(fyne.NewSize(col, alto))
		}
		y += alto + rj.Hueco
	}
	return y - rj.Hueco
}

// altoCuerpoHoy es lo que mide el interior de la tarjeta «Hoy»: las filas de evento
// (con su filete entre ellas) más el pie de correo, o el párrafo del estado.
func (r *lanzadorRenderer) altoCuerpoHoy() float32 {
	alto := r.altoAlcance()
	if len(r.esqueleto) > 0 {
		// El `p-4` es del propio esqueleto (`flex flex-col gap-2 p-4`), no de la tarjeta.
		return alto + 2*MargenEvento + float32(len(r.esqueleto))*tema.TextoRaiz.Tam +
			float32(len(r.esqueleto)-1)*HuecoEsqueleto
	}
	if r.avisoHoy != nil {
		alto += MedidaAvisoHoy(r.lineasAvisoHoy())
	}
	if r.textoHoy != nil {
		alto += tema.TextoSM.Linea + 2*AltoParrafoHoy // `px-4 py-3`
	}
	for i, f := range r.filasHoy {
		if i > 0 && !esPieHoy(f) {
			alto += tema.Borde // `divide-y`
		}
		alto += f.MinSize().Height
	}
	return alto
}

// lineasAvisoHoy es en cuántas líneas cae el aviso de agenda incompleta en el ancho que
// tiene la tarjeta (el de su último `colocar`; antes de colocarla, una).
func (r *lanzadorRenderer) lineasAvisoHoy() int {
	if r.avisoHoy == nil || r.anchoAvisoHoy <= 0 {
		return 1
	}
	return max(len(ui.LineasDe(r.avisoHoy, r.anchoAvisoHoy)), 1)
}

// altoCuerpoAccesos son las ocho filas con su `gap-1`. Solo en Carril: en Marco los
// accesos no llevan tarjeta.
func (r *lanzadorRenderer) altoCuerpoAccesos() float32 {
	if len(r.accesos) == 0 {
		return 0
	}
	return float32(len(r.accesos))*MedidaAcceso() + float32(len(r.accesos)-1)*SepAccesos
}

// altoCuerpoReciente es el interior de la tarjeta de actividad.
func (r *lanzadorRenderer) altoCuerpoReciente(ancho float32) float32 {
	if len(r.esqRec) > 0 {
		filas := len(r.esqRec) / 4
		return float32(filas)*MedidaReciente(true) + float32(filas-1)*tema.Borde
	}
	alto := r.altoAvisoPriv() + r.altoFilasReciente() + r.altoPieReciente()
	if r.avisoRec != nil {
		_, _, iw := r.recientes.dentro(0, 0, ancho)
		alto += r.avisoRec.MedidaVacio(iw)
	}
	return alto
}

func (r *lanzadorRenderer) altoFilasReciente() (alto float32) {
	for i, f := range r.conMenu {
		if i > 0 {
			alto += tema.Borde
		}
		alto += f.MinSize().Height
	}
	return alto
}

// Layout coloca la portada. Recorre lo mismo que `alto`, en el mismo orden.
func (r *lanzadorRenderer) Layout(t fyne.Size) {
	if t.Width <= 0 {
		return
	}
	r.fondo.Resize(fyne.NewSize(t.Width, max(t.Height, r.alto(t.Width))))
	r.cargaHoy.Cubrir(r.fondo.Size())
	r.cargaRec.Cubrir(r.fondo.Size())
	x, ancho := CajaContenido(t.Width)
	r.medirCabecerasTarjetas(t.Width, ancho)
	if tema.EsMarco() {
		r.colocarPie(x, r.colocarMarco(x, t.Width, ancho), ancho)
		return
	}
	y := r.colocarPasos(x, r.colocarRelojes(x, r.cabecera.colocar(x), ancho)+MargenSeccion, t.Width, ancho)
	y = r.colocarConexiones(x, y, ancho)
	y = r.colocarRotuloApps(x, y, ancho)
	y = r.colocarRejilla(x, y, t.Width, ancho) + MargenSeccion
	if len(r.conectadas) > 0 {
		r.rotuloCon.Colocar(x, y)
		y += tema.TextoXS.Linea + MargenRotulo
		y = r.colocarConectadas(x, y, t.Width, ancho) + MargenSeccion
	}

	rt := ui.RejillaTarjetas(t.Width, HuecoTarjetas, cortesTarjetas)
	altoHoy, altoAcc := r.altoCuerpoHoy(), r.altoCuerpoAccesos()
	if rt.Columnas(ancho) == 1 {
		r.hoy.colocar(x, y, ancho, altoHoy)
		r.colocarHoy(x, y, ancho)
		y += r.hoy.alto(altoHoy) + HuecoTarjetas
		r.colocarAccesos(x, y, ancho, altoAcc)
		y += r.tAccesos.alto(altoAcc) + HuecoTarjetas
		y = r.colocarReciente(x, y, ancho)
	} else {
		col := rt.AnchoColumna(ancho)
		r.hoy.colocar(x, y, col, altoHoy)
		r.colocarHoy(x, y, col)
		yAcc := y + r.hoy.alto(altoHoy) + HuecoTarjetas
		r.colocarAccesos(x, yAcc, col, altoAcc)
		fin := r.colocarReciente(x+rt.Paso(ancho), y, ancho-rt.Paso(ancho))
		y = max(yAcc+r.tAccesos.alto(altoAcc), fin)
	}

	r.colocarPie(x, y, ancho)
}

// altoPasos es lo que ocupa «Primeros pasos» con su `mb-4`; 0 sin tarjeta.
func (r *lanzadorRenderer) altoPasos(ventana, ancho float32) float32 {
	if r.pasos == nil {
		return 0
	}
	r.pasos.Ventana = ventana
	return r.pasos.AltoPara(ancho) + MargenPasos
}

// colocarPasos pone «Primeros pasos» en `y`, bajo la cabecera y encima de todo lo demás,
// como en la web, y devuelve dónde sigue la página.
func (r *lanzadorRenderer) colocarPasos(x, y, ventana, ancho float32) float32 {
	if r.pasos == nil {
		return y
	}
	r.pasos.Ventana = ventana
	h := r.pasos.AltoPara(ancho)
	r.pasos.Move(fyne.NewPos(x, y))
	r.pasos.Resize(fyne.NewSize(ancho, h))
	return y + h + MargenPasos
}

// altoConexiones es lo que ocupan las tarjetas de conectar, cada una con su `mb-4`; 0
// sin ninguna.
func (r *lanzadorRenderer) altoConexiones(ancho float32) float32 {
	if r.atajosConexiones == nil {
		return 0
	}
	return ui.AltoA(r.atajosConexiones, ancho)
}

// colocarConexiones pone las tarjetas de conectar en `y`, bajo «Primeros pasos» y encima
// de las apps, en las dos formas: es donde las pone `Launcher.tsx`, entre
// `<PrimerosPasos>` y la rejilla. Devuelve dónde sigue la página.
func (r *lanzadorRenderer) colocarConexiones(x, y, ancho float32) float32 {
	if r.atajosConexiones == nil {
		return y
	}
	h := r.altoConexiones(ancho)
	r.atajosConexiones.Move(fyne.NewPos(x, y))
	r.atajosConexiones.Resize(fyne.NewSize(ancho, h))
	return y + h
}

// colocarPie pone el aviso de privacidad, centrado, bajo el cuerpo que acaba en `y`.
func (r *lanzadorRenderer) colocarPie(x, y, ancho float32) {
	y += margenPagina() + MargenAviso
	for _, p := range r.privacidad {
		w := ui.Medir(p.Text, tema.TextoXS, ui.Normal).Width
		ui.ColocarTexto(p, tema.TextoXS, x+(ancho-w)/2, y)
		y += tema.TextoXS.Linea
	}
}

// altoPie es lo que ocupa ese aviso con sus márgenes.
func (r *lanzadorRenderer) altoPie() float32 {
	return margenPagina() + MargenAviso + float32(len(r.privacidad))*tema.TextoXS.Linea + MargenY
}

// margenPagina es el `py-8` de la página, que en Marco es `marco:py-5`. El `pb-8` del
// aviso de privacidad, que va fuera de ella, no cambia.
func margenPagina() float32 {
	if tema.EsMarco() {
		return MargenYMarco
	}
	return MargenY
}

// ---- La disposición de Marco ----

// pocas dice si «Reciente» baja a la columna de las apps: con seis o menos —dos filas de
// tres— y solo en dos columnas (`pocas && 'marco:lg:…'`). Al lado queda «Hoy».
func (r *lanzadorRenderer) pocas() bool {
	return r.l.dosColumnas() && len(r.teselas) <= PocasApps
}

// altoCabeceraMarco es el saludo con sus píldoras, del borde de la página al cuerpo.
func (r *lanzadorRenderer) altoCabeceraMarco(ancho float32) float32 {
	alto := MargenYMarco + r.cabecera.alto(ancho) + MargenRelojes + r.altoRelojes
	if r.tiraPildoras != nil {
		alto += MargenPildoras + r.altoPildoras
	}
	return alto + r.margenCabeceraMarco()
}

// margenCabeceraMarco es el `marco:lg:mb-3 mb-8`: en una columna la portada es una lista de
// secciones, y la de las apps va tan separada de las píldoras como las demás entre sí.
func (r *lanzadorRenderer) margenCabeceraMarco() float32 {
	if r.l.dosColumnas() {
		return MargenCabeceraMarco
	}
	return MargenSeccion
}

// colocarCabeceraMarco lo coloca y devuelve dónde empieza el cuerpo.
func (r *lanzadorRenderer) colocarCabeceraMarco(x, ancho float32) float32 {
	y := r.colocarRelojes(x, r.cabecera.colocarEn(x, MargenYMarco), ancho)
	if r.tiraPildoras != nil {
		y += MargenPildoras
		r.tiraPildoras.Move(fyne.NewPos(x, y))
		r.tiraPildoras.Resize(fyne.NewSize(ancho, r.altoPildoras))
		y += r.altoPildoras
	}
	return y + r.margenCabeceraMarco()
}

// altoPrincipalMarco es lo que ocupa la columna de las apps a ese ancho: cada sección con
// su rótulo y `mb-8` entre ellas. La última lo pierde en dos columnas
// (`marco:lg:last:mb-0`) y lo conserva en una, donde separa las apps de «Hoy».
func (r *lanzadorRenderer) altoPrincipalMarco(ventana, ancho float32) float32 {
	alto := r.altoRotuloApps(ancho) + MargenRotulo + r.altoRejilla(ventana, ancho)
	if len(r.conectadas) > 0 {
		alto += MargenSeccion + tema.TextoXS.Linea + MargenRotulo + r.altoConectadas(ventana, ancho)
	}
	if !r.l.dosColumnas() {
		alto += MargenSeccion
	}
	return alto
}

// altoMarco es `alto` en la forma Marco. `colocarMarco` recorre lo mismo.
//
// ponytail: con pocas apps «Hoy» abarca las dos filas de la rejilla (`row-span-2`), y si
// midiera más que las apps y «Reciente» juntas el navegador repartiría lo que sobra
// entre las dos filas, bajando «Reciente». Aquí «Reciente» se queda a 16 de las apps:
// hacen falta más de ocho eventos en el día para que se note.
func (r *lanzadorRenderer) altoMarco(ventana, ancho float32) float32 {
	y := r.altoCabeceraMarco(ancho) + r.altoPasos(ventana, ancho) + r.altoConexiones(ancho)
	hoy := r.hoy.alto(r.altoCuerpoHoy())
	rec := r.altoColumnaReciente
	principal, lado := columnasMarco(ancho)
	switch {
	case r.pocas():
		y += max(r.altoPrincipalMarco(ventana, principal)+HuecoColumnasMarco+rec(principal), hoy)
	case r.l.dosColumnas():
		y += max(r.altoPrincipalMarco(ventana, principal), hoy+HuecoTarjetasMarco+rec(lado))
	default:
		y += r.altoPrincipalMarco(ventana, ancho) + hoy + HuecoTarjetasMarco + rec(ancho)
	}
	return y + r.altoPie()
}

// colocarMarco coloca la portada de Marco y devuelve dónde acaba su cuerpo: el saludo con
// sus píldoras y, debajo, las apps con «Hoy» y «Reciente» a su derecha desde 1024 —o
// «Reciente» bajo las apps si son pocas—, y en una columna por debajo.
func (r *lanzadorRenderer) colocarMarco(x, ventana, ancho float32) float32 {
	y := r.colocarConexiones(x, r.colocarPasos(x, r.colocarCabeceraMarco(x, ancho), ventana, ancho), ancho)
	interior := r.altoCuerpoHoy()
	hoy := func(hx, hy, hw float32) float32 {
		r.hoy.colocar(hx, hy, hw, interior)
		r.colocarHoy(hx, hy, hw)
		return hy + r.hoy.alto(interior)
	}
	if !r.l.dosColumnas() {
		y = hoy(x, r.colocarPrincipalMarco(x, y, ventana, ancho), ancho)
		return r.colocarReciente(x, y+HuecoTarjetasMarco, ancho)
	}
	principal, lado := columnasMarco(ancho)
	xLado := x + principal + HuecoColumnasMarco
	fin := r.colocarPrincipalMarco(x, y, ventana, principal)
	finHoy := hoy(xLado, y, lado)
	if r.pocas() {
		return max(r.colocarReciente(x, fin+HuecoColumnasMarco, principal), finHoy)
	}
	return max(fin, r.colocarReciente(xLado, finHoy+HuecoTarjetasMarco, lado))
}

// colocarPrincipalMarco pone las apps y, si las hay, las conectadas; devuelve dónde
// acaba la columna, con el `mb-8` de la última sección solo en una columna.
func (r *lanzadorRenderer) colocarPrincipalMarco(x, y, ventana, ancho float32) float32 {
	y = r.colocarRotuloApps(x, y, ancho)
	y = r.colocarRejilla(x, y, ventana, ancho)
	if len(r.conectadas) > 0 {
		y += MargenSeccion
		r.rotuloCon.Colocar(x, y)
		y += tema.TextoXS.Linea + MargenRotulo
		y = r.colocarConectadas(x, y, ventana, ancho)
	}
	if !r.l.dosColumnas() {
		y += MargenSeccion
	}
	return y
}

func (r *lanzadorRenderer) colocarRejilla(x, y, ventana, ancho float32) float32 {
	if r.sinApps != nil {
		return ponerParrafo(r.sinApps, x, y, ancho, true)
	}
	rj := r.rejillaApps(ventana)
	cols := rj.Columnas(ancho)
	col := rj.AnchoColumna(ancho)
	for i := 0; i < len(r.teselas); i += cols {
		alto := r.altoFila(i, cols, col, ventana)
		for c := 0; c < cols && i+c < len(r.teselas); c++ {
			o := r.teselas[i+c]
			o.Move(fyne.NewPos(x+rj.X(ancho, c), y))
			o.Resize(fyne.NewSize(col, alto))
		}
		y += alto + rj.Hueco
	}
	if len(r.teselas) > 0 {
		y -= rj.Hueco
	}
	return y
}

// colocarHoy pone el interior de la tarjeta «Hoy».
func (r *lanzadorRenderer) colocarHoy(x, y, ancho float32) {
	ix, iy, iw := r.hoy.dentro(x, y, ancho)
	r.colocarAlcance(ix, iy, iw)
	iy += r.altoAlcance()
	// El esqueleto trae su `p-4`; las barras, al 70 % y al 55 % de lo que queda dentro.
	barra := max(iw-2*MargenEvento, 0)
	for i, e := range r.esqueleto {
		e.Move(fyne.NewPos(ix+MargenEvento, iy+MargenEvento+float32(i)*(tema.TextoRaiz.Tam+HuecoEsqueleto)))
		e.Resize(fyne.NewSize(barra*0.7, tema.TextoRaiz.Tam))
	}
	if len(r.esqueleto) == 2 {
		r.esqueleto[1].Resize(fyne.NewSize(barra*0.55, tema.TextoRaiz.Tam))
	}
	if r.avisoHoy != nil {
		cabe := max(iw-2*MargenEvento, 0)
		r.avisoHoy.Move(fyne.NewPos(ix+MargenEvento, iy+AltoEvento))
		r.avisoHoy.Resize(fyne.NewSize(cabe, float32(r.lineasAvisoHoy())*tema.TextoXS.Linea))
		iy += MedidaAvisoHoy(r.lineasAvisoHoy()) - tema.Borde
		ColocarDivisor(r.fileteAviso, ix, iy, iw)
		iy += tema.Borde
	}
	if r.textoHoy != nil {
		ui.ColocarTexto(r.textoHoy, tema.TextoSM, ix+MargenEvento, iy+AltoParrafoHoy)
		iy += tema.TextoSM.Linea + 2*AltoParrafoHoy
	}
	for i, f := range r.filasHoy {
		if i > 0 && !esPieHoy(f) {
			if i-1 < len(r.filetesHoy) {
				ColocarDivisor(r.filetesHoy[i-1], ix, iy, iw)
			}
			iy += tema.Borde
		}
		h := f.MinSize().Height
		f.Move(fyne.NewPos(ix, iy))
		f.Resize(fyne.NewSize(iw, h))
		iy += h
	}
}

// esPieHoy dice si la fila es del pie («+N», el correo y los últimos): lleva su propio
// `border-t` dentro del alto o ninguno, así que no suma el hueco del `divide-y`.
func esPieHoy(f fyne.CanvasObject) bool {
	switch f.(type) {
	case *FilaCorreo, *filaUltimo:
		return true
	}
	return false
}

func (r *lanzadorRenderer) colocarAccesos(x, y, ancho, interior float32) {
	r.tAccesos.colocar(x, y, ancho, interior)
	ix, iy, iw := r.tAccesos.dentro(x, y, ancho)
	for _, a := range r.accesos {
		a.Move(fyne.NewPos(ix, iy))
		a.Resize(fyne.NewSize(iw, MedidaAcceso()))
		iy += MedidaAcceso() + SepAccesos
	}
}

// altoAvisoPriv es lo que ocupa la línea de «falta la actividad de …», con su filete;
// cero sin ella.
func (r *lanzadorRenderer) altoAvisoPriv() float32 {
	if r.avisoPriv == nil {
		return 0
	}
	return MedidaAvisoHoy(r.lineasAvisoPriv())
}

func (r *lanzadorRenderer) lineasAvisoPriv() int {
	if r.avisoPriv == nil || r.anchoAvisoPriv <= 0 {
		return 1
	}
	return max(len(ui.LineasDe(r.avisoPriv, r.anchoAvisoPriv)), 1)
}

func (r *lanzadorRenderer) colocarReciente(x, y, ancho float32) float32 {
	interior := r.altoCuerpoReciente(ancho)
	r.recientes.colocar(x, y, ancho, interior)
	ix, iy, iw := r.recientes.dentro(x, y, ancho)
	if r.avisoPriv != nil {
		// Encima de todo, como el de «Hoy»: entero, y con su `border-b`.
		r.avisoPriv.Move(fyne.NewPos(ix+MargenReciente, iy+AltoEvento))
		r.avisoPriv.Resize(fyne.NewSize(max(iw-2*MargenReciente, 0), float32(r.lineasAvisoPriv())*tema.TextoXS.Linea))
		iy += r.altoAvisoPriv() - tema.Borde
		ColocarDivisor(r.filetePriv, ix, iy, iw)
		iy += tema.Borde
	}
	for i := 0; i+3 < len(r.esqRec); i += 4 {
		fy := iy + float32(i/4)*(MedidaReciente(true)+tema.Borde)
		r.esqRec[i].Move(fyne.NewPos(ix+MargenReciente, fy+altoReciente()+2))
		r.esqRec[i].Resize(fyne.NewSize(10, 10))
		cx := ix + MargenReciente + 10 + HuecoReciente
		r.esqRec[i+1].Move(fyne.NewPos(cx, fy+altoReciente()))
		r.esqRec[i+2].Move(fyne.NewPos(cx, fy+altoReciente()+tema.TextoRaiz.Linea))
		r.esqRec[i+3].Move(fyne.NewPos(ix+iw-MargenReciente-3*tema.Rem, fy+altoReciente()))
		// Las barras, a su fracción de la columna de texto (`flex-1` entre el punto y
		// la meta de `3rem`, con `gap-3`). Hasta el 2026-11-16 eran `ui.Esqueleto` que
		// nadie redimensionaba: se quedaban en 0 × 0 y la fila de carga era solo el
		// punto.
		columna := max(iw-2*MargenReciente-10-2*HuecoReciente-3*tema.Rem, 0)
		f := r.fraccRec[i/2 : i/2+2]
		r.esqRec[i+1].Resize(fyne.NewSize(columna*f[0], tema.TextoRaiz.Tam))
		r.esqRec[i+2].Resize(fyne.NewSize(columna*f[1], tema.TextoXS.Tam))
		r.esqRec[i+3].Resize(fyne.NewSize(3*tema.Rem, tema.TextoXS.Tam))
	}
	for i, f := range r.conMenu {
		if i > 0 {
			ColocarDivisor(r.filetesRec[i-1], ix, iy, iw)
			iy += tema.Borde
		}
		iy = ponerObjeto(f, ix, iy, fyne.NewSize(iw, f.MinSize().Height), true)
	}
	if r.avisoRec != nil {
		iy = ponerObjeto(r.avisoRec, ix, iy, fyne.NewSize(iw, r.avisoRec.MedidaVacio(iw)), true)
	}
	r.colocarPieReciente(ix, iy, iw)
	return r.colocarAlmacen(x, y+r.recientes.alto(interior), ancho)
}
