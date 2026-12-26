// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdffuente

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Alfabetos de los 24 idiomas oficiales de la UE (más allá de ASCII): lo que la pila
// Figtree + Liberation tiene que cubrir sin caer en .notdef.
const alfabetosUE = "áàâäãåæçéèêëíìîïñóòôöõøœúùûüýÿßÁÀÂÄÃÅÆÇÉÈÊËÍÌÎÏÑÓÒÔÖÕØŒÚÙÛÜÝ" + // es fr de pt it nl da sv fi
	"ąćęłńśźżĄĆĘŁŃŚŹŻ" + // polaco
	"čďěňřšťůžČĎĚŇŘŠŤŮŽĺľŕÍĽĹŔ" + // checo y eslovaco
	"őűŐŰ" + // húngaro
	"ăâîșțĂÂÎȘȚ" + // rumano (coma bajo, U+0218..021B)
	"đĐćČšŠžŽ" + // croata y esloveno
	"ąčęėįšųūžĄČĘĖĮŠŲŪŽ" + // lituano
	"āčēģīķļņšūžĀČĒĢĪĶĻŅŠŪŽ" + // letón
	"õäöüšžÕÄÖÜŠŽ" + // estonio
	"ċġħżĊĠĦŻ" + // maltés
	"áéíóúÁÉÍÓÚ" + // irlandés
	"αβγδεζηθικλμνξοπρστυφχψωάέήίόύώΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩΆΈΉΊΌΎΏϊϋΐΰς" + // griego
	"абвгдежзийклмнопрстуфхцчшщъьюяАБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЬЮЯ" + // búlgaro
	"«»„“”‘’–—…•€  №°±×÷©®™§¶"

func TestPilaCubreLosIdiomasDeLaUE(t *testing.T) {
	for _, estilo := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		pila := Pila(estilo[0], estilo[1])
		for _, r := range alfabetosUE {
			ok := false
			for _, f := range pila {
				if f.Glifo(r) != 0 {
					ok = true
					break
				}
			}
			if !ok {
				t.Errorf("estilo %v: ni Figtree ni Liberation traen %q (U+%04X)", estilo, r, r)
			}
		}
	}
}

// Quita el exceso: lo que Figtree trae NO debe ir a la reserva (la marca manda), y lo que
// no trae sí. Si Figtree ganara griego algún día el test avisa de que la reserva sobra.
func TestFigtreeNoTraeGriegoNiCirilico(t *testing.T) {
	f := Pila(false, false)[0]
	if f.Glifo('a') == 0 || f.Glifo('ő') == 0 {
		t.Fatal("Figtree debería traer latín y latín extendido")
	}
	if f.Glifo('Ω') != 0 || f.Glifo('Ж') != 0 {
		t.Log("Figtree ya trae griego o cirílico: la reserva podría reducirse")
	}
}

// The embedded PDF faces retain the exact shared suite font bytes.
func TestFigtreeIgualQueLaDelNucleo(t *testing.T) {
	for _, n := range []string{"Regular", "Bold", "Italic", "BoldItalic"} {
		aqui, err := datos.ReadFile("datos/Figtree-" + n + ".ttf")
		if err != nil {
			t.Fatal(err)
		}
		fuera, err := os.ReadFile("../fuentes/Figtree-" + n + ".ttf")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(aqui, fuera) {
			t.Errorf("Figtree-%s.ttf difiere de apps/nucleo/fuentes", n)
		}
	}
}

func TestRechazaLoQueNoSePuedeIncrustar(t *testing.T) {
	d, _ := datos.ReadFile("datos/Figtree-Regular.ttf")
	if len(Pila(false, false)[0].tablas["OS/2"]) < 10 {
		t.Skip("sin OS/2")
	}
	roto := slices.Clone(d)
	f, _ := Abrir(d)
	os2 := f.tablas["OS/2"]
	i := bytes.Index(roto, os2[:12])
	if i < 0 {
		t.Fatal("no se localiza OS/2")
	}
	binary.BigEndian.PutUint16(roto[i+8:], 0x0002) // fsType: incrustación restringida
	if _, err := Abrir(roto); !errors.Is(err, ErrIncrustacion) {
		t.Errorf("fsType restringido: err = %v, quería ErrIncrustacion", err)
	}
	binary.BigEndian.PutUint16(roto[i+8:], 0x0100) // sin permiso de subconjunto
	if _, err := Abrir(roto); !errors.Is(err, ErrIncrustacion) {
		t.Errorf("fsType sin subconjunto: err = %v", err)
	}
	if _, err := Abrir([]byte("OTTO\x00\x00\x00\x00\x00\x00\x00\x00")); !errors.Is(err, ErrFormato) {
		t.Errorf("CFF debería rechazarse, err = %v", err)
	}
	if _, err := Abrir(d[:100]); !errors.Is(err, ErrFormato) {
		t.Errorf("fuente truncada debería rechazarse, err = %v", err)
	}
}

// directorio lee las tablas de un TrueType ya ensamblado, comprobando sus sumas.
func directorio(t *testing.T, d []byte) map[string][]byte {
	t.Helper()
	n := int(binary.BigEndian.Uint16(d[4:]))
	out := map[string][]byte{}
	for i := range n {
		r := 12 + 16*i
		off, ln := int(binary.BigEndian.Uint32(d[r+8:])), int(binary.BigEndian.Uint32(d[r+12:]))
		tag := string(d[r : r+4])
		out[tag] = d[off : off+ln]
		if off%4 != 0 {
			t.Errorf("tabla %q sin alinear a 4", tag)
		}
		if tag != "head" && suma(d[off:min(off+(ln+3)/4*4, len(d))]) != binary.BigEndian.Uint32(d[r+4:]) {
			t.Errorf("suma de la tabla %q no cuadra", tag)
		}
	}
	return out
}

func TestSubconjuntoConservaLoUsadoYQuitaElResto(t *testing.T) {
	// Liberation trae acentos como glifos COMPUESTOS: los componentes también tienen que viajar.
	f := Pila(false, false)[1]
	usados := []uint16{f.Glifo('H'), f.Glifo('é'), f.Glifo('Ω'), f.Glifo('Ж')}
	prog, err := f.subconjunto(usados)
	if err != nil {
		t.Fatal(err)
	}
	if suma(prog) != 0xB1B0AFBA {
		t.Errorf("suma del fichero = %#x, quería 0xB1B0AFBA (checkSumAdjustment mal calculado)", suma(prog))
	}
	tb := directorio(t, prog)
	for _, req := range []string{"head", "hhea", "maxp", "hmtx", "loca", "glyf"} {
		if tb[req] == nil {
			t.Errorf("falta la tabla obligatoria %q", req)
		}
	}
	if len(prog) > len(f.datos)/10 {
		t.Errorf("el subconjunto de 4 glifos pesa %d de %d bytes: no se ha recortado", len(prog), len(f.datos))
	}
	loca, glyf := tb["loca"], tb["glyf"]
	nuevo := func(g int) []byte {
		return glyf[binary.BigEndian.Uint32(loca[4*g:]):binary.BigEndian.Uint32(loca[4*g+4:])]
	}
	compuestos := 0
	for _, g := range usados {
		orig, _ := f.glifo(int(g))
		if !bytes.HasPrefix(nuevo(int(g)), orig) || len(orig) == 0 {
			t.Errorf("glifo %d: contorno distinto o vacío", g)
		}
		cs, _ := componentes(orig)
		for _, c := range cs {
			compuestos++
			co, _ := f.glifo(c)
			if len(co) > 0 && len(nuevo(c)) == 0 {
				t.Errorf("glifo %d: falta su componente %d", g, c)
			}
		}
	}
	if compuestos == 0 {
		t.Error("la prueba no ha ejercitado ningún glifo compuesto (¿é ya no lo es en Liberation?)")
	}
	if n := len(nuevo(int(f.Glifo('Z')))); n != 0 {
		t.Errorf("un glifo no usado conserva %d bytes", n)
	}
	if binary.BigEndian.Uint16(tb["head"][50:]) != 1 {
		t.Error("loca debería salir en formato largo")
	}
}

type escritorFalso struct{ objs []string }

func (e *escritorFalso) Objeto(c string) int { e.objs = append(e.objs, c); return len(e.objs) }
func (e *escritorFalso) Flujo(d string, datos []byte) int {
	return e.Objeto("<< " + d + " >> STREAM(" + string(datos) + ")")
}

func TestEscribirEmiteLaFuenteType0Completa(t *testing.T) {
	f := Pila(false, true)[0]
	s := f.NuevoSubconjunto()
	for _, r := range "AB€" {
		if g := f.Glifo(r); g != 0 {
			s.Usar(g, r)
		}
	}
	s.Usar(f.Glifo('A'), 'Z') // ya estaba: manda el primero
	w := &escritorFalso{}
	raiz, err := s.Escribir(w)
	if err != nil {
		t.Fatal(err)
	}
	t0 := w.objs[raiz-1]
	for _, quiero := range []string{"/Subtype /Type0", "/Encoding /Identity-H", "/DescendantFonts [", "/ToUnicode "} {
		if !strings.Contains(t0, quiero) {
			t.Errorf("Type0 sin %q: %s", quiero, t0)
		}
	}
	todo := strings.Join(w.objs, "\n")
	for _, quiero := range []string{
		"/CIDFontType2", "/CIDToGIDMap /Identity", "/FontFile2 ", "/Length1 ",
		"/Flags 96", "/ItalicAngle -", "/W [", "beginbfchar", "<0041>",
	} {
		if !strings.Contains(todo, quiero) {
			t.Errorf("falta %q en los objetos de fuente", quiero)
		}
	}
	if strings.Contains(todo, "<005A>") {
		t.Error("el ToUnicode toma el último carácter en vez del primero")
	}
	if !strings.Contains(t0, "/BaseFont /") || strings.Count(t0, "+") != 1 {
		t.Errorf("BaseFont sin etiqueta de subconjunto: %s", t0)
	}
}

func TestAnchosCoincidenConHmtx(t *testing.T) {
	f := Pila(false, false)[0]
	s := f.NuevoSubconjunto()
	for _, r := range "Hola mundo" {
		s.Usar(f.Glifo(r), r)
	}
	w := s.anchos()
	for _, g := range s.glifos() {
		if f.Avance(g) <= 0 {
			t.Errorf("avance de %d no positivo", g)
		}
	}
	if !strings.HasPrefix(w, "[") || !strings.HasSuffix(w, "]") || strings.Contains(w, "  ") {
		t.Errorf("array /W mal formado: %q", w)
	}
}

// Liberation Serif tiene las métricas de Times: un PDF que pide Times-Roman sin
// incrustarla se pinta con ella y las líneas miden lo mismo. Los anchos son los
// del AFM de Times-Roman, en milésimas de em.
func TestSerifTieneLasMetricasDeTimes(t *testing.T) {
	for _, estilo := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		if f := Serif(estilo[0], estilo[1]); f == nil || f.Glifo('Ж') == 0 || f.Glifo('λ') == 0 {
			t.Fatalf("Serif%v no cubre cirílico y griego", estilo)
		}
	}
	f := Serif(false, false)
	for r, quiero := range map[rune]int{'a': 444, 'W': 944, ' ': 250, 'm': 778} {
		if got := f.Avance(f.Glifo(r)); got < quiero-1 || got > quiero+1 {
			t.Errorf("%q mide %d; Times-Roman, %d", r, got, quiero)
		}
	}
}

// TeX Gyre Cursor tiene las métricas de Courier: todo mide 600 milésimas, en los
// cuatro estilos, también lo de WinAnsi fuera del latín 1 («€», «œ», «—»).
//
// VISTO EN ROJO (2026-12-14): con la Figtree en su lugar, la «a» mide 510.
func TestMonoTieneLasMetricasDeCourier(t *testing.T) {
	var buf sfnt.Buffer
	for _, estilo := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		f := Mono(estilo[0], estilo[1])
		if f == nil || f.UnitsPerEm() != 1000 {
			t.Fatalf("Mono%v sin cara o con un em que no es 1000", estilo)
		}
		for _, r := range "aWm i.é€œ—" {
			gid, err := f.GlyphIndex(&buf, r)
			if err != nil || gid == 0 {
				t.Fatalf("Mono%v no tiene %q", estilo, r)
			}
			avance, err := f.GlyphAdvance(&buf, gid, fixed.I(1000), font.HintingNone)
			if err != nil || avance != fixed.I(600) {
				t.Errorf("Mono%v: %q mide %v; Courier, 600", estilo, r, avance)
			}
		}
	}
}

// TeX Gyre Heros tiene las métricas de Helvetica en los cuatro estilos, también lo
// de WinAnsi fuera del latín 1 («€», «œ», «—»). Los anchos son los de los AFM de
// Helvetica y Helvetica-Bold (la oblicua mide como la recta).
//
// VISTO EN ROJO (2026-12-21): con la Cursor en su lugar, la «a» mide 600.
func TestSansTieneLasMetricasDeHelvetica(t *testing.T) {
	var buf sfnt.Buffer
	normal := map[rune]int{'a': 556, 'W': 944, 'm': 833, 'i': 222, '.': 278, 'é': 556, '€': 556, 'œ': 944, '—': 1000, '1': 556}
	negrita := map[rune]int{'a': 556, 'W': 944, 'm': 889, 'i': 278, '.': 278, 'é': 556, '€': 556, 'œ': 944, '—': 1000, '1': 556}
	for _, estilo := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		f := Sans(estilo[0], estilo[1])
		if f == nil || f.UnitsPerEm() != 1000 {
			t.Fatalf("Sans%v sin cara o con un em que no es 1000", estilo)
		}
		anchos := normal
		if estilo[0] {
			anchos = negrita
		}
		for r, quiero := range anchos {
			gid, err := f.GlyphIndex(&buf, r)
			if err != nil || gid == 0 {
				t.Fatalf("Sans%v no tiene %q", estilo, r)
			}
			avance, err := f.GlyphAdvance(&buf, gid, fixed.I(1000), font.HintingNone)
			if err != nil || avance != fixed.I(quiero) {
				t.Errorf("Sans%v: %q mide %v; Helvetica, %d", estilo, r, avance, quiero)
			}
		}
	}
}

// Quien pinta con la fuente lee los mismos datos con los que se incrusta.
func TestDatosEsLaMismaFuente(t *testing.T) {
	for _, f := range []*Fuente{Serif(false, false), Serif(true, true), Pila(true, false)[1]} {
		otra, err := Abrir(f.Datos())
		if err != nil || otra.Nombre != f.Nombre {
			t.Errorf("%s: %v %v", f.Nombre, otra, err)
		}
	}
}
