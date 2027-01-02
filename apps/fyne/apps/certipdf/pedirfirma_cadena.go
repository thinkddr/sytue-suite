// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
A QUIÉN SE PIDE FIRMA, y hasta cuándo: varias personas firman EN ORDEN —la lista es el
orden, y cada una recibe el PDF cuando la anterior lo ha firmado—, con caducidad y
recordatorios, que valen igual para una sola (`PedirFirma.tsx`).
*/

// plazoDeFirma es una opción de los selectores: sus días (0, nunca) y su rótulo.
type plazoDeFirma struct {
	dias  int
	clave string
}

var (
	caducidades = []plazoDeFirma{
		{0, "pdf.dialog.pedirFirma.expiry.never"},
		{7, "pdf.dialog.pedirFirma.expiry.d7"},
		{14, "pdf.dialog.pedirFirma.expiry.d14"},
		{30, "pdf.dialog.pedirFirma.expiry.d30"},
	}
	recordatorios = []plazoDeFirma{
		{0, "pdf.dialog.pedirFirma.remind.never"},
		{1, "pdf.dialog.pedirFirma.remind.d1"},
		{3, "pdf.dialog.pedirFirma.remind.d3"},
		{7, "pdf.dialog.pedirFirma.remind.d7"},
	}
)

// nuevoFirmante es un campo más. Cambiar a quién se pide retira la pregunta de fuera, que
// era por otra persona.
func (d *dialogoPedirFirma) nuevoFirmante() *ui.Entrada {
	e := ui.NuevaEntrada("")
	e.AlCambiar(func(string) {
		if d.fuera != "" {
			d.fuera, d.confirmar = "", ""
			d.a.rehacer()
		}
	})
	return e
}

// quienes son los campos con algo escrito, en su orden.
func (d *dialogoPedirFirma) quienes() (out []string) {
	for _, e := range d.firmantes {
		if s := strings.TrimSpace(e.Texto()); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (d *dialogoPedirFirma) ponerFirmantes(es []*ui.Entrada) {
	d.firmantes, d.fuera, d.confirmar = es, "", ""
	d.a.rehacer()
}

// mover lleva al firmante `i` un puesto hacia `paso` (-1 antes, 1 después).
func (d *dialogoPedirFirma) mover(i, paso int) {
	j := i + paso
	if j < 0 || j >= len(d.firmantes) {
		return
	}
	d.firmantes[i], d.firmantes[j] = d.firmantes[j], d.firmantes[i]
	d.ponerFirmantes(d.firmantes)
}

func (d *dialogoPedirFirma) quitar(i int) {
	d.ponerFirmantes(append(d.firmantes[:i:i], d.firmantes[i+1:]...))
}

// quienFirma es el campo de quien firma; con más de uno, una lista numerada que se ordena y
// de la que se quita.
func (d *dialogoPedirFirma) quienFirma(ancho float32) fyne.CanvasObject {
	a, enCadena := d.a, len(d.firmantes) > 1
	filas := make([]fyne.CanvasObject, 0, len(d.firmantes)+1)
	ayuda := ""
	if enCadena {
		ayuda = a.t("pdf.dialog.pedirFirma.orderHelp")
	}
	for i, e := range d.firmantes {
		if !enCadena {
			e.Ancho, e.Rotulo = ancho, a.t("pdf.dialog.pedirFirma.email")
			filas = append(filas, e)
			break
		}
		n := i18n.Vars{"n": i + 1}
		boton := func(ic iconos.Icono, clave string, inerte bool, al func()) *ui.BotonIcono {
			b := ui.NuevoBotonIcono(ic, a.p.tv(clave, n), al)
			b.Lado, b.TamIcono, b.Inerte = ui.LadoIconoSM, 14, inerte
			return b
		}
		quitar := boton(iconos.Cerrar, "pdf.dialog.pedirFirma.removeSigner", false, func() { d.quitar(i) })
		quitar.Trazo, quitar.TrazoEncima = "danger-text", "danger-text"
		botones := container.New(ui.Fila{},
			boton(iconos.ChevronArriba, "pdf.dialog.pedirFirma.moveUp", i == 0, func() { d.mover(i, -1) }),
			boton(iconos.ChevronAbajo, "pdf.dialog.pedirFirma.moveDown", i == len(d.firmantes)-1, func() { d.mover(i, 1) }),
			quitar)
		// `w-4 text-right`: el número, pegado a su campo.
		puesto := strconv.Itoa(i + 1)
		numero := container.New(ui.Margen{Izq: max(0, tema.Espacio(4)-ui.Medir(puesto, tema.TextoXS, ui.Normal).Width)},
			ui.NuevoRotulo(puesto, tema.TextoXS, ui.Normal, "text-muted"))
		hueco := tema.Espacio(1.5)
		e.Ancho = ancho - numero.MinSize().Width - botones.MinSize().Width - 2*hueco
		e.Rotulo = a.p.tv("pdf.dialog.pedirFirma.signer", n)
		filas = append(filas, container.New(filaCentrada{hueco: hueco}, numero, e, botones))
	}
	if len(d.firmantes) < api.PDFMaxFirmantes {
		otra := ui.NuevoBoton(a.t("pdf.dialog.pedirFirma.addSigner"), func() { d.ponerFirmantes(append(d.firmantes, d.nuevoFirmante())) }).
			Con(ui.Fantasma, ui.TallaXS).ConIcono(iconos.Mas, 14)
		filas = append(filas, container.New(alPrincipio{}, otra))
	}
	return ui.GrupoCampo(a.t("pdf.dialog.pedirFirma.email"), false, container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, filas...), ayuda, "")
}

// plazos son «Caduca» y «Recordatorios», lado a lado o, a lo estrecho, uno debajo de otro.
func (d *dialogoPedirFirma) plazos(ancho float32) fyne.CanvasObject {
	a, cada := d.a, (ancho-tema.Espacio(3))/2
	if a.estrecha() {
		cada = ancho
	}
	campo := func(clave string, opciones []plazoDeFirma, elegida *int) fyne.CanvasObject {
		rotulos := make([]string, len(opciones))
		for i, o := range opciones {
			rotulos[i] = a.t(o.clave)
		}
		sel := ui.NuevoSelector(rotulos, func(i int) { *elegida = i })
		sel.Elegida, sel.Rotulo, sel.Ancho = *elegida, a.t(clave), cada
		return container.New(anchoFijo{ancho: cada}, ui.GrupoCampo(a.t(clave), false, sel, "", ""))
	}
	caduca := campo("pdf.dialog.pedirFirma.expiryLabel", caducidades, &d.caduca)
	recordar := campo("pdf.dialog.pedirFirma.remindLabel", recordatorios, &d.recordar)
	if a.estrecha() {
		return container.New(ui.Columna{Hueco: tema.Espacio(3)}, caduca, recordar)
	}
	return container.New(ui.Fila{Hueco: tema.Espacio(3)}, caduca, recordar)
}

// grupo es lo que se pidió de una vez: una persona o una cadena, y hasta cuándo.
func (d *dialogoPedirFirma) grupo(xs []api.PDFPeticionFirma, ancho float32) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, 0, len(xs)+1)
	for _, x := range xs {
		filas = append(filas, d.fila(x, len(xs) > 1, ancho))
	}
	if c := xs[0].Caduca; c != nil {
		fecha := fechaCorta(c.Format(time.RFC3339), i18n.Locale(d.a.p.Idioma))
		filas = append(filas, ui.NuevoParrafo(d.a.p.tv("pdf.dialog.pedirFirma.expiresOn", i18n.Vars{"date": fecha}), tema.TextoXS,
			ui.Normal, "text-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(ancho))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)
}
