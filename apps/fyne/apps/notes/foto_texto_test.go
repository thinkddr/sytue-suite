// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// medidasDe son las de la imagen guardada en un adjunto, y su formato.
func medidasDe(t *testing.T, a Adjunto) (int, int, string) {
	t.Helper()
	cfg, formato, err := image.DecodeConfig(strings.NewReader(mustContenido(t, a)))
	if err != nil {
		t.Fatalf("%s no se lee: %v", a.Name, err)
	}
	return cfg.Width, cfg.Height, formato
}

// jpegDeRuido es un JPEG que pesa lo que el de una cámara, con esa orientación en su EXIF.
func jpegDeRuido(t *testing.T, w, h int, orientacion uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, ruido(w, h, false), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	cabeza := fotoDeTelefono(t, 8, 8, orientacion)
	app1 := cabeza[2 : 4+int(cabeza[4])<<8+int(cabeza[5])]
	return append(append([]byte{0xff, 0xd8}, app1...), b.Bytes()[2:]...)
}

// TestUnaFotoDelTelefonoEntraEnElTexto: «Imagen…» mete la foto que no cabe como está, reducida y
// de pie, y la HEIC de un iPhone, como imagen. «Archivo…» no toca nada, y la que cabe tampoco.
//
// VISTO EN ROJO: la foto de una cámara se rechazaba por grande, y la HEIC entraba como un enlace
// a un fichero que casi nada abre.
func TestUnaFotoDelTelefonoEntraEnElTexto(t *testing.T) {
	p, _ := pantallaConServicio(t, nil, notaTexto("a", "Obra", ""))
	dir := t.TempDir()
	foto := jpegDeRuido(t, 3000, 2000, 6)
	if ocupaAdjunto(int64(len(foto))) <= MaxDatosNota {
		t.Fatalf("la prueba quiere una foto que no quepa: %d", len(foto))
	}
	grande := escribir(t, filepath.Join(dir, "IMG_1.jpg"), foto)

	as := p.leerLosQueCaben("a", []string{grande, grande}, true)
	if len(as) != 2 {
		t.Fatalf("de dos fotos entran %d", len(as))
	}
	an, al, formato := medidasDe(t, as[0])
	if formato != "jpeg" || al != LadoImagenNota || an >= al || as[0].Type != "image/jpeg" || as[0].Name != "IMG_1.jpg" {
		t.Errorf("la foto queda en %d×%d, %s, %q", an, al, formato, as[0].Name)
	}
	if as := p.leerLosQueCaben("a", []string{grande}, false); len(as) != 0 {
		t.Error("«Archivo…» ha cambiado el fichero elegido")
	}

	// testdata/iphone.heic es ruido(96, 64) por el codificador de h265. Guardada y no hecha aquí:
	// importarlo solo para esto lo haría dependencia directa (dependency-budget.tsv).
	crudo, err := os.ReadFile(filepath.Join("testdata", "iphone.heic"))
	if err != nil {
		t.Fatal(err)
	}
	iphone := escribir(t, filepath.Join(dir, "IMG_2.HEIC"), crudo)
	as = p.leerLosQueCaben("a", []string{iphone}, true)
	if len(as) != 1 || !esImagenEnLinea(as[0]) || as[0].Name != "IMG_2.jpg" {
		t.Fatalf("la HEIC entra como %+v", as)
	}
	if an, al, _ := medidasDe(t, as[0]); an != 96 || al != 64 {
		t.Errorf("la HEIC queda en %d×%d", an, al)
	}

	// La que cabe va como está, aunque sea más grande que LadoImagenNota.
	cabe := fotoDeTelefono(t, 3000, 1000, 6)
	as = p.leerLosQueCaben("a", []string{escribir(t, filepath.Join(dir, "cabe.jpg"), cabe)}, true)
	if len(as) != 1 || mustContenido(t, as[0]) != string(cabe) {
		t.Error("la foto que cabía ha cambiado")
	}
}

// TestUnGIFNoSeQuedaQuieto: reducirlo sería quedarse con su primera imagen sin decirlo. Si no
// cabe, no cabe.
func TestUnGIFNoSeQuedaQuieto(t *testing.T) {
	p, _ := pantallaConServicio(t, nil, notaTexto("a", "Obra", ""))
	var b bytes.Buffer
	if err := gif.Encode(&b, ruido(16, 16, false), nil); err != nil {
		t.Fatal(err)
	}
	// Bloque de comentario GIF89a (0x21 0xFE) antes del terminador (0x3B): GIF válido
	// que excede MaxDatosNota sin cuantizar 6,6 MP de ruido aleatorio.
	b.Truncate(b.Len() - 1)
	b.Write([]byte{0x21, 0xFE})
	bloque := bytes.Repeat([]byte{'g'}, 255)
	for ocupaAdjunto(int64(b.Len()+2)) <= MaxDatosNota {
		b.WriteByte(255)
		b.Write(bloque)
	}
	b.Write([]byte{0x00, 0x3B})
	if ocupaAdjunto(int64(b.Len())) <= MaxDatosNota {
		t.Fatalf("la prueba quiere un GIF que no quepa: %d", b.Len())
	}
	if as := p.leerLosQueCaben("a", []string{escribir(t, filepath.Join(t.TempDir(), "baile.gif"), b.Bytes())}, true); len(as) != 0 {
		t.Fatalf("entra como %s", as[0].Type)
	}
	if got := ultimoAviso(t, p).Titulo; got != p.tr.T("editor.attachTooLarge", nil) {
		t.Fatalf("avisa %q", got)
	}
}

// TestLaFotoReducidaSeGuardaDePie: la nota de imagen de Sytue Office reduce la foto grande, y al
// volver a guardarla se pierde el EXIF que decía cómo girarla: tiene que ir ya girada.
//
// VISTO EN ROJO: una foto vertical de un teléfono se quedaba tumbada para siempre.
func TestLaFotoReducidaSeGuardaDePie(t *testing.T) {
	ruta := escribir(t, filepath.Join(t.TempDir(), "retrato.jpg"), jpegDeRuido(t, 2400, 1600, 6))
	a, err := (&FicherosLocales{}).adjuntoDeFichero(t.Context(), ruta, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if an, al, _ := medidasDe(t, a); an >= al {
		t.Errorf("la foto vertical se guarda en %d×%d", an, al)
	}
}

// TestPegarUnaCapturaGrande: la de una pantalla de muchos puntos no cabe en PNG como está; entra
// reducida.
//
// VISTO EN ROJO: se rechazaba por grande.
func TestPegarUnaCapturaGrande(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, ruido(1600, 1000, false)); err != nil {
		t.Fatal(err)
	}
	if ocupaAdjunto(int64(b.Len())) <= MaxDatosNota {
		t.Fatalf("la prueba quiere una captura que no quepa: %d", b.Len())
	}
	p, falso := pantallaConServicio(t, map[string]string{
		"PUT /notes/a": `{"id":"a","notebook_id":"c1","kind":"text"}`,
	}, notaTexto("a", "Obra", ""))
	p.imagenDelPortapapeles = func(context.Context) ([]byte, error) { return b.Bytes(), nil }
	p.pegarImagenEnCuerpo("a", editorNotas(t, "<p></p>"))
	// Reducir y volver a comprimir 1600×1000 de ruido con -race son diez segundos en un
	// equipo libre, y más en el runner.
	esperarDurante(t, 2*time.Minute, func() bool { return slices.Contains(falso.rutas(), "PUT /notes/a") })
	datos, err := json.Marshal(falso.ultima(t, "PUT /notes/a")["data"])
	if err != nil {
		t.Fatal(err)
	}
	as := adjuntosDe(datos)
	if len(as) != 1 {
		t.Fatalf("van %d adjuntos", len(as))
	}
	if an, _, formato := medidasDe(t, as[0]); formato != "png" || an != LadoImagenNota*5/8 {
		t.Errorf("la captura queda en %d de ancho, %s", an, formato)
	}
}
