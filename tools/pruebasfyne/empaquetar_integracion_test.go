// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pruebasfyne

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// Lo que cada app pone en el sistema (servicios, «Enviar a», acciones del menú) sale de
// funciones que pueden no poner nada: si el empaquetado deja de llamarlas, el paquete sale
// igual y nadie lo ve. Aquí, que se las llama donde toca, con la app ya construida.
//
// VISTO EN ROJO (24-12-2026) quitando la llamada a desktop_integracion.
func TestEmpaquetarLlamaALoQueCadaAppPoneEnElSistema(t *testing.T) {
	t.Parallel()
	texto := guiontest.Leer(t, empaquetarDirs(t).guion)
	for _, l := range []string{
		`[ "$p" != macos ] || servicios_apple "$dir" "$plist" "$recursos" || return 1`,
		`$(nsis_integracion "$dir" "$appid" "$nombre" "$ejecutable")`,
		`$(nsis_quitar_integracion "$dir" "$appid" "$nombre" "$ejecutable")`,
		`desktop_integracion "$dir" "$caja/sytue-$b/share/applications/$(basename "$entrada")" "$caja/sytue-$b/share"`,
	} {
		if strings.Count(texto, l) != 1 {
			t.Errorf("el empaquetado ya no llama a «%s»", l)
		}
	}
}

// Las funciones valen para todas las apps, también las que no ponen nada.
func TestEmpaquetarIntegracionDeCadaApp(t *testing.T) {
	t.Parallel()
	for _, app := range empaquetarApps(t) {
		if r := empaquetar(t, "integracion", "windows", app); r.Codigo != 0 {
			t.Errorf("integracion windows %s falla: %s", app, r.Todo())
		}
	}
}

// TestLosServiciosDeMacOSSalenEnElPlist: los que declara cada app, con su nombre en inglés en
// el Info.plist y en cada idioma en su ServicesMenu.strings, sin duplicarse al repetir (una
// compilación incremental de Xcode reutiliza el plist). Los nombres son los métodos de
// servicios_darwin.go: uno que no exista no lo atiende nadie. VISTO EN ROJO sin borrar
// NSServices antes y con otro nombre de servicio.
func TestLosServiciosDeMacOSSalenEnElPlist(t *testing.T) {
	t.Parallel()
	const buddy = "/usr/libexec/PlistBuddy"
	if _, err := os.Stat(buddy); err != nil {
		t.Skip("hace falta PlistBuddy (macOS)")
	}
	raiz := empaquetarDirs(t).raiz
	metodos := guiontest.Leer(t, filepath.Join(raiz, "apps", "nucleo", "sistema", "escritorio", "servicios_darwin.go"))
	for app, quiero := range map[string]string{
		"mail": "correo|Sytue Mail|New Email with Sytue Mail|NSSendTypes|public.utf8-plain-text\n" +
			"adjuntar|Sytue Mail|Send with Sytue Mail|NSSendFileTypes|public.data\n",
		"notes": "nota|Sytue Notepads|New Note in Sytue Notepads|NSSendTypes|public.utf8-plain-text\n",
		"drive": "subir|Sytue Drive|Upload to Sytue Drive|NSSendFileTypes|public.data\n",
		"erp":   "",
	} {
		dir := t.TempDir()
		plist := filepath.Join(dir, "Info.plist")
		guiontest.Escribir(t, plist, `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleName</key><string>x</string></dict></plist>`)
		for range 2 {
			if r := empaquetar(t, "integracion", "apple", app, plist, dir); r.Codigo != 0 {
				t.Fatalf("%s: %s", app, r.Todo())
			}
		}
		leer := func(clave string) string {
			b, err := exec.CommandContext(t.Context(), buddy, "-c", "Print "+clave, plist).Output()
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(b))
		}
		var hay strings.Builder
		for i := 0; ; i++ {
			s := ":NSServices:" + strconv.Itoa(i)
			mensaje := leer(s + ":NSMessage")
			if mensaje == "" {
				break
			}
			campo := "NSSendTypes"
			if leer(s+":"+campo) == "" {
				campo = "NSSendFileTypes"
			}
			ingles := leer(s + ":NSMenuItem:default")
			hay.WriteString(strings.Join([]string{mensaje, leer(s + ":NSPortName"), ingles, campo, leer(s + ":" + campo + ":0")}, "|") + "\n")
			if !strings.Contains(metodos, "- (void)"+mensaje+":(NSPasteboard *)p userData:") {
				t.Errorf("%s: nadie atiende el servicio %q", app, mensaje)
			}
			es := guiontest.Leer(t, filepath.Join(dir, "es.lproj", "ServicesMenu.strings"))
			if !strings.Contains(es, `"`+ingles+`" = "`) || strings.Contains(es, `"`+ingles+`" = "`+ingles+`"`) {
				t.Errorf("%s: «%s» no está en español:\n%s", app, ingles, es)
			}
		}
		if hay.String() != quiero {
			t.Errorf("%s lleva los servicios:\n%s", app, &hay)
		}
	}
}
