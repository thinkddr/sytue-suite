// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Modos de fusión y grupos de transparencia en la salida PNG (§11.3.5, §11.4).
//
// El SVG llevaba los modos como `mix-blend-mode`; el mapa de bits los ignoraba
// y lo componía todo con «normal». Donde más se nota es en el subrayado: un
// /Highlight pinta un rectángulo amarillo en /Multiply para que la letra se vea
// a través, y en «normal» el rectángulo la TAPA. En el escritorio, que pinta en
// PNG, un documento subrayado salía con las frases subrayadas borradas
// (`highlights.pdf` y `blendmode.pdf` de pdf.js).
//
// Cómo: lo que necesita componerse aparte se pinta en una capa transparente del
// tamaño de la página, con los mismos primitivos de siempre, y la capa se compone
// después sobre lo de debajo con la fórmula general de la norma (§11.3.6), que
// con el papel (opaco) se queda en C = (1 − αs)·Cb + αs·B(Cb, Cs). Dos cosas usan
// capa:
//
//   - Una operación con un modo distinto de «normal» (`conMezcla`).
//   - Un grupo de transparencia (`abrirGrupoTransparencia`): dentro, la opacidad vuelve a 1 y
//     el modo a «normal», y el grupo ENTERO se compone con la opacidad y el modo
//     de fuera. Pintarlo operación a operación con la opacidad de fuera
//     oscurecía lo que se solapa, y fundir con el papel lo que en un grupo
//     aislado se funde con lo transparente dejaba en blanco los dibujos de
//     TikZ en /SoftLight (`issue11279.pdf`).
//
// Un grupo NO aislado con opacidad se pinta sobre una copia de lo de debajo, para
// que lo de dentro se funda con ella, y se mezcla al cerrar:
// (1 − α)·debajo + α·resultado. Es exacto con lo de debajo opaco o transparente,
// los dos casos de una página. Con un modo de fuera se compone como si fuera
// aislado.
//
// En un grupo de extracción (/K true, §11.4.6.3) cada objeto se compone con el
// fondo con el que EMPEZÓ el grupo, no con lo que llevan pintado los anteriores,
// y reemplaza lo de debajo en la medida de su forma: dos rectángulos al 50 % no
// se oscurecen donde se solapan, se ve solo el último. Cada operación se pinta en
// una capa aparte (`excluirCapa`) y un grupo anidado cuenta como un objeto entero.
package pdf

import (
	"encoding/binary"
	"image"
	"math"
)

// Topes de las capas: una por nivel de formulario y 24 Mpx entre todas (96 MiB; a la
// escala de pantalla, una página A4 son 1,1 Mpx). Si no caben, la página se pinta por mitades
// (`pintarEnDos`); con maxCapas alcanzadas, sin capa: peor fundido, pero sin quedarse sin memoria.
const (
	maxCapas        = 12
	maxPixelesCapas = 24 << 20
)

// nivelCapa es una capa en uso: r.dst apunta a ella mientras dura.
type nivelCapa struct {
	debajo *image.RGBA     // lo que era r.dst
	capa   *image.RGBA     // transparente al abrirse, o copia de debajo
	sucio  image.Rectangle // lo que se ha pintado en ella
	copia  bool            // empezó como copia de debajo (grupo no aislado)

	// exclusion marca un grupo de extracción; fondo es su fondo inicial: lo de
	// debajo si no es aislado (no cambia mientras la capa está abierta) y nil,
	// transparente, si lo es.
	exclusion bool
	fondo     *image.RGBA

	// forma es la de lo pintado en un grupo que está dentro de uno de extracción:
	// la unión de las de sus objetos, sin opacidad (§11.4.6.3). De una sola
	// operación sale del alfa (`formaDeCapa`), pero de un grupo no: tres
	// rectángulos al 50 % solapados tienen forma 1 en toda su unión y alfa 0,5
	// donde no se cruzan.
	forma *image.Alpha
}

// ensuciar anota la zona que va a pintar un primitivo en la capa abierta, para
// componer y limpiar después solo esa: recorrer la página entera por cada letra
// de un texto en /Multiply multiplicaba por seis lo que cuesta pintarla. Todo lo
// que escribe en r.dst pasa por aquí; lo que no se anotara se quedaría en la
// capa sin componer.
func (r *rasterizador) ensuciar(zona image.Rectangle) {
	if n := len(r.niveles); n > 0 {
		r.niveles[n-1].sucio = r.niveles[n-1].sucio.Union(zona)
	}
}

// puedeAbrirCapa dice si cabe una capa más dentro de los topes.
func (r *rasterizador) puedeAbrirCapa() bool {
	if len(r.libres) > 0 {
		return true
	}
	if r.reservadas == maxCapas {
		return false
	}
	b := r.dst.Bounds()
	caben := (r.reservadas+1)*b.Dx()*b.Dy() <= maxPixelesCapas
	r.sinSitio = r.sinSitio || !caben
	return caben
}

// abrirCapa redirige el pintado a una capa transparente, o a una copia de lo de
// debajo. Las capas se reservan una vez y se reutilizan: al cerrar se dejan otra
// vez transparentes.
func (r *rasterizador) abrirCapa(copia bool) {
	var capa *image.RGBA
	if n := len(r.libres); n > 0 {
		capa, r.libres = r.libres[n-1], r.libres[:n-1]
	} else {
		capa = image.NewRGBA(r.dst.Bounds())
		r.reservadas++
	}
	if copia {
		copy(capa.Pix, r.dst.Pix)
	}
	r.niveles = append(r.niveles, nivelCapa{debajo: r.dst, capa: capa, copia: copia})
	r.dst = capa
}

// cerrarCapa compone la capa abierta sobre lo de debajo con ese modo, esa
// opacidad y esa máscara suave (nil: ninguna), la deja transparente y devuelve
// el pintado a donde estaba.
func (r *rasterizador) cerrarCapa(modo string, alfa float64, mascara *image.Alpha) {
	r.cerrarCapaCon(r.fusionDe(modo, ningunaLibre), alfa, mascara)
}

func (r *rasterizador) cerrarCapaCon(como *fusion, alfa float64, mascara *image.Alpha) {
	n, zona := r.sacarCapa()
	var padre *nivelCapa
	if k := len(r.niveles); k > 0 {
		padre = &r.niveles[k-1]
	}
	var forma formaCapa
	if padre != nil && (padre.forma != nil || padre.exclusion) {
		forma = formaDeCapa(n, zona)
	}
	if padre != nil && padre.forma != nil {
		unirForma(padre.forma, n.capa, forma, zona)
	}
	switch {
	case n.copia:
		interpolarCapa(r.dst, n.capa, alfa, mascara, zona)
		clear(n.capa.Pix)
	case padre != nil && padre.exclusion:
		excluirCapa(r.dst, n.capa, padre.fondo, forma, como, alfa, mascara, zona)
	default:
		componerCapa(r.dst, n.capa, como, alfa, mascara, zona)
	}
	r.ensuciar(zona)
	r.libres = append(r.libres, n.capa)
	if n.forma != nil {
		// Solo se escribió dentro de la zona pintada.
		for y := zona.Min.Y; y < zona.Max.Y; y++ {
			i := n.forma.PixOffset(zona.Min.X, y)
			clear(n.forma.Pix[i : i+zona.Dx()])
		}
		r.formasLibres = append(r.formasLibres, n.forma)
	}
}

// enExclusion dice si lo que se pinta ahora cae directamente en un grupo de
// extracción.
func (r *rasterizador) enExclusion() bool {
	return len(r.niveles) > 0 && r.niveles[len(r.niveles)-1].exclusion
}

// necesitaForma dice si lo que se pinta ahora tiene que pintarse aparte para
// saber su forma: cae en un grupo de extracción o en uno que lleva la suya.
func (r *rasterizador) necesitaForma() bool {
	if len(r.niveles) == 0 {
		return false
	}
	n := r.niveles[len(r.niveles)-1]
	return n.exclusion || n.forma != nil
}

// formaCapa da la forma de cada píxel de una capa que se cierra.
type formaCapa struct {
	m    *image.Alpha
	amax float64
}

// formaDeCapa es la que llevó la capa o, si es la de una sola operación, su
// alfa entre el mayor de la zona: la opacidad del objeto donde lo cubre entero.
// De una capa que empezó como copia de lo de debajo, el alfa no dice nada; esas
// llevan siempre la suya.
func formaDeCapa(n nivelCapa, zona image.Rectangle) formaCapa {
	if n.forma != nil {
		return formaCapa{m: n.forma}
	}
	var amax byte
	w := zona.Dx()
	for y := zona.Min.Y; y < zona.Max.Y && amax < 0xff; y++ {
		// Con un píxel opaco ya está: no hay alfa mayor. Un relleno opaco de
		// una página entera paraba en la primera fila que pinta, y no recorría
		// toda la zona por cada objeto del grupo.
		i := n.capa.PixOffset(zona.Min.X, y)
		for k := i + 3; k < i+4*w; k += 4 {
			amax = max(amax, n.capa.Pix[k])
		}
	}
	return formaCapa{amax: float64(amax)}
}

// en es la forma en (x, y), donde la capa tiene alfa a > 0.
func (f formaCapa) en(x, y int, a byte) float64 {
	if f.m != nil {
		return float64(f.m.Pix[f.m.PixOffset(x, y)]) / 255
	}
	return float64(a) / f.amax
}

// unirForma suma a la forma del grupo la de lo que se cierra en él:
// d = d + s − d·s.
func unirForma(dst *image.Alpha, capa *image.RGBA, forma formaCapa, zona image.Rectangle) {
	w := zona.Dx()
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i := capa.PixOffset(zona.Min.X, y)
		for x := 0; x < w; x++ {
			if a := capa.Pix[i+4*x+3]; a > 0 {
				j := dst.PixOffset(zona.Min.X+x, y)
				d := float64(dst.Pix[j]) / 255
				s := forma.en(zona.Min.X+x, y, a)
				dst.Pix[j] = byteDe(d + s - d*s)
			}
		}
	}
}

// excluirCapa compone la capa, que tiene UN objeto de un grupo de extracción,
// sobre dst (el grupo): el objeto se funde con el fondo inicial del grupo, K, y
// el resultado sustituye a lo pintado en la medida de su forma s:
// dst = (1 − s)·dst + s·K (§11.4.6.3). Deja la capa transparente.
func excluirCapa(dst, capa, fondo *image.RGBA, forma formaCapa, como *fusion, alfa float64, mascara *image.Alpha, zona image.Rectangle) {
	if zona.Empty() {
		return
	}
	w := zona.Dx()
	alfa = acotar01(alfa)
	// Un píxel opaco, en modo normal, sin máscara ni opacidad, sale tal cual:
	// su forma es 1 —ninguna pasa de 1, y la de un píxel opaco no es menor—, la
	// fuente tapa entero el fondo y la cuenta devuelve sus propios bytes. Se
	// copia sin hacerla; en un grupo de rellenos opacos es casi todo. La forma
	// que sale del alfa mayor vale 1 en un píxel opaco si ese mayor es 255, que
	// lo es siempre que se midió en la misma zona.
	copiarOpacos := alfa == 1 && mascara == nil && como.normal() &&
		(forma.m != nil || forma.amax == 0xff)
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i := capa.PixOffset(zona.Min.X, y)
		fila := capa.Pix[i : i+4*w]
		j := dst.PixOffset(zona.Min.X, y)
		abajo := dst.Pix[j : j+4*w]
		for x := 0; x < w; x++ {
			o := 4 * x
			if x+4 <= w && transparentes4(fila[o:o+16:o+16]) {
				x += 3
				continue
			}
			a := fila[o+3]
			if a == 0 {
				continue
			}
			if copiarOpacos && a == 0xff {
				copy(abajo[o:o+4:o+4], fila[o:o+4:o+4])
				fila[o], fila[o+1], fila[o+2], fila[o+3] = 0, 0, 0, 0
				continue
			}
			var b [4]byte
			if fondo != nil {
				f := fondo.PixOffset(zona.Min.X+x, y)
				copy(b[:], fondo.Pix[f:f+4])
			}
			// La forma no es menor que el alfa salvo si algo del grupo se pintó
			// sin capa, con el tope de memoria alcanzado.
			s := max(forma.en(zona.Min.X+x, y, a), float64(a)/255)
			// Con la opacidad del objeto, a/s, y no con su alfa en el píxel.
			am := alfa * valorDeMascara(mascara, zona.Min.X+x, y) / s
			k := sobreElFondo(b, fila[o:o+4:o+4], am, como)
			for c := range 4 {
				abajo[o+c] = byteDe((1-s)*float64(abajo[o+c])/255 + s*k[c])
			}
			fila[o], fila[o+1], fila[o+2], fila[o+3] = 0, 0, 0, 0
		}
	}
}

// transparentes4 dice si los cuatro píxeles RGBA de p (16 bytes) tienen alfa 0,
// con dos lecturas de ocho bytes. Lo pintado en un grupo de extracción suele
// ser poco de una caja grande —los 77 marcos con hueco de issue1905.pdf ocupan
// cada uno casi la página— y saltar lo transparente píxel a píxel era lo que
// más costaba de componerlo.
func transparentes4(p []byte) bool {
	const alfas = 0xff000000ff000000
	return (binary.LittleEndian.Uint64(p[0:8])|binary.LittleEndian.Uint64(p[8:16]))&alfas == 0
}

// sobreElFondo compone el píxel src, con su opacidad multiplicada por f, sobre
// el del fondo b, y lo devuelve premultiplicado y de 0 a 1.
func sobreElFondo(b [4]byte, src []byte, f float64, como *fusion) [4]float64 {
	k := [4]float64{float64(b[0]) / 255, float64(b[1]) / 255, float64(b[2]) / 255, float64(b[3]) / 255}
	switch {
	case f <= 0:
	case como.normal():
		// «Normal», lo habitual: la fuente sobre el fondo, sin despremultiplicar.
		qa := float64(src[3]) / 255 * f
		for c := range 4 {
			k[c] = float64(src[c])/255*f + (1-qa)*k[c]
		}
	default:
		componerPixel(b[:], src, f, como)
		for c := range 4 {
			k[c] = float64(b[c]) / 255
		}
	}
	return k
}

// sacarCapa cierra la capa abierta SIN componerla: devuelve el pintado a donde
// estaba y entrega la capa y la zona pintada. Quien la saca la deja
// transparente y la devuelve a r.libres.
func (r *rasterizador) sacarCapa() (nivelCapa, image.Rectangle) {
	n := r.niveles[len(r.niveles)-1]
	r.niveles = r.niveles[:len(r.niveles)-1]
	r.dst = n.debajo
	return n, n.sucio.Intersect(n.capa.Rect).Intersect(r.dst.Rect)
}

// interpolarCapa deja en dst, dentro de la zona, (1 − α·m)·dst + α·m·capa, con m
// la máscara suave en ese píxel (1 sin máscara).
func interpolarCapa(dst, capa *image.RGBA, alfa float64, mascara *image.Alpha, zona image.Rectangle) {
	if zona.Empty() {
		return
	}
	a0 := acotar01(alfa)
	w := zona.Dx()
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i, j := capa.PixOffset(zona.Min.X, y), dst.PixOffset(zona.Min.X, y)
		c, d := capa.Pix[i:i+4*w], dst.Pix[j:j+4*w]
		for x := 0; x < w; x++ {
			a := a0 * valorDeMascara(mascara, zona.Min.X+x, y)
			for k := 4 * x; k < 4*x+4; k++ {
				if c[k] != d[k] {
					d[k] = byteDe((1-a)*float64(d[k])/255 + a*float64(c[k])/255)
				}
			}
		}
	}
}

// valorDeMascara es la máscara suave en un píxel, de 0 a 1; sin máscara, 1.
func valorDeMascara(m *image.Alpha, x, y int) float64 {
	if m == nil {
		return 1
	}
	if !(image.Point{X: x, Y: y}).In(m.Rect) {
		return 0
	}
	return float64(m.Pix[m.PixOffset(x, y)]) / 255
}

// conMezcla ejecuta f, que pinta una operación, fundiéndola con el modo del
// estado gráfico, recortándola con su máscara suave (`pdfraster_mascara.go`) y
// pasándola por su función de transferencia (`pdfraster_transferencia.go`).
// Sin ninguna de las tres (un modo desconocido es «normal») pinta como siempre. Al separar
// tintas, libres son las planchas que la operación deja como estaban.
func (e *ejecucion) conMezcla(libres planchasLibres, f func()) {
	if libres == todasLibres {
		return
	}
	r := e.l.r
	modo, mascara, tr := e.estado.mezcla, e.estado.mascara, e.estado.transferencia
	if !modoConocido(modo) {
		modo = ""
	}
	if r == nil || modo == "" && mascara == nil && tr == nil && libres == ningunaLibre && !r.necesitaForma() || !r.puedeAbrirCapa() {
		f()
		return
	}
	r.abrirCapa(false)
	defer func() {
		r.transferirCapa(tr)
		r.cerrarCapaCon(r.fusionDe(modo, libres), 1, mascara)
	}()
	f()
}

func modoConocido(modo string) bool {
	return modo != "" && (funcionDeMezcla(modo) != nil || mezclaNoSeparable(modo))
}

// abrirGrupoTransparencia prepara un formulario con /Group /S /Transparency: su estado
// empieza con opacidad 1 y modo «normal» y, si hace falta, se pinta en una capa
// que se compondrá con la opacidad y el modo de fuera. En SVG, un <g> con
// `isolation`, `opacity` y `mix-blend-mode` hace lo mismo. Devuelve lo que
// cierra el grupo, o nil si no hay nada que cerrar.
//
// Un grupo de extracción (exclusion) siempre lleva capa, y también cualquier
// grupo dentro de uno: es un solo objeto y se compone entero con el fondo
// inicial del de fuera. En SVG no hay extracción: la página va pintada (pedirMapa).
func (e *ejecucion) abrirGrupoTransparencia(sub *estadoG, aislado, exclusion bool) func() {
	alfa, modo, mascara := acotar01(e.estado.alfaRelleno), e.estado.mezcla, e.estado.mascara
	if !modoConocido(modo) {
		modo = ""
	}
	sub.mascara = nil
	r := e.l.r
	if !aislado && alfa >= 1 && modo == "" && mascara == nil && (r == nil || !exclusion && !r.enExclusion()) {
		// Componer un grupo así es pintarlo directamente; solo cambia el estado.
		sub.alfaRelleno, sub.alfaTrazo = 1, 1
		return nil
	}
	if r != nil && !r.puedeAbrirCapa() {
		sub.mascara = mascara
		return nil // como antes: cada operación con la opacidad de fuera
	}
	sub.alfaRelleno, sub.alfaTrazo, sub.mezcla = 1, 1, ""
	var recortes []grupoSVG
	if !e.l.soloRaster {
		e.cerrarTexto()
		estilo := "isolation:isolate"
		if modo != "" {
			recortes = e.l.salirDeRecortes()
			estilo += ";mix-blend-mode:" + modo
		}
		g := `<g style="` + estilo + `"`
		if alfa < 1 {
			g += ` opacity="` + num(alfa) + `"`
		}
		e.l.abrirG(grupoSVG{etiqueta: g + ">", aisla: true, ve: !aislado})
		e.l.volverARecortes(recortes)
		if exclusion {
			e.l.pedirMapa()
		}
	}
	if r != nil {
		r.abrirCapaDeGrupo(!aislado && modo == "", exclusion)
	}
	return func() {
		if r != nil {
			r.cerrarCapa(modo, alfa, mascara)
		}
		if !e.l.soloRaster {
			for range len(recortes) + 1 {
				e.l.cerrarG()
			}
			e.l.volverARecortes(recortes)
		}
	}
}

// abrirCapaDeGrupo abre la capa de un grupo de transparencia. Uno no aislado y
// sin modo se pinta sobre una copia de lo de debajo (arriba), salvo dentro de un
// grupo de extracción: ahí lo de debajo es lo que pintaron los objetos
// anteriores, que este no ve, y empieza transparente. Dentro de uno de
// extracción, o de un grupo que esté en él, lleva además su forma.
func (r *rasterizador) abrirCapaDeGrupo(sobreCopia, exclusion bool) {
	copia := sobreCopia && !r.enExclusion()
	forma := r.necesitaForma()
	r.abrirCapa(copia)
	n := &r.niveles[len(r.niveles)-1]
	if exclusion {
		n.exclusion = true
		if copia {
			n.fondo = n.debajo
		}
	}
	if !forma {
		return
	}
	if k := len(r.formasLibres); k > 0 {
		n.forma, r.formasLibres = r.formasLibres[k-1], r.formasLibres[:k-1]
	} else {
		n.forma = image.NewAlpha(n.capa.Rect)
	}
}

// componerCapa funde la zona de la capa sobre dst y la deja transparente. Las
// dos están premultiplicadas. Con fondo y fuente de alfas αb y αs (la de la
// fuente, por la opacidad del grupo), la fórmula del §11.3.6 queda, en
// premultiplicado:
//
//	r = (1 − αs)·b + (1 − αb)·s + αs·αb·B(Cb, Cs)
//
// que con el papel (αb = 1) es la de siempre y con un fondo transparente
// (αb = 0) deja la fuente tal cual. Solo recorre las filas que tienen algo.
func componerCapa(dst, capa *image.RGBA, como *fusion, alfa float64, mascara *image.Alpha, zona image.Rectangle) {
	if mascara != nil {
		dentro := zona.Intersect(mascara.Rect)
		vaciarFuera(capa, zona, dentro)
		zona = dentro
	}
	if zona.Empty() {
		return
	}
	alfa = acotar01(alfa)
	// Lo opaco, y lo que cae donde no hay nada, queda tal cual en el modo normal: copiarlo da los
	// mismos bytes. Hay documentos hechos de formularios del tamaño de la página, unos dentro de
	// otros (`test_3450.pdf` de PyMuPDF), en los que es casi todo el trabajo.
	normal := como.normal()
	w := zona.Dx()
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		i := capa.PixOffset(zona.Min.X, y)
		fila := capa.Pix[i : i+4*w]
		if filaVacia(fila) {
			continue
		}
		j := dst.PixOffset(zona.Min.X, y)
		abajo := dst.Pix[j : j+4*w]
		llena := mascara == nil
		if mascara != nil {
			m := mascara.Pix[mascara.PixOffset(zona.Min.X, y):][:w]
			if todosSon(m, 0) {
				clear(fila)
				continue
			}
			llena = todosSon(m, 255)
		}
		if normal && llena && alfa == 1 && filaOpaca(fila) {
			copy(abajo, fila)
			clear(fila)
			continue
		}
		for x := 0; x < w; x++ {
			o := 4 * x
			a := fila[o+3]
			if a == 0 {
				continue
			}
			am := alfa * valorDeMascara(mascara, zona.Min.X+x, y)
			switch {
			case normal && am == 1 && (a == 255 || abajo[o+3] == 0 && max(fila[o], fila[o+1], fila[o+2]) <= a):
				copy(abajo[o:o+4:o+4], fila[o:o+4:o+4])
			case am > 0:
				componerPixel(abajo[o:o+4:o+4], fila[o:o+4:o+4], am, como)
			}
			fila[o], fila[o+1], fila[o+2], fila[o+3] = 0, 0, 0, 0
		}
	}
}

// vaciarFuera deja transparente lo de la zona que no está en dentro.
func vaciarFuera(capa *image.RGBA, zona, dentro image.Rectangle) {
	if zona == dentro {
		return
	}
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		fila := capa.Pix[capa.PixOffset(zona.Min.X, y):][:4*zona.Dx()]
		if y < dentro.Min.Y || y >= dentro.Max.Y {
			clear(fila)
			continue
		}
		clear(fila[:4*(dentro.Min.X-zona.Min.X)])
		clear(fila[4*(dentro.Max.X-zona.Min.X):])
	}
}

func componerPixel(b, s []byte, alfa float64, como *fusion) {
	as := float64(s[3]) / 255
	ab := float64(b[3]) / 255
	// Colores sin premultiplicar de la fuente y del fondo.
	var cs, cb [3]float64
	for k := range 3 {
		cs[k] = acotar01(float64(s[k]) / float64(s[3]))
		if b[3] > 0 {
			cb[k] = acotar01(float64(b[k]) / float64(b[3]))
		}
	}
	mezcla := como.mezclar(cb, cs)
	as *= alfa
	for k := range 3 {
		v := (1-as)*cb[k]*ab + (1-ab)*cs[k]*as + as*ab*mezcla[k]
		b[k] = byteDe(v)
	}
	b[3] = byteDe(ab + as - ab*as)
}

// filaOpaca dice si todos los píxeles de la fila lo son.
func filaOpaca(fila []byte) bool {
	const alfas = 0xFF000000FF000000
	i := 0
	for ; i+8 <= len(fila); i += 8 {
		if binary.LittleEndian.Uint64(fila[i:])&alfas != alfas {
			return false
		}
	}
	return i == len(fila) || fila[len(fila)-1] == 255
}

// filaVacia: una capa es casi toda transparente, y recorrerla píxel a píxel costaría más que la
// operación.
func filaVacia(fila []byte) bool { return todosSon(fila, 0) }

// todosSon dice si todos los bytes son v. Mira ocho de una vez.
func todosSon(fila []byte, v byte) bool {
	ocho := uint64(v) * 0x0101010101010101
	i := 0
	for ; i+8 <= len(fila); i += 8 {
		if binary.LittleEndian.Uint64(fila[i:]) != ocho {
			return false
		}
	}
	for ; i < len(fila); i++ {
		if fila[i] != v {
			return false
		}
	}
	return true
}

// funcionDeMezcla devuelve B(cb, cs) de un modo separable, por su nombre CSS
// (`mezclaCSS`), o nil.
func funcionDeMezcla(modo string) func(cb, cs float64) float64 {
	switch modo {
	case "multiply":
		return func(cb, cs float64) float64 { return cb * cs }
	case "screen":
		return pantalla
	case "overlay":
		return func(cb, cs float64) float64 { return luzFuerte(cs, cb) }
	case "darken":
		return math.Min
	case "lighten":
		return math.Max
	case "color-dodge":
		return func(cb, cs float64) float64 {
			switch {
			case cb == 0:
				return 0
			case cs >= 1:
				return 1
			}
			return math.Min(1, cb/(1-cs))
		}
	case "color-burn":
		return func(cb, cs float64) float64 {
			switch {
			case cb >= 1:
				return 1
			case cs == 0:
				return 0
			}
			return 1 - math.Min(1, (1-cb)/cs)
		}
	case "hard-light":
		return luzFuerte
	case "soft-light":
		return luzSuave
	case "difference":
		return func(cb, cs float64) float64 { return math.Abs(cb - cs) }
	case "exclusion":
		return func(cb, cs float64) float64 { return cb + cs - 2*cb*cs }
	}
	return nil
}

func pantalla(cb, cs float64) float64 { return cb + cs - cb*cs }

func luzFuerte(cb, cs float64) float64 {
	if cs <= 0.5 {
		return cb * 2 * cs
	}
	return pantalla(cb, 2*cs-1)
}

func luzSuave(cb, cs float64) float64 {
	if cs <= 0.5 {
		return cb - (1-2*cs)*cb*(1-cb)
	}
	d := math.Sqrt(cb)
	if cb <= 0.25 {
		d = ((16*cb-12)*cb + 4) * cb
	}
	return cb + (2*cs-1)*(d-cb)
}

func mezclaNoSeparable(modo string) bool {
	return modo == "hue" || modo == "saturation" || modo == "color" || modo == "luminosity"
}

// mezclaNoSeparada son los cuatro modos que mezclan tono, saturación y
// luminosidad en vez de canal a canal (§11.3.5.3).
func mezclaNoSeparada(modo string, cb, cs [3]float64) [3]float64 {
	switch modo {
	case "hue":
		return conLuminosidad(conSaturacion(cs, saturacion(cb)), luminosidad(cb))
	case "saturation":
		return conLuminosidad(conSaturacion(cb, saturacion(cs)), luminosidad(cb))
	case "color":
		return conLuminosidad(cs, luminosidad(cb))
	default: // luminosity
		return conLuminosidad(cb, luminosidad(cs))
	}
}

func luminosidad(c [3]float64) float64 { return 0.3*c[0] + 0.59*c[1] + 0.11*c[2] }

func conLuminosidad(c [3]float64, l float64) [3]float64 {
	d := l - luminosidad(c)
	c = [3]float64{c[0] + d, c[1] + d, c[2] + d}
	l = luminosidad(c)
	n, x := min(c[0], c[1], c[2]), max(c[0], c[1], c[2])
	for k := range 3 {
		if n < 0 && l-n != 0 {
			c[k] = l + (c[k]-l)*l/(l-n)
		}
		if x > 1 && x-l != 0 {
			c[k] = l + (c[k]-l)*(1-l)/(x-l)
		}
	}
	return c
}

func saturacion(c [3]float64) float64 { return max(c[0], c[1], c[2]) - min(c[0], c[1], c[2]) }

// conSaturacion da a c la saturación s conservando el orden de sus canales.
func conSaturacion(c [3]float64, s float64) [3]float64 {
	iMax, iMin := 0, 0
	for k := 1; k < 3; k++ {
		if c[k] > c[iMax] {
			iMax = k
		}
		if c[k] < c[iMin] {
			iMin = k
		}
	}
	if iMax == iMin {
		return [3]float64{}
	}
	iMed := 3 - iMax - iMin
	var out [3]float64
	out[iMed] = (c[iMed] - c[iMin]) * s / (c[iMax] - c[iMin])
	out[iMax] = s
	return out
}
