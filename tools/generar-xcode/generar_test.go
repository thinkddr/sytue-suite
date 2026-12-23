// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

func TestLineasPythonEsSplitlines(t *testing.T) {
	casos := map[string][]string{
		"a\nb\r\nc\rd\ve\ff\x1cg\u0085h\u2028i\n": {"a", "b", "c", "d", "e", "f", "g", "h", "i"},
		"":           nil,
		"\n":         {""},
		"x":          {"x"},
		"a\r\n\r\nb": {"a", "", "b"},
		"\r":         {""},
	}
	for s, quiero := range casos {
		if got := lineasPython(s); !reflect.DeepEqual(got, quiero) {
			t.Errorf("lineasPython(%q) = %q, quiero %q", s, got, quiero)
		}
	}
	if got := recortarPython(" \x1f\u00a0\u3000x\x1c\t "); got != "x" {
		t.Errorf("recortarPython = %q", got)
	}
}

func TestIdiomaDe(t *testing.T) {
	claves := []string{"widgets.open", "widgets.updatedAgo"}
	mensajes := map[string]any{
		"widgets.open":         "Abrir «ñ» \"ya\"",
		"widgets.updatedAgo":   "Actualizado {time}",
		"notifications.unread": map[string]any{"one": "{count} sin leer", "other": "{count} sin leer & más"},
	}
	i, err := idiomaDe("es.json", mensajes, claves)
	if err != nil {
		t.Fatal(err)
	}
	if i.nombre != "es" {
		t.Errorf("nombre %q", i.nombre)
	}
	if quiero := "\"widgets.open\" = \"Abrir «ñ» \\\"ya\\\"\";\n\"widgets.updatedAgo\" = \"Actualizado %@\";\n"; i.cadenas != quiero {
		t.Errorf("cadenas %q, quiero %q", i.cadenas, quiero)
	}
	plurales, err := plist.Dict([]byte(i.plurales))
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{"notifications.unread": map[string]any{"NSStringLocalizedFormatKey": "%#@value@", "value": map[string]any{
		"NSStringFormatSpecTypeKey": "NSStringPluralRuleType", "NSStringFormatValueTypeKey": "lld",
		"one": "%lld sin leer", "other": "%lld sin leer & más",
	}}}
	if !reflect.DeepEqual(plurales, quiero) {
		t.Errorf("plurales %v", plurales)
	}

	errores := map[string]func(m map[string]any){
		"i18n/locales/es.json no traduce widgets.open":                                 func(m map[string]any) { delete(m, "widgets.open") },
		"i18n/locales/es.json no traduce widgets.updatedAgo":                           func(m map[string]any) { m["widgets.updatedAgo"] = "" },
		"i18n/locales/es.json: widgets.open no es un texto fijo con el hueco que toca": func(m map[string]any) { m["widgets.open"] = "100 %" },
		"i18n/locales/es.json: widgets.updatedAgo no es un texto fijo con el hueco que toca": func(m map[string]any) {
			m["widgets.updatedAgo"] = "Actualizado"
		},
		"i18n/locales/es.json no traduce notifications.unread": func(m map[string]any) {
			m["notifications.unread"] = map[string]any{"one": "x"}
		},
	}
	for mensaje, estropear := range errores {
		m := map[string]any{}
		for k, v := range mensajes {
			m[k] = v
		}
		estropear(m)
		if _, err := idiomaDe("es.json", m, claves); err == nil || err.Error() != mensaje {
			t.Errorf("error %v, quiero %q", err, mensaje)
		}
	}
}

func TestDatosRecogidos(t *testing.T) {
	const cabecera = "¿Recoge datos esta app? SÍ\n¿Se usan para seguimiento (tracking)? NO, ninguno\n\n" +
		"Tipo de dato | Finalidad | Vinculado a la identidad | Seguimiento | Sale de (Play)\n"
	raiz := t.TempDir()
	ruta := filepath.Join(raiz, "apps", "fyne", "appstore", "x", "privacidad.txt")
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		t.Fatal(err)
	}
	escribir := func(texto string) {
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	escribir(cabecera + "User Content: Audio Data | App Functionality | No | No | PSL_AUDIO\r\n" +
		"  Contact Info: Name|App Functionality|Sí|No|PSL_NAME  \n")
	datos, err := datosRecogidos(raiz, "x")
	if err != nil {
		t.Fatal(err)
	}
	quiero := []any{
		map[string]any{
			"NSPrivacyCollectedDataType": "NSPrivacyCollectedDataTypeAudioData", "NSPrivacyCollectedDataTypeLinked": false,
			"NSPrivacyCollectedDataTypeTracking": false, "NSPrivacyCollectedDataTypePurposes": []any{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
		map[string]any{
			"NSPrivacyCollectedDataType": "NSPrivacyCollectedDataTypeName", "NSPrivacyCollectedDataTypeLinked": true,
			"NSPrivacyCollectedDataTypeTracking": false, "NSPrivacyCollectedDataTypePurposes": []any{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
	}
	if !reflect.DeepEqual(datos, quiero) {
		t.Errorf("datos %v", datos)
	}

	malos := map[string]string{
		"¿Se usan para seguimiento (tracking)? SÍ\n": ": el manifiesto solo sabe de apps sin seguimiento",
		cabecera: " no declara ningún dato",
		cabecera + "Health: Fitness | App Functionality | Sí | No | X\n":       ": «Health: Fitness | App Functionality | Sí | No | X» no tiene equivalente en el manifiesto de privacidad",
		cabecera + "Contact Info: Name | Analytics | Sí | No | X\n":            "no tiene equivalente",
		cabecera + "Contact Info: Name | App Functionality | Quizá | No | X\n": "no tiene equivalente",
		cabecera + "Contact Info: Name | App Functionality | Sí | Sí | X\n":    "no tiene equivalente",
	}
	for texto, mensaje := range malos {
		escribir(texto)
		if _, err := datosRecogidos(raiz, "x"); err == nil || !strings.HasPrefix(err.Error(), ruta) || !strings.Contains(err.Error(), mensaje) {
			t.Errorf("%q: error %v, quiero %q", texto, err, mensaje)
		}
	}
}
