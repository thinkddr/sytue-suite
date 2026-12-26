// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Límites del lector ante un PDF hostil.
//
// Los dos fallos que cubre se midieron antes de arreglarlos, y por eso estas
// pruebas llevan el número: un PDF de ~4 MB de «[» reventaba la pila de Go con
// `fatal error: stack overflow` —no es un pánico, no se puede recuperar, y se
// llevaba el servicio entero—, y un flujo de 2 MB de Flate se hinchaba a 1 GiB
// (8,6 s, 2,6 GiB asignados) antes de que nadie mirara qué había dentro.
package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"math"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLectorNoSeCaeConArraysAnidadosSinFin(t *testing.T) {
	// 4 000 000 de niveles: antes, `fatal error: stack overflow`.
	for _, abre := range []string{"[", "<</A "} {
		cuerpo := strings.Repeat(abre, 4_000_000)
		pdf := pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
			`<< /Type /Catalog /Pages 2 0 R /X ` + cuerpo + ` >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>`,
		})
		inicio := time.Now()
		_, _ = LeerPDF(pdf) // abre o no abre: lo que no puede es matar el proceso
		if d := time.Since(inicio); d > 5*time.Second {
			t.Errorf("%q anidado: tardó %v", abre, d)
		}
	}
}

func TestIntDesdeInt64RespetaLimitesDeInt(t *testing.T) {
	for _, v := range []int64{int64(math.MinInt), int64(math.MaxInt)} {
		got, ok := intDesdeInt64(v)
		if !ok || int64(got) != v {
			t.Errorf("intDesdeInt64(%d) = %d, %t", v, got, ok)
		}
	}
	if math.MaxInt < math.MaxInt64 {
		maxInt, minInt := int64(math.MaxInt), int64(math.MinInt)
		if _, ok := intDesdeInt64(maxInt + 1); ok {
			t.Error("se aceptó un valor por encima de MaxInt")
		}
		if _, ok := intDesdeInt64(minInt - 1); ok {
			t.Error("se aceptó un valor por debajo de MinInt")
		}
	}
}

func TestCargarSeccionXrefRechazaOffsetsFueraDelFichero(t *testing.T) {
	d := &PDFDoc{buf: []byte("%PDF-")}
	for _, off := range []int64{-1, math.MaxInt64} {
		if _, err := d.cargarSeccionXref(off, map[int]bool{}); !errors.Is(err, ErrPDFCorrupto) {
			t.Errorf("offset %d: se esperaba ErrPDFCorrupto, recibido %v", off, err)
		}
	}
}

func TestAnchosDeXrefRechazaValoresInvalidos(t *testing.T) {
	for _, n := range []int64{-1, 9, math.MaxInt64} {
		_, err := anchosDeXref(pdfDict{"W": pdfArray{int64(1), n, int64(1)}})
		if !errors.Is(err, ErrPDFCorrupto) {
			t.Errorf("ancho %d: se esperaba ErrPDFCorrupto, recibido %v", n, err)
		}
	}
	if got, err := anchosDeXref(pdfDict{"W": pdfArray{int64(1), int64(2), int64(1)}}); err != nil || got != [3]int{1, 2, 1} {
		t.Errorf("anchosDeXref válidos = %v, %v", got, err)
	}
}

func TestImagenDentroDelLimiteNoDesbordaElProducto(t *testing.T) {
	if imagenDentroDelLimite(maxPixelesImagen/2+1, 2) {
		t.Error("se aceptó una imagen que supera el límite")
	}
	if !imagenDentroDelLimite(maxPixelesImagen/2, 2) {
		t.Error("se rechazó una imagen justo dentro del límite")
	}
	if imagenDentroDelLimite(math.MaxInt, 2) {
		t.Error("se aceptó una dimensión cuyo producto desborda")
	}
	if imagenDentroDelLimite(1<<32, 1<<32) {
		t.Error("se aceptó 2³² × 2³², cuyo producto da la vuelta a 0")
	}
}

func TestAreaExcedeNoDesbordaElProducto(t *testing.T) {
	casos := []struct {
		ancho, alto int
		excede      bool
	}{
		{100, 100, false},
		{0, 1 << 40, false}, // un lado vacío no ocupa nada
		{1 << 40, 0, false},
		{-1, 5, true},
		{5, -1, true},
		{maxPixelesJBIG2 / 2, 2, false},
		{maxPixelesJBIG2/2 + 1, 2, true},
		{1<<32 - 1, 1<<32 - 1, true}, // dos campos de 32 bits de JBIG2: el producto sale negativo
		{1 << 32, 1 << 32, true},     // /Width y /Height de 2³²: sale 0
		{math.MaxInt, math.MaxInt, true},
	}
	for _, c := range casos {
		if got := areaExcede(c.ancho, c.alto, maxPixelesJBIG2); got != c.excede {
			t.Errorf("areaExcede(%d, %d) = %v, quería %v", c.ancho, c.alto, got, c.excede)
		}
	}
}

// Una región JBIG2 declara su ancho y su alto en dos campos de 32 bits. Con los
// dos a 0xFFFFFFFF el producto desbordaba a negativo, pasaba el tope y
// `make` caía con «len out of range»: lo encontró el fuzzing en una región de
// refinamiento. Ahora la región se rechaza y la imagen da error, sin caer.
func TestJBIG2RegionDe32BitsNoTiraLaApp(t *testing.T) {
	enorme := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	info := append(append([]byte(nil), enorme...), make([]byte, 9)...) // ancho, alto, x, y y combinación
	segmentos := map[string][]byte{
		"genérica (38)":       segmentoJBIG2(1, 38, nil, append(append(info, 0), make([]byte, 16)...)),
		"refinamiento (42)":   segmentoJBIG2(1, 42, nil, append(append(info, 1), make([]byte, 16)...)),
		"texto (6)":           segmentoJBIG2(1, 6, nil, append(info, make([]byte, 24)...)),
		"genérica intermedia": segmentoJBIG2(1, 36, nil, append(append(info, 0), make([]byte, 16)...)),
	}
	for nombre, datos := range segmentos {
		if _, err := descomprimirJBIG2(datos, nil, 16, 8); err == nil {
			t.Errorf("%s de 0xFFFFFFFF × 0xFFFFFFFF: sin error", nombre)
		}
	}
}

// Lo mismo con una imagen del PDF: /Width y /Height de 2³² dan un producto de 0
// y pasaban el tope. El estarcido, la compresión y la búsqueda de escaneos para
// el OCR reservaban entonces un lienzo de 2³² × 2³² y la app caía al abrir el
// fichero. Ahora la imagen no se pinta ni se lista.
func TestImagenDeLadosQueDesbordanNoTiraLaApp(t *testing.T) {
	for _, extra := range []string{"/ColorSpace /DeviceRGB /BitsPerComponent 8", "/ImageMask true"} {
		contenido := "q 100 0 0 100 0 0 cm /Im1 Do Q"
		datos := pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /XObject << /Im1 5 0 R >> >> /Contents 4 0 R >>`,
			"<< /Length " + strconv.Itoa(len(contenido)) + " >>\nstream\n" + contenido + "\nendstream",
			"<< /Type /XObject /Subtype /Image /Width 4294967296 /Height 4294967296 " + extra +
				" /Length 3 >>\nstream\nabc\nendstream",
		})
		d, err := LeerPDF(datos)
		if err != nil {
			t.Fatalf("%s: LeerPDF: %v", extra, err)
		}
		if _, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 0.5}); err != nil {
			t.Errorf("%s: RenderizarPaginaRGBA: %v", extra, err)
		}
		if _, err := d.RenderizarPaginaSVG(0, OpcionesRender{Escala: 0.5}); err != nil {
			t.Errorf("%s: RenderizarPaginaSVG: %v", extra, err)
		}
		if ims, _ := d.ImagenesColocadas(0); len(ims) != 0 {
			t.Errorf("%s: ImagenesColocadas = %d, quería 0", extra, len(ims))
		}
		if _, _, err := ComprimirPDF(d, CompresionFuerte); err != nil {
			t.Errorf("%s: ComprimirPDF: %v", extra, err)
		}
	}
}

// El límite de seguridad debe salir hasta el llamador, también al saltar una
// clave inválida; tratarlo como truncado reiniciaba el análisis del PDF hostil.
func TestElLimiteDeAnidadoNoSeTrataComoTruncado(t *testing.T) {
	for nombre, cuerpo := range map[string]string{
		"array":          strings.Repeat("[", maxAnidadoObjeto+2),
		"diccionario":    strings.Repeat("<</A ", maxAnidadoObjeto+2),
		"clave inválida": "<< " + strings.Repeat("[", maxAnidadoObjeto+2),
	} {
		t.Run(nombre, func(t *testing.T) {
			d := &PDFDoc{}
			_, err := d.parsearObjeto(&pdfLexer{buf: []byte(cuerpo)})
			if !errors.Is(err, errAnidadoDemasiado) {
				t.Fatalf("el límite de seguridad debe propagarse: %v", err)
			}
		})
	}
}

func TestEnterosPDFSeAjustanAlRangoDeInt(t *testing.T) {
	casos := []struct {
		texto string
		ok    bool
	}{
		{"2147483647", true},
		{"-2147483648", true},
		{"2147483648", strconv.IntSize == 64},
		{"-2147483649", strconv.IntSize == 64},
		{"9223372036854775807", strconv.IntSize == 64},
		{"-9223372036854775808", strconv.IntSize == 64},
	}
	for _, caso := range casos {
		t.Run(caso.texto, func(t *testing.T) {
			entero, ok := (&pdfLexer{buf: []byte(caso.texto)}).entero()
			if ok != caso.ok {
				t.Errorf("entero(): valor=%d ok=%t; quería ok=%t", entero, ok, caso.ok)
			}
			numero, _, ok := (&pdfLexer{buf: []byte(caso.texto)}).numero()
			if ok != caso.ok {
				t.Errorf("numero(): valor=%v ok=%t; quería ok=%t", numero, ok, caso.ok)
			}
		})
	}
}

// Las cifras se cuentan aquí y no en strconv: han de dar lo mismo, también en los bordes.
func TestEnteroEscritoComoStrconv(t *testing.T) {
	comprobar := func(s string) {
		quiero, err := strconv.ParseInt(s, 10, 0)
		v, cabe := enteroEscrito([]byte(s))
		if cabe != (err == nil) || (cabe && v != quiero) {
			t.Errorf("%s: %d %v; strconv dice %d %v", s, v, cabe, quiero, err)
		}
	}
	for _, s := range []string{"0", "-0", "+0", "7", "+7", "-7", "007", "0000000000000000000000012", "100000", "1" + strings.Repeat("0", 30)} {
		comprobar(s)
	}
	for _, borde := range []int64{math.MaxInt32, math.MaxInt64} {
		for d := range uint64(12) {
			n := strconv.FormatUint(uint64(borde)-5+d, 10)
			comprobar(n)
			comprobar("-" + n)
		}
	}
}

func TestLectorSigueLeyendoLoAnidadoDeVerdad(t *testing.T) {
	// Cien niveles caben de sobra: un PDF real no pasa de una docena.
	cuerpo := strings.Repeat("[", 100) + "7" + strings.Repeat("]", 100)
	d, err := LeerPDF(pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R /X ` + cuerpo + ` >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>`,
	}))
	if err != nil {
		t.Fatalf("un anidado razonable debe abrir: %v", err)
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	v := raiz["X"]
	for i := range 100 {
		a, ok := v.(pdfArray)
		if !ok || len(a) != 1 {
			t.Fatalf("nivel %d: %T", i, v)
		}
		v = a[0]
	}
	if n, _ := comoEntero(v); n != 7 {
		t.Errorf("el valor del fondo = %v, quería 7", v)
	}
}

func TestInflarSeNiegaAHincharseSinFin(t *testing.T) {
	var zb bytes.Buffer
	zw := zlib.NewWriter(&zb)
	bloque := make([]byte, 1<<20)
	for range maxFlujoInflado>>20 + 72 { // ~200 MiB de ceros
		_, _ = zw.Write(bloque)
	}
	_ = zw.Close()

	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	inicio := time.Now()
	out, err := inflar(zb.Bytes())
	duracion := time.Since(inicio)
	runtime.ReadMemStats(&despues)
	if !errors.Is(err, errFlujoDemasiadoGrande) || out != nil {
		t.Fatalf("debería negarse con errFlujoDemasiadoGrande: len=%d err=%v", len(out), err)
	}
	// La duración se observa, pero no decide la seguridad: bajo -race y con
	// otros paquetes compilando, el reloj de pared mide también la contención.
	// El contador de TestLeerAcotadoSeDetieneEnElPrimerByteDeExceso demuestra
	// exactamente cuánto trabajo admite el lector antes de rechazar la bomba.
	t.Logf("rechazo Flate: %v; asignaciones: %d MiB", duracion, (despues.TotalAlloc-antes.TotalAlloc)>>20)
	// Tope de memoria: lo asignado no pasa de unas pocas veces el límite.
	if mib := (despues.TotalAlloc - antes.TotalAlloc) >> 20; mib > 4*maxFlujoInflado>>20 {
		t.Errorf("asignó %d MiB para rechazar un flujo de %d MiB", mib, maxFlujoInflado>>20)
	}
}

// contadorFlujoPDF produce un flujo finito de ceros sin reservarlo entero.
// Cuenta bytes entregados al lector: el tiempo de un runner no cambia ese límite.
type contadorFlujoPDF struct {
	restantes int
	leidos    int
}

func (c *contadorFlujoPDF) Read(p []byte) (int, error) {
	if c.restantes == 0 {
		return 0, io.EOF
	}
	n := min(len(p), c.restantes)
	clear(p[:n])
	c.restantes -= n
	c.leidos += n
	return n, nil
}

func TestLeerAcotadoSeDetieneEnElPrimerByteDeExceso(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		bytes  int
	}{
		{"EOF justo en el límite", maxFlujoInflado},
		{"un byte de exceso", maxFlujoInflado + 1},
		{"cola sin consumir", maxFlujoInflado + 32<<10},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			r := &contadorFlujoPDF{restantes: caso.bytes}
			out, err := leerAcotado(r)
			if caso.bytes == maxFlujoInflado {
				if err != nil || len(out) != maxFlujoInflado {
					t.Fatalf("EOF en el límite: len=%d err=%v", len(out), err)
				}
			} else if !errors.Is(err, errFlujoDemasiadoGrande) || out != nil {
				t.Fatalf("el byte de exceso debe rechazar el flujo: len=%d err=%v", len(out), err)
			}
			if esperado := min(caso.bytes, maxFlujoInflado+1); r.leidos != esperado {
				t.Errorf("leyó %d bytes; debía detenerse en %d", r.leidos, esperado)
			}
		})
	}
}

// Con lo previsto, una sola reserva de ese tamaño, quepa justo, sobre o falte.
func TestLeerAcotadoPrevisto(t *testing.T) {
	const previsto = 100 << 10
	for _, n := range []int{0, 1, previsto - 1, previsto, previsto + 1, 3 * previsto} {
		out, err := leerAcotadoPrevisto(&contadorFlujoPDF{restantes: n}, previsto)
		if err != nil || len(out) != n {
			t.Fatalf("%d bytes: len=%d err=%v", n, len(out), err)
		}
		if n <= previsto && cap(out) != previsto {
			t.Errorf("%d bytes con %d previstos: capacidad %d, se reservó de más", n, previsto, cap(out))
		}
	}
}

func TestInflarSigueAbriendoLoNormal(t *testing.T) {
	var zb bytes.Buffer
	zw := zlib.NewWriter(&zb)
	_, _ = zw.Write([]byte("hola, PDF"))
	_ = zw.Close()
	out, err := inflar(zb.Bytes())
	if err != nil || string(out) != "hola, PDF" {
		t.Fatalf("inflar = %q, %v", out, err)
	}
}

// Con la suma Adler-32 del final equivocada los datos ya salieron enteros; antes
// se descartaban y se reintentaba como deflate crudo, que fallaba en la cabecera.
func TestInflarAceptaSumaDeComprobacionErronea(t *testing.T) {
	var zb bytes.Buffer
	zw := zlib.NewWriter(&zb)
	_, _ = zw.Write([]byte("hola, PDF"))
	_ = zw.Close()
	b := zb.Bytes()
	b[len(b)-1] ^= 0xFF
	out, err := inflar(b)
	if err != nil || string(out) != "hola, PDF" {
		t.Fatalf("inflar = %q, %v", out, err)
	}
}

func TestRunLengthNoSeHinchaSinFin(t *testing.T) {
	// Cada par de bytes (129, x) escribe 128 repeticiones: 64 a 1.
	entrada := bytes.Repeat([]byte{129, 'x'}, maxFlujoInflado/64+1_000_000)
	out := decodificarRunLength(entrada)
	if len(out) > maxFlujoInflado {
		t.Errorf("RunLength produjo %d bytes, el tope es %d", len(out), maxFlujoInflado)
	}
}
