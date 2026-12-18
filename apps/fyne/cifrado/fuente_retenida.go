// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// LA FUENTE RETENIDA (decisión del dueño, 2026-12-06). Las apps ya no usan Matrix, salvo
// Rooms y, hasta que el correo pase su prueba en producción, Mail. Una cuenta cuya fuente
// de un producto ya no está en `legacy` la copió (o la está copiando) a Matrix un
// dispositivo nativo, y el servidor no admite escrituras en ella mientras siga así. Antes
// la app seguía por Matrix, donde estaban sus datos; ahora enseña esto: qué pasó, qué se
// pierde y la salida, que es soltar la fuente (ADR 0086): el servidor vuelve a la copia de
// antes de congelar y lo escrito en Matrix se pierde. No se migra nada desde Matrix: así lo
// decidió el dueño.
//
// La vista es una para todos los que la necesitan, para que digan lo mismo y pidan la
// misma confirmación: lo destructivo nunca va a un solo clic.

import (
	"context"
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// FuenteConstruyendose es el modo de una fuente cuya copia a Matrix empezó en un
// dispositivo y no ha terminado. El servidor no la deja soltar: desde ahí solo pasa a
// `frozen`, así que la vista no ofrece soltar sino volver a mirar más tarde.
const FuenteConstruyendose = "building"

// FuenteRetenidaConfig es lo que necesita la vista.
type FuenteRetenidaConfig struct {
	Translate func(string) string
	// Modo es el de la fuente en el servidor: `building`, `frozen` o `private`.
	Modo string
	// Soltar devuelve la fuente a `legacy`, reidentificando si el servicio lo pide. Nil:
	// esta vista no la suelta (la agenda y la actividad de One, la libreta de Mail) y
	// dice que se hace desde la app del producto, que es la que decide perder lo suyo.
	Soltar func(context.Context) error
	// Reintentar vuelve a leer el modo: la salida de una fuente que se está construyendo
	// y de la que se suelta en otra app (sin Soltar).
	Reintentar func()
	// Contexto es la vida de la cuenta: Soltar corre con él y muere con él.
	Contexto context.Context
	// Atajos son lo que la persona puede hacer sin los datos de esta app (en el Hub,
	// «Mi cuenta» y «Tus datos», que se abren en la web). Van debajo de la salida y
	// responden siempre, también con «Soltar» en marcha: no sueltan nada.
	Atajos []AtajoRetenida
}

// AtajoRetenida es un botón de la fuente retenida (y del fallo de leer su modo) que no
// depende de los datos retenidos: abre otra cosa y no toca la fuente. Lo añadió la
// decisión del dueño del 2026-12-07 para que la vista del Hub, que la tapa entera, no
// deje a mano solo «Soltar»: revocar un aparato perdido o bajarse la copia de todo no
// esperan a que se suelte la fuente.
type AtajoRetenida struct {
	Etiqueta string
	Abrir    func()
}

// NuevaFuenteRetenida monta la vista. Soltar con éxito no la cambia: quien la monta
// vuelve a decidir, ahora con la fuente en `legacy`, y la sustituye.
func NuevaFuenteRetenida(cfg FuenteRetenidaConfig) fyne.CanvasObject {
	f := &fuenteRetenida{cfg: cfg, raiz: container.NewStack(), dispatch: fyne.Do}
	f.pintar()
	return f.raiz
}

type fuenteRetenida struct {
	cfg      FuenteRetenidaConfig
	raiz     *fyne.Container
	dispatch func(func())
	// marcada es la casilla de «Entiendo…»; ocupada, que la petición está en marcha;
	// fallo, que la última no salió; y fusion, que no salió porque una fusión tiene
	// cerrada la organización (api.ErrFusionEnCurso). Viven aquí porque cada cambio
	// vuelve a pintar.
	marcada, ocupada, fallo, fusion bool
}

func (f *fuenteRetenida) pintar() {
	t := f.cfg.Translate
	titulo := t("vault.releaseTitle")
	var v *ui.Vacio
	switch {
	case f.cfg.Modo == FuenteConstruyendose:
		v = ui.NuevoVacio(titulo, t("vault.releaseBuilding"))
		if f.cfg.Reintentar != nil {
			v.Accion = ui.NuevoBoton(t("action.retry"), f.cfg.Reintentar)
		}
	case f.cfg.Soltar == nil:
		v = ui.NuevoVacio(titulo, t("vault.releaseElsewhere"))
		// La salida está en otra app: quien vuelve de soltar allí tiene que poder
		// mirar otra vez sin cerrar esta del todo (One se queda semanas en la bandeja).
		if f.cfg.Reintentar != nil {
			v.Accion = ui.NuevoBoton(t("action.retry"), f.cfg.Reintentar)
		}
	default:
		// Un solo párrafo: el reparto del estado vacío junta las palabras y no guarda
		// los saltos de línea.
		v = ui.NuevoVacio(titulo, t("vault.retiredBody")+" "+t("vault.releaseSignIn"))
		var soltar *ui.Boton
		entiendo := ui.NuevaCasilla(t("vault.releaseUnderstood"), func(marcada bool) {
			f.marcada = marcada
			soltar.Inerte = f.ocupada || !marcada
			soltar.Refresh()
		})
		entiendo.Marcada = f.marcada
		entiendo.Escalon = tema.TextoSM
		entiendo.AnchoEtiqueta = ui.AnchoDescripcion
		soltar = ui.NuevoBoton(t("vault.release"), f.soltar)
		soltar.Variante = ui.Peligro
		soltar.Inerte = f.ocupada || !f.marcada
		accion := container.NewVBox(entiendo, container.NewCenter(soltar))
		switch {
		case f.fusion:
			// No es un fallo de nadie: basta con esperar a que acabe la fusión. Con el
			// tono de un aviso, como la web (SourceReleaseNotice, `merging`).
			variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			accion.Add(ui.NuevoParrafo(t("vault.releaseMerging"), tema.TextoSM, ui.Normal, "text-muted", variante).A(ui.AnchoDescripcion))
		case f.fallo:
			variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			accion.Add(ui.NuevoParrafo(t("vault.releaseFailed"), tema.TextoSM, ui.Normal, "danger-text", variante).A(ui.AnchoDescripcion))
		}
		v.Accion = accion
	}
	v.Accion = conAtajos(v.Accion, f.cfg.Atajos)
	f.raiz.Objects = []fyne.CanvasObject{v}
	f.raiz.Refresh()
	ui.RecolocarBarraSuite(f.raiz)
}

// conAtajos pone los atajos debajo de `accion`, cada uno en su botón secundario, uno
// encima de otro y centrados: en un teléfono no caben al lado. Siempre responden; ni
// «Soltar» en marcha los apaga. Sin atajos devuelve `accion` tal cual, y la vista no
// cambia de forma.
//
// Cada pieza va centrada SIN pasar del ancho de la columna (ui.Columna con Tope), que
// es el que le da el estado vacío: el de la pantalla menos su margen. Con
// container.NewCenter, que da siempre el mínimo, la acción de soltar —la casilla de
// «Entiendo…» con su rótulo a 384— se salía por los dos lados en un teléfono. El hueco
// entre piezas es el de las acciones del estado vacío cuando no caben en una fila.
func conAtajos(accion fyne.CanvasObject, atajos []AtajoRetenida) fyne.CanvasObject {
	if len(atajos) == 0 {
		return accion
	}
	columna := container.New(ui.Columna{Hueco: ui.HuecoAccionesVacio, Encaja: true, Tope: true})
	if accion != nil {
		columna.Add(accion)
	}
	for _, a := range atajos {
		columna.Add(ui.NuevoBoton(a.Etiqueta, a.Abrir).Con(ui.Secundario, ui.TallaMD))
	}
	return columna
}

// soltar pide al servidor volver a `legacy`. Corre fuera del hilo de la interfaz; un
// segundo clic mientras tanto no manda otra petición. Nunca repite sola: ni tras un
// fallo ni durante una fusión, que puede durar; otro intento es otro clic.
func (f *fuenteRetenida) soltar() {
	if f.ocupada || !f.marcada || f.cfg.Soltar == nil {
		return
	}
	f.ocupada, f.fallo, f.fusion = true, false, false
	f.pintar()
	ctx := f.cfg.Contexto
	if ctx == nil {
		ctx = context.Background()
	}
	soltar := f.cfg.Soltar
	go func() {
		err := soltar(ctx)
		f.dispatch(func() {
			f.ocupada = false
			if err != nil {
				f.fusion = errors.Is(err, api.ErrFusionEnCurso)
				f.fallo = !f.fusion
				f.pintar()
			}
		})
	}()
}
