// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"errors"
	"image/color"
	"math"
	"net/http"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Ver después» y lo que pasa al acabar un vídeo de esa lista (Siguiente.tsx).

// sinAcceso dice si un vídeo ya no está o ya no se puede ver: se quita de las listas de
// este dispositivo sin dar un error. Cualquier otro fallo (sin red) no quita nada.
func sinAcceso(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && (e.Status == http.StatusNotFound || e.Status == http.StatusForbidden)
}

// alternarDespues pone o quita un vídeo de la lista y lo dice.
func (a *App) alternarDespues(x api.CastVideo) {
	antes := a.despues()
	cola := AlternarDespues(antes, x.ID)
	clave := "later.added"
	switch {
	case len(cola) < len(antes):
		clave = "later.removed"
	case len(cola) == len(antes):
		a.avisar(ui.AvisoAdvertencia, a.v.Traduce("later.full"))
		return
	}
	a.guardarEn(claveDespues, cola)
	a.decir(a.v.Traduce(clave))
	if a.ruta == RutaInicio {
		a.pedirMiosDeAqui()
	}
	a.pintar()
}

func (a *App) enDespues(id string) bool { return slices.Contains(a.despues(), id) }

// alAcabar quita de la lista el que acaba de verse y ofrece el siguiente.
func (a *App) alAcabar() {
	cola := a.despues()
	if len(cola) == 0 || a.cli == nil {
		return
	}
	resto, siguiente := TrasAcabar(cola, a.ver.id)
	a.guardarEn(claveDespues, resto)
	if siguiente == "" {
		return
	}
	gen := a.gen
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		var vid api.CastVideo
		var err error
		for siguiente != "" {
			if vid, err = a.cli.Video(c, siguiente); !sinAcceso(err) {
				break
			}
			resto, siguiente = TrasAcabar(resto, siguiente)
		}
		a.hilo(gen, func() {
			a.guardarEn(claveDespues, resto)
			if siguiente != "" && err == nil && vid.Status == api.CastStatusReady {
				a.contarSiguiente(vid)
			}
		})
	})
}

// contarSiguiente enseña «A continuación» sobre el cuadro con la cuenta atrás. Nada
// empieza solo sin que se haya visto venir y se pueda cancelar.
func (a *App) contarSiguiente(vid api.CastVideo) {
	if a.visor == nil {
		return
	}
	a.cancelarSiguiente()
	hasta, gen := time.Now().Add(CuentaAtras), a.gen
	seguir := func() {
		a.cancelarSiguiente()
		a.seguido = vid.ID
		a.AbrirVideo(vid.ID)
	}
	capa := nuevaCuenta(a.v, vid.Title, seguir, func() {
		a.cancelarSiguiente()
		a.pintar()
	})
	a.visor.Encima(capa.raiz)
	a.enfocar(capa.boton)
	parar := make(chan struct{})
	a.ver.cuenta = parar
	go func() {
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-parar:
				return
			case <-t.C:
			}
			a.hilo(gen, func() {
				select {
				case <-parar:
					return
				default:
				}
				if quedan := time.Until(hasta); quedan <= 0 {
					seguir()
				} else {
					capa.quedan(quedan)
				}
			})
		}
	}()
}

// cancelarSiguiente para la cuenta y descubre el cuadro.
func (a *App) cancelarSiguiente() {
	if a.ver.cuenta == nil {
		return
	}
	close(a.ver.cuenta)
	a.ver.cuenta = nil
	if a.visor != nil {
		a.visor.Encima(nil)
	}
}

// cuentaAtras es lo que tapa el cuadro: negro, con el título del que viene y dos botones.
type cuentaAtras struct {
	raiz  *fyne.Container
	boton *ui.Boton
	texto *canvas.Text
	v     Vista
}

func nuevaCuenta(v Vista, titulo string, seguir, cancelar func()) *cuentaAtras {
	blanco := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	c := &cuentaAtras{v: v}
	fondo := canvas.NewRectangle(color.NRGBA{A: 217}) // bg-black/85
	fondo.CornerRadius = tema.Forma("radius-card")
	t := ui.NuevoParrafoConTinta(v.Traduce("later.next", i18n.Vars{"title": titulo}), tema.TextoBase, ui.SemiNegrita, blanco).Recortado(2)
	c.texto = ui.Texto("", tema.TextoSM, ui.Normal, color.NRGBA{R: 255, G: 255, B: 255, A: 204})
	c.quedan(CuentaAtras)
	c.boton = ui.NuevoBoton(v.Traduce("later.playNow"), seguir).Con(ui.Primario, ui.TallaSM)
	no := ui.NuevoBoton(v.Traduce("ui.cancel"), cancelar).Con(ui.Secundario, ui.TallaSM)
	// Se queda los toques: el cuadro de debajo reanudaría el vídeo ya acabado.
	tapa := &toque{}
	tapa.ExtendBaseWidget(tapa)
	c.raiz = container.New(cuentaLayout{}, fondo, tapa, t, c.texto, c.boton, no)
	return c
}

func (c *cuentaAtras) quedan(d time.Duration) {
	c.texto.Text = c.v.Traduce("later.countdown", i18n.Vars{"count": int(math.Ceil(d.Seconds()))})
	c.texto.Refresh()
}

// cuentaLayout centra en columna el título, la cuenta y la fila de botones.
type cuentaLayout struct{}

func (cuentaLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (cuentaLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs[:2] {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
	titulo, _ := objs[2].(*ui.Parrafo)
	cuenta, _ := objs[3].(*canvas.Text)
	if titulo == nil || cuenta == nil {
		return
	}
	cabe := max(t.Width-2*tema.Espacio(6), 0)
	ancho := float32(0)
	for _, l := range ui.LineasDe(titulo, cabe) {
		ancho = max(ancho, ui.Medir(l, titulo.Escalon, titulo.Peso).Width)
	}
	ancho = min(ancho+1, cabe)
	alto := ui.AltoParrafo(titulo, ancho)
	si, no := objs[4].MinSize(), objs[5].MinSize()
	hueco := tema.Espacio(3)
	y := (t.Height - alto - tema.TextoSM.Linea - si.Height - 2*hueco) / 2
	titulo.Move(fyne.NewPos((t.Width-ancho)/2, y))
	titulo.Resize(fyne.NewSize(ancho, alto))
	y += alto + hueco
	ui.ColocarTexto(cuenta, tema.TextoSM, (t.Width-ui.Medir(cuenta.Text, tema.TextoSM, ui.Normal).Width)/2, y)
	y += tema.TextoSM.Linea + hueco
	x := (t.Width - si.Width - no.Width - tema.Espacio(2)) / 2
	objs[4].Move(fyne.NewPos(x, y))
	objs[4].Resize(si)
	objs[5].Move(fyne.NewPos(x+si.Width+tema.Espacio(2), y))
	objs[5].Resize(no)
}
