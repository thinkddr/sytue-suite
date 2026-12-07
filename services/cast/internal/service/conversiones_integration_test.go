// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// Las conversiones de punta a punta contra un PostgreSQL real, con el rol de la
// aplicación: quién las ve y las pide, el enlace que abre /media y lo que borra
// quien edita.
package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/cast/internal/domain"
	"git.sytue.eu/sytue/one/services/cast/internal/media"
	"git.sytue.eu/sytue/one/services/cast/internal/store"
)

// objetosQueSirven es el almacén en memoria que además devuelve lo guardado.
type objetosQueSirven struct {
	objetosEnMemoria
}

func (o *objetosQueSirven) Get(_ context.Context, tenant, key, _ string) (Fichero, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.datos[tenant+"/"+key]
	if !ok {
		return Fichero{}, domain.ErrNoExiste
	}
	return Fichero{Cuerpo: io.NopCloser(bytes.NewReader(b)), Tamano: int64(len(b))}, nil
}

func TestConversionesDePuntaAPunta(t *testing.T) {
	ctx := ctxDePrueba(t)
	b := nuevoBanco(t)
	obj := &objetosQueSirven{}
	svc := New(Deps{Store: b.st, Objetos: obj, Cuota: b.cu, Firmante: media.New("clave")})
	v := b.subido(ctx, t, "acme")

	// Procesando: ni se lista ni se pide.
	if _, err := svc.Conversiones(ctx, ana, v.ID); !errors.Is(err, domain.ErrVideoNoListo) {
		t.Fatalf("lista de un vídeo sin terminar: %v", err)
	}
	j, err := b.st.Reclamar(ctx, "replica")
	if err != nil {
		t.Fatal(err)
	}
	pre := Prefijo(v)
	if _, err := b.st.Terminar(ctx, j.ID, store.Estado{
		HlsKey: ptrDe(pre + "hls/master.m3u8"), BytesTotal: ptrDe(int64(3)),
		HasAudio: ptrDe(false), OriginalType: ptrDe("video/quicktime"),
	}); err != nil {
		t.Fatal(err)
	}

	// Sin sonido: el solo audio es 422 antes de encolar nada.
	if _, _, err := svc.Convertir(ctx, ana, v.ID, "opus"); !errors.Is(err, domain.ErrSinAudio) {
		t.Fatalf("opus sin sonido: %v", err)
	}
	it, encolada, err := svc.Convertir(ctx, ana, v.ID, "gif")
	if err != nil || !encolada || it.Status != domain.ConversionPendiente || it.DownloadURL != "" {
		t.Fatalf("pedir gif: %+v %v %v", it, encolada, err)
	}
	if _, encolada, err := svc.Convertir(ctx, ana, v.ID, "gif"); err != nil || encolada {
		t.Fatalf("pedir gif otra vez: %v %v", encolada, err)
	}
	l, err := svc.Conversiones(ctx, ana, v.ID)
	if err != nil || len(l.Formatos) != 8 || l.HasAudio || l.OriginalExtension != ".mov" || l.OriginalNombre != "MOV" || len(l.Items) != 1 {
		t.Fatalf("lista: %+v %v", l, err)
	}

	// Quien solo ve el vídeo no lo descarga: tampoco sus conversiones, hasta que
	// el dueño abre la descarga; y aun así no las borra. Otra organización no lo ve.
	luis := Quien{Sub: "luis", Tenant: "acme", Nombre: "Luis", Token: "tok"}
	if _, err := svc.Conversiones(ctx, luis, v.ID); !errors.Is(err, domain.ErrProhibido) {
		t.Fatalf("sin descarga: %v", err)
	}
	b.exec(ctx, t, `UPDATE videos SET download_enabled = true WHERE id = $1`, v.ID)
	if _, err := svc.Conversiones(ctx, luis, v.ID); err != nil {
		t.Fatalf("con descarga: %v", err)
	}
	if err := svc.BorrarConversion(ctx, luis, v.ID, "gif"); !errors.Is(err, domain.ErrProhibido) {
		t.Fatalf("borrar sin editar: %v", err)
	}
	pepe := Quien{Sub: "pepe", Tenant: "otra", Nombre: "Pepe", Token: "tok"}
	if _, _, err := svc.Convertir(ctx, pepe, v.ID, "mp4"); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("otra organización: %v", err)
	}

	// La hace el transcodificador; la lista da el enlace y /media la sirve con
	// él, pero no con uno de reproducir.
	jc, err := b.st.Reclamar(ctx, "replica")
	if err != nil || jc.Kind != domain.JobConvert {
		t.Fatalf("reclamar el convert: %+v %v", jc, err)
	}
	clave := pre + "conversions/gif.gif"
	if err := obj.Put(ctx, "acme", clave, strings.NewReader("GIF89a"), 6, "image/gif"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.st.Terminar(ctx, jc.ID, store.Estado{Conversion: &store.ResultadoConversion{Format: "gif", Key: clave, Bytes: 6}}); err != nil {
		t.Fatal(err)
	}
	l, _ = svc.Conversiones(ctx, luis, v.ID)
	if len(l.Items) != 1 || l.Items[0].Status != domain.ConversionLista || !strings.HasSuffix(l.Items[0].DownloadURL, "/conversions/gif.gif") {
		t.Fatalf("lista tras convertir: %+v", l.Items)
	}
	token := strings.Split(l.Items[0].DownloadURL, "/")[3]
	f, err := svc.Abrir(ctx, v.ID, token, "conversions/gif.gif", "")
	if err != nil {
		t.Fatalf("abrir la conversión: %v", err)
	}
	cuerpo, _ := io.ReadAll(f.Cuerpo)
	_ = f.Cuerpo.Close()
	if string(cuerpo) != "GIF89a" || f.ContentType != "image/gif" {
		t.Fatalf("servido %q como %q", cuerpo, f.ContentType)
	}
	if _, err := svc.Abrir(ctx, v.ID, media.New("clave").Emitir(v.ID, media.AlcanceVer), "conversions/gif.gif", ""); !errors.Is(err, domain.ErrNoExiste) {
		t.Fatalf("un token de ver abre la conversión: %v", err)
	}

	// Borrarla se lleva el fichero y lo que ocupaba, y se declara a Drive.
	if err := svc.BorrarConversion(ctx, ana, v.ID, "gif"); err != nil {
		t.Fatal(err)
	}
	svc.Esperar()
	// El único objeto del almacén era el GIF: borrarlo lo deja vacío.
	if obj.cuantos() != 0 {
		t.Fatalf("queda el fichero de la conversión: %d objetos", obj.cuantos())
	}
	if n, ok := b.cu.a("acme"); !ok || n != 3 {
		t.Fatalf("declarado a Drive: %d %v", n, ok)
	}
	if l, _ := svc.Conversiones(ctx, ana, v.ID); len(l.Items) != 0 {
		t.Fatalf("borrada y sigue: %+v", l.Items)
	}
}

func ptrDe[T any](v T) *T { return &v }
