// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package transcoder

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/conversor"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/media"
	"git.sytue.eu/sytue/one/services/cast/internal/service"
	"git.sytue.eu/sytue/one/services/cast/internal/store"
)

// cargaConversion es el payload de un trabajo `convert`: el formato de la tabla
// (domain.Formatos).
type cargaConversion struct {
	Format string `json:"format"`
}

// procesarConversion es `convert`: el original (o, en un directo grabado, su
// HLS) pasado a otro formato con los argumentos de la edición local
// (apps/nucleo/local/conversor), más lo que el servidor exige a toda entrada: la
// lista blanca de protocolos y demultiplexores delante de `-i` (FILE-12) y los
// hilos acotados. Sube a `<video_id>/conversions/<formato><ext>` con su
// Content-Type; la store marca la fila y suma lo que ocupa.
//
// Pedir solo el audio de un vídeo sin pista de audio no es un fallo que se
// reintente: el trabajo termina con la fila `failed` y el motivo, y el vídeo
// queda anotado sin sonido (la lista ya no lo ofrece).
func (w *trabajador) procesarConversion(ctx context.Context, t tenancy.Tenant, j domain.Job, v domain.Video, dir, salida string) (resultado, error) {
	var carga cargaConversion
	if err := json.Unmarshal(j.Payload, &carga); err != nil {
		return resultado{}, fmt.Errorf("payload de la conversión ilegible: %w", err)
	}
	f, ok := domain.FormatoDe(carga.Format)
	if !ok {
		return resultado{}, fmt.Errorf("%w: %q", domain.ErrFormatoDesconocido, carga.Format)
	}
	var e entrada
	switch {
	case v.OriginalKey != "":
		e = entrada{ruta: filepath.Join(dir, ficheroEntrada)}
		if _, err := w.descargarA(ctx, t, v.OriginalKey, e.ruta); err != nil {
			return resultado{}, err
		}
	case v.HlsKey != "":
		g, err := w.descargarGrabacion(ctx, t, v.HlsKey, filepath.Join(dir, subdirGrabacion), 0)
		if err != nil {
			return resultado{}, err
		}
		e = entrada{ruta: g.playlist, hls: true}
	default:
		return resultado{}, ErrSinEntrada
	}
	s, err := w.sondear(ctx, e)
	if err != nil {
		return resultado{}, err
	}
	est := store.Estado{HasAudio: ptr(s.TieneAudio)}
	if !e.hls {
		est.OriginalType = tipoDelOriginal(s)
	}
	if f.SoloAudio && !s.TieneAudio {
		est.Conversion = &store.ResultadoConversion{Format: f.Format, Fallo: domain.MotivoSinAudio}
		return resultado{estado: est}, nil
	}
	fichero := filepath.Join(salida, f.Fichero())
	args, err := argsConversion(e, fichero, f, w.cfg.TranscoderThreads)
	if err != nil {
		return resultado{}, err
	}
	if err := w.ejecutar(ctx, "convert "+f.Format, args); err != nil {
		return resultado{}, err
	}
	clave := service.Prefijo(v) + media.RutaConversion(f.Fichero())
	n, err := w.subirFichero(ctx, t, fichero, clave)
	if err != nil {
		return resultado{}, fmt.Errorf("subir %q: %w", clave, err)
	}
	est.Conversion = &store.ResultadoConversion{Format: f.Format, Key: clave, Bytes: n}
	return resultado{estado: est, bytesDerivadas: n}, nil
}

// argsConversion son los argumentos del conversor compartido con las opciones
// del servidor: la lista blanca de la entrada y sus hilos delante de `-i`, los
// hilos del codificador y el tope de duración del formato (el GIF).
func argsConversion(e entrada, salida string, f domain.Formato, hilos int) ([]string, error) {
	o := conversor.Opciones{
		AntesDeEntrada: append([]string{"-threads", strconv.Itoa(hilos)}, e.argsProtocolo()...),
		Hilos:          hilos,
	}
	if f.MaxSegundos > 0 {
		o.MaxDuracion = time.Duration(f.MaxSegundos) * time.Second
	}
	return conversor.ArgumentosCon(e.ruta, salida, f.Conversor, o)
}
