// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/local/conversor"
)

// La tabla del contrato: los ocho, en su orden, con sus extensiones, sus tipos y
// los argumentos de la edición local detrás de cada uno.
func TestFormatosDelServidor(t *testing.T) {
	nombres := make([]string, 0, len(Formatos()))
	for _, f := range Formatos() {
		nombres = append(nombres, f.Format)
		if _, err := conversor.Argumentos("e", "s"+f.Extension, f.Conversor); err != nil {
			t.Errorf("%s: el conversor no sabe hacerlo: %v", f.Format, err)
		}
		if g, ok := FormatoDeFichero(f.Fichero()); !ok || g.Format != f.Format {
			t.Errorf("%s: FormatoDeFichero(%q) = %v %v", f.Format, f.Fichero(), g, ok)
		}
		if ExtensionDeTipo(f.ContentType) != f.Extension {
			t.Errorf("%s: %s se descarga como %s", f.Format, f.ContentType, ExtensionDeTipo(f.ContentType))
		}
	}
	if quiere := []string{"mp4", "webm", "mov", "mkv", "gif", "mp3", "m4a", "opus"}; !slices.Equal(nombres, quiere) {
		t.Fatalf("formatos %v, quiero %v", nombres, quiere)
	}
	tipos := map[string]string{
		"mp4": "video/mp4", "webm": "video/webm", "mov": "video/quicktime", "mkv": "video/x-matroska",
		"gif": "image/gif", "mp3": "audio/mpeg", "m4a": "audio/mp4", "opus": "audio/ogg",
	}
	for nombre, tipo := range tipos {
		f, ok := FormatoDe(nombre)
		if !ok || f.ContentType != tipo {
			t.Errorf("%s: %q, quiero %q", nombre, f.ContentType, tipo)
		}
		if f.SoloAudio != (nombre == "mp3" || nombre == "m4a" || nombre == "opus") || f.Remux != (nombre == "mkv") {
			t.Errorf("%s: solo audio %v, remux %v", nombre, f.SoloAudio, f.Remux)
		}
		if f.MaxSegundos != map[bool]int{true: 60, false: 0}[nombre == "gif"] {
			t.Errorf("%s: max %d", nombre, f.MaxSegundos)
		}
	}
	for _, malo := range []string{"", "MP4", "avi", "visionado", "mp4.mp4"} {
		if _, ok := FormatoDe(malo); ok {
			t.Errorf("%q no es un formato", malo)
		}
	}
	for _, malo := range []string{"mp4", "mp4.mov", "../mp4.mp4", "mp4.mp4/x", "visionado.webm", "MP4.MP4"} {
		if _, ok := FormatoDeFichero(malo); ok {
			t.Errorf("%q no es un fichero de conversión", malo)
		}
	}
	if PosicionDeFormato("opus") != 7 || PosicionDeFormato("raro") != 8 {
		t.Error("posiciones de la tabla")
	}
}

func TestOriginalDe(t *testing.T) {
	casos := map[string][2]string{
		"video/mp4":                  {".mp4", "MP4"},
		"video/quicktime":            {".mov", "MOV"},
		"Video/QuickTime; charset=x": {".mov", "MOV"},
		"video/x-matroska":           {".mkv", "MKV"},
		"video/webm":                 {".webm", "WebM"},
		"video/x-msvideo":            {".avi", "AVI"},
		"application/octet-stream":   {"", ""},
		"":                           {"", ""},
		"video/x-algo-raro":          {"", ""},
	}
	for tipo, quiere := range casos {
		if ext, nombre := OriginalDe(tipo); ext != quiere[0] || nombre != quiere[1] {
			t.Errorf("%q → %q %q, quiero %v", tipo, ext, nombre, quiere)
		}
	}
	if TipoConocido("application/octet-stream") != "" || TipoConocido("Video/MP4") != "video/mp4" {
		t.Error("TipoConocido guarda solo los reconocidos, en minúsculas")
	}
}

func TestTipoDeContenedor(t *testing.T) {
	casos := []struct {
		formato, marca, video, audio, quiere string
	}{
		{"mov,mp4,m4a,3gp,3g2,mj2", "qt  ", "hevc", "aac", "video/quicktime"},
		{"mov,mp4,m4a,3gp,3g2,mj2", "isom", "h264", "aac", "video/mp4"},
		{"mov,mp4,m4a,3gp,3g2,mj2", "3gp4", "h264", "aac", "video/3gpp"},
		{"mov,mp4,m4a,3gp,3g2,mj2", "M4V ", "h264", "aac", "video/x-m4v"},
		{"matroska,webm", "", "vp9", "opus", "video/webm"},
		{"matroska,webm", "", "vp9", "", "video/webm"},
		{"matroska,webm", "", "h264", "aac", "video/x-matroska"},
		{"avi", "", "mpeg4", "mp3", "video/x-msvideo"},
		{"asf", "", "wmv3", "wmav2", "video/x-ms-wmv"},
		{"mpegts", "", "h264", "aac", "video/mp2t"},
		{"hls", "", "h264", "aac", ""},
	}
	for _, c := range casos {
		if got := TipoDeContenedor(c.formato, c.marca, c.video, c.audio); got != c.quiere {
			t.Errorf("%s %q %s/%s → %q, quiero %q", c.formato, c.marca, c.video, c.audio, got, c.quiere)
		}
	}
}
