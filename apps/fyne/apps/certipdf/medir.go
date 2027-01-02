// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Medición sobre planos: escala por página inicializada desde /VP, calibración con una línea de
longitud conocida, guardado de /VP (`op: escala-pagina`), lectura viva mientras se arrastra y
decimales según el idioma activo.
*/

// mmPorPunto es lo que mide un punto PDF (1/72 de pulgada) en milímetros.
const mmPorPunto = 25.4 / 72

// unidadesCalibrar son las unidades de calibración ofrecidas, en el mismo orden que la web.
var unidadesCalibrar = []string{"mm", "cm", "m", "in", "ft", "pt"}

// medicion guarda las escalas por página y el estado de la calibración.
type medicion struct {
	// escalas son las escalas 1:N activas por página (1-based), sembradas desde el /VP.
	escalas map[int]float64
	// editadas marca qué páginas (1-based) tienen una escala editada en sesión distinta del /VP.
	editadas map[int]bool
	// unidades recuerda la unidad usada al calibrar cada página (1-based) para guardarla en /VP.
	unidades map[int]string
	// todasLasPaginas alterna el alcance entre «Esta página» y «Todas las páginas».
	todasLasPaginas bool
	// ultimaBarra y ultimaPagina distinguen un cambio de página o un cambio directo de b.Escala.
	ultimaBarra  string
	ultimaPagina int

	// Estado de la calibración por línea de referencia de dos puntos.
	calibPagina int
	calibP1     [2]float64
	calibP2     [2]float64
	calibLista  bool
	calibLargo  string
	calibUnidad string
	calibPrev   Herramienta
	campoCalib  *ui.Entrada
}

// separadorDecimal devuelve el separador decimal («,» o «.») del idioma activo de la pantalla.
func (p *Pantalla) separadorDecimal() string {
	return separadorDecimalDe(p.Idioma)
}

// separadorDecimalDe consulta el catálogo de i18n para obtener «,» o «.».
func separadorDecimalDe(idioma string) string {
	if loc, ok := i18n.FromTag(idioma); ok {
		if _, dec := i18n.Separadores(loc); dec == "," || dec == "." {
			return dec
		}
	}
	if _, dec := i18n.Separadores(i18n.Locale(idioma)); dec == "," || dec == "." {
		return dec
	}
	return "."
}

// formatearMedidaDecimal escribe un número con prec decimales y el separador del idioma.
func formatearMedidaDecimal(v float64, prec int, decimal string) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if decimal == "," {
		return strings.Replace(s, ".", ",", 1)
	}
	return s
}

// formatearEscala formatea una relación 1:N de forma compacta («100», «12,5», «12.5»).
func formatearEscala(e float64, decimal string) string {
	if !(e > 0) || math.IsNaN(e) || math.IsInf(e, 0) {
		return "1"
	}
	if red := math.Round(e*10000) / 10000; red > 0 {
		e = red
	}
	s := strconv.FormatFloat(e, 'f', -1, 64)
	if decimal == "," {
		return strings.Replace(s, ".", ",", 1)
	}
	return s
}

func enLongitudMedida(mm float64, decimal string) string {
	if mm < 1000 {
		return formatearMedidaDecimal(mm, 1, decimal) + " mm"
	}
	return formatearMedidaDecimal(mm/1000, 2, decimal) + " m"
}

func enAreaMedida(mm2 float64, decimal string) string {
	if mm2 < 1e6 {
		return formatearMedidaDecimal(mm2/100, 1, decimal) + " cm²"
	}
	return formatearMedidaDecimal(mm2/1e6, 2, decimal) + " m²"
}

func enVolumenMedida(mm3 float64, decimal string) string {
	if mm3 < 1e6 {
		return formatearMedidaDecimal(mm3/1000, 1, decimal) + " cm³"
	}
	return formatearMedidaDecimal(mm3/1e9, 3, decimal) + " m³"
}

func largoDePuntos(p [][2]float64) float64 {
	total := 0.0
	for i := 1; i < len(p); i++ {
		total += math.Hypot(p[i][0]-p[i-1][0], p[i][1]-p[i-1][1])
	}
	return total
}

func areaDePuntos(p [][2]float64) float64 {
	doble := 0.0
	for i := range p {
		q := p[(i+1)%len(p)]
		doble += p[i][0]*q[1] - q[0]*p[i][1]
	}
	return math.Abs(doble) / 2
}

func anguloDePuntos(p [][2]float64) float64 {
	if len(p) != 3 {
		return 0
	}
	ax, ay, bx, by := p[0][0]-p[1][0], p[0][1]-p[1][1], p[2][0]-p[1][0], p[2][1]-p[1][1]
	return math.Atan2(math.Abs(ax*by-ay*bx), ax*bx+ay*by) * 180 / math.Pi
}

// medidaVivaDe formatea la lectura en vivo para una herramienta de medida o calibración a partir
// de los puntos en coordenadas PDF, la escala 1:escala, la altura (volumen) y el separador decimal.
func medidaVivaDe(hm Herramienta, pdfPts [][2]float64, escala, altura float64, decimal string) string {
	if len(pdfPts) < 2 {
		return ""
	}
	if !(escala > 0) || math.IsNaN(escala) || math.IsInf(escala, 0) {
		escala = 1
	}
	mm := mmPorPunto * escala
	switch hm {
	case Calibrar, Medida, Perimetro, Diametro, Radio, AreaDeCirculo:
		return medidaLinealViva(hm, pdfPts, mm, decimal)
	case Area, Volumen:
		return medidaSuperficieViva(hm, pdfPts, mm, altura, decimal)
	case Angulo, RadioDeArco:
		return medidaTresPuntosViva(hm, pdfPts, mm, decimal)
	default:
		return ""
	}
}

func medidaLinealViva(hm Herramienta, pdfPts [][2]float64, mm float64, decimal string) string {
	pts := pdfPts[:2]
	if hm == Perimetro {
		pts = pdfPts
	}
	d := largoDePuntos(pts)
	if d < 1e-6 {
		return ""
	}
	switch hm {
	case Calibrar:
		return enLongitudMedida(d*mmPorPunto, decimal)
	case Diametro:
		return "Ø " + enLongitudMedida(d*mm, decimal)
	case Radio:
		return "R " + enLongitudMedida(d*mm, decimal)
	case AreaDeCirculo:
		r := d * mm
		return enAreaMedida(math.Pi*r*r, decimal)
	default:
		return enLongitudMedida(d*mm, decimal)
	}
}

func medidaSuperficieViva(hm Herramienta, pdfPts [][2]float64, mm, altura float64, decimal string) string {
	if len(pdfPts) < 3 {
		d := largoDePuntos(pdfPts)
		if d < 1e-6 {
			return ""
		}
		return enLongitudMedida(d*mm, decimal)
	}
	base := areaDePuntos(pdfPts) * mm * mm
	if hm == Volumen && altura > 0 {
		return enVolumenMedida(base*altura*1000, decimal)
	}
	return enAreaMedida(base, decimal)
}

func medidaTresPuntosViva(hm Herramienta, pdfPts [][2]float64, mm float64, decimal string) string {
	if len(pdfPts) != 3 {
		if hm == RadioDeArco {
			if d := largoDePuntos(pdfPts); d >= 1e-6 {
				return enLongitudMedida(d*mm, decimal)
			}
		}
		return ""
	}
	if hm == Angulo {
		if pdfPts[0] == pdfPts[1] || pdfPts[1] == pdfPts[2] {
			return ""
		}
		return formatearMedidaDecimal(anguloDePuntos(pdfPts), 1, decimal) + "°"
	}
	if _, r, ok := circuloPor(pdfPts); ok {
		return "R " + enLongitudMedida(r*mm, decimal)
	}
	return ""
}

// escalaVPDePagina devuelve la escala principal del /VP de la página, o 0 si no declara ninguna.
func escalaVPDePagina(pag Pagina) float64 {
	if pag.Escala > 0 {
		return pag.Escala
	}
	if len(pag.Escalas) > 0 {
		return motor.EscalaPrincipalDeViewports(pag.Escalas)
	}
	return 0
}

// reiniciarMedicion borra el estado de escalas y calibración al abrir otro documento.
func (p *Pantalla) reiniciarMedicion() {
	p.medir = medicion{calibUnidad: "m", ultimaBarra: "1", ultimaPagina: 1}
	p.barra.Escala = "1"
}

func (p *Pantalla) asegurarMapasMedicion() {
	if p.medir.escalas == nil {
		p.medir.escalas = map[int]float64{}
	}
	if p.medir.editadas == nil {
		p.medir.editadas = map[int]bool{}
	}
	if p.medir.unidades == nil {
		p.medir.unidades = map[int]string{}
	}
	if p.medir.calibUnidad == "" {
		p.medir.calibUnidad = "m"
	}
}

// sincronizarEscalasDeContenido inicializa las escalas por página a partir del /VP del documento.
func (p *Pantalla) sincronizarEscalasDeContenido(c *Contenido) {
	if c == nil {
		return
	}
	p.asegurarMapasMedicion()
	for _, pag := range c.Paginas {
		if p.medir.editadas[pag.Numero] {
			continue
		}
		if vp := escalaVPDePagina(pag); vp > 0 {
			p.medir.escalas[pag.Numero] = vp
		} else {
			delete(p.medir.escalas, pag.Numero)
		}
	}
	p.sincronizarBarraEscala()
}

// sincronizarBarraEscala refleja en la cinta la escala de la página actual.
func (p *Pantalla) sincronizarBarraEscala() {
	pag := max(p.PaginaActual, 1)
	e := p.escalaDePagina(pag)
	txt := formatearEscala(e, p.separadorDecimal())
	p.barra.Escala = txt
	p.medir.ultimaBarra = txt
	p.medir.ultimaPagina = pag
}

// alCambiarPaginaEscala actualiza la escala de la cinta cuando cambia la página actual.
func (p *Pantalla) alCambiarPaginaEscala() {
	if p.Contenido == nil {
		return
	}
	pag := max(p.PaginaActual, 1)
	if pag == p.medir.ultimaPagina {
		return
	}
	p.sincronizarBarraEscala()
}

// escalaDelPlano devuelve la escala principal del /VP de esa página (1-based), o 0.
func (p *Pantalla) escalaDelPlano(pagina1 int) float64 {
	if pag, ok := p.paginaDe(pagina1); ok {
		return escalaVPDePagina(pag)
	}
	return 0
}

// escalaVieneDelPlano dice si la escala vigente de esa página sale directamente del /VP del plano.
func (p *Pantalla) escalaVieneDelPlano(pagina1 int) (float64, bool) {
	if p.medir.editadas[pagina1] {
		return 0, false
	}
	if pagina1 == p.PaginaActual && p.medir.ultimaBarra != "" && p.barra.Escala != p.medir.ultimaBarra {
		return 0, false
	}
	if vp := p.escalaDelPlano(pagina1); vp > 0 {
		return vp, true
	}
	return 0, false
}

// escalaDePagina devuelve la escala efectiva 1:N para la página 1-based indicada.
func (p *Pantalla) escalaDePagina(pagina1 int) float64 {
	if pagina1 == p.PaginaActual && p.medir.ultimaBarra != "" && p.barra.Escala != p.medir.ultimaBarra {
		return escalaEscrita(p.barra.Escala)
	}
	if e := p.medir.escalas[pagina1]; e > 0 {
		return e
	}
	if vp := p.escalaDelPlano(pagina1); vp > 0 {
		return vp
	}
	if pagina1 == p.PaginaActual {
		return escalaEscrita(p.barra.Escala)
	}
	return 1
}

// escalaParaMedir elige la escala aplicable a una medición que empieza en (px, py) en coordenadas PDF.
// Respeta una escala editada en sesión para esa página; si no se editó, consulta primero el /VP en ese punto.
func (p *Pantalla) escalaParaMedir(pag Pagina, px, py float64) float64 {
	if p.medir.editadas[pag.Numero] {
		if e := p.medir.escalas[pag.Numero]; e > 0 {
			return e
		}
	}
	if pag.Numero == p.PaginaActual && p.medir.ultimaBarra != "" && p.barra.Escala != p.medir.ultimaBarra {
		return escalaEscrita(p.barra.Escala)
	}
	if len(pag.Escalas) > 0 {
		if e, ok := motor.EscalaEnPunto(pag.Escalas, px, py); ok && e > 0 {
			return e
		}
	}
	return p.escalaDePagina(pag.Numero)
}

// ponerEscalaEscrita atiende los cambios del campo «1 :» de la cinta.
func (p *Pantalla) ponerEscalaEscrita(s string) {
	p.asegurarMapasMedicion()
	p.medir.ultimaBarra = s
	v := alturaEscrita(s)
	if v <= 0 {
		return
	}
	if p.medir.todasLasPaginas && p.Contenido != nil {
		for _, pag := range p.Contenido.Paginas {
			p.medir.escalas[pag.Numero] = v
			p.medir.editadas[pag.Numero] = true
		}
		return
	}
	pag := max(p.PaginaActual, 1)
	p.medir.escalas[pag] = v
	p.medir.editadas[pag] = true
}

// aplicarEscalaATodas copia la escala de la página actual a todas las páginas del documento en sesión.
func (p *Pantalla) aplicarEscalaATodas() {
	if p.Contenido == nil {
		return
	}
	p.asegurarMapasMedicion()
	pagActual := max(p.PaginaActual, 1)
	e := p.escalaDePagina(pagActual)
	u := p.medir.unidades[pagActual]
	for _, pag := range p.Contenido.Paginas {
		p.medir.escalas[pag.Numero] = e
		p.medir.editadas[pag.Numero] = true
		if u != "" {
			p.medir.unidades[pag.Numero] = u
		}
	}
	p.sincronizarBarraEscala()
}

// guardarEscalaEnPDF persiste la escala actual como /VP en la página actual o en todas (`op: escala-pagina`).
func (p *Pantalla) guardarEscalaEnPDF() {
	if p.doc == nil || p.Contenido == nil || p.Trabajando || !p.barra.PuedeAnotar {
		return
	}
	pagActual := max(p.PaginaActual, 1)
	escala := p.escalaDePagina(pagActual)
	unidad := p.medir.unidades[pagActual]
	todas := p.medir.todasLasPaginas
	campos := map[string]string{}
	if !todas {
		campos["pagina"] = strconv.Itoa(pagActual)
	}
	cambio := api.PDFCambio{
		Op:     "escala-pagina",
		Campos: campos,
		Datos:  motor.EscalaPagina{Escala: escala, Unidad: unidad},
	}
	p.Aplicar(cambio, p.t("pdf.measure.savedScale"), func(ok bool) {
		if !ok {
			return
		}
		if todas {
			clear(p.medir.editadas)
		} else {
			delete(p.medir.editadas, pagActual)
		}
	})
}

// iniciarCalibracion entra o sale del modo de calibración de escala.
func (p *Pantalla) iniciarCalibracion() {
	if !p.barra.PuedeAnotar {
		return
	}
	if p.barra.Herramienta == Calibrar {
		p.salirDeCalibracion()
		return
	}
	p.asegurarMapasMedicion()
	p.medir.calibPrev = p.barra.Herramienta
	p.medir.calibLista = false
	p.medir.calibLargo = ""
	p.barra.Herramienta = Calibrar
	p.Recomponer()
}

// salirDeCalibracion abandona el modo de calibración y vuelve a la herramienta previa.
func (p *Pantalla) salirDeCalibracion() {
	p.medir.calibLista = false
	p.medir.calibLargo = ""
	prev := p.medir.calibPrev
	if prev == Calibrar {
		prev = Mano
	}
	p.barra.Herramienta = prev
	p.Recomponer()
}

// alTrazarCalibracion guarda la línea de referencia de dos puntos en coordenadas PDF y pide la longitud real.
func (p *Pantalla) alTrazarCalibracion(pag Pagina, p1, p2 [2]float64) {
	if math.Hypot(p2[0]-p1[0], p2[1]-p1[1]) < 2 {
		return
	}
	p.asegurarMapasMedicion()
	p.medir.calibPagina = pag.Numero
	p.medir.calibP1 = p1
	p.medir.calibP2 = p2
	p.medir.calibLista = true
	p.Recomponer()
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil && p.medir.campoCalib != nil {
		c.Focus(p.medir.campoCalib)
	}
}

// aplicarCalibracion calcula la nueva escala con motor.CalibrarEscala y la aplica a la página (o a todas).
func (p *Pantalla) aplicarCalibracion() {
	if !p.medir.calibLista {
		return
	}
	longitud := alturaEscrita(p.medir.calibLargo)
	unidad := cmp.Or(p.medir.calibUnidad, "m")
	escala, err := motor.CalibrarEscala(p.medir.calibP1, p.medir.calibP2, longitud, unidad)
	if err != nil {
		p.Error = p.mensajeDeError(err, "pdf.error.apply")
		p.Recomponer()
		return
	}
	p.asegurarMapasMedicion()
	if p.medir.todasLasPaginas && p.Contenido != nil {
		for _, pag := range p.Contenido.Paginas {
			p.medir.escalas[pag.Numero] = escala
			p.medir.editadas[pag.Numero] = true
			p.medir.unidades[pag.Numero] = unidad
		}
	} else {
		pag := max(p.medir.calibPagina, 1)
		p.medir.escalas[pag] = escala
		p.medir.editadas[pag] = true
		p.medir.unidades[pag] = unidad
	}
	p.Error = ""
	p.medir.calibLista = false
	p.medir.calibLargo = ""
	prev := p.medir.calibPrev
	if !mide(prev) {
		prev = Medida
	}
	p.barra.Herramienta = prev
	p.sincronizarBarraEscala()
	p.Recomponer()
}

// lecturaViva calcula la medida formateada en vivo y su punto de anclaje en SVG para la hoja.
func (p *Pantalla) lecturaViva(h *Hoja, hm Herramienta, svgPts [][2]float64) (string, [2]float64) {
	if len(svgPts) < 2 || (!mide(hm) && hm != Calibrar) {
		return "", [2]float64{}
	}
	pdfPts := make([][2]float64, len(svgPts))
	for i, q := range svgPts {
		pdfPts[i][0], pdfPts[i][1] = APDF(h.pagina, q[0], q[1])
	}
	escala := 1.0
	if hm != Calibrar {
		escala = p.escalaParaMedir(h.pagina, pdfPts[0][0], pdfPts[0][1])
	}
	texto := medidaVivaDe(hm, pdfPts, escala, alturaEscrita(p.altura), p.separadorDecimal())
	return texto, svgPts[len(svgPts)-1]
}

// conFranjaDeMedir dice si la franja de escala/calibración está visible.
func (p *Pantalla) conFranjaDeMedir() bool {
	return p.barra.PuedeAnotar && (mide(p.barra.Herramienta) || p.barra.Herramienta == Calibrar)
}

// franjaMedir muestra el estado de escala (/VP o editada), el alcance por página/todas,
// la calibración por línea conocida y el botón para guardar la escala en el PDF (/VP).
func (p *Pantalla) franjaMedir() fyne.CanvasObject {
	if !p.conFranjaDeMedir() {
		return nil
	}
	if p.barra.Herramienta == Calibrar {
		return p.franjaCalibrar()
	}
	dec := p.separadorDecimal()
	pag := max(p.PaginaActual, 1)
	texto := p.t("pdf.measure.scale") + " 1:" + formatearEscala(p.escalaDePagina(pag), dec)
	if vp, ok := p.escalaVieneDelPlano(pag); ok {
		texto = p.tv("pdf.measure.fromPlan", i18n.Vars{"n": formatearEscala(vp, dec)})
	}
	alcance := 0
	if p.medir.todasLasPaginas {
		alcance = 1
	}
	selectorAlcance := ui.NuevoSelectorDeFranja(
		p.t("pdf.measure.scale"),
		[]string{p.t("pdf.measure.perPage"), p.t("pdf.measure.allPages")},
		alcance,
		func(i int) {
			p.medir.todasLasPaginas = i == 1
			if p.medir.todasLasPaginas {
				p.aplicarEscalaATodas()
			}
			p.Recomponer()
		},
	)
	calibrar := accionDeFranja(p.t("pdf.measure.calibrate"), "text", false, p.iniciarCalibracion)
	calibrar.PY = tema.Espacio(1)
	calibrar.Inerte = p.Trabajando
	guardar := NuevaAccion(p.t("pdf.measure.saveToPage"), p.guardarEscalaEnPDF)
	guardar.PX, guardar.PY = tema.Espacio(3), tema.Espacio(1)
	guardar.Fondo, guardar.FondoEncima, guardar.Tinta = "primary", "primary-hover", "on-primary"
	guardar.Inerte = p.Trabajando
	f := nuevaFranja("bg-subtle", "text", texto, p.anchoVentana, selectorAlcance, calibrar, guardar)
	f.entreAcciones = tema.Espacio(2)
	return f
}

func (p *Pantalla) franjaCalibrar() fyne.CanvasObject {
	cancelar := accionDeFranja(p.t("pdf.cancel"), "text", false, p.salirDeCalibracion)
	cancelar.PY = tema.Espacio(1)
	if !p.medir.calibLista {
		f := nuevaFranja("bg-subtle", "text", p.t("pdf.measure.calibrateHint"), p.anchoVentana, cancelar)
		f.entreAcciones = tema.Espacio(2)
		return f
	}
	aplicar := NuevaAccion(p.t("pdf.measure.applyScale"), p.aplicarCalibracion)
	aplicar.PX, aplicar.PY = tema.Espacio(3), tema.Espacio(1)
	aplicar.Fondo, aplicar.FondoEncima, aplicar.Tinta = "primary", "primary-hover", "on-primary"
	actualizarAplicar := func() {
		aplicar.Inerte = p.Trabajando || alturaEscrita(p.medir.calibLargo) == 0
	}
	actualizarAplicar()

	campo := ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Tactil: true,
	})
	campo.Ancho = tema.Espacio(20)
	campo.Rotulo = p.t("pdf.measure.knownLength")
	campo.PonerTexto(p.medir.calibLargo)
	campo.AlCambiar(func(s string) {
		p.medir.calibLargo = s
		actualizarAplicar()
		aplicar.Refresh()
	})
	campo.AlTeclear = func(e *fyne.KeyEvent) bool {
		switch e.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			if !aplicar.Inerte {
				p.aplicarCalibracion()
			}
			return true
		case fyne.KeyEscape:
			p.salirDeCalibracion()
			return true
		default:
			return false
		}
	}
	p.medir.campoCalib = campo

	idxUnidad := max(slices.Index(unidadesCalibrar, cmp.Or(p.medir.calibUnidad, "m")), 0)
	selUnidad := ui.NuevoSelectorDeFranja(p.t("pdf.measure.unit"), unidadesCalibrar, idxUnidad, func(i int) {
		p.medir.calibUnidad = unidadesCalibrar[i]
	})
	grupoLargo := container.New(filaCentrada{hueco: tema.Espacio(1.5)},
		ui.NuevoRotulo(campo.Rotulo, tema.TextoXS, ui.Normal, "text-muted"),
		campo,
		selUnidad,
	)
	f := nuevaFranja("bg-subtle", "text", p.t("pdf.measure.calibrate"), p.anchoVentana, grupoLargo, aplicar, cancelar)
	f.entreAcciones = tema.Espacio(2)
	return f
}

// controlesDeMedida añade el botón de calibrar escala al grupo «Medir» de la cinta cuando hay pantalla.
func (b *Barra) controlesDeMedida() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	rotulo := b.t("pdf.measure.calibrate")
	pista := rotulo
	bloqueada := !b.PuedeAnotar
	if bloqueada {
		pista = b.t("pdf.blocked.annotate")
	}
	bot := botonBarra(iconos.Ninguno, rotulo, ui.LadoIconoLG, iconos.TallaSM, p.iniciarCalibracion)
	bot.Glifo = glifoPropio(Calibrar)
	bot.FondoPulsado = "selected"
	bot.Pulsado = b.Herramienta == Calibrar
	bot.Inerte = bloqueada || b.Trabajando
	return []fyne.CanvasObject{b.pista(bot, pista)}
}
