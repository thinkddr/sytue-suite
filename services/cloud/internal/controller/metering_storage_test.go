// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// tamanos es un BucketMeter que contesta lo que se le dice; el que no está, falla.
type tamanos map[string]int64

func (m tamanos) BucketSize(_ context.Context, name string) (int64, error) {
	n, ok := m[name]
	if !ok {
		return 0, errors.New("no contesta")
	}
	return n, nil
}

func porMes(ws []store.StorageWindow) map[time.Month]float64 {
	out := map[time.Month]float64{}
	for _, w := range ws {
		out[w.From.Month()] += w.GBMonth
	}
	return out
}

func casi(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// 10 GB guardados un mes entero son 10 GB·mes, que es lo que se cobra, tenga el mes 28
// días o 31, y por muchas veces que pase el medidor.
//
// VISTO EN ROJO (2026-12-22): sin dividir por las horas del mes, febrero daba 6720.
func TestDiezGBTodoElMesSonDiezGBMes(t *testing.T) {
	desde := time.Date(2026, 1, 31, 23, 0, 0, 0, time.UTC)
	hasta := time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC) // con la última de marzo ya medida
	fs := &fakeCtrlStore{buckets: []store.StorageBucket{{ServiceID: uuid.New(), Bucket: "b", MeteredAt: desde}}}
	c := newTestController(fs, &recPlatform{}, nil)
	for now := desde; !now.After(hasta); now = now.Add(storageMeterTick) {
		if err := c.meterStorage(context.Background(), tamanos{"b": 10 * bytesPerGB}, now); err != nil {
			t.Fatal(err)
		}
	}
	mes := porMes(fs.almacen)
	if !casi(mes[time.February], 10) || !casi(mes[time.March], 10) {
		t.Errorf("GB·mes por mes: %v; quiero 10 en febrero y en marzo", mes)
	}
	for _, w := range fs.almacen {
		if w.From.Month() != w.To.Add(-time.Nanosecond).Month() {
			t.Errorf("el tramo %v–%v cruza de mes", w.From, w.To)
		}
	}
}

// Un bucket que no contesta no para a los demás, no cuenta como vacío y no pierde su
// ventana; una parada larga no se cobra hacia atrás.
func TestMeterStorageConFallosYParadas(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	caido, bien, reciente := uuid.New(), uuid.New(), uuid.New()
	hace := func(d time.Duration) time.Time { return now.Add(-d) }
	fs := &fakeCtrlStore{buckets: []store.StorageBucket{
		{ServiceID: caido, Bucket: "caido", MeteredAt: hace(10 * time.Hour)},
		{ServiceID: bien, Bucket: "bien", MeteredAt: hace(240 * time.Hour)},
		{ServiceID: reciente, Bucket: "reciente", MeteredAt: hace(time.Hour)},
	}}
	c := newTestController(fs, &recPlatform{}, nil)
	if err := c.meterStorage(context.Background(), tamanos{"bien": bytesPerGB, "reciente": bytesPerGB}, now); err != nil {
		t.Fatal(err)
	}
	if len(fs.almacen) != 1 || !fs.almacen[0].From.Equal(hace(storageMeterMaxWindow)) || !fs.almacen[0].To.Equal(now) {
		t.Fatalf("anotado %+v; quiero solo las últimas 24 h de «bien»", fs.almacen)
	}
	if !fs.buckets[0].MeteredAt.Equal(hace(10 * time.Hour)) {
		t.Error("el bucket que no contestó se dio por medido")
	}

	// Cuando contesta, entra la ventana entera.
	fs.almacen = nil
	if err := c.meterStorage(context.Background(), tamanos{"caido": bytesPerGB}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if len(fs.almacen) != 1 || !fs.almacen[0].From.Equal(hace(10*time.Hour)) {
		t.Fatalf("al volver, anotado %+v; quiero desde donde se quedó", fs.almacen)
	}
}

// Un bucket vacío no genera consumo, pero queda medido: si no, el primer fichero que se
// suba se cobraría desde antes de existir.
func TestMeterStorageBucketVacio(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	fs := &fakeCtrlStore{buckets: []store.StorageBucket{{ServiceID: uuid.New(), Bucket: "v", MeteredAt: now.Add(-8 * time.Hour)}}}
	c := newTestController(fs, &recPlatform{}, nil)
	if err := c.meterStorage(context.Background(), tamanos{"v": 0}, now); err != nil {
		t.Fatal(err)
	}
	if len(fs.almacen) != 0 || !fs.buckets[0].MeteredAt.Equal(now) {
		t.Errorf("anotado %+v, medido hasta %v", fs.almacen, fs.buckets[0].MeteredAt)
	}
}

// BucketSize cuenta lo que hay dentro de las carpetas y en todas las páginas, y si falla a
// mitad no devuelve lo contado hasta ahí.
//
// VISTO EN ROJO (2026-12-22): sin Recursive, S3 recibe `delimiter=/` y las carpetas llegan
// sin tamaño, «10 bytes; quiero 1110».
func TestBucketSizeCuentaLasCarpetas(t *testing.T) {
	rompe := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		objeto := func(k string, n int) string {
			return fmt.Sprintf(`<Contents><Key>%s</Key><Size>%d</Size><LastModified>2026-12-01T00:00:00.000Z</LastModified></Contents>`, k, n)
		}
		q := r.URL.Query()
		switch {
		case q.Get("delimiter") != "":
			_, _ = fmt.Fprint(w, `<ListBucketResult><IsTruncated>false</IsTruncated>`+objeto("a.txt", 10)+
				`<CommonPrefixes><Prefix>fotos/</Prefix></CommonPrefixes></ListBucketResult>`)
		case q.Get("continuation-token") == "":
			_, _ = fmt.Fprint(w, `<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>2</NextContinuationToken>`+
				objeto("a.txt", 10)+objeto("fotos/b.jpg", 100)+`</ListBucketResult>`)
		case rompe:
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, `<Error><Code>AccessDenied</Code><Message>x</Message></Error>`)
		default:
			_, _ = fmt.Fprint(w, `<ListBucketResult><IsTruncated>false</IsTruncated>`+objeto("fotos/2026/c.jpg", 1000)+`</ListBucketResult>`)
		}
	}))
	defer srv.Close()
	cfg := testCfg()
	cfg.S3Endpoint, cfg.S3Region, cfg.S3UseSSL = strings.TrimPrefix(srv.URL, "http://"), "fr-par", false
	cfg.S3AccessKey, cfg.S3SecretKey = "ak", "sk"
	p := &S3BucketProvisioner{cfg: cfg}
	if n, err := p.BucketSize(context.Background(), "sytue-app-x"); err != nil || n != 1110 {
		t.Errorf("%d bytes, %v; quiero 1110", n, err)
	}
	rompe = true
	if n, err := p.BucketSize(context.Background(), "sytue-app-x"); err == nil || n != 0 {
		t.Errorf("con un fallo en la segunda página: %d bytes, %v; quiero 0 y el error", n, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.BucketSize(ctx, "sytue-app-x"); err == nil {
		t.Error("cancelado a mitad, dio un tamaño por bueno")
	}
}
