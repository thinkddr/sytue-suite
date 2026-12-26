// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// --- XML binario de Android de prueba ----------------------------------------------
// Los mismos bytes que escribían los fragmentos de Python de la prueba original
// (struct.pack), que pasaron a tools/pruebasfyne y de ahí aquí.

func le(vals ...any) []byte {
	var b bytes.Buffer
	for _, v := range vals {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}

// axml arma un manifiesto: pool de cadenas UTF-8, mapa de recursos y cuerpo.
func axml(cadenas []string, recursos [2]uint32, cuerpo func(elem func(nombre uint32, atrs ...[]byte) []byte) []byte) []byte {
	var datos bytes.Buffer
	offs := make([]uint32, 0, len(cadenas))
	o := uint32(0)
	for _, c := range cadenas {
		datos.Write([]byte{byte(len(c)), byte(len(c))})
		datos.WriteString(c)
		datos.WriteByte(0)
		offs = append(offs, o)
		o += uint32(len(c)) + 3
	}
	for datos.Len()%4 != 0 {
		datos.WriteByte(0)
	}
	n := uint32(len(cadenas))
	inicio := 28 + 4*n
	pool := le(uint16(1), uint16(28), inicio+uint32(datos.Len()), n, uint32(0), uint32(0x100), inicio, uint32(0))
	pool = append(pool, le(offs)...)
	pool = append(pool, datos.Bytes()...)
	mapa := le(uint16(0x180), uint16(8), uint32(16), recursos[0], recursos[1])
	elem := func(nombre uint32, atrs ...[]byte) []byte {
		ext := le(uint32(ninguno), nombre, uint16(20), uint16(20), uint16(len(atrs)), uint16(0), uint16(0), uint16(0))
		for _, a := range atrs {
			ext = append(ext, a...)
		}
		return append(le(uint16(0x102), uint16(16), uint32(16+len(ext)), uint32(1), uint32(ninguno)), ext...)
	}
	todo := append(append(pool, mapa...), cuerpo(elem)...)
	return append(le(uint16(3), uint16(8), uint32(8+len(todo))), todo...)
}

// atr es un atributo: espacio, nombre, valor en cadena, tamaño, tipo y dato.
func atr(ns, nombre, cadena uint32, tipo uint8, dato uint32) []byte {
	return le(ns, nombre, cadena, uint16(8), uint8(0), tipo, dato)
}

var finElemento = le(uint16(0x103), uint16(16), uint32(24), uint32(1), uint32(ninguno), uint32(ninguno), uint32(2))

// Un <uses-sdk> con minSdkVersion 21 y targetSdkVersion 29.
func manifiestoSDK() []byte {
	return axml([]string{"minSdkVersion", "targetSdkVersion", "uses-sdk", "manifest"}, [2]uint32{minSDK, targetSDK},
		func(elem func(uint32, ...[]byte) []byte) []byte {
			return append(elem(3), elem(2, atr(ninguno, 0, ninguno, 0x10, 21), atr(ninguno, 1, ninguno, 0x10, 29))...)
		})
}

// El tipo del servicio en primer plano: un <service> con name y exported, más una
// cadena de VALOR detrás del mapa (como en los manifiestos de verdad).
func manifiestoServicio() []byte {
	cad := []string{"name", "exported", "service", "eu.sytue.nativo.Avisos", "http://schemas.android.com/apk/res/android", "manifest", "eu.sytue.nativo.PantallaServicio"}
	return axml(cad, [2]uint32{atrNombre, 0x01010010}, func(elem func(uint32, ...[]byte) []byte) []byte {
		nombre := atr(4, 0, 3, 0x03, 3)
		exportado := atr(4, 1, ninguno, 0x12, 0)
		otro := atr(4, 0, 6, 0x03, 6)
		var b []byte
		b = append(b, elem(5)...)
		b = append(b, elem(2, nombre, exportado)...)
		b = append(b, finElemento...)
		b = append(b, elem(2, otro, exportado)...)
		return append(b, finElemento...)
	})
}

// La GoNativeActivity con configChanges y una segunda <activity> (SesionDesbloqueo).
func manifiestoActividad() []byte {
	cad := []string{"name", "configChanges", "activity", "org.golang.app.GoNativeActivity", "http://schemas.android.com/apk/res/android", "manifest", "eu.sytue.nativo.SesionDesbloqueo"}
	return axml(cad, [2]uint32{atrNombre, 0x0101001F}, func(elem func(uint32, ...[]byte) []byte) []byte {
		nombre := atr(4, 0, 3, 0x03, 3)
		sesion := atr(4, 0, 6, 0x03, 6)
		cambios := atr(4, 1, ninguno, 0x11, 0x4a0)
		var b []byte
		b = append(b, elem(5)...)
		b = append(b, elem(2, nombre, cambios)...)
		b = append(b, finElemento...)
		b = append(b, elem(2, sesion)...)
		return append(b, finElemento...)
	})
}

// --- la orden, como la llama empaquetar.sh -----------------------------------------

type resultado struct {
	codigo          int
	salida, errores string
}

func correr(args ...string) resultado {
	var salida, errores bytes.Buffer
	codigo := ejecutar(args, &salida, &errores)
	return resultado{codigo, salida.String(), errores.String()}
}

// leerCorrer es la salida de una orden de lectura, sin el salto final, como `$(…)`.
func leerCorrer(args ...string) string { return strings.TrimRight(correr(args...).salida, "\n") }

func escribirBin(t *testing.T, ruta string, datos []byte) {
	t.Helper()
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		t.Fatal(err)
	}
}

func leerBin(t *testing.T, ruta string) []byte {
	t.Helper()
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// Las huellas de lo que dejaba android-binario.py sobre estos mismos manifiestos,
// medidas con él (python3) antes de borrarlo: los bytes que se escriben son los mismos.
const (
	huellaSDK          = "f1d1b3ac1d1d381beb2e1aae827a3a0c9f29a9898060e89fd781bc841e5011d8" // mínimo 24 y target 36
	huellaServicio     = "5c5cfcfce4fb0afb80585ec261138c206b9223382fa2060922b89d8a2dd044fb" // Avisos con 0x40000000
	huellaDosServicios = "07b465cb15e96a589dd5e64aa73998a17510aa6fb45bd23064550912af9177c2" // y PantallaServicio con 0x20
	huellaActividad    = "0fa6f472b8630cc8d5a9f408b43a710d96e54601399e1871f09b94d1527d78f9" // supportsPictureInPicture
)

func huella(datos []byte) string {
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}

// El mínimo de la protección de Play y el target, sobre XML binario de verdad: el
// ENTERO del atributo en su sitio, sin mover un byte más.
func TestMinimoYTarget(t *testing.T) {
	m := filepath.Join(t.TempDir(), "manifiesto.bin")
	escribirBin(t, m, manifiestoSDK())
	if leerCorrer("leer-min-sdk", m) != "21" {
		t.Error("no lee el mínimo 21 del manifiesto original")
	}
	if leerCorrer("leer-target-sdk", m) != "29" {
		t.Error("no lee el target 29 del manifiesto original")
	}
	if r := correr("target-sdk", m, "36"); r.codigo != 0 || r.salida != "targetSdkVersion 29 -> 36\n" || leerCorrer("leer-target-sdk", m) != "36" {
		t.Errorf("no deja el targetSdkVersion en 36: %+v, lee %s", r, leerCorrer("leer-target-sdk", m))
	}
	if leerCorrer("leer-min-sdk", m) != "21" {
		t.Error("cambiar targetSdkVersion ha cambiado también minSdkVersion")
	}
	tam := len(leerBin(t, m))
	if r := correr("min-sdk", m, "24"); r.codigo != 0 || r.salida != "minSdkVersion 21 -> 24\n" || leerCorrer("leer-min-sdk", m) != "24" {
		t.Errorf("no deja minSdkVersion en 24 para la protección de Play: %+v", r)
	}
	if leerCorrer("leer-target-sdk", m) != "36" {
		t.Error("cambiar minSdkVersion ha perdido targetSdkVersion 36")
	}
	if len(leerBin(t, m)) != tam {
		t.Error("cambiar el mínimo ha movido el tamaño del XML binario")
	}
	antes := leerBin(t, m)
	if r := correr("min-sdk", m, "24"); r.codigo != 0 || r.salida != "minSdkVersion 24 -> 24\n" || !bytes.Equal(leerBin(t, m), antes) {
		t.Error("aplicar mínimo 24 por segunda vez cambia el manifiesto")
	}
	// Los mismos bytes que dejaba android-binario.py (medidos con él antes de borrarlo):
	// el rawValue a 0xFFFFFFFF y el dato al nivel, nada más.
	if h := huella(leerBin(t, m)); h != huellaSDK {
		t.Errorf("el manifiesto con mínimo 24 y target 36 no es el que dejaba el guion: %s", h)
	}
	// Un manifiesto sin el servicio de avisos no se da por bueno.
	if r := correr("servicio-en-primer-plano", m, "eu.sytue.nativo.Avisos", "0x40000000"); r.codigo == 0 ||
		!strings.Contains(r.errores, `se esperaba un <service android:name="eu.sytue.nativo.Avisos"> y hay 0`) {
		t.Errorf("da por bueno un manifiesto sin el servicio de avisos: %+v", r)
	}
}

// El atributo nuevo tiene que quedar leíble, ordenado por identificador y sin tocar lo demás.
func TestServicioEnPrimerPlano(t *testing.T) {
	s := filepath.Join(t.TempDir(), "servicio.bin")
	escribirBin(t, s, manifiestoServicio())
	if leerCorrer("leer-servicio", s, "eu.sytue.nativo.Avisos") != "" {
		t.Error("lee un foregroundServiceType que el servicio no lleva")
	}
	r := correr("servicio-en-primer-plano", s, "eu.sytue.nativo.Avisos", "0x40000000")
	if r.codigo != 0 || r.salida != "eu.sytue.nativo.Avisos: foregroundServiceType 0x40000000\n" || leerCorrer("leer-servicio", s, "eu.sytue.nativo.Avisos") != "0x40000000" {
		t.Errorf("no deja el servicio de avisos con foregroundServiceType specialUse: %+v, lee %s", r, leerCorrer("leer-servicio", s, "eu.sytue.nativo.Avisos"))
	}
	if h := huella(leerBin(t, s)); h != huellaServicio {
		t.Errorf("el manifiesto con el servicio de avisos no es el que dejaba el guion: %s", h)
	}
	if r := correr("servicio-en-primer-plano", s, "eu.sytue.nativo.Avisos", "0x40000000"); r.codigo == 0 ||
		!strings.Contains(r.errores, "ya lleva foregroundServiceType") {
		t.Errorf("mete foregroundServiceType dos veces: %+v", r)
	}
	// Un segundo servicio en el mismo manifiesto (el de compartir pantalla de Rooms) reutiliza
	// la cadena y no pisa al primero.
	if correr("servicio-en-primer-plano", s, "eu.sytue.nativo.PantallaServicio", "0x20").codigo != 0 ||
		leerCorrer("leer-servicio", s, "eu.sytue.nativo.PantallaServicio") != "0x20" ||
		leerCorrer("leer-servicio", s, "eu.sytue.nativo.Avisos") != "0x40000000" {
		t.Error("no da su tipo a un segundo servicio sin tocar el primero")
	}
	if h := huella(leerBin(t, s)); h != huellaDosServicios {
		t.Errorf("el manifiesto con los dos servicios no es el que dejaba el guion: %s", h)
	}
	// Y un manifiesto con servicios pero sin actividad no admite la imagen dentro de imagen.
	if r := correr("imagen-en-imagen", s); r.codigo == 0 || !strings.Contains(r.errores, "se esperaba un <activity> y hay 0") {
		t.Errorf("da por bueno un manifiesto sin actividad para la imagen dentro de imagen: %+v", r)
	}
}

// La imagen dentro de imagen: supportsPictureInPicture en la GoNativeActivity, leíble, una
// sola vez, y sin confundirse con una segunda <activity> (SesionDesbloqueo).
func TestImagenDentroDeImagen(t *testing.T) {
	a := filepath.Join(t.TempDir(), "actividad.bin")
	escribirBin(t, a, manifiestoActividad())
	if leerCorrer("leer-imagen-en-imagen", a) != "" {
		t.Error("lee supportsPictureInPicture en una actividad que no lo lleva")
	}
	if r := correr("imagen-en-imagen", a); r.codigo != 0 || r.salida != "activity: supportsPictureInPicture\n" || leerCorrer("leer-imagen-en-imagen", a) != "true" {
		t.Errorf("no deja la actividad con supportsPictureInPicture: %+v, lee %s", r, leerCorrer("leer-imagen-en-imagen", a))
	}
	if h := huella(leerBin(t, a)); h != huellaActividad {
		t.Errorf("el manifiesto con la imagen dentro de imagen no es el que dejaba el guion: %s", h)
	}
	if r := correr("imagen-en-imagen", a); r.codigo == 0 || !strings.Contains(r.errores, "<activity> ya lleva supportsPictureInPicture") {
		t.Errorf("mete supportsPictureInPicture dos veces: %+v", r)
	}
}

// El atributo entra en su sitio por identificador, y los índices de id/class/style de
// detrás se corren con él: Android recorre los atributos en orden.
func TestElAtributoNuevoVaEnOrden(t *testing.T) {
	cad := []string{"name", "exported", "service", "eu.sytue.nativo.Avisos", "ns", "manifest"}
	// exported (0x01010010) y luego un atributo con id mayor que foregroundServiceType.
	datos := axml(cad, [2]uint32{atrNombre, 0x01010600}, func(elem func(uint32, ...[]byte) []byte) []byte {
		e := elem(2, atr(4, 0, 3, 0x03, 3), atr(4, 1, ninguno, 0x12, 0))
		binary.LittleEndian.PutUint16(e[16+14:], 2) // el «id» es el segundo atributo
		return append(elem(5), e...)
	})
	s := filepath.Join(t.TempDir(), "orden.bin")
	escribirBin(t, s, datos)
	if r := correr("servicio-en-primer-plano", s, "eu.sytue.nativo.Avisos", "0x20"); r.codigo != 0 {
		t.Fatalf("falla: %+v", r)
	}
	if leerCorrer("leer-servicio", s, "eu.sytue.nativo.Avisos") != "0x20" {
		t.Fatal("el atributo no se lee")
	}
	nuevo := leerBin(t, s)
	m, err := leerManifiesto(nuevo)
	if err != nil {
		t.Fatal(err)
	}
	var e elemento
	for _, tr := range m.trozos {
		if tr.tipo == trozoElemento {
			e = leerElemento(nuevo, tr) // el segundo: el <service>
		}
	}
	ids := make([]uint32, 0, e.aNum)
	for k := range e.aNum {
		ids = append(ids, recurso(m.ids, i32(nuevo, e.ext+e.aIni+k*20+4)))
	}
	if len(ids) != 3 || ids[0] != atrNombre || ids[1] != tipoServicio || ids[2] != 0x01010600 {
		t.Fatalf("atributos en este orden: %x", ids)
	}
	if id := u16(nuevo, e.ext+14); id != 3 {
		t.Fatalf("el índice del atributo id no se corrió con la inserción: %d", id)
	}
}

func TestNoEsUnManifiesto(t *testing.T) {
	n := filepath.Join(t.TempDir(), "no-manifiesto.bin")
	escribirBin(t, n, []byte("no es xml"))
	for _, args := range [][]string{
		{"target-sdk", n, "36"},
		{"leer-min-sdk", n},
		{"servicio-en-primer-plano", n, "x", "1"},
		{"imagen-en-imagen", n},
		{"leer-servicio", n, "x"},
		{"leer-imagen-en-imagen", n},
	} {
		if r := correr(args...); r.codigo != 1 || r.errores == "" {
			t.Errorf("%v da por bueno un fichero que no es un manifiesto: %+v", args, r)
		}
	}
	if !bytes.Equal(leerBin(t, n), []byte("no es xml")) {
		t.Error("ha tocado el fichero que no es un manifiesto")
	}
}

// Un manifiesto cortado o mentiroso se rechaza con un error, nunca con un pánico (que
// saldría con otro código) ni reservando lo que diga un tamaño inventado.
func TestManifiestoRotoNoEntraEnPanico(t *testing.T) {
	buenos := map[string][]byte{"sdk": manifiestoSDK(), "servicio": manifiestoServicio(), "actividad": manifiestoActividad()}
	dir := t.TempDir()
	for nombre, bueno := range buenos {
		for corte := 0; corte < len(bueno); corte += 3 {
			roto := append([]byte(nil), bueno[:corte]...)
			ruta := filepath.Join(dir, nombre)
			for _, args := range [][]string{
				{"leer-target-sdk", ruta},
				{"target-sdk", ruta, "36"},
				{"leer-servicio", ruta, "eu.sytue.nativo.Avisos"},
				{"servicio-en-primer-plano", ruta, "eu.sytue.nativo.Avisos", "0x20"},
				{"leer-imagen-en-imagen", ruta},
				{"imagen-en-imagen", ruta},
			} {
				escribirBin(t, ruta, roto)
				if r := correr(args...); r.codigo != 0 && r.codigo != 1 {
					t.Fatalf("%s cortado en %d, %v: código %d", nombre, corte, args, r.codigo)
				}
			}
		}
	}
	// Un pool que dice tener cuatro mil millones de cadenas.
	mentira := manifiestoSDK()
	binary.LittleEndian.PutUint32(mentira[8+8:], 0xFFFFFFF0)
	ruta := filepath.Join(dir, "mentira")
	escribirBin(t, ruta, mentira)
	if r := correr("leer-target-sdk", ruta); r.codigo != 1 {
		t.Fatalf("un pool imposible no se rechaza: %+v", r)
	}
}

func TestNivelFueraDeRangoNoTocaElFichero(t *testing.T) {
	m := filepath.Join(t.TempDir(), "manifiesto.bin")
	escribirBin(t, m, manifiestoSDK())
	for _, nivel := range []string{"-1", "4294967296", "treinta"} {
		if r := correr("target-sdk", m, nivel); r.codigo != 1 {
			t.Errorf("acepta el nivel %s: %+v", nivel, r)
		}
	}
	if !bytes.Equal(leerBin(t, m), manifiestoSDK()) {
		t.Error("un nivel imposible ha tocado el manifiesto")
	}
}

// Los números como los leía Python (int(x) e int(x, 0)): empaquetar.sh pasa «24»,
// «36» y «0x40000000», y el resto de la forma de escribirlos tiene que seguir valiendo.
func TestEnterosComoPython(t *testing.T) {
	for _, c := range []struct {
		texto string
		base  int
		valor string // vacío: error
	}{
		{"24", 10, "24"},
		{" 36\n", 10, "36"},
		{"+7", 10, "7"},
		{"-3", 10, "-3"},
		{"1_000", 10, "1000"},
		{"0x40000000", 0, "1073741824"},
		{"0X20", 0, "32"},
		{"0o17", 0, "15"},
		{"0b101", 0, "5"},
		{"0x_ff", 0, "255"},
		{"32", 0, "32"},
		{"0", 0, "0"},
		{"00", 0, "0"},
		{"-0x10", 0, "-16"},
		{"0x10", 10, ""},
		{"010", 0, ""},
		{"", 10, ""},
		{"_1", 10, ""},
		{"1_", 10, ""},
		{"1__0", 10, ""},
		{"+-1", 10, ""},
		{"0x", 0, ""},
		{"abc", 10, ""},
		{"1.5", 10, ""},
		{"0x-1", 0, ""},
	} {
		v, err := enteroPython(c.texto, c.base)
		switch {
		case c.valor == "" && err == nil:
			t.Errorf("int(%q, %d) da %s y Python falla", c.texto, c.base, v)
		case c.valor != "" && (err != nil || v.String() != c.valor):
			t.Errorf("int(%q, %d) = %v (%v), no %s", c.texto, c.base, v, err, c.valor)
		}
	}
}

func TestOrdenDesconocidaOMalContada(t *testing.T) {
	for _, args := range [][]string{nil, {"nada"}, {"target-sdk", "x"}, {"leer-min-sdk"}, {"alineacion", "x", "1", "2"}} {
		if r := correr(args...); r.codigo != 1 || !strings.Contains(r.errores, "android-binario target-sdk") || r.salida != "" {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

// --- páginas de 16 KiB ---------------------------------------------------------------

// elf64 es un ELF de 64 bits con un program header por alineación; tipo 1 es PT_LOAD.
func elf64(cabeceras ...[2]uint64) []byte {
	d := make([]byte, 64+56*len(cabeceras))
	copy(d, "\x7fELF\x02\x01\x01")
	binary.LittleEndian.PutUint64(d[0x20:], 64)
	binary.LittleEndian.PutUint16(d[0x36:], 56)
	binary.LittleEndian.PutUint16(d[0x38:], uint16(len(cabeceras)))
	for i, c := range cabeceras {
		p := 64 + 56*i
		binary.LittleEndian.PutUint32(d[p:], uint32(c[0]))
		binary.LittleEndian.PutUint64(d[p+48:], c[1])
	}
	return d
}

func TestAlineacionSobreCabecerasELF(t *testing.T) {
	dir := t.TempDir()
	for nombre, c := range map[string]struct {
		datos   []byte
		codigo  int
		mensaje string
	}{
		"16 KiB":         {elf64([2]uint64{6, 8}, [2]uint64{1, 16384}, [2]uint64{1, 65536}), 0, "2 PT_LOAD alineados a >= 16384\n"},
		"uno a 4 KiB":    {elf64([2]uint64{1, 65536}, [2]uint64{1, 4096}), 1, "PT_LOAD alineado a 4096 y Play exige 16384"},
		"sin PT_LOAD":    {elf64([2]uint64{6, 8}), 1, "no tiene ningún PT_LOAD"},
		"de 32 bits":     {append([]byte("\x7fELF\x01"), make([]byte, 60)...), 1, "no es un ELF de 64 bits"},
		"no es ELF":      {[]byte("#!/bin/sh\n"), 1, "no es un ELF de 64 bits"},
		"cuatro bytes":   {[]byte("\x7fELF"), 1, "index out of range"},
		"cabecera corta": {[]byte("\x7fELF\x02\x01\x01\x00"), 1, "unpack_from"},
	} {
		ruta := filepath.Join(dir, strings.ReplaceAll(nombre, " ", "-"))
		escribirBin(t, ruta, c.datos)
		r := correr("alineacion", ruta, "16384")
		texto := r.salida
		if c.codigo != 0 {
			texto = r.errores
		}
		if r.codigo != c.codigo || !strings.Contains(texto, c.mensaje) {
			t.Errorf("%s: %+v", nombre, r)
		}
	}
	// Un program header fuera del fichero es un error, no un pánico.
	lejos := elf64([2]uint64{1, 16384})
	binary.LittleEndian.PutUint64(lejos[0x20:], 1<<63)
	ruta := filepath.Join(dir, "lejos")
	escribirBin(t, ruta, lejos)
	if r := correr("alineacion", ruta, "16384"); r.codigo != 1 {
		t.Errorf("un program header fuera del fichero: %+v", r)
	}
}

// Go alinea sus PT_LOAD a 64 KiB en arm64 y a 4 KiB en amd64: uno pasa y otro no. Sobre
// ELF de verdad, compilados aquí, como en la prueba original.
func TestAlineacionSobreELFDeVerdad(t *testing.T) {
	if testing.Short() {
		t.Skip("compila dos binarios")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module ejemplo\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	construir := func(goarch string) string {
		salida := filepath.Join(dir, "bin-"+goarch)
		cmd := exec.Command("go", "build", "-o", salida, ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+goarch, "GOFLAGS=")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("no se pudo compilar el binario de prueba (linux/%s): %v\n%s", goarch, err, out)
		}
		return salida
	}
	if r := correr("alineacion", construir("arm64"), "16384"); r.codigo != 0 {
		t.Errorf("rechaza un ELF alineado a 64 KiB: %+v", r)
	}
	if r := correr("alineacion", construir("amd64"), "16384"); r.codigo == 0 {
		t.Error("da por buena una .so alineada a 4 KiB: Play la rechazaría")
	}
}
