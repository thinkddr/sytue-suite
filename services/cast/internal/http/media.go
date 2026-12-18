// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package casthttp

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/logsafe"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/media"
	"git.sytue.eu/sytue/one/services/cast/internal/service"
)

// Media — GET /media/{id}/{token}/{ruta...} (CAST-ENCARGO §5.1 y §5.3): los
// ficheros del vídeo (HLS, WebM, póster, original) desde el almacén en streaming,
// con Range cuando viene, `Cache-Control: private, max-age=3600` y el Content-Type
// que toca. El token firmado es la verja: lo emitió `play` tras pasar la ACL.
//
// ponytail: proxy por el servicio; el relevo es una CDN o URL firmadas de S3
// cuando haya tráfico real.
func (h *Handlers) Media(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	ruta := chi.URLParam(r, "*")
	f, err := h.svc.Abrir(r.Context(), id, chi.URLParam(r, "token"), ruta, r.Header.Get("Range"))
	if err != nil {
		var rango *service.RangoNoSatisfacible
		switch {
		case errors.As(err, &rango):
			w.Header().Set("Content-Range", "bytes */"+strconv.FormatInt(rango.Total, 10))
			httpx.Fail(w, r, httpx.NewError(http.StatusRequestedRangeNotSatisfiable, "range_not_satisfiable", "The requested range is not satisfiable."))
		case errors.Is(err, domain.ErrNoExiste):
			httpx.Fail(w, r, httpx.ErrNotFound)
		case errors.Is(err, service.ErrSinAlmacen):
			httpx.Fail(w, r, httpx.ErrUnavailable.WithMessage("Media storage is not available."))
		default:
			httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		}
		return
	}
	defer f.Cuerpo.Close()

	hdr := w.Header()
	hdr.Set("Content-Type", f.ContentType)
	// `?download=<nombre>` en el original o una conversión: se guarda como
	// fichero con ese nombre (saneado y con la extensión de lo que se sirve).
	if q := r.URL.Query(); q.Has("download") && esDescarga(ruta) {
		hdr.Set("Content-Disposition", contentDisposition(q.Get("download"), domain.ExtensionDeTipo(f.ContentType)))
	}
	hdr.Set("Cache-Control", "private, max-age=3600")
	hdr.Set("Accept-Ranges", "bytes")
	hdr.Set("X-Content-Type-Options", "nosniff")
	if !f.Modificado.IsZero() {
		hdr.Set("Last-Modified", f.Modificado.UTC().Format(http.TimeFormat))
	}
	if f.Tamano > 0 {
		hdr.Set("Content-Length", strconv.FormatInt(f.Tamano, 10))
	}
	if f.ContentRange != "" {
		hdr.Set("Content-Range", f.ContentRange)
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if r.Method == http.MethodHead {
		return
	}
	if _, err := io.Copy(w, f.Cuerpo); err != nil {
		// Quien cierra el reproductor a medias corta la copia: no es un error del servicio.
		log.From(r.Context()).Debug("cast/media: copia interrumpida", "video", id, "ruta", logsafe.Text(ruta), "error", err)
	}
}

// esDescarga dice si la ruta es de las que se descargan (el original o una
// conversión): solo esas aceptan `?download=`. Las de ver no cambian.
func esDescarga(ruta string) bool {
	ruta = strings.TrimPrefix(ruta, "/")
	return ruta == media.RutaOriginal || strings.HasPrefix(ruta, media.PrefijoConversiones)
}

// maxNombreDescarga es lo más largo que se deja el nombre del fichero, con su
// extensión, en runas.
const maxNombreDescarga = 150

// nombreDeDescarga sanea el nombre que pide el cliente («<título><ext>»): solo
// la última parte de una ruta, sin barras ni caracteres de control, sin puntos
// ni espacios en los extremos, acabado en la extensión de lo que se sirve (si se
// sabe y no la lleva ya) y de 150 runas como mucho. Vacío, «video».
func nombreDeDescarga(pedido, ext string) string {
	if i := strings.LastIndexAny(pedido, `/\`); i >= 0 {
		pedido = pedido[i+1:]
	}
	pedido = strings.ToValidUTF8(pedido, "")
	pedido = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '/' || r == '\\' || r == utf8.RuneError {
			return -1
		}
		return r
	}, pedido)
	pedido = strings.Trim(pedido, " .")
	if ext != "" && strings.HasSuffix(strings.ToLower(pedido), strings.ToLower(ext)) {
		pedido = strings.TrimSpace(pedido[:len(pedido)-len(ext)])
	}
	if pedido == "" {
		pedido = "video"
	}
	if r := []rune(pedido); len(r)+utf8.RuneCountInString(ext) > maxNombreDescarga {
		pedido = strings.TrimRight(string(r[:maxNombreDescarga-utf8.RuneCountInString(ext)]), " .")
	}
	return pedido + ext
}

// contentDisposition es `attachment` con el nombre saneado dos veces: en ASCII
// para quien solo entiende `filename` (lo que no es ASCII imprimible, comillas y
// barras invertidas pasan a «_») y en UTF-8 por `filename*` (RFC 6266 / 5987),
// que es el que usan los navegadores.
func contentDisposition(pedido, ext string) string {
	nombre := nombreDeDescarga(pedido, ext)
	ascii := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, nombre)
	return `attachment; filename="` + ascii + `"; filename*=UTF-8''` + pctRFC5987(nombre)
}

// pctRFC5987 codifica un valor de `filename*`: los attr-char tal cual y el resto
// de bytes de su UTF-8 como %XX.
func pctRFC5987(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') || strings.IndexByte("!#$&+-.^_`|~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0x0f])
	}
	return b.String()
}
