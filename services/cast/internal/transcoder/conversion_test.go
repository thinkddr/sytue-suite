// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package transcoder

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/store"
)

// Los argumentos de una conversión son los de la edición local con lo que el
// servidor exige a TODA entrada: la lista blanca delante de `-i` (FILE-12) y los
// hilos acotados; el GIF, solo su principio.
func TestArgsConversion(t *testing.T) {
	for _, f := range domain.Formatos() {
		args, err := argsConversion(entrada{ruta: "/tmp/t/entrada"}, "/tmp/t/salida/"+f.Fichero(), f, 2)
		if err != nil {
			t.Fatalf("%s: %v", f.Format, err)
		}
		i := slices.Index(args, "-i")
		if i < 0 || args[i+1] != "/tmp/t/entrada" || cuenta(args, "-i") != 1 {
			t.Fatalf("%s: una sola entrada, la del temporal: %v", f.Format, args)
		}
		antes := args[:i]
		if !contieneSeguidos(antes, "-protocol_whitelist", "file") || !contieneSeguidos(antes, "-format_whitelist", demuxersDeSubida) {
			t.Errorf("%s: sin la lista blanca de la subida delante de -i: %v", f.Format, args)
		}
		if !contieneSeguidos(antes, "-threads", "2") || !contieneSeguidos(args[i:], "-threads", "2") {
			t.Errorf("%s: los hilos van acotados en la entrada y en el codificador: %v", f.Format, args)
		}
		if t60 := contieneSeguidos(antes, "-t", "60.000"); t60 != (f.Format == "gif") {
			t.Errorf("%s: -t 60 solo para el GIF (%v): %v", f.Format, t60, args)
		}
		if args[len(args)-1] != "/tmp/t/salida/"+f.Fichero() || valorDe(args, "-f") == "" {
			t.Errorf("%s: la salida va al final y con su -f: %v", f.Format, args)
		}
	}
	// La grabación de un directo abre sus segmentos locales, nada de red.
	mp4, _ := domain.FormatoDe("mp4")
	args, err := argsConversion(entrada{ruta: "/tmp/t/grabacion/index.m3u8", hls: true}, "/tmp/t/salida/mp4.mp4", mp4, 2)
	if err != nil || !contieneSeguidos(args, "-protocol_whitelist", "file,crypto,data") || valorDe(args, "-allowed_extensions") != "ALL" {
		t.Fatalf("entrada HLS: %v %v", args, err)
	}
}

// El tipo del original sale del contenedor: un .mov no es un .mp4 aunque
// ffprobe los nombre igual.
func TestTipoDelOriginal(t *testing.T) {
	casos := map[string]string{"mp4_h264_1080p.json": "video/mp4", "mov_iphone_vertical.json": "video/quicktime", "webm_vp9_4k_sin_audio.json": "video/webm"}
	for fichero, quiere := range casos {
		s, err := parsearSonda(fixture(t, fichero))
		if err != nil {
			t.Fatal(err)
		}
		if got := tipoDelOriginal(s); got == nil || *got != quiere {
			t.Errorf("%s: %v, quiero %s", fichero, got, quiere)
		}
		if est := estadoDe(s); est.HasAudio == nil || *est.HasAudio != s.TieneAudio {
			t.Errorf("%s: has_audio %v, la sonda dice %v", fichero, est.HasAudio, s.TieneAudio)
		}
	}
}

func TestAtenderConversionQueNoPuedeEmpezar(t *testing.T) {
	ctx := context.Background()
	listo := videoDePrueba(domain.KindUpload)
	listo.Status = domain.StatusReady
	casos := []struct {
		nombre, carga, motivo string
	}{
		{"payload roto", `{"format": `, "payload de la conversión ilegible"},
		{"formato desconocido", `{"format": "avi"}`, domain.ErrFormatoDesconocido.Error()},
		{"sin original ni grabación", `{"format": "mp4"}`, ErrSinEntrada.Error()},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cola := nuevaColaFalsa()
			w := trabajadorDePrueba(cola, nuevoAlmacenFalso(), t.TempDir())
			w.cfg = configDe(t.TempDir())
			j := cola.encolar(listo, domain.JobConvert, c.carga)
			if _, err := w.unaVuelta(ctx); err != nil {
				t.Fatal(err)
			}
			if m := cola.fallos[j.ID]; !strings.Contains(m, c.motivo) {
				t.Fatalf("motivo %q, se esperaba que contuviera %q", m, c.motivo)
			}
		})
	}
}

// El fichero de una conversión que la store ya no quiere (el vídeo se borró, o
// la fila no lo esperaba) no se queda en el almacén; con otro error, sí (el
// trabajo se reintentará y lo sobrescribe).
func TestRetirarConversionSobrante(t *testing.T) {
	ctx := context.Background()
	alm := nuevoAlmacenFalso()
	w := trabajadorDePrueba(nuevaColaFalsa(), alm, t.TempDir())
	acme := tenancy.Tenant{Slug: "acme"}
	v := videoDePrueba(domain.KindUpload)
	clave := v.ID.String() + "/conversions/mp4.mp4"
	est := store.Estado{Conversion: &store.ResultadoConversion{Format: "mp4", Key: clave, Bytes: 3}}

	alm.poner(acme, clave, "video/mp4", []byte("abc"))
	w.retirarConversionSobrante(ctx, v, est, errors.New("postgres: connection refused"))
	if _, _, ok := alm.leer(acme, clave); !ok {
		t.Fatal("con la base caída el fichero se queda")
	}
	w.retirarConversionSobrante(ctx, v, est, store.ErrVideoCambio)
	if _, _, ok := alm.leer(acme, clave); ok {
		t.Fatal("la conversión sobrante sigue en el almacén")
	}
}
