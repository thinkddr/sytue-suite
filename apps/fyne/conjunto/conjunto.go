// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package conjunto monta productos de la suite como SECCIONES de un solo binario, y el
// mismo código como la app suelta de siempre.
//
// Decisión del dueño (2026-12-06): Apple rechazó Sytue Cast por 4.3(a) —quince apps
// casi iguales cuentan como spam—, así que SOLO en las tiendas de Apple la suite sale
// como Sytue One (`cmd/hub`, `eu.sytue.one`) con Docus, Calcus, Diapos, CertiPDF,
// Notes, Drive, Photos, Bases y ERP dentro, con la etiqueta de compilación `conjunto`; y
// más adelante Sytue Mail (`cmd/mail`) con Contacts. Android, el .dmg de Developer ID,
// Linux y Windows no cambian: cada `cmd/<app>` sigue siendo su propio binario.
//
// Un producto se describe UNA vez, como [Seccion], en `apps/fyne/secciones/<app>`: lo
// que hasta ahora hacía su `cmd/<app>/main.go` menos lo que es del proceso (la app de
// Fyne, la sesión, la ventana, la barra de la suite, el bucle). Ese resto lo pone quien
// la ejecuta:
//
//   - [Solo], la app suelta: lo mismo que hacía cada `main`, paso a paso. Cada
//     `cmd/<app>/main.go` queda en `conjunto.Solo(<app>.Seccion)`.
//   - [Ejecutar], el conjunto: una ventana, una barra de la suite y las secciones
//     montadas cuando se visitan.
//
// Las reglas que una sección tiene que cumplir para valer en los dos, y quién toca qué
// mientras se reparte el trabajo, están en LEEME.md, al lado.
package conjunto

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/sincuenta"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Seccion es un producto de la suite listo para montarse: suelto ([Solo]) o dentro de
// un conjunto ([Ejecutar]). Se declara como variable en `secciones/<app>`
// (`bases.Seccion`) y no lleva estado: lo que vive se crea en Montar.
type Seccion struct {
	// Producto es la clave del producto: su esquema sin `sytue-` (`api.Esquema`), la de
	// `Suite.URL`, la de `api.LeerApertura` y la de `storage`. "bases", "docs" (Docus),
	// "sheets" (Calcus), "slides" (Diapos), "pdf" (CertiPDF), "one" (el Hub).
	Producto string
	// Marca es su marca: la de la barra de la suite, la del carril del conjunto y, sin
	// otra cosa, el nombre de su ventana. Su Clave() es Producto.
	Marca iconos.Producto
	// Traductor carga su catálogo en el idioma de la suite. Lo llama quien la ejecuta
	// ANTES de montarla: el widget lo necesita aunque la sección no se abra nunca.
	Traductor func(i18n.Locale) (*i18n.Translator, error)
	// Widget publica su widget nativo con la suite que le toca
	// (`s.PublicadorWidget(s.FuenteWidget(t))`, ADR 0078). [Solo] lo llama donde lo
	// llamaba el `main`, antes de montar; un conjunto, para TODAS sus secciones al
	// arrancar, montadas o no: el widget se refresca aunque nadie abra la sección. nil:
	// sin widget.
	Widget func(s *sesion.Suite, t *i18n.Translator)
	// Montar construye la sección: sus pantallas, su almacenamiento privado (`cifrado`)
	// y sus receptores de enlaces, ficheros, teclas y lo que se suelta. Corre en el hilo
	// de la interfaz, puede correr ANTES de que haya escena (iOS lanza la app solo para
	// el widget) y no carga nada: lo que cargue va en [Montada.Arrancar]. Con error, quien
	// la ejecuta enseña el fallo del almacenamiento cifrado (`matrix.failed`) en su lugar.
	Montar func(*Contexto) (*Montada, error)
	// SinCuenta es la app entera para quien no usa cuenta de Sytue (`local/apps/<app>`,
	// ADR 0116): crea su ventana y corre su bucle. No comparte nada con Montar.
	SinCuenta func(fyne.App) error
}

// Contexto es lo que una sección recibe de quien la ejecuta. Lo construye [Solo] o el
// anfitrión de [Ejecutar]; una sección no lo construye.
type Contexto struct {
	// Suite es la sesión de la suite TAL COMO LA VE ESTA SECCIÓN (sesion.Suite.Seccion):
	// sus AlAbrirURL, AlAbrirFichero, RutaPropia, AceptarFicheros, el widget y el
	// consumidor del almacenamiento son los de SU producto. En [Solo] es la del binario
	// sin más. Con ella se construyen los clientes de `api` (`Suite.URL`, `Suite.Sesion`)
	// y se le da a `cifrado`, como hasta ahora.
	Suite *sesion.Suite
	// App es la app de Fyne del proceso: la del conjunto entero, no la de la sección.
	// Sirve para `OpenURL`, el portapapeles, las preferencias y ventanas aparte (presentar
	// en Diapos); su Metadata() es la del BINARIO, así que no dice qué producto es esto
	// (para eso, Producto y Nombre).
	App fyne.App
	// Traductor es el de la sección (Seccion.Traductor), ya cargado.
	Traductor *i18n.Translator
	// Ventana es la ventana de la sección. En [Solo] es la ventana de verdad; en un
	// conjunto, un apoderado (ver [Ventana]).
	Ventana Ventana
	// Producto y Marca son los de la Seccion.
	Producto string
	Marca    iconos.Producto
	// Nombre es el nombre del producto como lo enseña la ventana: el de su
	// `FyneApp.toml` en [Solo] y su Marca.Nombre() en un conjunto (cuya Metadata dice
	// «Sytue One»). Es el título de la ventana sin documento abierto.
	Nombre string

	// activa la pone el anfitrión del conjunto; nil es «siempre», que es lo de [Solo].
	activa func() bool
	// cerrar es el gesto de cerrar la ventana.
	cerrar func()
}

// Cerrar repite el gesto de cerrar la ventana, con su AntesDeCerrar: es como sigue una
// sección que lo paró para preguntar algo, una vez que le contestan.
func (c *Contexto) Cerrar() {
	if c.cerrar != nil {
		c.cerrar()
	}
}

// Abrir lleva a `ruta` del producto `producto`: a otra sección si este binario la lleva
// dentro, o a su app o a su web si no. Es `api.AbrirEn` con la sesión de la sección, y
// dentro de un conjunto lo que es una sección lo recoge `api.EnElConjunto` antes de que
// llegue al sistema. Volver a esta misma sección es `Abrir(c.Producto, "")`.
func (c *Contexto) Abrir(producto, ruta string) error {
	return api.AbrirEn(c.App, c.Suite.Apex(), producto, c.Suite.Organizacion(), ruta)
}

// Activa dice si la sección es la que se ve. Suelta, siempre. En un conjunto, lo que
// la sección hace sin que nadie lo pida —una carga que vuelve, un enlace que estaba
// esperando— mira esto antes de tocar lo compartido (la barra, el título).
func (c *Contexto) Activa() bool {
	return c.activa == nil || c.activa()
}

// Montada es la sección ya construida. Solo Objeto es obligatorio; cada función nil es
// «nada que hacer».
type Montada struct {
	// Objeto es su contenido, debajo de la barra de la suite: lo que el `main` le daba a
	// `barra.Montar(…)`.
	Objeto fyne.CanvasObject
	// Barra configura la barra de la suite para esta sección: `ConSinSesionPropia`,
	// `CederAtajoSi`, `ConAtajosDeApp`, `CallarAvisosSi`… Se llama antes de que la barra
	// se monte y, en un conjunto, cada vez que la sección pasa al frente, con la barra ya
	// cambiada a su producto. No se guarda la barra para tocarla después: lo que dependa
	// de algo que aún no hay se le pasa como función que lo mira al llamarla.
	Barra func(*ui.BarraSuite)
	// Titulo es el título de la ventana recién montada; vacío, Contexto.Nombre. Después
	// lo cambia la sección con Ventana.SetTitle, como hasta ahora.
	Titulo string
	// Arrancar es lo que el `main` hacía dentro de `CuandoHayaEscena`: pedir la lista,
	// abrir el almacenamiento privado. Se llama UNA vez, ya con escena; en un conjunto,
	// la primera vez que la sección se ve.
	Arrancar func()
	// AlActivar y AlDesactivar: la sección pasa al frente o deja de estarlo. AlActivar va
	// siempre después de Arrancar. Suelta, AlActivar se llama una vez, justo después de
	// Arrancar, y AlDesactivar nunca.
	AlActivar, AlDesactivar func()
	// AntesDeCerrar prepara la sección para cerrar la ventana y dice si ya se puede: false
	// la deja abierta, y el siguiente intento de cerrar vuelve a preguntar (Notepads con
	// una edición cifrada que aún no ha llegado a su diario). La que pregunta algo a la
	// persona sigue luego con Contexto.Cerrar. Se engancha con la escena.
	AntesDeCerrar func() bool
	// Cerrar suelta lo que la sección tiene abierto (el almacenamiento privado, sus
	// flujos) cuando la ventana se cierra: el `SetOnClosed` del `main`.
	Cerrar func()
	// AlServicio atiende los servicios de macOS (`escritorio.AlServicio`) que su producto
	// declara en `FyneApp.toml`, en el hilo de la interfaz, con la sección ya al frente. Puede
	// llegar antes de que haya nadie dentro: la sección lo guarda como guarda un enlace.
	AlServicio func(servicio, texto string, rutas []string)
	// Bucle sustituye a `ShowAndRun`: Drive en Windows se queda en la bandeja
	// (`cmd/drive/residente.go`), y el Hub arranca sin ventana al iniciar sesión. Se llama
	// después de `Suite.Arrancar`, y nil es `ShowAndRun`. En un conjunto vale el de la
	// principal.
	Bucle func()
}

// Ventana es la ventana que ve una sección: un fyne.Window ENTERO, que se le pasa tal
// cual a sus pantallas, a `cifrado`, a `soltar` y a la sesión. En [Solo] es la ventana
// de verdad. En un conjunto es un APODERADO por sección sobre la única ventana real,
// porque hay ranuras de la ventana y del lienzo que solo admiten un receptor y cada
// sección pone el suyo:
//
//   - lo que GUARDA por sección y el anfitrión pone en la ventana real mientras la
//     sección está al frente: SetTitle, SetOnDropped, SetCloseIntercept, SetOnClosed
//     (se llama al cerrar la ventana real, con todas las montadas) y, en su lienzo
//     ([Lienzo]), SetOnTypedKey, SetOnTypedRune, AddShortcut y RemoveShortcut, con sus
//     lectores (`OnTypedKey`, que Drive encadena);
//   - SetContent y Content son el contenido de la SECCIÓN (Montada.Objeto), no el de la
//     ventana;
//   - lo demás (Resize, Show, RequestFocus, FullScreen, Clipboard, Overlays, Focus…)
//     pasa a la ventana real;
//   - `driver.NativeWindow` (lo que mira `soltar` para saber en qué ventana cae algo)
//     solo responde mientras la sección está al frente, para que lo soltado llegue a la
//     que se ve.
//
// El anfitrión no los copia a la ventana real al cambiar: pone en ella UN repartidor por
// ranura (y por nombre de atajo) que pregunta, al llegar algo, a la sección al frente.
//
// Lo que NO pasa por el apoderado: `Driver().CanvasForObject(o)` devuelve el lienzo
// REAL. Un receptor de teclas o atajos que se ponga ahí lo ve toda la ventana, también
// con otra sección al frente, y pisa el repartidor. Las secciones los ponen en
// `Contexto.Ventana.Canvas()`; un widget sin contexto, en `ui.LienzoDeSeccion(o)`
// (`editor/marco.go`, `atajoImprimir`; `editor/atras.go`).
type Ventana interface {
	fyne.Window

	// SetTitle: el título de la sección.
	SetTitle(titulo string)
	// SetOnDropped: los ficheros soltados sobre la sección.
	SetOnDropped(func(fyne.Position, []fyne.URI))
	// SetCloseIntercept: el gesto de cerrar con la sección al frente.
	SetCloseIntercept(func())
	// SetOnClosed: la ventana se ha cerrado.
	SetOnClosed(func())
	// Canvas es su [Lienzo].
	Canvas() fyne.Canvas
}

// Lienzo es el lienzo de una [Ventana]: el de verdad en [Solo] y, en un conjunto, el
// apoderado que guarda por sección estas ranuras, que solo admiten un receptor, y las
// pone en el lienzo real mientras la sección está al frente. Lo demás pasa al real.
type Lienzo interface {
	fyne.Canvas

	// SetOnTypedKey y OnTypedKey: las teclas especiales de la sección.
	SetOnTypedKey(func(*fyne.KeyEvent))
	OnTypedKey() func(*fyne.KeyEvent)
	// SetOnTypedRune y OnTypedRune: las letras de la sección.
	SetOnTypedRune(func(rune))
	OnTypedRune() func(rune)
	// AddShortcut y RemoveShortcut: sus atajos.
	AddShortcut(fyne.Shortcut, func(fyne.Shortcut))
	RemoveShortcut(fyne.Shortcut)
}

// Config es un conjunto: las secciones de un binario.
type Config struct {
	// App es la app de Fyne; nil, `app.New()`. Se pasa cuando el `main` tiene algo que
	// hacer antes con ella (el Hub trae la copia que ya estaba abierta).
	App fyne.App
	// Principal es la sección con la que abre (Inicio, el Hub) y cuya identidad lleva el
	// binario: su `FyneApp.toml`, su esquema, su widget en `<bundle>.json`, su vuelta de
	// Sytue ID. Se monta al arrancar.
	Principal Seccion
	// Secciones son las demás, en el orden del carril. Ninguna se monta hasta que se
	// visita o le llega un enlace.
	Secciones []Seccion
	// SelectorSuperior pone el cambio entre secciones en un único icono selector en la
	// barra superior (`BarraSuite`), sin carril a la izquierda ni barra de pestañas abajo,
	// para dejar todo el área de la ventana al contenido (Sytue Mail con Contacts).
	SelectorSuperior bool
}

// sinCuenta es la sección para quien no usa cuenta.
func (s Seccion) sinCuenta() sincuenta.App {
	return sincuenta.App{Producto: s.Producto, Marca: s.Marca, Ejecutar: s.SinCuenta}
}
