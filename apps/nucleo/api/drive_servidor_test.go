// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// «Lo que sigue en el servidor» (ADR 0091, D7): la ruta y la forma que da el servicio,
// los shares de cada entrada para revocarlos, y que por la fachada de los datos
// privados no sale nada.
//
// VISTO EN ROJO (2026-12-14): con la ruta escrita a mano como «/private-storage/server-item»
// el servicio de prueba contestaba 404; con la etiqueta de EnBoveda como «enBoveda», el
// fichero capturado llegaba como no capturado.
func TestServerItemsLeeLoQueSigueEnElServidor(t *testing.T) {
	llamadas := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/private-storage/server-items" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `{"items":[
			{"id":"c1","kind":"folder","name":"Proyecto","path":"/Proyecto","shared":true,
			 "shares":[{"id":"s1","kind":"user","permission":"write","subject":"bob"},{"id":"s2","kind":"link","permission":"read"}],
			 "en_boveda":false,"cambiado":false},
			{"id":"f1","kind":"file","name":"acta.txt","path":"","shared":false,"shares":[],"en_boveda":true,"cambiado":true}]}`)
	}))
	t.Cleanup(srv.Close)
	original := NewDrive(srv.URL, &sesionFalsa{tokens: []string{"tok"}}, nil)

	items, err := original.ServerItems(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("entradas = %+v", items)
	}
	carpeta, acta := items[0], items[1]
	if carpeta.Clase() != DriveFolder || carpeta.Path != "/Proyecto" || !carpeta.Shared || carpeta.EnBoveda || carpeta.Cambiado {
		t.Errorf("la carpeta compartida = %+v", carpeta)
	}
	if len(carpeta.Shares) != 2 || carpeta.Shares[0].ID != "s1" || carpeta.Shares[0].Subject != "bob" || carpeta.Shares[0].Permission != "write" || carpeta.Shares[1].Kind != "link" {
		t.Errorf("sus shares = %+v", carpeta.Shares)
	}
	if acta.Clase() != DriveFile || acta.Path != "" || acta.Shared || !acta.EnBoveda || !acta.Cambiado || acta.Shares == nil {
		t.Errorf("el fichero cambiado = %+v", acta)
	}

	privado, err := original.WithPrivateData(privateDriveDataFixture{scope: storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}})
	if err != nil {
		t.Fatal(err)
	}
	antes := llamadas
	if _, err := privado.ServerItems(t.Context()); !errors.Is(err, ErrPrivateDriveOperation) || llamadas != antes {
		t.Fatalf("la fachada privada pidió el Drive del servidor: %v (%d llamadas)", err, llamadas-antes)
	}
}

// Lo que el cliente da por hecho del servicio: la ruta, la envoltura y, struct por
// struct, las etiquetas. Cada etiqueta que lee ServerItem tiene que estar en el
// ServerItem del servicio, y cada una que lee de un share (ID, Kind, Permission y
// Subject de DriveShare) en su ServerShare: con un literal buscado en el fichero
// entero, `json:"id"` y `json:"kind"` salen en los dos structs, y una etiqueta
// cambiada en ServerShare pasaba la guarda y dejaba los shares sin ID (Revoke
// mandaría DELETE /shares/, que no tiene ruta).
//
// VISTO EN ROJO (2026-12-14): con la etiqueta esperada cambiada a mano a
// `json:"en_bovedas"`, señalaba servidor_propio.go; y con la de ID de ServerShare
// cambiada a mano a `json:"share_id"` en el servicio, la guarda anterior seguía en
// verde y esta señalaba ServerShare.id.
func TestLosCamposDeServerItemsSonLosDelServicio(t *testing.T) {
	for fichero, literales := range map[string][]string{
		"services/drive/internal/http/server.go":                   {`api.Get("/private-storage/server-items", h.ServerItems)`},
		"services/drive/internal/http/handlers_servidor_propio.go": {`map[string]any{"items": items}`},
	} {
		fuente := webref.Read(t, fichero)
		for _, l := range literales {
			if !strings.Contains(fuente, l) {
				t.Errorf("%s ya no dice %s: revisar apps/nucleo/api/drive_servidor.go", fichero, l)
			}
		}
	}

	const servicio = "services/drive/internal/store/servidor_propio.go"
	f, err := parser.ParseFile(token.NewFileSet(), servicio, webref.Read(t, servicio), 0)
	if err != nil {
		t.Fatal(err)
	}
	del := etiquetasDeStructs(f)
	for _, c := range []struct {
		cliente, enServicio string
		campos              []string
	}{
		{"ServerItem", "ServerItem", etiquetasDe(reflect.TypeFor[ServerItem](), nil)},
		{"DriveShare", "ServerShare", etiquetasDe(reflect.TypeFor[DriveShare](), []string{"ID", "Kind", "Permission", "Subject"})},
	} {
		tiene, ok := del[c.enServicio]
		if !ok {
			t.Errorf("%s ya no declara %s: revisar apps/nucleo/api/drive_servidor.go", servicio, c.enServicio)
			continue
		}
		for _, campo := range c.campos {
			if !tiene[campo] {
				t.Errorf("%s.%s no está en el %s de %s: el cliente (%s) lo leería vacío", c.enServicio, campo, c.enServicio, servicio, c.cliente)
			}
		}
	}
}

// etiquetasDeStructs da, por cada struct de primer nivel del fichero, los nombres
// JSON de sus campos (sin «,omitempty»).
func etiquetasDeStructs(f *ast.File) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return false
		}
		campos := map[string]bool{}
		for _, campo := range st.Fields.List {
			if campo.Tag == nil {
				continue
			}
			valor, err := strconv.Unquote(campo.Tag.Value)
			if err != nil {
				continue
			}
			if nombre := nombreJSON(reflect.StructTag(valor)); nombre != "" {
				campos[nombre] = true
			}
		}
		out[ts.Name.Name] = campos
		return false
	})
	return out
}

// etiquetasDe da los nombres JSON de los campos de `tipo` (de `solo`, si no es nil).
func etiquetasDe(tipo reflect.Type, solo []string) []string {
	var out []string
	for i := range tipo.NumField() {
		campo := tipo.Field(i)
		if solo != nil && !slices.Contains(solo, campo.Name) {
			continue
		}
		if nombre := nombreJSON(campo.Tag); nombre != "" {
			out = append(out, nombre)
		}
	}
	return out
}

func nombreJSON(tag reflect.StructTag) string {
	nombre, _, _ := strings.Cut(tag.Get("json"), ",")
	if nombre == "-" {
		return ""
	}
	return nombre
}
