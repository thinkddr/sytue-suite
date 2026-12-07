// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/store"
)

// subidoYListo crea un vídeo, recibe su original con ese Content-Type y termina
// su subida como lo haría el transcodificador: `ready`, con lo que ocupa y lo que
// dijo ffprobe del audio y del contenedor.
func subidoYListo(ctx context.Context, t *testing.T, s *store.Store, tenant, owner, tipo string, conAudio bool) domain.Video {
	t.Helper()
	v := listo(ctx, t, s, tenant, owner, domain.VisibilityOrg, "")
	if _, err := s.RecibirOriginalDe(ctx, tenant, v.ID, v.ID.String()+"/original", 1000, tipo); err != nil {
		t.Fatalf("RecibirOriginalDe: %v", err)
	}
	j, err := s.Reclamar(ctx, "replica")
	if err != nil || j.Kind != domain.JobUpload {
		t.Fatalf("Reclamar la subida: %+v %v", j, err)
	}
	pre := v.ID.String() + "/"
	v, err = s.Terminar(ctx, j.ID, store.Estado{
		HlsKey: ptr(pre + "hls/master.m3u8"), WebmKey: ptr(pre + "webm/720p.webm"), PosterKey: ptr(pre + "poster.jpg"),
		BytesTotal: ptr(int64(1500)), HasAudio: ptr(conAudio), OriginalType: ptr("video/mp4"),
	})
	if err != nil || v.Status != domain.StatusReady {
		t.Fatalf("Terminar la subida: %+v %v", v, err)
	}
	return v
}

// conversionDe es la fila de ese formato en la lista del vídeo.
func conversionDe(ctx context.Context, t *testing.T, s *store.Store, tenant string, id uuid.UUID, formato string) (domain.Conversion, bool) {
	t.Helper()
	cs, err := s.Conversiones(ctx, tenant, id)
	if err != nil {
		t.Fatalf("Conversiones: %v", err)
	}
	for _, c := range cs.Items {
		if c.Format == formato {
			return c, true
		}
	}
	return domain.Conversion{}, false
}

// convertsActivos son los trabajos `convert` pendientes o en marcha del vídeo.
func convertsActivos(ctx context.Context, t *testing.T, s *store.Store, tenant string, id uuid.UUID) []domain.Job {
	t.Helper()
	js, err := s.TrabajosDelVideo(ctx, tenant, id)
	if err != nil {
		t.Fatal(err)
	}
	var out []domain.Job
	for _, j := range js {
		if j.Kind == domain.JobConvert && (j.Status == domain.JobPending || j.Status == domain.JobRunning) {
			out = append(out, j)
		}
	}
	return out
}

// formatoDelTrabajo es el payload.format de un `convert`.
func formatoDelTrabajo(t *testing.T, j domain.Job) string {
	t.Helper()
	var carga struct {
		Format string `json:"format"`
	}
	if err := json.Unmarshal(j.Payload, &carga); err != nil {
		t.Fatalf("payload %s: %v", j.Payload, err)
	}
	return carga.Format
}

func adelantarReintentos(ctx context.Context, t *testing.T, h *pgtest.Harness) {
	t.Helper()
	comoSuperusuario(ctx, t, h, `UPDATE transcode_jobs SET next_attempt_at = now() WHERE status = 'pending'`)
}

// El ciclo entero de las conversiones de un vídeo: se piden varias, se cuecen de
// una en una, `running` sale del trabajo, lo convertido suma y lo borrado resta.
func TestConversionesDeUnVideo(t *testing.T) {
	ctx := ctxCorto(t)
	s, h := montarConHarness(t)

	sinTerminar := listo(ctx, t, s, "acme", "ana", domain.VisibilityOrg, domain.StatusProcessing)
	if _, _, err := s.PedirConversion(ctx, "acme", sinTerminar.ID, "mp4"); !errors.Is(err, domain.ErrVideoNoListo) {
		t.Fatalf("convertir un vídeo sin terminar: %v", err)
	}
	if _, _, err := s.PedirConversion(ctx, "acme", uuid.New(), "mp4"); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("convertir un vídeo que no existe: %v", err)
	}

	v := subidoYListo(ctx, t, s, "acme", "ana", "video/quicktime", true)
	cs, err := s.Conversiones(ctx, "acme", v.ID)
	if err != nil || len(cs.Items) != 0 || cs.HasAudio == nil || !*cs.HasAudio {
		t.Fatalf("recién subido: %+v %v", cs, err)
	}
	// Gana el Content-Type de la subida; el del contenedor solo rellena un hueco.
	if cs.OriginalType != "video/quicktime" {
		t.Fatalf("tipo del original %q", cs.OriginalType)
	}
	if _, _, err := s.PedirConversion(ctx, "acme", v.ID, "avi"); !errors.Is(err, domain.ErrFormatoDesconocido) || !errors.Is(err, domain.ErrEntradaInvalida) {
		t.Fatalf("un formato fuera del CHECK: %v", err)
	}

	// Pedir encola; pedir otra vez devuelve la misma sin encolar.
	mp4, encolada, err := s.PedirConversion(ctx, "acme", v.ID, "mp4")
	if err != nil || !encolada || mp4.Status != domain.ConversionPendiente || mp4.Format != "mp4" || mp4.VideoID != v.ID {
		t.Fatalf("pedir mp4: %+v %v %v", mp4, encolada, err)
	}
	if again, encolada, err := s.PedirConversion(ctx, "acme", v.ID, "mp4"); err != nil || encolada || again.Status != domain.ConversionPendiente {
		t.Fatalf("pedir mp4 otra vez: %+v %v %v", again, encolada, err)
	}
	// Otra de otro formato se acepta, pero espera: un solo `convert` activo por vídeo.
	if mp3, encolada, err := s.PedirConversion(ctx, "acme", v.ID, "mp3"); err != nil || !encolada || mp3.Status != domain.ConversionPendiente {
		t.Fatalf("pedir mp3: %+v %v %v", mp3, encolada, err)
	}
	activos := convertsActivos(ctx, t, s, "acme", v.ID)
	if len(activos) != 1 || formatoDelTrabajo(t, activos[0]) != "mp4" {
		t.Fatalf("un solo convert, el del primero: %+v", activos)
	}

	// Lo reclama una réplica: la lista lo dice `running` y no se puede borrar.
	j, err := s.Reclamar(ctx, "replica")
	if err != nil || j.Kind != domain.JobConvert {
		t.Fatalf("reclamar el convert: %+v %v", j, err)
	}
	if c, _ := conversionDe(ctx, t, s, "acme", v.ID, "mp4"); c.Status != domain.ConversionEnCurso {
		t.Fatalf("mp4 en marcha: %+v", c)
	}
	if c, _ := conversionDe(ctx, t, s, "acme", v.ID, "mp3"); c.Status != domain.ConversionPendiente {
		t.Fatalf("mp3 espera: %+v", c)
	}
	if _, err := s.BorrarConversion(ctx, "acme", v.ID, "mp4"); !errors.Is(err, domain.ErrConversionEnCurso) {
		t.Fatalf("borrar la que se cuece: %v", err)
	}
	// Una que solo espera sí se borra, y se vuelve a pedir.
	if c, err := s.BorrarConversion(ctx, "acme", v.ID, "mp3"); err != nil || c.Format != "mp3" {
		t.Fatalf("borrar mp3 pendiente: %+v %v", c, err)
	}
	if _, ok := conversionDe(ctx, t, s, "acme", v.ID, "mp3"); ok {
		t.Fatal("mp3 borrada y sigue en la lista")
	}
	if _, _, err := s.PedirConversion(ctx, "acme", v.ID, "mp3"); err != nil {
		t.Fatal(err)
	}

	// Un convert no termina como un póster: sin su conversión es entrada inválida.
	if _, err := s.Terminar(ctx, j.ID, store.Estado{PosterKey: ptr("x")}); !errors.Is(err, domain.ErrEntradaInvalida) {
		t.Fatalf("terminar un convert sin conversión: %v", err)
	}
	clave := v.ID.String() + "/conversions/mp4.mp4"
	hecho, err := s.Terminar(ctx, j.ID, store.Estado{Conversion: &store.ResultadoConversion{Format: "mp4", Key: clave, Bytes: 500}, HasAudio: ptr(true)})
	if err != nil || hecho.BytesTotal != 2000 {
		t.Fatalf("terminar mp4: %+v %v", hecho, err)
	}
	if c, _ := conversionDe(ctx, t, s, "acme", v.ID, "mp4"); c.Status != domain.ConversionLista || c.Key != clave || c.Bytes != 500 {
		t.Fatalf("mp4 lista: %+v", c)
	}
	if n, err := s.BytesDeOrganizacion(ctx, "acme"); err != nil || n != 2000 {
		t.Fatalf("lo convertido cuenta en la cuota: %d %v", n, err)
	}
	// Al terminar una pasa la siguiente.
	activos = convertsActivos(ctx, t, s, "acme", v.ID)
	if len(activos) != 1 || formatoDelTrabajo(t, activos[0]) != "mp3" {
		t.Fatalf("tras mp4, mp3: %+v", activos)
	}
	// Pedir una lista no la rehace.
	if c, encolada, err := s.PedirConversion(ctx, "acme", v.ID, "mp4"); err != nil || encolada || c.Status != domain.ConversionLista {
		t.Fatalf("pedir una lista: %+v %v %v", c, encolada, err)
	}

	// mp3 agota sus intentos: la fila queda `failed` con el motivo, el vídeo no se toca.
	jm, err := s.Reclamar(ctx, "replica")
	if err != nil || jm.ID != activos[0].ID {
		t.Fatalf("reclamar mp3: %+v %v", jm, err)
	}
	for i := 1; i <= domain.MaxIntentos; i++ {
		if reintenta, err := s.Fallar(ctx, jm.ID, "ffmpeg: algo"); err != nil || !reintenta {
			t.Fatalf("fallo %d: %v %v", i, reintenta, err)
		}
		if c, _ := conversionDe(ctx, t, s, "acme", v.ID, "mp3"); c.Status != domain.ConversionPendiente {
			t.Fatalf("entre reintentos sigue pendiente: %+v", c)
		}
		adelantarReintentos(ctx, t, h)
		if _, err := s.Reclamar(ctx, "replica"); err != nil {
			t.Fatal(err)
		}
	}
	if reintenta, err := s.Fallar(ctx, jm.ID, "ffmpeg: códec"); err != nil || reintenta {
		t.Fatalf("último fallo: %v %v", reintenta, err)
	}
	if c, _ := conversionDe(ctx, t, s, "acme", v.ID, "mp3"); c.Status != domain.ConversionFallida || c.Failure != "ffmpeg: códec" {
		t.Fatalf("mp3 fallida: %+v", c)
	}
	if vv, _ := s.EnOrganizacion(ctx, "acme", v.ID); vv.Status != domain.StatusReady || vv.Failure != "" {
		t.Fatalf("una conversión fallida tocó el vídeo: %s %q", vv.Status, vv.Failure)
	}

	// Pedir una fallida la reencola limpia; si resulta que no hay audio, falla
	// sin reintentos y queda anotado que el vídeo no tiene sonido.
	c, encolada, err := s.PedirConversion(ctx, "acme", v.ID, "mp3")
	if err != nil || !encolada || c.Status != domain.ConversionPendiente || c.Failure != "" {
		t.Fatalf("reencolar mp3: %+v %v %v", c, encolada, err)
	}
	jm, err = s.Reclamar(ctx, "replica")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Terminar(ctx, jm.ID, store.Estado{Conversion: &store.ResultadoConversion{Format: "mp3", Fallo: domain.MotivoSinAudio}, HasAudio: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	c, _ = conversionDe(ctx, t, s, "acme", v.ID, "mp3")
	cs, _ = s.Conversiones(ctx, "acme", v.ID)
	if c.Status != domain.ConversionFallida || c.Failure != domain.MotivoSinAudio || cs.HasAudio == nil || *cs.HasAudio {
		t.Fatalf("sin audio: %+v has_audio=%v", c, cs.HasAudio)
	}
	if vv, _ := s.EnOrganizacion(ctx, "acme", v.ID); vv.BytesTotal != 2000 {
		t.Fatalf("una conversión fallida cambió lo que ocupa: %d", vv.BytesTotal)
	}

	// Rehacer las calidades mide sin conversions/ y les suma lo convertido.
	jq, err := s.Encolar(ctx, "acme", v.ID, domain.JobQualities, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reclamar(ctx, "replica"); err != nil {
		t.Fatal(err)
	}
	if vq, err := s.Terminar(ctx, jq.ID, store.Estado{BytesTotal: ptr(int64(1700)), Elegidas: v.Qualities}); err != nil || vq.BytesTotal != 2200 {
		t.Fatalf("calidades con una conversión: %+v %v", vq.BytesTotal, err)
	}
	// Un póster suma su diferencia sin pisar lo convertido.
	jp, err := s.Encolar(ctx, "acme", v.ID, domain.JobPoster, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reclamar(ctx, "replica"); err != nil {
		t.Fatal(err)
	}
	if vp, err := s.Terminar(ctx, jp.ID, store.Estado{PosterKey: ptr(v.ID.String() + "/poster-2.jpg"), BytesDelta: ptr(int64(-50))}); err != nil || vp.BytesTotal != 2150 {
		t.Fatalf("póster: %+v %v", vp.BytesTotal, err)
	}

	// Borrar una lista resta lo que ocupaba y devuelve la clave del fichero.
	borrada, err := s.BorrarConversion(ctx, "acme", v.ID, "mp4")
	if err != nil || borrada.Key != clave || borrada.Bytes != 500 {
		t.Fatalf("borrar mp4: %+v %v", borrada, err)
	}
	if vv, _ := s.EnOrganizacion(ctx, "acme", v.ID); vv.BytesTotal != 1650 {
		t.Fatalf("borrada y sigue contando: %d", vv.BytesTotal)
	}
	if _, err := s.BorrarConversion(ctx, "acme", v.ID, "mp4"); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("borrar dos veces: %v", err)
	}

	// Otra organización no ve ni toca nada.
	if _, err := s.Conversiones(ctx, "otra", v.ID); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("otra organización lee las conversiones: %v", err)
	}
	if _, _, err := s.PedirConversion(ctx, "otra", v.ID, "mp4"); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("otra organización convierte: %v", err)
	}
	if _, err := s.BorrarConversion(ctx, "otra", v.ID, "mp3"); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("otra organización borra: %v", err)
	}
}

// Un vídeo de antes de 0016: has_audio y el tipo nulos hasta que un trabajo los
// mira; el convert los rellena.
func TestConversionDeUnVideoDeAntes(t *testing.T) {
	ctx := ctxCorto(t)
	s, h := montarConHarness(t)
	v := listo(ctx, t, s, "acme", "ana", domain.VisibilityOrg, domain.StatusReady)
	comoSuperusuario(ctx, t, h, `UPDATE videos SET has_audio = NULL, original_type = NULL, bytes_original = 100, bytes_total = 300 WHERE id = $1`, v.ID)
	cs, err := s.Conversiones(ctx, "acme", v.ID)
	if err != nil || cs.HasAudio != nil || cs.OriginalType != "" {
		t.Fatalf("vídeo de antes: %+v %v", cs, err)
	}
	if _, _, err := s.PedirConversion(ctx, "acme", v.ID, "webm"); err != nil {
		t.Fatal(err)
	}
	j, err := s.Reclamar(ctx, "replica")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Terminar(ctx, j.ID, store.Estado{
		Conversion: &store.ResultadoConversion{Format: "webm", Key: v.ID.String() + "/conversions/webm.webm", Bytes: 7},
		HasAudio:   ptr(true), OriginalType: ptr("video/x-matroska"),
	}); err != nil {
		t.Fatal(err)
	}
	cs, _ = s.Conversiones(ctx, "acme", v.ID)
	if cs.HasAudio == nil || !*cs.HasAudio || cs.OriginalType != "video/x-matroska" {
		t.Fatalf("el convert no rellenó lo que faltaba: %+v", cs)
	}
}

// Lo que el transcodificador sube cuando el vídeo ya no está, o cuando la fila ya
// no lo espera, es ErrVideoCambio: quien llama borra el fichero. El trabajo se
// cierra igual.
func TestTerminarConversionQueYaNoSeEspera(t *testing.T) {
	ctx := ctxCorto(t)
	s, h := montarConHarness(t)
	for _, caso := range []string{"vídeo borrado", "fila borrada"} {
		t.Run(caso, func(t *testing.T) {
			v := listo(ctx, t, s, "acme", "ana", domain.VisibilityOrg, domain.StatusReady)
			if _, _, err := s.PedirConversion(ctx, "acme", v.ID, "gif"); err != nil {
				t.Fatal(err)
			}
			j, err := s.Reclamar(ctx, "replica")
			if err != nil {
				t.Fatal(err)
			}
			switch caso {
			case "vídeo borrado":
				if _, err := s.Borrar(ctx, "acme", v.ID); err != nil {
					t.Fatal(err)
				}
			case "fila borrada":
				// La fila desaparece con el trabajo en marcha (la API no lo deja:
				// conversion_running; aquí se fuerza para ver que Terminar lo tolera).
				comoSuperusuario(ctx, t, h, `DELETE FROM video_conversions WHERE video_id = $1`, v.ID)
			}
			_, err = s.Terminar(ctx, j.ID, store.Estado{Conversion: &store.ResultadoConversion{Format: "gif", Key: v.ID.String() + "/conversions/gif.gif", Bytes: 9}})
			if !errors.Is(err, store.ErrVideoCambio) {
				t.Fatalf("Terminar: %v", err)
			}
			if _, err := s.Terminar(ctx, j.ID, store.Estado{Conversion: &store.ResultadoConversion{Format: "gif"}}); !errors.Is(err, domain.ErrNoExiste) {
				t.Fatalf("el trabajo no quedó cerrado: %v", err)
			}
		})
	}
}

// La red del barrido: una pendiente que se quedó sin trabajo (el binario anterior
// reclamó su `convert` y lo dio por fallido sin tocar la fila) vuelve a la cola.
func TestConversionesSinTrabajo(t *testing.T) {
	ctx := ctxCorto(t)
	s, h := montarConHarness(t)
	v := listo(ctx, t, s, "acme", "ana", domain.VisibilityOrg, domain.StatusReady)
	otro := listo(ctx, t, s, "beta", "bea", domain.VisibilityOrg, domain.StatusReady)
	for _, x := range []domain.Video{v, otro} {
		if _, _, err := s.PedirConversion(ctx, x.Tenant, x.ID, "opus"); err != nil {
			t.Fatal(err)
		}
	}
	if xs, err := s.ConversionesSinTrabajo(ctx, 10); err != nil || len(xs) != 0 {
		t.Fatalf("con su trabajo en cola no hay nada que reanudar: %+v %v", xs, err)
	}
	comoSuperusuario(ctx, t, h, `UPDATE transcode_jobs SET status = 'failed', error = 'clase desconocida' WHERE kind = 'convert' AND video_id = $1`, v.ID)
	xs, err := s.ConversionesSinTrabajo(ctx, 10)
	if err != nil || len(xs) != 1 || xs[0].VideoID != v.ID || xs[0].Tenant != "acme" {
		t.Fatalf("sin trabajo: %+v %v", xs, err)
	}
	if ok, err := s.ReanudarConversiones(ctx, xs[0]); err != nil || !ok {
		t.Fatalf("reanudar: %v %v", ok, err)
	}
	if ok, err := s.ReanudarConversiones(ctx, xs[0]); err != nil || ok {
		t.Fatalf("reanudar dos veces encola dos: %v %v", ok, err)
	}
	if activos := convertsActivos(ctx, t, s, "acme", v.ID); len(activos) != 1 {
		t.Fatalf("tras reanudar: %+v", activos)
	}
	// Un vídeo borrado no se reanuda.
	comoSuperusuario(ctx, t, h, `UPDATE transcode_jobs SET status = 'failed' WHERE kind = 'convert'`)
	if _, err := s.Borrar(ctx, "beta", otro.ID); err != nil {
		t.Fatal(err)
	}
	xs, _ = s.ConversionesSinTrabajo(ctx, 10)
	for _, x := range xs {
		if x.VideoID == otro.ID {
			t.Fatal("se reanuda un vídeo borrado")
		}
	}
}

// Con el propietario en la bóveda (congelado), ninguna escritura llega a sus
// conversiones, ni siquiera con un rol que se salta la RLS: el disparador PST01
// también guarda video_conversions. Es lo que la API da como 409
// private_storage_frozen.
func TestConversionesCongeladasEnLaBoveda(t *testing.T) {
	f := newPrivateCastFixture(t)
	comoSuperusuario(f.ctx, t, f.h, `INSERT INTO video_conversions(tenant,owner_sub,video_id,format,status,storage_key,bytes) VALUES('t1','alice',$1,'mp4','ready',$2,3)`, f.video.ID, f.video.ID.String()+"/conversions/mp4.mp4")
	f.freeze(t)
	for _, query := range []string{
		`INSERT INTO video_conversions(tenant,owner_sub,video_id,format) VALUES('t1','alice','` + f.video.ID.String() + `','mp3')`,
		`UPDATE video_conversions SET status='failed' WHERE tenant='t1'`,
		`DELETE FROM video_conversions WHERE tenant='t1'`,
	} {
		err := f.h.PoolSinRLS(t).InMaintenanceTx(f.ctx, func(tx pgx.Tx) error { _, err := tx.Exec(f.ctx, query); return err })
		if !privateCastBlocked(err) {
			t.Fatalf("%s escapó de la bóveda: %v", query, err)
		}
	}
}
