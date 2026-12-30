// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin

package sistema_test

import (
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/llamada/comun"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/fyne/video/sistema"
)

// dosTonos deja un M4A de dos segundos, el primero a 440 Hz y el segundo a 1760: así se oye
// —se cuenta— dónde ha caído un salto.
func dosTonos(t *testing.T) string {
	t.Helper()
	const n = 2 * comun.Muestreo
	wav := []byte("RIFF")
	wav = binary.LittleEndian.AppendUint32(wav, 36+2*n)
	wav = append(wav, "WAVEfmt "...)
	for _, v := range []uint32{16, 1 | 1<<16, comun.Muestreo, 2 * comun.Muestreo, 2 | 16<<16} {
		wav = binary.LittleEndian.AppendUint32(wav, v)
	}
	wav = append(wav, "data"...)
	wav = binary.LittleEndian.AppendUint32(wav, 2*n)
	for i := range n {
		hz := 440.0
		if i >= comun.Muestreo {
			hz = 1760
		}
		wav = binary.LittleEndian.AppendUint16(wav, uint16(int16(12000*math.Sin(2*math.Pi*hz*float64(i)/comun.Muestreo)))) //nolint:gosec // G115: el bit de signo viaja tal cual
	}
	dir := t.TempDir()
	origen, salida := filepath.Join(dir, "tonos.wav"), filepath.Join(dir, "tonos.m4a")
	if err := os.WriteFile(origen, wav, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/usr/bin/afconvert", "-f", "m4af", "-d", "aac", origen, salida).CombinedOutput(); err != nil {
		t.Skipf("sin afconvert: %v %s", err, out)
	}
	return salida
}

// cruces cuenta los pasos por cero hacia arriba, que son los hercios si hay un segundo.
func cruces(pcm []int16) int {
	n := 0
	for i := 1; i < len(pcm); i++ {
		if pcm[i-1] < 0 && pcm[i] >= 0 {
			n++
		}
	}
	return n
}

func leerSonido(t *testing.T, s video.Sistema) (pcm []int16, primera time.Duration) {
	t.Helper()
	primera = -1
	for {
		m, err := s.Siguiente()
		if errors.Is(err, io.EOF) {
			return pcm, primera
		}
		if err != nil {
			t.Fatal(err)
		}
		if primera < 0 {
			primera = m.Tiempo
		}
		pcm = append(pcm, m.PCM...)
	}
}

// TestAVFoundationLeeUnM4AYSalta: el AAC de una narración sale en PCM mono a 48 kHz, y saltar
// a la mitad deja sonando la segunda parte desde ahí, no desde el principio.
func TestAVFoundationLeeUnM4AYSalta(t *testing.T) {
	s, err := sistema.Abrir(dosTonos(t))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	in := s.Info()
	if in.ConVideo || !in.ConAudio || in.Duracion < 1990*time.Millisecond || in.Duracion > 2100*time.Millisecond {
		t.Fatalf("info: %+v", in)
	}
	pcm, primera := leerSonido(t, s)
	if d := time.Duration(len(pcm)) * time.Second / comun.Muestreo; primera != 0 || d < 1990*time.Millisecond || d > 2100*time.Millisecond {
		t.Fatalf("suenan %v desde %v", d, primera)
	}
	if c := cruces(pcm[:comun.Muestreo]); c < 430 || c > 450 {
		t.Errorf("el primer segundo suena a %d Hz, no a 440", c)
	}
	if _, err := s.Buscar(1500 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	pcm, primera = leerSonido(t, s)
	if d := time.Duration(len(pcm)) * time.Second / comun.Muestreo; primera != 1500*time.Millisecond || d < 490*time.Millisecond || d > 600*time.Millisecond {
		t.Fatalf("tras saltar a 1,5 s suenan %v desde %v", d, primera)
	}
	if c := cruces(pcm[:comun.Muestreo/4]) * 4; c < 1700 || c > 1820 {
		t.Errorf("tras saltar suena a %d Hz, no a 1760", c)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Siguiente(); !errors.Is(err, io.EOF) {
		t.Fatalf("cerrado sigue dando: %v", err)
	}
}

// TestAVFoundationDiceQueNoConLoQueNoLee: un fichero que no es un medio, o que no está, es un
// error y no un pánico.
func TestAVFoundationDiceQueNoConLoQueNoLee(t *testing.T) {
	malo := filepath.Join(t.TempDir(), "x.m4a")
	if err := os.WriteFile(malo, []byte("esto no es un sonido"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, r := range []string{malo, malo + ".no"} {
		if s, err := sistema.Abrir(r); err == nil {
			_ = s.Close()
			t.Errorf("%s se abre", r)
		}
	}
}

// TestAVFoundationDescodificaUnMP4: la imagen de un vídeo sale con su tamaño, en orden y con
// color, y saltar a la mitad sigue desde ahí.
func TestAVFoundationDescodificaUnMP4(t *testing.T) {
	s, err := sistema.Abrir("../../../nucleo/local/conversor/testdata/corto.mp4")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	in := s.Info()
	if !in.ConVideo || in.Ancho != 320 || in.Alto <= 0 || in.Duracion <= 0 {
		t.Fatalf("info: %+v", in)
	}
	leer := func() (cuadros int, primero time.Duration) {
		ultimo := time.Duration(-1)
		for {
			m, err := s.Siguiente()
			if errors.Is(err, io.EOF) {
				return cuadros, primero
			}
			if err != nil {
				t.Fatal(err)
			}
			if m.Imagen == nil {
				continue
			}
			if cuadros == 0 {
				primero = m.Tiempo
				guardarCuadro(t, m.Imagen)
			}
			cuadros++
			if m.Tiempo <= ultimo || m.Imagen.Bounds().Dx() != in.Ancho || m.Imagen.Bounds().Dy() != in.Alto {
				t.Fatalf("fotograma de %v en %v tras %v", m.Imagen.Bounds(), m.Tiempo, ultimo)
			}
			ultimo = m.Tiempo
		}
	}
	todos, primero := leer()
	if todos < 5 || primero != 0 {
		t.Fatalf("%d fotogramas desde %v", todos, primero)
	}
	mitad := in.Duracion / 2
	if _, err := s.Buscar(mitad); err != nil {
		t.Fatal(err)
	}
	if n, primero := leer(); n < todos/3 || n > todos*2/3 || primero < mitad-100*time.Millisecond {
		t.Fatalf("tras saltar a %v, %d fotogramas de %d desde %v", mitad, n, todos, primero)
	}
}

// guardarCuadro deja el fotograma en $SYTUE_CAPTURAS, si está, para mirarlo.
func guardarCuadro(t *testing.T, img image.Image) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, "avfoundation.png")) //nolint:gosec // G304: carpeta de quien lanza la prueba
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
