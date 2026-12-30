// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Cómo se componen las capas
//
// Las que solo miran su píxel se juntan en UNA pasada, y así se pinta casi cualquier foto.
// Las que tienen silueta propia y algo que hacer con ella —un grupo aislado, una con otras
// recortadas encima o con efectos— se pintan aparte, en su lienzo, y se funden al final.
//
// Las coordenadas son siempre las del marco: el lienzo de una capa pequeña es el trozo que
// ocupa, con su `Rect` en su sitio.

// operacion cambia un píxel en su sitio. `b` es el mismo píxel de la imagen de alrededor
// (desenfocada, pixelada), o nil si el paso no la mira.
type operacion func(c, b *rgb, x, y int)

// clase es qué hace una capa con la transparencia de lo que tiene debajo.
type clase uint8

const (
	ajusta clase = iota // cambia el color de lo que hay, y donde no hay nada, nada
	pone                // tiene su silueta: tapa, también donde no había nada
	mueve               // lleva los píxeles a otro sitio, con su transparencia
	borra               // quita lo de debajo
)

type capa struct {
	hacer operacion
	clase clase
	// alrededor es la imagen que mira, si mira alguna, y antes, lo que prepara con ella. Con
	// cualquiera de los dos empieza una pasada nueva: los pasos anteriores tienen que estar
	// ya hechos en TODOS los píxeles.
	alrededor func(*image.NRGBA) *image.NRGBA
	antes     []func(*image.NRGBA)
	// monta prepara lo que pone la capa, justo antes de pintarla.
	monta func()
	// cruda recibe la imagen con su transparencia, y no por partes ([almacen.conAlfa]).
	cruda bool
	// opaca cambia lo que tapa el píxel, además de su color: lo que devuelve.
	opaca func(c *rgb, hay float64) float64
	// donde, mezcla: nil es toda la foto y sustituir.
	donde  alfa
	mezcla func(base, capa rgb) rgb
	// rangos es cuánto se nota según el tono de lo que hay y el suyo.
	rangos func(base, capa *rgb) float64
	gamma  float64
	// quietos son los canales de color que la capa no toca.
	quietos [3]bool
	// pesa es lo que guarda para saber dónde: el plano del texto o el del pincel.
	pesa int
	// suelta le cambia la silueta también a la capa a la que está recortada.
	suelta bool
}

// maxPlanos es cuánto pueden guardar entre todas las capas de una pasada. Una foto con sus
// textos no llega; con una receta de doscientos textos enormes, el servicio se quedaba sin
// memoria.
const maxPlanos = 64 << 20

// pintor pinta las capas de una receta en un marco de w×h.
type pintor struct {
	parar   parada
	lienzos *almacen
	// otras son las fotos de las capas que llevan una.
	otras *Otras
	t     transformacion
	w, h  int
	// foto es la de antes de la primera capa, si alguna máscara la mira ([domain.Receta.MiraOriginal]).
	foto *image.NRGBA
	// suya es la capa que se está recortando, si es de lo que mira su pincel ([miraLoSuyo]).
	suya *image.NRGBA
	// pinturas son los de las capas de pintura, si hay quien se acuerde de ellos.
	pinturas *pinturas
	// vista es la de la proyección que se está pintando, si es de una.
	vista *vista
	// hojas son los lienzos de los filtros de esta pasada, que se sueltan al acabarla.
	hojas []func()
}

// hoja es un lienzo que dura hasta que acaba la pasada.
func (q *pintor) hoja(r image.Rectangle) *image.NRGBA {
	m, soltar := q.lienzos.nuevo(r)
	q.hojas = append(q.hojas, soltar)
	return m
}

// desenfocada es la imagen desenfocada en una hoja, también si tiene transparencia.
func (q *pintor) desenfocada(src *image.NRGBA, sigma float64) *image.NRGBA {
	return q.lienzos.conAlfa(src, func(m *image.NRGBA) *image.NRGBA {
		if sigma < 0.05 {
			return m
		}
		dst := q.hoja(m.Rect)
		desenfocarEn(dst, m, sigma)
		return dst
	})
}

func (q *pintor) soltarHojas() {
	for _, soltar := range q.hojas {
		soltar()
	}
	q.hojas = q.hojas[:0]
}

func pintorDeFoto(parar parada, lienzos *almacen, otras *Otras, t transformacion, r image.Rectangle) *pintor {
	return &pintor{parar: parar, lienzos: lienzos, otras: otras, t: t, w: r.Dx(), h: r.Dy()}
}

// lista pinta unas capas, en su orden, sobre `img`. Con `fija`, sin cambiarle la silueta: es
// como se pintan las recortadas a la de debajo.
func (q *pintor) lista(img *image.NRGBA, pasos []domain.Paso, fija bool) {
	q.tandas(img, tandasDe(pasos), fija, nil)
}

// tandas las pinta, y antes de cada una con la que empieza una pasada dice cuántas van.
func (q *pintor) tandas(img *image.NRGBA, tandas []tanda, fija bool, van func(i int)) {
	var capas []capa
	planos := 0
	pintar := func() {
		if len(capas) == 0 {
			return
		}
		for _, k := range capas {
			for _, f := range k.antes {
				f(img)
			}
		}
		montar(capas)
		var cerca *image.NRGBA
		switch k := &capas[0]; {
		case k.alrededor == nil:
		case k.cruda:
			cerca = sinSitio(img, k.alrededor)
		default:
			cerca = q.lienzos.conAlfa(img, k.alrededor)
		}
		pasada(img, cerca, capas, fija)
		q.soltarHojas()
		clear(capas) // que no retengan sus planos mientras se prepara la pasada siguiente
		capas, planos = capas[:0], 0
	}
	parte := func(i int) {
		pintar()
		if van != nil {
			van(i)
		}
	}
	for i, z := range tandas {
		if q.parar() != nil {
			return
		}
		if z.compuesto() {
			parte(i)
			q.compuesta(img, z.p, z.encima, fija)
			continue
		}
		if planos > maxPlanos {
			pintar()
		}
		k := q.capaDe(z.p)
		if k.aparte() {
			parte(i)
		}
		capas, planos = append(capas, k), planos+k.pesa
	}
	pintar()
}

func montar(capas []capa) {
	for _, k := range capas {
		if k.monta != nil {
			k.monta()
		}
	}
}

// tanda es una capa que se ve, con las recortadas a ella: si ella no se ve, las suyas tampoco.
type tanda struct {
	p      domain.Paso
	encima []domain.Paso
}

func tandasDe(pasos []domain.Paso) (tandas []tanda) {
	capas := slices.DeleteFunc(slices.Clone(pasos), func(p domain.Paso) bool { return !p.EsCapa() })
	for len(capas) > 0 {
		z, n := tanda{p: capas[0]}, 1
		for ; n < len(capas) && capas[n].Recorta; n++ {
			if seVe(capas[n]) {
				z.encima = append(z.encima, suelto(capas[n]))
			}
		}
		capas = capas[n:]
		if seVe(z.p) {
			tandas = append(tandas, z)
		}
	}
	return tandas
}

// compuesto dice si necesita su propio lienzo.
func (z tanda) compuesto() bool { return compuesta(z.p) || len(z.encima) > 0 }

// aparte dice si necesita que lo de debajo ya esté en la imagen.
func (k *capa) aparte() bool { return k.alrededor != nil || k.antes != nil }

// parte dice si con esa tanda empieza una pasada, venga detrás de lo que venga.
func (q *pintor) parte(z tanda) bool {
	if z.compuesto() {
		return true
	}
	k := q.capaDe(z.p)
	return k.aparte()
}

func seVe(p domain.Paso) bool { return !p.Oculto && opacidadDe(p) > 0 }

func suelto(p domain.Paso) domain.Paso {
	p.Recorta = false
	return p
}

// compuesta dice si una capa necesita su propio lienzo.
func compuesta(p domain.Paso) bool {
	return p.Tipo == domain.PasoGrupo || p.Tipo == domain.PasoSeparacion || p.Tipo == domain.PasoProyeccion || len(p.Efectos) > 0 || miraLoSuyo(p) ||
		(p.EsContenido() && p.Fusion != nil && p.Fusion.Cobertura != nil)
}

// pasada pinta de una vez unas capas que ya solo miran su píxel.
func pasada(img, cerca *image.NRGBA, capas []capa, fija bool) {
	r := img.Rect
	porFilas(r.Dy(), func(fila int) {
		y := r.Min.Y + fila
		var c, b rgb
		for x := r.Min.X; x < r.Max.X; x++ {
			o := img.PixOffset(x, y)
			pix := img.Pix[o : o+4 : o+4]
			c = rgb{float64(pix[0]) / 255, float64(pix[1]) / 255, float64(pix[2]) / 255}
			hay := float64(pix[3]) / 255
			alla := 1.0
			if cerca != nil {
				q := cerca.Pix[cerca.PixOffset(x, y):]
				b = rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}
				alla = float64(q[3]) / 255
			}
			for i := range capas {
				hay = capas[i].en(&c, &b, hay, alla, x, y, fija && !capas[i].suelta)
			}
			pix[0], pix[1], pix[2] = a8(c[0]), a8(c[1]), a8(c[2])
			if hay < 1 || pix[3] < 255 {
				pix[3] = a8(hay)
			}
		}
	})
}

// en pinta la capa en un píxel: `c` es lo que había, con `hay` de opacidad, y devuelve la que
// queda. `alla` es la del píxel de alrededor.
func (k *capa) en(c, b *rgb, hay, alla float64, x, y int, fija bool) float64 {
	if k.quietos == ([3]bool{}) {
		return k.enTodos(c, b, hay, alla, x, y, fija)
	}
	era := *c
	hay = k.enTodos(c, b, hay, alla, x, y, fija)
	for i, quieto := range k.quietos {
		if quieto {
			c[i] = era[i]
		}
	}
	return hay
}

func (k *capa) enTodos(c, b *rgb, hay, alla float64, x, y int, fija bool) float64 {
	a := 1.0
	if k.donde != nil {
		if a = k.donde(c, x, y); a <= 0 {
			return hay
		}
	}
	if k.clase == borra {
		return hay * (1 - a)
	}
	if hay <= 0 && (k.clase == ajusta || fija) {
		return hay
	}
	n := *c
	if k.opaca != nil {
		alla = k.opaca(&n, hay)
	} else {
		k.hacer(&n, b, x, y)
	}
	if k.rangos != nil {
		m := recortado(c)
		s := recortado(&n)
		if a *= k.rangos(&m, &s); a <= 0 {
			return hay
		}
	}
	if k.gamma != 0 {
		*c, n = aGamma(c, k.gamma), aGamma(&n, k.gamma)
	}
	queda := k.fundir(c, n, a, hay, alla, fija)
	if k.gamma != 0 {
		*c = aGamma(c, 1/k.gamma)
	}
	return queda
}

// fundir junta el color de la capa, `n`, con el que había, por las fórmulas de composición del
// W3C cuando a alguno de los dos le falta opacidad.
func (k *capa) fundir(c *rgb, n rgb, a, hay, alla float64, fija bool) float64 {
	if k.mezcla != nil {
		*c = recortado(c)
		m := k.mezcla(*c, recortado(&n))
		if hay < 1 && !fija && k.clase == pone {
			for j := range n {
				n[j] += (m[j] - n[j]) * hay
			}
		} else {
			n = m
		}
	}
	de, a1, queda := 1-a, a, hay // lo que pesa cada color, y lo que tapa el resultado
	switch {
	case fija:
	case k.clase == pone && hay < 1:
		queda = a + hay*(1-a)
		a1 = a / queda
		de = 1 - a1
	case k.clase == mueve && (hay < 1 || alla < 1):
		if queda = hay*(1-a) + alla*a; queda <= 0 {
			return 0
		}
		a1 = alla * a / queda
		de = 1 - a1
	}
	if de <= 0 {
		*c = n
		return queda
	}
	for j := range c {
		c[j] += (n[j] - c[j]) * a1
	}
	return queda
}

// aGamma lleva un color a la gamma en la que se funde.
func aGamma(c *rgb, g float64) rgb {
	return rgb{math.Pow(max(0, c[0]), g), math.Pow(max(0, c[1]), g), math.Pow(max(0, c[2]), g)}
}

// capaDe prepara un paso para el marco.
//
//nolint:gocyclo // una rama por clase de capa
func (q *pintor) capaDe(p domain.Paso) capa {
	k, hay := q.filtroDe(p)
	if !hay {
		k.hacer, k.alrededor = operacionDe(p, q.t, q.w, q.h)
	}
	k.mezcla = mezclaDe(p.Mezcla)
	switch p.Tipo {
	case domain.PasoRelleno, domain.PasoRampa, domain.PasoForma, domain.PasoTexto, domain.PasoImagen, domain.PasoCopia,
		domain.PasoPintura, domain.PasoAntes, domain.PasoTrazado:
		k.clase = pone
	case domain.PasoDesenfoque, domain.PasoMovimiento, domain.PasoPixelar, domain.PasoBokeh, domain.PasoRadial,
		domain.PasoRelieve, domain.PasoBordes, domain.PasoDeformar:
		k.clase = mueve
	}
	if p.Mezcla == "borrar" {
		k.clase = borra
	}
	k.conFusion(p.Fusion)
	k.quietos = quietosDe(p)
	donde := []alfa{}
	// La máscara de una copia es lo que se copia, y no dónde se nota.
	if p.Mascara != nil && p.Tipo != domain.PasoCopia {
		f, antes := q.mascaraDe(p.Mascara)
		donde, k.antes = append(donde, f), antes
		k.pesa += pesoDe(p.Mascara)
	}
	switch p.Tipo {
	case domain.PasoRampa:
		if len(p.Paradas) > 0 {
			color, en := paradasDe(p.Paradas), rampaDe(p.Params, q.w, q.h)
			donde = append(donde, func(_ *rgb, x, y int) float64 { _, a := color(en(x, y)); return a })
			break
		}
		en, o0, o1 := rampaDe(p.Params, q.w, q.h), p.Params["o0"], p.Params["o1"]
		donde = append(donde, func(_ *rgb, x, y int) float64 { return o0 + (o1-o0)*en(x, y) })
	case domain.PasoForma, domain.PasoTexto:
		puesto, pinta, pesa := encimaDe(q.parar, p, q.w, q.h)
		donde, k.pesa = append(donde, puesto), k.pesa+pesa
		if pinta != nil {
			k.hacer = pinta
		}
	case domain.PasoCopia, domain.PasoPintura:
		m := &image.NRGBA{}
		pone := q.copiada
		if p.Tipo == domain.PasoPintura {
			pone = q.pintada
		}
		k.antes = append(k.antes, func(img *image.NRGBA) { *m = *pone(img, p) })
		pinta, puesto := delLienzo(m, 1)
		k.hacer, donde, k.pesa = pinta, append(donde, puesto), k.pesa+8*q.w*q.h
	case domain.PasoAntes:
		m := &image.NRGBA{}
		k.monta = func() { *m = *q.comoAntes(p) }
		pinta, puesto := delLienzo(m, 1)
		k.hacer, donde, k.pesa = pinta, append(donde, puesto), k.pesa+4*q.w*q.h
	case domain.PasoTrazado:
		m := &image.NRGBA{}
		k.monta = func() { *m = *q.trazada(p) }
		pinta, puesto := delLienzo(m, 1)
		caja := q.cajaDe(p)
		k.hacer, donde, k.pesa = pinta, append(donde, puesto), k.pesa+4*caja.Dx()*caja.Dy()
	case domain.PasoImagen, domain.PasoAplicar:
		if k.alrededor != nil || (p.Tipo == domain.PasoAplicar && p.Foto == "") {
			break
		}
		m := &image.NRGBA{}
		k.monta = func() {
			if p.Tipo == domain.PasoImagen {
				*m = *q.puesta(p)
			} else if otra := q.enElMarco(p, int(p.Params["encaje"])); otra != nil {
				*m = *otra
			}
		}
		pinta, puesto := delLienzo(m, 1)
		caja := q.cajaDe(p)
		k.hacer, donde, k.pesa = pinta, append(donde, puesto), k.pesa+4*caja.Dx()*caja.Dy()
	}
	k.donde = conOpacidad(donde, opacidadDe(p)*interiorDe(p))
	return k
}

// conOpacidad junta dónde se nota una capa, dos sitios como mucho, con lo que se nota; `nil`, en todo.
func conOpacidad(donde []alfa, op float64) alfa {
	switch {
	case len(donde) == 1:
		return func(c *rgb, x, y int) float64 { return donde[0](c, x, y) * op }
	case len(donde) == 2:
		return func(c *rgb, x, y int) float64 { return donde[0](c, x, y) * donde[1](c, x, y) * op }
	case op != 1:
		return func(*rgb, int, int) float64 { return op }
	}
	return nil
}

// quietosDe son los canales que la capa deja como están.
func quietosDe(p domain.Paso) (q [3]bool) {
	if toca, hay := p.Params["canales"]; hay {
		for i := range q {
			q[i] = int(toca)&(1<<i) == 0
		}
	}
	return q
}

// interiorDe es la opacidad de lo que pone la capa, sin contar sus efectos.
func interiorDe(p domain.Paso) float64 {
	if v, ok := p.Params["interior"]; ok {
		return v
	}
	return 1
}

// conFusion pone la gamma y los rangos de fusión.
func (k *capa) conFusion(f *domain.Fusion) {
	if f == nil {
		return
	}
	if f.Gamma != 0 && f.Gamma != 2.2 {
		k.gamma = 2.2 / f.Gamma
	}
	var de []func(base, capa *rgb) float64
	for _, r := range f.Rangos {
		tono := func(c *rgb) float64 { return luminancia(c[0], c[1], c[2]) }
		if r.Canal > 0 {
			tono = func(c *rgb) float64 { return c[r.Canal-1] }
		}
		if en := curvaEn(r.Capa, r.Suave); en != nil {
			de = append(de, func(_, capa *rgb) float64 { return en(tono(capa)) })
		}
		if en := curvaEn(r.Fondo, r.Suave); en != nil {
			de = append(de, func(base, _ *rgb) float64 { return en(tono(base)) })
		}
	}
	if len(de) > 0 {
		k.rangos = func(base, capa *rgb) float64 {
			a := 1.0
			for _, f := range de {
				a *= f(base, capa)
			}
			return a
		}
	}
}

// curvaEn lee una curva de puntos, a rectas o suave; nil si no hay.
func curvaEn(puntos []float64, suaves bool) func(float64) float64 {
	if len(puntos) < 4 {
		return nil
	}
	if suaves {
		tabla := TablaDeCurva(puntos)
		return func(v float64) float64 { return enTabla(tabla, v) }
	}
	return func(v float64) float64 {
		n := len(puntos)
		if v <= puntos[0] {
			return puntos[1]
		}
		for i := 2; i < n; i += 2 {
			if v <= puntos[i] {
				return puntos[i-1] + (puntos[i+1]-puntos[i-1])*(v-puntos[i-2])/(puntos[i]-puntos[i-2])
			}
		}
		return puntos[n-1]
	}
}

func enTabla(tabla []float64, v float64) float64 {
	z := clamp01(v) * float64(len(tabla)-1)
	k := min(int(z), len(tabla)-2)
	return tabla[k] + (tabla[k+1]-tabla[k])*(z-float64(k))
}

// compuesta pinta una capa que necesita su lienzo: un grupo, una con otras recortadas a ella
// (`encima`), o una con efectos.
func (q *pintor) compuesta(img *image.NRGBA, p domain.Paso, encima []domain.Paso, fija bool) {
	marco := capa{clase: pone, mezcla: mezclaDe(p.Mezcla), quietos: quietosDe(p)}
	deja := p.Tipo == domain.PasoGrupo && p.Mezcla == "" && len(p.Efectos) == 0 && len(encima) == 0
	if deja && p.Mascara == nil && p.Fusion == nil && opacidadDe(p)*interiorDe(p) >= 1 && marco.quietos == ([3]bool{}) {
		q.lista(img, p.Pasos, fija)
		return
	}
	// Dónde se nota la capa: su máscara mira lo que hay DEBAJO, como la de cualquier otra.
	marco.conFusion(p.Fusion)
	var tapa alfa
	if !miraLoSuyo(p) {
		tapa = q.tapaDe(img, p)
	}
	if deja || !p.EsContenido() {
		// Lo que hay, ya cambiado, se funde con lo que había.
		otra, soltar := q.lienzos.copia(img, img.Rect)
		defer soltar()
		q.cambiar(otra, p, deja, fija)
		q.lista(otra, encima, true) // de un grupo que deja pasar no hay nada recortado
		marco.clase, marco.hacer = mueve, func(c, b *rgb, _, _ int) { *c = *b }
		donde := []alfa{tapa}
		if tapa == nil {
			donde = nil
		}
		marco.donde = conOpacidad(donde, opacidadDe(p)*interiorDe(p))
		pasada(img, otra, []capa{marco}, fija)
		return
	}
	caja := q.lienzoDe(img, p, encima)
	if caja.Empty() {
		return
	}
	suyo, soltar := q.lienzos.nuevo(caja)
	defer soltar()
	if p.Tipo == domain.PasoGrupo {
		q.lista(suyo, p.Pasos, false)
	} else {
		sola := []capa{q.capaDe(desnuda(p))}
		for _, f := range sola[0].antes {
			f(img)
		}
		montar(sola)
		pasada(suyo, nil, sola, false)
		q.soltarHojas()
	}
	if q.parar() != nil {
		return
	}
	if miraLoSuyo(p) {
		q.suya = suyo
		tapa = q.tapaDe(img, p)
		q.suya = nil
	}
	if tapa != nil {
		recortarPor(suyo, img, tapa)
	}
	conCobertura(suyo, p.Fusion)
	if len(encima) > 0 {
		q.lista(suyo, encima, true)
	}
	q.fundirCon(img, suyo, p, marco, opacidadDe(p), fija)
}

// tapaDe es la máscara de una capa, mirando lo que hay en `img`; `nil`, si se nota en todo.
func (q *pintor) tapaDe(img *image.NRGBA, p domain.Paso) alfa {
	if p.Mascara == nil || p.Tipo == domain.PasoCopia {
		return nil
	}
	tapa, antes := q.mascaraDe(p.Mascara)
	for _, f := range antes {
		f(img)
	}
	return tapa
}

// cambiar le hace a `img` lo que diga una capa que trabaja con lo de debajo. `deja` es un grupo que
// deja pasar.
func (q *pintor) cambiar(img *image.NRGBA, p domain.Paso, deja, fija bool) {
	switch {
	case deja:
		q.lista(img, p.Pasos, fija)
	case p.Tipo == domain.PasoSeparacion:
		q.separada(img, p)
	case p.Tipo == domain.PasoProyeccion:
		q.proyectada(img, p)
	default:
		q.lista(img, []domain.Paso{desnuda(p)}, true)
	}
}

// lienzoDe es lo que puede llegar a ocupar una capa, con sus efectos.
func (q *pintor) lienzoDe(img *image.NRGBA, p domain.Paso, encima []domain.Paso) image.Rectangle {
	caja := img.Rect
	if !miraLoSuyo(p) && !hayQueMiren(encima) {
		caja = q.cajaDe(p).Intersect(caja)
	}
	return caja.Inset(-margenDe(p.Efectos, float64(max(q.w, q.h)))).Intersect(img.Rect)
}

// desnuda es la capa sin nada de lo que se le hace después.
func desnuda(p domain.Paso) domain.Paso {
	if p.Tipo != domain.PasoCopia {
		p.Mascara = nil
	}
	p.Mezcla, p.Fusion, p.Efectos, p.Recorta = "", nil, nil, false
	params := make(map[string]float64, len(p.Params))
	for n, v := range p.Params {
		if n != "opacidad" && n != "interior" && n != "canales" {
			params[n] = v
		}
	}
	p.Params = params
	return p
}

// hayQueMiren dice si alguna mira la imagen entera, y no le vale el trozo de la de debajo.
func hayQueMiren(pasos []domain.Paso) bool {
	for _, p := range pasos {
		if miraEntera(p.Mascara) {
			return true
		}
		switch p.Tipo {
		case domain.PasoClaridad, domain.PasoTextura, domain.PasoNeblina, domain.PasoRuido, domain.PasoNitidez,
			domain.PasoDesenfoque, domain.PasoMovimiento, domain.PasoAlto, domain.PasoResplandor, domain.PasoPixelar,
			domain.PasoBokeh, domain.PasoRadial, domain.PasoRelieve, domain.PasoBordes, domain.PasoDeformar, domain.PasoHalos,
			domain.PasoLucesYSombras, domain.PasoMediana, domain.PasoBilateral, domain.PasoExtremo, domain.PasoPolvo,
			domain.PasoMatriz, domain.PasoFrecuencias, domain.PasoDesentrelazar, domain.PasoDifundir, domain.PasoProfundidad,
			domain.PasoCampo, domain.PasoAfin, domain.PasoCizalla, domain.PasoPolar, domain.PasoEspejos, domain.PasoDesplazar,
			domain.PasoEcuaciones, domain.PasoProcedural, domain.PasoVoronoi, domain.PasoTramado, domain.PasoIluminacion,
			domain.PasoAplicar, domain.PasoRetoque, domain.PasoSeparacion, domain.PasoCopia, domain.PasoProyeccion,
			domain.PasoMalla, domain.PasoPlanos, domain.PasoEsfera, domain.PasoAnclas:
			return true
		case domain.PasoGrupo:
			if hayQueMiren(p.Pasos) {
				return true
			}
		}
	}
	return false
}

// recortarPor deja de un lienzo lo que diga `tapa`, que mira el color de `debajo`.
func recortarPor(m, debajo *image.NRGBA, tapa alfa) {
	r := m.Rect
	porFilas(r.Dy(), func(fila int) {
		y := r.Min.Y + fila
		for x := r.Min.X; x < r.Max.X; x++ {
			o := m.PixOffset(x, y)
			if m.Pix[o+3] == 0 {
				continue
			}
			q := debajo.Pix[debajo.PixOffset(x, y):]
			c := rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}
			m.Pix[o+3] = a8(float64(m.Pix[o+3]) / 255 * tapa(&c, x, y))
		}
	})
}

// conCobertura cambia lo que tapa cada punto de un lienzo, según la curva de su fusión.
func conCobertura(m *image.NRGBA, f *domain.Fusion) {
	if f == nil {
		return
	}
	if en := curvaEn(f.Cobertura, false); en != nil {
		recortarPor(m, m, func(_ *rgb, x, y int) float64 {
			a := float64(m.Pix[m.PixOffset(x, y)+3]) / 255
			return en(a) / max(a, 1e-6)
		})
	}
}

// delLienzo es la capa que pone `m` donde está.
func delLienzo(m *image.NRGBA, op float64) (operacion, alfa) {
	return func(c, _ *rgb, x, y int) {
			q := m.Pix[m.PixOffset(x, y):]
			*c = rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}
		}, func(_ *rgb, x, y int) float64 {
			if !(image.Point{X: x, Y: y}).In(m.Rect) {
				return 0
			}
			return float64(m.Pix[m.PixOffset(x, y)+3]) / 255 * op
		}
}

// sinSitio le da a un filtro la imagen como si empezara en 0, 0, que es como la entienden todos.
func sinSitio(img *image.NRGBA, f func(*image.NRGBA) *image.NRGBA) *image.NRGBA {
	enCero := *img
	enCero.Rect = image.Rect(0, 0, img.Rect.Dx(), img.Rect.Dy())
	vista := *f(&enCero)
	vista.Rect = img.Rect
	return &vista
}

// conAlfa aplica a una imagen con transparencia un filtro que no sabe de ella: el color va
// multiplicado por su opacidad, y la opacidad, como otra imagen.
func (a *almacen) conAlfa(img *image.NRGBA, f func(*image.NRGBA) *image.NRGBA) *image.NRGBA {
	if img.Opaque() {
		return sinSitio(img, f)
	}
	r := img.Rect
	enCero := *img
	enCero.Rect = image.Rect(0, 0, r.Dx(), r.Dy())
	color, soltarColor := a.nuevo(enCero.Rect)
	defer soltarColor()
	for o := 0; o < len(img.Pix); o += 4 {
		q := uint32(img.Pix[o+3])
		for c := range 3 {
			color.Pix[o+c] = uint8((uint32(img.Pix[o+c])*q + 127) / 255) //nolint:gosec // cabe: es de 0 a 255
		}
		color.Pix[o+3] = 255
	}
	// Se guarda en el mismo lienzo y no aparte: así solo hay un filtrado en memoria a la vez.
	if m := f(color); m != color {
		copy(color.Pix, m.Pix)
	}
	tapa, soltarTapa := a.nuevo(enCero.Rect)
	defer soltarTapa()
	for o := 0; o < len(img.Pix); o += 4 {
		q := img.Pix[o+3]
		tapa.Pix[o], tapa.Pix[o+1], tapa.Pix[o+2], tapa.Pix[o+3] = q, q, q, 255
	}
	m := f(tapa)
	if m == tapa {
		m = copia(tapa)
	}
	for o := 0; o < len(m.Pix); o += 4 {
		q := uint32(m.Pix[o])
		m.Pix[o+3] = m.Pix[o]
		for c := range 3 {
			if q == 0 {
				m.Pix[o+c] = 0
				continue
			}
			m.Pix[o+c] = uint8(min(255, (uint32(color.Pix[o+c])*255+q/2)/q)) //nolint:gosec // recortado a un byte
		}
	}
	m.Rect = r
	return m
}
