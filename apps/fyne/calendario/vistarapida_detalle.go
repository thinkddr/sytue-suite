// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Dos líneas del detalle de la vista rápida que no dicen nada sin su glifo: si el evento
// se repite y de qué calendario es (`repeticionDe` y `conGlifo` de EventPopover.tsx).

// repeticionDe es `repeticionDe` de EventPopover: una regla de las que crea el formulario
// se llama como su opción («Semanalmente», «Cada día laborable…»); cualquier otra —cada
// dos semanas, el segundo lunes de cada mes— es «Se repite con una pauta
// personalizada», porque decir «Semanalmente» de algo que va cada dos semanas sería
// mentir. "": no se repite.
func (p *Pantalla) repeticionDe(o Ocurrencia) string {
	if strings.TrimSpace(o.Event.RRule) == "" {
		return ""
	}
	r, ok := LeerRRule(o.Event.RRule)
	switch {
	case !ok || r.Intervalo > 1:
		return p.t("popover.repeatsCustom", nil)
	case r.EsLaborable():
		return p.t("event.repeatWeekdays", nil)
	}
	clave := map[string]string{
		"DAILY":   "event.repeatDaily",
		"WEEKLY":  "event.repeatWeekly",
		"MONTHLY": "event.repeatMonthly",
		"YEARLY":  "event.repeatYearly",
	}[r.Freq]
	return p.t(clave, nil)
}

// nombreCalendarioDe es el nombre del calendario del evento, el `calendario` que
// CalendarApp le pasa a la vista rápida. Con un solo calendario no se dice: sería decir
// siempre lo mismo.
func (p *Pantalla) nombreCalendarioDe(o Ocurrencia) string {
	if len(p.Calendarios)+len(p.Compartidos) < 2 {
		return ""
	}
	c, _ := p.calendarioDe(o.CalendarioID)
	return c.DisplayName
}

// lineaConGlifo es `conGlifo`: el glifo centrado en la COLUMNA DEL PUNTO —sus 10 de ancho
// más el `gap-2`— y el texto donde empiezan los demás del detalle. `colgado` es el panel,
// donde esa columna queda fuera, en la sangría del detalle (`-ml-[18px]`); sin él, la
// hoja, donde la columna es la del punto del «cuándo».
func lineaConGlifo(i iconos.Icono, lado float32, texto fyne.CanvasObject, colgado bool) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	glifo := iconos.Trazo(i, lado, "text-muted", v).Objeto()
	return container.New(&filaGlifo{Lado: lado, Colgado: colgado}, glifo, texto)
}

// filaGlifo coloca [glifo, texto] como `lineaConGlifo`.
type filaGlifo struct {
	Lado    float32
	Colgado bool
}

// columna es lo que el glifo y su hueco ocupan a la izquierda del texto.
func (f *filaGlifo) columna() float32 { return ladoPuntoRapida + espacio2 }

func (f *filaGlifo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[1].MinSize()
	if !f.Colgado {
		m.Width += f.columna()
	}
	return fyne.NewSize(m.Width, max(m.Height, f.Lado))
}

func (f *filaGlifo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	x := float32(0)
	if !f.Colgado {
		x = f.columna()
	}
	objs[0].Resize(fyne.NewSize(f.Lado, f.Lado))
	objs[0].Move(fyne.NewPos(x-f.columna()+(ladoPuntoRapida-f.Lado)/2, (t.Height-f.Lado)/2))
	objs[1].Move(fyne.NewPos(x, 0))
	objs[1].Resize(fyne.NewSize(max(t.Width-x, 0), t.Height))
}

// textoDetalles es `textoDetalles` de EventPopover: el evento en texto plano, para
// pegarlo en un correo o en un chat. Título, cuándo, repetición, lugar y videollamada,
// uno por línea, y la descripción tras una línea en blanco; lo que el evento no tiene no
// deja línea vacía.
func (p *Pantalla) textoDetalles(o Ocurrencia) string {
	var cabeza []string
	for _, s := range []string{
		resumenDe(o, p.t("event.untitled", nil)),
		p.cuandoDe(o),
		p.repeticionDe(o),
		strings.TrimSpace(o.Event.Location),
		strings.TrimSpace(o.Event.ConferenceURL),
	} {
		if s != "" {
			cabeza = append(cabeza, s)
		}
	}
	texto := strings.Join(cabeza, "\n")
	if d := strings.TrimSpace(o.Event.Description); d != "" {
		texto += "\n\n" + d
	}
	return texto
}

// copiarDetalles es «Copiar detalles»: el texto al portapapeles y el aviso. La vista
// rápida sigue abierta: copiar no acaba con lo que se estaba mirando.
func (a *App) copiarDetalles(o Ocurrencia) {
	fyne.CurrentApp().Clipboard().SetContent(a.P.textoDetalles(o))
	a.avisar(ui.AvisoExito, "popover.detailsCopied")
}
