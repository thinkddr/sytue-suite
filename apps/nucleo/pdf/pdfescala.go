// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"math"
	"strconv"
	"strings"
)

/*
Escala de medición por página (/VP, ISO 32000-1 §12.9) y calibración con una línea de longitud
conocida.

Una página de un plano puede declarar una o varias zonas de medición en /VP: cada diccionario lleva
su caja /BBox, su nombre opcional /Name y su diccionario /Measure (/Subtype /RL) con la relación /R
y los factores de conversión /X (de unidades del espacio de usuario de la página a la unidad real).
*/

// maxEscalaPagina acota una escala 1:N razonable (hasta mapas 1:1 000 000 000).
const maxEscalaPagina = 1e9

// ViewportDeMedida es una zona de escala declarada en el /VP de una página (ISO 32000-1 §12.9).
type ViewportDeMedida struct {
	BBox   [4]float64 `json:"bbox"`
	Nombre string     `json:"nombre,omitempty"`
	// Escala es la relación 1:Escala compatible con mmPorPunto*Escala (1 = 1:1 en el papel,
	// 100 = 1:100 donde 1 mm en papel son 100 mm reales).
	Escala float64 `json:"escala"`
	Rotulo string  `json:"rotulo,omitempty"`
	Unidad string  `json:"unidad,omitempty"`
}

// EscalaPagina es la escala de medición (/VP) que se pone a una o varias páginas.
// Escala <= 0 quita el /VP de esas páginas.
type EscalaPagina struct {
	// Escala es la relación 1:Escala; <= 0 borra el /VP.
	Escala float64 `json:"escala"`
	// Unidad es la unidad de /Measure («mm», «cm», «m», «in», «ft», «pt»…); vacía elige «mm»
	// para 1:1 y «m» para el resto.
	Unidad string `json:"unidad,omitempty"`
	// Nombre es el /Name opcional del viewport.
	Nombre string `json:"nombre,omitempty"`
}

// normalizarUnidadMedida traduce una etiqueta de unidad a su forma canónica y su equivalencia
// en milímetros.
func normalizarUnidadMedida(unidad string) (canon string, mm float64, ok bool) {
	switch strings.ToLower(strings.TrimSpace(unidad)) {
	case "mm", "millimeter", "millimeters", "millimetre", "millimetres", "milimetro", "milimetros", "milímetro", "milímetros":
		return "mm", 1, true
	case "cm", "centimeter", "centimeters", "centimetre", "centimetres", "centimetro", "centimetros", "centímetro", "centímetros":
		return "cm", 10, true
	case "m", "meter", "meters", "metre", "metres", "metro", "metros":
		return "m", 1000, true
	case "km", "kilometer", "kilometers", "kilometre", "kilometres", "kilometro", "kilometros", "kilómetro", "kilómetros":
		return "km", 1_000_000, true
	case "in", `"`, "inch", "inches", "pulgada", "pulgadas":
		return "in", 25.4, true
	case "ft", "'", "foot", "feet", "pie", "pies":
		return "ft", 304.8, true
	case "yd", "yard", "yards", "yarda", "yardas":
		return "yd", 914.4, true
	case "mi", "mile", "miles", "milla", "millas":
		return "mi", 1_609_344, true
	case "pt", "point", "points", "punto", "puntos":
		return "pt", mmPorPunto, true
	case "pc", "pica", "picas":
		return "pc", 12 * mmPorPunto, true
	default:
		return "", 0, false
	}
}

// limpiarRuidoEscala quita el ruido binario de coma flotante cuando el resultado está a
// milmillonésimas de un número exacto (p. ej. 100.00000000000001 → 100).
func limpiarRuidoEscala(v float64) float64 {
	if r := math.Round(v*1e6) / 1e6; r > 0 && math.Abs(v-r) <= 1e-12*max(1, v) {
		return r
	}
	return v
}

// EscalasDePagina devuelve las zonas de medición rectilínea (/VP con /Measure /Subtype /RL)
// declaradas en la página (0-based), en el orden del documento.
func (d *PDFDoc) EscalasDePagina(pagina int) []ViewportDeMedida {
	if d == nil || pagina < 0 || pagina >= len(d.paginas) {
		return nil
	}
	return d.escalasDe(d.paginas[pagina])
}

func (d *PDFDoc) escalasDe(p PDFPagina) []ViewportDeMedida {
	zonas, ok := d.resolver(p.dict["VP"]).(pdfArray)
	if !ok || len(zonas) == 0 {
		return nil
	}
	userUnit := comoReal(d.resolver(p.dict["UserUnit"]))
	if userUnit <= 0 {
		userUnit = 1
	}
	var out []ViewportDeMedida
	for _, raw := range zonas {
		vp, ok := d.resolver(raw).(pdfDict)
		if !ok {
			continue
		}
		if vm, ok := d.leerViewport(vp, p.Caja, userUnit); ok {
			out = append(out, vm)
		}
	}
	return out
}

func (d *PDFDoc) leerViewport(vp pdfDict, porDefecto [4]float64, userUnit float64) (ViewportDeMedida, bool) {
	medida, ok := d.resolver(vp["Measure"]).(pdfDict)
	if !ok {
		return ViewportDeMedida{}, false
	}
	if sub, ok := d.resolver(medida["Subtype"]).(pdfName); ok && sub != "" && sub != "RL" {
		return ViewportDeMedida{}, false
	}
	bbox, ok := d.cajaDe(vp["BBox"])
	if !ok {
		bbox = porDefecto
	}
	rotulo := strings.TrimSpace(textoDeObjeto(d, medida["R"]))
	escala, unidad, ok := d.escalaDeMedida(medida, rotulo, userUnit)
	if !ok {
		return ViewportDeMedida{}, false
	}
	return ViewportDeMedida{
		BBox:   bbox,
		Nombre: strings.TrimSpace(textoDeObjeto(d, vp["Name"])),
		Escala: limpiarRuidoEscala(escala),
		Rotulo: rotulo,
		Unidad: unidad,
	}, true
}

// escalaDeMedida extrae el factor 1:Escala y la unidad de un diccionario /Measure (/Subtype /RL).
func (d *PDFDoc) escalaDeMedida(medida pdfDict, rotulo string, userUnit float64) (escala float64, unidad string, ok bool) {
	factorX, unidadX, hayX := d.primerFormatoMedida(medida["X"])
	if hayX && factorX > 0 {
		if canon, mm, valido := normalizarUnidadMedida(unidadX); valido {
			if e := factorX * mm / mmPorPunto; escalaValida(e) {
				return e, canon, true
			}
		}
		// Algunos generadores dejan /X sin unidad y ponen el factor y la unidad en /D.
		if strings.TrimSpace(unidadX) == "" {
			if factorD, unidadD, hayD := d.primerFormatoMedida(medida["D"]); hayD && factorD > 0 {
				if canon, mm, valido := normalizarUnidadMedida(unidadD); valido {
					if e := factorX * factorD * mm / mmPorPunto; escalaValida(e) {
						return e, canon, true
					}
				}
			}
		}
	}
	if e, u, valido := parsearRotuloEscala(rotulo, userUnit); valido {
		return e, u, true
	}
	return 0, "", false
}

func (d *PDFDoc) primerFormatoMedida(o pdfObj) (factor float64, unidad string, ok bool) {
	lista, ok := d.resolver(o).(pdfArray)
	if !ok || len(lista) == 0 {
		return 0, "", false
	}
	fmtDict, ok := d.resolver(lista[0]).(pdfDict)
	if !ok {
		return 0, "", false
	}
	c, ok := numeroPDF(d.resolver(fmtDict["C"]))
	if !ok || !(c > 0) || math.IsInf(c, 0) {
		return 0, "", false
	}
	return c, strings.TrimSpace(textoDeObjeto(d, fmtDict["U"])), true
}

func escalaValida(e float64) bool {
	return e > 0 && !math.IsNaN(e) && !math.IsInf(e, 0) && e <= maxEscalaPagina
}

// parsearRotuloEscala entiende relaciones como «1:100», «2:1» o «1 in = 10 ft».
func parsearRotuloEscala(rotulo string, userUnit float64) (escala float64, unidad string, ok bool) {
	if rotulo == "" {
		return 0, "", false
	}
	if izq, der, hay := strings.Cut(rotulo, "="); hay {
		a, ua, okA := parsearCantidadMedida(izq)
		b, ub, okB := parsearCantidadMedida(der)
		if okA && okB {
			_, mmA, uA := normalizarUnidadMedida(ua)
			canonB, mmB, uB := normalizarUnidadMedida(ub)
			if uA && uB {
				if e := (b * mmB) / (a * mmA) * userUnit; escalaValida(e) {
					return e, canonB, true
				}
			}
		}
	}
	if izq, der, hay := strings.Cut(rotulo, ":"); hay {
		a, okA := parsearNumeroEscala(izq)
		b, okB := parsearNumeroEscala(der)
		if okA && okB {
			if e := (b / a) * userUnit; escalaValida(e) {
				return e, "", true
			}
		}
	}
	return 0, "", false
}

func parsearNumeroEscala(s string) (float64, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !(v > 0) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func parsearCantidadMedida(s string) (val float64, unidad string, ok bool) {
	s = strings.TrimSpace(s)
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.' || s[i] == ',') {
		i++
	}
	if i == 0 || i == len(s) {
		return 0, "", false
	}
	v, ok := parsearNumeroEscala(s[:i])
	if !ok {
		return 0, "", false
	}
	return v, strings.TrimSpace(s[i:]), true
}

// EscalaPrincipalDeViewports devuelve la escala del viewport de mayor superficie (la escala
// general de la página) o 0 si no hay ninguno.
func EscalaPrincipalDeViewports(escalas []ViewportDeMedida) float64 {
	if len(escalas) == 0 {
		return 0
	}
	mejor := escalas[0]
	areaMejor := areaBBox(mejor.BBox)
	for _, vp := range escalas[1:] {
		if a := areaBBox(vp.BBox); a > areaMejor {
			mejor, areaMejor = vp, a
		}
	}
	return mejor.Escala
}

func areaBBox(b [4]float64) float64 {
	return max(b[2]-b[0], 0) * max(b[3]-b[1], 0)
}

// EscalaEnPunto busca la escala más específica (la última en el orden del array /VP, según
// ISO 32000-1 §12.9) cuya caja contiene el punto (x, y) en coordenadas de la página.
func EscalaEnPunto(escalas []ViewportDeMedida, x, y float64) (float64, bool) {
	for i := len(escalas) - 1; i >= 0; i-- {
		b := escalas[i].BBox
		if x >= b[0] && x <= b[2] && y >= b[1] && y <= b[3] {
			return escalas[i].Escala, true
		}
	}
	return 0, false
}

// escalaDeMedidaPara deduce la escala /VP de una página para los puntos de una medición:
// si el primer punto cae dentro de un viewport, usa su escala; si no, la principal de la página.
func (d *PDFDoc) escalaDeMedidaPara(pagina int, puntos [][2]float64) float64 {
	escalas := d.EscalasDePagina(pagina)
	if len(escalas) == 0 {
		return 0
	}
	if len(puntos) > 0 {
		if e, ok := EscalaEnPunto(escalas, puntos[0][0], puntos[0][1]); ok {
			return e
		}
	}
	return EscalaPrincipalDeViewports(escalas)
}

// CalibrarEscala calcula la escala 1:Escala a partir de dos puntos en coordenadas de página PDF
// y la longitud real conocida entre ellos en la unidad indicada («mm», «cm», «m», «in», «ft», «pt»…).
func CalibrarEscala(p1, p2 [2]float64, longitudReal float64, unidad string) (float64, error) {
	if !finitos(p1[0], p1[1], p2[0], p2[1], longitudReal) {
		return 0, inputError("Calibration values must be finite numbers.")
	}
	distPt := math.Hypot(p2[0]-p1[0], p2[1]-p1[1])
	if !(distPt > 0) || math.IsInf(distPt, 0) {
		return 0, inputError("The two calibration points must be distinct.")
	}
	if !(longitudReal > 0) {
		return 0, inputError("The real length must be positive.")
	}
	_, mmUnidad, ok := normalizarUnidadMedida(unidad)
	if !ok {
		return 0, inputError(fmt.Sprintf("%q is not a supported measurement unit.", unidad))
	}
	escala := (longitudReal * mmUnidad) / (distPt * mmPorPunto)
	if !escalaValida(escala) {
		return 0, inputError("The calibrated scale is out of range.")
	}
	return limpiarRuidoEscala(escala), nil
}

// PonerEscalaPaginaPDF escribe un /VP de medición cubriendo la página (0-based), o elimina /VP
// cuando escala <= 0.
func PonerEscalaPaginaPDF(doc *PDFDoc, pagina int, escala float64, unidad string) ([]byte, error) {
	return CambiarEscalaPaginasPDF(doc, []int{pagina}, EscalaPagina{Escala: escala, Unidad: unidad})
}

// CambiarEscalaPaginasPDF escribe o quita el /VP de medición de las páginas indicadas (0-based).
// Con Escala <= 0 quita el /VP.
func CambiarEscalaPaginasPDF(doc *PDFDoc, paginas []int, ep EscalaPagina) ([]byte, error) {
	if doc == nil || len(paginas) == 0 {
		return nil, inputError("Say which pages to change.")
	}
	if !finitos(ep.Escala) || ep.Escala > maxEscalaPagina {
		return nil, inputError("The scale is out of range.")
	}
	unidad, err := unidadParaEscala(ep)
	if err != nil {
		return nil, err
	}
	doc, err = doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) {
		return anexarEscalaPaginas(d, paginas, ep, unidad)
	})
}

func unidadParaEscala(ep EscalaPagina) (string, error) {
	if ep.Escala <= 0 {
		return "", nil
	}
	if strings.TrimSpace(ep.Unidad) == "" {
		if ep.Escala == 1 {
			return "mm", nil
		}
		return "m", nil
	}
	canon, _, ok := normalizarUnidadMedida(ep.Unidad)
	if !ok {
		return "", inputError(fmt.Sprintf("%q is not a supported measurement unit.", ep.Unidad))
	}
	return canon, nil
}

func anexarEscalaPaginas(d *PDFDoc, paginas []int, ep EscalaPagina, unidad string) ([]byte, error) {
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	cambiados := map[int]objetoSalida{}
	for _, i := range paginas {
		if i < 0 || i >= len(d.paginas) {
			return nil, inputError(fmt.Sprintf("Page %d does not exist.", i+1))
		}
		num := d.paginas[i].num
		nodo, ok := d.resolver(pdfRef{Num: num}).(pdfDict)
		if num == 0 || !ok {
			return nil, fmt.Errorf("%w: una página no es un objeto propio", ErrInvalidaFirmas)
		}
		pagina := copiaLlana(nodo)
		delete(pagina, "VP")
		if ep.Escala > 0 {
			pagina["VP"] = pdfArray{viewportDeEscala(d.paginas[i].Caja, ep, unidad)}
		}
		cambiados[num] = objetoSalida{valor: pagina}
	}
	return anexar(d, e, cambiados)
}

func viewportDeEscala(caja [4]float64, ep EscalaPagina, unidad string) pdfDict {
	vp := pdfDict{
		"Type":    pdfName("Viewport"),
		"BBox":    rectPDF(caja),
		"Measure": medidaConUnidadPDF(ep.Escala, unidad, "."),
	}
	if nombre := strings.TrimSpace(ep.Nombre); nombre != "" {
		vp["Name"] = cadenaDeTexto(nombre)
	}
	return vp
}

// medidaConUnidadPDF construye el diccionario /Measure (§12.9) en la unidad elegida y con el
// separador decimal dado («.» o «,»).
func medidaConUnidadPDF(escala float64, unidad, decimal string) pdfDict {
	if unidad == "" {
		if escala == 1 {
			unidad = "mm"
		} else {
			unidad = "m"
		}
	}
	canon, mmUnidad, ok := normalizarUnidadMedida(unidad)
	if !ok {
		canon, mmUnidad = "m", 1000
	}
	formato := func(u string, factor float64, precision int64) pdfArray {
		nf := pdfDict{
			"Type": pdfName("NumberFormat"),
			"U":    cadenaDeTexto(u),
			"C":    factor,
			"D":    precision,
			"RT":   pdfString(""),
		}
		if decimal == "," {
			nf["RD"] = pdfString(",")
		}
		return pdfArray{nf}
	}
	precision := int64(100)
	if canon == "mm" || canon == "cm" || canon == "pt" {
		precision = 10
	}
	areaU, areaC, areaPrec := areaDeUnidadMedida(canon)
	factorX := mmPorPunto * escala / mmUnidad
	return pdfDict{
		"Type":    pdfName("Measure"),
		"Subtype": pdfName("RL"),
		"R":       cadenaDeTexto("1:" + strconv.FormatFloat(escala, 'f', -1, 64)),
		"X":       formato(canon, factorX, precision),
		"D":       formato(canon, 1, precision),
		"A":       formato(areaU, areaC, areaPrec),
		"T":       formato("°", 1, 10),
	}
}

func areaDeUnidadMedida(canon string) (unidad string, factor float64, precision int64) {
	switch canon {
	case "mm":
		return "cm²", 0.01, 10
	case "cm":
		return "cm²", 1, 10
	case "m":
		return "m²", 1, 100
	case "km":
		return "km²", 1, 100
	case "in":
		return "sq in", 1, 100
	case "ft":
		return "sq ft", 1, 100
	case "yd":
		return "sq yd", 1, 100
	case "mi":
		return "sq mi", 1, 100
	case "pt":
		return "sq pt", 1, 10
	case "pc":
		return "sq pc", 1, 10
	default:
		return cmp.Or(canon, "m") + "²", 1, 100
	}
}
