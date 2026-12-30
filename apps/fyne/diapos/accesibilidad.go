// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"image/color"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// El comprobador de accesibilidad de Diapos: `slides/accesibilidad.ts` y el panel, con los mismos
// casos (`test/vectores/diapos-accesibilidad.json`). Lo de dentro de un texto —contraste, tablas,
// enlaces— lo mira el de Docus (`rico`); aquí va lo que es de una diapositiva.

// tipoDeAviso es lo que se puede mejorar, con el nombre de la web.
type tipoDeAviso string

const (
	avisoSinTitulo      tipoDeAviso = "sinTitulo"
	avisoTituloRepetido tipoDeAviso = "tituloRepetido"
	avisoSinAlternativa tipoDeAviso = "sinAlternativa"
	avisoOrden          tipoDeAviso = "ordenDeLectura"
	avisoContraste      tipoDeAviso = "contraste"
	avisoTextoPequeno   tipoDeAviso = "textoPequeno"
	avisoTabla          tipoDeAviso = "tablaSinCabecera"
	avisoEnlace         tipoDeAviso = "enlaceSinTexto"
	avisoSubtitulos     tipoDeAviso = "sinSubtitulos"
)

// clavesDeAviso son las del título de cada tipo, en el orden en que se enseñan.
var clavesDeAviso = []struct {
	tipo  tipoDeAviso
	clave string
}{
	{avisoSinTitulo, "slides.access.noTitle"},
	{avisoTituloRepetido, "slides.access.sameTitle"},
	{avisoSinAlternativa, "slides.access.alt"},
	{avisoOrden, "slides.access.order"},
	{avisoTabla, "accessibility.table"},
	{avisoEnlace, "accessibility.link"},
	{avisoContraste, "accessibility.contrast"},
	{avisoTextoPequeno, "slides.access.small"},
	{avisoSubtitulos, "slides.access.captions"},
}

// aviso es una fila del comprobador: de qué diapositiva y, si es de una de sus cajas, cuál; el
// texto con que se reconoce y si se arregla con un clic. Con Patron es del patrón (Diapo vacío) o de
// la disposición Diapo, que se revisan una vez y no en cada diapositiva que los lleva.
type aviso struct {
	Tipo    tipoDeAviso `json:"tipo"`
	Diapo   string      `json:"diapo"`
	Caja    string      `json:"caja,omitempty"`
	Patron  bool        `json:"patron,omitempty"`
	Texto   string      `json:"texto"`
	Arreglo bool        `json:"arreglo"`
}

const (
	// tallaMinima: por debajo de 12 puntos no se lee proyectado (1 px del escenario es 1 pt).
	tallaMinima  = 12
	tallaDeSerie = 20
	// roce es lo que se toleran dos cajas que se tocan, en % del lienzo.
	roce = 1.0
	// parteQueMolesta: un texto molesta si no se lee sobre esta parte de lo que tiene detrás.
	parteQueMolesta = 0.25
)

var (
	reTalla        = regexp.MustCompile(`(?i)(font-size\s*:\s*)([\d.]+)(px|pt)`)
	reParrafo      = regexp.MustCompile(`(?i)^\s*<p[\s>]`)
	rePrimerP      = regexp.MustCompile(`(?is)^\s*<p(\s[^>]*)?>(.*?)</p>`)
	reCierreTitulo = regexp.MustCompile(`(?i)</h[1-6]>`)
	reColaTitulo   = regexp.MustCompile(`(?i)(?:</[^>]*>|<br[^>]*>|\s)+$`)
	rePrimeraFila  = regexp.MustCompile(`(?is)<table\b.*?</tr>`)
	reCelda        = regexp.MustCompile(`(?i)<(/?)td\b`)
	reColor        = regexp.MustCompile(`(?i)([;"'\s])color\s*:\s*([^;"']+)`)
	reColores      = regexp.MustCompile(`(?i)([;"'\s])(?:background-color|background|color)\s*:\s*[^;"']+;?`)
	reSinEstilo    = regexp.MustCompile(`(?i)\sstyle="\s*"`)
)

func muestraDeAviso(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}

func primerBloque(html string) string { return textoPlano(reFinDeBloque.Split(html, 2)[0]) }

// cajaDelTitulo es el índice de la que titula la diapositiva: la primera que empieza por un
// encabezado con texto; -1 si no hay.
func cajaDelTitulo(d Diapo) int {
	return slices.IndexFunc(d.Cajas, func(c Caja) bool {
		return seEscribe(c) && reEncabezado.MatchString(c.HTML) && primerBloque(c.HTML) != ""
	})
}

// candidataATitulo es la caja de la que hacer el título si no hay: la más alta que empieza por un
// párrafo; -1 si no hay.
func candidataATitulo(d Diapo) int {
	k := -1
	for i, c := range d.Cajas {
		if seEscribe(c) && reParrafo.MatchString(c.HTML) && primerBloque(c.HTML) != "" && (k < 0 || c.Y < d.Cajas[k].Y) {
			k = i
		}
	}
	return k
}

// seLee dice si se lee algo al llegar a ella.
func seLee(c Caja) bool {
	return seEscribe(c) && textoPlano(c.HTML) != "" || c.Tipo == "media" || conAlternativa(c) && !esAdorno(c)
}

func comunDe(a, la, b, lb float64) float64 { return min(a+la, b+lb) - max(a, b) }

func seTocan(a, b Caja) bool {
	return comunDe(a.X, a.W, b.X, b.W) > roce && comunDe(a.Y, a.H, b.Y, b.H) > roce
}

// vaAntes dice si `b` debería leerse antes que `a`: está entera encima o, si son dos textos, en la
// misma fila a su izquierda.
func vaAntes(b, a Caja) bool {
	if !seLee(a) || !seLee(b) {
		return false
	}
	if b.Y+b.H <= a.Y+roce && comunDe(a.X, a.W, b.X, b.W) > roce {
		return true
	}
	return seEscribe(a) && seEscribe(b) && b.X+b.W <= a.X+roce && comunDe(a.Y, a.H, b.Y, b.H) > min(a.H, b.H)/2
}

// tarde es la primera caja que se lee después de algo que tiene debajo, o -1; el título puede ir el
// primero esté donde esté.
func tarde(d Diapo) int {
	titulo := cajaDelTitulo(d)
	for j, b := range d.Cajas {
		for i, a := range d.Cajas[:j] {
			if i != titulo && vaAntes(b, a) {
				return j
			}
		}
	}
	return -1
}

// enOrden son las cajas en el orden en que se ven, sin cambiar cuál tapa a cuál; false si no se
// puede.
func enOrden(d Diapo) ([]Caja, bool) {
	titulo := cajaDelTitulo(d)
	quedan := make([]int, len(d.Cajas))
	for i := range quedan {
		quedan[i] = i
	}
	out := make([]Caja, 0, len(d.Cajas))
	libre := func(i int) bool { // ninguna de las que quedan tiene que salir antes
		a := d.Cajas[i]
		return !slices.ContainsFunc(quedan, func(j int) bool {
			b := d.Cajas[j]
			switch {
			case i == j:
				return false
			case j < i && seTocan(a, b):
				return true
			}
			return i != titulo && (i > j || !seTocan(a, b)) && vaAntes(b, a)
		})
	}
	for len(quedan) > 0 {
		k := slices.IndexFunc(quedan, libre)
		if k < 0 {
			return nil, false
		}
		out = append(out, d.Cajas[quedan[k]])
		quedan = slices.Delete(quedan, k, k+1)
	}
	return out, true
}

// debajoDe es lo que tienen debajo las cajas de `i`: una diapositiva, IndicePatron o una disposición.
func (m *Modelo) debajoDe(i int) []Caja {
	d := m.disenoEn(i)
	if d == nil && !m.valida(i) {
		return nil
	}
	var debajo []Caja
	if d == nil {
		if cierto(m.Diapos[i].SinPatron) {
			return nil
		}
		if d = m.disenoDe(i); d != nil {
			debajo = slices.Clone(d.Decor)
		}
	}
	if d == nil || !d.SinPatron {
		debajo = append(slices.Clone(m.cajasDelPatron()), debajo...)
	}
	return debajo
}

// fondosDe es lo que hay detrás del texto de la caja `k` de `cajas`, en el sitio `i`; nada si no se
// sabe.
func (m *Modelo) fondosDe(i int, cajas, debajo []Caja, k int) []parteDeFondo {
	f := fondoDeDiapo{color: m.Visuales(max(i, -1)).Fondo}
	if m.valida(i) {
		f.imagen = FondoImagen(m.Diapos[i])
	}
	return coloresDetras(cajas[k], slices.Concat(debajo, cajas[:k]), f, anchoEscenario/float64(m.Proporcion()), pixelesDe)
}

// noSeLee es la parte de lo que tiene detrás sobre la que no se lee, y el primer texto que no.
func noSeLee(html string, tinta color.NRGBA, fondos []parteDeFondo) (parte float64, texto string) {
	for _, f := range fondos {
		hs := delTexto(html, tinta, &f.color)
		if k := slices.IndexFunc(hs, func(h rico.Hallazgo) bool { return h.Tipo == rico.Contraste }); k >= 0 {
			parte += f.parte
			texto = cmp.Or(texto, hs[k].Texto)
		}
	}
	return parte, texto
}

// delTexto es lo que el comprobador de Docus ve en el texto de una caja, con su tinta y su fondo; sin
// él, no se mira el contraste.
func delTexto(html string, tinta color.NRGBA, fondo *color.NRGBA) []rico.Hallazgo {
	detras := papel
	if fondo != nil {
		detras = *fondo
	}
	// Los tamaños en puntos, que es lo que son: Docus toma el px por 0,75 pt.
	puntos := reTalla.ReplaceAllString(html, "${1}${2}pt")
	hs := rico.Parse(`<div style="font-size:` + strconv.Itoa(tallaDeSerie) + `pt;color:` + hexDe(tinta) +
		`;background-color:` + hexDe(detras) + `">` + puntos + `</div>`).RevisarAccesibilidad()
	return slices.DeleteFunc(hs, func(h rico.Hallazgo) bool {
		return h.Tipo != rico.TablaSinCabecera && h.Tipo != rico.EnlaceSinTexto && (h.Tipo != rico.Contraste || fondo == nil)
	})
}

func hayTextoPequeno(html string) bool {
	return slices.ContainsFunc(reTalla.FindAllStringSubmatch(html, -1), func(t []string) bool { return tallaPequena(t[2]) })
}

func tallaPequena(s string) bool {
	n, err := strconv.ParseFloat(s, 64)
	return err == nil && n < tallaMinima
}

// apuntador apunta un aviso de la caja `k` de su sitio, o de ninguna con -1.
type apuntador func(t tipoDeAviso, texto string, arreglo bool, k int)

// revisar es todo lo que se puede mejorar: lo del patrón y las disposiciones que se usan, y
// diapositiva a diapositiva.
func (m *Modelo) revisar() []aviso {
	var out []aviso
	en := func(i int, molde aviso) apuntador {
		cajas := m.cajas(i)
		return func(t tipoDeAviso, texto string, arreglo bool, k int) {
			a := molde
			a.Tipo, a.Texto, a.Arreglo = t, muestraDeAviso(texto), arreglo
			if k >= 0 {
				a.Caja = cajas[k].ID
			}
			out = append(out, a)
		}
	}
	for _, i := range m.patronesEnUso() {
		molde := aviso{Patron: true}
		if d := m.disenoEn(i); d != nil {
			molde.Diapo = d.ID
		}
		m.revisarCajas(i, en(i, molde))
	}
	delPatron := map[string]bool{}
	for _, a := range out {
		delPatron[a.Caja] = delPatron[a.Caja] || a.Tipo == avisoContraste
	}
	vistos := map[string]bool{}
	for i, d := range m.Diapos {
		apuntar := en(i, aviso{Diapo: d.ID})
		if k := cajaDelTitulo(d); k < 0 {
			texto := ""
			if k = candidataATitulo(d); k >= 0 {
				texto = primerBloque(d.Cajas[k].HTML)
			}
			apuntar(avisoSinTitulo, texto, k >= 0, k)
		} else {
			texto := primerBloque(d.Cajas[k].HTML)
			if vistos[strings.ToLower(texto)] {
				apuntar(avisoTituloRepetido, texto, true, k)
			}
			vistos[strings.ToLower(texto)] = true
		}
		if k := tarde(d); k >= 0 {
			_, ok := enOrden(d)
			apuntar(avisoOrden, cmp.Or(textoPlano(d.Cajas[k].HTML), AltDe(d.Cajas[k])), ok, k)
		}
		if texto, mal := m.patronQueNoSeLee(i, delPatron); mal {
			apuntar(avisoContraste, texto, false, -1)
		}
		m.revisarCajas(i, apuntar)
	}
	return out
}

// patronesEnUso son el patrón y las disposiciones que se ven en alguna diapositiva.
func (m *Modelo) patronesEnUso() []int {
	var out []int
	patron, usadas := false, map[string]bool{}
	for i, d := range m.Diapos {
		if !cierto(d.SinPatron) {
			usadas[d.Diseno] = true
			diseno := m.disenoDe(i)
			patron = patron || diseno == nil || !diseno.SinPatron
		}
	}
	if m.Patron == nil {
		return nil
	}
	if patron {
		out = append(out, IndicePatron)
	}
	for j, d := range m.Patron.Disenos {
		if d.ID != "" && usadas[d.ID] {
			out = append(out, IndiceDiseno(j))
		}
	}
	return out
}

// patronQueNoSeLee es el primer texto del patrón que se lee en las demás y no sobre el fondo propio
// de la diapositiva `i`. `yaDicho` son las cajas que tampoco se leen en el patrón.
func (m *Modelo) patronQueNoSeLee(i int, yaDicho map[string]bool) (string, bool) {
	d := m.Diapos[i]
	if (d.Fondo == "" || d.Fondo == "transparent") && FondoImagen(d) == "" {
		return "", false
	}
	cajas := m.debajoDe(i)
	for k, c := range cajas {
		if !seEscribe(c) || textoPlano(c.HTML) == "" || yaDicho[c.ID] {
			continue
		}
		if parte, texto := noSeLee(c.HTML, tintaDe(c, m.Visuales(i).Tinta), m.fondosDe(i, cajas, nil, k)); parte >= parteQueMolesta {
			return texto, true
		}
	}
	return "", false
}

// revisarCajas mira lo que es de cada caja, esté en una diapositiva, en el patrón o en una
// disposición.
func (m *Modelo) revisarCajas(i int, apuntar apuntador) {
	cajas, debajo := m.cajas(i), m.debajoDe(i)
	for k, c := range cajas {
		if conAlternativa(c) && !esAdorno(c) && AltDe(c) == "" {
			apuntar(avisoSinAlternativa, "", c.Tipo == "image", k)
		}
		if c.Tipo == "media" && c.TipoMedio != "audio" && !hayPistas(c.Pistas) {
			apuntar(avisoSubtitulos, "", false, k)
		}
		if !seEscribe(c) || textoPlano(c.HTML) == "" {
			continue
		}
		if hayTextoPequeno(c.HTML) {
			apuntar(avisoTextoPequeno, textoPlano(c.HTML), true, k)
		}
		tinta := tintaDe(c, m.Visuales(max(i, -1)).Tinta)
		visto := map[rico.TipoDeHallazgo]bool{} // un aviso de cada clase por caja
		for _, h := range delTexto(c.HTML, tinta, nil) {
			if !visto[h.Tipo] {
				apuntar(tipoDeAviso(h.Tipo), h.Texto, h.Tipo != rico.EnlaceSinTexto, k)
			}
			visto[h.Tipo] = true
		}
		if parte, texto := noSeLee(c.HTML, tinta, m.fondosDe(i, cajas, debajo, k)); parte >= parteQueMolesta {
			apuntar(avisoContraste, texto, true, k)
		}
	}
}

// hayPistas dice si lleva subtítulos que se puedan enseñar.
func hayPistas(ps []Pista) bool {
	return slices.ContainsFunc(ps, func(p Pista) bool {
		_, ok := model.LimpiarVTT(p.VTT)
		return ok && model.NormalizarIdioma(p.Idioma) != ""
	})
}

// legible es el texto de la caja con una tinta que se lee sobre lo que tiene detrás: primero solo
// cambia los colores que no llegan, después los quita todos y, si con ninguna se lee —una foto con
// claros y oscuros—, le pone detrás su propio color.
func legible(html string, tinta color.NRGBA, fondos []parteDeFondo) string {
	negro, blanco := color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	suma := func(f func(color.NRGBA) float64) (n float64) {
		for _, x := range fondos {
			n += float64(x.parte * f(x.color))
		}
		return n
	}
	falla := func(c color.NRGBA) float64 {
		return suma(func(p color.NRGBA) float64 {
			if rico.RazonDeContraste(c, p) < 4.5 {
				return 1
			}
			return 0
		})
	}
	contraste := func(c color.NRGBA) float64 {
		return suma(func(p color.NRGBA) float64 { return rico.RazonDeContraste(c, p) })
	}
	mejor, peor := "#000000", "#FFFFFF"
	if b, n := falla(blanco), falla(negro); b < n || b == n && contraste(blanco) > contraste(negro) {
		mejor, peor = peor, mejor
	}
	seVe := func(h string) bool { parte, _ := noSeLee(h, tinta, fondos); return parte < parteQueMolesta }
	retocado := reColor.ReplaceAllStringFunc(html, func(s string) string {
		t := reColor.FindStringSubmatch(s)
		if c, ok := rico.ColorEscrito(t[2]); ok && falla(c) >= parteQueMolesta {
			return t[1] + "color:" + mejor
		}
		return s
	})
	if seVe(retocado) {
		return retocado
	}
	sinColores := reSinEstilo.ReplaceAllString(reColores.ReplaceAllString(html, "$1"), "")
	if h := conEstilo(sinColores, "color:"+mejor); seVe(h) {
		return h
	}
	return conEstilo(sinColores, "color:"+mejor+";background-color:"+peor)
}

// conNumero es el texto con « (n)» al final de su primer encabezado.
func conNumero(html string, n int) string {
	f := reCierreTitulo.FindStringIndex(html)
	if f == nil {
		return html
	}
	fin := len(reColaTitulo.ReplaceAllString(html[:f[0]], ""))
	return html[:fin] + " (" + strconv.Itoa(n) + ")" + html[fin:]
}

// tituloLibre es el primer número con el que el título ya no se repite.
func (m *Modelo) tituloLibre(base string) int {
	usados := map[string]bool{}
	for _, d := range m.Diapos {
		if k := cajaDelTitulo(d); k >= 0 {
			usados[strings.ToLower(primerBloque(d.Cajas[k].HTML))] = true
		}
	}
	n := 2
	for usados[strings.ToLower(base+" ("+strconv.Itoa(n)+")")] {
		n++
	}
	return n
}

// sitioDeAviso es el índice de dónde está: una diapositiva, IndicePatron o el de su disposición.
func (m *Modelo) sitioDeAviso(a aviso) (int, bool) {
	if !a.Patron {
		i := m.indiceDe(a.Diapo)
		return i, i >= 0
	}
	if a.Diapo == "" {
		return IndicePatron, m.Patron != nil
	}
	j := m.indiceDiseno(a.Diapo)
	return IndiceDiseno(j), j >= 0
}

// corregir arregla el aviso; false si ya no está o no tiene arreglo.
func (m *Modelo) corregir(a aviso) bool {
	i, ok := m.sitioDeAviso(a)
	if !ok || !a.Arreglo {
		return false
	}
	if a.Tipo == avisoOrden {
		cajas, ok := enOrden(m.Diapos[i])
		if ok {
			m.Diapos[i].Cajas = cajas
		}
		return ok
	}
	c := m.caja(i, a.Caja)
	if c == nil {
		return false
	}
	switch a.Tipo {
	case avisoSinAlternativa:
		c.Alt, c.Decorativa = "", puntero(true)
	case avisoSinTitulo:
		if t := rePrimerP.FindStringSubmatchIndex(c.HTML); t != nil {
			atributos := ""
			if t[2] >= 0 {
				atributos = c.HTML[t[2]:t[3]]
			}
			c.HTML = "<h1" + atributos + ">" + conEstilo(c.HTML[t[4]:t[5]], "font-size:"+strconv.Itoa(tallaDeSerie)+"px") + "</h1>" + c.HTML[t[1]:]
		}
	case avisoTituloRepetido:
		c.HTML = conNumero(c.HTML, m.tituloLibre(primerBloque(c.HTML)))
	case avisoTextoPequeno:
		c.HTML = reTalla.ReplaceAllStringFunc(c.HTML, func(s string) string {
			if t := reTalla.FindStringSubmatch(s); tallaPequena(t[2]) {
				return t[1] + strconv.Itoa(tallaMinima) + "px"
			}
			return s
		})
	case avisoTabla:
		c.HTML = rePrimeraFila.ReplaceAllStringFunc(c.HTML, func(s string) string { return reCelda.ReplaceAllString(s, "<${1}th") })
	case avisoContraste:
		cajas := m.cajas(i)
		k := slices.IndexFunc(cajas, func(x Caja) bool { return x.ID == a.Caja })
		fondos := m.fondosDe(i, cajas, m.debajoDe(i), k)
		if len(fondos) == 0 {
			return false
		}
		c.HTML = legible(c.HTML, tintaDe(*c, m.Visuales(max(i, -1)).Tinta), fondos)
	default:
		return false
	}
	return true
}

// ---- el panel ----

// PanelAccesibilidad es `AccesibilidadPanel.tsx` con una presentación: cada aviso lleva a su sitio
// y, si se puede, se corrige con un clic. Se rehace con cada cambio, como el resto del cromo.
func (e *Editor) PanelAccesibilidad() fyne.CanvasObject {
	claves := make([]string, len(clavesDeAviso))
	clave := map[tipoDeAviso]string{}
	for i, c := range clavesDeAviso {
		claves[i], clave[c.tipo] = c.clave, c.clave
	}
	avisos := e.m.revisar()
	filas := make([]docus.FilaDeAccesibilidad, len(avisos))
	for i, a := range avisos {
		n, _ := e.m.sitioDeAviso(a)
		nombre, que := e.rotuloDiapo(n+1), a.Texto
		if d := e.m.disenoEn(n); d != nil {
			nombre = e.ctx.Traducir("slides.layout.newName", i18n.Vars{"n": d.Nombre})
		} else if a.Patron {
			nombre = e.t("slides.master.aria")
		}
		if c := e.m.caja(n, a.Caja); que == "" && c != nil {
			que = e.rotuloCaja(*c)
		}
		if que != "" {
			nombre += ": " + que
		}
		filas[i] = docus.FilaDeAccesibilidad{Clave: clave[a.Tipo], Texto: nombre, Ir: func() { e.irAAviso(a) }}
		if a.Arreglo && !e.ctx.SoloLectura {
			hacer := "accessibility.fix"
			if a.Tipo == avisoSinAlternativa {
				hacer = "pdf.access.decorative"
			}
			filas[i].Rotulo, filas[i].Corregir = e.t(hacer)+" ("+nombre+")", func() { e.corregirAviso(a) }
		}
	}
	o, arreglos := docus.ListaDeAccesibilidad(e.ctx.Traducir, claves, filas)
	e.arreglos = arreglos
	return o
}

// irADiapo lleva a la diapositiva de ese id; falso si ya no está.
func (e *Editor) irADiapo(id string) bool {
	i := e.m.indiceDe(id)
	if i < 0 {
		return false
	}
	e.dejarVer()
	e.CerrarPatron()
	e.Elegir(i)
	return true
}

// dejarVer quita el panel en un teléfono, donde ocupa la pantalla entera.
func (e *Editor) dejarVer() {
	if e.estrecho() {
		e.ctx.Panel = editor.SinPanel
		e.ctx.Refrescar()
	}
}

// irAAviso lleva a la diapositiva y a la caja, y deja el foco donde se arregla a mano.
func (e *Editor) irAAviso(a aviso) {
	if a.Patron {
		if _, ok := e.m.sitioDeAviso(a); !ok {
			return
		}
		e.dejarVer()
		e.EditarDiseno(a.Diapo)
	} else if !e.irADiapo(a.Diapo) {
		return
	}
	e.SeleccionarSolo(a.Caja)
	abrir := func(p string) {
		if e.abajo != p {
			e.alternarAbajo(p)
		}
	}
	if a.Tipo == avisoSubtitulos {
		abrir(abajoSubtitulos)
	}
	if a.Tipo == avisoSinAlternativa { // el campo está en la mini-barra o, en un teléfono, en el panel del objeto
		campo := e.alt.entrada
		if e.estrecho() {
			abrir(abajoObjeto)
			campo = e.alt.enPanel
		}
		if c := fyne.CurrentApp().Driver().CanvasForObject(campo); c != nil {
			c.Focus(campo)
		}
	}
}

// corregirAviso lo arregla y deja el foco en el arreglo siguiente.
func (e *Editor) corregirAviso(a aviso) {
	n := slices.IndexFunc(e.arreglos, func(b *editor.BotonPanel) bool { return b.Enfocado() })
	e.TerminarEscritura()
	e.cambiar(func() { e.m.corregir(a) }, true)
	if n < 0 || len(e.arreglos) == 0 {
		return
	}
	b := e.arreglos[min(n, len(e.arreglos)-1)]
	if c := fyne.CurrentApp().Driver().CanvasForObject(b); c != nil {
		c.Focus(b)
	}
}
