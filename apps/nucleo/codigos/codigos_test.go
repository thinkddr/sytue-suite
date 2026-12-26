// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codigos

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Los ejemplos resueltos de las normas: las palabras de datos y las de corrección.
func TestEjemplosDeLasNormas(t *testing.T) {
	// ISO/IEC 16022, anexo O: «123456» en un código de 10 × 10.
	datos := palabrasDM("123456")
	if got := conCorreccionDM(datos, tamanosDM[0]); !bytes.Equal(got, []byte{142, 164, 186, 114, 25, 5, 88, 102}) {
		t.Errorf("Data Matrix de 123456: %v", got)
	}
	// ISO/IEC 15438, 5.4.1.5 y anexo Q: «PDF417» en modo texto, con el nivel 1.
	palabras := append([]int{5}, palabras417("PDF417")...)
	if got := slices.Concat(palabras, resto417(palabras, 4)); !slices.Equal(got, []int{5, 453, 178, 121, 239, 452, 327, 657, 619}) {
		t.Errorf("PDF417 de «PDF417»: %v", got)
	}
}

// Cada palabra de PDF417 son cuatro barras y cuatro huecos de uno a seis módulos, no hay dos
// iguales en su grupo, y las cuentas de sus barras dicen de cuál es (15438, 5.3.1).
func TestDibujosDePDF417(t *testing.T) {
	for grupo, dibujos := range dibujos417 {
		vistos := map[string]bool{}
		for p := range p417 {
			var v int
			if _, err := fmt.Sscanf(dibujos[4*p:4*p+4], "%04x", &v); err != nil {
				t.Fatal(err)
			}
			modulos := fmt.Sprintf("1%015b0", v)
			anchos := []int{0}
			for i := range modulos {
				if i > 0 && modulos[i] != modulos[i-1] {
					anchos = append(anchos, 0)
				}
				anchos[len(anchos)-1]++
			}
			if len(anchos) != 8 || slices.Max(anchos) > 6 || vistos[modulos] || (anchos[0]-anchos[2]+anchos[4]-anchos[6]+9)%9 != 3*grupo {
				t.Fatalf("la palabra %d del grupo %d no puede ser %s", p, grupo, modulos)
			}
			vistos[modulos] = true
		}
	}
}

// La rejilla entera, tal y como la leyeron zxing-cpp y pdf417decoder al escribir esto: el
// resumen canta si cambia un solo módulo.
func TestLosCodigosNoCambian(t *testing.T) {
	const acentos = "Nombre\tImporte\tPaís\nAna Pérez\t1.234,50 €\tΕλλάδα"
	largo := strings.Repeat("Fila 27; ABC-99/x\t", 40)
	for _, c := range []struct {
		nombre string
		hacer  func() (*Codigo, error)
		quiero string
	}{
		{"QR L", func() (*Codigo, error) { return QR(largo, NivelL) }, "93x93 93056e66"},
		{"QR M", func() (*Codigo, error) { return QR(acentos, NivelM) }, "33x33 0d5aa9e6"},
		{"QR Q", func() (*Codigo, error) { return QR(acentos, NivelQ) }, "37x37 1563da18"},
		{"QR H", func() (*Codigo, error) { return QR(largo, NivelH) }, "137x137 aad5ef5e"},
		{"PDF417", func() (*Codigo, error) { return PDF417(acentos, 3, 3) }, "154x14 f7fe6052"},
		{"PDF417 nivel 6", func() (*Codigo, error) { return PDF417(largo, 6, 2) }, "290x50 15d4a301"},
		{"Data Matrix", func() (*Codigo, error) { return DataMatrix(acentos) }, "32x32 5f0693f7"},
		{"Data Matrix de dos regiones", func() (*Codigo, error) { return DataMatrix(largo[:120]) }, "40x40 b9c7b338"},
		{"Data Matrix de varios bloques", func() (*Codigo, error) { return DataMatrix(largo) }, "96x96 73f7438b"},
	} {
		codigo, err := c.hacer()
		if err != nil {
			t.Errorf("%s: %v", c.nombre, err)
			continue
		}
		if got := fmt.Sprintf("%dx%d %.4x", codigo.Ancho, codigo.Alto, sha256.Sum256([]byte(fmt.Sprint(codigo.oscuro)))); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.nombre, got, c.quiero)
		}
	}
}

// Lo que no cabe se dice, y lo último que cabe, cabe.
func TestLoQueCabeEnUnCodigo(t *testing.T) {
	qr := func(s string) error { _, err := QR(s, NivelL); return err }
	pdf417 := func(s string) error { _, err := PDF417(s, 0, 2); return err }
	dm := func(s string) error { _, err := DataMatrix(s); return err }
	for _, c := range []struct {
		nombre string
		hacer  func(string) error
		letra  string
		caben  int
	}{
		{"QR", qr, "x", 2953}, {"PDF417", pdf417, "X", 1850}, {"Data Matrix", dm, "\x01", 1558}, {"Data Matrix con cifras", dm, "7", 3116},
	} {
		if err := c.hacer(strings.Repeat(c.letra, c.caben)); err != nil {
			t.Errorf("%s: %d letras: %v", c.nombre, c.caben, err)
		}
		if err := c.hacer(strings.Repeat(c.letra, c.caben+1)); !errors.Is(err, ErrNoCabe) {
			t.Errorf("%s: %d letras: %v", c.nombre, c.caben+1, err)
		}
	}
}

// PDF417 se reparte en columnas según el hueco que tiene que llenar.
func TestLaFormaDePDF417(t *testing.T) {
	texto := strings.Repeat("Campo\tvalor ", 20)
	var antes float64
	for _, proporcion := range []float64{0.5, 2, 6} {
		c, err := PDF417(texto, 3, proporcion)
		if err != nil {
			t.Fatal(err)
		}
		forma := float64(c.Ancho) / float64(c.Alto*c.AltoDeFila)
		if forma <= antes || forma < proporcion/2 || forma > proporcion*2 {
			t.Errorf("en un hueco de %v sale de %v", proporcion, forma)
		}
		antes = forma
	}
}
