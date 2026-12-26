// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// sistemaDePrueba responde a `combinar` con las salidas dadas, en orden, y anota las
// órdenes y las esperas en lugar de lanzarlas y dormir.
type sistemaDePrueba struct {
	*sistema
	ordenes  [][]string
	esperas  []time.Duration
	lanzadas [][]string
	errores  bytes.Buffer
}

type respuesta struct {
	codigo int
	texto  string
}

func nuevoSistemaDePrueba(t *testing.T, respuestas ...respuesta) *sistemaDePrueba {
	t.Helper()
	p := &sistemaDePrueba{}
	p.sistema = &sistema{
		salida: &bytes.Buffer{}, errores: &p.errores,
		dormir: func(d time.Duration) { p.esperas = append(p.esperas, d) },
		lanzar: func(orden []string) error { p.lanzadas = append(p.lanzadas, orden); return nil },
		combinar: func(orden []string) (int, string, error) {
			p.ordenes = append(p.ordenes, orden)
			if len(respuestas) == 0 {
				t.Fatalf("orden de más: %v", orden)
			}
			r := respuestas[0]
			respuestas = respuestas[1:]
			return r.codigo, r.texto, nil
		},
	}
	return p
}

func TestIdentificadorFirmaExigeSigningIDRealEnSwiftSupport(t *testing.T) {
	dylib := "/tmp/SwiftSupport/iphoneos/libswift_Concurrency.dylib"
	id, err := nuevoSistemaDePrueba(t, respuesta{0, "Executable=/x\nIdentifier=com.apple.dt.runtime.swiftConcurrency\n"}).identificadorFirma(dylib)
	if err != nil || id != "com.apple.dt.runtime.swiftConcurrency" {
		t.Fatalf("identificador %q, error %v", id, err)
	}
	p := nuevoSistemaDePrueba(t, respuesta{0, "Executable=/x\nIdentifier=not set\n"})
	_, err = p.identificadorFirma(dylib)
	if err == nil || err.Error() != "libswift_Concurrency.dylib: sin signing ID en SwiftSupport (Executable=/x\nIdentifier=not set)" {
		t.Fatalf("sin signing ID: %v", err)
	}
	if !reflect.DeepEqual(p.ordenes, [][]string{{"codesign", "-dv", dylib}}) {
		t.Fatalf("órdenes %v", p.ordenes)
	}
	_, err = nuevoSistemaDePrueba(t, respuesta{1, "code object is not signed at all\n"}).identificadorFirma(dylib)
	if err == nil || err.Error() != "libswift_Concurrency.dylib: sin firma en SwiftSupport (code object is not signed at all)" {
		t.Fatalf("sin firma: %v", err)
	}
	_, err = nuevoSistemaDePrueba(t, respuesta{0, "Executable=/x\n"}).identificadorFirma(dylib)
	if err == nil || !strings.Contains(err.Error(), "sin signing ID en SwiftSupport") {
		t.Fatalf("sin línea Identifier: %v", err)
	}
}

// El servicio de sellos de tiempo de Apple a veces no contesta: `codesign
// --timestamp` se reintenta solo por eso (release-desktop 45693645649 quedó en rojo en
// la Mac App Store de ERP), y cualquier otro rechazo sale a la primera.
func TestReintentaCodesignSoloSinSelloDeTiempo(t *testing.T) {
	orden := []string{"codesign", "-f", "-s", "Distribución", "--timestamp", "/tmp/x.framework"}
	sinSelloDeTiempo := respuesta{1, "x: A timestamp was expected but was not found.\n"}
	for _, c := range []struct {
		nombre     string
		respuestas []respuesta
		llamadas   int
		esperas    []time.Duration
		falla      bool
	}{
		{"pasajero", []respuesta{sinSelloDeTiempo, {0, ""}}, 2, []time.Duration{10 * time.Second}, false},
		{"otro", []respuesta{{1, "x: errSecInternalComponent\n"}}, 1, nil, true},
		{"servicio caído", []respuesta{{1, "x: The timestamp service is not available.\n"}, {0, ""}}, 2, []time.Duration{10 * time.Second}, false},
		{
			"siempre",
			[]respuesta{sinSelloDeTiempo, sinSelloDeTiempo, sinSelloDeTiempo, sinSelloDeTiempo},
			4,
			[]time.Duration{10 * time.Second, 30 * time.Second, 60 * time.Second},
			true,
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p := nuevoSistemaDePrueba(t, c.respuestas...)
			err := p.ejecutar(orden)
			if len(p.ordenes) != c.llamadas || !reflect.DeepEqual(p.esperas, c.esperas) || (err != nil) != c.falla {
				t.Fatalf("%d llamadas, esperas %v, error %v", len(p.ordenes), p.esperas, err)
			}
			if len(p.lanzadas) != 0 {
				t.Fatalf("lanzó sin capturar la salida: %v", p.lanzadas)
			}
			// Lo que dice codesign va a stderr, con el aviso de cada reintento.
			if !strings.Contains(p.errores.String(), c.respuestas[0].texto) ||
				strings.Count(p.errores.String(), "::warning::codesign sin sello de tiempo de Apple; se reintenta en ") != len(c.esperas) {
				t.Fatalf("stderr %q", p.errores.String())
			}
			if !c.falla {
				return
			}
			var fallo *errorOrden
			if !errors.As(err, &fallo) || fallo.codigo != 1 {
				t.Fatalf("error %#v", err)
			}
			// El texto de subprocess.CalledProcessError, que es lo que veía el CI.
			quiero := "Command '['codesign', '-f', '-s', 'Distribución', '--timestamp', '/tmp/x.framework']' returned non-zero exit status 1."
			if err.Error() != quiero {
				t.Fatalf("mensaje %q", err.Error())
			}
		})
	}
}

func TestSinSelloDeTiempoSeLanzaTalCual(t *testing.T) {
	for _, orden := range [][]string{
		{"codesign", "-f", "-s", "Distribución", "/tmp/x.framework"},
		{"xcrun", "swift-stdlib-tool", "--timestamp"},
	} {
		p := nuevoSistemaDePrueba(t)
		if err := p.ejecutar(orden); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(p.lanzadas, [][]string{orden}) || len(p.ordenes) != 0 {
			t.Fatalf("lanzadas %v, capturadas %v", p.lanzadas, p.ordenes)
		}
	}
}

// Con procesos de verdad: los dobles de `capturar` devolvían la ruta del perfil y la
// orden real, siempre vacío, así que ningún widget se pudo firmar (v4.1.5).
func TestCapturarDevuelveLaSalidaDeLaOrden(t *testing.T) {
	var salida, errores bytes.Buffer
	s := nuevoSistema(&salida, &errores)
	texto, err := s.capturar([]string{"sh", "-c", "echo /perfiles/hub.mobileprovision; echo aviso >&2"})
	if err != nil || texto != "/perfiles/hub.mobileprovision\n" {
		t.Fatalf("capturó %q, error %v", texto, err)
	}
	if errores.String() != "aviso\n" || salida.Len() != 0 {
		t.Fatalf("stderr %q, stdout %q", errores.String(), salida.String())
	}
	var fallo *errorOrden
	if texto, err = s.capturar([]string{"sh", "-c", "echo a medias; exit 3"}); !errors.As(err, &fallo) || fallo.codigo != 3 || texto != "a medias\n" {
		t.Fatalf("capturó %q, error %v", texto, err)
	}
}

func TestReprComoPython(t *testing.T) {
	for entrada, quiero := range map[string]string{
		"a":                      "'a'",
		"Distribución":           "'Distribución'",
		"l'app":                  `"l'app"`,
		`a'b"c`:                  `'a\'b"c'`,
		"tab\tsalto\n":           `'tab\tsalto\n'`,
		"\x01\x7f":               `'\x01\x7f'`,
		`barra\`:                 `'barra\\'`,
		"\u200b\u00a0\U000e0001": `'\u200b\xa0\U000e0001'`,
	} {
		if r := reprCadena(entrada); r != quiero {
			t.Errorf("repr(%q) = %s, no %s", entrada, r, quiero)
		}
	}
	if r := reprLista([]string{"a", "b"}); r != "['a', 'b']" {
		t.Errorf("reprLista %s", r)
	}
	if r := reprLista(nil); r != "[]" {
		t.Errorf("reprLista vacía %s", r)
	}
}
