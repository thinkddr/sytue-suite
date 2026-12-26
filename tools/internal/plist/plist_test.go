// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package plist

import (
	"encoding/hex"
	"reflect"
	"testing"
	"time"
)

// La salida de plistlib.dumps(..., fmt=FMT_XML, sort_keys=True) de Python 3.13.
const xmlDePython = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>a</key>
	<string>x&lt;&amp;&gt;y
z</string>
	<key>b</key>
	<array/>
	<key>c</key>
	<dict/>
	<key>d</key>
	<array>
		<string></string>
		<true/>
		<integer>3</integer>
		<real>0.25</real>
	</array>
	<key>e</key>
	<dict>
		<key>k</key>
		<string>v</string>
	</dict>
</dict>
</plist>
`

func TestEscribirDaLosBytesDePlistlib(t *testing.T) {
	v := map[string]any{
		"e": map[string]any{"k": "v"}, "a": "x<&>y\r\nz", "b": []any{}, "c": map[string]any{},
		"d": []any{"", true, 3, 0.25},
	}
	got, err := Escribir(v)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != xmlDePython {
		t.Fatalf("Escribir:\n%s\nquiero\n%s", got, xmlDePython)
	}
	if _, err := Escribir(map[string]any{"x": "\x01"}); err == nil {
		t.Error("una cadena con un carácter de control se escribió")
	}
	if _, err := Escribir(map[string]any{"x": struct{}{}}); err == nil {
		t.Error("un tipo no admitido se escribió")
	}
}

// La salida de plistlib.dumps de Python 3.13 con <data> a varios niveles (cada
// tabulador acorta la línea de base64) y <date>: es lo que `apple-perfil
// decodificar` escribe de un perfil (DeveloperCertificates, ExpirationDate…).
const datosDePython = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>a</key>
	<data>
	AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmJygpKissLS4vMDEy
	MzQ1Njc4OTo7PD0+P0BBQkNERUZHSElKS0xNTk9QUVJTVFVWV1hZWltcXV5fYGFiYw==
	</data>
	<key>b</key>
	<array>
		<data>
		AAECAwQFBg==
		</data>
		<array>
			<array>
				<array>
					<array>
						<array>
							<array>
								<array>
									<array>
										<data>
										AAECAwQFBgcICQoL
										DA0ODxAREhMUFRYX
										GBkaGxwdHh8gISIj
										JCUmJw==
										</data>
									</array>
								</array>
							</array>
						</array>
					</array>
				</array>
			</array>
		</array>
	</array>
	<key>c</key>
	<date>2026-05-04T03:02:01Z</date>
	<key>d</key>
	<data>
	</data>
	<key>e</key>
	<array>
		<data>
		</data>
	</array>
</dict>
</plist>
`

func TestEscribirDatosYFechasComoPlistlib(t *testing.T) {
	secuencia := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i)
		}
		return b
	}
	var hondo any = []any{secuencia(40)}
	for range 7 {
		hondo = []any{hondo}
	}
	v := map[string]any{
		"a": secuencia(100), "b": []any{secuencia(7), hondo},
		"c": time.Date(2026, 5, 4, 3, 2, 1, 0, time.UTC), "d": []byte{}, "e": []any{[]byte{}},
	}
	got, err := Escribir(v)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != datosDePython {
		t.Fatalf("Escribir:\n%s\nquiero\n%s", got, datosDePython)
	}
	vuelta, err := Leer(got)
	if err != nil {
		t.Fatal(err)
	}
	if otra, _ := Escribir(vuelta); string(otra) != datosDePython {
		t.Fatalf("leer y escribir no da los mismos bytes:\n%s", otra)
	}
}

func TestLeerXMLVuelveAlValor(t *testing.T) {
	got, err := Leer([]byte(xmlDePython))
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{
		"e": map[string]any{"k": "v"}, "a": "x<&>y\nz", "b": []any{}, "c": map[string]any{},
		"d": []any{"", true, int64(3), 0.25},
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Fatalf("Leer = %#v", got)
	}
	for _, malo := range []string{
		"", "<plist><dict><key>a</key></dict></plist>", "<otro/>",
		"<plist><dict><string>a</string></dict></plist>", "<plist><integer>x</integer></plist>",
	} {
		if _, err := Leer([]byte(malo)); err == nil {
			t.Errorf("Leer(%q) no falló", malo)
		}
	}
}

// plistlib.dumps(d, fmt=FMT_BINARY) de Python 3.13 para el diccionario de `quiero`.
const binarioDePython = "62706c6973743030dd0102030405060708090a0b0c0d0e0f1011121314151b1c1f202151425f1012434642756e646c6545786563757461626c655f1012434642756e646c654964656e7469666965725f100f434642756e646c6556657273696f6e5146554665636861564772616e6465554c69737461514e5b4e53457874656e73696f6e524e6f55566163696156566163696f4409546d61696e5f101665752e73797475652e726f6f6d732e77696467657473523337233fe00000000000003341c86c9b94000000130000010000000000a316171851616700f10061006e006400fa002020acd1191a51784200011025d11d1e5f101a4e53457874656e73696f6e506f696e744964656e7469666965725f101d636f6d2e6170706c652e7769646765746b69742d657874656e73696f6e08a0d0000800230025003a004f00610063006900700076007800840087008d00940095009a00b300b600bf00c800d100d500d700e600e900eb00ee00f000f301100130013101320000000000000201000000000000002200000000000000000000000000000133"

func TestLeerBinarioComoPlistlib(t *testing.T) {
	datos, err := hex.DecodeString(binarioDePython)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Dict(datos)
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{
		"CFBundleIdentifier": "eu.sytue.rooms.widgets", "CFBundleExecutable": "main", "CFBundleVersion": "37",
		"N": int64(37), "Grande": int64(1 << 40), "F": 0.5, "B": true, "No": false,
		"Lista":       []any{"a", "ñandú €", map[string]any{"x": []byte{0, 1}}},
		"NSExtension": map[string]any{"NSExtensionPointIdentifier": "com.apple.widgetkit-extension"},
		"Vacia":       []any{}, "VacioD": map[string]any{},
		"Fecha": time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC),
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Fatalf("Dict =\n%#v\nquiero\n%#v", got, quiero)
	}
	for n := 1; n < len(datos); n += 7 {
		// Truncada o con la cola movida: error, nunca un pánico.
		_, _ = Leer(datos[:n])
	}
	roto := append([]byte(nil), datos...)
	roto[len(roto)-1] = 0xFF
	if _, err := Leer(roto); err == nil {
		t.Error("una tabla de desplazamientos fuera del fichero no falló")
	}
}
