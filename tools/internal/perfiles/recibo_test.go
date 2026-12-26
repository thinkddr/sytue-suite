// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// datosRecibo es el recibo correcto del catálogo para plataforma: un perfil
// listo por destino (los creados, los de las extensiones) con campos privados
// que no se deben volver a publicar.
func datosRecibo(cat *catalogo.Catalogo, plataforma string) []any {
	var datos []any
	for _, app := range cat.Apps {
		for _, d := range Destinos(app) {
			datos = append(datos, pyjson.O("app", app.Clave, "app_id", app.ID+d.sufijo, "platform", plataforma,
				"profile_type", tipos[plataforma], "profile_ready", true, "certificate_verified", true,
				"created", d.sufijo != "", "path", "no-publicar-perfil-cms", "otro", "no-publicar"))
		}
	}
	return datos
}

func escribirRecibo(t *testing.T, dir string, datos []any) string {
	t.Helper()
	var b strings.Builder
	for _, d := range datos {
		b.WriteString(pyjson.Debe(d, false) + "\n")
	}
	ruta := filepath.Join(dir, "recibo.jsonl")
	if err := os.WriteFile(ruta, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func comprobar(t *testing.T, ruta string, cat *catalogo.Catalogo, plataforma string, solo bool) (string, error) {
	t.Helper()
	var salida bytes.Buffer
	_, err := atrapar(func() int { ComprobarRecibo(ruta, cat, plataforma, solo, &salida); return 0 })
	return salida.String(), err
}

func TestApplePerfilesElReciboCotejaTodosLosDestinosYSoloEmiteCamposSegurosSinAPI(t *testing.T) {
	cat := catalogoFalso(t)
	for _, plataforma := range Plataformas {
		t.Run(plataforma, func(t *testing.T) {
			// ComprobarRecibo no recibe Programa: ni derechos, ni llavero, ni API.
			salida, err := comprobar(t, escribirRecibo(t, t.TempDir(), datosRecibo(cat, plataforma)), cat, plataforma, false)
			if err != nil {
				t.Fatal(err)
			}
			lineas := strings.Split(strings.TrimSuffix(salida, "\n"), "\n")
			if len(lineas) != 32 {
				t.Fatalf("se esperaban 32 líneas, hay %d", len(lineas))
			}
			if lineas[31] != `{"platform": "`+plataforma+`", "profile_count": 31, "ready_count": 31, "created_count": 16}` {
				t.Errorf("resumen %s", lineas[31])
			}
			var primera map[string]any
			if err := json.Unmarshal([]byte(lineas[0]), &primera); err != nil {
				t.Fatal(err)
			}
			claves := make([]string, 0, len(primera))
			for k := range primera {
				claves = append(claves, k)
			}
			slices.Sort(claves)
			if !slices.Equal(claves, []string{"app", "app_id", "certificate_verified", "created", "platform", "profile_ready", "profile_type"}) {
				t.Errorf("campos de la primera línea %q", claves)
			}
			if strings.Contains(salida, "no-publicar") {
				t.Error("el recibo publica campos privados")
			}
		})
	}
}

func TestApplePerfilesElReciboRechazaAusenciasDuplicadosIdentidadTipoCertificadoYBooleanosAmbiguos(t *testing.T) {
	cat := catalogoFalso(t)
	originales := datosRecibo(cat, "ios")
	resto := originales[1:]
	casos := map[string][]any{
		"incompleto": originales[:len(originales)-1],
		"duplicado":  append(slices.Clone(originales[:len(originales)-1]), originales[0]),
		"demasiados": append(slices.Clone(originales), originales[0]),
		"objeto":     append([]any{nil}, resto...),
	}
	for campo, valores := range map[string][]any{
		"profile_ready":        {false, nil, json.Number("1"), "true"},
		"certificate_verified": {false, nil, json.Number("1"), "true"},
		"created":              {nil, json.Number("0"), "false"},
		"app":                  {"drive"}, "app_id": {"ajeno"}, "platform": {"developerid"},
		"profile_type": {"MAC_APP_DIRECT"},
	} {
		for _, v := range valores {
			casos[campo+"="+jtexto(t, v)] = append([]any{originales[0].(pyjson.Objeto).Con(campo, v)}, resto...)
		}
	}
	if len(casos) != 19 {
		t.Errorf("se esperaban 19 casos, hay %d", len(casos))
	}
	for nombre, datos := range casos {
		t.Run(nombre, func(t *testing.T) {
			salida, err := comprobar(t, escribirRecibo(t, t.TempDir(), datos), cat, "ios", false)
			exigirExcepcion(t, nombre, err, capacidades.ErrValor, "")
			if salida != "" {
				t.Errorf("publicó %q", salida)
			}
		})
	}
}

func TestApplePerfilesFileProviderEsObligatorioSoloEnAppsQueLoDeclaran(t *testing.T) {
	cat := catalogoFalso(t)
	var archivos []string
	var sin []any
	for _, d := range datosRecibo(cat, "ios") {
		if id, _ := d.(pyjson.Objeto).Valor("app_id"); strings.HasSuffix(id.(string), ".archivos") {
			archivos = append(archivos, id.(string))
		} else {
			sin = append(sin, d)
		}
	}
	if !slices.Equal(archivos, []string{"eu.sytue.drive.archivos"}) {
		t.Errorf("destinos .archivos %q", archivos)
	}
	_, err := comprobar(t, escribirRecibo(t, t.TempDir(), sin), cat, "ios", false)
	exigirExcepcion(t, "recibo sin FileProvider", err, capacidades.ErrValor, "incompleto")
}

func TestApplePerfilesElReciboSoloExistentesExige31PerfilesNoCreadosPorPlataforma(t *testing.T) {
	cat := catalogoFalso(t)
	for _, plataforma := range Plataformas {
		t.Run(plataforma, func(t *testing.T) {
			datos := datosRecibo(cat, plataforma)
			for i, d := range datos {
				datos[i] = d.(pyjson.Objeto).Con("created", false)
			}
			dir := t.TempDir()
			salida, err := comprobar(t, escribirRecibo(t, dir, datos), cat, plataforma, true)
			lineas := strings.Split(strings.TrimSuffix(salida, "\n"), "\n")
			if err != nil || lineas[len(lineas)-1] != `{"platform": "`+plataforma+`", "profile_count": 31, "ready_count": 31, "created_count": 0}` {
				t.Errorf("recibo correcto: %v %s", err, lineas[len(lineas)-1])
			}
			datos[len(datos)-1] = datos[len(datos)-1].(pyjson.Objeto).Con("created", true)
			salida, err = comprobar(t, escribirRecibo(t, dir, datos), cat, plataforma, true)
			exigirExcepcion(t, "un perfil creado", err, capacidades.ErrValor, "perfil creado")
			if salida != "" {
				t.Errorf("publicó %q", salida)
			}
		})
	}
}
