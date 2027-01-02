// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"math"
	"reflect"
	"testing"
)

var (
	negro    = color.NRGBA{A: 255}
	amarillo = color.NRGBA{R: 250, G: 204, B: 21, A: 255}
)

func onda(y float32, ancho func(k float32) float32) []Punto {
	out := make([]Punto, 60)
	for i := range out {
		k := float32(i) / 59
		out[i] = Punto{100 + 800*k, y + 40*float32(math.Sin(float64(k)*12)), ancho(k)}
	}
	return out
}

func entero(float32) float32 { return 1 }

func deMuestra() Dibujo {
	return Dibujo{Ancho: AnchoHoja, Alto: 600, Trazos: []Trazo{
		{Color: negro, Grosor: 20, Puntos: onda(200, func(k float32) float32 { return 0.1 + 0.9*k })},
		{Color: amarillo, Grosor: 60, Rotulador: true, Puntos: onda(200, entero)},
		{Color: negro, Grosor: 12, Puntos: []Punto{{500, 450, 1}}},
	}}
}

func TestElPNGLlevaElDibujoYSeVeComoImagen(t *testing.T) {
	d := deMuestra()
	b, err := d.PNG()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("no se lee como un PNG corriente: %v", err)
	}
	if img.Bounds() != image.Rect(0, 0, 1600, 960) {
		t.Errorf("mide %v", img.Bounds())
	}
	otro, ok := Leer(b)
	if !ok || otro.Ancho != d.Ancho || otro.Alto != d.Alto || len(otro.Trazos) != 3 {
		t.Fatalf("vuelve %v: %+v", ok, otro)
	}
	for i, a := range d.Trazos {
		z := otro.Trazos[i]
		if z.Color != a.Color || z.Grosor != a.Grosor || z.Rotulador != a.Rotulador || len(z.Puntos) != len(a.Puntos) {
			t.Fatalf("el trazo %d vuelve distinto: %+v", i, z)
		}
		for k, p := range a.Puntos {
			q := z.Puntos[k]
			// Se guardan las diferencias: el redondeo no se puede ir acumulando.
			if math.Abs(float64(p.X-q.X)) > 0.051 || math.Abs(float64(p.Y-q.Y)) > 0.051 || math.Abs(float64(p.Ancho-q.Ancho)) > 0.0051 {
				t.Fatalf("el punto %d del trazo %d vuelve en %v y estaba en %v", k, i, q, p)
			}
		}
	}
	// Guardarlo otra vez sin tocarlo no lo cambia.
	b2, err := otro.PNG()
	if err != nil {
		t.Fatal(err)
	}
	if d3, _ := Leer(b2); !reflect.DeepEqual(otro, d3) {
		t.Error("abrir y guardar cambia el dibujo")
	}
}

func TestLoQueNoEsUnDibujoNoSeAbre(t *testing.T) {
	d := deMuestra()
	b, err := d.PNG()
	if err != nil {
		t.Fatal(err)
	}
	var liso bytes.Buffer
	if err := png.Encode(&liso, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	con := func(texto string) []byte {
		var z bytes.Buffer
		w := zlib.NewWriter(&z)
		_, _ = w.Write([]byte(texto))
		_ = w.Close()
		tr := binary.BigEndian.AppendUint32(nil, uint32(z.Len()))
		tr = append(append(tr, trozoPropio...), z.Bytes()...)
		tr = binary.BigEndian.AppendUint32(tr, crc32.ChecksumIEEE(tr[4:]))
		return append(append(append([]byte{}, liso.Bytes()[:cabeceraPNG]...), tr...), liso.Bytes()[cabeceraPNG:]...)
	}
	if _, ok := Leer(con(`{"v":1,"w":1000,"h":600,"t":[{"c":"#000000","g":40,"p":[1,1,100]}]}`)); !ok {
		t.Fatal("el ejemplo bueno no se abre")
	}
	tocado := bytes.Clone(b)
	tocado[cabeceraPNG+20] ^= 0xff
	for nombre, x := range map[string][]byte{
		"nada": nil, "otra imagen": liso.Bytes(), "un JPEG": []byte("\xff\xd8\xff\xe0 no"), "a medias": b[:cabeceraPNG+30], "estropeado": tocado,
		"de otra versión":      con(`{"v":2,"w":1000,"h":600,"t":[]}`),
		"hoja enorme":          con(`{"v":1,"w":1000000,"h":600,"t":[]}`),
		"hoja sin alto":        con(`{"v":1,"w":1000,"h":0,"t":[]}`),
		"color raro":           con(`{"v":1,"w":1000,"h":600,"t":[{"c":"rojo","g":40,"p":[1,1,100]}]}`),
		"sin grosor":           con(`{"v":1,"w":1000,"h":600,"t":[{"c":"#000000","g":0,"p":[1,1,100]}]}`),
		"sin puntos":           con(`{"v":1,"w":1000,"h":600,"t":[{"c":"#000000","g":40,"p":[]}]}`),
		"un punto a medias":    con(`{"v":1,"w":1000,"h":600,"t":[{"c":"#000000","g":40,"p":[1,1]}]}`),
		"un punto lejísimos":   con(`{"v":1,"w":1000,"h":600,"t":[{"c":"#000000","g":40,"p":[9000000000000000000,1,100]}]}`),
		"más ancho que entero": con(`{"v":1,"w":1000,"h":600,"t":[{"c":"#000000","g":40,"p":[1,1,900]}]}`),
	} {
		if _, ok := Leer(x); ok {
			t.Errorf("%s: se abre", nombre)
		}
	}
	if _, err := (Dibujo{Ancho: 1000}).PNG(); err == nil {
		t.Error("guarda una hoja sin alto")
	}
}

func TestPintarSigueLoApretadoYDejaLeerLoSubrayado(t *testing.T) {
	d := deMuestra()
	img := image.NewRGBA(image.Rect(0, 0, 1000, 600))
	d.Pintar(img)
	grueso := func(x int) (n int) {
		for y := range 400 {
			if c := img.RGBAAt(x, y); c.R < 90 && c.G < 90 && c.B < 90 {
				n++
			}
		}
		return n
	}
	if fino, ancho := grueso(140), grueso(860); fino < 1 || ancho < 3*fino {
		t.Errorf("apretando poco pinta %d y apretando mucho %d", fino, ancho)
	}
	// El rotulador va debajo aunque se haya pasado después.
	p := d.Trazos[0].Puntos[50]
	if c := img.RGBAAt(int(p.X), int(p.Y)); c != (color.RGBA{A: 255}) {
		t.Errorf("el rotulador ensucia la tinta: %v", c)
	}
	// Y donde se cruza consigo mismo no se marca.
	solo := Trazo{Color: amarillo, Grosor: 40, Rotulador: true, Puntos: []Punto{{100, 300, 1}, {500, 300, 1}, {300, 200, 1}, {300, 500, 1}}}
	limpio := image.NewRGBA(img.Rect)
	Dibujo{Ancho: 1000, Alto: 600, Trazos: []Trazo{solo}}.Pintar(limpio)
	vistos := map[color.RGBA]int{}
	for i := 0; i < len(limpio.Pix); i += 4 {
		vistos[color.RGBA{limpio.Pix[i], limpio.Pix[i+1], limpio.Pix[i+2], limpio.Pix[i+3]}]++
	}
	fuertes := 0
	for _, n := range vistos {
		if n > 1000 {
			fuertes++
		}
	}
	if fuertes != 2 { // el papel y el rotulador
		t.Errorf("hay %d colores lisos: %v", fuertes, vistos)
	}
	// A trozos queda como de una vez, salvo lo que redondea el rasterizador, que echa las cuentas
	// con enteros en una imagen pequeña y con decimales en una grande.
	parte := image.NewRGBA(image.Rect(0, 0, 200, 200))
	d.Trazos[0].Pintar(parte, 1, 700, 100)
	entera := image.NewRGBA(img.Rect)
	d.Trazos[0].Pintar(entera, 1, 0, 0)
	for y := range 200 {
		for x := range 200 {
			if a, b := parte.RGBAAt(x, y), entera.RGBAAt(700+x, 100+y); math.Abs(float64(a.A)-float64(b.A)) > 10 {
				t.Fatalf("en %d,%d hay %v y tendría que haber %v", x, y, a, b)
			}
		}
	}
}

func TestLaGomaTocaLoQuePisa(t *testing.T) {
	raya := Trazo{Color: negro, Grosor: 4, Puntos: []Punto{{100, 100, 1}, {300, 100, 1}}}
	for _, c := range []struct {
		a, b Punto
		toca bool
	}{
		{Punto{200, 50, 0}, Punto{200, 150, 0}, true}, // la cruza sin pararse encima
		{Punto{200, 111, 0}, Punto{200, 111, 0}, true},
		{Punto{200, 113, 0}, Punto{200, 113, 0}, false},
		{Punto{311, 100, 0}, Punto{311, 100, 0}, true},
		{Punto{330, 100, 0}, Punto{400, 100, 0}, false},
		{Punto{50, 50, 0}, Punto{80, 300, 0}, false},
	} {
		if v := raya.Toca(c.a, c.b, 10); v != c.toca {
			t.Errorf("de %v a %v: %v", c.a, c.b, v)
		}
	}
}

func TestAligerarNoPierdeNiElFinalNiLaPresion(t *testing.T) {
	ps := []Punto{{0, 0, .5}, {.1, 0, .5}, {.2, 0, .5}, {.3, 0, .9}, {.4, 0, .9}, {5, 0, .9}, {5.1, 0, .9}}
	quiero := []Punto{{0, 0, .5}, {.3, 0, .9}, {5, 0, .9}, {5.1, 0, .9}}
	if v := Aligerar(ps); !reflect.DeepEqual(v, quiero) {
		t.Errorf("queda %v", v)
	}
}

func FuzzLeer(f *testing.F) {
	b, _ := deMuestra().PNG()
	f.Add(b)
	f.Fuzz(func(_ *testing.T, b []byte) {
		if d, ok := Leer(b); ok {
			d.Pintar(image.NewRGBA(image.Rect(0, 0, 50, int(50*d.Alto/d.Ancho)+1)))
		}
	})
}
