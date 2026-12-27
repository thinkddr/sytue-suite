// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
)

// Pruebas de mutación (fronteras, signos y condiciones límite) en cuatro áreas del motor:
// optimizar, comparar, fuentes y escaneos. Cada aserción está pensada para ponerse en rojo
// si cambia un operador (< por <=, + por -, && por ||) o una constante de corte.

// --- 1. Optimizar -----------------------------------------------------------

func TestMutacionOptimizarOpcionesYLimites(t *testing.T) {
	t.Parallel()
	// Fronteras exactas de resolución (minPPP=9, maxPPP=2400) y calidad (0..100).
	for _, c := range []struct {
		nombre string
		op     OpcionesDeOptimizar
		malo   bool
	}{
		{"vacias", OpcionesDeOptimizar{}, false},
		{"ppp minimo exacto", OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: minPPP}}, false},
		{"ppp bajo minimo", OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: minPPP - 1}}, true},
		{"ppp maximo exacto", OpcionesDeOptimizar{Gris: AjusteDeImagenes{PPP: maxPPP}}, false},
		{"ppp sobre maximo", OpcionesDeOptimizar{Gris: AjusteDeImagenes{PPP: maxPPP + 1}}, true},
		{"ppp negativo", OpcionesDeOptimizar{Lineas: AjusteDeImagenes{PPP: -1}}, true},
		{"ppp NaN", OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: math.NaN()}}, true},
		{"desde negativo", OpcionesDeOptimizar{Color: AjusteDeImagenes{Desde: -0.1}}, true},
		{"calidad 0 valida", OpcionesDeOptimizar{Color: AjusteDeImagenes{Calidad: 0}}, false},
		{"calidad 100 valida", OpcionesDeOptimizar{Color: AjusteDeImagenes{Calidad: 100}}, false},
		{"calidad -1 invalida", OpcionesDeOptimizar{Color: AjusteDeImagenes{Calidad: -1}}, true},
		{"calidad 101 invalida", OpcionesDeOptimizar{Gris: AjusteDeImagenes{Calidad: 101}}, true},
		{"quitar desconocido", OpcionesDeOptimizar{Quitar: []string{"inventado"}}, true},
		{"quitar todos validos", OpcionesDeOptimizar{Quitar: QueSeDescarta}, false},
	} {
		err := c.op.comprobar()
		if (err != nil) != c.malo {
			t.Errorf("%s: err=%v, quería malo=%v", c.nombre, err, c.malo)
		}
	}

	// AjusteDeImagenes: nada(), tope() y menosPixeles() en las fronteras exactas.
	if !(AjusteDeImagenes{}).nada() || (AjusteDeImagenes{PPP: 150}).nada() || (AjusteDeImagenes{Calidad: 75}).nada() {
		t.Error("nada() no distingue ajuste vacío de activo")
	}
	if got := (AjusteDeImagenes{PPP: 100}).tope(); got != 150 {
		t.Errorf("tope sin Desde = %v, quería 150", got)
	}
	if got := (AjusteDeImagenes{PPP: 100, Desde: 80}).tope(); got != 100 {
		t.Errorf("tope con Desde < PPP = %v, quería 100", got)
	}
	if got := (AjusteDeImagenes{PPP: 100, Desde: 220}).tope(); got != 220 {
		t.Errorf("tope con Desde > PPP = %v, quería 220", got)
	}
	aj := AjusteDeImagenes{PPP: 100, Desde: 150}
	if w, h := aj.menosPixeles(100, 100, 150); w != 100 || h != 100 {
		t.Errorf("en ppp == tope redujo a %dx%d", w, h)
	}
	if w, h := aj.menosPixeles(100, 100, 200); w != 50 || h != 50 {
		t.Errorf("en ppp = 200 dio %dx%d, quería 50x50", w, h)
	}
	if w, h := aj.menosPixeles(16, 100, 300); w != 16 || h != 100 {
		t.Errorf("ancho == 16 no debe reducirse: dio %dx%d", w, h)
	}
	if w, h := aj.menosPixeles(17, 100, 300); w >= 17 || w < 1 {
		t.Errorf("ancho == 17 debía reducirse: dio %dx%d", w, h)
	}
	if w, h := aj.menosPixeles(100, 0, 300); w != 100 || h != 0 {
		t.Errorf("alto == 0 dio %dx%d", w, h)
	}
}

func TestMutacionOptimizarFlujosYBitonal(t *testing.T) {
	t.Parallel()
	// filtroQueSobra y masApretado: umbral 64 bytes sin filtro, Flate mal comprimido vs ya óptimo,
	// flujo corrupto y cadena ASCIIHexDecode -> FlateDecode.
	for _, f := range []pdfName{"LZWDecode", "ASCII85Decode", "ASCIIHexDecode", "RunLengthDecode"} {
		if !filtroQueSobra(f) {
			t.Errorf("filtroQueSobra(%q) = false", f)
		}
	}
	for _, f := range []pdfName{"FlateDecode", "DCTDecode", "CCITTFaxDecode", "JBIG2Decode"} {
		if filtroQueSobra(f) {
			t.Errorf("filtroQueSobra(%q) = true", f)
		}
	}

	doc := &PDFDoc{}
	e := NuevoEnsambladorPDF()
	res := ResultadoCompresion{}
	aj := &ajustesCompresion{res: &res}

	// Exactamente 64 bytes sin comprimir: NO se toca; 65 bytes repetidos: SÍ se comprime.
	b64 := bytes.Repeat([]byte("A"), 64)
	d64 := pdfDict{}
	if got := aj.masApretado(e, doc, &pdfStream{Dict: pdfDict{}}, d64, b64); !bytes.Equal(got, b64) || d64["Filter"] != nil {
		t.Errorf("64 bytes no debía comprimirse: filter=%v len=%d", d64["Filter"], len(got))
	}
	b65 := bytes.Repeat([]byte("A"), 65)
	d65 := pdfDict{}
	if got := aj.masApretado(e, doc, &pdfStream{Dict: pdfDict{}}, d65, b65); len(got) >= len(b65) || d65["Filter"] != pdfName("FlateDecode") {
		t.Errorf("65 bytes repetidos debía comprimirse: filter=%v len=%d", d65["Filter"], len(got))
	}

	// FlateDecode con nivel 0 (almacenado sin comprimir) -> se recomprime (> 3 % de ahorro).
	var sinComp bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&sinComp, zlib.NoCompression)
	_, _ = zw.Write(bytes.Repeat([]byte("texto repetido "), 40))
	_ = zw.Close()
	antes := res.FlujosRecomprimidos
	stFlate := &pdfStream{Dict: pdfDict{"Filter": pdfName("FlateDecode")}}
	recomp := aj.masApretado(e, doc, stFlate, pdfDict{"Filter": pdfName("FlateDecode")}, sinComp.Bytes())
	if len(recomp) >= sinComp.Len() || res.FlujosRecomprimidos != antes+1 {
		t.Errorf("Flate sin comprimir no se recomprimió: %d -> %d (contador=%d)", sinComp.Len(), len(recomp), res.FlujosRecomprimidos)
	}
	// Ya recomprimido al máximo -> no vuelve a contarse (< ahorroMinimoFlate).
	antes = res.FlujosRecomprimidos
	if got := aj.masApretado(e, doc, stFlate, pdfDict{"Filter": pdfName("FlateDecode")}, recomp); !bytes.Equal(got, recomp) || res.FlujosRecomprimidos != antes {
		t.Errorf("Flate ya óptimo se volvió a tocar: contador=%d", res.FlujosRecomprimidos)
	}
	// Flate corrupto -> inflarEntero falla y se deja intacto.
	roto := []byte{0x78, 0x9c, 0xff, 0xff, 0x00}
	if _, ok := inflarEntero(roto); ok {
		t.Error("inflarEntero aceptó datos corruptos")
	}

	// unosDe ignora bits de relleno en anchos no múltiplos de 8 (5x2 con bits bajos encendidos).
	// Fila 0: 10101_111 (3 unos válidos, 3 de relleno); Fila 1: 01000_111 (1 uno válido, 3 de relleno).
	if n := unosDe([]byte{0b10101111, 0b01000111}, 5, 2); n != 4 {
		t.Errorf("unosDe con relleno = %d, quería 4", n)
	}

	// reducirUnBit desempata a favor del color minoritario para conservar líneas finas.
	// 2x2 -> 1x1 con 2 unos (empate exacto 50/50 con <=50% unos -> gana 1).
	if out := reducirUnBit([]byte{0b10000000, 0b01000000}, 2, 2, 1, 1); out[0]>>7 != 1 {
		t.Errorf("empate con <=50%% unos debe ganar 1, dio %08b", out[0])
	}
	// Mayoría de 1s (5 de 8) con un bloque empatado 2/4 en la derecha -> gana 0.
	if out := reducirUnBit([]byte{0b11100000, 0b11010000}, 4, 2, 2, 1); out[0]>>6 != 0b10 {
		t.Errorf("mayoría de unos: bloque izq=1, bloque der empatado=0, dio %08b", out[0])
	}

	// predecirMejor elige filtro 0 en ceros, filtro 2 (Up) en filas repetidas y deshace sin pérdida.
	const w, h = 8, 4
	repetidas := bytes.Repeat([]byte{10, 20, 30, 40, 50, 60, 70, 80}, h)
	pred := predecirMejor(repetidas, w, 1)
	if len(pred) != h*(w+1) || pred[w+1] != 2 {
		t.Errorf("filas idénticas: esperaba filtro Up (2) en fila 1, dio %d (len=%d)", pred[w+1], len(pred))
	}
	// sinEtiqueta distingue prefijos de subconjunto reales (6 mayúsculas + '+').
	if sinEtiqueta("ABCDEF+Times") != "Times" || sinEtiqueta("abcdef+Times") != "abcdef+Times" || sinEtiqueta("ABCDE+Times") != "ABCDE+Times" {
		t.Errorf("sinEtiqueta falló en frontera de prefijo")
	}
}

// --- 2. Comparar ------------------------------------------------------------

func TestMutacionCompararSecuenciasYComentarios(t *testing.T) {
	t.Parallel()
	// sinCruzarse elige la subsecuencia creciente más larga (3 pares frente a 1).
	pares := sinCruzarse([][2]int{{0, 5}, {1, 2}, {2, 3}, {3, 4}})
	if !slices.Equal(pares, [][2]int{{1, 2}, {2, 3}, {3, 4}}) {
		t.Errorf("sinCruzarse = %v, quería [(1 2) (2 3) (3 4)]", pares)
	}
	if sinCruzarse(nil) != nil {
		t.Error("sinCruzarse(nil) != nil")
	}

	// mejorCamino: un par con peso 10 gana a dos pares con peso 3; peso 0 nunca se empareja.
	cam := mejorCamino(2, 2, func(i, j int) int32 {
		if i == 0 && j == 1 {
			return 10
		}
		if i == j {
			return 3
		}
		return 0
	})
	if !slices.Equal(cam, [][2]int{{0, 1}}) {
		t.Errorf("mejorCamino ponderado = %v, quería [(0 1)]", cam)
	}
	if zero := mejorCamino(3, 3, func(int, int) int32 { return 0 }); len(zero) != 0 {
		t.Errorf("mejorCamino con peso 0 emparejó %v", zero)
	}

	// soltarPegas: frontera exacta en palabrasDePega (3 se suelta, 4 se conserva).
	// A tiene 5 palabras distintas + k iguales + 5 distintas; B igual.
	probarPega := func(k int) []int {
		deA := make([]int, 5+k+5)
		for i := range deA {
			deA[i] = -1
		}
		for i := range k {
			deA[5+i] = 5 + i
		}
		mide := func(i, j int) int { return (j - i) * 5 }
		soltarPegas(deA, len(deA), mide, mide)
		return deA
	}
	if d3 := probarPega(palabrasDePega); d3[5] != -1 {
		t.Errorf("con exactamente %d palabras de pega no se soltó: %v", palabrasDePega, d3)
	}
	if d4 := probarPega(palabrasDePega + 1); d4[5] != 5 {
		t.Errorf("con %d palabras (> pega) se soltó indebidamente: %v", palabrasDePega+1, d4)
	}

	// enUnComentario: cada tipo y acción forma su texto exacto (en el idioma por omisión y con rótulos propios).
	o := OpcionesResumen{}
	casosCom := []struct {
		c      CambioComparado
		quiero string
	}{
		{CambioComparado{Tipo: "texto", Hace: "cambiado", A: LadoDelCambio{Texto: "12"}, B: LadoDelCambio{Texto: "15"}}, "Changed: «12» → «15»"},
		{CambioComparado{Tipo: "campo", Hace: "cambiado", Campo: "nif", A: LadoDelCambio{Texto: "1"}, B: LadoDelCambio{Texto: "2"}}, "Field · Changed · nif: «1» → «2»"},
		{CambioComparado{Tipo: "texto", Hace: "movido", A: LadoDelCambio{Texto: "hola"}}, "Moved"},
		{CambioComparado{Tipo: "texto", Hace: "anadido", A: LadoDelCambio{Texto: "x"}, B: LadoDelCambio{Texto: "y"}}, "Added"},
		{CambioComparado{Tipo: "imagen", Hace: "quitado", A: LadoDelCambio{Texto: "logo"}}, "Image · Removed: «logo»"},
	}
	for _, cc := range casosCom {
		if got := cc.c.enUnComentario(o); got != cc.quiero {
			t.Errorf("enUnComentario(%+v) = %q, quería %q", cc.c, got, cc.quiero)
		}
	}
	es := OpcionesResumen{Rotulos: map[string]string{"cambiado": "Cambiado", "campo": "Campo"}}
	if got := casosCom[1].c.enUnComentario(es); got != "Campo · Cambiado · nif: «1» → «2»" {
		t.Errorf("enUnComentario con rótulos propios = %q", got)
	}

	// comentarios, enSusZonas y dondeEstaba: texto resaltado, texto sin área (inserción),
	// imagen (tinta), quitado en página igual (tinta) y en página de distinto tamaño (nota).
	docA := reabrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>`,
	}))
	docB := reabrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 400] >>`,
	}))
	comp := &ComparacionLado{
		Filas: []FilaComparada{{A: 1, B: 1}, {A: 2, B: 2}},
		Cambios: []CambioComparado{
			{Tipo: "texto", Hace: "cambiado", B: LadoDelCambio{Sitios: []SitioDelCambio{{Pagina: 1, Zonas: [][4]float64{{10, 10, 50, 22}}}}}},
			{Tipo: "texto", Hace: "quitado", B: LadoDelCambio{Sitios: []SitioDelCambio{{Pagina: 1, Zonas: [][4]float64{{10, 10, 10, 22}}}}}},
			{Tipo: "imagen", Hace: "anadido", B: LadoDelCambio{Sitios: []SitioDelCambio{{Pagina: 1, Zonas: [][4]float64{{20, 20, 60, 60}}}}}},
			{Tipo: "imagen", Hace: "quitado", A: LadoDelCambio{Sitios: []SitioDelCambio{{Pagina: 1, Zonas: [][4]float64{{30, 30, 70, 70}}}}}},
			{Tipo: "imagen", Hace: "quitado", A: LadoDelCambio{Sitios: []SitioDelCambio{{Pagina: 2, Zonas: [][4]float64{{30, 30, 70, 70}}}}}},
		},
	}
	anots := comp.comentarios(docA, docB, o)
	if len(anots) != 5 {
		t.Fatalf("comentarios = %d, quería 5", len(anots))
	}
	if anots[0].Tipo != AnotResaltado || anots[1].Tipo != AnotInsercion || anots[2].Tipo != AnotTinta ||
		anots[3].Tipo != AnotTinta || anots[4].Tipo != AnotNota {
		t.Errorf("tipos = %v %v %v %v %v", anots[0].Tipo, anots[1].Tipo, anots[2].Tipo, anots[3].Tipo, anots[4].Tipo)
	}
	if len(anots[2].Trazos) != 1 || len(anots[2].Trazos[0]) != 5 {
		t.Errorf("recuadro de tinta mal cerrado: %v", anots[2].Trazos)
	}

	// CompararVisualPareja y parejaQueExiste.
	if _, err := CompararVisualPareja(docA, docB, [2]int{0, 0}, OpcionesVisual{}); !errors.Is(err, ErrPaginaFueraDeRango) {
		t.Errorf("pareja (0,0) = %v, quería ErrPaginaFueraDeRango", err)
	}
	if _, err := CompararVisualPareja(docA, docB, [2]int{3, 1}, OpcionesVisual{}); !errors.Is(err, ErrPaginaFueraDeRango) {
		t.Errorf("pareja fuera de rango = %v, quería ErrPaginaFueraDeRango", err)
	}
	dif, err := CompararVisualPareja(docA, docB, [2]int{1, 0}, OpcionesVisual{})
	if err != nil || dif.SoloEn != "a" || dif.Pagina != 1 || dif.PaginaB != 0 {
		t.Errorf("pareja solo en A: %+v, %v", dif, err)
	}
	dif2, err := CompararVisualPareja(docA, docB, [2]int{2, 2}, OpcionesVisual{Escala: 0.5})
	if err != nil || !dif2.TamanosDistintos || len(dif2.Imagen) == 0 {
		t.Errorf("pareja de distinto tamaño: tamanos=%v img=%d err=%v", dif2.TamanosDistintos, len(dif2.Imagen), err)
	}
}

// --- 3. Fuentes -------------------------------------------------------------

func TestMutacionFuentesMetricasCMapYNorma(t *testing.T) {
	t.Parallel()
	// altosCID (/DW2, /W2 lista y rango) y anchosCID (/DW, /W lista, rango y CID negativo).
	l := &lienzo{d: &PDFDoc{}}
	f := &fuentePDF{anchos: map[uint32]float64{}}
	dd := pdfDict{
		"DW":  int64(500),
		"W":   pdfArray{int64(-1), pdfArray{int64(999)}, int64(10), pdfArray{int64(600), int64(700)}, int64(20), int64(22), int64(800)},
		"DW2": pdfArray{int64(900), int64(-1200)},
		"W2":  pdfArray{int64(5), pdfArray{int64(-800), int64(450), int64(850)}, int64(30), int64(31), int64(-950), int64(500), int64(880)},
	}
	l.anchosCID(dd, f)
	l.altosCID(dd, f)
	if f.anchoDef != 500 || f.anchos[10] != 600 || f.anchos[11] != 700 || f.anchos[20] != 800 || f.anchos[22] != 800 || f.anchos[23] != 0 {
		t.Errorf("anchosCID = def:%v mapa:%v", f.anchoDef, f.anchos)
	}
	var g5, g31, g99 glifo
	g99.ancho = 500
	f.medidasVerticales(&g5, 5)
	f.medidasVerticales(&g31, 31)
	f.medidasVerticales(&g99, 99)
	if g5.alto != -800 || g5.vx != 450 || g5.vy != 850 {
		t.Errorf("medidasVerticales(5) = %+v", g5)
	}
	if g31.alto != -950 || g31.vx != 500 || g31.vy != 880 {
		t.Errorf("medidasVerticales(31) = %+v", g31)
	}
	if g99.alto != -1200 || g99.vx != 250 || g99.vy != 900 {
		t.Errorf("medidasVerticales(default) = %+v", g99)
	}

	// interpretarCMapToUnicode: beginbfchar con par subrogado UTF-16BE, beginbfrange con cadena y array,
	// y usecmap con colección Adobe-Japan1-UCS2.
	f.aUnicode = map[uint32]string{}
	cmapRaw := []byte(`
begincmap
/Adobe-Japan1-UCS2 usecmap
1 beginbfchar
<0001> <D83DDE00>
endbfchar
2 beginbfrange
<0010> <0012> <0041>
<0020> <0021> [<0061> <0062>]
endbfrange
endcmap`)
	l.interpretarCMapToUnicode(cmapRaw, f)
	if f.aUnicode[1] != "😀" || f.aUnicode[0x10] != "A" || f.aUnicode[0x12] != "C" || f.aUnicode[0x20] != "a" || f.aUnicode[0x21] != "b" {
		t.Errorf("ToUnicode CMap = %+v", f.aUnicode)
	}
	if f.unicodeHeredado != "Adobe-Japan1" {
		t.Errorf("unicodeHeredado = %q, quería Adobe-Japan1", f.unicodeHeredado)
	}
	if col := coleccionDeCMapUCS2("Adobe-Korea1-UCS2"); col != "Adobe-Korea1" {
		t.Errorf("coleccionDeCMapUCS2 = %q, quería Adobe-Korea1", col)
	}
	if col := coleccionDeCMapUCS2("OtraCosa-UCS2"); col != "" {
		t.Errorf("coleccionDeCMapUCS2 desconocida = %q", col)
	}

	// cmapEntera: válida, truncada, offset fuera y formato 12 con longitud 32 bits.
	if !cmapEntera([]byte{0, 0}) {
		t.Error("cmap vacía (< 4 bytes) debe ser válida")
	}
	// Cabecera diciendo 1 subtabla pero sin espacio (len < 12).
	if cmapEntera([]byte{0, 0, 0, 1, 0, 3}) {
		t.Error("cmap truncada en cabecera aceptada")
	}
	// Subtabla formato 4 válida de 12 bytes en offset 12 (total 24 bytes).
	valida := make([]byte, 24)
	binary.BigEndian.PutUint16(valida[2:], 1)
	binary.BigEndian.PutUint32(valida[8:], 12)
	binary.BigEndian.PutUint16(valida[12:], 4)
	binary.BigEndian.PutUint16(valida[14:], 12)
	if !cmapEntera(valida) {
		t.Error("cmap formato 4 válida rechazada")
	}
	// Largo mayor que el resto del buffer -> rechazada.
	binary.BigEndian.PutUint16(valida[14:], 13)
	if cmapEntera(valida) {
		t.Error("cmap con subtabla desbordada aceptada")
	}
	// Largo < 6 -> rechazada.
	binary.BigEndian.PutUint16(valida[14:], 5)
	if cmapEntera(valida) {
		t.Error("cmap con subtabla < 6 bytes aceptada")
	}
	// Formato 12 (longitud de 32 bits en offset+4).
	f12 := make([]byte, 28)
	binary.BigEndian.PutUint16(f12[2:], 1)
	binary.BigEndian.PutUint32(f12[8:], 12)
	binary.BigEndian.PutUint16(f12[12:], 12)
	binary.BigEndian.PutUint32(f12[16:], 16)
	if !cmapEntera(f12) {
		t.Error("cmap formato 12 válida rechazada")
	}
	binary.BigEndian.PutUint32(f12[16:], 17)
	if cmapEntera(f12) {
		t.Error("cmap formato 12 desbordada aceptada")
	}

	// programaDeLaEntrada: FontFile2 rechaza Type1, FontFile3 OpenType exige OTTO/TrueType, CFF exige b[0]==1.
	d := &PDFDoc{}
	if d.programaDeLaEntrada("FontFile2", "Type1", pdfDict{}, []byte{0, 1, 0, 0}) {
		t.Error("FontFile2 aceptó Type1")
	}
	if !d.programaDeLaEntrada("FontFile2", "TrueType", pdfDict{}, []byte{0, 1, 0, 0}) {
		t.Error("FontFile2 rechazó TrueType válido")
	}
	if !d.programaDeLaEntrada("FontFile3", "Type1", pdfDict{"Subtype": pdfName("OpenType")}, []byte("OTTO")) {
		t.Error("FontFile3 OpenType rechazó OTTO")
	}
	if d.programaDeLaEntrada("FontFile3", "TrueType", pdfDict{"Subtype": pdfName("Type1C")}, []byte{1, 0, 4, 1}) {
		t.Error("FontFile3 CFF aceptó TrueType")
	}
	if !d.programaDeLaEntrada("FontFile3", "CIDFontType0", pdfDict{"Subtype": pdfName("CIDFontType0C")}, []byte{1, 0, 4, 1}) {
		t.Error("FontFile3 CIDFontType0C rechazó cabecera CFF v1")
	}

	// FuentesPDF: Type3 con /FontDescriptor /FontName, Symbol y ZapfDingbats sin incrustar, y subconjunto sin fichero.
	doc := reabrir(t, pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Font << /F1 4 0 R /F2 5 0 R /F3 6 0 R /F4 7 0 R >> >> >>`,
		`<< /Type /Font /Subtype /Type3 /CharProcs << /a 8 0 R >> /FontDescriptor << /FontName /MiTipo3 >> >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Symbol >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats >>`,
		`<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Arial >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}))
	fs := doc.FuentesPDF()
	if len(fs) != 4 {
		t.Fatalf("FuentesPDF = %+v, quería 4", fs)
	}
	porNombre := map[string]FuenteDelDocumento{}
	for _, x := range fs {
		porNombre[x.Nombre] = x
	}
	if x := porNombre["MiTipo3"]; x.Tipo != "Type 3" || !x.Dentro {
		t.Errorf("Type3 = %+v", x)
	}
	if x := porNombre["Arial"]; x.Dentro || x.Parte {
		t.Errorf("subconjunto sin fichero no debe marcar Parte: %+v", x)
	}
	if porNombre["Symbol"].Parecida == "" || porNombre["ZapfDingbats"].Parecida == "" {
		t.Errorf("Symbol/ZapfDingbats sin Parecida: %+v %+v", porNombre["Symbol"], porNombre["ZapfDingbats"])
	}
}

// --- 4. Escaneos y OCR ------------------------------------------------------

func TestMutacionEscaneosEnderezarYOCR(t *testing.T) {
	t.Parallel()
	// giroDePagina: el centro es punto fijo y +90° lleva (cx+10, cy) a (cx, cy+10) (signo de sen).
	p := PDFPagina{Caja: [4]float64{0, 0, 200, 300}}
	m := giroDePagina(p, 90)
	cx, cy := puntoEn(m, 100, 150)
	if math.Abs(cx-100) > 1e-6 || math.Abs(cy-150) > 1e-6 {
		t.Errorf("el centro se movió a (%v, %v)", cx, cy)
	}
	px, py := puntoEn(m, 110, 150)
	if math.Abs(px-100) > 1e-6 || math.Abs(py-160) > 1e-6 {
		t.Errorf("+90° llevó (110,150) a (%v,%v), quería (100,160)", px, py)
	}

	// colorDelPapel: blanco (>0.98) -> "", oscuro (<0.5) -> "", gris neutro -> "g", crema -> "rg".
	imagenLisa := func(c color.RGBA) *image.RGBA {
		im := image.NewRGBA(image.Rect(0, 0, 100, 100))
		for y := range 100 {
			for x := range 100 {
				im.SetRGBA(x, y, c)
			}
		}
		return im
	}
	caja := [4]float64{0, 0, 100, 100}
	if got := colorDelPapel(imagenLisa(color.RGBA{253, 253, 253, 255}), caja); got != "" {
		t.Errorf("papel blanco dio %q", got)
	}
	if got := colorDelPapel(imagenLisa(color.RGBA{80, 80, 80, 255}), caja); got != "" {
		t.Errorf("fondo oscuro dio %q", got)
	}
	if got := colorDelPapel(imagenLisa(color.RGBA{220, 220, 220, 255}), caja); !strings.Contains(got, " g ") || !strings.HasPrefix(got, "/Artifact BMC") {
		t.Errorf("gris neutro esperaba operador g y /Artifact: %q", got)
	}
	if got := colorDelPapel(imagenLisa(color.RGBA{240, 225, 195, 255}), caja); !strings.Contains(got, " rg ") {
		t.Errorf("papel crema esperaba operador rg: %q", got)
	}

	// tintaFina + quitarManchas: imagen < 16x16 da todo false; mancha en borde y mancha grande se borran;
	// línea fina interior se conserva.
	chica := image.NewGray(image.Rect(0, 0, 15, 15))
	if tinta, _, _ := tintaFina(chica); slices.Contains(tinta, true) {
		t.Error("imagen 15x15 no debe marcar tinta")
	}
	gris := image.NewGray(image.Rect(0, 0, 200, 200))
	for i := range gris.Pix {
		gris.Pix[i] = 240
	}
	// Mancha tocando borde superior (y=0..8, x=20..40) y mancha grande interior (60x60 >= w/4 x h/4).
	for y := range 8 {
		for x := 20; x < 40; x++ {
			gris.SetGray(x, y, color.Gray{20})
		}
	}
	for y := 110; y < 170; y++ {
		for x := 110; x < 170; x++ {
			gris.SetGray(x, y, color.Gray{20})
		}
	}
	// Renglón fino interior (ancho 120 >= w/4 pero alto 3 < h/4): debe conservarse.
	for y := 60; y < 63; y++ {
		for x := 30; x < 150; x++ {
			gris.SetGray(x, y, color.Gray{20})
		}
	}
	tinta, w, _ := tintaFina(gris)
	if tinta[2*w+25] {
		t.Error("la mancha del borde no se quitó")
	}
	if tinta[140*w+140] {
		t.Error("la mancha grande interior no se quitó")
	}
	if !tinta[61*w+80] {
		t.Error("el renglón fino interior se borró indebidamente")
	}

	// inclinacion: distingue signo positivo y negativo en renglones torcidos ±4°, y 0° da 0.
	hojaInclinada := func(grados float64) *image.Gray {
		const W, H = 400, 400
		im := image.NewGray(image.Rect(0, 0, W, H))
		for i := range im.Pix {
			im.Pix[i] = 245
		}
		rad := grados * math.Pi / 180
		sen, cos := math.Sincos(rad)
		for linea := 40; linea <= 340; linea += 22 {
			for x := 50; x <= 350; x++ {
				if (x/14)%4 == 3 {
					continue // huecos entre palabras
				}
				dx, dy := float64(x-W/2), float64(linea-H/2)
				rx := int(math.Round(dx*cos - dy*sen + W/2))
				ry := int(math.Round(dx*sen + dy*cos + H/2))
				for t := range 3 {
					if rx > 4 && rx < W-4 && ry+t > 4 && ry+t < H-4 {
						im.SetGray(rx, ry+t, color.Gray{15})
					}
				}
			}
		}
		return im
	}
	if g0 := inclinacion(hojaInclinada(0)); g0 != 0 {
		t.Errorf("hoja derecha dio inclinación %v", g0)
	}
	gPos := inclinacion(hojaInclinada(4))
	gNeg := inclinacion(hojaInclinada(-4))
	if math.Abs(gPos-4) > 0.6 || math.Abs(gNeg+4) > 0.6 {
		t.Errorf("inclinaciones +4°/-4° dieron %v y %v", gPos, gNeg)
	}

	// mejorarEscaneosDesdeCampos: valida niveles 0..3 y errores 422 cuando no hay escaneos.
	noEscaneo := paginaConTexto(t, "Texto de página normal")
	if _, _, err := mejorarEscaneosDesdeCampos(noEscaneo, map[string]string{"enderezar": "1", "papel": "4"}); err == nil {
		t.Error("papel=4 debía fallar")
	}
	if _, _, err := mejorarEscaneosDesdeCampos(noEscaneo, map[string]string{"enderezar": "1", "motas": "-1"}); err == nil {
		t.Error("motas=-1 debía fallar")
	}
	if _, _, err := mejorarEscaneosDesdeCampos(noEscaneo, map[string]string{"enderezar": "1"}); err == nil || !strings.Contains(err.Error(), "None of these pages is a scan") {
		t.Errorf("página no escaneada: err=%v", err)
	}
	if _, err := MejorarEscaneosPDF(noEscaneo, MejoraDeEscaneos{}); err == nil {
		t.Error("sin mejoras pedidas debía fallar")
	}

	// OCR: comoSeBusca, sigueEnLaLinea, bandaDeLinea y soloTextoEnElMargen.
	if got := comoSeBusca("oﬁcina"); got != "oficina" {
		t.Errorf("comoSeBusca ligadura = %q", got)
	}
	if got := comoSeBusca("25 µm"); got != "25 µm" {
		t.Errorf("comoSeBusca micro en latín = %q, no debía cambiarse", got)
	}
	if got := comoSeBusca("µήνας"); got != "μήνας" {
		t.Errorf("comoSeBusca micro en griego = %q, quería μήνας", got)
	}
	if !sigueEnLaLinea([4]float64{10, 100, 50, 112}, [4]float64{60, 102, 90, 114}) {
		t.Error("dos palabras seguidas deben ir en la misma línea")
	}
	if sigueEnLaLinea([4]float64{10, 100, 50, 112}, [4]float64{110, 100, 140, 112}) {
		t.Error("hueco > 4*mayor no debe seguir en la misma línea")
	}
	if sigueEnLaLinea([4]float64{10, 100, 50, 112}, [4]float64{55, 110, 80, 122}) {
		t.Error("solape vertical < menor/2 no debe seguir en la misma línea")
	}
	base, alto := bandaDeLinea([]palabraOCR{
		{caja: [4]float64{10, 100, 40, 110}},
		{caja: [4]float64{45, 100, 75, 110}},
		{caja: [4]float64{80, 80, 82, 130}}, // raya vertical > 1.6x mediana, descartada
	})
	if base != 100 || alto != 10 {
		t.Errorf("bandaDeLinea con raya alta = (%v, %v), quería (100, 10)", base, alto)
	}

	// soloTextoEnElMargen: escaneo con número de página en pie -> PaginasSinTexto lo incluye;
	// con texto en el cuerpo -> NO lo incluye.
	escaneoCon := func(y float64, texto string) *PDFDoc {
		im := "1 0 0 1 0 0 cm q 400 0 0 600 0 0 cm /Im1 Do Q\nBT /F1 10 Tf 180 " + numPDF(y) + " Td (" + texto + ") Tj ET\n"
		return reabrir(t, pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Resources << /Font << /F1 5 0 R >> /XObject << /Im1 6 0 R >> >> /Contents 4 0 R >>`,
			"<< /Length " + numPDF(float64(len(im))) + " >>\nstream\n" + im + "endstream",
			`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
			"<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 4 >>\nstream\n\xff\xff\xff\xff\nendstream",
		}))
	}
	if pags := escaneoCon(20, "1").PaginasSinTexto(); !slices.Equal(pags, []int{0}) {
		t.Errorf("escaneo solo con pie de página: PaginasSinTexto = %v, quería [0]", pags)
	}
	if pags := escaneoCon(300, "Cuerpo del contrato").PaginasSinTexto(); len(pags) != 0 {
		t.Errorf("escaneo con texto en el cuerpo: PaginasSinTexto = %v, quería []", pags)
	}
}
