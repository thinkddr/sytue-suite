// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"errors"
	"mime"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/local/conversor"
)

// Convertir a otro formato (ADR 0061, enmienda del 2026-12-06): a partir del
// original se saca un fichero para descargar en uno de estos formatos. Los
// argumentos de ffmpeg son los de la edición local (apps/nucleo/local/conversor);
// aquí solo se dice cuáles ofrece el servidor, en qué orden y con qué límites.

// Formato es un destino de conversión tal como lo enseña la API.
type Formato struct {
	// Format es el nombre de la API y de la columna: «mp4», «m4a»…
	Format    string
	Extension string // con el punto: «.mp4»
	// Nombre es técnico y no se traduce: «MP4», «Opus».
	Nombre    string
	SoloAudio bool
	// Remux: sin recodificar (MKV), rápido y sin perder calidad.
	Remux bool
	// MaxSegundos: solo se convierte ese principio del vídeo; 0, entero.
	MaxSegundos int
	// ContentType es el del fichero que sale.
	ContentType string
	// Conversor es el formato de la edición local que da los argumentos.
	Conversor conversor.Formato
}

// MaxSegundosGIF es cuánto vídeo cabe en un GIF del servidor: un GIF de un vídeo
// largo pesa más que el vídeo y no sirve para nada.
const MaxSegundosGIF = 60

// ordenDeFormatos es el de la tabla del contrato: vídeo, luego solo audio.
var ordenDeFormatos = []conversor.Formato{
	conversor.MP4, conversor.WebM, conversor.MOV, conversor.MKV, conversor.GIF,
	conversor.MP3, conversor.M4A, conversor.Opus,
}

// Formatos son los destinos que ofrece el servidor, en el orden en que se enseñan.
func Formatos() []Formato {
	out := make([]Formato, 0, len(ordenDeFormatos))
	for _, f := range ordenDeFormatos {
		d, ok := conversor.DestinoDe(f)
		if !ok {
			continue
		}
		x := Formato{
			Format: string(d.Formato), Extension: d.Extension, Nombre: d.Nombre,
			SoloAudio: d.SoloAudio, Remux: d.Remux, ContentType: d.ContentType, Conversor: d.Formato,
		}
		if f == conversor.GIF {
			x.MaxSegundos = MaxSegundosGIF
		}
		out = append(out, x)
	}
	return out
}

// FormatoDe es el destino de ese nombre de la API («mp4»); exacto, sin mayúsculas.
func FormatoDe(nombre string) (Formato, bool) {
	for _, f := range Formatos() {
		if f.Format == nombre {
			return f, true
		}
	}
	return Formato{}, false
}

// PosicionDeFormato es el puesto del formato en la tabla (para ordenar); los
// desconocidos, al final.
func PosicionDeFormato(nombre string) int {
	for i, f := range ordenDeFormatos {
		if string(f) == nombre {
			return i
		}
	}
	return len(ordenDeFormatos)
}

// Fichero es el nombre del fichero de la conversión dentro de
// `<video_id>/conversions/`: el formato y su extensión («mp4.mp4», «opus.opus»).
func (f Formato) Fichero() string { return f.Format + f.Extension }

// FormatoDeFichero es el inverso de Fichero: solo los nombres exactos de la
// tabla, ninguno más.
func FormatoDeFichero(fichero string) (Formato, bool) {
	for _, f := range Formatos() {
		if f.Fichero() == fichero {
			return f, true
		}
	}
	return Formato{}, false
}

// EstadoConversion es el punto de una conversión.
type EstadoConversion string

// Los estados de una conversión. En la base solo se guardan pending, ready y
// failed: running se deduce del trabajo `convert` que la está cociendo.
const (
	ConversionPendiente EstadoConversion = "pending"
	ConversionEnCurso   EstadoConversion = "running"
	ConversionLista     EstadoConversion = "ready"
	ConversionFallida   EstadoConversion = "failed"
)

// Conversion es una fila de `video_conversions`.
type Conversion struct {
	VideoID uuid.UUID
	Format  string
	Status  EstadoConversion
	// Key es la clave completa en el almacén; vacía hasta que está lista.
	Key       string
	Bytes     int64
	Failure   string
	UpdatedAt time.Time
}

// MotivoSinAudio es el fallo de una conversión de solo audio de un vídeo que no
// tiene pista de audio.
const MotivoSinAudio = "el vídeo no tiene sonido"

// Errores de las conversiones (los traduce internal/http).
var (
	// ErrFormatoDesconocido: un formato que no está en la tabla (400 invalid_format).
	ErrFormatoDesconocido = errors.New("cast: formato de conversión desconocido")
	// ErrVideoNoListo: solo se convierte un vídeo `ready` (409 video_not_ready).
	ErrVideoNoListo = errors.New("cast: el vídeo no está listo")
	// ErrSinAudio: solo audio de un vídeo sin pista de audio (422 no_audio).
	ErrSinAudio = errors.New("cast: " + MotivoSinAudio)
	// ErrConversionEnCurso: no se borra lo que se está cociendo (409 conversion_running).
	ErrConversionEnCurso = errors.New("cast: la conversión está en curso")
)

// ── El original ─────────────────────────────────────────────────────────────

// tipoDeOriginal es lo que se enseña de cada Content-Type de original conocido:
// su extensión y su nombre técnico. Son los contenedores que admite el
// transcodificador (transcoder.demuxersDeSubida).
var tipoDeOriginal = map[string]struct{ ext, nombre string }{
	"video/mp4":        {".mp4", "MP4"},
	"video/x-m4v":      {".m4v", "M4V"},
	"video/quicktime":  {".mov", "MOV"},
	"video/webm":       {".webm", "WebM"},
	"video/x-matroska": {".mkv", "MKV"},
	"video/x-msvideo":  {".avi", "AVI"},
	"video/avi":        {".avi", "AVI"},
	"video/msvideo":    {".avi", "AVI"},
	"video/x-ms-wmv":   {".wmv", "WMV"},
	"video/x-ms-asf":   {".asf", "ASF"},
	"video/x-flv":      {".flv", "FLV"},
	"video/mp2t":       {".ts", "MPEG-TS"},
	"video/mpeg":       {".mpg", "MPEG"},
	"video/ogg":        {".ogv", "Ogg"},
	"video/3gpp":       {".3gp", "3GP"},
	"video/3gpp2":      {".3g2", "3G2"},
	"application/mxf":  {".mxf", "MXF"},
	"video/mxf":        {".mxf", "MXF"},
	"video/x-dv":       {".dv", "DV"},
	"video/dv":         {".dv", "DV"},
	"video/h264":       {".h264", "H.264"},
	"video/h265":       {".hevc", "HEVC"},
	"video/hevc":       {".hevc", "HEVC"},
}

// TipoBase es el Content-Type sin parámetros y en minúsculas («video/mp4»).
func TipoBase(contentType string) string {
	base, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		base, _, _ = strings.Cut(contentType, ";")
	}
	return strings.ToLower(strings.TrimSpace(base))
}

// OriginalDe es la extensión y el nombre que se enseñan de un original con ese
// Content-Type; vacíos si no se sabe (application/octet-stream o uno raro).
func OriginalDe(contentType string) (extension, nombre string) {
	t, ok := tipoDeOriginal[TipoBase(contentType)]
	if !ok {
		return "", ""
	}
	return t.ext, t.nombre
}

// TipoConocido devuelve el Content-Type base si es de un original reconocido
// (el que merece guardarse en videos.original_type), o "".
func TipoConocido(contentType string) string {
	base := TipoBase(contentType)
	if _, ok := tipoDeOriginal[base]; !ok {
		return ""
	}
	return base
}

// TipoDeContenedor deduce el Content-Type de un original a partir de lo que dice
// ffprobe: el `format_name` («mov,mp4,m4a,3gp,3g2,mj2», «matroska,webm»…), la
// marca del contenedor ISO (`major_brand`: «qt  » es QuickTime, «isom» MP4…) y
// los códecs (un Matroska con VP8/VP9/AV1 y Opus/Vorbis es un WebM). "" si no
// se sabe.
func TipoDeContenedor(formato, marca, video, audio string) string {
	nombres := strings.Split(formato, ",")
	tiene := func(n string) bool {
		return slices.ContainsFunc(nombres, func(x string) bool { return strings.TrimSpace(x) == n })
	}
	switch {
	case tiene("mov") || tiene("mp4"):
		return tipoISO(marca)
	case tiene("matroska") || tiene("webm"):
		return tipoMatroska(video, audio)
	}
	for _, d := range tipoPorDemuxer {
		if tiene(d.demuxer) {
			return d.tipo
		}
	}
	return ""
}

// tipoPorDemuxer: los contenedores que ffprobe nombra sin ambigüedad.
var tipoPorDemuxer = []struct{ demuxer, tipo string }{
	{"avi", "video/x-msvideo"},
	{"asf", "video/x-ms-wmv"},
	{"flv", "video/x-flv"},
	{"mpegts", "video/mp2t"},
	{"mpeg", "video/mpeg"},
	{"ogg", "video/ogg"},
	{"mxf", "application/mxf"},
	{"dv", "video/x-dv"},
	{"h264", "video/h264"},
	{"hevc", "video/h265"},
}

// tipoISO distingue por la marca los contenedores ISO que ffprobe agrupa en
// «mov,mp4,m4a,3gp,3g2,mj2».
func tipoISO(marca string) string {
	marca = strings.ToLower(strings.TrimSpace(marca))
	switch {
	case marca == "qt":
		return "video/quicktime"
	case strings.HasPrefix(marca, "3g2"):
		return "video/3gpp2"
	case strings.HasPrefix(marca, "3gp"):
		return "video/3gpp"
	case marca == "m4v" || marca == "m4vh" || marca == "m4vp":
		return "video/x-m4v"
	}
	return "video/mp4"
}

// tipoMatroska: un Matroska con solo códecs de la web (VP8/VP9/AV1, Opus/Vorbis)
// es un WebM.
func tipoMatroska(video, audio string) string {
	webVideo := video == "" || video == "vp8" || video == "vp9" || video == "av1"
	webAudio := audio == "" || audio == "opus" || audio == "vorbis"
	if webVideo && webAudio && video+audio != "" {
		return "video/webm"
	}
	return "video/x-matroska"
}

// ExtensionDeTipo es la extensión del fichero que se sirve con ese Content-Type
// (un original o una conversión), para forzarla en la descarga; "" si no se sabe.
func ExtensionDeTipo(contentType string) string {
	base := TipoBase(contentType)
	for _, f := range Formatos() {
		if f.ContentType == base {
			return f.Extension
		}
	}
	ext, _ := OriginalDe(base)
	return ext
}
