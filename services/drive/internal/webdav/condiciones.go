// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package webdav

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"golang.org/x/net/webdav"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Lo que golang.org/x/net/webdav no mira antes de escribir, y lo que no cuenta cuando
// la escritura falla.

// antesDeEscribir devuelve el estado con el que rechazar la petición, o 0 para seguir.
//
//   - If-Match e If-None-Match (RFC 9110 §13.1): la biblioteca los ignora, y son lo que
//     usa un cliente que sincroniza para no pisar lo que otro guardó entretanto.
//   - MOVE de un origen que no está: la biblioteca BORRA antes el destino. Un cliente
//     que repite un MOVE porque se le cortó la respuesta mandaba a la papelera lo que
//     acababa de mover.
//   - MOVE o COPY entre una carpeta y su propio contenido: copiar dentro de sí creaba
//     cientos de carpetas anidadas, y mover algo sobre la carpeta que lo contiene la
//     tiraba entera, con lo que se movía dentro.
func antesDeEscribir(r *http.Request, prefix string, fs *FileSystem) int {
	switch r.Method {
	case http.MethodPut, http.MethodDelete, "PROPPATCH", "MOVE", "COPY":
	default:
		return 0
	}
	name := strings.TrimPrefix(r.URL.Path, prefix)
	if r.Method == "MOVE" || r.Method == "COPY" {
		if u, err := url.Parse(r.Header.Get("Destination")); err == nil && unoDentroDeOtro(name, strings.TrimPrefix(u.Path, prefix)) {
			return http.StatusForbidden
		}
	}
	match, noneMatch := r.Header.Get("If-Match"), r.Header.Get("If-None-Match")
	if r.Method != "MOVE" && match == "" && noneMatch == "" {
		return 0
	}
	ctx := r.Context()
	node, err := fs.svc.ResolvePath(ctx, name)
	hay := err == nil
	if !hay && !errors.Is(err, domain.ErrNotFound) {
		return estadoDe(r.Method, err)
	}
	if match != "" && (!hay || !casaETag(match, etagDe(ctx, node))) ||
		noneMatch != "" && hay && casaETag(noneMatch, etagDe(ctx, node)) {
		return http.StatusPreconditionFailed
	}
	if r.Method == "MOVE" && !hay {
		return http.StatusNotFound
	}
	return 0
}

// unoDentroDeOtro dice si una de las dos rutas contiene a la otra. El árbol no distingue
// mayúsculas.
func unoDentroDeOtro(a, b string) bool {
	a, b = strings.ToLower(path.Clean("/"+a))+"/", strings.ToLower(path.Clean("/"+b))+"/"
	return a != b && (strings.HasPrefix(a, b) || strings.HasPrefix(b, a))
}

// casaETag compara la lista de una cabecera con el ETag de lo que hay; «*» casa con
// cualquiera.
func casaETag(lista, etag string) bool {
	for e := range strings.SplitSeq(lista, ",") {
		if e = strings.TrimSpace(e); e == "*" || etag != "" && strings.TrimPrefix(e, "W/") == etag {
			return true
		}
	}
	return false
}

// etagDe es el ETag con el que se sirve ese recurso, el mismo por GET que por PROPFIND.
func etagDe(ctx context.Context, n service.Node) string {
	if e, err := fileInfoFromNode(n).ETag(ctx); err == nil {
		return e
	}
	return ""
}

// ---------------------------------------------------------------------------
// El estado de una escritura que falla
// ---------------------------------------------------------------------------

type claveFallo struct{}

// anotarFallo guarda el error de Drive de la petición en curso, para que respuesta
// conteste el estado que le toca, y lo devuelve traducido para la biblioteca.
func anotarFallo(ctx context.Context, err error) error {
	if f, ok := ctx.Value(claveFallo{}).(*error); ok && err != nil {
		*f = err
	}
	return toOSError(err)
}

// respuesta cambia el estado genérico de la biblioteca —405 para cualquier PUT que
// falle, 403 para cualquier MOVE— por el del error que dio Drive: sin sitio es 507, y
// «no permitido» hacía creer a la persona que el fichero no se podía guardar ahí.
type respuesta struct {
	http.ResponseWriter
	metodo string
	fallo  error
}

// conRespuesta prepara la petición y la respuesta de una escritura.
func conRespuesta(w http.ResponseWriter, r *http.Request) (http.ResponseWriter, *http.Request) {
	rec := &respuesta{ResponseWriter: w, metodo: r.Method}
	return rec, r.WithContext(context.WithValue(r.Context(), claveFallo{}, &rec.fallo))
}

func (w *respuesta) WriteHeader(estado int) {
	if estado >= http.StatusBadRequest && w.fallo != nil {
		estado = estadoDe(w.metodo, w.fallo)
	}
	w.ResponseWriter.WriteHeader(estado)
	if estado != http.StatusNoContent {
		_, _ = w.ResponseWriter.Write([]byte(webdav.StatusText(estado)))
	}
}

// Write no reenvía nada: de estos métodos la biblioteca solo escribe el texto del estado, y
// ese ya va con el que de verdad se contesta.
func (w *respuesta) Write(p []byte) (int, error) { return len(p), nil }

// estadoDe es el estado HTTP de un error de Drive en una escritura WebDAV (RFC 4918).
func estadoDe(metodo string, err error) int {
	switch {
	case errors.Is(err, domain.ErrQuotaExceeded):
		return http.StatusInsufficientStorage
	case errors.Is(err, domain.ErrConflict) && metodo == "MKCOL":
		return http.StatusMethodNotAllowed // ya hay algo con ese nombre (§9.3.1)
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrInvalidParent), errors.Is(err, domain.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInvalidName):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrCycle), errors.Is(err, domain.ErrPermission), errors.Is(err, domain.ErrRootImmutable),
		errors.Is(err, os.ErrPermission), errors.Is(store.PrivateStorageError(err), domain.ErrPrivateStorageFrozen):
		return http.StatusForbidden
	case errors.Is(err, service.ErrExternalStorageOff):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
