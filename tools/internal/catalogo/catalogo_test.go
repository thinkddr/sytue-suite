// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package catalogo

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// arbol monta un repositorio mínimo con las apps dadas (clave → cuerpo de [Development]).
func arbol(t *testing.T, apps map[string]string) string {
	t.Helper()
	raiz := t.TempDir()
	escribir(t, raiz, "go.mod", "// cabecera\nmodule "+Modulo+"\n\ngo 1.27\n")
	for clave, desarrollo := range apps {
		escribir(t, raiz, "apps/fyne/cmd/"+clave+"/FyneApp.toml",
			"[Details]\n  Name = \"Sytue "+clave+"\"\n  ID = \"eu.sytue."+clave+"\"\n  Icon = \"Icon.png\"\n\n[Development]\n"+desarrollo)
	}
	return raiz
}

func escribir(t *testing.T, raiz, ruta, contenido string) {
	t.Helper()
	completa := filepath.Join(raiz, ruta)
	if err := os.MkdirAll(filepath.Dir(completa), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(completa, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCargarLeeLosMetadatosYElConjunto(t *testing.T) {
	raiz := arbol(t, map[string]string{
		"hub":   "  esquema = \"sytue-one\"\n  widget_acciones = \"open\"\n  conjunto_apple = \"docus, drive\"\n",
		"docus": "  esquema = \"sytue-docs\"\n  widget_acciones = \"open,create,search\"\n  extensiones = \"docx\"\n  ficheros = \"si\"\n",
		"drive": "  # archivos = \"no\" en un comentario no cuenta\n  esquema = \"sytue-drive\"\n  archivos = \"si\"\n",
		"demo":  "  esquema = \"sytue-fyne-demo\"\n",
	})
	if err := os.MkdirAll(filepath.Join(raiz, "apps", "fyne", "cmd", "sin-toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := Cargar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Claves(); !reflect.DeepEqual(got, []string{"docus", "drive", "hub"}) {
		t.Fatalf("claves %v: ni la demo ni un directorio sin FyneApp.toml", got)
	}
	hub, docus, drive := c.App("hub"), c.App("docus"), c.App("drive")
	if hub.Marca != "one" || !reflect.DeepEqual(hub.Conjunto, []string{"docus", "drive"}) || hub.ContenidaEn != "" {
		t.Errorf("hub %+v", hub)
	}
	if docus.ContenidaEn != "hub" || drive.ContenidaEn != "hub" {
		t.Errorf("contenidas en: %q %q", docus.ContenidaEn, drive.ContenidaEn)
	}
	if !reflect.DeepEqual(docus.WidgetAcciones, []string{"open", "create"}) || !docus.Ficheros || docus.Extensiones != "docx" {
		t.Errorf("docus %+v: «search» se ignora", docus)
	}
	if !drive.Archivos || drive.ConWidget() {
		t.Errorf("drive %+v", drive)
	}
	if got := c.Secciones(hub); len(got) != 2 || got[0] != docus || got[1] != drive {
		t.Errorf("secciones %v", got)
	}
	if s, err := c.SeccionesConWidget(hub); err != nil || len(s) != 1 || s[0] != docus {
		t.Errorf("secciones con widget %v %v", s, err)
	}
	if got, err := c.IndicadoresWidgets(docus, false); err != nil || got != "$(inherited) SYTUE_WIDGET_ACTION_CREATE" {
		t.Errorf("indicadores de docus %q %v", got, err)
	}
	if got, err := c.IndicadoresWidgets(hub, false); err != nil || got != "$(inherited) " {
		t.Errorf("indicadores de hub %q %v", got, err)
	}
	quiero := "$(inherited) SYTUE_WIDGET_CONJUNTO SYTUE_WIDGET_SECCION_DOCS SYTUE_WIDGET_SECCION_DOCS_ACCION"
	if got, err := c.IndicadoresWidgets(hub, true); err != nil || got != quiero {
		t.Errorf("indicadores del conjunto %q %v", got, err)
	}
}

func TestCargarRechazaLoQueGenerarPyRechazaba(t *testing.T) {
	for nombre, caso := range map[string]struct {
		apps  map[string]string
		error string
	}{
		"sin esquema": {map[string]string{"a": ""}, "apps/fyne/cmd/a/FyneApp.toml no declara Name, ID, Icon o esquema"},
		"esquema vacío": {
			map[string]string{"a": "esquema = \"sytue-\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml no declara Name, ID, Icon o esquema",
		},
		"acción ajena": {
			map[string]string{"a": "esquema = \"sytue-rooms\"\nwidget_acciones = \"open,create\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml declara acciones de widget no admitidas",
		},
		"sin open": {
			map[string]string{"a": "esquema = \"sytue-mail\"\nwidget_acciones = \"compose\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml declara acciones de widget no admitidas",
		},
		"solo search": {
			map[string]string{"a": "esquema = \"sytue-mail\"\nwidget_acciones = \"search\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml declara acciones de widget no admitidas",
		},
		"repetida": {
			map[string]string{"a": "esquema = \"sytue-mail\"\nwidget_acciones = \"open,open\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml declara acciones de widget no admitidas",
		},
		"con espacio": {
			map[string]string{"a": "esquema = \"sytue-mail\"\nwidget_acciones = \"open, compose\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml declara acciones de widget no admitidas",
		},
		"dentro de sí misma": {
			map[string]string{"a": "esquema = \"sytue-a\"\nconjunto_apple = \"a\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml: «a» no puede ir dentro (conjunto_apple)",
		},
		"inexistente": {
			map[string]string{"a": "esquema = \"sytue-a\"\nconjunto_apple = \"x\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml: «x» no puede ir dentro (conjunto_apple)",
		},
		"repetida en el conjunto": {
			map[string]string{"a": "esquema = \"sytue-a\"\nconjunto_apple = \"b,b\"\n", "b": "esquema = \"sytue-b\"\n"},
			"apps/fyne/cmd/a/FyneApp.toml: «b» no puede ir dentro (conjunto_apple)",
		},
		"en dos anfitriones": {
			map[string]string{
				"a": "esquema = \"sytue-a\"\nconjunto_apple = \"c\"\n",
				"b": "esquema = \"sytue-b\"\nconjunto_apple = \"c\"\n", "c": "esquema = \"sytue-c\"\n",
			},
			"apps/fyne/cmd/b/FyneApp.toml: «c» no puede ir dentro (conjunto_apple)",
		},
		"anfitrión dentro": {
			map[string]string{
				"a": "esquema = \"sytue-a\"\nconjunto_apple = \"b\"\n",
				"b": "esquema = \"sytue-b\"\nconjunto_apple = \"c\"\n", "c": "esquema = \"sytue-c\"\n",
			},
			"apps/fyne/cmd/a/FyneApp.toml: «b» no puede ir dentro (conjunto_apple)",
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Cargar(arbol(t, caso.apps)); err == nil || err.Error() != caso.error {
				t.Fatalf("error %v; quiero %q", err, caso.error)
			}
		})
	}
}

func TestSeccionesConWidgetExigeTipoYTope(t *testing.T) {
	c, err := Cargar(arbol(t, map[string]string{
		"hub":   "esquema = \"sytue-one\"\nconjunto_apple = \"rooms\"\n",
		"rooms": "esquema = \"sytue-rooms\"\nwidget_acciones = \"open\"\n",
		"mail":  "esquema = \"sytue-mail\"\nconjunto_apple = \"notes\"\n",
		"notes": "esquema = \"sytue-notes\"\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.SeccionesConWidget(c.App("hub")); err == nil ||
		err.Error() != "hub: la sección rooms (rooms) no tiene tipo en Widgets.swift (SeccionesWidget de tools/internal/catalogo)" {
		t.Errorf("sección sin tipo: %v", err)
	}
	if _, err := c.IndicadoresWidgets(c.App("mail"), true); err == nil ||
		err.Error() != "mail: la extensión de un conjunto lleva de 1 a 10 secciones con widget" {
		t.Errorf("conjunto sin secciones con widget: %v", err)
	}
}

func TestInterruptoresDelXcconfigYDelEntorno(t *testing.T) {
	raiz := arbol(t, nil)
	xcconfig := func(texto string) { escribir(t, raiz, "apps/fyne/xcode/Sytue.xcconfig", texto) }
	t.Setenv("SYTUE_WIDGETS_APPLE", "")
	t.Setenv("SYTUE_DESPERTAR_APPLE", "")
	xcconfig("// nada\n")
	if v, err := WidgetsApple(raiz); err != nil || v {
		t.Errorf("sin declarar es NO: %v %v", v, err)
	}
	xcconfig("SYTUE_WIDGETS_APPLE = YES\nSYTUE_DESPERTAR_APPLE = NO\n")
	if v, err := WidgetsApple(raiz); err != nil || !v {
		t.Errorf("YES: %v %v", v, err)
	}
	if v, err := DespertarApple(raiz); err != nil || v {
		t.Errorf("despertar NO: %v %v", v, err)
	}
	t.Setenv("SYTUE_DESPERTAR_APPLE", "1")
	if v, err := DespertarApple(raiz); err != nil || !v {
		t.Errorf("el entorno manda: %v %v", v, err)
	}
	t.Setenv("SYTUE_WIDGETS_APPLE", "0")
	t.Setenv("SYTUE_DESPERTAR_APPLE", "quizá")
	if v, err := DespertarApple(raiz); err != nil || v {
		t.Errorf("sin widgets no hay despertar, ni se mira su valor: %v %v", v, err)
	}
	if e, err := EntornoEmpaquetar(raiz); err != nil || !reflect.DeepEqual(e, []string{"SYTUE_WIDGETS_APPLE=0"}) {
		t.Errorf("entorno %v %v", e, err)
	}
	t.Setenv("SYTUE_WIDGETS_APPLE", "si")
	if _, err := WidgetsApple(raiz); err == nil || err.Error() != "SYTUE_WIDGETS_APPLE vale «si»: solo YES/NO (o 1/0 en el entorno)" {
		t.Errorf("valor inválido: %v", err)
	}
	t.Setenv("SYTUE_WIDGETS_APPLE", "")
	xcconfig("SYTUE_WIDGETS_APPLE = YES\nSYTUE_WIDGETS_APPLE = NO\n")
	if _, err := WidgetsApple(raiz); err == nil || err.Error() != "Sytue.xcconfig declara SYTUE_WIDGETS_APPLE más de una vez" {
		t.Errorf("repetido: %v", err)
	}
}

func TestGrupoWidgetsYDerechos(t *testing.T) {
	raiz := arbol(t, nil)
	escribir(t, raiz, "apps/nucleo/ajustes/grupo_apple.go", "package ajustes\n\nconst GrupoContenedorSuite = \"group.eu.sytue.suite\"\n")
	grupo, err := GrupoWidgets(raiz)
	if err != nil || grupo != "group.eu.sytue.suite" {
		t.Fatalf("grupo %q %v", grupo, err)
	}
	a := &App{ID: "eu.sytue.rooms"}
	ios := DerechosWidgets(a, "ios", grupo)
	for _, quiero := range []string{
		"<key>application-identifier</key>\n\t<string>VHC5QW7BZ3.eu.sytue.rooms.widgets</string>",
		"<key>com.apple.developer.default-data-protection</key>\n\t<string>NSFileProtectionComplete</string>",
		"<array>\n\t\t<string>group.eu.sytue.suite</string>\n\t</array>",
	} {
		if !strings.Contains(ios, quiero) {
			t.Errorf("derechos de iOS sin %q:\n%s", quiero, ios)
		}
	}
	if mac := DerechosWidgets(a, "macos", grupo); !strings.Contains(mac, "<key>com.apple.security.app-sandbox</key>\n\t<true/>") ||
		strings.Contains(mac, "default-data-protection") {
		t.Errorf("derechos de macOS:\n%s", mac)
	}
	escribir(t, raiz, "apps/nucleo/ajustes/grupo_apple.go", "const GrupoContenedorSuite = \"group.a\"\nconst GrupoContenedorSuite = \"group.b\"\n")
	if _, err := GrupoWidgets(raiz); err == nil {
		t.Error("dos grupos no es un error")
	}
}

func TestBuscarRaizSaltaLosModulosAnidados(t *testing.T) {
	raiz := arbol(t, nil)
	escribir(t, raiz, "apps/fyne/go.mod", "module "+Modulo+"/apps/fyne\n")
	dentro := filepath.Join(raiz, "apps", "fyne", "cmd")
	if err := os.MkdirAll(dentro, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := BuscarRaiz(dentro); err != nil || got != raiz {
		t.Fatalf("BuscarRaiz = %q %v; quiero %q", got, err, raiz)
	}
}

// El árbol de verdad: las quince apps, Sytue One con sus nueve secciones y Mail con Contactos.
func TestElCatalogoDelArbol(t *testing.T) {
	raiz, err := BuscarRaiz(".")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Cargar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Apps) != 15 {
		t.Fatalf("%d apps: son quince", len(c.Apps))
	}
	if c.App("contacts").ContenidaEn != "mail" || c.App("docus").ContenidaEn != "hub" || c.App("rooms").ContenidaEn != "" {
		t.Error("los conjuntos de Apple no son los de los FyneApp.toml")
	}
	for _, host := range []string{"hub", "mail"} {
		if _, err := c.IndicadoresWidgets(c.App(host), true); err != nil {
			t.Error(err)
		}
	}
}
