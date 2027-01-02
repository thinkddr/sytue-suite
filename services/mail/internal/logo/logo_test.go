// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package logo

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestDominiosCompartidos recorre los mismos casos que la web
// (apps/frontend/apps/mail/src/lib/dominioRemitente.test.ts).
func TestDominiosCompartidos(t *testing.T) {
	datos, err := os.ReadFile("testdata/dominios.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Casos []struct {
			Correo  string  `json:"correo"`
			Dominio *string `json:"dominio"`
		} `json:"casos"`
	}
	if err := json.Unmarshal(datos, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range f.Casos {
		want := ""
		if c.Dominio != nil {
			want = *c.Dominio
		}
		if got := DeCorreo(c.Correo); got != want {
			t.Errorf("DeCorreo(%q) = %q, quiero %q", c.Correo, got, want)
		}
	}
}

func pngDe(t *testing.T, lado int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	for i := range img.Pix {
		img.Pix[i] = 0xc0
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func lado(t *testing.T, datos []byte) int {
	t.Helper()
	cfg, err := png.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("no es PNG: %v", err)
	}
	return max(cfg.Width, cfg.Height)
}

func TestDeclaradosOrdenaPorCalidad(t *testing.T) {
	html := `<head>
	  <link rel="icon" href="/favicon-16.png" sizes="16x16">
	  <link rel="shortcut icon" href="/favicon.svg" type="image/svg+xml">
	  <link rel="mask-icon" href="/mask.png">
	  <link rel="apple-touch-icon" href="touch.png">
	  <link rel="icon" sizes="96x96" href="https://cdn.x.com/i96.png?v=1&amp;b=2">
	  <link rel="icon" href="data:image/png;base64,AAAA">
	  <link rel="icon" href="http://x.com/inseguro.png" sizes="64x64">
	</head>`
	got := Declarados(html, "https://www.x.com/es/")
	want := []string{
		"https://cdn.x.com/i96.png?v=1&b=2",
		"https://www.x.com/es/touch.png",
		"https://www.x.com/favicon-16.png",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Declarados = %q\nquiero %q", got, want)
	}
}

func TestNormalizarReduceYDescartaLosPequenos(t *testing.T) {
	p, err := Normalizar(pngDe(t, 512))
	if err != nil {
		t.Fatal(err)
	}
	if l := lado(t, p); l != LadoMaximo {
		t.Fatalf("lado %d, quiero %d", l, LadoMaximo)
	}
	if _, err := Normalizar(pngDe(t, 16)); err == nil {
		t.Fatal("un icono de 16 px debería descartarse")
	}
	if _, err := Normalizar([]byte("<svg/>")); err == nil {
		t.Fatal("un SVG no es raster")
	}
}

// ico arma un .ico con una imagen PNG y otra DIB de 32 bits.
func ico(t *testing.T, pngLado, dibLado int) []byte {
	t.Helper()
	p := pngDe(t, pngLado)
	dib := make([]byte, 40+dibLado*dibLado*4)
	binary.LittleEndian.PutUint32(dib[0:], 40)
	binary.LittleEndian.PutUint32(dib[4:], uint32(dibLado))
	binary.LittleEndian.PutUint32(dib[8:], uint32(2*dibLado))
	binary.LittleEndian.PutUint16(dib[12:], 1)
	binary.LittleEndian.PutUint16(dib[14:], 32)
	for i := 40; i < len(dib); i += 4 {
		copy(dib[i:], []byte{0x10, 0x20, 0x30, 0xff}) // BGRA
	}
	var b bytes.Buffer
	b.Write([]byte{0, 0, 1, 0, 2, 0})
	off := 6 + 2*16
	for _, img := range [][]byte{p, dib} {
		e := make([]byte, 16)
		binary.LittleEndian.PutUint32(e[8:], uint32(len(img)))
		binary.LittleEndian.PutUint32(e[12:], uint32(off))
		b.Write(e)
		off += len(img)
	}
	b.Write(p)
	b.Write(dib)
	return b.Bytes()
}

func TestNormalizarLeeIcoEnPNGYEnDIB(t *testing.T) {
	// La mayor es la DIB de 48: se queda esa, con sus colores en su sitio.
	out, err := Normalizar(ico(t, 16, 48))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if l := max(img.Bounds().Dx(), img.Bounds().Dy()); l != 48 {
		t.Fatalf("lado %d, quiero 48", l)
	}
	if c := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA); c != (color.NRGBA{R: 0x30, G: 0x20, B: 0x10, A: 0xff}) {
		t.Fatalf("color %v: el DIB es BGRA", c)
	}
	// Y la mayor en PNG, cuando es la PNG.
	out, err = Normalizar(ico(t, 64, 16))
	if err != nil || lado(t, out) != 64 {
		t.Fatalf("ico con PNG de 64: %v", err)
	}
}

func TestBuscarPrefiereElDeclaradoYSaltaLosPequenos(t *testing.T) {
	var pedidas []string
	traer := func(_ context.Context, u string, _ int64) (Respuesta, error) {
		pedidas = append(pedidas, u)
		switch u {
		case "https://x.com/":
			return Respuesta{
				Cuerpo: []byte(`<link rel="icon" sizes="16x16" href="/p.png"><link rel="apple-touch-icon" href="/t.png">`),
				Tipo:   "text/html", URL: "https://www.x.com/",
			}, nil
		case "https://www.x.com/t.png": // declara 180 y resulta ser de 16: fuera
			return Respuesta{Cuerpo: pngDe(t, 16), Tipo: "image/png", URL: u}, nil
		case "https://www.x.com/apple-touch-icon.png":
			return Respuesta{Cuerpo: pngDe(t, 180), Tipo: "image/png", URL: u}, nil
		}
		return Respuesta{}, errors.New("404")
	}
	out, err := Buscar(context.Background(), "x.com", traer)
	if err != nil {
		t.Fatal(err)
	}
	if l := lado(t, out); l != LadoMaximo {
		t.Fatalf("lado %d", l)
	}
	want := []string{"https://x.com/", "https://www.x.com/t.png", "https://www.x.com/p.png", "https://www.x.com/apple-touch-icon.png"}
	if !reflect.DeepEqual(pedidas, want) {
		t.Fatalf("pedidas %q\nquiero %q", pedidas, want)
	}

	nada := func(context.Context, string, int64) (Respuesta, error) { return Respuesta{}, errors.New("404") }
	if _, err := Buscar(context.Background(), "x.com", nada); !errors.Is(err, ErrSinLogo) {
		t.Fatalf("sin nada: %v", err)
	}
}

func TestTraerSeguroNoSaleDeHTTPS(t *testing.T) {
	if _, err := TraerSeguro(context.Background(), "http://x.com/", 10); err == nil {
		t.Fatal("http debería rechazarse")
	}
	if _, err := TraerSeguro(context.Background(), "https://127.0.0.1/", 10); err == nil {
		t.Fatal("loopback debería bloquearse")
	}
}

func TestCacheUnaBusquedaPorDominio(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var llamadas atomic.Int32
		soltar := make(chan struct{})
		ahora := time.Unix(0, 0)
		c := &Cache{
			Ahora: func() time.Time { return ahora },
			Buscar: func(_ context.Context, d string) ([]byte, error) {
				llamadas.Add(1)
				<-soltar
				if d == "sin.com" {
					return nil, ErrSinLogo
				}
				return []byte("png"), nil
			},
		}
		var wg sync.WaitGroup
		res := make([][]byte, 4)
		for i := range res {
			wg.Go(func() { res[i] = c.Logo(context.Background(), "x.com") })
		}
		synctest.Wait()
		close(soltar)
		wg.Wait()
		for _, r := range res {
			if string(r) != "png" {
				t.Fatalf("resultado %q", r)
			}
		}
		if n := llamadas.Load(); n != 1 {
			t.Fatalf("%d búsquedas simultáneas, quiero 1", n)
		}
		c.Logo(context.Background(), "x.com")
		for range 2 {
			if c.Logo(context.Background(), "sin.com") != nil {
				t.Fatal("sin.com no tiene logo")
			}
		}
		if n := llamadas.Load(); n != 2 {
			t.Fatalf("%d búsquedas: el acierto y el fallo se recuerdan", n)
		}
		// El fallo caduca en un día; el acierto, no.
		ahora = ahora.Add(25 * time.Hour)
		c.Logo(context.Background(), "x.com")
		c.Logo(context.Background(), "sin.com")
		if n := llamadas.Load(); n != 3 {
			t.Fatalf("%d búsquedas tras un día, quiero 3", n)
		}
	})
}

func TestBuscarUsaWwwYManifestYMetadatos(t *testing.T) {
	// 1) Apex falla (p. ej. solo responde www.) y la portada declara un Web App Manifest
	// con iconos PNG de 192 px mientras el favicon en HTML es SVG.
	traer := func(_ context.Context, u string, _ int64) (Respuesta, error) {
		switch u {
		case "https://www.banco.es/":
			return Respuesta{
				Cuerpo: []byte(`<head>
					<link rel="icon" href="/favicon.svg" type="image/svg+xml">
					<link rel="manifest" href="/site.webmanifest">
				</head>`),
				Tipo: "text/html",
				URL:  u,
			}, nil
		case "https://www.banco.es/site.webmanifest":
			return Respuesta{
				Cuerpo: []byte(`{"icons":[
					{"src":"/mono.png","sizes":"192x192","purpose":"monochrome"},
					{"src":"/icon-512.png","sizes":"512x512","type":"image/png"},
					{"src":"/icon-192.png","sizes":"192x192","type":"image/png"}
				]}`),
				Tipo: "application/manifest+json",
				URL:  u,
			}, nil
		case "https://www.banco.es/icon-192.png":
			return Respuesta{Cuerpo: pngDe(t, 192), Tipo: "image/png", URL: u}, nil
		}
		return Respuesta{}, errors.New("404")
	}
	out, err := Buscar(context.Background(), "banco.es", traer)
	if err != nil {
		t.Fatalf("Buscar con www + manifest falló: %v", err)
	}
	if l := lado(t, out); l != LadoMaximo {
		t.Fatalf("lado %d, quiero %d", l, LadoMaximo)
	}

	// 2) `<link rel="fluid-icon">` y `<meta name="msapplication-TileImage">` se reconocen.
	got := Declarados(`<head>
		<meta name="msapplication-TileImage" content="/tile-144.png">
		<link rel="fluid-icon" href="/fluid.png">
	</head>`, "https://empresa.es/")
	want := []string{"https://empresa.es/tile-144.png", "https://empresa.es/fluid.png"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Declarados fluid/tile = %q, quiero %q", got, want)
	}

	// 3) Direcciones entre ángulos siguen extrayendo el dominio de la empresa.
	if d := DeCorreo(" <facturas@mail.mercadona.es> "); d != "mercadona.es" {
		t.Fatalf("DeCorreo con ángulos = %q, quiero mercadona.es", d)
	}
}

func icoConDIB(t *testing.T, dib []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	b.Write([]byte{0, 0, 1, 0, 1, 0})
	e := make([]byte, 16)
	binary.LittleEndian.PutUint32(e[8:], uint32(len(dib)))
	binary.LittleEndian.PutUint32(e[12:], 6+16)
	b.Write(e)
	b.Write(dib)
	return b.Bytes()
}

func TestNormalizarDecodificaIco24Y8BitsConMascara(t *testing.T) {
	// ICO de 32×32 a 24 bits (BGR) con esquina superior izquierda transparente en máscara AND.
	const w, h = 32, 32
	xorStride := ((w*24 + 31) / 32) * 4
	andStride := ((w + 31) / 32) * 4
	dib24 := make([]byte, 40+xorStride*h+andStride*h)
	binary.LittleEndian.PutUint32(dib24[0:], 40)
	binary.LittleEndian.PutUint32(dib24[4:], w)
	binary.LittleEndian.PutUint32(dib24[8:], 2*h)
	binary.LittleEndian.PutUint16(dib24[12:], 1)
	binary.LittleEndian.PutUint16(dib24[14:], 24)
	for y := range h {
		fila := dib24[40+y*xorStride:]
		for x := range w {
			copy(fila[x*3:], []byte{0x11, 0x22, 0x33}) // BGR
		}
	}
	// Fila superior (y=0 en imagen → fila h-1 en bottom-up): bit 0 transparente.
	dib24[40+xorStride*h+(h-1)*andStride] = 0x80
	out, err := Normalizar(icoConDIB(t, dib24))
	if err != nil {
		t.Fatalf("ICO 24 bits falló: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if c := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); c.A != 0 {
		t.Fatalf("píxel enmascarado 24 bits debía ser transparente: %+v", c)
	}
	if c := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA); c != (color.NRGBA{R: 0x33, G: 0x22, B: 0x11, A: 0xff}) {
		t.Fatalf("color 24 bits inesperado: %+v", c)
	}

	// ICO de 32×32 a 8 bits con paleta de 2 colores.
	xor8Stride := ((w*8 + 31) / 32) * 4
	dib8 := make([]byte, 40+2*4+xor8Stride*h+andStride*h)
	binary.LittleEndian.PutUint32(dib8[0:], 40)
	binary.LittleEndian.PutUint32(dib8[4:], w)
	binary.LittleEndian.PutUint32(dib8[8:], 2*h)
	binary.LittleEndian.PutUint16(dib8[12:], 1)
	binary.LittleEndian.PutUint16(dib8[14:], 8)
	binary.LittleEndian.PutUint32(dib8[32:], 2) // 2 colores en paleta
	copy(dib8[40:], []byte{0x44, 0x55, 0x66, 0})
	copy(dib8[44:], []byte{0xaa, 0xbb, 0xcc, 0})
	for y := range h {
		fila := dib8[48+y*xor8Stride:]
		for x := range w {
			fila[x] = 1
		}
	}
	out8, err := Normalizar(icoConDIB(t, dib8))
	if err != nil {
		t.Fatalf("ICO 8 bits falló: %v", err)
	}
	img8, err := png.Decode(bytes.NewReader(out8))
	if err != nil {
		t.Fatal(err)
	}
	if c := color.NRGBAModel.Convert(img8.At(5, 5)).(color.NRGBA); c != (color.NRGBA{R: 0xcc, G: 0xbb, B: 0xaa, A: 0xff}) {
		t.Fatalf("color 8 bits inesperado: %+v", c)
	}
}
