// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"strings"
	"unicode/utf16"
)

// El toast de Windows se escribe aquí, sin etiqueta de sistema, para que su guardián
// corra en Linux: lo que se decide —el XML, las comillas, el enlace— es texto, y lo
// único que pide Windows es ejecutarlo (escritorio_windows.go).

// guionToast es el PowerShell que enseña el toast con la plantilla genérica de Windows
// 10 y 11 y `activationType="protocol"`, que al pulsarlo abre `enlace`. El
// `SendNotification` de Fyne usa la plantilla vieja `ToastImageAndText02`, que no admite
// ni `launch` ni el tipo de activación: por eso este va aparte.
//
// Los botones vuelven igual, cada uno con su enlace ([EnlaceDeAccion]).
//
// Con `clave` va etiquetado, para poder quitarlo ([guionRetirarToast]) o sustituirlo.
func guionToast(appID, clave, enlace, titulo, cuerpo string, acciones ...Accion) string {
	etiqueta := ""
	if clave = etiquetaSegura(clave); clave != "" {
		etiqueta = "$t.Tag = '" + clave + "'\n$t.Group = '" + grupoToast + "'\n"
	}
	toast := `<toast activationType="protocol" launch="` + textoXML(enlace) + `">` +
		`<visual><binding template="ToastGeneric"><text>` + textoXML(titulo) + `</text><text>` +
		textoXML(cuerpo) + `</text></binding></visual>` + botonesXML(enlace, acciones) + `</toast>`
	return "[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null\n" +
		"[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] > $null\n" +
		"$xml = New-Object Windows.Data.Xml.Dom.XmlDocument\n" +
		"$xml.LoadXml('" + toast + "')\n" +
		"$t = [Windows.UI.Notifications.ToastNotification]::new($xml)\n" + etiqueta +
		"[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('" + comillasLiteralPS.Replace(appID) + "').Show($t)\n"
}

// grupoToast acompaña a la etiqueta: el historial de Windows solo sabe quitar por las dos.
const grupoToast = "sytue"

// guionRetirarToast quita del centro de actividades los avisos ya enseñados de esas claves,
// que vienen de [clavesLimpias].
func guionRetirarToast(appID string, claves []string) string {
	var b strings.Builder
	b.WriteString("[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null\n" +
		"$h = [Windows.UI.Notifications.ToastNotificationManager]::History\n")
	for _, c := range claves {
		b.WriteString("$h.Remove('" + etiquetaSegura(c) + "', '" + grupoToast + "', '" + comillasLiteralPS.Replace(appID) + "')\n")
	}
	return b.String()
}

// botonesXML son los botones del toast; vacío si no hay ninguno.
func botonesXML(enlace string, acciones []Accion) string {
	var b strings.Builder
	for _, a := range accionesOfrecidas(acciones) {
		b.WriteString(`<action activationType="protocol" content="` + textoXML(a.Titulo) +
			`" arguments="` + textoXML(EnlaceDeAccion(enlace, a.ID)) + `"/>`)
	}
	if b.Len() == 0 {
		return ""
	}
	return "<actions>" + b.String() + "</actions>"
}

// comillasPS son las que PowerShell toma por comilla simple: la recta y las cuatro
// tipográficas. Una sola ’ en «l’application» cerraría la cadena y lo que sigue se
// ejecutaría como órdenes.
var comillasPS = strings.NewReplacer("'", "&#39;", "‘", "&#x2018;", "’", "&#x2019;",
	"‚", "&#x201A;", "‛", "&#x201B;")

// comillasLiteralPS escapa las cinco comillas simples que PowerShell reconoce como
// delimitador de cadena literal ('…') duplicándolas, y quita saltos de línea para
// argumentos que no son XML (como el AUMID de CreateToastNotifier).
var comillasLiteralPS = strings.NewReplacer(
	"'", "''",
	"‘", "‘‘",
	"’", "’’",
	"‚", "‚‚",
	"‛", "‛‛",
	"\r", " ",
	"\n", " ",
)

// textoXML escapa para el XML del toast y deja fuera cualquier comilla simple, así que
// cabe entre las comillas de PowerShell tal cual.
func textoXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return comillasPS.Replace(b.String())
}

// codificado es el guion como lo pide `powershell -EncodedCommand`: UTF-16LE en base64.
// Por argumento y no por fichero —lo que hace Fyne— para no dejar un .ps1 por aviso en
// la carpeta temporal.
func codificado(guion string) string {
	u := utf16.Encode([]rune(guion))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2*i:], c)
	}
	return base64.StdEncoding.EncodeToString(b)
}
