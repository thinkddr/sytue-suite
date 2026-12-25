// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Ver todas las direcciones
//
// «Para» y «CC» van en una línea que se corta: en un mensaje a diez personas no había forma
// de saber quiénes eran las otras siete. La flecha del final de esa línea las enseña enteras,
// en un campo de solo lectura para poder copiarlas.

// direccionesALaVista es cuántas caben sin preguntarse si se lee la última.
const direccionesALaVista = 3

func (t *TarjetaMensaje) destinatarios() int {
	return len(t.Mensaje.Para) + len(t.Mensaje.CC) + len(t.Mensaje.CCO)
}

// anchoDeLinea es lo que tienen las líneas de la cabecera entre el avatar y el galón.
func (t *TarjetaMensaje) anchoDeLinea() float32 {
	return t.ancho - 2*(t.bordeX()+t.margenX()) - ui.MedidaAvatar(t.talla()).Width - 2*HuecoTarjetas - TallaGalon
}

// masDirecciones dice si hay que ofrecer la flecha: son más de tres, o alguna línea no cabe.
func (t *TarjetaMensaje) masDirecciones() bool {
	if !t.Expandida || t.destinatarios() == 0 {
		return false
	}
	if t.destinatarios() > direccionesALaVista {
		return true
	}
	if t.ancho <= 0 {
		return false
	}
	for _, l := range t.lineasCabecera()[1:] {
		if ui.Medir(l, tema.TextoSM, ui.Normal).Width > t.anchoDeLinea() {
			return true
		}
	}
	return false
}

// direccionesEnteras es una línea por lista, sin cortar.
func (t *TarjetaMensaje) direccionesEnteras() string {
	return strings.Join(t.lineasCabecera()[1:], "\n")
}

func (t *TarjetaMensaje) alternarDirecciones() {
	t.todas = !t.todas
	t.Refresh()
	if t.L != nil {
		t.L.Refresh() // cambia el alto
	}
}

// ladoFlecha son 28, y con el dedo 44.
func ladoFlecha() float32 { return ui.SueloTactil(tema.Espacio(7)) }

func (r *tarjetaRenderer) pintarFlecha() {
	hay := r.t.masDirecciones()
	verlo(r.flecha, hay)
	if !hay {
		return
	}
	clave, icono := "reader.showRecipients", iconos.ChevronAbajo
	if r.t.todas {
		clave, icono = "reader.hideRecipients", iconos.ChevronArriba
	}
	r.flecha.Rotulo, r.flecha.Icono = r.t.L.T.T(clave, nil), icono
}

// colocarFlecha la pone a la derecha de la línea de «Para», bajo el galón de la tarjeta; esa
// línea y las de debajo se cortan antes de ella.
func (r *tarjetaRenderer) colocarFlecha(derecha float32) {
	if !r.flecha.Visible() {
		return
	}
	lado := ladoFlecha()
	y := tema.Borde + RellenoTarjeta + tema.TextoRaiz.Linea + tema.TextoSM.Linea*1.5 - lado/2
	r.flecha.Move(fyne.NewPos(derecha-(lado+TallaGalon)/2, y))
	r.flecha.Resize(fyne.NewSize(lado, lado))
}

// direcciones es el campo de solo lectura con todas.
type direcciones struct {
	campo *ui.AreaTexto
	texto string
}

func nuevasDirecciones(texto string) *direcciones {
	d := &direcciones{campo: ui.NuevaAreaTexto(""), texto: texto}
	d.campo.Propia = &ui.CampoPropio{Texto: tema.TextoSM, Tinta: "text-muted", Plano: true}
	d.campo.PonerTexto(texto)
	d.campo.SoloLectura(true)
	return d
}

func (d *direcciones) alto(ancho float32) float32 {
	d.campo.Filas = len(repartirPre(d.texto, tema.TextoSM, ui.Normal, ancho-tema.Espacio(2)))
	return d.campo.MinSize().Height + tema.Espacio(1) // el rabo de la «g» de la última línea
}

// MasDestinatarios dice si un mensaje lo recibe alguien más que quien lo manda y uno mismo:
// es lo que decide si «Responder a todos» es otra cosa que «Responder».
func MasDestinatarios(m Mensaje, propias []string) bool {
	sobran := map[string]bool{}
	for _, d := range m.De {
		sobran[strings.ToLower(d.Correo)] = true
	}
	for _, d := range propias {
		sobran[strings.ToLower(d)] = true
	}
	for _, lista := range [][]Direccion{m.Para, m.CC} {
		for _, d := range lista {
			if !sobran[strings.ToLower(d.Correo)] {
				return true
			}
		}
	}
	return false
}
