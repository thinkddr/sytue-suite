// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// escritor hace ficheros ABR como los de verdad.
type escritor struct {
	b     []byte
	doble bool // las imágenes, de dos bytes por píxel
}

func (e *escritor) i16(v ...int) {
	for _, n := range v {
		e.b = binary.BigEndian.AppendUint16(e.b, uint16(n)) //nolint:gosec // con su signo
	}
}

func (e *escritor) i32(v ...int) {
	for _, n := range v {
		e.b = binary.BigEndian.AppendUint32(e.b, uint32(n)) //nolint:gosec // con su signo
	}
}

func (e *escritor) unicode(s string) {
	u := append(utf16.Encode([]rune(s)), 0)
	e.i32(len(u))
	for _, c := range u {
		e.i16(int(c))
	}
}

func (e *escritor) clave(s string) {
	if len(s) == 4 {
		e.i32(0)
	} else {
		e.i32(len(s))
	}
	e.b = append(e.b, s...)
}

// trozo escribe lo que mide y luego lo que hay; `hasta` lo completa con ceros.
func (e *escritor) trozo(hasta int, hacer func(*escritor)) {
	d := escritor{doble: e.doble}
	hacer(&d)
	e.i32(len(d.b))
	e.b = append(e.b, d.b...)
	for hasta > 0 && len(d.b)%hasta != 0 {
		e.b, d.b = append(e.b, 0), append(d.b, 0)
	}
}

type (
	par struct {
		k string
		v any
	}
	porciento float64
)

func (e *escritor) valor(v any) {
	tipo := func(s string) { e.b = append(e.b, s...) }
	switch v := v.(type) {
	case []par:
		tipo("Objc")
		e.objeto(v)
	case [][]par:
		tipo("VlLs")
		e.i32(len(v))
		for _, x := range v {
			e.valor(x)
		}
	case porciento:
		tipo("UntF#Prc")
		e.b = binary.BigEndian.AppendUint64(e.b, math.Float64bits(float64(v)))
	case float64:
		tipo("doub")
		e.b = binary.BigEndian.AppendUint64(e.b, math.Float64bits(v))
	case string:
		tipo("TEXT")
		e.unicode(v)
	case int:
		tipo("long")
		e.i32(v)
	case bool:
		tipo("bool")
		e.b = append(e.b, map[bool]byte{true: 1}[v])
	}
}

func (e *escritor) objeto(pares []par) {
	e.unicode("")
	e.clave("null")
	e.i32(len(pares))
	for _, p := range pares {
		e.clave(p.k)
		e.valor(p.v)
	}
}

// media es una imagen de 6×4 que tapa la mitad de la izquierda, en PackBits si va comprimida.
func (e *escritor) media(comprimida bool) {
	if e.doble {
		e.i32(0, 0, 4, 6)
		e.i16(16)
		e.b = append(e.b, 0)
		for range 4 {
			e.i16(32768, 32768, 32768, 0, 0, 0)
		}
		return
	}
	e.i32(10, 20, 14, 26)
	e.i16(8)
	if !comprimida {
		e.b = append(e.b, 0)
		for range 4 {
			e.b = append(e.b, 255, 255, 255, 0, 0, 0)
		}
		return
	}
	e.b = append(e.b, 1)
	e.i16(4, 6, 7, 4)
	e.b = append(e.b,
		0xfe, 255, 0xfe, 0, // tres iguales y tres iguales
		2, 255, 255, 255, 0xfe, 0,
		5, 255, 255, 255, 0, 0, 0,
		0xfe, 255, 0xfe, 0)
}

const idDeMuestra = "$01234567-89ab-cdef-0123-456789abcdef"

func nuevo(sub int, presets [][]par) []byte { return escritor{}.nuevo(sub, presets) }

func (e escritor) nuevo(sub int, presets [][]par) []byte {
	e.i16(6, sub)
	e.b = append(e.b, "8BIMsamp"...)
	e.trozo(0, func(e *escritor) {
		for _, comprimida := range []bool{true, false} {
			e.trozo(4, func(e *escritor) {
				id := idDeMuestra[:35] + map[bool]string{true: "1", false: "2"}[comprimida]
				e.b = append(append(e.b, byte(len(id))), id...)
				e.b = append(e.b, make([]byte, map[int]int{1: 47, 2: 301}[sub]-1-len(id))...)
				e.media(comprimida)
			})
		}
	})
	if presets != nil {
		e.b = append(e.b, "8BIMdesc"...)
		e.trozo(4, func(e *escritor) {
			e.i32(16)
			e.objeto([]par{{"Brsh", presets}})
		})
	}
	return e.b
}

func deVerdad() []byte {
	return nuevo(2, [][]par{
		{
			{"Nm  ", "Hojas\tsecas"},
			{"Brsh", []par{
				{"Dmtr", porciento(204.8)},
				{"Angl", porciento(30)},
				{"Rndn", porciento(50)},
				{"Spcn", porciento(125)},
				{"flipX", false},
				{"flipY", true},
				{"sampledData", idDeMuestra[:35] + "1"},
			}},
			{"useTipDynamics", true},
			{"szVr", []par{{"bVTy", 2}, {"jitter", porciento(0)}, {"Mnm ", porciento(20)}}},
			{"angleDynamics", []par{{"bVTy", 0}, {"jitter", porciento(40)}}},
			{"useScatter", true},
			{"scatterDynamics", []par{{"bVTy", 0}, {"jitter", porciento(100)}}},
			{"useColorDynamics", true},
			{"H   ", porciento(25)},
			{"Wtdg", true},
		},
		{
			{"Nm  ", "Redondo"},
			{"Brsh", []par{{"flipX", true}, {"Dmtr", 13.0}, {"Hrdn", porciento(75)}, {"Rndn", porciento(100)}, {"Spcn", porciento(25)}}},
			{"useTipDynamics", false},
			{"szVr", []par{{"bVTy", 2}}},
		},
		{{"Nm  ", "Sin su imagen"}, {"Brsh", []par{{"sampledData", "otra"}}}},
	})
}

func tapaLaMitad(t *testing.T, d model.Dibujo) {
	t.Helper()
	if d.Ancho != 6 || d.Alto != 4 || d.Color {
		t.Fatalf("la imagen es de %d×%d", d.Ancho, d.Alto)
	}
	for y := range 4 {
		for x := range 6 {
			if tapa := d.En(x, y)[3]; tapa != map[bool]float64{true: 1}[x < 3] {
				t.Fatalf("en %d,%d tapa %v", x, y, tapa)
			}
		}
	}
}

func TestLosPincelesABRNuevos(t *testing.T) {
	f, err := Leer(deVerdad())
	if err != nil || len(f.Pinceles) != 2 {
		t.Fatalf("%d pinceles, %v", len(f.Pinceles), err)
	}
	p := f.Pinceles[0]
	if p.Nombre != "Hojas secas" || p.Radio != 0.05 || p.Dureza != 1 {
		t.Errorf("%q, %v, %v", p.Nombre, p.Radio, p.Dureza)
	}
	tapaLaMitad(t, p.Punta.Dibujos[0])
	for nombre, v := range map[string]float64{"separa": 1.25, "angulo": -30, "redondez": 0.5, "mojado": 1} {
		if p.Punta.Param(nombre) != v {
			t.Errorf("%s = %v, y era %v", nombre, p.Punta.Param(nombre), v)
		}
	}
	if quiero := []model.Variacion{
		{Que: "tamanyo", Con: "presion", Cuanto: 0.8},
		{Que: "angulo", Con: "azar", Cuanto: 0.4},
		{Que: "x", Con: "azar", Cuanto: 0.5},
		{Que: "y", Con: "azar", Cuanto: 0.5},
		{Que: "tono", Con: "azar", Cuanto: 0.25},
	}; !slices.EqualFunc(p.Punta.Varia, quiero, func(a, b model.Variacion) bool {
		return a.Que == b.Que && a.Con == b.Con && a.Cuanto == b.Cuanto
	}) {
		t.Errorf("cambia %+v", p.Punta.Varia)
	}
	if r := f.Pinceles[1]; r.Dureza != 0.75 || r.Punta.Varia != nil || r.Punta.Dibujos != nil || r.Punta.Param("separa") != 0.25 {
		t.Errorf("el redondo es %+v", r)
	}
	// Sin sus ajustes, quedan las imágenes; en los dos formatos.
	for _, b := range [][]byte{nuevo(1, nil), nuevo(2, nil), escritor{doble: true}.nuevo(2, nil)} {
		f, err := Leer(b)
		if err != nil || len(f.Pinceles) != 2 {
			t.Fatalf("%d pinceles, %v", len(f.Pinceles), err)
		}
		for _, p := range f.Pinceles {
			tapaLaMitad(t, p.Punta.Dibujos[0])
		}
	}
}

func TestLosPincelesABRViejos(t *testing.T) {
	for _, version := range []int{1, 2} {
		var e escritor
		e.i16(version, 2, 1)
		e.trozo(0, func(e *escritor) {
			e.i32(0)
			e.i16(25, 40, 60, -45, 80)
		})
		e.i16(2)
		e.trozo(0, func(e *escritor) {
			e.i32(0)
			e.i16(50)
			if version == 2 {
				e.unicode("Sello")
			}
			e.b = append(e.b, 1)
			e.i16(0, 0, 0, 0)
			e.media(version == 2)
		})
		f, err := Leer(e.b)
		if err != nil || len(f.Pinceles) != 2 {
			t.Fatalf("versión %d: %+v, %v", version, f, err)
		}
		if p := f.Pinceles[0]; p.Dureza != 0.8 || p.Punta.Param("redondez") != 0.6 || p.Punta.Param("angulo") != 45 || p.Punta.Param("separa") != 0.25 {
			t.Errorf("versión %d: el redondo es %+v", version, p)
		}
		tapaLaMitad(t, f.Pinceles[1].Punta.Dibujos[0])
		if n := f.Pinceles[1].Nombre; version == 2 && n != "Sello" {
			t.Errorf("se llama %q", n)
		}
	}
}

func TestLoQueNoEsUnFicheroDePinceles(t *testing.T) {
	entero := deVerdad()
	for i := range entero {
		// Cortado por donde sea: o lo que traiga, o que no es.
		if f, err := Leer(entero[:i]); (err == nil) != (len(f.Pinceles) > 0) || (err != nil && !errors.Is(err, model.ErrInvalidInput)) {
			t.Fatalf("cortado en %d: %d pinceles, %v", i, len(f.Pinceles), err)
		}
	}
	for _, s := range []string{"", "{", "{}", `{"version":2,"pinceles":[{}]}`, `{"version":1,"pinceles":[]}`, `{"version":1,"pinceles":[{"punta":{"params":{"nada":1}}}]}`, "\x00\x06\x00\x02"} {
		if _, err := Leer([]byte(s)); !errors.Is(err, model.ErrInvalidInput) {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestUnaBibliotecaVuelveComoSeFue(t *testing.T) {
	f := Fichero{Version: 1, Nombre: "Mía", Pinceles: []Pincel{{
		Nombre: "Uno", Radio: 0.03, Dureza: 0.5,
		Punta: model.Punta{Params: map[string]float64{"separa": 0.2}, Dibujos: []model.Dibujo{{Serie: "tiza"}}},
	}}}
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	vuelve, err := Leer(b)
	if err != nil {
		t.Fatal(err)
	}
	if otra, err := json.Marshal(vuelve); err != nil || !bytes.Equal(otra, b) {
		t.Errorf("%s\n%s", otra, b)
	}
	// Lo que se sale de lo que se puede pintar se lleva a su sitio.
	vuelve, err = Leer([]byte(`{"version":1,"nombre":"` + strings.Repeat("ñ", 200) + `","pinceles":[{"radio":9,"dureza":-3}]}`))
	if err != nil || len([]rune(vuelve.Nombre)) != model.MaxNombre || vuelve.Pinceles[0].Radio != 0.5 || vuelve.Pinceles[0].Dureza != 0 {
		t.Errorf("%+v, %v", vuelve, err)
	}
}

func TestUnaImagenComoPunta(t *testing.T) {
	img := image.NewNRGBA(image.Rect(5, 5, 5+300, 5+150))
	for y := range 150 {
		for x := range 300 {
			c := color.NRGBA{A: 255} // negro
			if x >= 150 {
				c = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			}
			if y < 75 {
				c.R = 255
			}
			img.SetNRGBA(5+x, 5+y, c)
		}
	}
	d := DeImagen(img, false)
	if d.Ancho != 128 || d.Alto != 64 || d.En(10, 60)[3] != 1 || d.En(120, 60)[3] != 0 {
		t.Errorf("el sello es de %d×%d, y tapa %v y %v", d.Ancho, d.Alto, d.En(10, 60)[3], d.En(120, 60)[3])
	}
	c := DeImagen(img, true)
	if c.Ancho != 64 || c.Alto != 32 || c.En(2, 2) != [4]float64{1, 0, 0, 1} || c.En(60, 30) != [4]float64{1, 1, 1, 1} {
		t.Errorf("en color: %d×%d, %v, %v", c.Ancho, c.Alto, c.En(2, 2), c.En(60, 30))
	}
	for _, p := range []model.Dibujo{d, c} {
		if err := (model.Punta{Dibujos: []model.Dibujo{p}}).Valida(); err != nil {
			t.Error(err)
		}
	}
}

func FuzzLeer(f *testing.F) {
	f.Add(deVerdad())
	f.Add(nuevo(1, nil))
	f.Add([]byte("\x00\x01\x00\x01\x00\x01\x00\x00\x00\x0e\x00\x00\x00\x00\x00\x19\x00\x28\x00\x3c\x00\x00\x00\x50"))
	f.Add([]byte(`{"version":1,"pinceles":[{"nombre":"a","punta":{"dibujos":[{"serie":"tiza"}]}}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		x, err := Leer(b)
		if err != nil {
			return
		}
		for _, p := range x.Pinceles {
			if err := p.Punta.Valida(); err != nil || p.Radio < minRadio || p.Radio > maxRadio || p.Dureza < 0 || p.Dureza > 1 {
				t.Errorf("%+v, %v", p, err)
			}
		}
	})
}
