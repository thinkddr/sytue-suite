// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "testing"

const funcionNegativo = "<< /FunctionType 2 /Domain [0 1] /Range [0 1] /N 1 /C0 [1] /C1 [0] >>"

// /TR cambia el color ya en el dispositivo, justo antes de pintarlo: con la
// función «1 − x», el rojo sale cian, en un relleno, en una imagen y en un
// degradado por igual. `Q` lo deshace como el resto del estado gráfico.
func TestFuncionDeTransferencia(t *testing.T) {
	recursos := "<< /ExtGState << /Neg << /TR 5 0 R >> >> " +
		"/Shading << /Sh << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] " +
		"/Function << /FunctionType 2 /Domain [0 1] /N 1 /C0 [1 0 0] /C1 [1 0 0] >> >> >> >>"
	img := pintarPaginaRGBA(t,
		"q /Neg gs 1 0 0 rg 0 50 30 50 re f "+
			"q 30 0 0 50 35 50 cm BI /W 1 /H 1 /CS /RGB /BPC 8 /F /AHx ID ff0000> EI Q "+
			"q 70 50 30 50 re W n /Sh sh Q Q "+
			"1 0 0 rg 0 0 30 50 re f",
		recursos, funcionNegativo)
	cercaDe(t, img, 15, 25, 0, 255, 255, "relleno")
	cercaDe(t, img, 50, 25, 0, 255, 255, "imagen")
	cercaDe(t, img, 85, 25, 0, 255, 255, "degradado")
	cercaDe(t, img, 15, 75, 255, 0, 0, "después de Q")
}

// Un array de cuatro funciones es una por componente: rojo, verde, azul y gris
// (§10.5). /TR2 manda sobre /TR, y /Default en él es la del dispositivo.
func TestFuncionDeTransferenciaPorCanalYTR2(t *testing.T) {
	recursos := "<< /ExtGState << " +
		"/Verde << /TR [/Identity 5 0 R /Identity /Identity] >> " +
		"/Defecto << /TR 5 0 R /TR2 /Default >> " +
		"/Dos << /TR /Identity /TR2 5 0 R >> >> >>"
	img := pintarPaginaRGBA(t,
		"q /Verde gs 1 0 0 rg 0 0 30 100 re f Q "+
			"q /Defecto gs 1 0 0 rg 35 0 30 100 re f Q "+
			"q /Dos gs 1 0 0 rg 70 0 30 100 re f Q",
		recursos, funcionNegativo)
	cercaDe(t, img, 15, 50, 255, 255, 0, "solo el verde se invierte")
	cercaDe(t, img, 50, 50, 255, 0, 0, "/TR2 /Default anula /TR")
	cercaDe(t, img, 85, 50, 0, 255, 255, "/TR2 manda sobre /TR")
}

// Una función de transferencia que devuelve lo que recibe no cuesta nada: no
// hay tabla y la operación se pinta sin capa. Distiller pone `/TR2 /Default` en
// casi todos sus estados gráficos.
func TestFuncionDeTransferenciaIdentidadNoCrea(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d}
	identidad := pdfDict{
		"FunctionType": int64(2), "Domain": pdfArray{int64(0), int64(1)},
		"C0": pdfArray{int64(0)}, "C1": pdfArray{int64(1)}, "N": int64(1),
	}
	for nombre, v := range map[string]pdfObj{
		"/Identity":         pdfName("Identity"),
		"/Default":          pdfName("Default"),
		"función identidad": identidad,
		"array de identidades": pdfArray{
			pdfName("Identity"), identidad, pdfName("Identity"), pdfName("Identity"),
		},
	} {
		if tabla := l.transferencia(v); tabla != nil {
			t.Errorf("%s: hay tabla y no debería", nombre)
		}
	}
}
