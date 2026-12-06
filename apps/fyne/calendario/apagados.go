// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"slices"
	"time"

	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// # Lo que ya pasó, en tenue; lo rechazado, tachado (`lib/apagados.ts`)
//
// Un evento cuyo fin ya quedó atrás se pinta apagado en todas las vistas, como en Google
// Calendar y Apple Calendar: el título en `text-muted`, el punto o la franja de color a
// media tinta y la barra con su color mezclado con la superficie. Así lo que queda del día
// se lee de un vistazo sin buscar la línea de la hora. Y lo que YO he rechazado, cuando
// «Mostrar los eventos que he rechazado» lo deja a la vista, va tachado: sin eso se
// confundía con lo que sí tengo. Las dos marcas viajan en la Ocurrencia (Pasada,
// Rechazada), como en el `GridEvent` de la web, y cada pieza de la rejilla las lee.

// finDe es cuándo termina la ocurrencia (`finDelEvento`). El fin de un día completo es
// EXCLUSIVO (RFC 5545): «8–10 nov» acaba el 11 a las 00:00. Sin fin, o con uno que no
// pasa del inicio, un día completo dura su día y uno con hora acaba al empezar.
func finDe(o Ocurrencia, loc *time.Location) time.Time {
	ini, fin := ocurrenciaInstantes(o, loc)
	if fin.After(ini) {
		return fin
	}
	if o.Event.AllDay {
		return ini.AddDate(0, 0, 1)
	}
	return ini
}

// yaTermino dice si la ocurrencia ya terminó en `ahora`: su fin no queda por delante.
func yaTermino(o Ocurrencia, ahora time.Time, loc *time.Location) bool {
	return !finDe(o, loc).After(ahora)
}

// conPasadas marca las ocurrencias que ya terminaron en `ahora`. Devuelve la MISMA lista si
// ninguna cambia de lado: la rejilla del mes reconoce su lista por el primero y cuántos
// (claveDisposicion), así que solo se rehace cuando algo termina de verdad, y quien tenga
// la lista no la ve cambiar debajo.
func conPasadas(eventos []Ocurrencia, ahora time.Time, loc *time.Location) []Ocurrencia {
	if !cambianPasadas(eventos, ahora, loc) {
		return eventos
	}
	out := slices.Clone(eventos)
	for i := range out {
		out[i].Pasada = yaTermino(out[i], ahora, loc)
	}
	return out
}

// cambianPasadas dice si alguna ocurrencia cambia de lado en `ahora`: es lo que mira el
// reloj de la App cada minuto para repintar solo cuando algo termina.
func cambianPasadas(eventos []Ocurrencia, ahora time.Time, loc *time.Location) bool {
	return slices.ContainsFunc(eventos, func(o Ocurrencia) bool { return yaTermino(o, ahora, loc) != o.Pasada })
}

// tintaPunto es el punto o la franja de color sobre `fondo`: a media tinta si ya pasó (el
// `opacity-50` de la web, aplanado sobre lo que hay debajo).
func tintaPunto(o Ocurrencia, fondo color.NRGBA) color.NRGBA {
	if o.Pasada {
		return mezclar(fondo, o.Color, 0.5)
	}
	return o.Color
}

// tintaTitulo es el color del título: `text-muted` si ya pasó, `text` si no.
func tintaTitulo(o Ocurrencia, v tema.Variante) color.NRGBA {
	if o.Pasada {
		return tema.Color("text-muted", v)
	}
	return tema.Color("text", v)
}

// rellenoBarra es el de una barra (`pinturaBarra` de la web). La que ya pasó mezcla su
// color con la superficie al 40 % y lleva el texto normal encima (tintaBarra): un velo
// bajaba también el rótulo, y así el peor tono de la paleta queda a 9:1 en claro y en
// oscuro.
func rellenoBarra(o Ocurrencia, v tema.Variante) color.NRGBA {
	if o.Pasada {
		return mezclar(tema.Color("surface", v), o.Color, 0.4)
	}
	return o.Color
}

// tintaBarra es el rótulo de una barra: el de contraste sobre su color, o `text` sobre la
// mezcla si ya pasó.
func tintaBarra(o Ocurrencia, v tema.Variante) color.NRGBA {
	if o.Pasada {
		return tema.Color("text", v)
	}
	return TintaSobre(o.Color)
}

// tachar pone o quita la raya de un rechazado (`line-through`). Fyne la pinta con el
// texto, en los dos pintores, y no cambia lo que mide.
func tachar(t *canvas.Text, o Ocurrencia) {
	t.TextStyle.Strikethrough = o.Rechazada
}

// conRechazo es el nombre accesible de un rechazado: el título y «· No asistirá»
// (`guests.status.declined`), que es lo que el lector de pantalla oye en vez de la raya.
func conRechazo(nombre string, o Ocurrencia, rechazado string) string {
	if !o.Rechazada || rechazado == "" {
		return nombre
	}
	return nombre + " · " + rechazado
}
