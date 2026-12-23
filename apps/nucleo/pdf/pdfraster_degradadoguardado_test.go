// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Sombreados para pintar muchas veces: un axial en una tinta plana con su
// transformación en PostScript (el objeto 5), y cuya función cambia de golpe en
// 0,2001 (con otra cantidad de muestras, el salto cae en otro píxel), y un
// radial en gris.
var psTintaGuardada = flujoPDF(`/FunctionType 4 /Domain [0 1] /Range [0 1 0 1 0 1 0 1]`,
	[]byte("{ dup 0.5 mul exch dup 0.3 mul exch 0 exch 1 exch sub }"))

const (
	shGuardadoAxial = `<< /ShadingType 2 /ColorSpace [/Separation /Tinta /DeviceCMYK 5 0 R] ` +
		`/Coords [0 0 1 0] /Extend [true true] /Function << /FunctionType 3 /Domain [0 1] ` +
		`/Bounds [0.2001] /Encode [0 1 0 1] /Functions [` +
		`<< /FunctionType 2 /Domain [0 1] /C0 [0.1] /C1 [0.4] /N 1 >> ` +
		`<< /FunctionType 2 /Domain [0 1] /C0 [0.9] /C1 [0.6] /N 1 >>] >> >>`
	shGuardadoRadial = `<< /ShadingType 3 /ColorSpace /DeviceGray /Coords [0.5 0.5 0 0.5 0.5 0.5] ` +
		`/Function << /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 2 >> >>`
	shGuardadoTipo1 = `<< /ShadingType 1 /ColorSpace /DeviceRGB /Domain [0 1 0 1] /Background [0 0.5 1] ` +
		`/Function [<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >> ` +
		`<< /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >> ` +
		`<< /FunctionType 2 /Domain [0 1] /C0 [0.2] /C1 [0.2] /N 1 >>] >>`
)

// contenidoDegradadosGuardados pinta los dos sombreados con matrices que piden
// tablas de distintos tamaños (256 muestras y más), giradas, repetidas después
// de otra y una que no se invierte, cada una en su recorte.
func contenidoDegradadosGuardados() string {
	matrices := []string{
		"10 0 0 10 5 5", "10 0 0 10 30 5", "400 0 0 400 0 30", "10 0 0 10 55 5",
		"0 12 -12 0 90 5", "1600 0 0 1600 -300 50", "10 0 0 10 80 5", "0 0 0 0 0 0",
		"400 0 0 400 0 70", "7 7 -7 7 20 80", "10 0 0 10 5 5",
	}
	var b strings.Builder
	for i, m := range matrices {
		x, y := float64(i%4)*25, float64(i/4)*33
		for _, sh := range []string{"/ShA", "/ShR"} {
			fmt.Fprintf(&b, "q %g %g 12 16 re W n %s cm %s sh Q\n", x, y, m, sh)
			x += 12
		}
	}
	return b.String()
}

// TestDegradadoGuardadoPintaLoMismo: los sombreados guardados por objeto pintan
// exactamente lo mismo que los que se preparan cada vez. Los mismos, escritos
// dentro de los recursos en vez de como objetos, no tienen con qué guardarse y
// son la referencia.
func TestDegradadoGuardadoPintaLoMismo(t *testing.T) {
	contenido := contenidoDegradadosGuardados()
	porObjeto := pdfConContenido(t, contenido, `/Resources << /Shading << /ShA 6 0 R /ShR 7 0 R >> >>`,
		psTintaGuardada, shGuardadoAxial, shGuardadoRadial)
	enLinea := pdfConContenido(t, contenido,
		`/Resources << /Shading << /ShA `+shGuardadoAxial+` /ShR `+shGuardadoRadial+` >> >>`, psTintaGuardada)
	for _, escala := range []float64{1, 3} {
		opts := OpcionesRender{Escala: escala}
		guardado, referencia := rasterizar(t, porObjeto, opts), rasterizar(t, enLinea, opts)
		if !bytes.Equal(guardado, referencia) {
			t.Fatalf("escala %g: los sombreados guardados pintan distinto que los preparados cada vez", escala)
		}
		if n, _ := pintados(t, referencia); n == 0 {
			t.Fatalf("escala %g: la referencia no pinta nada", escala)
		}
	}
}

// TestDegradadoGuardadoNoRepiteLaFuncion: pintar el mismo sombreado 400 veces
// no vuelve a preparar su tabla 400 veces (unas 1.100 reservas cada vez), ni a
// montar el <linearGradient> que el PNG no lee (unas 300): reutilizarla son unas
// 30 por `sh`. El recorte es de un píxel para que no cuente lo que cuesta
// pintarlo.
func TestDegradadoGuardadoNoRepiteLaFuncion(t *testing.T) {
	reservas := func(veces int) float64 {
		contenido := strings.Repeat("q 10 10 1 1 re W n 40 0 0 40 10 10 cm /ShA sh Q\n", veces)
		datos := pdfConContenido(t, contenido, `/Resources << /Shading << /ShA 6 0 R >> >>`,
			psTintaGuardada, shGuardadoAxial)
		d, err := LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		return testing.AllocsPerRun(2, func() {
			if _, err := d.RenderizarPaginaRGBA(0, OpcionesRender{}); err != nil {
				t.Fatal(err)
			}
		})
	}
	pocas, muchas := reservas(2), reservas(400)
	if porSh := (muchas - pocas) / 398; porSh > 100 {
		t.Fatalf("cada `sh` del mismo sombreado reserva %.0f veces: se vuelve a preparar", porSh)
	}
}

// TestDegradadoGuardadoSoloLaTabla: lo guardado de un axial o un radial es su
// tabla, sin el espacio ni la función (que pueden ser muchas muestras); el de
// tipo 1, que evalúa la función en cada píxel, no se guarda; y pasado el tope,
// los nuevos no entran, pero uno ya guardado sí se renueva.
func TestDegradadoGuardadoSoloLaTabla(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", "", psTintaGuardada, shGuardadoAxial, shGuardadoRadial, shGuardadoTipo1))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d, soloRaster: true}
	pide := func(num int, m matriz) *degradadoRaster {
		ref := pdfRef{Num: num}
		return l.degradadoDeRecurso(ref, d.resolver(ref), m)
	}
	m := matriz{10, 0, 0, 10, 0, 0}
	for _, num := range []int{6, 7} {
		if g := pide(num, m); g == nil || g.fn == nil {
			t.Fatalf("objeto %d: el que se devuelve tiene que traer su función", num)
		}
		g, ok := l.degradados[pdfRef{Num: num}]
		if !ok || g.fn != nil || g.ec != nil || len(g.tabla) != muestrasDegradadoMin {
			t.Fatalf("objeto %d: guardado %v, quería solo la tabla de %d", num, ok, muestrasDegradadoMin)
		}
	}
	if g := pide(8, m); g == nil {
		t.Fatal("el de tipo 1 no se prepara")
	}
	if _, ok := l.degradados[pdfRef{Num: 8}]; ok {
		t.Fatal("el de tipo 1 no tiene tabla y no se guarda")
	}
	if g := pide(6, matriz{}); g != nil {
		t.Fatal("con una matriz sin inversa no hay degradado, aunque esté guardado")
	}

	for i := len(l.degradados); i < maxDegradadosGuardados; i++ {
		l.degradados[pdfRef{Num: 1000 + i}] = &degradadoRaster{}
	}
	pide(7, matriz{1600, 0, 0, 1600, 0, 0})
	if g := l.degradados[pdfRef{Num: 7}]; len(g.tabla) == muestrasDegradadoMin {
		t.Fatal("con la caché llena, uno ya guardado tiene que poder renovarse")
	}
	if len(l.degradados) != maxDegradadosGuardados {
		t.Fatalf("hay %d guardados, el tope es %d", len(l.degradados), maxDegradadosGuardados)
	}
	delete(l.degradados, pdfRef{Num: 6})
	l.degradados[pdfRef{Num: 999}] = &degradadoRaster{}
	pide(6, m)
	if _, ok := l.degradados[pdfRef{Num: 6}]; ok {
		t.Fatal("con la caché llena no entra uno nuevo")
	}
}
