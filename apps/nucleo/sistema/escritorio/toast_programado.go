// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"strings"
	"time"
	"unicode/utf16"
)

// El aviso PROGRAMADO de Windows (`ScheduledToastNotification`): lo entrega el sistema a
// su hora aunque la app esté cerrada. Es lo que usan los recordatorios de Sytue Office
// (`local/avisos`, PLAN-EDICION-LOCAL §5.12).
//
// No se usa el `ScheduleNotification` de Fyne por la misma razón que su `SendNotification`
// (ver `sesion.AvisoDeRespaldo`): interpola título y cuerpo con `%q` en un `.ps1` que
// PowerShell evalúa, y el título de un evento puede venir de un `.ics` ajeno. Aquí todo
// va escapado como en guionToast y por `-EncodedCommand`.

// posponerXML es el «Posponer» de Windows: lo hace el sistema entero, así que también vale
// con la app cerrada, que es cuando un botón nuestro solo sabría abrirla. Sin texto lo pone
// él, en el idioma de la persona, y pospone lo que tenga por costumbre.
const posponerXML = `<actions><action activationType="system" arguments="snooze" content=""/></actions>`

// guionToastProgramado programa el toast para `cuando`, con la etiqueta `etiqueta` (para
// poder quitarlo después) y el enlace que abre al pulsarlo.
func guionToastProgramado(appID, enlace, titulo, cuerpo, etiqueta string, cuando time.Time) string {
	lanzar := ""
	if enlace != "" {
		lanzar = ` activationType="protocol" launch="` + textoXML(enlace) + `"`
	}
	toast := `<toast` + lanzar + `>` +
		`<visual><binding template="ToastGeneric"><text>` + textoXML(titulo) + `</text><text>` +
		textoXML(cuerpo) + `</text></binding></visual>` + posponerXML + `</toast>`
	return "[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null\n" +
		"[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] > $null\n" +
		"$xml = New-Object Windows.Data.Xml.Dom.XmlDocument\n" +
		"$xml.LoadXml('" + toast + "')\n" +
		"$cuando = [DateTimeOffset]::Parse('" + cuando.UTC().Format(time.RFC3339) + "')\n" +
		"$s = [Windows.UI.Notifications.ScheduledToastNotification]::new($xml, $cuando)\n" +
		"$s.Tag = '" + etiquetaSegura(etiqueta) + "'\n" +
		"$s.Group = '" + grupoToast + "'\n" +
		"[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('" + comillasLiteralPS.Replace(appID) + "').AddToSchedule($s)\n"
}

// guionCancelarToast quita los toasts programados con esas etiquetas.
func guionCancelarToast(appID string, etiquetas ...string) string {
	lista := make([]string, len(etiquetas))
	for i, e := range etiquetas {
		lista[i] = "'" + etiquetaSegura(e) + "'"
	}
	return "[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null\n" +
		"$n = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('" + comillasLiteralPS.Replace(appID) + "')\n" +
		"foreach ($s in $n.GetScheduledToastNotifications()) { if (@(" + strings.Join(lista, ", ") + ") -contains $s.Tag) { $n.RemoveFromSchedule($s) } }\n"
}

// etiquetaSegura deja letras, cifras y guiones (Windows admite hasta 64 caracteres; las
// de `local/avisos` son 16 hexadecimales).
func etiquetaSegura(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

// maximoGuion es lo que cabe en una línea de órdenes de Windows (32 767 caracteres) una vez
// en UTF-16 y base64, con sitio para lo demás.
const maximoGuion = 11000

// juntarGuiones une los primeros que caben en un solo PowerShell, en orden, y devuelve los
// que quedan. Cada uno en su bloque: una variable que no se llegó a poner no hereda la del
// anterior. Uno que no cabe va solo.
func juntarGuiones(guiones []string) (string, []string) {
	var b strings.Builder
	for i, g := range guiones {
		g = "& {\n" + g + "}\n"
		if i > 0 && len(utf16.Encode([]rune(b.String()+g))) > maximoGuion {
			return b.String(), guiones[i:]
		}
		b.WriteString(g)
	}
	return b.String(), nil
}
