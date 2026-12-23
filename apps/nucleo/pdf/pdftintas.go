// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"
)

/*
La página en tintas: cuánto pone cada plancha en cada punto, con la sobreimpresión hecha.

La pinta el mismo intérprete que la pantalla, en tandas de tres tintas: el rojo, el verde y el
azul del mapa de bits llevan lo que le FALTA a cada una para ser llena, así que el papel sigue
siendo blanco y los recortes, las opacidades y los modos de fusión valen tal cual. Cambian tres
cosas: a qué se convierte un color (rgb), qué planchas deja como estaban al sobreimprimir
(dejaVer) y cómo se funde lo que no es cian, magenta y amarillo (fusionDe).

Dos sitios donde una imprenta puede hacer otra cosa: se funde siempre en tintas, aunque el
grupo diga que es RGB, y un ICC en cuatro tintas va con sus números, sin pasar por su perfil.
*/

// maxTintasDirectas son las que tienen plancha propia; las que pasen de ahí van con el color en
// cuatricromía que ellas mismas dicen.
const maxTintasDirectas = 24

// Las cuatro primeras planchas son las de tintasDeCuatricromia, y las directas van detrás.
const (
	planchaNegra     = 3
	primeraDirecta   = 4
	sinPlancha       = -1
	todasLasPlanchas = -2
)

// pasadaDeTintas es una tanda: qué plancha va en cada canal del mapa.
type pasadaDeTintas struct {
	canal         [3]int
	sobreimprimir bool
	reg           *registroDeTintas

	// Los espacios de los operadores de siempre, ya hechos.
	gris, deRGB, deCMYK *espacioColor
}

// registroDeTintas es lo que comparten las tandas de una página.
type registroDeTintas struct {
	directas []tintaDirecta
	sitio    map[string]int
	prensa   *prensa
}

type tintaDirecta struct {
	nombre string
	// pasos es de qué color se ve, desde nada hasta llena.
	pasos [pasosDeTinta][3]byte
}

// pasosDeTinta son las muestras de su color: hay tintas que no van derechas a él.
const pasosDeTinta = 17

func (g *registroDeTintas) pasada(sobreimprimir bool, canal ...int) *pasadaDeTintas {
	p := &pasadaDeTintas{canal: [3]int{sinPlancha, sinPlancha, sinPlancha}, sobreimprimir: sobreimprimir, reg: g}
	copy(p.canal[:], canal)
	for de, a := range map[*espacioColor]**espacioColor{espacioGris: &p.gris, espacioRGB: &p.deRGB, espacioCMYK: &p.deCMYK} {
		ec := *de
		ec.pasada = p
		*a = &ec
	}
	return p
}

// enTintas prepara un espacio de color para la tanda; al pintar para la pantalla lo deja como está.
func (l *lienzo) enTintas(ec *espacioColor) *espacioColor {
	p := l.tintas
	switch {
	case p == nil || ec == nil || ec.pasada != nil:
		return ec
	case ec == espacioGris:
		return p.gris
	case ec == espacioRGB:
		return p.deRGB
	case ec == espacioCMYK:
		return p.deCMYK
	}
	suyo := *ec
	suyo.pasada = p
	if ec.base != nil && (ec.clase == "Indexed" || ec.clase == "Pattern") {
		suyo.base = l.enTintas(ec.base)
		suyo.planchas = suyo.base.planchas
	} else {
		suyo.planchas = p.reg.planchasDe(ec)
	}
	return &suyo
}

// planchasDe dice a qué plancha va cada componente de una tinta plana, o nil si el color no va
// por tintas o alguna no tiene sitio: entonces cuenta su color de reserva.
func (g *registroDeTintas) planchasDe(ec *espacioColor) []int {
	if ec.clase != "Sep" || len(ec.tintas) == 0 {
		return nil
	}
	out := make([]int, len(ec.tintas))
	for i, n := range ec.tintas {
		switch n {
		case "":
			return nil
		case ningunaTinta:
			out[i] = sinPlancha
			continue
		case todasLasTintas:
			out[i] = todasLasPlanchas
			continue
		}
		if k := slices.Index(tintasDeCuatricromia, n); k >= 0 {
			out[i] = k
			continue
		}
		k, hay := g.sitio[n]
		if !hay {
			if len(g.directas) >= maxTintasDirectas {
				return nil
			}
			k = primeraDirecta + len(g.directas)
			g.sitio[n] = k
			g.directas = append(g.directas, tintaDirecta{nombre: n, pasos: ec.pasosDe(i)})
		}
		out[i] = k
	}
	return out
}

// pasosDe son los colores de pantalla de la tinta i sola, de nada a llena.
func (ec *espacioColor) pasosDe(i int) (out [pasosDeTinta][3]byte) {
	c := make([]float64, len(ec.tintas))
	for k := range out {
		c[i] = float64(k) / (pasosDeTinta - 1)
		r, g, b := ec.rgb(c)
		out[k] = [3]byte{r, g, b}
	}
	return out
}

// liso quita la paleta: el espacio de base y los componentes de ese color.
func (ec *espacioColor) liso(c []float64) (*espacioColor, []float64) {
	if ec.clase != "Indexed" {
		return ec, c
	}
	base := ec.base
	comp := ec.deLaPaleta(int(valorEn(c, 0) + 0.5))
	if comp == nil { // más allá de la paleta: el negro de siempre
		return espacioGris, []float64{0}
	}
	return base, comp
}

// cuanto es lo que ese color pone en cada plancha de la tanda, de 0 a 1.
func (p *pasadaDeTintas) cuanto(ec *espacioColor, c []float64) (v [3]float64) {
	ec, c = ec.liso(c)
	if ec.planchas != nil {
		for k, tinta := range p.canal {
			for i, suya := range ec.planchas {
				if tinta != sinPlancha && (suya == tinta || suya == todasLasPlanchas) {
					v[k] = max(v[k], acotar01(valorEn(c, i)))
				}
			}
		}
		return v
	}
	cuatro := p.reg.enCuatro(ec, c)
	for k, tinta := range p.canal {
		if tinta >= 0 && tinta < primeraDirecta {
			v[k] = acotar01(cuatro[tinta])
		}
	}
	return v
}

// enCuatro pasa un color a cian, magenta, amarillo y negro.
func (g *registroDeTintas) enCuatro(ec *espacioColor, c []float64) [4]float64 {
	switch {
	case ec.clase == "CMYK", ec.clase == "ICC" && ec.n == 4:
		return [4]float64{valorEn(c, 0), valorEn(c, 1), valorEn(c, 2), valorEn(c, 3)}
	case ec.clase == "Sep" && ec.fn == nil:
		return [4]float64{planchaNegra: valorEn(c, 0)}
	case ec.clase == "Sep":
		return g.enCuatro(ec.base.liso(ec.fn.evaluarVarias(c)))
	case ec.clase == "Lab":
		return g.prensa.deLab([3]float64{valorEn(c, 0), valorEn(c, 1), valorEn(c, 2)})
	case ec.n == 1: // gris de pantalla o calibrado: sin color, solo negro
		return [4]float64{planchaNegra: 1 - valorEn(c, 0)}
	}
	r, v, a := ec.rgbDePantalla(c)
	return g.prensa.deRGB(float64(r)/255, float64(v)/255, float64(a)/255)
}

func (p *pasadaDeTintas) rgb(ec *espacioColor, c []float64) (byte, byte, byte) {
	v := p.cuanto(ec, c)
	return byteDe(1 - v[0]), byteDe(1 - v[1]), byteDe(1 - v[2])
}

func (p *pasadaDeTintas) css(ec *espacioColor, c []float64) string {
	v := p.cuanto(ec, c)
	return cssRGB(1-v[0], 1-v[1], 1-v[2])
}

// estadoNuevo es estadoInicial con el negro de la tanda, si se pinta en tintas.
func (l *lienzo) estadoNuevo(ctm matriz) estadoG {
	est := estadoInicial(ctm)
	if p := l.tintas; p != nil {
		est.csRelleno, est.csTrazo = p.gris, p.gris
		est.relleno = p.gris.css([]float64{0})
		est.trazo = est.relleno
	}
	return est
}

// grisDeAviso es el del recuadro que se pone donde había una imagen que no se puede leer.
func (l *lienzo) grisDeAviso() color.NRGBA {
	const claro = 0xe5
	r, g, b := l.enTintas(espacioGris).rgb([]float64{float64(claro) / 255})
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

// paraPantalla ejecuta f pintando como siempre: la luminosidad de una máscara suave se mide en
// el color que se ve, no en el de las planchas.
func (l *lienzo) paraPantalla(f func()) {
	if l.tintas == nil {
		f()
		return
	}
	tintas, hechas, pixeles, degradados, tr := l.tintas, l.imagenesHechas, l.pixelesGuardados, l.degradados, l.transferencias
	l.tintas, l.r.tintas, l.imagenesHechas, l.pixelesGuardados, l.degradados, l.transferencias = nil, nil, nil, 0, nil, nil
	defer func() {
		l.tintas, l.r.tintas, l.imagenesHechas, l.pixelesGuardados, l.degradados, l.transferencias = tintas, tintas, hechas, pixeles, degradados, tr
	}()
	f()
}

// planchasLibres son los canales que un color deja como estaban.
type planchasLibres [3]bool

var (
	ningunaLibre = planchasLibres{}
	todasLibres  = planchasLibres{true, true, true}
)

// dejaVer dice qué planchas no toca lo que se rellena (o se traza) con el color de ahora. Sin
// sobreimpresión un color las toca todas: donde no pone tinta, deja el papel.
func (e *ejecucion) dejaVer(trazo bool) planchasLibres {
	p := e.l.tintas
	if p == nil {
		return ningunaLibre
	}
	sobre, ec, css, pat := e.estado.sobreRelleno, e.estado.csRelleno, e.estado.relleno, e.estado.patRelleno
	if trazo {
		sobre, ec, css, pat = e.estado.sobreTrazo, e.estado.csTrazo, e.estado.trazo, e.estado.patTrazo
	}
	if pat != nil {
		if pat.ec == nil {
			return ningunaLibre // un mosaico de colores: cada cosa que pinta lleva los suyos
		}
		ec, css = pat.ec, pat.colorBase
	}
	return p.libres(ec, css, sobre, e.estado.modoOPM)
}

// libres aplica la tabla del §11.7.4.3. css es el color ya hecho, o "" si no es uno solo.
func (p *pasadaDeTintas) libres(ec *espacioColor, css string, sobre bool, opm int64) (d planchasLibres) {
	if ec == nil {
		return d
	}
	suyas := ec.planchas
	if suyas != nil && !slices.ContainsFunc(suyas, func(t int) bool { return t != sinPlancha }) {
		return todasLibres // /None: no pinta nada, ni quita lo de debajo
	}
	if !sobre || !p.sobreimprimir {
		return d
	}
	for k, tinta := range p.canal {
		switch {
		case tinta == sinPlancha:
			d[k] = true
		case suyas != nil:
			d[k] = !slices.Contains(suyas, tinta) && !slices.Contains(suyas, todasLasPlanchas)
		case tinta >= primeraDirecta:
			d[k] = true
		case ec.clase == "CMYK" && opm == 1 && len(css) == 7:
			// Con /OPM 1, un cero en DeviceCMYK a las claras no toca su plancha.
			d[k] = css[1+2*k:3+2*k] == "ff"
		}
	}
	return d
}

// aplicarSobreimpresion lee /OP, /op y /OPM: sin /op, /OP vale también para el relleno.
func (e *ejecucion) aplicarSobreimpresion(egs pdfDict) {
	trazo, hayTrazo := e.l.d.resolver(egs["OP"]).(bool)
	relleno, hayRelleno := e.l.d.resolver(egs["op"]).(bool)
	if hayTrazo {
		e.estado.sobreTrazo = trazo
	}
	if hayTrazo || hayRelleno {
		e.estado.sobreRelleno = relleno || !hayRelleno && trazo
	}
	if v, ok := comoEntero(e.l.d.resolver(egs["OPM"])); ok {
		e.estado.modoOPM = v
	}
}

// fusion es cómo se junta el color de una capa con el de debajo.
type fusion struct {
	modo        string
	separable   func(cb, cs float64) float64
	noSeparable bool
	// propia es la de un canal que no va como los demás, o nil.
	propia [3]func(cb, cs float64) float64
	alguna bool
}

func laDeDebajo(cb, _ float64) float64 { return cb }
func laDeEncima(_, cs float64) float64 { return cs }

// fusionDe prepara un modo, dejando como estaban las planchas libres. Los modos de tono,
// saturación y luminosidad solo entienden de cian, magenta y amarillo: el negro se queda con el
// de debajo, o con el de encima en «luminosity», y una tinta directa se pinta encima sin más,
// también en los que no respetan el blanco (§11.7.4.2).
func (r *rasterizador) fusionDe(modo string, libres planchasLibres) *fusion {
	f := &fusion{modo: modo, separable: funcionDeMezcla(modo)}
	f.noSeparable = f.separable == nil && mezclaNoSeparable(modo)
	poner := func(k int, g func(cb, cs float64) float64) { f.propia[k], f.alguna = g, true }
	if r.tintas != nil && (f.noSeparable || modo == "difference" || modo == "exclusion") {
		for k, tinta := range r.tintas.canal {
			switch {
			case tinta >= primeraDirecta, tinta == planchaNegra && modo == "luminosity":
				poner(k, laDeEncima)
			case tinta == planchaNegra && f.noSeparable:
				poner(k, laDeDebajo)
			}
		}
	}
	for k, libre := range libres {
		if libre {
			poner(k, laDeDebajo)
		}
	}
	return f
}

// normal dice si pone el color de encima tal cual, que es lo de casi siempre.
func (f *fusion) normal() bool { return f.separable == nil && !f.noSeparable && !f.alguna }

func (f *fusion) mezclar(cb, cs [3]float64) [3]float64 {
	out := cs
	switch {
	case f.separable != nil:
		for k := range 3 {
			out[k] = f.separable(cb[k], cs[k])
		}
	case f.noSeparable:
		out = mezclaNoSeparada(f.modo, cb, cs)
	}
	if f.alguna {
		for k, g := range f.propia {
			if g != nil {
				out[k] = g(cb[k], cs[k])
			}
		}
	}
	return out
}

// sobreimprimiendo pinta f dejando como estaban las planchas libres.
func (r *rasterizador) sobreimprimiendo(libres planchasLibres, f func()) {
	switch {
	case libres == todasLibres:
	case libres == ningunaLibre || !r.puedeAbrirCapa():
		f()
	default:
		r.abrirCapa(false)
		f()
		r.cerrarCapaCon(r.fusionDe("", libres), 1, nil)
	}
}

// OpcionesDeTintas dice cómo se separa una página.
type OpcionesDeTintas struct {
	Escala float64
	// Perfil es el ICC de la imprenta, y si no lo hay, Condicion, como en OpcionesDePDFX.
	Perfil    []byte
	Condicion string
	// SinSobreimprimir enseña qué pasa si la imprenta no la hace.
	SinSobreimprimir bool
	Ver              QueSeImprime
}

// PlanchaDeTinta es lo que pone una tinta en la página.
type PlanchaDeTinta struct {
	Nombre  string
	Directa bool
	// Pasos es de qué color se ve sola en el papel, desde nada hasta llena.
	Pasos [][3]byte
	// Puntos es cuánta hay en cada punto, de 0 a 255, fila a fila desde arriba.
	Puntos []byte
}

// PaginaEnTintas es una página separada en planchas.
type PaginaEnTintas struct {
	Ancho, Alto int
	Planchas    []PlanchaDeTinta // las cuatro de siempre y, detrás, las directas de la página
	// Papel es el color de pantalla de cada mezcla de las cuatro primeras: LadoDePapel⁴ muestras
	// de tres bytes, con el índice ((c·lado + m)·lado + y)·lado + k.
	Papel []byte
	// Tope es la tinta que aguanta ese papel, en tanto por ciento.
	Tope float64
}

// LadoDePapel son las muestras por tinta de PaginaEnTintas.Papel.
const LadoDePapel = 9

// maxPuntosEnTintas acota la página: cada plancha viaja entera.
const maxPuntosEnTintas = 4 << 20

// SepararTintasPDF pinta la página i (desde 0) en tintas.
func SepararTintasPDF(d *PDFDoc, i int, o OpcionesDeTintas) (*PaginaEnTintas, error) {
	prensa, tope, err := d.prensaPara(o.Perfil, o.Condicion)
	if err != nil {
		return nil, err
	}
	p, err := d.Pagina(i)
	if err != nil {
		return nil, err
	}
	escala := escalaQueCabe(p.Ancho, p.Alto, cmp.Or(max(o.Escala, 0), 1))
	if puntos := p.Ancho * p.Alto * escala * escala; puntos > maxPuntosEnTintas {
		escala *= math.Sqrt(maxPuntosEnTintas / puntos)
	}
	reg := &registroDeTintas{sitio: map[string]int{}, prensa: prensa}
	out := &PaginaEnTintas{Papel: prensa.papel(), Tope: tope}
	for _, n := range tintasDeCuatricromia {
		out.Planchas = append(out.Planchas, PlanchaDeTinta{Nombre: n})
	}
	for k := range out.Planchas {
		out.Planchas[k].Pasos = pasosDeCuatricromia(out.Papel, k)
	}
	comun := OpcionesRender{Escala: escala, Ver: o.Ver, fuentes: map[string]*fuentePDF{}, mascaras: map[claveMascara]mascaraGuardada{}}
	// Las tintas directas se apuntan según salen, y la primera tanda ya lee todos los colores.
	for n := 0; n < primeraDirecta+len(reg.directas); n += 3 {
		canal := []int{n, n + 1, n + 2}
		if sobran := n + 3 - primeraDirecta - len(reg.directas); n > 0 && sobran > 0 {
			canal = canal[:3-sobran]
		}
		comun.tintas = reg.pasada(!o.SinSobreimprimir, canal...)
		img, err := d.RenderizarPaginaRGBA(i, comun)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			out.Ancho, out.Alto = img.Rect.Dx(), img.Rect.Dy()
		}
		for _, t := range reg.directas[len(out.Planchas)-primeraDirecta:] {
			out.Planchas = append(out.Planchas, PlanchaDeTinta{Nombre: t.nombre, Directa: true, Pasos: t.pasos[:]})
		}
		for k, tinta := range canal {
			puntos := make([]byte, out.Ancho*out.Alto)
			for q := range puntos {
				puntos[q] = 255 - img.Pix[4*q+k]
			}
			out.Planchas[tinta].Puntos = puntos
		}
	}
	return out, nil
}

// pasosDeCuatricromia son los de una de las cuatro, sacados del papel.
func pasosDeCuatricromia(papel []byte, k int) [][3]byte {
	out := make([][3]byte, pasosDeTinta)
	for n := range out {
		var c [4]float64
		c[k] = float64(n) / (pasosDeTinta - 1)
		r, g, b := interpolarRejilla4(papel, LadoDePapel, c[0], c[1], c[2], c[3])
		out[n] = [3]byte{byteDe(r), byteDe(g), byteDe(b)}
	}
	return out
}

// colorDirecto es el de un operador que nombra a la vez el espacio y el color: g, rg y k, y los
// del trazo.
func (e *ejecucion) colorDirecto(trazo bool, ec *espacioColor, c ...float64) {
	ec = e.l.enTintas(ec)
	if trazo {
		e.estado.csTrazo, e.estado.trazo, e.estado.patTrazo = ec, ec.css(c), nil
	} else {
		e.estado.csRelleno, e.estado.relleno, e.estado.patRelleno = ec, ec.css(c), nil
	}
}

// nombresDeTintas son los de un DeviceN, uno por componente.
func (l *lienzo) nombresDeTintas(lista pdfArray) []string {
	out := make([]string, len(lista))
	for i, o := range lista {
		n, _ := l.d.resolver(o).(pdfName)
		out[i] = string(n)
	}
	return out
}

// espacioDePatron es en qué color pinta un patrón: el de su degradado o, si es un mosaico sin
// colores propios, el de quien lo usa. Uno con los suyos no tiene ninguno.
func (e *ejecucion) espacioDePatron(pat *patronPDF, trazo bool) *espacioColor {
	if pat.tipo == 2 {
		return e.l.espacio(dictDeSombreado(pat.sh)["ColorSpace"], 0)
	}
	if pat.paintType != 2 {
		return nil
	}
	ec := e.estado.csRelleno
	if trazo {
		ec = e.estado.csTrazo
	}
	return e.l.enTintas(cmp.Or(ec.base, espacioGris))
}

// dejaVerTrazado es dejaVer de un trazado que se rellena, se traza o las dos cosas, y si queda
// algo que hacer de cada una. Cuando las dos dejan planchas distintas, las aplica
// rellenarYTrazar.
func (e *ejecucion) dejaVerTrazado(relleno, trazo bool) (libres planchasLibres, rellena, traza bool) {
	if e.l.tintas == nil {
		return ningunaLibre, relleno, trazo
	}
	delRelleno, delTrazo := e.dejaVer(false), e.dejaVer(true)
	relleno, trazo = relleno && delRelleno != todasLibres, trazo && delTrazo != todasLibres
	switch {
	case relleno && trazo && delRelleno != delTrazo, !relleno && !trazo:
		return ningunaLibre, relleno, trazo
	case relleno:
		return delRelleno, relleno, trazo
	}
	return delTrazo, relleno, trazo
}

// dejaVerTexto es dejaVer de las letras, según se rellenen, se tracen o las dos cosas.
func (e *ejecucion) dejaVerTexto() planchasLibres {
	if e.l.tintas == nil {
		return ningunaLibre
	}
	switch relleno, trazo := e.dejaVer(false), e.dejaVer(true); e.estado.modoRender {
	case 1, 5:
		return trazo
	case 2, 6:
		if relleno != trazo {
			return ningunaLibre // lo hace rellenarYTrazar
		}
		return relleno
	default:
		return relleno
	}
}

// dejaVerImagen y dejaVerSombreado son las de lo que trae sus propios colores: ahí /OPM no cuenta.
func (e *ejecucion) dejaVerImagen(st *pdfStream) planchasLibres {
	if e.l.tintas == nil {
		return ningunaLibre
	}
	return e.l.tintas.libres(e.l.espacioDeImagen(st.Dict, e.recursos), "", e.estado.sobreRelleno, 0)
}

func (e *ejecucion) dejaVerSombreado(sh pdfDict) planchasLibres {
	if e.l.tintas == nil {
		return ningunaLibre
	}
	return e.l.tintas.libres(e.l.espacio(sh["ColorSpace"], 0), "", e.estado.sobreRelleno, 0)
}

// VistaDeTintas dice qué se enseña de una página en tintas.
type VistaDeTintas struct {
	// Quitadas son las planchas que no se ven, por su orden en PaginaEnTintas.
	Quitadas []int
	// Tope, si no es cero, pinta de Marca los puntos en los que las que se ven suman más, en
	// tanto por ciento.
	Tope  float64
	Marca color.RGBA
}

// Componer junta las planchas como se verían en el papel. Las cuatro primeras se mezclan como
// dice el perfil y cada tinta directa deja pasar su parte de la luz.
func (p *PaginaEnTintas) Componer(v VistaDeTintas) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, p.Ancho, p.Alto))
	n := len(p.Planchas)
	seVe := make([]bool, n)
	for k := range seVe {
		seVe[k] = !slices.Contains(v.Quitadas, k)
	}
	tope := int(math.Round(v.Tope * 255 / 100))
	// El último punto distinto: una hoja es casi toda papel, y lo demás, casi todo liso.
	previo, ahora := make([]byte, n), make([]byte, n)
	delPapel := p.color(previo)
	for q := range p.Ancho * p.Alto {
		suma := 0
		for k, t := range p.Planchas {
			ahora[k] = 0
			if seVe[k] {
				ahora[k] = t.Puntos[q]
				suma += int(ahora[k])
			}
		}
		if !slices.Equal(previo, ahora) {
			delPapel = p.color(ahora)
			copy(previo, ahora)
		}
		px := out.Pix[4*q : 4*q+4 : 4*q+4]
		px[0], px[1], px[2], px[3] = delPapel[0], delPapel[1], delPapel[2], 255
		if tope > 0 && suma > tope {
			px[0], px[1], px[2] = v.Marca.R, v.Marca.G, v.Marca.B
		}
	}
	return out
}

// Carga es lo que suman las que se ven donde más hay, y en qué parte de la página pasan del tope:
// las dos, en tanto por ciento.
func (p *PaginaEnTintas) Carga(quitadas []int, tope float64) (maxima, pasa float64) {
	limite := int(math.Round(tope * 255 / 100))
	mayor, pasan := 0, 0
	for q := range p.Ancho * p.Alto {
		suma := 0
		for k, t := range p.Planchas {
			if !slices.Contains(quitadas, k) {
				suma += int(t.Puntos[q])
			}
		}
		mayor = max(mayor, suma)
		if suma > limite {
			pasan++
		}
	}
	return float64(mayor) * 100 / 255, float64(pasan) * 100 / float64(max(p.Ancho*p.Alto, 1))
}

// color es el de un punto con esas tintas.
func (p *PaginaEnTintas) color(tintas []byte) [3]byte {
	r, g, b := interpolarRejilla4(p.Papel, LadoDePapel,
		float64(tintas[0])/255, float64(tintas[1])/255, float64(tintas[2])/255, float64(tintas[planchaNegra])/255)
	c := [3]float64{r, g, b}
	for k, v := range tintas[primeraDirecta:] {
		if v == 0 {
			continue
		}
		x := float64(v) / 255 * (pasosDeTinta - 1)
		i := min(int(x), pasosDeTinta-2)
		pasos := p.Planchas[primeraDirecta+k].Pasos
		for j := range c {
			de, a := float64(pasos[i][j]), float64(pasos[i+1][j])
			c[j] *= (de + (x-float64(i))*(a-de)) / 255
		}
	}
	return [3]byte{byteDe(c[0]), byteDe(c[1]), byteDe(c[2])}
}
