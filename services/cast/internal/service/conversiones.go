// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/media"
)

// Convertir a otro formato (ADR 0061, enmienda del 2026-12-06). Una conversión es
// una descarga: la ve y la pide quien puede descargar el original (el dueño
// abrió la descarga, o puede editar el vídeo), con sesión; la borra quien puede
// editarlo. El fichero sale del original en un trabajo `convert` de la cola, va
// a `<video_id>/conversions/<formato><ext>` y cuenta en la cuota como el resto
// del vídeo.

// Conversiones es lo que enseña la lista de formatos de un vídeo.
type Conversiones struct {
	Formatos []domain.Formato
	// OriginalExtension y OriginalNombre: el formato del original («.mov», «MOV»);
	// vacíos si no se sabe.
	OriginalExtension, OriginalNombre string
	Items                             []ItemDeConversion
	// HasAudio: false solo si se sabe que el original no tiene pista de audio.
	HasAudio bool
}

// ItemDeConversion es una conversión con su enlace de descarga (solo si está lista).
type ItemDeConversion struct {
	domain.Conversion
	DownloadURL string
}

// paraConvertir resuelve el vídeo y comprueba el permiso de las conversiones: el
// de descargar el original, con sesión, y el vídeo listo.
func (s *Servicio) paraConvertir(ctx context.Context, quien Quien, id uuid.UUID) (domain.Video, error) {
	if !quien.conSesion() {
		return domain.Video{}, domain.ErrProhibido
	}
	v, p, err := s.Resolver(ctx, quien, id)
	if err != nil {
		return domain.Video{}, err
	}
	if !v.DownloadEnabled && !p.Editar {
		return domain.Video{}, domain.ErrProhibido
	}
	if v.Status != domain.StatusReady {
		return domain.Video{}, domain.ErrVideoNoListo
	}
	return v, nil
}

// Conversiones lista las conversiones del vídeo y los formatos a los que se
// puede convertir.
func (s *Servicio) Conversiones(ctx context.Context, quien Quien, id uuid.UUID) (Conversiones, error) {
	v, err := s.paraConvertir(ctx, quien, id)
	if err != nil {
		return Conversiones{}, err
	}
	l, err := s.store.Conversiones(ctx, v.Tenant, v.ID)
	if err != nil {
		return Conversiones{}, err
	}
	out := Conversiones{Formatos: domain.Formatos(), HasAudio: l.HasAudio == nil || *l.HasAudio, Items: make([]ItemDeConversion, 0, len(l.Items))}
	out.OriginalExtension, out.OriginalNombre = domain.OriginalDe(l.OriginalType)
	for _, c := range l.Items {
		out.Items = append(out.Items, s.itemDe(v, c))
	}
	return out, nil
}

// maxMotivoConversion es cuánto motivo de fallo se enseña: una línea.
const maxMotivoConversion = 300

// itemDe pone el enlace firmado (alcance `original`) a la que está lista.
func (s *Servicio) itemDe(v domain.Video, c domain.Conversion) ItemDeConversion {
	it := ItemDeConversion{Conversion: c}
	if c.Status != domain.ConversionFallida {
		it.Failure = ""
	}
	if r := []rune(it.Failure); len(r) > maxMotivoConversion {
		it.Failure = string(r[:maxMotivoConversion-1]) + "…"
	}
	if c.Status == domain.ConversionLista {
		if f, ok := domain.FormatoDe(c.Format); ok {
			it.DownloadURL = s.firmante.URL(v.ID, media.RutaConversion(f.Fichero()))
		}
	}
	return it
}

// Convertir pide el vídeo en ese formato. encolada: se encoló ahora (202); si ya
// estaba pendiente, en marcha o lista, se devuelve como está (200). Una que
// falló se vuelve a encolar.
func (s *Servicio) Convertir(ctx context.Context, quien Quien, id uuid.UUID, formato string) (it ItemDeConversion, encolada bool, err error) {
	f, ok := domain.FormatoDe(formato)
	if !ok {
		return ItemDeConversion{}, false, domain.ErrFormatoDesconocido
	}
	v, err := s.paraConvertir(ctx, quien, id)
	if err != nil {
		return ItemDeConversion{}, false, err
	}
	l, err := s.store.Conversiones(ctx, v.Tenant, v.ID)
	if err != nil {
		return ItemDeConversion{}, false, err
	}
	for _, c := range l.Items {
		if c.Format == f.Format && c.Status != domain.ConversionFallida {
			return s.itemDe(v, c), false, nil
		}
	}
	if f.SoloAudio && l.HasAudio != nil && !*l.HasAudio {
		return ItemDeConversion{}, false, domain.ErrSinAudio
	}
	// Lo que va a ocupar no se sabe hasta convertir: basta con que quede algo
	// (como el póster). Lo que ocupe de verdad se declara al terminar.
	if err := s.comprobarCuota(ctx, quien, 1); err != nil {
		return ItemDeConversion{}, false, err
	}
	c, encolada, err := s.store.PedirConversion(ctx, v.Tenant, v.ID, f.Format)
	if err != nil {
		return ItemDeConversion{}, false, err
	}
	return s.itemDe(v, c), encolada, nil
}

// BorrarConversion quita una conversión (quien edita el vídeo): la fila, lo que
// ocupaba en bytes_total y el fichero. ErrConversionEnCurso si se está cociendo.
func (s *Servicio) BorrarConversion(ctx context.Context, quien Quien, id uuid.UUID, formato string) error {
	f, ok := domain.FormatoDe(formato)
	if !ok {
		return domain.ErrFormatoDesconocido
	}
	v, err := s.editable(ctx, quien, id)
	if err != nil {
		return err
	}
	c, err := s.store.BorrarConversion(ctx, v.Tenant, v.ID, f.Format)
	if err != nil {
		return err
	}
	// La fila ya no está: el fichero sobra pase lo que pase. Si el almacén no
	// contesta, se queda huérfano hasta que el vídeo se borre (el barrido purga el
	// prefijo entero) o se vuelva a convertir a ese formato, que lo sobrescribe.
	if c.Key != "" && s.objetos != nil {
		borrar, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		// La clave exacta como prefijo: nada más empieza por `…/conversions/mp4.mp4`.
		if err := s.objetos.DeletePrefix(borrar, v.Tenant, c.Key); err != nil {
			s.logger.Warn("cast: no se pudo borrar el fichero de la conversión", "video", v.ID, "formato", f.Format, "error", err)
		}
	}
	fondo := context.WithoutCancel(ctx)
	s.enFondo(func() { s.declararCuota(fondo, v.Tenant) })
	return nil
}

// reanudarConversiones encola el trabajo de los vídeos con conversiones
// pendientes que se quedaron sin él (store.ConversionesSinTrabajo); devuelve
// cuántos. Lo llama el barrido.
func (s *Servicio) reanudarConversiones(ctx context.Context, d datosDelBarrido, limite int) (int, error) {
	pendientes, err := d.ConversionesSinTrabajo(ctx, limite)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, x := range pendientes {
		ok, err := d.ReanudarConversiones(ctx, x)
		if err != nil {
			// Una sola no para la pasada (p. ej. el dueño acaba de congelar su fuente).
			s.logger.Warn("cast/barrido: no se pudo reanudar la conversión", "video", x.VideoID, "tenant", x.Tenant, "error", err)
			continue
		}
		if ok {
			n++
		}
	}
	return n, nil
}
