// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package webdav_test

import (
	"net/http"
	"strings"
	"testing"
)

// Lo que un cliente que sincroniza hace de verdad y la biblioteca WebDAV resolvía
// perdiendo algo, y el estado con que se contesta cuando no se puede.
func TestWebDAVNoPierdeLoQueHabia(t *testing.T) {
	h := nuevoServidorWebDAVReal(t)
	hacer := func(quiero int, metodo, ruta, cuerpo string, cab map[string]string) string {
		t.Helper()
		rec := peticionDAV(t, h, "alice", metodo, "/dav"+ruta, cuerpo, cab)
		if rec.Code != quiero {
			t.Errorf("%s %s %v = %d (%s); quiero %d", metodo, ruta, cab, rec.Code, strings.TrimSpace(rec.Body.String()), quiero)
		}
		if quiero == http.StatusOK {
			return rec.Body.String()
		}
		return rec.Header().Get("ETag")
	}
	hay := func(ruta, contenido string) {
		t.Helper()
		if got := hacer(http.StatusOK, http.MethodGet, ruta, "", nil); got != contenido {
			t.Errorf("%s = %q; quiero %q", ruta, got, contenido)
		}
	}
	a := func(ruta string) map[string]string {
		return map[string]string{"Destination": "/dav" + ruta, "Overwrite": "T"}
	}

	for _, d := range []string{"/P", "/P/Q", "/D1", "/D2"} {
		hacer(http.StatusCreated, "MKCOL", d, "", nil)
	}
	etag := hacer(http.StatusCreated, http.MethodPut, "/P/Q/g.txt", "ge", nil)

	// Condiciones: quien guarda sobre lo que ya no es lo que leyó no lo pisa.
	hacer(http.StatusPreconditionFailed, http.MethodPut, "/P/Q/g.txt", "pisa", map[string]string{"If-None-Match": "*"})
	hacer(http.StatusPreconditionFailed, http.MethodPut, "/P/Q/g.txt", "pisa", map[string]string{"If-Match": `"otro"`})
	hacer(http.StatusPreconditionFailed, http.MethodDelete, "/P/Q/g.txt", "", map[string]string{"If-Match": `"otro"`})
	hay("/P/Q/g.txt", "ge")
	// Y el ETag que dio el PUT es el que casa después.
	nuevo := hacer(http.StatusCreated, http.MethodPut, "/P/Q/g.txt", "ge2", map[string]string{"If-Match": etag})
	if nuevo == "" || nuevo == etag {
		t.Errorf("ETag tras guardar: %q (antes %q)", nuevo, etag)
	}
	hacer(http.StatusPreconditionFailed, http.MethodPut, "/P/Q/g.txt", "tarde", map[string]string{"If-Match": etag})
	hay("/P/Q/g.txt", "ge2")

	// Un MOVE repetido (se cortó la respuesta del primero) no tira lo ya movido.
	hacer(http.StatusCreated, http.MethodPut, "/D1/x.txt", "equis", nil)
	hacer(http.StatusCreated, "MOVE", "/D1/x.txt", "", a("/D2/x.txt"))
	hacer(http.StatusNotFound, "MOVE", "/D1/x.txt", "", a("/D2/x.txt"))
	hay("/D2/x.txt", "equis")

	// Mover algo sobre la carpeta que lo contiene, o copiar una dentro de sí.
	hacer(http.StatusForbidden, "MOVE", "/P/Q", "", a("/p"))
	hacer(http.StatusForbidden, "COPY", "/P", "", a("/P/copia"))
	hacer(http.StatusNotFound, http.MethodGet, "/P/copia", "", nil)
	hay("/P/Q/g.txt", "ge2")

	// Mover y renombrar a la vez, con el nombre viejo ocupado allí y el nuevo, aquí.
	hacer(http.StatusCreated, http.MethodPut, "/D1/x.txt", "la buena", nil)
	hacer(http.StatusCreated, http.MethodPut, "/D1/y.txt", "igriega", nil)
	hacer(http.StatusCreated, "MOVE", "/D1/x.txt", "", a("/D2/y.txt"))
	hay("/D2/y.txt", "la buena")
	hay("/D2/x.txt", "equis")
	hay("/D1/y.txt", "igriega")

	// Un fichero no puede llamarse como una carpeta que ya está, ni al revés.
	hacer(http.StatusConflict, http.MethodPut, "/P/Q", "tapa", nil)
	hacer(http.StatusMethodNotAllowed, "MKCOL", "/D1/y.txt", "", nil)
	hay("/P/Q/g.txt", "ge2")

	// Y por qué no se pudo: sin carpeta es 409, el nombre es 400 y sin sitio es 507.
	hacer(http.StatusConflict, http.MethodPut, "/no/z.txt", "z", nil)
	hacer(http.StatusConflict, "COPY", "/D1/y.txt", "", a("/no/z.txt"))
	hacer(http.StatusBadRequest, http.MethodPut, "/a%5Cb.txt", "z", nil)
	hacer(http.StatusInsufficientStorage, http.MethodPut, "/grande.bin", strings.Repeat("z", 11<<20), nil)
}
