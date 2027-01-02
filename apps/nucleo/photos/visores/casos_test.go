// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package visores

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"os"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

const ficheroDeCasos = "testdata/casos.json"

// Los casos que cuenta y dice igual la web (`editor/visores.test.ts`).
type casos struct {
	Cuentas []casoDeCuenta `json:"cuentas"`
	Colores []casoDeColor  `json:"colores"`
}

type casoDeCuenta struct {
	Ancho   int     `json:"ancho"`
	Pixeles []int   `json:"pixeles"`
	Coge    *cogido `json:"coge,omitempty"`
	Cuantos int     `json:"cuantos"`
	// Medidas son las de los cuatro canales, y Hasta, lo que hay hasta el tono 100 en cada uno.
	Medidas [cuantosCanales]Medidas `json:"medidas"`
	Hasta   [cuantosCanales]float64 `json:"hasta"`
}

type cogido struct {
	Ancho int   `json:"ancho"`
	Tapa  []int `json:"tapa"`
}

type casoDeColor struct {
	Color [3]uint8 `json:"color"`
	// Dichos son los de cada manera, en su orden.
	Dichos [][]Valor `json:"dichos"`
}

func enBytes(v []int) []uint8 {
	sale := make([]uint8, len(v))
	for i, x := range v {
		sale[i] = uint8(x) //nolint:gosec // G115: son de 0 a 255
	}
	return sale
}

func (c *casoDeCuenta) contar() {
	foto := &image.NRGBA{Pix: enBytes(c.Pixeles), Stride: 4 * c.Ancho, Rect: image.Rect(0, 0, c.Ancho, len(c.Pixeles)/4/c.Ancho)}
	var coge *image.Alpha
	if c.Coge != nil {
		coge = &image.Alpha{Pix: enBytes(c.Coge.Tapa), Stride: c.Coge.Ancho, Rect: image.Rect(0, 0, c.Coge.Ancho, len(c.Coge.Tapa)/c.Coge.Ancho)}
	}
	n := Contar(foto, coge)
	c.Cuantos = n.Pixeles
	for canal := range c.Medidas {
		m := n.Medir(canal)
		m.Media, m.Desviacion = redondo(m.Media), redondo(m.Desviacion)
		c.Medidas[canal], c.Hasta[canal] = m, redondo(n.Hasta(canal, 100))
	}
}

func redondo(v float64) float64 { return math.Round(v*1e6)/1e6 + 0 }

func TestCasosCompartidos(t *testing.T) {
	azar := rand.New(rand.NewPCG(7, 7)) //nolint:gosec // G404: son casos de prueba
	var c casos
	alAzar := func(n int) []int {
		v := make([]int, n)
		for i := range v {
			v[i] = azar.IntN(256)
		}
		return v
	}
	for _, suyo := range []casoDeCuenta{
		{Ancho: 4, Pixeles: alAzar(4 * 4 * 3)},
		{Ancho: 6, Pixeles: alAzar(6 * 4 * 5), Coge: &cogido{3, alAzar(3 * 2)}},
		{Ancho: 2, Pixeles: alAzar(2 * 4 * 2), Coge: &cogido{5, alAzar(5 * 5)}},
		{Ancho: 2, Pixeles: []int{252, 252, 252, 255, 60, 60, 60, 1}},
		{Ancho: 1, Pixeles: []int{1, 2, 3, 0}},
	} {
		suyo.contar()
		c.Cuentas = append(c.Cuentas, suyo)
	}
	for _, x := range [][3]uint8{{0, 0, 0}, {255, 255, 255}, {128, 128, 128}, {255, 0, 0}, {0, 128, 255}, {12, 200, 31}, {3, 2, 1}, {224, 172, 140}} {
		suyo := casoDeColor{Color: x}
		for modelo := range model.EnTinta + 1 {
			v := Valores(modelo, color.NRGBA{R: x[0], G: x[1], B: x[2], A: 255})
			for i := range v {
				v[i].Cuanto = redondo(v[i].Cuanto)
			}
			suyo.Dichos = append(suyo.Dichos, v)
		}
		c.Colores = append(c.Colores, suyo)
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')
	if os.Getenv("ACTUALIZAR_VISORES") != "" {
		if err := os.WriteFile(ficheroDeCasos, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if guardado, err := os.ReadFile(ficheroDeCasos); err != nil || !bytes.Equal(guardado, b) {
		t.Fatalf("los casos no son los de ahora (%v): ACTUALIZAR_VISORES=1", err)
	}
}

// Los de libro, a mano.
func TestDecirUnColor(t *testing.T) {
	rojo := color.NRGBA{R: 255, A: 255}
	for modelo, quiero := range [][]Valor{
		model.EnRGB:         {{"R", 255, ""}, {"G", 0, ""}, {"B", 0, ""}},
		model.EnTantos:      {{"R", 100, "%"}, {"G", 0, "%"}, {"B", 0, "%"}},
		model.EnHexadecimal: {{"#FF0000", 0, ""}},
		model.EnTSL:         {{"H", 0, "°"}, {"S", 100, "%"}, {"L", 50, "%"}},
		model.EnLab:         {{"L", 53.24, ""}, {"a", 80.09, ""}, {"b", 67.2, ""}},
		model.EnCMYK:        {{"C", 0, "%"}, {"M", 100, "%"}, {"Y", 100, "%"}, {"K", 0, "%"}},
		model.EnGris:        {{"L", 21.26, "%"}},
		model.EnTinta:       {{"CMYK", 200, "%"}},
	} {
		v := Valores(modelo, rojo)
		if len(v) != len(quiero) {
			t.Fatalf("el modelo %d da %v", modelo, v)
		}
		for i := range v {
			if v[i].Letra != quiero[i].Letra || v[i].Unidad != quiero[i].Unidad || math.Abs(v[i].Cuanto-quiero[i].Cuanto) > 0.01 {
				t.Errorf("el modelo %d da %v; quiero %v", modelo, v[i], quiero[i])
			}
		}
	}
}
