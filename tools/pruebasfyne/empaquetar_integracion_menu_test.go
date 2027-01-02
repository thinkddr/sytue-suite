// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pruebasfyne

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// empaquetarEntrada es un .desktop leído: los grupos en su orden y las claves de cada uno.
type empaquetarEntrada struct {
	orden  []string
	grupos map[string]map[string]string
}

func empaquetarLeerEntrada(t *testing.T, ruta string) empaquetarEntrada {
	t.Helper()
	e := empaquetarEntrada{grupos: map[string]map[string]string{}}
	grupo := ""
	for linea := range strings.SplitSeq(guiontest.Leer(t, ruta), "\n") {
		if strings.HasPrefix(linea, "[") {
			grupo = strings.Trim(linea, "[]")
			e.orden = append(e.orden, grupo)
			if e.grupos[grupo] != nil {
				t.Errorf("%s: el grupo %q está dos veces", ruta, grupo)
			}
			e.grupos[grupo] = map[string]string{}
			continue
		}
		if linea == "" {
			continue
		}
		clave, valor, ok := strings.Cut(linea, "=")
		if _, dos := e.grupos[grupo][clave]; !ok || grupo == "" || dos {
			t.Errorf("%s: la línea %q no vale (o la clave está dos veces)", ruta, linea)
			continue
		}
		e.grupos[grupo][clave] = valor
	}
	return e
}

// empaquetarEntradaDeLaCLI escribe el .desktop como lo deja el empaquetado antes de llamar a
// desktop_integracion.
func empaquetarEntradaDeLaCLI(t *testing.T, ruta, ejecutable, id string) {
	t.Helper()
	guiontest.Escribir(t, ruta, "[Desktop Entry]\nType=Application\nName=Sytue Prueba\nExec="+ejecutable+
		" %U\nIcon="+id+"\nKeywords=fyne;\nStartupWMClass=Sytue Prueba\n\nMimeType=x-scheme-handler/sytue-prueba;application/pdf;\n")
}

// TestElMenuDeLinuxDeCadaApp: las acciones del icono son las de ventana/accionesrapidas.go,
// cada una con su grupo, su nombre en los 26 idiomas y su enlace entre comillas; el Exec
// principal sigue aceptando ficheros, y las palabras de búsqueda no son las de la herramienta.
//
// VISTO EN ROJO (24-12-2026) sin las comillas del enlace y sin quitar la línea `Keywords=fyne;`.
func TestElMenuDeLinuxDeCadaApp(t *testing.T) {
	t.Parallel()
	d := empaquetarDirs(t)
	catalogos, _ := filepath.Glob(filepath.Join(d.raiz, "apps", "nucleo", "i18n", "locales", "*.json"))
	if len(catalogos) != 26 {
		t.Fatalf("hay %d catálogos", len(catalogos))
	}
	tablas := map[string]map[string][]string{}
	tabla := ""
	filas := regexp.MustCompile(`\{"([^"]+)", "([^"]+)"\}`)
	for linea := range strings.SplitSeq(guiontest.Leer(t, filepath.Join(d.fyne, "ventana", "accionesrapidas.go")), "\n") {
		if m := regexp.MustCompile(`^var (acciones\w+) = map`).FindStringSubmatch(linea); m != nil {
			tabla = m[1]
			tablas[tabla] = map[string][]string{}
		} else if m := regexp.MustCompile(`^\t"(\w+)":\s`).FindStringSubmatch(linea); m != nil {
			for _, f := range filas.FindAllStringSubmatch(linea, -1) {
				tablas[tabla][m[1]] = append(tablas[tabla][m[1]], f[2])
			}
		}
	}
	if len(tablas["accionesSuite"]) < 10 || len(tablas["accionesOffice"]) < 2 {
		t.Fatalf("no se leen las acciones de accionesrapidas.go: %v", tablas)
	}
	validador, _ := exec.LookPath("desktop-file-validate")
	for arbol, apps := range map[string][]string{"cmd": empaquetarApps(t), "cmd-local": empaquetarAppsOffice(t)} {
		for _, app := range apps {
			t.Run(arbol+"/"+app, func(t *testing.T) {
				t.Parallel()
				dir := filepath.Join(d.fyne, arbol, app)
				tmp := t.TempDir()
				ruta := filepath.Join(tmp, "x.desktop")
				empaquetarEntradaDeLaCLI(t, ruta, "sytue-prueba", "eu.sytue.prueba")
				if r := empaquetar(t, "integracion", "linux", dir, ruta, filepath.Join(tmp, "share")); r.Codigo != 0 {
					t.Fatalf("integracion linux falla: %s", r.Todo())
				}
				toml := guiontest.Leer(t, filepath.Join(dir, "FyneApp.toml"))
				esquema := regexp.MustCompile(`(?m)^\s*esquema\s*=\s*"([^"]+)"`).FindStringSubmatch(toml)[1]
				_, producto, _ := strings.Cut(esquema, "-")
				tabla := tablas["accionesSuite"]
				if arbol == "cmd-local" {
					tabla = tablas["accionesOffice"]
				}
				e := empaquetarLeerEntrada(t, ruta)
				p := e.grupos["Desktop Entry"]
				if e.orden[0] != "Desktop Entry" || p["Exec"] != "sytue-prueba %U" || p["StartupWMClass"] != "Sytue Prueba" ||
					p["MimeType"] != "x-scheme-handler/sytue-prueba;application/pdf;" || p["X-GNOME-UsesNotifications"] != "true" {
					t.Errorf("la entrada principal queda %v", p)
				}
				acciones := strings.FieldsFunc(p["Actions"], func(r rune) bool { return r == ';' })
				enlaces := make([]string, 0, len(acciones))
				for i, a := range acciones {
					if len(e.orden) <= i+1 || e.orden[i+1] != "Desktop Action "+a {
						t.Fatalf("la acción %q no tiene su grupo: %q", a, e.orden)
					}
					g := e.grupos[e.orden[i+1]]
					if g["Name"] == "" || g["Name"] != g["Name[en]"] || g["Name[es]"] == g["Name"] || len(g) != 3+len(catalogos) {
						t.Errorf("la acción %q no está en todos los idiomas: %v", a, g)
					}
					if g["Icon"] == "" || g["Icon"] != p["Icon"] {
						t.Errorf("la acción %q perdió el icono del lanzador", a)
					}
					enlaces = append(enlaces, strings.TrimSuffix(strings.TrimPrefix(g["Exec"], `sytue-prueba "`+esquema+":"), `"`))
				}
				if !slices.Equal(enlaces, tabla[producto]) || len(e.orden) != 1+len(acciones) {
					t.Errorf("las acciones llevan a %q, y las de la app son %q", enlaces, tabla[producto])
				}
				if producto == "demo" || esquema == "sytue-fyne-demo" {
					return
				}
				if k := p["Keywords"]; strings.Contains(k, "fyne") || strings.Count(k, ";") < 3 || !strings.HasSuffix(k, ";") {
					t.Errorf("se busca por %q", k)
				}
				for _, c := range catalogos {
					idioma := strings.TrimSuffix(filepath.Base(c), ".json")
					if k := p["Keywords["+idioma+"]"]; (k == "") != (idioma == "en") || strings.Contains(k, ", ") || strings.Contains(k, ";;") {
						t.Errorf("en %s se busca por %q", idioma, k)
					}
				}
				if validador != "" {
					if r := guiontest.Ejecutar(t, guiontest.Opciones{}, validador, ruta); r.Codigo != 0 {
						t.Errorf("desktop-file-validate: %s", r.Todo())
					}
				}
			})
		}
	}
}

// TestElBotonDerechoDelGestorDeFicherosEnLinux instala un bundle de mentira con lo que ponen
// Mail y el Hub de Office: el menú de Dolphin, el guion de Archivos en el idioma de quien
// instala, que entrega los ficheros enteros se llamen como se llamen, y la búsqueda de Plasma;
// la de GNOME solo con sudo. Al volver a instalar no se repiten y al quitar no queda nada.
//
// VISTO EN ROJO (24-12-2026) pasando `$*` en el guion, sin borrar los de antes por su marca y
// sin quitar la búsqueda.
func TestElBotonDerechoDelGestorDeFicherosEnLinux(t *testing.T) {
	t.Parallel()
	d := empaquetarDirs(t)
	tmp := t.TempDir()
	b := filepath.Join(tmp, "sytue-prueba")
	for _, a := range []struct{ dir, ejecutable, id string }{
		{"cmd/mail", "sytue-mail", "eu.sytue.mail"}, {"cmd-local/hub", "sytue-office-hub", "eu.sytue.office.hub"},
	} {
		empaquetarEjecutable(t, filepath.Join(b, "bin", a.ejecutable), "#!/bin/sh\nprintf '<%s>' \"$@\"\n")
		guiontest.Escribir(t, filepath.Join(b, "share", "pixmaps", a.id+".png"), "")
		ruta := filepath.Join(b, "share", "applications", a.id+".desktop")
		empaquetarEntradaDeLaCLI(t, ruta, a.ejecutable, a.id)
		if r := empaquetar(t, "integracion", "linux", filepath.Join(d.fyne, a.dir), ruta, filepath.Join(b, "share")); r.Codigo != 0 {
			t.Fatal(r.Todo())
		}
	}
	instalar := filepath.Join(b, "instalar.sh")
	empaquetarEjecutable(t, instalar, empaquetar(t, "instalar-sh", "Sytue Prueba").Salida)
	dobles := filepath.Join(tmp, "dobles")
	guiontest.Doble(t, dobles, "nautilus", "exit 1")
	guiontest.Doble(t, dobles, "xdg-mime", "exit 0")
	if runtime.GOOS != "linux" { // `install -D` es de GNU
		guiontest.Doble(t, dobles, "install", `mkdir -p "$(dirname "$5")" && cp "$4" "$5" && chmod "$3" "$5"`)
	}
	casa := filepath.Join(tmp, "casa")
	pre := filepath.Join(casa, ".local")
	correr := func(idioma, prefijo string, args ...string) {
		t.Helper()
		env := []string{
			"HOME=" + casa, "XDG_DATA_HOME=", "XDG_CONFIG_HOME=" + filepath.Join(casa, ".config"), "PREFIJO=" + prefijo,
			"LC_ALL=" + idioma, "SUDO_USER=", guiontest.ConPATH(dobles),
		}
		if r := guiontest.Ejecutar(t, guiontest.Opciones{Env: env}, instalar, args...); r.Codigo != 0 {
			t.Fatalf("instalar.sh %v: %s", args, r.Todo())
		}
	}
	guiones := filepath.Join(pre, "share", "nautilus", "scripts")
	suyo := filepath.Join(guiones, "Uno mío")
	guiontest.Escribir(t, suyo, "#!/bin/sh\n# eu.sytue.otra\n")
	hay := func() string {
		n := empaquetarFicheros(guiones)
		for i, f := range n {
			n[i] = filepath.Base(f)
		}
		return strings.Join(n, "|")
	}

	correr("de_DE.UTF-8", pre)
	if got := hay(); got != "Mit Sytue Mail senden|Uno mío" {
		t.Errorf("en alemán los guiones de Archivos son %q", got)
	}
	correr("es_ES.UTF-8", pre)
	if got := hay(); got != "Enviar con Sytue Mail|Uno mío" {
		t.Errorf("tras reinstalar en español los guiones de Archivos son %q", got)
	}
	carpeta := filepath.Join(tmp, "carpeta abierta")
	raros := []string{"acta final.pdf", "sytue-mail:x", "$(id) `id` \"%F\"", "dos\nlíneas", "-n"}
	for _, n := range raros {
		guiontest.Escribir(t, filepath.Join(carpeta, n), "x")
	}
	if err := os.Mkdir(filepath.Join(carpeta, "una carpeta"), 0o755); err != nil {
		t.Fatal(err)
	}
	var quiero strings.Builder
	for _, n := range raros {
		fmt.Fprintf(&quiero, "<./%s>", n)
	}
	guion := filepath.Join(guiones, "Enviar con Sytue Mail")
	r := guiontest.Ejecutar(t, guiontest.Opciones{Dir: carpeta}, guion, slices.Concat(raros, []string{"una carpeta", "no está"})...)
	if r.Codigo != 0 || r.Salida != quiero.String() {
		t.Errorf("a la app le llega %q, y se eligió %q", r.Todo(), &quiero)
	}
	if r := guiontest.Ejecutar(t, guiontest.Opciones{Dir: carpeta}, guion, "una carpeta"); r.Todo() != "" {
		t.Errorf("con solo una carpeta se abre la app: %q", r.Todo())
	}

	menu := filepath.Join(pre, "share", "kio", "servicemenus", "eu.sytue.mail.desktop")
	if fi, err := os.Stat(menu); err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Errorf("el menú de Dolphin no está o no es ejecutable: %v", err)
	}
	e := empaquetarLeerEntrada(t, menu)
	accion := e.grupos["Desktop Action "+strings.TrimSuffix(e.grupos["Desktop Entry"]["Actions"], ";")]
	if accion["Exec"] != pre+"/bin/sytue-mail %F" || accion["Icon"] != pre+"/share/pixmaps/eu.sytue.mail.png" ||
		accion["Name[es]"] != "Enviar con Sytue Mail" || e.grupos["Desktop Entry"]["MimeType"] != "application/octet-stream;" {
		t.Errorf("el menú de Dolphin queda %v", e.grupos)
	}

	// La búsqueda: la ruta es la que sirve la app.
	if s := guiontest.Leer(t, filepath.Join(d.raiz, "apps", "nucleo", "sistema", "escritorio", "buscador_linux.go")); !strings.Contains(s, `return rutaDeApp(id) + "/busqueda"`) {
		t.Error("la app ya no contesta en …/busqueda: hay que cambiar buscador_linux de empaquetar.sh")
	}
	const objeto = "/eu/sytue/office/hub/busqueda"
	kde := empaquetarLeerEntrada(t, filepath.Join(pre, "share", "krunner", "dbusplugins", "eu.sytue.office.hub.desktop")).grupos["Desktop Entry"]
	if kde["X-Plasma-DBusRunner-Service"] != "eu.sytue.office.hub" || kde["X-Plasma-DBusRunner-Path"] != objeto || kde["Name"] != "Sytue Prueba" {
		t.Errorf("KRunner pregunta en %v", kde)
	}
	const ini = "gnome-shell/search-providers/eu.sytue.office.hub.ini"
	if empaquetarExiste(filepath.Join(pre, "share", ini)) {
		t.Error("sin sudo se pone el buscador de GNOME, que ahí no lo lee")
	}
	usr := filepath.Join(tmp, "usr")
	correr("es_ES.UTF-8", usr)
	gnome := empaquetarLeerEntrada(t, filepath.Join(usr, "share", ini)).grupos["Shell Search Provider"]
	if gnome["BusName"] != "eu.sytue.office.hub" || gnome["ObjectPath"] != objeto || gnome["DesktopId"] != "eu.sytue.office.hub.desktop" || gnome["Version"] != "2" {
		t.Errorf("GNOME pregunta en %v", gnome)
	}
	correr("es_ES.UTF-8", usr, "--quitar")

	guiontest.Escribir(t, filepath.Join(pre, "share", "dbus-1", "services", "eu.sytue.mail.service"), "")
	correr("fr_FR.UTF-8", pre, "--quitar")
	if quedan := append(empaquetarFicheros(pre), empaquetarFicheros(usr)...); !slices.Equal(quedan, []string{suyo}) {
		t.Errorf("--quitar deja %q", quedan)
	}
}
