// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image/color"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los enlaces del cuerpo de un mensaje: `TextoEnlazado` de `TextoConCita.tsx`.
//
// El cuerpo se pinta en líneas de `canvas.Text` (ver `TarjetaMensaje`), así que un
// enlace es un TRAMO de una línea con la tinta `primary-text` y subrayado, y la
// tarjeta sabe dónde cae cada uno para abrirlo al pulsar. Las direcciones salen de
// `htmltext.Enlaces`, que recorre los mismos vectores que `enlazarTexto` de la web.
//
// Es una superficie de phishing, así que: solo se abre con un gesto (pulsar), solo
// `http(s)` —por `api.AbrirFuera`, la última puerta antes del sistema— y `mailto`,
// que se escribe desde Sytue; y lo que se ve es la dirección real: en un correo que
// solo trae HTML, `htmltext.TextoConEnlaces` deja el destino de cada enlace escrito
// junto a su texto, que es lo que hace de pista. Un extracto no se enlaza: está
// cortado, y una dirección a medias abriría otro sitio.

// trozoPintado es dónde cae un tramo del cuerpo: su línea, su x desde el margen y su
// ancho. Destino vacío, es texto.
type trozoPintado struct {
	linea    int
	x, ancho float32
	destino  string
}

// zonaEnlace es la diana de un enlace en coordenadas de la tarjeta, y lo que dice en ella: uno
// que parte de línea tiene varias.
type zonaEnlace struct {
	pos, tam       fyne.Position
	destino, texto string
}

func (z zonaEnlace) contiene(p fyne.Position) bool {
	return p.X >= z.pos.X && p.X < z.pos.X+z.tam.X && p.Y >= z.pos.Y && p.Y < z.pos.Y+z.tam.Y
}

// pintarTramos ajusta los textos a los tramos de las líneas, con la tinta del cuerpo
// y, en los enlaces, la de `primary-text` subrayada (`underline underline-offset-2`).
// Dice dónde cae cada tramo y si ha cambiado el número de textos.
func pintarTramos(l []*canvas.Text, lineas [][]htmltext.Tramo, letra tema.Escalon, tinta color.NRGBA, v tema.Variante) ([]*canvas.Text, []trozoPintado, bool) {
	var trozos []trozoPintado
	n := 0
	for _, tr := range lineas {
		n += len(tr)
	}
	l, cambio := textos(l, n, letra, tinta)
	i := 0
	for li, tr := range lineas {
		x := float32(0)
		for j, tramo := range tr {
			t := l[i]
			t.Text, t.Color, t.TextStyle, t.TextSize = tramo.Texto, tinta, fyne.TextStyle{}, letra.Tam
			ancho := float32(0)
			if len(tr) > 1 {
				// Solo se mide lo que hace falta: una línea de un solo tramo va en x = 0.
				ancho = ui.Medir(tramo.Texto, letra, ui.Normal).Width
				if j > 0 {
					x = ui.Medir(textoHasta(tr, j), letra, ui.Normal).Width
				}
			}
			if tramo.Destino != "" {
				t.Color, t.TextStyle = tema.Color("primary-text", v), fyne.TextStyle{Underline: true}
				if ancho == 0 {
					ancho = ui.Medir(tramo.Texto, letra, ui.Normal).Width
				}
			}
			trozos = append(trozos, trozoPintado{linea: li, x: x, ancho: ancho, destino: tramo.Destino})
			i++
		}
	}
	return l, trozos, cambio
}

// textoHasta es la línea hasta el tramo j, sin él: lo que mide su x.
func textoHasta(tr []htmltext.Tramo, j int) string {
	var b strings.Builder
	for _, t := range tr[:j] {
		b.WriteString(t.Texto)
	}
	return b.String()
}

// colocarTramos pone los textos de los tramos a partir de (x, y), apunta las dianas de
// los enlaces y devuelve dónde acaba la última de `lineas` líneas.
func colocarTramos(l []*canvas.Text, trozos []trozoPintado, e tema.Escalon, lineas int, x, y float32, zonas []zonaEnlace) (float32, []zonaEnlace) {
	for i, tp := range trozos {
		if i >= len(l) {
			break
		}
		ty := y + float32(tp.linea)*e.Linea
		ui.ColocarTexto(l[i], e, x+tp.x, ty)
		if tp.destino != "" {
			zonas = append(zonas, zonaEnlace{pos: fyne.NewPos(x+tp.x, ty), tam: fyne.NewPos(tp.ancho, e.Linea), destino: tp.destino, texto: l[i].Text})
		}
	}
	return y + float32(lineas)*e.Linea, zonas
}

// enlaceEn es el destino del enlace bajo `p`, o vacío.
func (t *TarjetaMensaje) enlaceEn(p fyne.Position) string {
	if !t.Expandida {
		return ""
	}
	for _, z := range t.zonas {
		if z.contiene(p) {
			return z.destino
		}
	}
	return ""
}

// enlacesDeZonas junta las dianas de cada enlace. En un texto lo que se ve ES la dirección, así
// que otra diana con el mismo destino es la misma solo si a la anterior aún le falta un trozo.
func enlacesDeZonas(zonas []zonaEnlace) []ui.EnlaceColocado {
	var out []ui.EnlaceColocado
	for _, z := range zonas {
		caja := ui.Franja{Pos: z.pos, Tam: fyne.NewSize(z.tam.X, z.tam.Y)}
		if n := len(out); n > 0 && out[n-1].Destino == z.destino && !esEntero(out[n-1].Texto, z.destino) {
			out[n-1].Texto += z.texto
			out[n-1].Cajas = append(out[n-1].Cajas, caja)
			continue
		}
		out = append(out, ui.EnlaceColocado{Texto: z.texto, Destino: z.destino, Cajas: []ui.Franja{caja}})
	}
	return out
}

// esEntero dice si ese texto, él solo, ya lleva a ese destino.
func esEntero(texto, destino string) bool {
	tr := htmltext.Enlaces(texto)
	return len(tr) == 1 && tr[0].Destino == destino
}

// enlacesConTeclado es la capa que pone los enlaces del cuerpo en el tabulador, enganchada a lo
// mismo que pulsarlos. `alto` es a qué altura de la tarjeta empieza.
func (t *TarjetaMensaje) enlacesConTeclado(alto func() float32) *ui.EnlacesDeTexto {
	e := ui.NuevosEnlacesDeTexto()
	e.AlAbrir = func(destino string) {
		if t.L.AlAbrirEnlace != nil {
			t.L.AlAbrirEnlace(destino)
		}
	}
	e.AlCambiar, e.Menu = t.L.verDestino, t.menuDeEnlace
	e.AlEnfocar = func(x ui.EnlaceColocado) {
		if c := x.Caja(); t.L.r != nil {
			t.L.r.traer(t, alto()+c.Pos.Y, c.Tam.Height)
		}
	}
	return e
}

// menuDeEnlace es lo que se puede hacer con un enlace sin abrirlo: copiar su dirección, o la de
// correo si es un `mailto:`.
func (t *TarjetaMensaje) menuDeEnlace(destino string) []fyne.CanvasObject {
	l := t.L
	if u, err := url.Parse(destino); err == nil {
		if r, es := api.LeerMailto(u); es {
			if r.Para == "" || l.AlCopiarDireccion == nil {
				return nil
			}
			return []fyne.CanvasObject{ui.NuevoElementoMenu(l.T.T("reader.copyAddress", nil), iconos.Ninguno,
				func() { l.AlCopiarDireccion(r.Para) })}
		}
	}
	dominio := maquinaDelDestino(destino)
	if dominio == "" || l.AlCopiarEnlace == nil {
		return nil
	}
	rotulo := func(d string) string { return l.T.T("links.copyNamed", i18n.Vars{"domain": d}) }
	texto := rotulo(dominio)
	// Un menú ni parte ni recorta. Lo que sobra se quita del PRINCIPIO: el final del nombre es
	// lo que dice de quién es la máquina.
	for d := []rune(dominio); len(d) > 1 && ui.Medir(texto, tema.TextoSM, ui.Normal).Width > anchoMenuEnlace; {
		d = d[1:]
		texto = rotulo("…" + string(d))
	}
	e := ui.NuevoElementoMenu(texto, iconos.Ninguno, func() { l.AlCopiarEnlace(destino) })
	e.Rotulo = rotulo(dominio)
	return []fyne.CanvasObject{e}
}

// anchoMenuEnlace cabe en el menú de un teléfono de 320.
const anchoMenuEnlace = 16 * tema.Rem

// Cursor es la mano sobre un enlace del cuerpo, como el `cursor: pointer` de un `<a>`.
func (t *TarjetaMensaje) Cursor() desktop.Cursor {
	if t.sobreEnlace {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

// leido dice si lo que enseña el cuerpo es el mensaje leído y no el extracto o un aviso:
// solo eso se enlaza.
func (t *TarjetaMensaje) leido() bool {
	c, ya := t.L.cuerpoDe(t.Mensaje.ID)
	return ya && c.Texto != ""
}

// abrirEnlace es lo que hace pulsar un enlace del cuerpo: una web va al navegador del
// sistema por `api.AbrirFuera`, que no deja pasar más que http(s) con su máquina, y un
// `mailto:` abre el redactor de Sytue con esa dirección en «Para», como «Redactar».
func (b *Buzon) abrirEnlace(destino string) {
	if u, err := url.Parse(destino); err == nil {
		if r, ok := api.LeerMailto(u); ok {
			de := b.deCompartido()
			b.empezar(Borrador{De: de, Para: r.Para, Cc: r.Cc, Asunto: r.Asunto, Cuerpo: ConFirma(r.Cuerpo, b.firmaDe(de), false)})
			return
		}
	}
	if b.Abridor != nil {
		_ = api.AbrirFuera(b.Abridor, destino)
		return
	}
	_ = api.AbrirFuera(fyne.CurrentApp(), destino)
}
