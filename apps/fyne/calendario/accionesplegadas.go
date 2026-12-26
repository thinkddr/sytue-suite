// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// «Duplicar en otro día» y «Cambiar el color», plegadas en la vista rápida
// (`AccionesPlegadas.tsx`): se abre una cada vez, y la vista crece debajo.

// accionesPlegadas arma el bloque; nil si no se puede ninguna de las dos. `crecer` avisa de
// que ha cambiado de alto.
func (p *Pantalla) accionesPlegadas(o Ocurrencia, util float32, talla ui.Talla, duplicarEn func(time.Time), ponerColor func(string), crecer func()) fyne.CanvasObject {
	if duplicarEn == nil && ponerColor == nil {
		return nil
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	caja := container.New(ui.Columna{Hueco: espacio2})
	abierta := ""
	// El color se elige y luego se guarda: con las flechas se pasa por todos, y guardar en
	// cada paso serían ocho escrituras del mismo evento.
	color := o.Event.Color
	fecha := ui.ConCalendario(ui.CampoFecha(ui.CampoMD), p.locale(), p.zona())
	fecha.Rotulo = p.t("shortcuts.goToDateField", nil)
	var armar func()
	boton := func(cual string, icono iconos.Icono, clave string) fyne.CanvasObject {
		b := ui.NuevoBoton(p.t(clave, nil), func() {
			if abierta == cual {
				abierta = ""
			} else {
				abierta = cual
			}
			armar()
			if crecer != nil {
				crecer()
			}
		}).Con(ui.Fantasma, talla).ConIcono(icono, 16)
		if abierta == cual {
			b.Variante = ui.Secundario
		}
		return b
	}
	armar = func() {
		var botones []fyne.CanvasObject
		if duplicarEn != nil {
			botones = append(botones, boton("copia", iconos.Copias, "popover.duplicateTo"))
		}
		if ponerColor != nil {
			botones = append(botones, boton("color", iconos.Rotulador, "popover.colour"))
		}
		hijos := []fyne.CanvasObject{container.New(ui.Flujo{Hueco: espacio1, Ancho: util}, botones...)}
		switch abierta {
		case "copia":
			hijos = append(hijos, p.bloqueCopia(o, util, talla, fecha, duplicarEn)...)
		case "color":
			var guardar *ui.Boton
			muestras := nuevasMuestras(p, color, true, func(hex string) {
				color = hex
				guardar.Inerte = color == o.Event.Color
				guardar.Refresh()
			})
			guardar = ui.NuevoBoton(p.t("common.save", nil), func() { ponerColor(color) }).Con(ui.Secundario, talla)
			guardar.Inerte = color == o.Event.Color
			hijos = append(hijos, container.New(&anchoDado{util}, muestras), encajar(guardar))
		}
		caja.Objects = hijos
		caja.Refresh()
	}
	armar()
	filete := canvas.NewRectangle(tema.Color("border-subtle", v))
	return container.New(&conFileteArriba{Arr: espacio3, Pad: tema.Espacio(2.5)}, filete, caja)
}

// bloqueCopia es mañana, dentro de una semana u otra fecha.
func (p *Pantalla) bloqueCopia(o Ocurrencia, util float32, talla ui.Talla, fecha *ui.Entrada, duplicarEn func(time.Time)) []fyne.CanvasObject {
	zona := p.zona()
	inicio, _ := ocurrenciaInstantes(o, zona)
	rapidos := make([]fyne.CanvasObject, 0, 2)
	for _, x := range []struct {
		clave string
		n     int
	}{{"popover.duplicateNextDay", 1}, {"popover.duplicateNextWeek", 7}} {
		// La fecha a la vista: «una semana después» de qué día no se adivina.
		dia := inicio.AddDate(0, 0, x.n)
		rapidos = append(rapidos, ui.NuevoBoton(p.t(x.clave, i18n.Vars{"date": i18n.FormatDayMonthLong(p.locale(), dia)}),
			func() { duplicarEn(dia) }).Con(ui.Secundario, talla))
	}
	leer := func() (time.Time, bool) {
		dia, vacia, ok := ui.LeerFecha(fecha.Texto(), zona)
		return dia, ok && !vacia
	}
	ir := func() {
		if dia, ok := leer(); ok {
			duplicarEn(dia)
		}
	}
	duplicar := ui.NuevoBoton(p.t("popover.duplicate", nil), ir).Con(ui.Secundario, talla)
	_, vale := leer()
	duplicar.Inerte = !vale
	fecha.AlCambiar(func(string) {
		_, ok := leer()
		duplicar.Inerte = !ok
		duplicar.Refresh()
	})
	fecha.AlTeclear = intro(ir)
	out := []fyne.CanvasObject{
		container.New(ui.Flujo{Hueco: espacio2, Ancho: util}, rapidos...),
		container.New(&anchoDado{util}, ui.GrupoCampo(p.t("shortcuts.goToDateField", nil), false,
			container.New(filaElastica{Hueco: espacio2}, fecha, duplicar), "", "")),
	}
	if len(o.Event.Attendees) > 0 {
		out = append(out, textoXS(p.t("popover.duplicateNoGuests", nil), "text-subtle", util, 0))
	}
	return out
}

// anchoDado mide a su hijo con un ancho dado: el alto de las muestras y del párrafo depende
// de él.
type anchoDado struct{ ancho float32 }

func (a *anchoDado) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(a.ancho, ui.AltoA(objs[0], a.ancho))
}

func (a *anchoDado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}

// cambiarColor guarda el evento donde está, con otro color («»: el del calendario). De una
// serie, ¿esta, las siguientes o todas? El mismo diálogo que al arrastrarla.
func (a *App) cambiarColor(o Ocurrencia, color string) {
	if a.P.SinConexion || o.SoloLectura {
		return
	}
	in := o.Event.Input()
	// La ocurrencia donde está: de una serie, el evento dice el inicio de la primera.
	in.Start, in.End, in.Color = o.Start, o.End, color
	// Un color no es un cambio del que avisar a los invitados.
	in.Send = false
	a.guardarCambio(o, in, func(err error) {
		if err != nil {
			a.avisar(ui.AvisoPeligro, "cal.error.updateEvent")
		}
		a.Recargar()
	})
}
