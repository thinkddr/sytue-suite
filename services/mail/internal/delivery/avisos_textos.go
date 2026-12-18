// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"strings"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los textos de los avisos a quien escribió (ADR 0087, D22-D24), en los 26 idiomas
// de la suite (D22, H6).
//
// Hasta ahora salían solo en castellano: el worker no sabía el idioma de nadie, y una
// cuenta en alemán recibía «No se ha podido entregar». El idioma es el de la cuenta
// que envía (accounts.locale, migración 0049), que el envío apunta desde el token de
// Sytue ID (Outbound.recordarIdioma) y el aviso lee al resolver al remitente, sin
// ninguna consulta de más; si no se sabe, castellano, como hasta ahora.
//
// La tabla es i18n.Propios, la misma plomería que las apps nativas usan para sus
// textos sin clave en el catálogo de la web: el español y el inglés escritos a mano,
// los otros veinticuatro traducidos del inglés (avisos_idiomas.go), y una prueba que
// exige que Faltan() esté vacío. No hay catálogo de correo en el servidor que
// ampliar, y copiar el formato a mano aquí sería la plomería que se copia.
//
// Sin duraciones («desde hace 4 horas»): los plurales en 26 idiomas son una tabla
// por idioma que no compensa para un aviso. Lo que importa son dos fechas —cuándo se
// envió y hasta cuándo se intenta— y van en el bloque de datos, detrás de una
// etiqueta, con FormatDateTimeLong de i18n: dentro de una frase, el letón o el
// lituano piden la fecha declinada, y una etiqueta lo evita.
//
// Lenguaje neutro (CONVENTIONS §13.1): «quien lo iba a recibir», «la persona a la
// que iba dirigido», nunca un sustantivo masculino para la gente; y en las lenguas
// que conjugan el pasado por género (polaco, checo, croata…), en pasiva.

// textosDelAviso es la tabla de los avisos. Los párrafos van sin saltos de línea:
// los parte envolver al componer el cuerpo, porque el sitio en que se parte depende
// del idioma. {direcciones} es un hueco que se rellena al componer.
var textosDelAviso = i18n.Propios{
	Base: map[string][2]string{
		"asunto.fallo":   {"No se ha podido entregar", "Could not be delivered"},
		"asunto.retraso": {"Todavía no se ha entregado", "Not delivered yet"},
		"sin_asunto":     {"(sin asunto)", "(no subject)"},

		"retraso": {
			"Tu mensaje todavía no ha llegado a su destino: el servidor de destino lo está aplazando, o no contesta. Se seguirá intentando hasta la fecha que ves abajo.",
			"Your message has not reached its destination yet: the receiving server keeps putting it off, or is not answering. Delivery will keep being retried until the date shown below.",
		},
		"retraso.boveda": {
			"El correo de {direcciones} está en Sytue y pendiente de pasar a la bóveda, el almacenamiento cifrado de Sytue. Si avisas por otro medio de que hay que abrir Sytue Mail, el mensaje llegará en cuanto se haga.",
			"The mail for {direcciones} is in Sytue and waiting to be moved to the vault, Sytue's encrypted storage. If you let them know by other means that Sytue Mail needs to be opened, the message will arrive as soon as that happens.",
		},
		"retraso.fin": {
			"No tienes que hacer nada. Si llega, no recibirás más avisos; si no llega antes de esa fecha, recibirás otro diciendo que no se ha podido entregar. Del retraso a estas direcciones no se te volverá a avisar.",
			"You don't need to do anything. If it arrives, you won't get any more notices; if it hasn't arrived by that date, you'll get another one saying it could not be delivered. You won't be told again about the delay to these addresses.",
		},

		"plazo": {
			"Tu mensaje no ha llegado a su destino: el servidor de destino lo ha ido aplazando, o no contestaba, y al acabarse el plazo se ha dejado de intentar.",
			"Your message did not reach its destination: the receiving server kept putting it off, or was not answering, and delivery stopped when the time limit ran out.",
		},
		"plazo.fin": {
			"No es un rechazo: puede que ese servidor esté caído o que ahora no admita correo para esa dirección. El mensaje original sigue en Enviados: puedes reenviarlo más tarde o avisar por otro medio a quien iba dirigido.",
			"It was not rejected: that server may be down, or not accepting mail for that address right now. The original message is still in Sent: you can send it again later, or reach the person it was meant for by other means.",
		},

		"boveda_destino": {
			"Tu mensaje no ha llegado a su destino: quien lo iba a recibir tiene su correo en Sytue y está pendiente de pasarlo a la bóveda, el almacenamiento cifrado de Sytue. Hasta que abra Sytue Mail y lo haga, no puede recibir correo nuevo, y al acabarse el plazo se ha dejado de intentar.",
			"Your message did not reach its destination: the person it was meant for has their mail in Sytue and still has to move it to the vault, Sytue's encrypted storage. Until they open Sytue Mail and do so, they cannot receive new mail, and delivery stopped when the time limit ran out.",
		},
		"boveda_destino.fin": {
			"No es un rechazo ni un problema de la dirección. Avísale por otro medio de que abra Sytue Mail; cuando lo haya hecho, reenvía el mensaje desde Enviados.",
			"It was not rejected, and the address is fine. Let them know by other means that they need to open Sytue Mail; once they have, send the message again from Sent.",
		},

		"boveda_remitente": {
			"Tu mensaje no ha llegado a su destino, y no porque lo haya rechazado: pasaste tu correo a la bóveda antes de que se entregara, y desde la bóveda el correo sale desde tus dispositivos, así que el servidor ya no puede seguir intentándolo.",
			"Your message did not reach its destination, and not because it was rejected: you moved your mail to the vault before it was delivered, and with the vault your mail is sent from your devices, so the server can no longer keep trying.",
		},
		"boveda_remitente.fin": {
			"Vuelve a enviarlo desde la bóveda: el original sigue en Enviados.",
			"Send it again from the vault: the original is still in Sent.",
		},

		"envenenado": {
			"Tu mensaje no ha llegado a su destino: al entregarlo, el servicio de correo se ha interrumpido una y otra vez sin llegar a terminar, y se ha dejado de intentar para que no vuelva a pasar.",
			"Your message did not reach its destination: while delivering it, the mail service was interrupted again and again without finishing, and delivery was stopped so that it does not happen again.",
		},
		"envenenado.fin": {
			"No lo ha rechazado el destino. Puede que lo recibieran alguna de esas veces sin que el servidor llegara a saberlo: pregúntalo antes de reenviarlo. Si hay que reenviarlo, prueba sin los adjuntos más grandes, y si vuelve a pasar, avisa a quien administra Sytue en tu organización.",
			"The destination did not reject it. It may have arrived during one of those attempts without the server finding out: ask before sending it again. If it does need sending again, try without the largest attachments, and if this happens again, tell whoever administers Sytue in your organisation.",
		},

		"rechazo": {
			"Tu mensaje no ha llegado a su destino: el servidor de destino lo ha rechazado, y no se va a volver a intentar.",
			"Your message did not reach its destination: the receiving server rejected it, and it will not be retried.",
		},
		"rechazo.fin": {
			"El mensaje original sigue en Enviados: puedes corregir la dirección y reenviarlo desde ahí. Si la dirección es correcta, hay que hablar con quien administra el servidor de destino.",
			"The original message is still in Sent: you can correct the address and send it again from there. If the address is right, whoever runs the receiving server needs to be contacted.",
		},
		"fallo": {
			"Tu mensaje no ha llegado a su destino: no se ha podido enviar, y no se va a volver a intentar.",
			"Your message did not reach its destination: it could not be sent, and it will not be retried.",
		},
		"fallo.fin": {
			"El mensaje original sigue en Enviados: puedes reenviarlo desde ahí.",
			"The original message is still in Sent: you can send it again from there.",
		},

		// motivo.colgada es motivoColgadaBase, que se queda en last_error en
		// castellano (es lo que lee quien opera), dicho en el idioma del aviso.
		"motivo.colgada": {
			"la entrega se quedó a medias y no se sabe si llegó",
			"the delivery was left unfinished and it is not known whether it arrived",
		},
		// Los otros motivos que este servidor escribe en castellano en last_error
		// (motivoSinCopiaBase, motivoReleBase, motivoSinTLSBase), dichos en el
		// idioma del aviso. Detrás va, tal cual, lo que contestó el otro lado.
		"motivo.sin_copia": {
			"este servidor ya no tiene la copia del mensaje que había que enviar",
			"this server no longer has the copy of the message that was to be sent",
		},
		"motivo.rele": {
			"el servidor por el que sale el correo (el relé) no ha aceptado las credenciales de este servidor",
			"the server mail goes out through (the relay) did not accept this server's credentials",
		},
		"motivo.sin_tls": {
			"el servidor por el que sale el correo (el relé) no ofrece conexión cifrada, y sin ella no se le envía nada",
			"the server mail goes out through (the relay) does not offer an encrypted connection, and nothing is sent to it without one",
		},

		"etiqueta.asunto":         {"Asunto", "Subject"},
		"etiqueta.direcciones":    {"Direcciones", "Addresses"},
		"etiqueta.enviado":        {"Enviado", "Sent"},
		"etiqueta.hasta":          {"Se intentará hasta", "Retrying until"},
		"etiqueta.intentos":       {"Intentos", "Attempts"},
		"etiqueta.interrupciones": {"Interrupciones", "Interruptions"},
		"etiqueta.motivo":         {"Motivo", "Reason"},
	},
	Traducciones: traduccionesDelAviso,
}

// idiomaPorDefecto es el de un aviso cuya cuenta no ha dicho el suyo: el castellano,
// que es en el que salían todos hasta ahora.
const idiomaPorDefecto i18n.Locale = "es"

// idiomaDelAviso es el idioma de los avisos de una cuenta a partir de lo guardado en
// accounts.locale: uno de los 26 de la suite, reducido a su subetiqueta primaria
// («pt-BR» es «pt»), o el castellano si no se sabe o no es de la suite.
func idiomaDelAviso(guardado string) i18n.Locale {
	if l, ok := i18n.FromTag(guardado); ok {
		return l
	}
	return idiomaPorDefecto
}

// lengua es el idioma en que se escribe el aviso: el de la cuenta, o el castellano
// si nadie lo ha fijado (las pruebas y los avisos de antes de la migración 0049).
func (a aviso) lengua() i18n.Locale {
	if a.idioma == "" {
		return idiomaPorDefecto
	}
	return a.idioma
}

// t es el texto de `clave` en el idioma del aviso.
func (a aviso) t(clave string) string { return textosDelAviso.En(a.lengua(), clave) }

// fechaLegible es una fecha para el cuerpo del aviso, en el idioma del aviso. En
// UTC y diciéndolo: el worker no sabe en qué zona vive quien lo lee.
func fechaLegible(l i18n.Locale, t time.Time) string {
	return i18n.FormatDateTimeLong(l, t.UTC()) + " (UTC)"
}

// anchoDelAviso es hasta dónde llega una línea del cuerpo, en caracteres. Por debajo
// de los 78 de RFC 5322 §2.1.1, para que ningún cliente la parta por su cuenta.
const anchoDelAviso = 76

// envolver parte `texto` en líneas de como mucho anchoDelAviso caracteres, por los
// espacios y con CRLF. `usadas` son las columnas que ya ocupa lo que va delante en la
// primera línea (una etiqueta), y `sangria` va delante de las siguientes. Una palabra
// más larga que la línea (una dirección, una URL) va entera en la suya: partirla la
// estropearía, y en el cuerpo de un correo cabe hasta 998.
//
// Parte solo por el espacio ASCII y no por cualquier espacio de Unicode: el francés
// pone uno de no separación (U+00A0) delante de los dos puntos, y partir ahí dejaría
// los dos puntos solos al principio de una línea.
func envolver(texto string, usadas int, sangria string) string {
	var b strings.Builder
	col := usadas
	enLinea := false
	for p := range strings.SplitSeq(texto, " ") {
		if p == "" {
			continue
		}
		n := utf8.RuneCountInString(p)
		if enLinea && col+1+n > anchoDelAviso {
			b.WriteString("\r\n")
			b.WriteString(sangria)
			col = utf8.RuneCountInString(sangria)
			enLinea = false
		}
		if enLinea {
			b.WriteByte(' ')
			col++
		}
		b.WriteString(p)
		col += n
		enLinea = true
	}
	return b.String()
}

// linea es una fila del bloque de datos del aviso: «Asunto: …».
type linea struct{ etiqueta, valor string }

// bloqueDeDatos escribe las filas con los valores alineados detrás de la etiqueta
// más larga, y cada valor envuelto con esa misma sangría. Una fila sin etiqueta
// sigue a la de arriba (los motivos de cada dominio).
func bloqueDeDatos(b *strings.Builder, filas []linea) {
	ancho := 0
	for _, f := range filas {
		ancho = max(ancho, utf8.RuneCountInString(f.etiqueta))
	}
	ancho += 2 // «:» y un espacio
	sangria := strings.Repeat(" ", ancho)
	for _, f := range filas {
		if strings.TrimSpace(f.valor) == "" {
			continue
		}
		cabeza := sangria
		if f.etiqueta != "" {
			cabeza = f.etiqueta + ":" + strings.Repeat(" ", ancho-utf8.RuneCountInString(f.etiqueta)-1)
		}
		b.WriteString(cabeza)
		b.WriteString(envolver(f.valor, ancho, sangria))
		b.WriteString("\r\n")
	}
}
