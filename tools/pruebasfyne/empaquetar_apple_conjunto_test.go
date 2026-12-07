// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pruebasfyne

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// --- 14. Sytue One: en las tiendas de Apple el Hub lleva dentro a las demás.
//
// `conjunto_apple` de cmd/hub (y cmd/mail) dice qué apps van dentro como secciones solo
// en las tiendas de Apple. Android, el .dmg notarizado, Linux y Windows no cambian: ahí
// siguen las quince sueltas.

// empaquetarRepo lee un fichero del repositorio o falla.
func empaquetarRepo(t *testing.T, partes ...string) string {
	t.Helper()
	b, err := os.ReadFile(empaquetarUnir(append([]string{empaquetarDirs(t).raiz}, partes...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// empaquetarProductoDe es la clave de producto de una app: su esquema sin `sytue-`.
func empaquetarProductoDe(t *testing.T, app string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^\s*esquema\s*=\s*"sytue-([a-z]+)"`).FindStringSubmatch(
		empaquetarRepo(t, "apps/fyne/cmd", app, "FyneApp.toml"))
	if m == nil {
		t.Fatalf("cmd/%s/FyneApp.toml sin esquema sytue-…", app)
	}
	return m[1]
}

func TestEmpaquetarSytueOneNombreYEtiquetas(t *testing.T) {
	for app, quiere := range map[string]string{"hub": "Sytue One", "mail": "Sytue Mail", "docus": "Sytue Docus", "calendar": "Sytue Calendar"} {
		if r := empaquetar(t, "nombre-apple", app); r.Codigo != 0 || r.Texto() != quiere {
			t.Errorf("nombre-apple %s = %q (código %d), quiero %q", app, r.Texto(), r.Codigo, quiere)
		}
	}
	for app, quiere := range map[string]string{"hub": "goolm,conjunto", "mail": "goolm,conjunto", "calendar": "goolm", "rooms": "goolm"} {
		if r := empaquetar(t, "etiquetas-apple", app); r.Codigo != 0 || r.Texto() != quiere {
			t.Errorf("etiquetas-apple %s = %q (código %d), quiero %q", app, r.Texto(), r.Codigo, quiere)
		}
	}
	// El nombre de Android y del .dmg no cambia: el Name del FyneApp.toml sigue siendo el Hub.
	if !regexp.MustCompile(`(?m)^\s*Name\s*=\s*"Sytue Hub"`).MatchString(empaquetarRepo(t, "apps/fyne/cmd/hub/FyneApp.toml")) {
		t.Error("cmd/hub/FyneApp.toml ya no se llama «Sytue Hub» fuera de Apple")
	}
}

func TestEmpaquetarSytueOnePlistDeTienda(t *testing.T) {
	r := empaquetar(t, "plist-tienda", "hub", "ios")
	if r.Codigo != 0 {
		t.Fatalf("plist-tienda hub ios: %d\n%s", r.Codigo, r.Todo())
	}
	plist := r.Salida
	dentro := empaquetarConjuntoApple(empaquetarRepo(t, "apps/fyne/cmd/hub/FyneApp.toml"))
	if len(dentro) != 9 {
		t.Fatalf("hub lleva %d apps dentro, quiero 9: %v", len(dentro), dentro)
	}
	for _, app := range append([]string{"hub"}, dentro...) {
		if esquema := "sytue-" + empaquetarProductoDe(t, app); !strings.Contains(plist, esquema) {
			t.Errorf("el plist de Sytue One no declara el esquema %s (de %s)", esquema, app)
		}
	}
	for _, k := range []string{"NSFaceIDUsageDescription", "NSPhotoLibraryUsageDescription", "NSPhotoLibraryAddUsageDescription", "eu.sytue.one.refresco"} {
		if !strings.Contains(plist, k) {
			t.Errorf("el plist de Sytue One no lleva %s", k)
		}
	}
	// Ni llamadas ni el refresco de cada sección: un solo binario, una sola tarea.
	for _, k := range []string{"NSMicrophoneUsageDescription", "NSCameraUsageDescription", "eu.sytue.docus.refresco", "eu.sytue.notes.refresco"} {
		if strings.Contains(plist, k) {
			t.Errorf("el plist de Sytue One lleva %s", k)
		}
	}
	if r := empaquetar(t, "plist-tienda", "docus", "ios"); r.Codigo == 0 || !strings.Contains(r.Todo(), "hub") {
		t.Errorf("plist-tienda docus debería negarse y nombrar hub: %d\n%s", r.Codigo, r.Todo())
	}
}

func TestEmpaquetarSytueOneNoEmpaquetaSeccionesSueltas(t *testing.T) {
	for _, plataforma := range []string{"ios", "iossimulator", "macappstore"} {
		for _, app := range []string{"docus", "photos"} {
			r := empaquetar(t, plataforma, app)
			if r.Codigo == 0 || !strings.Contains(r.Todo(), "empaqueta hub") {
				t.Errorf("%s %s debería negarse y mandar a hub: %d\n%s", plataforma, app, r.Codigo, r.Todo())
			}
		}
		if r := empaquetar(t, plataforma, "contacts"); r.Codigo == 0 || !strings.Contains(r.Todo(), "empaqueta mail") {
			t.Errorf("%s contacts debería negarse y mandar a mail: %d\n%s", plataforma, r.Codigo, r.Todo())
		}
	}
	// Fuera de Apple las secciones siguen siendo apps: la lista de publicables lo dice.
	r := empaquetar(t, "publicables", "ios")
	if r.Codigo != 0 {
		t.Fatalf("publicables ios: %d\n%s", r.Codigo, r.Todo())
	}
	quiero := make([]string, 0, len(empaquetarAppsApple))
	for _, app := range empaquetarAppsApple {
		quiero = append(quiero, "sytue-"+app+"-ios.ipa")
	}
	if got := strings.Fields(r.Texto()); !slices.Equal(got, quiero) {
		t.Errorf("publicables ios = %v, quiero %v", got, quiero)
	}
}

// TestXcodeSytueOneWidgetsDeSecciones comprueba desde Linux lo que la extensión de
// WidgetKit de Sytue One lee de su Info.plist y de sus indicadores de compilación.
func TestXcodeSytueOneWidgetsDeSecciones(t *testing.T) {
	swift := empaquetarRepo(t, "apps/fyne/xcode/widgets/Widgets.swift")
	pbx := empaquetarRepo(t, "apps/fyne/xcode/Sytue.xcodeproj/project.pbxproj")
	generar := empaquetarRepo(t, "apps/fyne/xcode/generar.py")

	// Las secciones que conoce generar.py son los enum SytueSection… de Widgets.swift.
	m := regexp.MustCompile(`SECCIONES_WIDGET = \(([^)]*)\)`).FindStringSubmatch(generar)
	if m == nil {
		t.Fatal("generar.py sin SECCIONES_WIDGET")
	}
	conocidas := regexp.MustCompile(`"([a-z]+)"`).FindAllStringSubmatch(m[1], -1)
	for _, c := range conocidas {
		if !regexp.MustCompile(`enum SytueSection\w+: SytueWidgetSection \{ static let product = "` + c[1] + `" \}`).MatchString(swift) {
			t.Errorf("Widgets.swift no tiene la sección %q de generar.py", c[1])
		}
	}

	for host, lista := range map[string]string{"hub": "eu.sytue.one", "mail": "eu.sytue.mail"} {
		dentro := empaquetarConjuntoApple(empaquetarRepo(t, "apps/fyne/cmd", host, "FyneApp.toml"))
		var quiero []string
		for _, app := range dentro {
			quiero = append(quiero, empaquetarProductoDe(t, app))
		}
		info := empaquetarRepo(t, "apps/fyne/xcode", host, "widgets-conjunto/Info.plist")
		_, secciones, ok := strings.Cut(info, "<key>SytueWidgetSecciones</key>")
		if !ok {
			t.Errorf("%s/widgets-conjunto/Info.plist sin SytueWidgetSecciones", host)
			continue
		}
		var got []string
		for _, p := range regexp.MustCompile(`<key>product</key>\s*<string>([a-z]+)</string>`).FindAllStringSubmatch(secciones, -1) {
			got = append(got, p[1])
		}
		if !slices.Equal(got, quiero) {
			t.Errorf("%s: SytueWidgetSecciones = %v, quiero %v (conjunto_apple)", host, got, quiero)
		}
		if len(got) > 10 {
			t.Errorf("%s: %d secciones; un WidgetBundle anidado admite 10", host, len(got))
		}
		// Los kind de WidgetKit: <bundle>.widgets.<producto>[.<acción>], sin repetir.
		vistos := map[string]bool{lista + ".widgets": true}
		for _, p := range got {
			if k := lista + ".widgets." + p; vistos[k] {
				t.Errorf("%s: kind repetido %s", host, k)
			} else {
				vistos[k] = true
			}
			bandera := "SYTUE_WIDGET_SECCION_" + strings.ToUpper(p)
			if !strings.Contains(pbx, bandera) {
				t.Errorf("project.pbxproj no compila la sección %s de %s (%s)", p, host, bandera)
			}
		}
	}

	// Cada indicador del proyecto tiene su rama en Widgets.swift.
	for _, b := range regexp.MustCompile(`SYTUE_WIDGET_SECCION_[A-Z_]+`).FindAllString(pbx, -1) {
		if !regexp.MustCompile(`#(?:else)?if ` + b + `\b`).MatchString(swift) {
			t.Errorf("Widgets.swift no tiene #if/#elseif para %s", b)
		}
	}
}

// TestEmpaquetarSytueOneNoEnlazaLlamadas es la guarda del binario de Sytue One: con las
// etiquetas de la tienda (`goolm,tienda,conjunto`) el Hub no puede arrastrar Rooms, Cast,
// Mail, Calendar ni nada de las llamadas (LiveKit, pion). Si lo hiciera, la app pediría
// micrófono, cámara y `network.server` que App Review nos preguntaría por qué.
func TestEmpaquetarSytueOneNoEnlazaLlamadas(t *testing.T) {
	d := empaquetarDirs(t)
	const modulo = "git.sytue.eu/sytue/one/"
	prohibidos := []string{
		modulo + "apps/fyne/apps/rooms",
		modulo + "apps/fyne/apps/cast",
		modulo + "apps/fyne/apps/mail",
		modulo + "apps/fyne/calendario",
		modulo + "apps/fyne/llamada",
	}
	// La guarda no vale nada si lo prohibido ya no existe: entonces nunca fallaría.
	for _, p := range prohibidos {
		if _, err := os.Stat(empaquetarUnir(d.raiz, strings.TrimPrefix(p, modulo))); err != nil {
			t.Fatalf("%s no existe: actualiza la guarda (%v)", p, err)
		}
	}
	for _, so := range []string{"ios", "darwin"} {
		r := guiontest.Ejecutar(t, guiontest.Opciones{
			Dir: d.fyne,
			Env: []string{"GOFLAGS=-mod=mod", "GOOS=" + so, "GOARCH=arm64", "CGO_ENABLED=1"},
		}, "go", "list", "-deps", "-tags", "goolm,tienda,conjunto", "./cmd/hub")
		if r.Codigo != 0 {
			t.Fatalf("go list (%s): %d\n%s", so, r.Codigo, r.Error)
		}
		deps := strings.Fields(r.Salida)
		for _, imprescindible := range []string{modulo + "apps/fyne/cmd/hub", modulo + "apps/fyne/conjunto"} {
			if !slices.Contains(deps, imprescindible) {
				t.Errorf("%s: Sytue One no enlaza %s; ¿se compila sin la etiqueta conjunto?", so, imprescindible)
			}
		}
		for _, dep := range deps {
			for _, p := range prohibidos {
				if dep == p || strings.HasPrefix(dep, p+"/") {
					t.Errorf("%s: Sytue One enlaza %s", so, dep)
				}
			}
			if strings.HasPrefix(dep, "github.com/livekit/") || strings.HasPrefix(dep, "github.com/pion/") {
				t.Errorf("%s: Sytue One enlaza %s (llamadas)", so, dep)
			}
		}
	}
}
