// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package casthttp

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/service"
)

// Convertir a otro formato (ADR 0061, enmienda del 2026-12-06): la lista de
// formatos y de conversiones de un vídeo, pedir una y borrarla. El contrato lo
// comparten la web y las apps nativas (apps/nucleo/api), así que las claves y los
// códigos de error no se tocan sin tocar los tres.

type formatoDTO struct {
	Format     string `json:"format"`
	Extension  string `json:"extension"`
	Name       string `json:"name"`
	AudioOnly  bool   `json:"audio_only"`
	Remux      bool   `json:"remux"`
	MaxSeconds int    `json:"max_seconds"`
}

type originalDTO struct {
	Extension string `json:"extension"`
	Name      string `json:"name"`
}

type conversionDTO struct {
	Format    string    `json:"format"`
	Status    string    `json:"status"`
	Bytes     int64     `json:"bytes"`
	Failure   string    `json:"failure"`
	UpdatedAt time.Time `json:"updated_at"`
	// DownloadURL solo con `ready`: /media/<id>/<token>/conversions/<formato><ext>,
	// relativo como el download_url de `play`.
	DownloadURL string `json:"download_url,omitempty"`
}

type conversionesDTO struct {
	Formats  []formatoDTO    `json:"formats"`
	Original originalDTO     `json:"original"`
	Items    []conversionDTO `json:"items"`
	HasAudio bool            `json:"has_audio"`
}

func conversionDTOde(it service.ItemDeConversion) conversionDTO {
	return conversionDTO{
		Format: it.Format, Status: string(it.Status), Bytes: it.Bytes, Failure: it.Failure,
		UpdatedAt: it.UpdatedAt.UTC(), DownloadURL: it.DownloadURL,
	}
}

func conversionesDTOde(c service.Conversiones) conversionesDTO {
	out := conversionesDTO{
		Formats:  make([]formatoDTO, 0, len(c.Formatos)),
		Original: originalDTO{Extension: c.OriginalExtension, Name: c.OriginalNombre},
		Items:    make([]conversionDTO, 0, len(c.Items)),
		HasAudio: c.HasAudio,
	}
	for _, f := range c.Formatos {
		out.Formats = append(out.Formats, formatoDTO{
			Format: f.Format, Extension: f.Extension, Name: f.Nombre,
			AudioOnly: f.SoloAudio, Remux: f.Remux, MaxSeconds: f.MaxSegundos,
		})
	}
	for _, it := range c.Items {
		out.Items = append(out.Items, conversionDTOde(it))
	}
	return out
}

// Conversiones — GET /api/v1/videos/{id}/conversions (quien puede descargar el
// original).
func (h *Handlers) Conversiones(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	c, err := h.svc.Conversiones(r.Context(), quienDe(r), id)
	if err != nil {
		httpx.Fail(w, r, traducir(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, conversionesDTOde(c))
}

// Convertir — POST /api/v1/videos/{id}/conversions {"format": "mp4"} → 202 con la
// conversión si se encola (también si había fallado), 200 si ya estaba
// pendiente, en marcha o lista.
func (h *Handlers) Convertir(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	var in struct {
		Format string `json:"format"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	// Antes que nada: un formato que no existe es un 400 para cualquiera.
	if _, ok := domain.FormatoDe(in.Format); !ok {
		httpx.Fail(w, r, traducir(domain.ErrFormatoDesconocido))
		return
	}
	it, encolada, err := h.svc.Convertir(r.Context(), quienDe(r), id, in.Format)
	if err != nil {
		httpx.Fail(w, r, traducir(err))
		return
	}
	codigo := http.StatusOK
	if encolada {
		codigo = http.StatusAccepted
	}
	httpx.JSON(w, r, codigo, conversionDTOde(it))
}

// BorrarConversion — DELETE /api/v1/videos/{id}/conversions/{format} (quien
// edita) → 204.
func (h *Handlers) BorrarConversion(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	formato := chi.URLParam(r, "format")
	if _, ok := domain.FormatoDe(formato); !ok {
		httpx.Fail(w, r, traducir(domain.ErrFormatoDesconocido))
		return
	}
	if err := h.svc.BorrarConversion(r.Context(), quienDe(r), id, formato); err != nil {
		httpx.Fail(w, r, traducir(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
