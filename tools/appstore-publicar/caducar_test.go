// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// `appstore-publicar --caducar` contra una API simulada: solo caduca la build
// pedida, nunca la última.

// apiCaducar solo lee la app y la lista de builds de la versión 3.19.3 por
// plataforma, y anota lo que se escribiría.
type apiCaducar struct {
	t       *testing.T
	bundle  string
	builds  map[string][]map[string]any
	escrito []string
}

func (a *apiCaducar) Pedir(metodo, ruta string, _ any, _ ...int) (map[string]any, error) {
	if metodo != http.MethodGet || !strings.HasPrefix(ruta, "/v1/apps/app?") {
		a.t.Fatalf("pidió %s %s", metodo, ruta)
	}
	return map[string]any{"data": map[string]any{"attributes": map[string]any{"bundleId": a.bundle, "name": "Sytue Rooms", "primaryLocale": "es-ES"}}}, nil
}

func (a *apiCaducar) Lista(ruta string) ([]map[string]any, error) {
	if !strings.Contains(ruta, "filter[preReleaseVersion.version]=3.19.3") {
		a.t.Fatalf("listó %s", ruta)
	}
	plataforma, _, _ := strings.Cut(strings.SplitN(ruta, "filter[preReleaseVersion.platform]=", 2)[1], "&")
	return a.builds[plataforma], nil
}

func (a *apiCaducar) Escribir(tipo string, attrs, _ pyjson.Objeto, id, _ string) (map[string]any, error) {
	a.escrito = append(a.escrito, tipo+" "+id+" "+texto(attrs))
	return map[string]any{}, nil
}

func buildCaducar(id, numero, estado string, caducada bool) map[string]any {
	if estado == "" {
		estado = "VALID"
	}
	return map[string]any{"id": id, "attributes": map[string]any{"version": numero, "processingState": estado, "expired": caducada}}
}

func correrCaducar(t *testing.T, builds map[string][]map[string]any, plataformas ...string) (*apiCaducar, string, *excepcion) {
	t.Helper()
	if len(plataformas) == 0 {
		plataformas = []string{"IOS", "MAC_OS"}
	}
	p, s := nuevaPrueba(t, nil)
	a := &apiCaducar{t: t, bundle: p.bundleDe("rooms"), builds: builds}
	e := atraparPrueba(func() {
		p.caducar(a, "rooms", map[string]any{"apps": map[string]any{"rooms": map[string]any{"id": "app"}}}, plataformas, "3.19.3", "95")
	})
	return a, s.out.String(), e
}

func TestCaducarSoloLaBuildPedida(t *testing.T) {
	builds := map[string][]map[string]any{}
	for _, p := range []string{"IOS", "MAC_OS"} {
		builds[p] = []map[string]any{buildCaducar(p+"-97", "97", "", false), buildCaducar(p+"-95", "95", "", false)}
	}
	a, salida, e := correrCaducar(t, builds)
	if e != nil {
		t.Fatalf("caducar falló: %s", e.repr())
	}
	esperado := []string{`builds IOS-95 {"expired": true}`, `builds MAC_OS-95 {"expired": true}`}
	if !reflect.DeepEqual(a.escrito, esperado) {
		t.Fatalf("escrituras %v, no %v", a.escrito, esperado)
	}
	if !strings.Contains(salida, "queda 97") {
		t.Fatalf("la salida no dice «queda 97»:\n%s", salida)
	}
}

func TestCaducarNoTocaLaUltimaSiNoHayRelevo(t *testing.T) {
	// Solo la 95, o una 97 que aún procesa o ya caducó: nada se escribe y es un error.
	for nombre, otras := range map[string][]map[string]any{
		"sola":     nil,
		"procesa":  {buildCaducar("x", "97", "PROCESSING", false)},
		"caducada": {buildCaducar("x", "97", "", true)},
	} {
		t.Run(nombre, func(t *testing.T) {
			a, _, e := correrCaducar(t, map[string][]map[string]any{"IOS": append(otras, buildCaducar("IOS-95", "95", "", false))}, "IOS")
			lanza(t, e, "")
			if len(a.escrito) != 0 {
				t.Fatalf("escribió %v", a.escrito)
			}
		})
	}
}

func TestCaducarUnaBuildMasViejaNoEsRelevo(t *testing.T) {
	a, _, e := correrCaducar(t, map[string][]map[string]any{"IOS": {
		buildCaducar("IOS-95", "95", "", false), buildCaducar("IOS-90", "90", "", false),
	}}, "IOS")
	lanza(t, e, "")
	if len(a.escrito) != 0 {
		t.Fatalf("escribió %v", a.escrito)
	}
}

func TestCaducarYaCaducadaOAusenteNoEscribe(t *testing.T) {
	a, salida, e := correrCaducar(t, map[string][]map[string]any{
		"IOS":    {buildCaducar("IOS-97", "97", "", false), buildCaducar("IOS-95", "95", "", true)},
		"MAC_OS": {buildCaducar("M-97", "97", "", false)},
	})
	if e != nil {
		t.Fatalf("caducar falló: %s", e.repr())
	}
	if len(a.escrito) != 0 {
		t.Fatalf("escribió %v", a.escrito)
	}
	for _, s := range []string{"ya estaba caducada", "sin build 95"} {
		if !strings.Contains(salida, s) {
			t.Fatalf("la salida no dice %q:\n%s", s, salida)
		}
	}
}

// La frase se exige ANTES de leer credenciales: sin ella, ni se construye el cliente.
func confirmarCaducar(t *testing.T, argv []string, frase *string) {
	t.Helper()
	entorno := map[string]string{
		appstore.VarEmisor: "e", appstore.VarClave: "c", appstore.VarPEM: "p",
	}
	if frase != nil {
		entorno["APPSTORE_CONFIRMAR_CADUCAR"] = *frase
	}
	p, _ := nuevaPrueba(t, entorno)
	if codigo := p.correr(argv); codigo != 2 {
		t.Fatalf("%v con frase %v: código %d; se esperaba 2 sin construir el cliente", argv, frase, codigo)
	}
}

func TestCaducarSinFraseOConOtraNoEntra(t *testing.T) {
	otra, minusculas := "CADUCAR_BUILD_97", "caducar_build_95"
	for _, frase := range []*string{nil, &otra, &minusculas} {
		confirmarCaducar(t, []string{"--caducar", "--version", "3.19.3", "--build", "95", "rooms"}, frase)
	}
}

func TestCaducarSinVersionOBuildNoEntra(t *testing.T) {
	f95, fVacia, f9x := "CADUCAR_BUILD_95", "CADUCAR_BUILD_", "CADUCAR_BUILD_9x"
	confirmarCaducar(t, []string{"--caducar", "--build", "95", "rooms"}, &f95)
	confirmarCaducar(t, []string{"--caducar", "--version", "3.19.3", "rooms"}, &fVacia)
	confirmarCaducar(t, []string{"--caducar", "--version", "3.19.3", "--build", "9x", "rooms"}, &f9x)
}
