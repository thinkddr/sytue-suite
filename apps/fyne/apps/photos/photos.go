// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package photos es Sytue Photos en Fyne, con paridad 1:1 con
// `apps/frontend/apps/photos` (ADR 0048).
//
// # Cómo está organizado, y por qué así
//
// Cada pantalla es una FUNCIÓN que recibe sus datos ya resueltos y devuelve un
// `fyne.CanvasObject`. No hay máquina de estados, ni interfaz de «fuente de datos», ni
// contenedor de inyección: la sección (`secciones/photos`) rellena la estructura desde
// `apps/nucleo/api` y un guardián la rellena a mano con tres fotos. Eso deja que los
// tests de píxel pinten cualquiera de los seis estados de cualquier pantalla sin red,
// sin sesión y sin servidor gráfico, que es exactamente lo que hace `pantallas_test.go`.
//
// La TOPBAR no está: existe solo en la web y en nativo la sustituye el cromo de la
// ventana. Es una de las dos exclusiones de paridad escritas en `CONVENTIONS.md` §13.6.
//
// # Lo que esta app aporta al catálogo
//
// La galería es la primera pantalla de la suite con IMÁGENES DE VERDAD, y ahí el
// catálogo compartido no llegaba: `fototeca.go` y `miniatura.go` son la pieza, con sus
// mediciones en el comentario de cada una.
package photos

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Traductor es el de la app: el catálogo común más el de Photos, en ese orden.
func Traductor(l i18n.Locale) (*i18n.Translator, error) {
	return i18n.New(l, i18n.Common(), catalogos.Photos())
}

// Estado son los seis en los que puede estar una pantalla. El cero es el bueno, que es
// el que más se pinta.
type Estado uint8

// Los seis.
const (
	// Exito: hay datos y se enseñan.
	Exito Estado = iota
	// Cargando: se han pedido y no han llegado.
	Cargando
	// Vacia: han llegado y no hay ninguno. NO es un fallo, y por eso tiene su propio
	// texto en vez del de error.
	Vacia
	// Error: el servicio ha contestado que no.
	Error
	// SinConexion: no se ha podido ni preguntar.
	SinConexion
	// SinPermiso: la sesión no alcanza a estos datos (403).
	SinPermiso
	// SinSesion: nadie ha entrado. La web manda a Sytue ID sin preguntar; una app de
	// escritorio no abre el navegador al arrancar sin que nadie lo pida, así que
	// ofrece el botón (el mismo «Iniciar sesión» del menú de cuenta).
	SinSesion
)

// Vista es el contexto común de todas las pantallas: con qué se escribe, con qué se
// pintan las fotos y cuánto mide la ventana.
type Vista struct {
	T *i18n.Translator
	// Teca es la caché de MINIATURAS. Puede ser nil en una pantalla sin fotos.
	Teca *Fototeca
	// TecaGrande es la de la variante «grande», que solo usa el visor. Son dos y no
	// una porque son dos costes: una foto de 2048 px ocupa dieciséis veces más que
	// una de 512, y mezclarlas en el mismo tope echaría la galería entera al abrir
	// tres fotos. nil: el visor cae en Teca.
	TecaGrande *Fototeca
	// Ventana es el ancho de la VENTANA, que es lo que miden los cortes `sm:`/`xl:`
	// de la hoja — no el de la caja. Es la trampa que pinta siete teselas donde la
	// web pinta seis.
	Ventana float32
	// Escala es el tamaño de las fotos elegido en «Vista» ([ComoSeVe.Escala]); 0 es 1.
	Escala   float32
	Variante tema.Variante
	// Estado es en cuál de los seis está la pantalla.
	Estado Estado
	// Detalle es el texto del error, cuando lo hay y el servicio lo da.
	Detalle string
	// AlEntrar es el botón del estado SinSesion.
	AlEntrar func()
	// AlReintentar vuelve a pedir lo que no llegó: el botón de Error y SinConexion.
	// Sin él (una pantalla que no sabe recargarse) no se ofrece el botón.
	AlReintentar func()
	// Desplaza es el desplazamiento de la página: las flechas lo mueven para que se vea
	// la tesela enfocada (el `scrollIntoView` de la web). nil, no se mueve nada.
	Desplaza *container.Scroll
	// AlCabecera recibe la cabecera de la vista, para dejarla quieta encima del
	// desplazamiento. nil, la página la lleva dentro.
	AlCabecera func(*ui.CabeceraApp)
	// SinServidor es la edición local (Sytue Office): no hay servicio que comparta, así
	// que la nav no ofrece «Compartido conmigo» y un álbum no ofrece enlace público. Las
	// repetidas las calcula el repositorio local (por la huella del original). Falso,
	// como siempre.
	SinServidor bool
	// Textos son textos que sustituyen, en esta edición, a los del catálogo: la clave del
	// catálogo y el texto ya traducido, con sus `{variables}` (sin plurales). Sytue Office
	// los usa para no decir «Sytue Drive» donde no lo hay. nil: los del catálogo, como
	// siempre.
	Textos map[string]string
}

// Traduce es el `t()` de la web.
func (v Vista) Traduce(clave string, vars ...i18n.Vars) string {
	if propio, ok := v.Textos[clave]; ok {
		if len(vars) > 0 {
			for k, valor := range vars[0] {
				propio = strings.ReplaceAll(propio, "{"+k+"}", fmt.Sprint(valor))
			}
		}
		return propio
	}
	if len(vars) > 0 {
		return v.T.T(clave, vars[0])
	}
	return v.T.T(clave, nil)
}

// Las medidas de la caja de contenido (`PAGINA` en Marco.tsx): `w-full px-4 pt-3 pb-6`, sin
// tope de ancho. Son filas de fotos: en una pantalla grande caben más, y un tope solo
// dejaba dos bandas vacías a los lados.
const (
	MargenPagina       = 4 * 0.25 * tema.Rem // px-4
	MargenGaleriaMovil = 2 * 0.25 * tema.Rem // max-sm:px-2, solo en la galería
	MargenPaginaArriba = 3 * 0.25 * tema.Rem // pt-3
	MargenPaginaAbajo  = 6 * 0.25 * tema.Rem // pb-6
	SeparacionBloque   = 4 * 0.25 * tema.Rem // mb-4
	SeparacionSeccion  = 6 * 0.25 * tema.Rem // mb-6
	SeparacionMes      = 8 * 0.25 * tema.Rem // mb-8
	// AnchoMaximoPublica es el `max-w-7xl` de la página de un enlace.
	AnchoMaximoPublica = 80 * tema.Rem
)

// margenDePagina es el de los lados a esa anchura de VENTANA: en el teléfono, la galería
// gana 8 por lado para las fotos.
func margenDePagina(ventana float32, galeria bool) float32 {
	if galeria && ventana > 0 && ventana < ui.CorteSM {
		return MargenGaleriaMovil
	}
	return MargenPagina
}

// CajaGaleria es la caja de contenido de la galería a esa anchura de ventana: dónde
// empieza dentro de la hoja —lo que deja el carril— y cuánto mide.
func CajaGaleria(ventana float32) (x, ancho float32) { return cajaEnHoja(ventana, true) }

// CajaPagina es la de las demás páginas.
func CajaPagina(ventana float32) (x, ancho float32) { return cajaEnHoja(ventana, false) }

func cajaEnHoja(ventana float32, galeria bool) (x, ancho float32) {
	margen := margenDePagina(ventana, galeria)
	return margen, max(ui.AnchoHoja(ventana, ui.AnchoMenu(false), 0)-2*margen, 0)
}

// CajaPublica es la de `/p/{token}`: `mx-auto w-full max-w-7xl px-4 py-6`, sin carril.
func CajaPublica(ventana float32) (x, ancho float32) {
	util := min(ventana, AnchoMaximoPublica)
	return (ventana-util)/2 + MargenPagina, max(util-2*MargenPagina, 0)
}

// ---- Los seis estados ----

// EstadoVacio es el `EmptyState` de la web con la ilustración `emptyPhotos` a su
// `size = 160` por defecto.
func EstadoVacio(v Vista, titulo, descripcion string, accion fyne.CanvasObject) *ui.Vacio {
	e := ui.NuevoVacio(v.Traduce(titulo), v.Traduce(descripcion))
	e.Ilustracion = iconos.Pintar(iconos.VacioFotos, v.Variante).A(AnchoIlustracion).Objeto()
	e.Accion = accion
	return e
}

// AnchoIlustracion es el `size = 160` por defecto de Illustration.tsx: px literales,
// el rem no lo toca.
const AnchoIlustracion = 160

// CuerpoDeEstado es lo que se pinta en cada uno de los cinco estados que NO son éxito.
// Devuelve nil en éxito, que es la señal de «pinta tus datos».
//
// Los textos salen del catálogo COMÚN, que ya tiene los cinco: `ui.loading`,
// `error.connection`, `offline.status`/`offline.description` y
// `forbidden.title`/`forbidden.description`. No se inventa ninguna clave.
func CuerpoDeEstado(v Vista, vacio *ui.Vacio) fyne.CanvasObject {
	switch v.Estado {
	case Exito:
		return nil
	case Cargando:
		// Una rueda de 18 px, a la izquierda y en el color del texto, con `ui.loading`
		// como nombre accesible. Las pantallas con datos que tienen forma conocida pasan
		// por CuerpoConEsqueleto y enseñan su esqueleto en vez de esto.
		r := ui.NuevaRueda(ui.LadoRueda, "text", v.Variante)
		r.Rotulo = v.Traduce("ui.loading")
		return container.New(fijo{ancho: ui.LadoRueda, alto: ui.LadoRueda}, r)
	case Vacia:
		return vacio
	case Error:
		// El `FalloDeCarga` de la web: el estado vacío con el icono de peligro y la
		// salida. Era un párrafo rojo suelto, sin nada que hacer más que salir.
		e := ui.NuevoVacio(textoODefecto(v.Detalle, v.Traduce("error.connection")), "")
		e.Glifo = iconos.Trazo(iconos.Peligro, LadoGlifoFallo, "text-subtle", v.Variante)
		e.Accion = botonReintentar(v)
		return e
	case SinConexion:
		e := EstadoVacio(v, "offline.status", "offline.description", botonReintentar(v))
		e.Glifo = iconos.Trazo(iconos.Nube, LadoGlifoFallo, "text-subtle", v.Variante)
		return e
	case SinPermiso:
		// Sin «Reintentar»: volver a pedir lo mismo da el mismo 403.
		e := EstadoVacio(v, "forbidden.title", "forbidden.description", nil)
		e.Glifo = iconos.Trazo(iconos.Candado, LadoGlifoFallo, "text-subtle", v.Variante)
		return e
	case SinSesion:
		entrar := ui.NuevoBoton(v.Traduce("account.signIn"), v.AlEntrar).Con(ui.Primario, ui.TallaSM)
		e := ui.NuevoVacio(v.Traduce("app.title"), "")
		e.Ilustracion = iconos.Pintar(iconos.VacioFotos, v.Variante).A(AnchoIlustracion).Objeto()
		e.Accion = entrar
		e.AccionSecundaria = ui.BotonSinCuenta(ui.TallaSM)
		return e
	}
	return nil
}

// LadoGlifoFallo es el `<Icon size={28}>` del `FalloDeCarga` de la web.
const LadoGlifoFallo = 28

// botonReintentar es «Reintentar», o nada si la pantalla no sabe recargarse: un
// botón que no hace nada es peor que no tenerlo.
func botonReintentar(v Vista) fyne.CanvasObject {
	if v.AlReintentar == nil {
		return nil
	}
	return ui.NuevoBoton(v.Traduce("action.retry"), v.AlReintentar).Con(ui.Secundario, ui.TallaSM)
}

func textoODefecto(s, porDefecto string) string {
	if s != "" {
		return s
	}
	return porDefecto
}

// Parrafo es un `<p>` de una línea con su token de color: el patrón que la web repite
// en las diez páginas para el error, el aviso y los recuentos. En la variante de la
// vista: con `tema.Claro` fijo, el error salía en oscuro con el rojo del claro (#a3342a
// sobre #0d171c, 2,4:1) en vez de #f08f84.
func Parrafo(texto string, e tema.Escalon, p ui.Peso, token string, v tema.Variante) *canvas.Text {
	return ui.Texto(texto, e, p, tema.Color(token, v))
}

// ParrafoEn es Parrafo con la variante de tema explícita.
func ParrafoEn(texto string, e tema.Escalon, p ui.Peso, token string, v tema.Variante) *canvas.Text {
	return ui.Texto(texto, e, p, tema.Color(token, v))
}

// ColocarParrafo pone un párrafo en (x, y) y devuelve el alto que ha ocupado, que es lo
// que necesita quien apila bloques uno debajo de otro.
func ColocarParrafo(t *canvas.Text, e tema.Escalon, x, y float32) float32 {
	ui.ColocarTexto(t, e, x, y)
	return e.Linea
}

// Recuento formatea «N fotos» y parecidos con el plural del idioma, que es lo que hace
// `t('gallery.photoCount', { count })`.
func Recuento(v Vista, clave string, n int) string {
	return v.T.T(clave, i18n.Vars{"count": n})
}

// fmtLados es el «1920 × 1080» de la ficha del visor.
func fmtLados(w, h int) string { return fmt.Sprintf("%d × %d", w, h) }
