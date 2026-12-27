// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// En la web: apps/frontend/apps/rooms/src/lib/sonidoAviso.ts
//
// Un toque corto cuando llega un mensaje que no estás mirando: suena para los directos y
// las menciones (y las palabras clave, que avisan como una) y calla para el resto. Las dos
// cosas se cambian en «Notificaciones» y valen para ESTE dispositivo: quien quiere el
// portátil callado en la oficina no quiere por eso el móvil mudo.
//
// Las notas son `llamada.SonarAviso`; aquí solo se decide si suena.

// ClaveSonido es la preferencia en el almacén del dispositivo (`CLAVE_SONIDO`).
const ClaveSonido = "sytue-rooms:sonido-aviso"

// SeparacionAviso es `SEPARACION_MINIMA_MS`: una ráfaga de diez mensajes es UN aviso.
const SeparacionAviso = 2 * time.Second

// PreferenciasSonido dice qué mensajes suenan.
type PreferenciasSonido struct {
	// Directos son los mensajes directos, las @menciones y las palabras clave.
	Directos bool `json:"directos"`
	// Resto es todo lo demás.
	Resto bool `json:"resto"`
}

// SonidoPorDefecto es `SONIDO_POR_DEFECTO`.
var SonidoPorDefecto = PreferenciasSonido{Directos: true}

// ContextoSonido es lo que la regla no puede saber sola del mensaje que llega.
type ContextoSonido struct {
	// Propio es que lo ha escrito quien mira, y Llamada, que es la tarjeta de una llamada.
	Propio, Llamada bool
	// Personal es que le menciona o trae una de sus palabras clave.
	Personal bool
	// CanalActivo es que el canal es el abierto, y VentanaConFoco, que la app está delante.
	CanalActivo, VentanaConFoco bool
	// Bloqueado es que tiene bloqueado al autor; Silencio, «No molestar» o la pausa.
	Bloqueado, Silencio bool
	Prefs               PreferenciasSonido
}

// DebeSonar es `debeSonar`. Calla siempre lo propio, lo de alguien bloqueado, en «No
// molestar» o pausa, en un canal silenciado o que no se conoce (nil), lo que ya se está
// viendo y la tarjeta de «llamada iniciada», que ya tiene su timbre. Un canal en «Solo
// menciones» solo suena por lo personal, y lo demás lo decide el ajuste.
func DebeSonar(canal *Canal, c ContextoSonido) bool {
	switch {
	case c.Propio, c.Llamada, c.Bloqueado, c.Silencio:
		return false
	case canal == nil, canal.Silenciado, canal.Nivel == AvisarNada:
		return false
	case c.VentanaConFoco && c.CanalActivo:
		return false
	case canal.Nivel == AvisarMenciones && !c.Personal:
		return false
	case c.Personal, canal.Clase == Directo:
		return c.Prefs.Directos
	}
	return c.Prefs.Resto
}

// LlevaPalabraClave es `matchesKeyword`: si alguna es una palabra ENTERA del texto, sin
// mirar mayúsculas.
func LlevaPalabraClave(texto string, claves []string) bool {
	if len(claves) == 0 {
		return false
	}
	palabras := strings.FieldsFunc(strings.ToLower(texto), func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	return slices.ContainsFunc(claves, func(k string) bool {
		k = strings.ToLower(strings.TrimSpace(k))
		return k != "" && slices.Contains(palabras, k)
	})
}

// ---- En la Sala ----

// sonido es el ajuste de este dispositivo; sin nada guardado, o con basura, el de por
// defecto campo a campo.
func (sa *Sala) sonido() PreferenciasSonido {
	p := SonidoPorDefecto
	sa.leerJSON(ClaveSonido, &p)
	return p
}

func (sa *Sala) guardarSonido(p PreferenciasSonido) {
	if sa.Almacen == nil {
		return
	}
	if datos, err := json.Marshal(p); err == nil {
		sa.Almacen.Poner(ClaveSonido, string(datos))
	}
}

// sonarSiToca es `sonarSiToca` de ChatApp.tsx para el mensaje de una trama: el ajuste se
// lee en cada uno, para que valga al momento lo que se acaba de guardar.
//
// En una conversación cifrada la trama no trae el texto, así que ahí la palabra clave no se
// mira; la @mención sí, que viaja aparte.
func (sa *Sala) sonarSiToca(ev api.RoomsEvent) {
	var m api.RoomsMessage
	if sa.SonarAviso == nil || json.Unmarshal(ev.Payload, &m) != nil {
		return
	}
	var canal *Canal
	if i := slices.IndexFunc(sa.P.Lateral.Canales, func(c Canal) bool { return c.ID == ev.ChannelID }); i >= 0 {
		canal = &sa.P.Lateral.Canales[i]
	}
	mencion := m.MentionsAll || (sa.Yo != "" && slices.Contains(m.Mentions, sa.Yo))
	if !DebeSonar(canal, ContextoSonido{
		Propio: m.AuthorSub == sa.Yo, Llamada: m.Type == "call",
		Personal:    mencion || LlevaPalabraClave(m.Body, sa.prefsAviso.Keywords),
		CanalActivo: ev.ChannelID == sa.abierto, VentanaConFoco: !sa.enFondo,
		Bloqueado: sa.bloqueado(m.AuthorSub),
		Silencio:  sa.AvisosEnPausa() || EnNoMolestar(sa.prefsAviso, sa.ahora()) || noMolestar(),
		Prefs:     sa.sonido(),
	}) {
		return
	}
	if sa.enFondo && yaSuenaElSistema(mencion || canal.Clase == Directo) || sa.audioOcupado() {
		return
	}
	ahora := sa.ahora()
	if !sa.ultimoAviso.IsZero() && ahora.Sub(sa.ultimoAviso) < SeparacionAviso {
		return
	}
	sa.ultimoAviso = ahora
	sa.SonarAviso()
}

// yaSuenaElSistema dice si, con la app detrás, el sonido lo pone el aviso del sistema: en un
// teléfono, siempre, y en Windows, cuando sale uno —el Hub avisa de los directos y de las
// menciones—. Los de macOS y Linux salen mudos. El navegador no tiene este caso.
var yaSuenaElSistema = func(avisaElHub bool) bool {
	return ui.EsMovil() || runtime.GOOS == "windows" && avisaElHub
}

// audioOcupado es que el toque estropearía otra cosa: se colaría en la nota de voz que se
// está grabando y, en un teléfono, cambiaría la sesión de audio de la llamada en curso o de
// la nota que se está oyendo.
func (sa *Sala) audioOcupado() bool {
	return sa.voz != nil || ui.EsMovil() && (sa.ventanaLlamada != nil || sa.sonando != "")
}
