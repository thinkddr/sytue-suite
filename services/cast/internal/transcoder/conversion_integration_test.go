// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// Las conversiones con ffmpeg de verdad (sin base: la cola es el doble en
// memoria). Un MP4 de 2 s entra como original y sale en cada uno de los ocho
// formatos, con el contenedor y los códecs que promete la tabla; un original sin
// audio no da solo audio; y el GIF se queda en los primeros 60 s.
//
// SI NO HAY ffmpeg EN EL PATH, EL TEST SE SALTA Y LO DICE (ffmpegDePruebas).
package transcoder

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
)

// sondaDeSalida es lo que ffprobe dice de un fichero convertido.
type sondaDeSalida struct {
	Formato  string
	Marca    string
	Duracion float64
	Video    string
	Audio    string
}

func sondarSalida(t *testing.T, ruta string) sondaDeSalida {
	t.Helper()
	out, err := exec.Command("ffprobe", "-v", "error", "-of", "json", "-show_format", "-show_streams", ruta).Output()
	if err != nil {
		t.Fatalf("ffprobe %s: %v", ruta, err)
	}
	var p struct {
		Streams []struct {
			CodecType string `json:"codec_type"`
			CodecName string `json:"codec_name"`
		} `json:"streams"`
		Format struct {
			FormatName string            `json:"format_name"`
			Duration   string            `json:"duration"`
			Tags       map[string]string `json:"tags"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &p); err != nil {
		t.Fatal(err)
	}
	s := sondaDeSalida{Formato: p.Format.FormatName, Marca: strings.TrimSpace(p.Format.Tags["major_brand"])}
	s.Duracion, _ = strconv.ParseFloat(p.Format.Duration, 64)
	for _, st := range p.Streams {
		switch {
		case st.CodecType == "video" && s.Video == "":
			s.Video = st.CodecName
		case st.CodecType == "audio" && s.Audio == "":
			s.Audio = st.CodecName
		}
	}
	return s
}

// convertir pone el original, encola el `convert` y da una vuelta al bucle con
// ffmpeg de verdad.
func convertir(ctx context.Context, t *testing.T, original []byte, formato string) (*colaFalsa, *almacenFalso, domain.Video, domain.Job) {
	t.Helper()
	cola := nuevaColaFalsa()
	alm := nuevoAlmacenFalso()
	w, err := nuevo(Deps{Cfg: configDe(t.TempDir()), Logger: slog.New(slog.NewTextHandler(os.Stderr, nil))}, cola, alm)
	if err != nil {
		t.Fatal(err)
	}
	v := videoDePrueba(domain.KindUpload)
	v.Status = domain.StatusReady
	v.OriginalKey = v.ID.String() + "/original"
	alm.poner(tenancy.Tenant{Slug: v.Tenant}, v.OriginalKey, "video/mp4", original)
	j := cola.encolar(v, domain.JobConvert, `{"format": "`+formato+`"}`)
	if hubo, err := w.unaVuelta(ctx); err != nil || !hubo {
		t.Fatalf("%s: unaVuelta hubo=%v err=%v", formato, hubo, err)
	}
	return cola, alm, v, j
}

func TestConvierteALosOchoFormatos(t *testing.T) {
	ff := ffmpegDePruebas(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancelar()
	tmp := t.TempDir()
	original := videoDeDosSegundos(t, ff, filepath.Join(tmp, "original.mp4"))

	quiere := map[string]sondaDeSalida{
		"mp4":  {Formato: "mov,mp4,m4a,3gp,3g2,mj2", Video: "h264", Audio: "aac"},
		"webm": {Formato: "matroska,webm", Video: "vp9", Audio: "opus"},
		"mov":  {Formato: "mov,mp4,m4a,3gp,3g2,mj2", Marca: "qt", Video: "h264", Audio: "aac"},
		"mkv":  {Formato: "matroska,webm", Video: "h264", Audio: "aac"},
		"gif":  {Formato: "gif", Video: "gif"},
		"mp3":  {Formato: "mp3", Audio: "mp3"},
		"m4a":  {Formato: "mov,mp4,m4a,3gp,3g2,mj2", Marca: "M4A", Audio: "aac"},
		"opus": {Formato: "ogg", Audio: "opus"},
	}
	for _, f := range domain.Formatos() {
		t.Run(f.Format, func(t *testing.T) {
			cola, alm, v, j := convertir(ctx, t, original, f.Format)
			est := cola.terminados[j.ID]
			if est.Conversion == nil || est.Conversion.Fallo != "" {
				t.Fatalf("no terminó con su conversión: %+v (fallos %v)", est, cola.fallos)
			}
			clave := v.ID.String() + "/conversions/" + f.Fichero()
			datos, tipo, ok := alm.leer(tenancy.Tenant{Slug: v.Tenant}, clave)
			if !ok || tipo != f.ContentType || int64(len(datos)) != est.Conversion.Bytes || est.Conversion.Key != clave {
				t.Fatalf("subido %v %q %d bytes; anotado %+v", ok, tipo, len(datos), est.Conversion)
			}
			if est.HasAudio == nil || !*est.HasAudio || est.OriginalType == nil || *est.OriginalType != "video/mp4" {
				t.Fatalf("la sonda del original no se anotó: has_audio %v, tipo %v", est.HasAudio, est.OriginalType)
			}
			ruta := filepath.Join(t.TempDir(), f.Fichero())
			if err := os.WriteFile(ruta, datos, 0o600); err != nil {
				t.Fatal(err)
			}
			got := sondarSalida(t, ruta)
			q := quiere[f.Format]
			if got.Formato != q.Formato || got.Video != q.Video || got.Audio != q.Audio || (q.Marca != "" && got.Marca != q.Marca) {
				t.Fatalf("ffprobe dice %+v, quiero %+v", got, q)
			}
		})
	}
}

// Un original sin pista de audio: el solo audio termina `failed` con el motivo,
// sin ffmpeg y sin subir nada; el vídeo sí se convierte.
func TestConvertirSinAudio(t *testing.T) {
	ff := ffmpegDePruebas(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelar()
	ruta := filepath.Join(t.TempDir(), "mudo.mp4")
	correr(t, ff, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=320x240:rate=15", "-t", "2",
		"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", ruta)
	mudo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	cola, alm, v, j := convertir(ctx, t, mudo, "mp3")
	est := cola.terminados[j.ID]
	if est.Conversion == nil || est.Conversion.Fallo != domain.MotivoSinAudio || est.HasAudio == nil || *est.HasAudio {
		t.Fatalf("mp3 de un vídeo mudo: %+v", est)
	}
	if _, _, ok := alm.leer(tenancy.Tenant{Slug: v.Tenant}, v.ID.String()+"/conversions/mp3.mp3"); ok {
		t.Fatal("se subió un mp3 de un vídeo sin sonido")
	}
	cola, alm, v, j = convertir(ctx, t, mudo, "webm")
	est = cola.terminados[j.ID]
	if est.Conversion == nil || est.Conversion.Fallo != "" {
		t.Fatalf("webm de un vídeo mudo: %+v %v", est, cola.fallos)
	}
	if _, _, ok := alm.leer(tenancy.Tenant{Slug: v.Tenant}, est.Conversion.Key); !ok {
		t.Fatal("falta el webm")
	}
}

// En el servidor, el GIF son los primeros 60 s (max_seconds), aunque el vídeo
// dure más.
func TestElGIFSeQuedaEnSesentaSegundos(t *testing.T) {
	ff := ffmpegDePruebas(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancelar()
	ruta := filepath.Join(t.TempDir(), "largo.mp4")
	correr(t, ff, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=160x90:rate=10", "-t", "75",
		"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", ruta)
	largo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	cola, alm, v, j := convertir(ctx, t, largo, "gif")
	est := cola.terminados[j.ID]
	if est.Conversion == nil || est.Conversion.Fallo != "" {
		t.Fatalf("gif: %+v %v", est, cola.fallos)
	}
	datos, _, _ := alm.leer(tenancy.Tenant{Slug: v.Tenant}, est.Conversion.Key)
	salida := filepath.Join(t.TempDir(), "gif.gif")
	if err := os.WriteFile(salida, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	if d := sondarSalida(t, salida).Duracion; d < 55 || d > 60.5 {
		t.Fatalf("el GIF dura %.1f s; quiero los primeros 60", d)
	}
}
