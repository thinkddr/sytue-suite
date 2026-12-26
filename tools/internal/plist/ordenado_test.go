// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package plist

import (
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
	"time"
)

// plistlib.dumps(v, fmt=FMT_BINARY, sort_keys=False) de Python 3.13 con
//
//	v = {"z": "uno", "a": [1, -1, 255, 256, 65536, 2**32, 2**40, 2.5, True, False, "uno",
//	     "ñandú", b"\x00\x01", datetime(2026, 1, 2, 3, 4, 5), None],
//	     "m": {"y": "uno", "b": []}, "largo": list(range(20)), "vacio": {}}
//
// Escalares compartidos ("uno", el 1), cadena UTF-16, tamaños de más de 14 y la cola.
const binarioEscritoPorPython = "62706c6973743030d501020304050607161a2e517a5161516d556c6172676f55766163696f53756e6f" +
	"af100f08090a0b0c0d0e0f10110612131415100113ffffffffffffffff10ff1101001200010000130000000100000000" +
	"13000001000000000023400400000000000009086500f10061006e006400fa4200013341c783b69280000000d2171806" +
	"1951795162a0af10141b081c1d1e1f202122232425262728292a2b2c2d100010021003100410051006100710081009100a" +
	"100b100c100d100e100f1010101110121013d008131517191f25293b3d46484b5059626b6c6d787b84858a8c8e8fa6a8aa" +
	"acaeb0b2b4b6b8babcbec0c2c4c6c8cacc0000000000000101000000000000002f000000000000000000000000000000cd"

func valorDePrueba() Ordenado {
	largo := make([]any, 20)
	for i := range largo {
		largo[i] = int64(i)
	}
	return Ordenado{
		{"z", "uno"},
		{"a", []any{
			int64(1), int64(-1), int64(255), int64(256), int64(65536), int64(1) << 32, int64(1) << 40, 2.5, true, false,
			"uno", "ñandú",
			[]byte{0, 1},
			time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), nil,
		}},
		{"m", Ordenado{{"y", "uno"}, {"b", []any{}}}},
		{"largo", largo},
		{"vacio", Ordenado{}},
	}
}

func TestEscribirBinarioDaLosBytesDePlistlib(t *testing.T) {
	got, err := EscribirBinario(valorDePrueba())
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(got) != binarioEscritoPorPython {
		t.Fatalf("EscribirBinario:\n%x\nquiero\n%s", got, binarioEscritoPorPython)
	}
	// Y se vuelve a leer igual, con las claves en su orden.
	leido, err := LeerOrdenado(got)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(leido, valorDePrueba()) {
		t.Errorf("LeerOrdenado(EscribirBinario(v)):\n%#v", leido)
	}
	if _, err := EscribirBinario(map[string]any{"x": struct{}{}}); err == nil {
		t.Error("un tipo no admitido se escribió")
	}
}

// plistlib.dumps({"z": 1, "a": {"y": 2, "b": "x"}}, sort_keys=False).
const xmlOrdenadoDePython = Cabecera + `<plist version="1.0">
<dict>
	<key>z</key>
	<integer>1</integer>
	<key>a</key>
	<dict>
		<key>y</key>
		<integer>2</integer>
		<key>b</key>
		<string>x</string>
	</dict>
</dict>
</plist>
`

func TestOrdenadoConservaElOrdenDelFichero(t *testing.T) {
	leido, err := DictOrdenado([]byte(xmlOrdenadoDePython))
	if err != nil {
		t.Fatal(err)
	}
	quiero := Ordenado{{"z", int64(1)}, {"a", Ordenado{{"y", int64(2)}, {"b", "x"}}}}
	if !reflect.DeepEqual(leido, quiero) {
		t.Fatalf("DictOrdenado: %#v", leido)
	}
	if got := Texto(leido); got != xmlOrdenadoDePython {
		t.Errorf("Escribir(Ordenado):\n%s", got)
	}
	// Leer sigue dando mapas, también dentro de las listas.
	m, err := Dict([]byte(xmlOrdenadoDePython))
	if err != nil || !reflect.DeepEqual(m, map[string]any{"z": int64(1), "a": map[string]any{"y": int64(2), "b": "x"}}) {
		t.Errorf("Dict: %#v %v", m, err)
	}
	// d[k] = v en su sitio; pop y vuelta a poner, al final; una clave repetida pisa
	// el valor y se queda donde estaba, como un dict.
	d := Ordenado{{"a", 1}, {"b", 2}, {"c", 3}}
	d = d.Poner("b", 20).Quitar("a").Poner("a", 10).Quitar("x")
	if !reflect.DeepEqual(d, Ordenado{{"b", 20}, {"c", 3}, {"a", 10}}) {
		t.Errorf("Poner/Quitar: %v", d)
	}
	if v, ok := d.Valor("c"); !ok || v != 3 {
		t.Errorf("Valor: %v %v", v, ok)
	}
	repetida := Cabecera + "<plist version=\"1.0\"><dict><key>a</key><string>1</string><key>b</key><true/><key>a</key><string>2</string></dict></plist>"
	if leido, err := DictOrdenado([]byte(repetida)); err != nil || !reflect.DeepEqual(leido, Ordenado{{"a", "2"}, {"b", true}}) {
		t.Errorf("clave repetida: %#v %v", leido, err)
	}
	if _, err := DictOrdenado([]byte(Cabecera + "<plist version=\"1.0\"><array/></plist>")); err == nil {
		t.Error("DictOrdenado acepta una raíz que no es un dict")
	}
}

// plistlib.dumps({"d": b"\x00\x01"*40, "f": datetime(2026, 1, 2, 3, 4, 5), "e": b"",
// "n": [[[[[[[[[[b"x"*30]]]]]]]]]]}): data en líneas de 76 columnas menos la sangría
// (y nunca menos de 16), y la fecha sin microsegundos.
const xmlDataDePython = Cabecera + `<plist version="1.0">
<dict>
	<key>d</key>
	<data>
	AAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEA
	AQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAE=
	</data>
	<key>e</key>
	<data>
	</data>
	<key>f</key>
	<date>2026-01-02T03:04:05Z</date>
	<key>n</key>
	<array>
		<array>
			<array>
				<array>
					<array>
						<array>
							<array>
								<array>
									<array>
										<array>
											<data>
											eHh4eHh4eHh4eHh4
											eHh4eHh4eHh4eHh4
											eHh4eHh4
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
	</array>
</dict>
</plist>
`

func TestEscribirDataYFechaComoPlistlib(t *testing.T) {
	var anidado any = []any{[]byte(strings.Repeat("x", 30))}
	for range 9 {
		anidado = []any{anidado}
	}
	v := map[string]any{
		"d": []byte(strings.Repeat("\x00\x01", 40)),
		"f": time.Date(2026, 1, 2, 3, 4, 5, 999, time.UTC),
		"e": []byte{},
		"n": anidado,
	}
	if got := Texto(v); got != xmlDataDePython {
		t.Fatalf("Escribir:\n%s", got)
	}
	leido, err := Dict([]byte(xmlDataDePython))
	if err != nil {
		t.Fatal(err)
	}
	v["f"] = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if !reflect.DeepEqual(leido, v) {
		t.Errorf("Dict(Escribir(v)):\n%#v", leido)
	}
}
