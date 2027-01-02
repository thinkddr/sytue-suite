// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// enCasos es un gesto y el trazo en el que queda: los lee también `editor/captura.test.ts`.
type enCasos struct {
	Modo    int         `json:"modo"`
	Largo   float64     `json:"largo"`
	Radio   float64     `json:"radio"`
	Canales []string    `json:"canales"`
	Foto    [2]float64  `json:"foto"`
	Pulsos  [][]float64 `json:"pulsos"` // x, y, t y un número por canal
	Linea   []byte      `json:"linea"`
	Lleva   any         `json:"lleva"`
}

const ficheroDeCaptura = "testdata/captura.json"

func (c enCasos) trazo() model.Trazo {
	m := Capturar(c.Modo, c.Largo, c.Radio, c.Canales)
	for _, v := range c.Pulsos {
		p := Pulso{X: v[0], Y: v[1], T: v[2], Canales: map[string]float64{}}
		for i, n := range c.Canales {
			p.Canales[n] = v[3+i]
		}
		m.Mover(p)
	}
	m.Acabar()
	return m.EnTrazo(model.Trazo{Radio: c.Radio, Dureza: 1}, c.Foto)
}

// gesto es una mano que hace una curva y tiembla, y a la mitad da media vuelta.
func gesto(n, canales int, temblor float64) (pulsos [][]float64) {
	redondo := func(v float64) float64 { return math.Round(v*1e5) / 1e5 }
	for i := range n {
		s := float64(i) / float64(n-1)
		x := 0.1 + 0.8*s
		if s > 0.6 {
			x = 0.58 - 0.8*(s-0.6)
		}
		tiembla := func(k int) float64 { return temblor * (azar.En(i, k, 7) - 0.5) }
		v := make([]float64, 0, 3+canales)
		v = append(v, redondo(x+tiembla(0)), redondo(0.3+0.2*math.Sin(9*s)+tiembla(1)), redondo(0.008*float64(i)*(1+s)))
		for c := range canales {
			v = append(v, redondo(math.Abs(math.Sin(float64(c+2)*s*math.Pi))))
		}
		pulsos = append(pulsos, v)
	}
	return pulsos
}

func TestLaManoSeGuardaIgualQueEnElNavegador(t *testing.T) {
	casos := []enCasos{
		{Radio: 0.02, Foto: [2]float64{3000, 2000}, Pulsos: gesto(120, 0, 0)},
		{Radio: 0.002, Foto: [2]float64{2000, 3000}, Pulsos: gesto(200, 0, 0.004)},
		{Radio: 0.02, Foto: [2]float64{1, 1}, Canales: []string{"presion", "inclinacion"}, Pulsos: gesto(90, 2, 0.002)},
		{Radio: 0.02, Foto: [2]float64{3000, 2000}, Canales: []string{"velocidad", "presion"}, Pulsos: gesto(90, 2, 0)},
		{Modo: Cuerda, Largo: 0.05, Radio: 0.01, Foto: [2]float64{3000, 2000}, Pulsos: gesto(150, 0, 0.02)},
		{Modo: Ventana, Largo: 12, Radio: 0.01, Foto: [2]float64{3000, 2000}, Canales: []string{"presion"}, Pulsos: gesto(150, 1, 0.02)},
		{Radio: 0.02, Foto: [2]float64{3, 2}, Pulsos: [][]float64{{0.5, 0.25, 0}}},
		{Modo: Ventana, Largo: 5, Radio: 0.02, Foto: [2]float64{3, 2}, Pulsos: [][]float64{{0.5, 0.25, 0}, {0.5, 0.25, 0}, {-0.9, 0.3, 1}}},
	}
	for i := range casos {
		x := casos[i].trazo()
		casos[i].Linea, casos[i].Lleva = x.Linea, x.Canales
	}
	b, err := json.Marshal(casos)
	if err != nil {
		t.Fatal(err)
	}
	b = append(bytes.ReplaceAll(b, []byte(`},{"modo"`), []byte("},\n{\"modo\"")), '\n')
	if os.Getenv("ACTUALIZAR_CAPTURA") != "" {
		if err := os.WriteFile(ficheroDeCaptura, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	guardado, err := os.ReadFile(ficheroDeCaptura)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, guardado) {
		t.Errorf("la mano ya no se guarda igual: ACTUALIZAR_CAPTURA=1 lo reescribe, y el navegador lo comprueba")
	}
}

func TestLaCapturaNoPierdeLaLineaNiCambiaLoDado(t *testing.T) {
	pulsos := gesto(400, 1, 0.001)
	c := Capturar(SinEstabilizar, 0, 0.02, []string{"presion"})
	var antes []Pulso
	for i, v := range pulsos {
		c.Mover(Pulso{X: v[0], Y: v[1], T: v[2], Canales: map[string]float64{"presion": v[3]}})
		// Menos el último, que es donde está la mano, y el que llevaba hasta ella.
		if n := len(antes) - 2; n > 0 && !reflect.DeepEqual(antes[:n], c.Puntos()[:n]) {
			t.Fatalf("en el punto %d ha cambiado lo que ya estaba pintado", i)
		}
		antes = c.Puntos()
	}
	quedan := c.Puntos()
	if len(quedan) > len(pulsos)/4 {
		t.Errorf("quedan %d puntos de %d", len(quedan), len(pulsos))
	}
	for _, v := range pulsos {
		cerca := math.Inf(1)
		for i := 1; i < len(quedan); i++ {
			a, b := quedan[i-1], quedan[i]
			dx, dy := b.X-a.X, b.Y-a.Y
			s := min(1, max(0, ((v[0]-a.X)*dx+(v[1]-a.Y)*dy)/(dx*dx+dy*dy)))
			cerca = min(cerca, math.Hypot(v[0]-a.X-s*dx, v[1]-a.Y-s*dy))
		}
		if cerca > 0.02/20+1e-9 {
			t.Fatalf("el trazo pasa a %.5f de donde pasó la mano", cerca)
		}
	}
}

func TestLosEstabilizadores(t *testing.T) {
	// La cuerda no se mueve hasta que se tensa, y va detrás.
	c := Capturar(Cuerda, 0.1, 0.01, nil)
	for _, x := range []float64{0, 0.05, 0.09, 0.3} {
		c.Mover(Pulso{X: x, T: x})
	}
	c.Acabar()
	if p := c.Puntos(); len(p) != 2 || math.Abs(p[1].X-0.2) > 1e-12 || c.Quieto().X != p[1].X {
		t.Errorf("la cuerda: %v", p)
	}
	// La media se cierra al soltar, y quita temblor.
	largo := func(modo int) (d float64) {
		c := Capturar(modo, 10, 0.0005, nil)
		for _, v := range gesto(200, 0, 0.03) {
			c.Mover(Pulso{X: v[0], Y: v[1], T: v[2]})
		}
		c.Acabar()
		p := c.Puntos()
		if fin := gesto(200, 0, 0.03)[199]; p[len(p)-1].X != fin[0] || p[len(p)-1].Y != fin[1] {
			t.Errorf("el modo %d acaba en %v, y la mano en %v", modo, p[len(p)-1], fin)
		}
		for i := 1; i < len(p); i++ {
			d += math.Hypot(p[i].X-p[i-1].X, p[i].Y-p[i-1].Y)
		}
		return d
	}
	if a, b := largo(SinEstabilizar), largo(Ventana); b > a/2 {
		t.Errorf("temblando, el trazo mide %.2f, y estabilizado, %.2f", a, b)
	}
}
