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
	// Producto es la clave del producto, para nombrarlo encima del título. Vacío: no.
	Producto string
	// Franja la pinta encima de lo que sigue a la vista (ui.Desbloqueo.Franja).
	Franja bool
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
	boton := func(texto string, variante ui.Variante, hacer func()) *ui.Boton {
		return botonDesbloqueo(texto, variante, f.cfg.Franja, hacer)
	}
	d := ui.NuevoDesbloqueo(ui.DesbloqueoEspera, t("vault.releaseTitle"), "")
	d.Marca, d.Franja = marcaDe(f.cfg.Producto), f.cfg.Franja
	switch {
	case f.cfg.Modo == FuenteConstruyendose, f.cfg.Soltar == nil:
		d.Descripcion = t("vault.releaseBuilding")
		if f.cfg.Modo != FuenteConstruyendose {
			d.Descripcion = t("vault.releaseElsewhere")
		}
		// La salida está en otra app, o en esperar: quien vuelve de soltar allí tiene que
		// poder mirar otra vez sin cerrar esta del todo (One se queda semanas en la bandeja).
		if f.cfg.Reintentar != nil {
			d.Con(boton(t("action.retry"), ui.Primario, f.cfg.Reintentar))
		}
	default:
		d.Descripcion = t("vault.retiredBody") + " " + t("vault.releaseSignIn")
		var soltar *ui.Boton
		entiendo := casillaDesbloqueo(t("vault.releaseUnderstood"), func(marcada bool) {
			f.marcada = marcada
			soltar.Inerte = !marcada
			soltar.Refresh()
		})
		entiendo.Marcada = f.marcada
		soltar = boton(t("vault.release"), ui.Peligro, f.soltar)
		soltar.Inerte, soltar.Cargando = !f.marcada, f.ocupada
		d.Con(soltar)
		d.Cuerpo = objetosDe(entiendo)
		variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		switch {
		case f.fusion:
			// No es un fallo de nadie: basta con esperar a que acabe la fusión. Con el
			// tono de un aviso, como la web (SourceReleaseNotice, `merging`).
			d.Cuerpo = append(d.Cuerpo, ui.NuevoParrafo(t("vault.releaseMerging"), tema.TextoSM, ui.Normal, "text-muted", variante))
		case f.fallo:
			d.Cuerpo = append(d.Cuerpo, ui.NuevoParrafo(t("vault.releaseFailed"), tema.TextoSM, ui.Normal, "danger-text", variante))
		}
	}
	d.Acciones = append(d.Acciones, botonesAtajo(f.cfg.Atajos, f.cfg.Franja)...)
	f.raiz.Objects = []fyne.CanvasObject{d}
	f.raiz.Refresh()
	ui.RecolocarBarraSuite(f.raiz)
}

// botonesAtajo son los atajos, cada uno en su botón secundario y debajo de la salida.
// Siempre responden: ni «Soltar» en marcha los apaga.
func botonesAtajo(atajos []AtajoRetenida, franja bool) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(atajos))
	for _, a := range atajos {
		out = append(out, botonDesbloqueo(a.Etiqueta, ui.Secundario, franja, a.Abrir))
	}
	return out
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
