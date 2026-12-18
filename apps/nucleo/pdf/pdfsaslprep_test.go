// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/md5" //nolint:gosec // G501: lo fija el formato que se prueba
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestSASLprep(t *testing.T) {
	for _, c := range []struct {
		entrada, quiero string
		ok              bool
	}{
		// Los ejemplos de la RFC 4013 §3.
		{"I\u00adX", "IX", true},
		{"user", "user", true},
		{"USER", "USER", true},
		{"ª", "a", true},
		{"\u2168", "IX", true},
		{"\u0007", "", false},
		{"\u0627\u0031", "", false},
		// La de `saslprep-r6.pdf`, de las pruebas de pdf.js.
		{"SªSL\u00adprep", "SaSLprep", true},
		// Los espacios que no son ASCII pasan a espacio; lo invisible se quita, también
		// el espacio de anchura cero, que está en las dos tablas.
		{"a\u00a0b\u3000c\u1680d", "a b c d", true},
		{"a\u200bb\ufe0fc\u034fd", "abcd", true},
		{"", "", true},
		// La regla bidi: de derecha a izquierda de punta a punta, sin letras latinas.
		{"\u0627\u0628", "\u0627\u0628", true},
		{"\u05d0 1 \u05d1", "\u05d0 1 \u05d1", true},
		{"\u05d0a\u05d1", "", false},
		{"1\u05d0", "", false},
		// Lo prohibido.
		{"a\ue000", "", false},     // uso privado
		{"a\U00100000", "", false}, // uso privado del plano 16
		{"a\U0001fffe", "", false}, // no-carácter de un plano
		{"a\ufdd0", "", false},     // no-carácter
		{"a\U000e0041", "", false}, // etiqueta
		{"a\U000e0001", "", false}, // etiqueta de idioma
		{"a\u200eb", "", false},    // marca de dirección
		{"a\u2ff0", "", false},     // descripción ideográfica
		{"a\u2028", "", false},     // separador de línea
		{"a\u0085", "", false},     // control
		{"a\U0001d173", "", false}, // control musical
		{"a\u06dd", "", false},     // control árabe
		{"\xff", "", false},        // UTF-8 roto llega como U+FFFD, que se prohíbe
		{"\u4e2d\u6587", "\u4e2d\u6587", true},
	} {
		got, ok := saslprep(c.entrada)
		if got != c.quiero || ok != c.ok {
			t.Errorf("saslprep(%+q) = %+q, %v; quería %+q, %v", c.entrada, got, ok, c.quiero, c.ok)
		}
	}
}

// Lo que se protege con una contraseña con «ª» y guion blando se abre con ella y con
// la ya preparada, que es la que hay que teclear en un lector que no aplica SASLprep.
func TestContrasenaAES256ConSASLprep(t *testing.T) {
	protegido, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{
		ContrasenaUsuario: "SªSL\u00adprep", ContrasenaDueno: "Dueño\u00a0X", Permitir: PermisosTodos(),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		pwd   string
		dueno bool
	}{{"SªSL\u00adprep", false}, {"SaSLprep", false}, {"Dueño\u00a0X", true}, {"Dueño X", true}} {
		d, err := LeerPDFConClave(protegido, c.pwd)
		if err != nil {
			t.Errorf("%+q: %v", c.pwd, err)
			continue
		}
		if d.PermisosDelDocumento().SoloConClaveDeDueno == c.dueno {
			t.Errorf("%+q abre como dueño = %v", c.pwd, !c.dueno)
		}
	}
	if _, err := LeerPDFConClave(protegido, "SaSLpre"); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("otra contraseña: %v", err)
	}
}

// Un fichero protegido por un programa que se salta SASLprep guarda el hash de la
// contraseña tal cual, y con ella tiene que abrirse.
func TestContrasenaAES256SinSASLprep(t *testing.T) {
	const cruda = "SªSL\u00adprep"
	protegido, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDFConClave(protegido, "x")
	if err != nil {
		t.Fatal(err)
	}
	salV, salK := []byte("12345678"), []byte("abcdefgh")
	u := append(append(hashV5([]byte(cruda), salV, nil, 6), salV...), salK...)
	ue, err := envolverClave(hashV5([]byte(cruda), salK, nil, 6), d.cripto.clave)
	if err != nil {
		t.Fatal(err)
	}
	// /U y /UE tienen tamaño fijo: se cambian en el sitio sin mover el índice.
	cambiado := protegido
	for clave, nuevo := range map[string][]byte{"/U <": u, "/UE <": ue} {
		i := bytes.Index(cambiado, []byte(clave))
		j := i + len(clave) + 2*len(nuevo)
		if i < 0 || cambiado[j] != '>' {
			t.Fatalf("%s no tiene la forma esperada", clave)
		}
		cambiado = append(append(append([]byte{}, cambiado[:i+len(clave)]...), fmt.Sprintf("%X", nuevo)...), cambiado[j:]...)
	}
	d, err = LeerPDFConClave(cambiado, cruda)
	if err != nil {
		t.Fatalf("con la contraseña tal cual: %v", err)
	}
	if texto, _ := d.TextoPlano(0); !strings.Contains(texto, "Contrato confidencial") {
		t.Errorf("texto = %q", texto)
	}
	if _, err := LeerPDFConClave(cambiado, "SaSLprep"); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("ese hash no es el de la preparada: %v", err)
	}
}

// Con lo que SASLprep prohíbe no se protege: Acrobat no podría abrirlo.
func TestProtegerRechazaContrasenaProhibida(t *testing.T) {
	for _, o := range []OpcionesProteccion{
		{ContrasenaUsuario: "a\u0007b"},
		{ContrasenaUsuario: "bien", ContrasenaDueno: "\u05d0a"},
	} {
		if _, err := ProtegerPDF(contratoDePrueba(t), o); err == nil || !strings.Contains(err.Error(), "no se admiten") {
			t.Errorf("%+q / %+q: %v", o.ContrasenaUsuario, o.ContrasenaDueno, err)
		}
	}
	// Lo que SASLprep acorta cuenta ya acortado: 127 «ª» son 254 bytes, y 127 «a».
	protegido, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: strings.Repeat("ª", 127)})
	if err != nil {
		t.Fatalf("127 «ª»: %v", err)
	}
	if _, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: strings.Repeat("a", 128)}); err == nil {
		t.Error("128 bytes deberían rechazarse")
	}
	// Al abrir, lo que pasa de 127 bytes se corta (§7.6.4.3.3), como hace Acrobat.
	if _, err := LeerPDFConClave(protegido, strings.Repeat("a", 130)); err != nil {
		t.Errorf("130 «a» contra 127: %v", err)
	}
}

// cifradoClasicoDePrueba es el /Encrypt de un RC4 de 128 bits (revisión 3) con la
// contraseña de usuario en esos bytes.
func cifradoClasicoDePrueba(pwd []byte) *PDFDoc {
	o := bytes.Repeat([]byte{0x42}, 32)
	id0 := []byte("0123456789abcdef")
	clave := derivarClave(pwd, o, id0, -4, 3, 128, true)
	h := md5.New() //nolint:gosec // G401: lo fija el formato
	h.Write(relleno)
	h.Write(id0)
	u := rc4Aplicar(clave, h.Sum(nil))
	for i := 1; i <= 19; i++ {
		u = rc4Aplicar(clavePorXor(clave, byte(i)), u)
	}
	u = append(u, make([]byte, 16)...)
	return &PDFDoc{objs: map[int]pdfObj{}, xref: map[int]xrefEntrada{}, trailer: pdfDict{
		"Encrypt": pdfDict{
			"Filter": pdfName("Standard"), "V": int64(2), "R": int64(3), "Length": int64(128),
			"O": pdfString(o), "U": pdfString(u), "P": int64(-4),
		},
		"ID": pdfArray{pdfString(id0), pdfString(id0)},
	}}
}

// En RC4 y AES-128, Acrobat guarda la contraseña en PDFDocEncoding y otros programas
// en UTF-8: las dos abren.
func TestContrasenaClasicaEnPDFDocEncoding(t *testing.T) {
	const pwd = "año€—"
	for _, c := range []struct {
		como  string
		bytes []byte
	}{
		{"PDFDocEncoding", []byte{'a', 0xF1, 'o', 0xA0, 0x84}},
		{"UTF-8", []byte(pwd)},
	} {
		if err := cifradoClasicoDePrueba(c.bytes).prepararCripto(pwd); err != nil {
			t.Errorf("%s: %v", c.como, err)
		}
	}
	if err := cifradoClasicoDePrueba([]byte{'a', 0xF1, 'o'}).prepararCripto("ano"); !errors.Is(err, ErrPDFClaveIncorrecta) {
		t.Errorf("otra contraseña: %v", err)
	}
	// Lo que PDFDocEncoding no tiene se prueba solo en UTF-8.
	if got := contrasenasClasicas("\u4e2d"); len(got) != 1 {
		t.Errorf("%q", got)
	}
}
