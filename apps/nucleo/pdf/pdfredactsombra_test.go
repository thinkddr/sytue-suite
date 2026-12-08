// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de los degradados de malla y de función que pinta `sh`: se rasterizan
// en su extensión, la zona se pone a negro en la imagen y sus datos no viajan.
//
// Cada prueba mira lo mismo que las de imágenes: que los bytes del degradado
// (los vértices de la malla, las muestras de la función) ya no están en ninguna
// parte del fichero, que la imagen que lo sustituye tiene la zona en negro y que
// fuera de la zona la página se sigue viendo igual.
package pdf

import (
	"bytes"
	"image"
	"math"
	"testing"
)

// mallaDePrueba son dos triángulos (tipo 4, 8 bits por dato) que cubren la
// página de 200×200 con un color distinto en cada vértice: 36 bytes que no se
// parecen a nada más del fichero.
func mallaDePrueba() []byte {
	v := func(x, y, r, g, b byte) []byte { return []byte{0, x, y, r, g, b} }
	var out []byte
	for _, p := range [][]byte{
		v(0, 0, 0xD1, 0x23, 0x47), v(255, 0, 0x2B, 0xC9, 0x51), v(0, 255, 0x37, 0x4D, 0xE3),
		v(255, 0, 0x2B, 0xC9, 0x51), v(255, 255, 0xE5, 0xB3, 0x19), v(0, 255, 0x37, 0x4D, 0xE3),
	} {
		out = append(out, p...)
	}
	return out
}

func degradadoDeMalla() string {
	return flujoPDF(`/ShadingType 4 /ColorSpace /DeviceRGB /BitsPerCoordinate 8 /BitsPerComponent 8 `+
		`/BitsPerFlag 8 /Decode [0 200 0 200 0 1 0 1 0 1]`, mallaDePrueba())
}

var zonaCentral = AreaRedaccion{Pagina: 0, X1: 50, Y1: 50, X2: 150, Y2: 150}

// redactarConInforme censura y devuelve también el informe.
func redactarConInforme(t *testing.T, pdf []byte, opts OpcionesRedaccion, zonas ...AreaRedaccion,
) ([]byte, InformeRedaccion) {
	t.Helper()
	doc, err := LeerPDF(pdf)
	if err != nil {
		t.Fatalf("abrir el original: %v", err)
	}
	out, inf, err := RedactarPDFConOpciones(doc, zonas, opts)
	if err != nil {
		t.Fatalf("RedactarPDFConOpciones: %v", err)
	}
	return out, inf
}

// igualFueraDeLaZona compara dos dibujos de la página de 200×200 a 72 ppp fuera
// de la zona (con un margen de `margen` píxeles) y devuelve la diferencia media
// y la máxima por canal.
func igualFueraDeLaZona(a, b image.Image, z AreaRedaccion, margen int) (media, maxima float64) {
	var suma float64
	n := 0
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			// Del píxel de la imagen (Y hacia abajo) a la página (Y hacia arriba).
			px, py := float64(x)+0.5, 200-float64(y)-0.5
			m := float64(margen)
			if px > z.X1-m && px < z.X2+m && py > z.Y1-m && py < z.Y2+m {
				continue
			}
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			for _, d := range []float64{
				math.Abs(float64(r1>>8) - float64(r2>>8)),
				math.Abs(float64(g1>>8) - float64(g2>>8)),
				math.Abs(float64(b1>>8) - float64(b2>>8)),
			} {
				suma += d
				n++
				maxima = math.Max(maxima, d)
			}
		}
	}
	return suma / float64(n), maxima
}

// imagenNuevaDe200 devuelve la única imagen de la salida, que cubre la página
// entera, y comprueba que su zona es negra y que fuera hay color.
func comprobarImagenDeLaPagina(t *testing.T, out []byte, z AreaRedaccion) {
	t.Helper()
	var img *struct {
		dict  pdfDict
		datos []byte
	}
	for _, i := range imagenesDelFichero(t, out) {
		if i.dict["ImageMask"] == nil && i.dict["ColorSpace"] == pdfName("DeviceRGB") {
			img = &i
		}
	}
	if img == nil {
		t.Fatal("no hay imagen RGB en la salida: el degradado no se ha sustituido")
	}
	w, _ := comoInt(img.dict["Width"])
	h, _ := comoInt(img.dict["Height"])
	if len(img.datos) < w*h*3 {
		t.Fatalf("la imagen nueva mide %d bytes, quería %d", len(img.datos), w*h*3)
	}
	// La imagen cubre 0..200 en los dos ejes: el píxel (i, j) está en
	// (i+0.5)·200/w, 200-(j+0.5)·200/h.
	negros, fueraNegros, dentro, fuera := 0, 0, 0, 0
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			x, y := (float64(i)+0.5)*200/float64(w), 200-(float64(j)+0.5)*200/float64(h)
			o := (j*w + i) * 3
			negro := img.datos[o] == 0 && img.datos[o+1] == 0 && img.datos[o+2] == 0
			switch {
			case x > z.X1 && x < z.X2 && y > z.Y1 && y < z.Y2:
				dentro++
				if negro {
					negros++
				}
			case x < z.X1-2 || x > z.X2+2 || y < z.Y1-2 || y > z.Y2+2:
				fuera++
				if negro {
					fueraNegros++
				}
			}
		}
	}
	if dentro == 0 || negros != dentro {
		t.Errorf("en la imagen nueva, %d de %d píxeles de la zona son negros: lo de la zona sigue en ella",
			negros, dentro)
	}
	if fuera == 0 || fueraNegros*10 > fuera {
		t.Errorf("fuera de la zona hay %d de %d píxeles negros: la imagen no conserva el degradado",
			fueraNegros, fuera)
	}
}

func TestRedactarDegradadoDeMallaSeRasterizaSinSusDatos(t *testing.T) {
	orig := pdfDe200(t, "/Sh0 sh\n", `/Shading << /Sh0 5 0 R >>`, "", degradadoDeMalla())
	out, inf := redactarConInforme(t, orig, OpcionesRedaccion{}, zonaCentral)

	if bytes.Contains(todoElFichero(t, out), mallaDePrueba()) {
		t.Error("los vértices de la malla siguen en el fichero")
	}
	if bytes.Contains(todoElFichero(t, out), []byte("/ShadingType")) {
		t.Error("el degradado original sigue en el fichero")
	}
	comprobarImagenDeLaPagina(t, out, zonaCentral)
	if media, maxima := igualFueraDeLaZona(renderPagina(t, orig), renderPagina(t, out), zonaCentral, 2); media > 3 || maxima > 48 {
		t.Errorf("fuera de la zona la página cambia: diferencia media %.2f, máxima %.0f", media, maxima)
	}
	if len(inf.DegradadosRasterizados) != 1 || inf.DegradadosRasterizados[0].Nombre != "Sh0" ||
		inf.DegradadosRasterizados[0].Pagina != 0 {
		t.Errorf("el informe no cuenta el degradado rasterizado: %+v", inf)
	}
}

func TestRedactarDegradadoDeFuncionSeRasterizaSinSusMuestras(t *testing.T) {
	muestras := []byte{0xC1, 0x5A, 0x3B, 0x7E, 0x21, 0xD4, 0x99, 0x0F, 0x66, 0xE2, 0x48, 0xB7}
	fn := flujoPDF(`/FunctionType 0 /Domain [0 1 0 1] /Range [0 1 0 1 0 1] /Size [2 2] /BitsPerSample 8`, muestras)
	orig := pdfDe200(t, "/Sh0 sh\n", `/Shading << /Sh0 << /ShadingType 1 /ColorSpace /DeviceRGB `+
		`/Domain [0 1 0 1] /Matrix [200 0 0 200 0 0] /Function 5 0 R >> >>`, "", fn)
	out, inf := redactarConInforme(t, orig, OpcionesRedaccion{}, zonaCentral)

	if bytes.Contains(todoElFichero(t, out), muestras) {
		t.Error("las muestras de la función del degradado siguen en el fichero")
	}
	comprobarImagenDeLaPagina(t, out, zonaCentral)
	if media, maxima := igualFueraDeLaZona(renderPagina(t, orig), renderPagina(t, out), zonaCentral, 2); media > 3 || maxima > 48 {
		t.Errorf("fuera de la zona la página cambia: diferencia media %.2f, máxima %.0f", media, maxima)
	}
	if len(inf.DegradadosRasterizados) != 1 {
		t.Errorf("el informe no cuenta el degradado rasterizado: %+v", inf)
	}
}

func TestRedactarDegradadoDentroDeUnFormulario(t *testing.T) {
	form := flujoPDF(`/Type /XObject /Subtype /Form /BBox [0 0 200 200] /Resources << /Shading << /Sh0 6 0 R >> >>`,
		[]byte("/Sh0 sh\n"))
	orig := pdfDe200(t, "/Fm0 Do\n", `/XObject << /Fm0 5 0 R >>`, "", form, degradadoDeMalla())
	out, inf := redactarConInforme(t, orig, OpcionesRedaccion{}, zonaCentral)

	if bytes.Contains(todoElFichero(t, out), mallaDePrueba()) {
		t.Error("los vértices de la malla del formulario siguen en el fichero")
	}
	comprobarImagenDeLaPagina(t, out, zonaCentral)
	if media, maxima := igualFueraDeLaZona(renderPagina(t, orig), renderPagina(t, out), zonaCentral, 2); media > 3 || maxima > 48 {
		t.Errorf("fuera de la zona la página cambia: diferencia media %.2f, máxima %.0f", media, maxima)
	}
	if len(inf.DegradadosRasterizados) != 1 {
		t.Errorf("el informe no cuenta el degradado rasterizado: %+v", inf)
	}
}

func TestRedactarDegradadoQueNoLoCubreTodoDejaVerLoDeDebajo(t *testing.T) {
	// Un solo triángulo, la mitad inferior izquierda de la página, sobre un fondo
	// azul: lo que la malla no cubre tiene que seguir siendo azul, no negro.
	tri := mallaDePrueba()[:18]
	sh := flujoPDF(`/ShadingType 4 /ColorSpace /DeviceRGB /BitsPerCoordinate 8 /BitsPerComponent 8 `+
		`/BitsPerFlag 8 /Decode [0 200 0 200 0 1 0 1 0 1]`, tri)
	orig := pdfDe200(t, "0 0 1 rg 0 0 200 200 re f /Sh0 sh\n", `/Shading << /Sh0 5 0 R >>`, "", sh)
	out := redactarOK(t, orig, zonaCentral)
	if bytes.Contains(todoElFichero(t, out), tri) {
		t.Error("los vértices de la malla siguen en el fichero")
	}
	img := renderPagina(t, out)
	if r, g, b, _ := img.At(180, 200-180).RGBA(); r != 0 || g != 0 || b>>8 < 200 {
		t.Errorf("lo que la malla no cubre debe dejar ver el fondo azul: %d %d %d", r>>8, g>>8, b>>8)
	}
	if media, maxima := igualFueraDeLaZona(renderPagina(t, orig), img, zonaCentral, 2); media > 3 || maxima > 255 {
		t.Errorf("fuera de la zona la página cambia: diferencia media %.2f, máxima %.0f", media, maxima)
	}
}

// El recorte es lo que acota a `sh`: si no toca la zona, el degradado se queda
// tal cual; si se ha deshecho con Q, o un Q de más lo da por perdido, ya no acota.
func TestRedactarDegradadoSegunSuRecorte(t *testing.T) {
	casos := []struct {
		nombre, contenido string
		seQueda           bool
	}{
		{"recorte lejos de la zona", "q 0 0 40 40 re W n /Sh0 sh Q\n", true},
		{"recorte con trazado curvo lejos de la zona", "q 0 0 m 40 0 l 40 40 30 40 0 40 c h W n /Sh0 sh Q\n", true},
		{"BBox del degradado lejos de la zona", "/Sh1 sh\n", true},
		{"recorte deshecho con Q", "q 0 0 40 40 re W n Q /Sh0 sh\n", false},
		{"Q de más", "0 0 40 40 re W n Q /Sh0 sh\n", false},
		{"recorte que cruza la zona", "q 0 0 120 120 re W n /Sh0 sh Q\n", false},
		// Los extremos de la curva están lejos, pero pasa por (123,75, 123,75): el
		// recorte se mide con sus puntos de control, no con sus extremos.
		{
			"recorte que entra en la zona solo por una curva",
			"q 0 0 m 90 0 l 200 100 100 200 0 90 c h W n /Sh0 sh Q\n", false,
		},
		// Solo comparten la esquina (100, 100): ningún píxel cae dentro.
		{"recorte que solo roza la zona", "q 0 0 100 100 re W n /Sh0 sh Q\n", true},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			sh1 := flujoPDF(`/ShadingType 4 /ColorSpace /DeviceRGB /BitsPerCoordinate 8 /BitsPerComponent 8 `+
				`/BitsPerFlag 8 /Decode [0 200 0 200 0 1 0 1 0 1] /BBox [0 0 40 40]`, mallaDePrueba())
			orig := pdfDe200(t, k.contenido, `/Shading << /Sh0 5 0 R /Sh1 6 0 R >>`, "", degradadoDeMalla(), sh1)
			out, inf := redactarConInforme(t, orig, OpcionesRedaccion{}, AreaRedaccion{Pagina: 0, X1: 100, Y1: 100, X2: 150, Y2: 150})
			sigue := bytes.Contains(todoElFichero(t, out), mallaDePrueba())
			if k.seQueda && (len(inf.DegradadosRasterizados) != 0 || !sigue) {
				t.Errorf("un degradado que no alcanza la zona debe quedarse: informe %+v", inf)
			}
			if !k.seQueda && (len(inf.DegradadosRasterizados) != 1 || bytes.Contains(contenidoDePagina0(t, out), []byte("/Sh0 sh"))) {
				t.Errorf("un degradado que alcanza la zona debe rasterizarse: informe %+v", inf)
			}
		})
	}
}

// contenidoDePagina0 devuelve el flujo de contenido de la primera página.
func contenidoDePagina0(t *testing.T, datos []byte) []byte {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("abrir: %v", err)
	}
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	c, err := d.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestRedactarDegradadoQueNoExisteEnLaZonaSeQuita(t *testing.T) {
	// /Sh9 no está en los recursos: un lector que lo buscara en otros pintaría en
	// la zona algo que no se ha censurado.
	orig := pdfDe200(t, "/Sh9 sh\n", `/Shading << /Sh0 5 0 R >>`, "", degradadoDeMalla())
	out := redactarOK(t, orig, zonaCentral)
	if bytes.Contains(contenidoDePagina0(t, out), []byte("/Sh9 sh")) {
		t.Error("un `sh` sin resolver en la zona debe quitarse")
	}
}

func TestRedactarDegradadoConMatrizDegeneradaSeQuita(t *testing.T) {
	// Con la matriz aplastada no pinta nada, pero sus datos seguirían en el
	// fichero sin que la zona los alcance: se quita, con ellos.
	orig := pdfDe200(t, "q 0 0 0 0 0 0 cm /Sh0 sh Q\n", `/Shading << /Sh0 5 0 R >>`, "", degradadoDeMalla())
	out := redactarOK(t, orig, zonaCentral)
	if bytes.Contains(todoElFichero(t, out), mallaDePrueba()) {
		t.Error("los vértices de un degradado con la matriz degenerada siguen en el fichero")
	}
}

func TestRedactarDegradadoAxialSigueIntacto(t *testing.T) {
	orig := pdfDe200(t, "/Sh0 sh\n", `/Shading << /Sh0 << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 200 0] `+
		`/Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >> >>`, "")
	out, inf := redactarConInforme(t, orig, OpcionesRedaccion{}, zonaCentral)
	if len(inf.DegradadosRasterizados) != 0 || !bytes.Contains(contenidoDePagina0(t, out), []byte("/Sh0 sh")) {
		t.Error("un degradado axial no esconde datos y debe quedarse como estaba")
	}
}
