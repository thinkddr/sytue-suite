// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	// maxPaginasPlantilla acota cuántas páginas genera una sola plantilla.
	maxPaginasPlantilla = 20
	// pasoCuadricula es 5 mm en puntos PDF (5 * 72 / 25.4).
	pasoCuadricula = 14.1732
	// pasoRayado es el interlineado de una hoja pautada (~8,5 mm).
	pasoRayado = 24.0
)

// PlantillaPDF describe una plantilla disponible con su tamaño por defecto en puntos PDF.
type PlantillaPDF struct {
	ID    string  `json:"id"`
	Ancho float64 `json:"ancho"`
	Alto  float64 `json:"alto"`
}

// OpcionesPlantilla describe cómo construir un PDF nuevo desde una plantilla.
type OpcionesPlantilla struct {
	Plantilla  string            `json:"plantilla"`
	Tamano     string            `json:"tamano,omitempty"`
	Horizontal bool              `json:"horizontal,omitempty"`
	Paginas    int               `json:"paginas,omitempty"`
	Titulo     string            `json:"titulo,omitempty"`
	Etiquetas  map[string]string `json:"etiquetas,omitempty"`
}

var idsPlantillasPDF = []string{
	"blanco", "rayado", "cuadricula", "puntos",
	"factura", "acta", "carta", "informe",
}

// PlantillasPDF devuelve los identificadores de las ocho plantillas disponibles.
func PlantillasPDF() []string {
	return slices.Clone(idsPlantillasPDF)
}

// CatalogoPlantillasPDF devuelve el catálogo de plantillas con sus dimensiones A4 por defecto.
func CatalogoPlantillasPDF() []PlantillaPDF {
	out := make([]PlantillaPDF, len(idsPlantillasPDF))
	for i, id := range idsPlantillasPDF {
		out[i] = PlantillaPDF{ID: id, Ancho: anchoPortada, Alto: altoPortada}
	}
	return out
}

// PlantillaDesdeCampos lee las opciones de plantilla desde los campos de un formulario
// HTTP o local: o un JSON completo en `plantilla`, o el nombre de la plantilla junto a
// `tamano`, `horizontal`, `paginas`, `titulo` y `etiquetas` (JSON).
func PlantillaDesdeCampos(fields map[string]string) ([]byte, error) {
	raw := strings.TrimSpace(fields["plantilla"])
	var op OpcionesPlantilla
	if strings.HasPrefix(raw, "{") {
		if err := DecodeOperationJSON(raw, "plantilla", &op); err != nil {
			return nil, err
		}
		return CrearDesdePlantillaPDF(op)
	}
	op.Plantilla = raw
	op.Tamano = strings.TrimSpace(fields["tamano"])
	op.Titulo = fields["titulo"]
	if h := strings.ToLower(strings.TrimSpace(fields["horizontal"])); h == "1" || h == "true" {
		op.Horizontal = true
	} else if h != "" && h != "0" && h != "false" {
		return nil, inputError(`The "horizontal" field must be true or false.`)
	}
	if p := strings.TrimSpace(fields["paginas"]); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, inputError(fmt.Sprintf("%q is not a valid page count.", p))
		}
		op.Paginas = n
	}
	if et := strings.TrimSpace(fields["etiquetas"]); et != "" {
		if err := DecodeOperationJSON(et, "etiquetas", &op.Etiquetas); err != nil {
			return nil, err
		}
	}
	return CrearDesdePlantillaPDF(op)
}

// CrearDesdePlantillaPDF genera un PDF nuevo y limpio a partir de una de las plantillas
// soportadas (blanco, rayado, cuadricula, puntos, factura, acta, carta o informe).
func CrearDesdePlantillaPDF(op OpcionesPlantilla) ([]byte, error) {
	id := strings.ToLower(strings.TrimSpace(op.Plantilla))
	if !slices.Contains(idsPlantillasPDF, id) {
		return nil, inputError(fmt.Sprintf("%q is not a valid template.", op.Plantilla))
	}
	ancho, alto, err := tamanoDePlantilla(op.Tamano, op.Horizontal)
	if err != nil {
		return nil, err
	}
	paginas := op.Paginas
	if paginas == 0 {
		paginas = 1
	}
	if paginas < 1 || paginas > maxPaginasPlantilla {
		return nil, inputError(fmt.Sprintf("Give between 1 and %d pages.", maxPaginasPlantilla))
	}

	r := &resumen{e: NuevoEnsambladorPDF(), letras: nuevoLetrero()}
	r.fuentes = r.e.reservar()
	ctx := &dibujoPlantilla{
		letras:    r.letras,
		ancho:     ancho,
		alto:      alto,
		margen:    margenDePlantilla(ancho, alto),
		paginas:   paginas,
		titulo:    recortarMetadato(op.Titulo),
		etiquetas: op.Etiquetas,
	}

	for pagina := 1; pagina <= paginas; pagina++ {
		trazo := ctx.dibujarPagina(id, pagina)
		r.anadirHoja(ancho, alto, trazo, nil)
	}
	return r.acabar()
}

func tamanoDePlantilla(tamano string, horizontal bool) (ancho, alto float64, err error) {
	switch strings.ToLower(strings.TrimSpace(tamano)) {
	case "", "a4":
		ancho, alto = anchoPortada, altoPortada
	case "carta":
		ancho, alto = 612.0, 792.0
	case "a5":
		ancho, alto = 419.53, 595.28
	case "a3":
		ancho, alto = 841.89, 1190.55
	default:
		return 0, 0, inputError(fmt.Sprintf("%q is not a valid page size. Use a4, carta, a5 or a3.", tamano))
	}
	if horizontal {
		ancho, alto = alto, ancho
	}
	return ancho, alto, nil
}

func margenDePlantilla(ancho, alto float64) float64 {
	return max(28.0, min(48.0, min(ancho, alto)*0.075))
}

var etiquetasPlantillaDefecto = map[string]string{
	"factura.titulo":      "Factura",
	"factura.numero":      "N.º de factura",
	"factura.fecha":       "Fecha",
	"factura.vencimiento": "Vencimiento",
	"factura.emisor":      "Emisor",
	"factura.cliente":     "Cliente",
	"factura.concepto":    "Concepto",
	"factura.cantidad":    "Cant.",
	"factura.precio":      "Precio",
	"factura.importe":     "Importe",
	"factura.subtotal":    "Subtotal",
	"factura.impuestos":   "Impuestos",
	"factura.total":       "Total",
	"factura.notas":       "Notas y condiciones de pago",

	"acta.titulo":      "Acta de reunión",
	"acta.fecha":       "Fecha",
	"acta.hora":        "Hora",
	"acta.lugar":       "Lugar",
	"acta.asistentes":  "Asistentes",
	"acta.orden":       "Orden del día",
	"acta.acuerdos":    "Acuerdos y decisiones",
	"acta.tareas":      "Acciones y responsables",
	"acta.accion":      "Acción",
	"acta.responsable": "Responsable",
	"acta.plazo":       "Plazo",

	"carta.remitente":    "Remitente",
	"carta.fecha":        "Fecha",
	"carta.destinatario": "Destinatario",
	"carta.asunto":       "Asunto",
	"carta.despedida":    "Atentamente,",
	"carta.firma":        "Firma",

	"informe.titulo":       "Informe",
	"informe.autor":        "Autor",
	"informe.fecha":        "Fecha",
	"informe.version":      "Versión",
	"informe.resumen":      "1. Resumen ejecutivo",
	"informe.contenido":    "2. Desarrollo",
	"informe.conclusiones": "3. Conclusiones y próximos pasos",
}

type dibujoPlantilla struct {
	letras    *letrero
	ancho     float64
	alto      float64
	margen    float64
	paginas   int
	titulo    string
	etiquetas map[string]string
}

func (d *dibujoPlantilla) etiqueta(plantilla, clave string) string {
	if v := recortarMetadato(d.etiquetas[clave]); v != "" {
		return v
	}
	if v := recortarMetadato(d.etiquetas[plantilla+"."+clave]); v != "" {
		return v
	}
	return cmp.Or(etiquetasPlantillaDefecto[plantilla+"."+clave], clave)
}

func (d *dibujoPlantilla) tituloDe(plantilla string) string {
	return cmp.Or(d.titulo, d.etiqueta(plantilla, "titulo"))
}

func (d *dibujoPlantilla) escribir(b *strings.Builder, texto string, x, y, tam, gris float64, negrita bool) {
	if texto == "" {
		return
	}
	t := rotulado{texto: texto, tam: tam, negrita: negrita, cjk: cjkDe(texto)}
	b.WriteString(d.letras.escribir(t, x, y, gris))
}

func (d *dibujoPlantilla) escribirDerecha(b *strings.Builder, texto string, xDer, y, tam, gris float64, negrita bool) {
	if texto == "" {
		return
	}
	t := rotulado{texto: texto, tam: tam, negrita: negrita, cjk: cjkDe(texto)}
	w := d.letras.ancho(texto, t)
	b.WriteString(d.letras.escribir(t, xDer-w, y, gris))
}

func (d *dibujoPlantilla) pieDePagina(b *strings.Builder, pagina int) {
	if d.paginas <= 1 {
		return
	}
	texto := fmt.Sprintf("%d / %d", pagina, d.paginas)
	t := rotulado{texto: texto, tam: 8}
	w := d.letras.ancho(texto, t)
	b.WriteString(d.letras.escribir(t, (d.ancho-w)/2, d.margen*0.45, 0.45))
}

func lineaPlantilla(b *strings.Builder, x1, y1, x2, y2 float64) {
	fmt.Fprintf(b, "%s %s m %s %s l S\n", numPDF(x1), numPDF(y1), numPDF(x2), numPDF(y2))
}

func cajaPlantilla(b *strings.Builder, x, y, w, h float64, pintar string) {
	fmt.Fprintf(b, "%s %s %s %s re %s\n", numPDF(x), numPDF(y), numPDF(w), numPDF(h), pintar)
}

func (d *dibujoPlantilla) dibujarPagina(id string, pagina int) string {
	switch id {
	case "blanco":
		return d.blanco(pagina)
	case "rayado":
		return d.rayado(pagina)
	case "cuadricula":
		return d.cuadricula(pagina)
	case "puntos":
		return d.puntos(pagina)
	case "factura":
		return d.factura(pagina)
	case "acta":
		return d.acta(pagina)
	case "carta":
		return d.carta(pagina)
	default:
		return d.informe(pagina)
	}
}

func (d *dibujoPlantilla) blanco(pagina int) string {
	var b strings.Builder
	if pagina == 1 && d.titulo != "" {
		d.escribir(&b, d.titulo, d.margen, d.alto-d.margen-14, 14, 0.12, true)
	}
	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) rayado(pagina int) string {
	var b strings.Builder
	izq, der := d.margen, d.ancho-d.margen
	arriba := d.alto - d.margen - 18
	abajo := d.margen
	if pagina == 1 && d.titulo != "" {
		d.escribir(&b, d.titulo, izq, d.alto-d.margen-12, 13, 0.12, true)
		arriba -= 14
	}
	// Cabecera horizontal ligeramente marcada.
	b.WriteString("q 0.55 0.65 0.78 RG 0.9 w\n")
	lineaPlantilla(&b, izq, arriba, der, arriba)
	// Pautas horizontales.
	b.WriteString("0.78 0.84 0.92 RG 0.5 w\n")
	for y := arriba - pasoRayado; y >= abajo; y -= pasoRayado {
		lineaPlantilla(&b, izq, y, der, y)
	}
	// Margen vertical rojo suave.
	xMargen := izq + min(32.0, (der-izq)*0.08)
	b.WriteString("0.88 0.60 0.60 RG 0.7 w\n")
	lineaPlantilla(&b, xMargen, arriba+8, xMargen, abajo)
	b.WriteString("Q\n")
	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) cuadricula(pagina int) string {
	var b strings.Builder
	izq, der := d.margen, d.ancho-d.margen
	arriba, abajo := d.alto-d.margen, d.margen
	if pagina == 1 && d.titulo != "" {
		d.escribir(&b, d.titulo, izq, arriba-12, 12, 0.15, true)
		arriba -= 22
	}
	cols := max(1, int((der-izq)/pasoCuadricula))
	filas := max(1, int((arriba-abajo)/pasoCuadricula))
	derExacto := izq + float64(cols)*pasoCuadricula
	abajoExacto := arriba - float64(filas)*pasoCuadricula

	// Líneas finas cada 5 mm.
	b.WriteString("q 0.87 0.90 0.93 RG 0.35 w\n")
	for i := 1; i < cols; i++ {
		if i%5 == 0 {
			continue
		}
		x := izq + float64(i)*pasoCuadricula
		lineaPlantilla(&b, x, abajoExacto, x, arriba)
	}
	for j := 1; j < filas; j++ {
		if j%5 == 0 {
			continue
		}
		y := arriba - float64(j)*pasoCuadricula
		lineaPlantilla(&b, izq, y, derExacto, y)
	}
	// Líneas mayores cada 25 mm y marco exterior.
	b.WriteString("0.72 0.77 0.83 RG 0.6 w\n")
	for i := 0; i <= cols; i += 5 {
		x := izq + float64(i)*pasoCuadricula
		lineaPlantilla(&b, x, abajoExacto, x, arriba)
	}
	for j := 0; j <= filas; j += 5 {
		y := arriba - float64(j)*pasoCuadricula
		lineaPlantilla(&b, izq, y, derExacto, y)
	}
	cajaPlantilla(&b, izq, abajoExacto, derExacto-izq, arriba-abajoExacto, "S")
	b.WriteString("Q\n")
	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) puntos(pagina int) string {
	var b strings.Builder
	izq, der := d.margen, d.ancho-d.margen
	arriba, abajo := d.alto-d.margen, d.margen
	if pagina == 1 && d.titulo != "" {
		d.escribir(&b, d.titulo, izq, arriba-12, 12, 0.15, true)
		arriba -= 22
	}
	const radio = 0.65
	b.WriteString("q 0.62 0.66 0.72 rg\n")
	for y := arriba; y >= abajo-0.1; y -= pasoCuadricula {
		for x := izq; x <= der+0.1; x += pasoCuadricula {
			cajaPlantilla(&b, x-radio, y-radio, 2*radio, 2*radio, "f")
		}
	}
	b.WriteString("Q\n")
	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) factura(pagina int) string {
	var b strings.Builder
	izq, der := d.margen, d.ancho-d.margen
	util := der - izq
	if pagina > 1 {
		y := d.cabeceraContinuacion(&b, d.tituloDe("factura"), pagina)
		d.tablaFactura(&b, izq, der, y, d.margen+28)
		d.pieDePagina(&b, pagina)
		return b.String()
	}

	// Banda superior y bloque de metadatos de factura.
	arriba := d.alto - d.margen
	b.WriteString("q 0.13 0.25 0.42 rg\n")
	cajaPlantilla(&b, izq, arriba-4, util, 4, "f")
	b.WriteString("Q\n")
	d.escribir(&b, d.tituloDe("factura"), izq, arriba-28, 20, 0.10, true)

	metaX := izq + util*0.58
	metaY := arriba - 18
	for _, clave := range []string{"numero", "fecha", "vencimiento"} {
		d.escribir(&b, d.etiqueta("factura", clave)+":", metaX, metaY, 8.5, 0.35, true)
		b.WriteString("q 0.78 0.81 0.86 RG 0.5 w\n")
		lineaPlantilla(&b, metaX+util*0.18, metaY-2, der, metaY-2)
		b.WriteString("Q\n")
		metaY -= 16
	}

	// Dos cajas paralelas: Emisor y Cliente.
	yCajas := arriba - 134
	altoCaja := 64.0
	hueco := 12.0
	anchoCaja := (util - hueco) / 2
	b.WriteString("q 0.96 0.97 0.98 rg 0.80 0.83 0.88 RG 0.6 w\n")
	cajaPlantilla(&b, izq, yCajas, anchoCaja, altoCaja, "B")
	cajaPlantilla(&b, izq+anchoCaja+hueco, yCajas, anchoCaja, altoCaja, "B")
	b.WriteString("Q\n")
	for i, clave := range []string{"emisor", "cliente"} {
		cx := izq + float64(i)*(anchoCaja+hueco) + 8
		d.escribir(&b, d.etiqueta("factura", clave), cx, yCajas+altoCaja-14, 9, 0.20, true)
		b.WriteString("q 0.84 0.87 0.90 RG 0.4 w\n")
		for k := 1; k <= 3; k++ {
			ly := yCajas + altoCaja - 16 - float64(k)*14
			lineaPlantilla(&b, cx, ly, cx+anchoCaja-16, ly)
		}
		b.WriteString("Q\n")
	}

	// Tabla de conceptos + bloque de totales + notas al pie.
	pieNotas := d.margen + 44
	baseTotales := pieNotas + 74
	d.tablaFactura(&b, izq, der, yCajas-16, baseTotales+12)

	totX := izq + util*0.60
	totY := baseTotales - 12
	for i, clave := range []string{"subtotal", "impuestos", "total"} {
		negrita := i == 2
		tam := 9.5
		if negrita {
			tam = 11
			b.WriteString("q 0.92 0.95 0.98 rg\n")
			cajaPlantilla(&b, totX-6, totY-5, der-totX+6, 20, "f")
			b.WriteString("Q\n")
		}
		d.escribir(&b, d.etiqueta("factura", clave), totX, totY, tam, 0.15, negrita)
		b.WriteString("q 0.78 0.81 0.86 RG 0.5 w\n")
		lineaPlantilla(&b, totX, totY-6, der, totY-6)
		b.WriteString("Q\n")
		totY -= 22
	}

	d.escribir(&b, d.etiqueta("factura", "notas"), izq, pieNotas-4, 8.5, 0.35, true)
	b.WriteString("q 0.82 0.85 0.89 RG 0.5 w\n")
	lineaPlantilla(&b, izq, pieNotas-20, der, pieNotas-20)
	lineaPlantilla(&b, izq, pieNotas-34, der, pieNotas-34)
	b.WriteString("Q\n")

	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) tablaFactura(b *strings.Builder, izq, der, arriba, abajo float64) {
	if arriba-abajo < 44 {
		return
	}
	util := der - izq
	cols := []float64{izq, izq + util*0.50, izq + util*0.64, izq + util*0.81, der}
	altoCab := 22.0
	b.WriteString("q 0.92 0.94 0.97 rg 0.75 0.79 0.85 RG 0.6 w\n")
	cajaPlantilla(b, izq, arriba-altoCab, util, altoCab, "B")
	b.WriteString("Q\n")
	titulos := []string{"concepto", "cantidad", "precio", "importe"}
	for i, clave := range titulos {
		lbl := d.etiqueta("factura", clave)
		if i == 0 {
			d.escribir(b, lbl, cols[i]+6, arriba-14.5, 8.5, 0.15, true)
		} else {
			d.escribirDerecha(b, lbl, cols[i+1]-6, arriba-14.5, 8.5, 0.15, true)
		}
	}
	const altoFila = 24.0
	y := arriba - altoCab
	b.WriteString("q 0.83 0.86 0.90 RG 0.45 w\n")
	for y-altoFila >= abajo {
		y -= altoFila
		lineaPlantilla(b, izq, y, der, y)
	}
	// Bordes exteriores y separadores verticales.
	b.WriteString("0.75 0.79 0.85 RG 0.6 w\n")
	cajaPlantilla(b, izq, y, util, arriba-y, "S")
	for _, x := range cols[1 : len(cols)-1] {
		lineaPlantilla(b, x, y, x, arriba)
	}
	b.WriteString("Q\n")
}

func (d *dibujoPlantilla) acta(pagina int) string {
	var b strings.Builder
	izq, der := d.margen, d.ancho-d.margen
	util := der - izq
	if pagina > 1 {
		y := d.cabeceraContinuacion(&b, d.tituloDe("acta"), pagina)
		d.lineasPautadas(&b, izq, der, y, d.margen+20, 22)
		d.pieDePagina(&b, pagina)
		return b.String()
	}

	arriba := d.alto - d.margen
	d.escribir(&b, d.tituloDe("acta"), izq, arriba-20, 18, 0.10, true)
	b.WriteString("q 0.18 0.36 0.56 RG 1.4 w\n")
	lineaPlantilla(&b, izq, arriba-28, der, arriba-28)
	b.WriteString("Q\n")

	// Cuadro de metadatos (2 filas x 2 columnas).
	yMeta := arriba - 86
	b.WriteString("q 0.96 0.97 0.99 rg 0.78 0.82 0.87 RG 0.6 w\n")
	cajaPlantilla(&b, izq, yMeta, util, 48, "B")
	lineaPlantilla(&b, izq, yMeta+24, der, yMeta+24)
	lineaPlantilla(&b, izq+util/2, yMeta, izq+util/2, yMeta+48)
	b.WriteString("Q\n")
	d.escribir(&b, d.etiqueta("acta", "fecha")+":", izq+8, yMeta+33, 8.5, 0.25, true)
	d.escribir(&b, d.etiqueta("acta", "hora")+":", izq+util/2+8, yMeta+33, 8.5, 0.25, true)
	d.escribir(&b, d.etiqueta("acta", "lugar")+":", izq+8, yMeta+9, 8.5, 0.25, true)
	d.escribir(&b, d.etiqueta("acta", "asistentes")+":", izq+util/2+8, yMeta+9, 8.5, 0.25, true)

	// Secciones proporcionales al alto disponible.
	abajo := d.margen + 20
	disp := yMeta - 18 - abajo
	if disp < 120 {
		d.pieDePagina(&b, pagina)
		return b.String()
	}
	hOrden := disp * 0.30
	hAcuerdos := disp * 0.34
	y1 := yMeta - 18
	d.seccionPautada(&b, d.etiqueta("acta", "orden"), izq, der, y1, y1-hOrden+10, 20)
	y2 := y1 - hOrden
	d.seccionPautada(&b, d.etiqueta("acta", "acuerdos"), izq, der, y2, y2-hAcuerdos+10, 20)
	y3 := y2 - hAcuerdos
	d.escribir(&b, d.etiqueta("acta", "tareas"), izq, y3-12, 11, 0.14, true)
	d.tablaTareasActa(&b, izq, der, y3-20, abajo)

	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) tablaTareasActa(b *strings.Builder, izq, der, arriba, abajo float64) {
	if arriba-abajo < 42 {
		return
	}
	util := der - izq
	cols := []float64{izq, izq + util*0.56, izq + util*0.80, der}
	altoCab := 20.0
	b.WriteString("q 0.92 0.94 0.97 rg 0.76 0.80 0.86 RG 0.6 w\n")
	cajaPlantilla(b, izq, arriba-altoCab, util, altoCab, "B")
	b.WriteString("Q\n")
	for i, clave := range []string{"accion", "responsable", "plazo"} {
		d.escribir(b, d.etiqueta("acta", clave), cols[i]+6, arriba-13.5, 8.5, 0.15, true)
	}
	const altoFila = 22.0
	y := arriba - altoCab
	b.WriteString("q 0.83 0.86 0.90 RG 0.45 w\n")
	for y-altoFila >= abajo {
		y -= altoFila
		lineaPlantilla(b, izq, y, der, y)
	}
	b.WriteString("0.76 0.80 0.86 RG 0.6 w\n")
	cajaPlantilla(b, izq, y, util, arriba-y, "S")
	for _, x := range cols[1 : len(cols)-1] {
		lineaPlantilla(b, x, y, x, arriba)
	}
	b.WriteString("Q\n")
}

func (d *dibujoPlantilla) carta(pagina int) string {
	var b strings.Builder
	izq, der := d.margen+8, d.ancho-d.margen-8
	util := der - izq
	if pagina > 1 {
		y := d.cabeceraContinuacion(&b, cmp.Or(d.titulo, d.etiqueta("carta", "asunto")), pagina)
		d.lineasPautadas(&b, izq, der, y, d.margen+24, 22)
		d.pieDePagina(&b, pagina)
		return b.String()
	}

	arriba := d.alto - d.margen
	// Membrete / remitente y fecha a la derecha.
	d.escribir(&b, d.etiqueta("carta", "remitente"), izq, arriba-12, 9, 0.30, true)
	d.escribirDerecha(&b, d.etiqueta("carta", "fecha")+":", der-util*0.24, arriba-12, 9, 0.30, true)
	b.WriteString("q 0.80 0.83 0.87 RG 0.5 w\n")
	lineaPlantilla(&b, der-util*0.23, arriba-14, der, arriba-14)
	for k := 1; k <= 3; k++ {
		ly := arriba - 14 - float64(k)*15
		lineaPlantilla(&b, izq, ly, izq+util*0.46, ly)
	}
	b.WriteString("0.55 0.62 0.72 RG 0.8 w\n")
	lineaPlantilla(&b, izq, arriba-72, der, arriba-72)
	b.WriteString("Q\n")

	// Bloque de destinatario.
	yDest := arriba - 94
	d.escribir(&b, d.etiqueta("carta", "destinatario"), izq, yDest, 9, 0.30, true)
	b.WriteString("q 0.84 0.87 0.90 RG 0.45 w\n")
	for k := 1; k <= 3; k++ {
		ly := yDest - float64(k)*16
		lineaPlantilla(&b, izq, ly, izq+util*0.52, ly)
	}
	b.WriteString("Q\n")

	// Asunto y título opcional.
	yAsunto := yDest - 74
	asunto := d.etiqueta("carta", "asunto") + ":"
	if d.titulo != "" {
		asunto = d.etiqueta("carta", "asunto") + ": " + d.titulo
	}
	d.escribir(&b, asunto, izq, yAsunto, 10.5, 0.12, true)
	b.WriteString("q 0.76 0.80 0.86 RG 0.6 w\n")
	lineaPlantilla(&b, izq, yAsunto-6, der, yAsunto-6)
	b.WriteString("Q\n")

	// Cuerpo pautado suave y bloque de cierre/firma.
	yFirma := d.margen + 66
	d.lineasPautadas(&b, izq, der, yAsunto-24, yFirma+26, 22)

	d.escribir(&b, d.etiqueta("carta", "despedida"), izq, yFirma+6, 10, 0.20, false)
	b.WriteString("q 0.65 0.70 0.76 RG 0.6 w\n")
	lineaPlantilla(&b, izq, yFirma-36, izq+min(180.0, util*0.45), yFirma-36)
	b.WriteString("Q\n")
	d.escribir(&b, d.etiqueta("carta", "firma"), izq, yFirma-48, 8.5, 0.40, false)

	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) informe(pagina int) string {
	var b strings.Builder
	izq, der := d.margen, d.ancho-d.margen
	util := der - izq
	if pagina > 1 {
		y := d.cabeceraContinuacion(&b, d.tituloDe("informe"), pagina)
		d.lineasPautadas(&b, izq, der, y, d.margen+22, 22)
		d.pieDePagina(&b, pagina)
		return b.String()
	}

	arriba := d.alto - d.margen
	// Banda superior sobria con título y franja de metadatos.
	b.WriteString("q 0.94 0.96 0.98 rg 0.16 0.30 0.48 RG 0.8 w\n")
	cajaPlantilla(&b, izq, arriba-56, util, 56, "f")
	b.WriteString("0.16 0.30 0.48 rg\n")
	cajaPlantilla(&b, izq, arriba-56, 4, 56, "f")
	b.WriteString("Q\n")
	d.escribir(&b, d.tituloDe("informe"), izq+14, arriba-28, 18, 0.10, true)

	metaY := arriba - 46
	tercio := (util - 14) / 3
	for i, clave := range []string{"autor", "fecha", "version"} {
		d.escribir(&b, d.etiqueta("informe", clave)+":", izq+14+float64(i)*tercio, metaY, 8.5, 0.35, true)
	}

	abajo := d.margen + 20
	yResumen := arriba - 74
	disp := yResumen - abajo
	if disp < 120 {
		d.pieDePagina(&b, pagina)
		return b.String()
	}
	hResumen := min(130.0, disp*0.25)
	b.WriteString("q 0.97 0.98 0.99 rg 0.80 0.84 0.89 RG 0.6 w\n")
	cajaPlantilla(&b, izq, yResumen-hResumen, util, hResumen, "B")
	b.WriteString("Q\n")
	d.escribir(&b, d.etiqueta("informe", "resumen"), izq+10, yResumen-16, 10.5, 0.14, true)
	d.lineasPautadas(&b, izq+10, der-10, yResumen-24, yResumen-hResumen+10, 20)

	resto := yResumen - hResumen - 16 - abajo
	hContenido := resto * 0.62
	yCont := yResumen - hResumen - 16
	d.seccionPautada(&b, d.etiqueta("informe", "contenido"), izq, der, yCont, yCont-hContenido+10, 21)
	yConc := yCont - hContenido
	d.seccionPautada(&b, d.etiqueta("informe", "conclusiones"), izq, der, yConc, abajo, 21)

	d.pieDePagina(&b, pagina)
	return b.String()
}

func (d *dibujoPlantilla) cabeceraContinuacion(b *strings.Builder, titulo string, pagina int) float64 {
	izq, der := d.margen, d.ancho-d.margen
	arriba := d.alto - d.margen
	d.escribir(b, titulo, izq, arriba-10, 9.5, 0.35, true)
	d.escribirDerecha(b, fmt.Sprintf("%d / %d", pagina, d.paginas), der, arriba-10, 8.5, 0.45, false)
	b.WriteString("q 0.80 0.84 0.88 RG 0.5 w\n")
	lineaPlantilla(b, izq, arriba-16, der, arriba-16)
	b.WriteString("Q\n")
	return arriba - 26
}

func (d *dibujoPlantilla) seccionPautada(b *strings.Builder, titulo string, izq, der, arriba, abajo, paso float64) {
	d.escribir(b, titulo, izq, arriba-12, 11, 0.14, true)
	b.WriteString("q 0.72 0.78 0.85 RG 0.6 w\n")
	lineaPlantilla(b, izq, arriba-17, der, arriba-17)
	b.WriteString("Q\n")
	d.lineasPautadas(b, izq, der, arriba-22, abajo, paso)
}

func (d *dibujoPlantilla) lineasPautadas(b *strings.Builder, izq, der, arriba, abajo, paso float64) {
	b.WriteString("q 0.86 0.88 0.91 RG 0.45 w\n")
	for y := arriba - paso; y >= abajo; y -= paso {
		lineaPlantilla(b, izq, y, der, y)
	}
	b.WriteString("Q\n")
}
