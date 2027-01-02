// SPDX-License-Identifier: Apache-2.0
package pruebasfyne

import (
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// Los dos recorridos móviles abren también las apps que no tienen icono propio.
func TestHumoSigueLosEsquemasDelConjunto(t *testing.T) {
	t.Parallel()
	for app, want := range map[string]string{
		"hub":  "sytue-docs sytue-sheets sytue-slides sytue-pdf sytue-cast sytue-bases sytue-erp",
		"mail": "sytue-contacts", "drive": "", "office-mail": "",
	} {
		r := empaquetar(t, "secciones-humo", app)
		if r.Codigo != 0 || strings.TrimSpace(r.Salida) != want {
			t.Errorf("%s: esquemas de humo: %s", app, r.Todo())
		}
	}
}

// Un único simulador efímero, también si la aplicación permanece viva
// mostrando el error de arranque. No se toca el simulador del usuario.
func TestHumoIOSConservaCapturasYEliminaSoloSuSimulador(t *testing.T) {
	t.Parallel()
	const udid = "01234567-aaaa-bbbb-cccc-0123456789ab"
	for _, fallo := range []string{"", "sincuenta: la app no se pudo abrir sin cuenta", "Data Migration Failed"} {
		d := t.TempDir()
		guiontest.Escribir(t, filepath.Join(d, "sytue-mail-iossimulator.app", "Info.plist"), "")
		guiontest.Doble(t, d, "plutil", "echo eu.sytue.mail")
		guiontest.Doble(t, d, "sleep", "exec /bin/sleep 0.1")
		guiontest.Doble(t, d, "xcrun", `
echo "$*" >>"$RUTA/registro"
case "$2" in
  create) echo "$SIM" ;;
  bootstatus) if [ "$FALLO" = "Data Migration Failed" ]; then echo "$FALLO"; fi ;;
  launch) echo "$FALLO"; exec /bin/sleep 12 ;;
  io) [ "$4" = screenshot ] && echo captura >"$5" ;;
esac
`)
		o := guiontest.Opciones{Limpio: true, Env: []string{
			guiontest.ConPATH(d), "RUTA=" + d, "SIM=" + udid, "FALLO=" + fallo,
		}}
		r := guiontest.Guion(t, o, "apps/fyne/scripts/ios-humo.sh", "--salida", d, d)
		if (r.Codigo == 0) != (fallo == "") {
			t.Fatalf("veredicto de la ventana con fallo %q: %s", fallo, r.Todo())
		}
		log := guiontest.Leer(t, filepath.Join(d, "registro"))
		if !strings.HasSuffix(log, "simctl delete "+udid+"\n") || strings.Contains(log, "booted") {
			t.Fatalf("el simulador no quedó aislado: %s", log)
		}
		if fallo == "Data Migration Failed" && strings.Contains(log, "simctl install") {
			t.Fatal("se intentó instalar la app sin haber arrancado iOS")
		}
		if fallo == "" && guiontest.Leer(t, filepath.Join(d, "mail-sytue-contacts.png")) != "captura\n" {
			t.Fatal("falta la captura de la sección Contacts")
		}
	}
}

func TestHumoLinuxFallaSiLaAppNoAbreVentana(t *testing.T) {
	t.Parallel()
	d := t.TempDir()
	for _, h := range []string{"mail", "xwd", "convert", "dbus-run-session", "Xvfb", "xdpyinfo", "glxinfo", "sleep"} {
		guiontest.Doble(t, d, h, "exit 0")
	}
	guiontest.Doble(t, d, "gnome-keyring-daemon", "cat >/dev/null")
	guiontest.Doble(t, d, "xdotool", `cat "$XDG_CONFIG_HOME/sytue/ajustes.json" >"$RUTA/perfil"`)
	guiontest.Doble(t, d, "seq", "echo 1")
	o := guiontest.Opciones{Limpio: true, Env: []string{guiontest.ConPATH(d), "VENTANA_DBUS=1", "RUTA=" + d}}
	r := guiontest.Guion(t, o, "apps/fyne/scripts/ventana-real.sh", "--sin-cuenta", "--bin", d, "--salida", d, "mail")
	if r.Codigo == 0 || !strings.Contains(r.Salida, "mail: sin ventana") {
		t.Fatalf("no detectó la ventana ausente: %s", r.Todo())
	}
	if !strings.Contains(guiontest.Leer(t, filepath.Join(d, "perfil")), `"modo":"equipo"`) {
		t.Fatal("la app no se arrancó en modo equipo")
	}
}
