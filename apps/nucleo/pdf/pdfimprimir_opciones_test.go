// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
	"testing"
)

func TestImprimirConMarcasDeCorteYSangrado(t *testing.T) {
	t.Parallel()
	// Hoja de 240×340 con corte en [20, 20, 220, 320] y fondo rojo en toda la hoja.
	doc := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] /TrimBox [20 20 220 320] /Contents 4 0 R >>",
		flujoPDF("", []byte("1 0 0 rg 0 0 240 340 re f")),
	}))

	sangreMM := 3.0
	sangrePt := sangreMM * puntosPorMilimetro

	// Tanto en vectorial como «como imagen» se amplía la hoja, aparecen marcas de corte y sangrado
	// y el contenido queda recortado a la sangre.
	for _, caso := range []struct {
		nombre string
		hacer  func() ([]byte, error)
	}{
		{"vectorial", func() ([]byte, error) {
			return ParaImprimirConOpcionesPDF(doc, nil, OpcionesImprimir{Marcas: true, Sangrado: sangreMM})
		}},
		{"como-imagen", func() ([]byte, error) {
			return ComoImagenParaImprimirConOpcionesPDF(doc, nil, OpcionesImprimir{Marcas: true, Sangrado: sangreMM})
		}},
		{"apply-layout-vectorial", func() ([]byte, error) {
			return ApplyPageLayout(PagePrint, map[string]string{"marcas": "true", "sangrado": "3"}, doc)
		}},
		{"apply-layout-imagen", func() ([]byte, error) {
			return ApplyPageLayout(PagePrint, map[string]string{"imagen": "1", "marcas": "1", "sangrado": "3"}, doc)
		}},
	} {
		raw, err := caso.hacer()
		if err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		res := reabrir(t, raw)
		p, err := res.Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		// Ancho esperado: 200 (corte) + 2*sangre + 2*24 (orilla de marcas).
		esperadoW := 200 + 2*sangrePt + 2*orillaDeMarcas
		esperadoH := 300 + 2*sangrePt + 2*orillaDeMarcas
		if math.Abs(p.Ancho-esperadoW) > 0.2 || math.Abs(p.Alto-esperadoH) > 0.2 {
			t.Errorf("%s: mide %v×%v; quería %.2f×%.2f", caso.nombre, p.Ancho, p.Alto, esperadoW, esperadoH)
		}
		trim, okT := res.cajaDe(p.dict["TrimBox"])
		bleed, okB := res.cajaDe(p.dict["BleedBox"])
		if !okT || !okB || math.Abs((trim[2]-trim[0])-200) > 0.2 || math.Abs((bleed[2]-bleed[0])-(200+2*sangrePt)) > 0.2 {
			t.Errorf("%s: TrimBox=%v (%v) BleedBox=%v (%v)", caso.nombre, trim, okT, bleed, okB)
		}

		// Pintamos a ×4 y comprobamos marcas de corte (x=trim[0]) y de sangrado (x=bleed[0])
		// en el margen superior, y papel blanco fuera de las marcas.
		img, err := res.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4})
		if err != nil {
			t.Fatal(err)
		}
		media := p.media
		hayTinta := func(x, y float64) bool {
			px := int(math.Round(4 * (x - media[0])))
			py := int(math.Round(4 * (media[3] - y)))
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					c := img.RGBAAt(px+dx, py+dy)
					if c.R < 220 || c.G < 220 || c.B < 220 {
						return true
					}
				}
			}
			return false
		}
		// Marca de corte superior izquierda (alineada con trim[0], fuera de bleed[3]).
		if !hayTinta(trim[0], bleed[3]+10) {
			t.Errorf("%s: falta marca de corte en (%v, %v)", caso.nombre, trim[0], bleed[3]+10)
		}
		// Marca de sangrado superior izquierda (alineada con bleed[0], fuera de bleed[3]).
		if !hayTinta(bleed[0], bleed[3]+8) {
			t.Errorf("%s: falta marca de sangrado en (%v, %v)", caso.nombre, bleed[0], bleed[3]+8)
		}
		// En medio del margen inferior, más allá de la sangre (y lejos de la cruz de registro), papel blanco.
		pxBlanco := img.RGBAAt(int(4*(trim[0]+35-media[0])), int(4*(media[3]-(bleed[1]-8))))
		if pxBlanco.R < 245 || pxBlanco.G < 245 || pxBlanco.B < 245 {
			t.Errorf("%s: el fondo rojo se salió de la sangre: %v", caso.nombre, pxBlanco)
		}
	}

	// Sangrado fuera de rango se rechaza.
	if _, err := ParaImprimirConOpcionesPDF(doc, nil, OpcionesImprimir{Sangrado: -1}); err == nil {
		t.Error("sangrado negativo debía fallar")
	}
	if _, err := ApplyPageLayout(PagePrint, map[string]string{"sangrado": "99"}, doc); err == nil {
		t.Error("sangrado > 50 debía fallar")
	}
}

func TestImprimirConSimulacionDeSobreimpresion(t *testing.T) {
	t.Parallel()
	// Fondo cian 100 % y encima un cuadrado amarillo 100 % con /OP true /OPM 1.
	// Sin sobreimpresión: el amarillo tapa el cian → sale amarillo (R alto, G alto, B bajo).
	// Con sobreimpresión: cian + amarillo → sale verde (R bajo, G alto, B bajo).
	doc := reabrir(t, pdfDe200(t,
		"1 0 0 0 k 0 0 200 200 re f /OP1 gs 0 0 1 0 k 50 50 100 100 re f",
		"/ExtGState << /OP1 << /OP true /OPM 1 >> >>", "",
	))

	centroRGB := func(raw []byte) (r, g, b uint8) {
		t.Helper()
		res := reabrir(t, raw)
		img, err := res.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		c := img.RGBAAt(img.Bounds().Dx()/2, img.Bounds().Dy()/2)
		return c.R, c.G, c.B
	}

	sinRaw, err := ComoImagenParaImprimirConOpcionesPDF(doc, nil, OpcionesImprimir{Sobreimpresion: false})
	if err != nil {
		t.Fatal(err)
	}
	sinR, sinG, sinB := centroRGB(sinRaw)
	if sinR < 200 || sinG < 200 || sinB > 80 {
		t.Fatalf("sin sobreimpresión esperaba amarillo, salió (%d,%d,%d)", sinR, sinG, sinB)
	}

	for _, caso := range []struct {
		nombre string
		hacer  func() ([]byte, error)
	}{
		{"vectorial-sobreimpresion", func() ([]byte, error) {
			return ParaImprimirConOpcionesPDF(doc, nil, OpcionesImprimir{Sobreimpresion: true})
		}},
		{"imagen-sobreimpresion", func() ([]byte, error) {
			return ComoImagenParaImprimirConOpcionesPDF(doc, nil, OpcionesImprimir{Sobreimpresion: true})
		}},
		{"apply-layout-sobreimpresion", func() ([]byte, error) {
			return ApplyPageLayout(PagePrint, map[string]string{"sobreimpresion": "true"}, doc)
		}},
		{"sobreimpresion-con-marcas", func() ([]byte, error) {
			return ApplyPageLayout(PagePrint, map[string]string{"sobreimpresion": "1", "marcas": "1", "sangrado": "2"}, doc)
		}},
	} {
		raw, err := caso.hacer()
		if err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		r, g, b := centroRGB(raw)
		// Cian + amarillo en perfil de prensa → verde: R claramente bajo respecto a G y al amarillo sin sobreimpresión.
		if int(r) > 100 || int(g) < 100 || int(b) > 120 || int(r)+100 > int(sinR) {
			t.Errorf("%s: esperaba verde por sobreimpresión, salió (%d,%d,%d) vs sin=(%d,%d,%d)", caso.nombre, r, g, b, sinR, sinG, sinB)
		}
	}
}

func TestPaginasDeMarcadores(t *testing.T) {
	t.Parallel()
	indice := []Marcador{
		{Titulo: "Cap 1", Nivel: 0, Pagina: 0},           // 0: 0..3
		{Titulo: "Sec 1.1", Nivel: 1, Pagina: 0},         // 1: 0..1
		{Titulo: "Sec 1.2", Nivel: 1, Pagina: 2},         // 2: 2..3
		{Titulo: "Parte II", Nivel: 0, Pagina: -1},       // 3: carpeta sin destino, hijos en 4..7 → 4..7
		{Titulo: "Cap 2", Nivel: 1, Pagina: 4},           // 4: 4..5
		{Titulo: "Cap 3", Nivel: 1, Pagina: 6},           // 5: 6..7
		{Titulo: "Anexo A", Nivel: 0, Pagina: 8},         // 6: 8 (misma pág que Anexo B)
		{Titulo: "Anexo B", Nivel: 0, Pagina: 8},         // 7: 8..9
		{Titulo: "Enlace externo", Nivel: 0, Pagina: -1}, // 8: sin destino ni hijos
	}

	for _, c := range []struct {
		nombre string
		eleg   []int
		quiero []int
		conErr bool
	}{
		{"capítulo con hijos", []int{0}, []int{0, 1, 2, 3}, false},
		{"sección inicial", []int{1}, []int{0, 1}, false},
		{"última sección del capítulo", []int{2}, []int{2, 3}, false},
		{"carpeta sin destino con hijos", []int{3}, []int{4, 5, 6, 7}, false},
		{"hermano en misma página", []int{6}, []int{8}, false},
		{"último hasta final de doc", []int{7}, []int{8, 9}, false},
		{"desordenados y solapados", []int{7, 2, 0}, []int{0, 1, 2, 3, 8, 9}, false},
		{"mezcla con marcador sin destino", []int{8, 5}, []int{6, 7}, false},
		{"solo marcador sin destino", []int{8}, nil, true},
		{"vacío", nil, nil, true},
		{"fuera de rango", []int{99}, nil, true},
		{"negativo", []int{-1}, nil, true},
	} {
		got, err := PaginasDeMarcadoresEnIndice(indice, 10, c.eleg)
		if (err != nil) != c.conErr {
			t.Errorf("%s: err=%v, quería error=%v", c.nombre, err, c.conErr)
			continue
		}
		if !c.conErr && !slices.Equal(got, c.quiero) {
			t.Errorf("%s: got %v; quería %v", c.nombre, got, c.quiero)
		}
	}

	// Integración completa en PDF real con /Outlines + ApplyPageLayout(PagePrint, marcadores).
	doc := paginasDePrueba(t, 6)
	rawIndice, err := EscribirIndicePDF(doc, []Marcador{
		{Titulo: "Introducción", Nivel: 0, Pagina: 0},
		{Titulo: "Desarrollo", Nivel: 0, Pagina: 2},
		{Titulo: "Conclusión", Nivel: 0, Pagina: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	conIndice := reabrir(t, rawIndice)

	pags, err := PaginasDeMarcadores(conIndice, []int{1})
	if err != nil || !slices.Equal(pags, []int{2, 3}) {
		t.Fatalf("PaginasDeMarcadores([1]) = %v, %v; quería [2 3]", pags, err)
	}

	// Imprimir por marcadores en formato lista («0,2») y formato JSON («[1]»).
	imp1, err := ApplyPageLayout(PagePrint, map[string]string{"marcadores": "0,2"}, conIndice)
	if err != nil {
		t.Fatal(err)
	}
	if n := reabrir(t, imp1).NumPaginas(); n != 4 { // págs 0,1 + 4,5
		t.Errorf("imprimir marcadores 0,2 dio %d páginas; quería 4", n)
	}
	imp2, err := ApplyPageLayout(PagePrint, map[string]string{"marcadores": "[1]", "imagen": "1"}, conIndice)
	if err != nil {
		t.Fatal(err)
	}
	if n := reabrir(t, imp2).NumPaginas(); n != 2 { // págs 2,3
		t.Errorf("imprimir marcador [1] como imagen dio %d páginas; quería 2", n)
	}
	if _, err := ApplyPageLayout(PagePrint, map[string]string{"paginas": "1", "marcadores": "0"}, conIndice); err == nil {
		t.Error("pasar paginas y marcadores a la vez debía fallar")
	}
}
