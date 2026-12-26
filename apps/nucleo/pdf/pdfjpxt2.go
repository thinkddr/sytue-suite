// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Tier-2: de los paquetes del codestream a los datos de cada code-block.
//
// Esto es la contabilidad del formato. Una imagen JPEG 2000 está partida en
// tiles, cada tile en componentes, cada componente en resoluciones, cada
// resolución en precintos y subbandas, y cada subbanda en code-blocks; todo eso
// se entrelaza en PAQUETES —uno por capa, resolución, componente y precinto—
// cuyo orden lo decide la progresión de la cabecera, o una lista de ellas (POC).
//
// La regla que manda aquí es que un paquete leído en el orden equivocado no da
// error: da bytes de otro bloque, y la imagen sale con ruido bien repartido.
// Por eso cada coordenada sale de las fórmulas de la norma (§B.5–§B.12) y no de
// «la mitad» a ojo.
package pdf

import (
	"fmt"
	"sort"
)

// Estilos de code-block (byte SPcod, tabla A.19).
const (
	cbBypass    = 0x01 // las pasadas de significancia y refinamiento van en crudo
	cbReset     = 0x02 // los contextos vuelven al estado inicial en cada pasada
	cbTermall   = 0x04 // cada pasada termina su propio segmento
	cbCausal    = 0x08 // contextos causales en vertical
	cbSegmentos = 0x20 // símbolo de segmentación al final de cada limpieza
)

// tileDec es un tile mientras se decodifica.
type tileDec struct {
	img                *imagenJPX
	tile               *tileJPX
	tx0, ty0, tx1, ty1 int
	tcs                []*tcJPX
	capas, progresion  int
	mct, sop, eph      bool
	pocs               []cambioProgresion
	// truncado dice que los datos se acabaron antes que los paquetes: lo que
	// llegó se pinta y el resto se deja a cero.
	truncado bool
}

// tcJPX es una componente de un tile.
type tcJPX struct {
	c                 int
	comp              componenteJPX
	est               estiloCodigo
	q                 cuantificacionJPX
	roi               int
	x0, y0, x1, y1    int
	res               []*resJPX
	reduccion         int
	buf32             []int32   // coeficientes de la 5/3
	bufF              []float32 // coeficientes de la 9/7
	anchoBuf, altoBuf int
}

// resJPX es una resolución de una componente.
type resJPX struct {
	x0, y0, x1, y1 int
	ppx, ppy       int
	npx, npy       int
	bandas         []*bandaJPX
	precintos      []precintoJPX
	// siguiente es la próxima capa de cada precinto: un paquete ya leído en un
	// tramo anterior del POC no se vuelve a leer.
	siguiente []int
}

// bandaJPX es una subbanda con su rejilla de code-blocks.
type bandaJPX struct {
	tipo           int // bandaLL, bandaHL, bandaLH, bandaHH
	x0, y0, x1, y1 int
	xcb, ycb       int // exponentes efectivos del code-block
	cbx0, cby0     int
	ncbx, ncby     int
	bloques        []bloqueCodigo
	mb             int     // bits de magnitud (Mb)
	delta          float32 // paso de cuantificación
	offX, offY     int     // dónde cae en el búfer del tile-componente
}

// precintoJPX guarda, por subbanda, qué code-blocks caen en el precinto y sus
// dos árboles de etiquetas.
type precintoJPX struct {
	bandas []precintoBanda
}

type precintoBanda struct {
	cbx0, cby0, ncx, ncy int
	incl, ceros          *tagTree
}

// bloqueCodigo es un code-block: dónde cae y qué le ha llegado.
type bloqueCodigo struct {
	x0, y0, x1, y1 int
	incluido       bool
	planosCero     int
	// lblock es el número de bits con que se codifica la longitud, y CRECE a lo
	// largo de las capas. Empezar de cero en cada capa lee longitudes absurdas.
	lblock    int
	pasadas   int
	segmentos []segmentoCB
}

// segmentoCB es un segmento de palabra de código: lo que el codificador terminó
// de una vez. Sin estilos es uno solo; con TERMALL, uno por pasada.
type segmentoCB struct {
	datos   []byte
	pasadas int
	max     int
}

// Las bandas de detalle, en el orden en que van dentro de una resolución.
var bandasDeDetalle = [3]int{bandaHL, bandaLH, bandaHH}

// nuevoTileDec monta la geometría del tile `t`.
func (img *imagenJPX) nuevoTileDec(t, reduccion int) (*tileDec, error) {
	p, q := t%img.tilesX, t/img.tilesX
	td := &tileDec{
		img:  img,
		tile: img.tiles[t],
		tx0:  max(img.tileX0+p*img.tileAncho, img.x0),
		ty0:  max(img.tileY0+q*img.tileAlto, img.y0),
		tx1:  min(img.tileX0+(p+1)*img.tileAncho, img.xsiz),
		ty1:  min(img.tileY0+(q+1)*img.tileAlto, img.ysiz),
	}
	cab := &td.tile.cab
	general := &img.principal
	if cab.hayCOD {
		general = cab
	}
	td.capas, td.progresion = general.capas, general.progresion
	td.mct, td.sop, td.eph = general.mct, general.sop, general.eph
	td.pocs = img.principal.pocs
	if len(cab.pocs) > 0 {
		td.pocs = cab.pocs
	}
	paquetes := 0
	for c := range img.comps {
		tc, err := td.nuevoTC(c, reduccion)
		if err != nil {
			return nil, err
		}
		td.tcs = append(td.tcs, tc)
		for _, r := range tc.res {
			paquetes += r.npx * r.npy
		}
	}
	if paquetes*td.capas > maxJPXPaquetes {
		return nil, fmt.Errorf("jpx: %d paquetes en un tile", paquetes*td.capas)
	}
	return td, nil
}

// estiloDe aplica las precedencias de COD/COC para la componente c.
func (td *tileDec) estiloDe(c int) estiloCodigo {
	cab, pr := &td.tile.cab, &td.img.principal
	if e, ok := cab.cocs[c]; ok {
		return e
	}
	if cab.hayCOD {
		return cab.cod
	}
	if e, ok := pr.cocs[c]; ok {
		return e
	}
	return pr.cod
}

// cuantificacionDe hace lo mismo con QCD/QCC.
func (td *tileDec) cuantificacionDe(c int) cuantificacionJPX {
	cab, pr := &td.tile.cab, &td.img.principal
	if q, ok := cab.qccs[c]; ok {
		return q
	}
	if cab.hayQCD {
		return cab.qcd
	}
	if q, ok := pr.qccs[c]; ok {
		return q
	}
	return pr.qcd
}

// nuevoTC monta las resoluciones, subbandas, precintos y code-blocks de una
// componente del tile.
func (td *tileDec) nuevoTC(c, reduccion int) (*tcJPX, error) {
	comp := td.img.comps[c]
	tc := &tcJPX{
		c: c, comp: comp, est: td.estiloDe(c), q: td.cuantificacionDe(c),
		x0: ceilDiv(td.tx0, comp.dx), y0: ceilDiv(td.ty0, comp.dy),
		x1: ceilDiv(td.tx1, comp.dx), y1: ceilDiv(td.ty1, comp.dy),
	}
	if v, ok := td.tile.cab.rgn[c]; ok {
		tc.roi = v
	} else {
		tc.roi = td.img.principal.rgn[c]
	}
	tc.reduccion = min(reduccion, tc.est.niveles)
	nl := tc.est.niveles
	for r := 0; r <= nl; r++ {
		res, err := tc.nuevaRes(r)
		if err != nil {
			return nil, err
		}
		tc.res = append(tc.res, res)
	}
	return tc, nil
}

func (tc *tcJPX) nuevaRes(r int) (*resJPX, error) {
	nl := tc.est.niveles
	d := nl - r
	res := &resJPX{
		x0: ceilDivPot(tc.x0, d), y0: ceilDivPot(tc.y0, d),
		x1: ceilDivPot(tc.x1, d), y1: ceilDivPot(tc.y1, d),
	}
	res.ppx, res.ppy = tc.est.precinto(r)
	if res.x1 > res.x0 {
		res.npx = ceilDivPot(res.x1, res.ppx) - floorDiv(res.x0, 1<<uint(res.ppx))
	}
	if res.y1 > res.y0 {
		res.npy = ceilDivPot(res.y1, res.ppy) - floorDiv(res.y0, 1<<uint(res.ppy))
	}
	if res.npx*res.npy > maxJPXPaquetes {
		return nil, fmt.Errorf("jpx: %d×%d precintos", res.npx, res.npy)
	}
	if r == 0 {
		res.bandas = []*bandaJPX{tc.nuevaBanda(bandaLL, r, nl)}
	} else {
		for _, tipo := range bandasDeDetalle {
			res.bandas = append(res.bandas, tc.nuevaBanda(tipo, r, nl-r+1))
		}
	}
	res.siguiente = make([]int, res.npx*res.npy)
	res.precintos = make([]precintoJPX, res.npx*res.npy)
	for k := range res.precintos {
		pr, err := tc.nuevoPrecinto(res, r, k)
		if err != nil {
			return nil, err
		}
		res.precintos[k] = pr
	}
	return res, nil
}

// nuevaBanda calcula una subbanda con las fórmulas de §B.5: el «−2^(nb−1)» es
// lo que coloca cada banda de detalle en su sitio, y sin él la imagen sale
// desplazada medio píxel por nivel.
func (tc *tcJPX) nuevaBanda(tipo, r, nb int) *bandaJPX {
	xo, yo := 0, 0
	if tipo == bandaHL || tipo == bandaHH {
		xo = 1
	}
	if tipo == bandaLH || tipo == bandaHH {
		yo = 1
	}
	pot := 1 << uint(nb)
	medio := pot / 2
	b := &bandaJPX{
		tipo: tipo,
		x0:   ceilDiv(tc.x0-medio*xo, pot), y0: ceilDiv(tc.y0-medio*yo, pot),
		x1: ceilDiv(tc.x1-medio*xo, pot), y1: ceilDiv(tc.y1-medio*yo, pot),
	}
	ppx, ppy := tc.est.precinto(r)
	if r > 0 {
		ppx, ppy = max(ppx-1, 0), max(ppy-1, 0)
	}
	b.xcb, b.ycb = min(tc.est.xcb, ppx), min(tc.est.ycb, ppy)
	if b.x1 > b.x0 && b.y1 > b.y0 {
		b.cbx0, b.cby0 = floorDiv(b.x0, 1<<uint(b.xcb)), floorDiv(b.y0, 1<<uint(b.ycb))
		b.ncbx = ceilDivPot(b.x1, b.xcb) - b.cbx0
		b.ncby = ceilDivPot(b.y1, b.ycb) - b.cby0
		b.bloques = make([]bloqueCodigo, b.ncbx*b.ncby)
		for j := 0; j < b.ncby; j++ {
			for i := 0; i < b.ncbx; i++ {
				bx, by := (b.cbx0+i)<<uint(b.xcb), (b.cby0+j)<<uint(b.ycb)
				b.bloques[j*b.ncbx+i] = bloqueCodigo{
					x0: max(b.x0, bx), y0: max(b.y0, by),
					x1: min(b.x1, bx+1<<uint(b.xcb)), y1: min(b.y1, by+1<<uint(b.ycb)),
					// Arranca en 3 por norma (§B.10.7.1).
					lblock: 3,
				}
			}
		}
	}
	tc.cuantificar(b, r, nb)
	return b
}

// cuantificar fija Mb y el paso Δb de la subbanda (§E.1).
//
// Con el estilo derivado solo viaja el par de la LL y el resto se deduce:
// εb = ε0 − NL + nb. Con el expuesto hay uno por subbanda, en el orden LL y
// luego HL, LH, HH de cada resolución.
func (tc *tcJPX) cuantificar(b *bandaJPX, r, nb int) {
	q := tc.q
	idx := 0
	if r > 0 {
		idx = 1 + 3*(r-1) + (b.tipo - 1)
	}
	var paso pasoCuantificacion
	if q.estilo == 1 {
		paso = q.pasos[0]
		paso.exp = paso.exp - tc.est.niveles + nb
	} else {
		paso = q.pasos[min(idx, len(q.pasos)-1)]
	}
	b.mb = q.guarda + paso.exp - 1
	// La ganancia de la subbanda: cada filtro paso alto duplica el rango.
	ganancia := map[int]int{bandaLL: 0, bandaHL: 1, bandaLH: 1, bandaHH: 2}[b.tipo]
	rb := tc.comp.bits + ganancia
	b.delta = float32(pot2(rb-paso.exp) * (1 + float64(paso.mant)/2048))
}

func pot2(e int) float64 {
	v := 1.0
	for ; e > 0; e-- {
		v *= 2
	}
	for ; e < 0; e++ {
		v /= 2
	}
	return v
}

// nuevoPrecinto reparte los code-blocks de cada subbanda en el precinto k.
func (tc *tcJPX) nuevoPrecinto(res *resJPX, r, k int) (precintoJPX, error) {
	ipx := floorDiv(res.x0, 1<<uint(res.ppx)) + k%res.npx
	ipy := floorDiv(res.y0, 1<<uint(res.ppy)) + k/res.npx
	ppx, ppy := res.ppx, res.ppy
	if r > 0 {
		ppx, ppy = max(ppx-1, 0), max(ppy-1, 0)
	}
	var pr precintoJPX
	for _, b := range res.bandas {
		var pb precintoBanda
		if b.ncbx > 0 && b.ncby > 0 {
			i0 := max(b.cbx0, (ipx<<uint(ppx))>>uint(b.xcb))
			i1 := min(b.cbx0+b.ncbx, ((ipx+1)<<uint(ppx))>>uint(b.xcb))
			j0 := max(b.cby0, (ipy<<uint(ppy))>>uint(b.ycb))
			j1 := min(b.cby0+b.ncby, ((ipy+1)<<uint(ppy))>>uint(b.ycb))
			if i1 > i0 && j1 > j0 {
				pb = precintoBanda{cbx0: i0, cby0: j0, ncx: i1 - i0, ncy: j1 - j0}
				var err error
				if pb.incl, err = nuevoTagTree(pb.ncx, pb.ncy); err != nil {
					return pr, err
				}
				if pb.ceros, err = nuevoTagTree(pb.ncx, pb.ncy); err != nil {
					return pr, err
				}
			}
		}
		pr.bandas = append(pr.bandas, pb)
	}
	return pr, nil
}

// leerPaquetes recorre todos los paquetes del tile en el orden de su
// progresión y reparte los bytes a los code-blocks.
func (td *tileDec) leerPaquetes() {
	cuerpo := nuevoLectorBitsJPX(td.tile.datos)
	cab := cuerpo
	if td.tile.aparte {
		cab = nuevoLectorBitsJPX(td.tile.cabecerasDePaquete())
	}
	td.recorrer(func(capa, r, c, p int) bool {
		if !td.leerPaquete(cab, cuerpo, td.tcs[c], r, p, capa) {
			td.truncado = true
			return false
		}
		return true
	})
}

// recorrer llama a f con cada paquete (capa, resolución, componente, precinto)
// en el orden del tile, hasta que f devuelve false.
func (td *tileDec) recorrer(f func(capa, r, c, p int) bool) {
	tramos := td.pocs
	if len(tramos) == 0 {
		tramos = []cambioProgresion{{rs: 0, cs: 0, lye: td.capas, re: maxJPXNiveles + 1, ce: len(td.tcs), orden: td.progresion}}
	}
	for _, t := range tramos {
		t.lye = min(t.lye, td.capas)
		t.ce = min(t.ce, len(td.tcs))
		t.re = min(t.re, maxJPXNiveles+1)
		if !td.recorrerTramo(t, f) {
			return
		}
	}
}

// visitar lee el paquete si le toca: el siguiente de su precinto.
func (td *tileDec) visitar(capa, r, c, p int, f func(capa, r, c, p int) bool) bool {
	res := td.tcs[c].res[r]
	if res.siguiente[p] != capa {
		return true
	}
	res.siguiente[p]++
	return f(capa, r, c, p)
}

func (td *tileDec) recorrerTramo(t cambioProgresion, f func(capa, r, c, p int) bool) bool {
	switch t.orden {
	case 0: // LRCP
		for l := 0; l < t.lye; l++ {
			for r := t.rs; r < t.re; r++ {
				if !td.recorrerCP(t, l, r, f) {
					return false
				}
			}
		}
		return true
	case 1: // RLCP
		for r := t.rs; r < t.re; r++ {
			for l := 0; l < t.lye; l++ {
				if !td.recorrerCP(t, l, r, f) {
					return false
				}
			}
		}
		return true
	}
	return td.recorrerPorPosicion(t, f)
}

// recorrerCP es el «componente, precinto» de LRCP y RLCP.
func (td *tileDec) recorrerCP(t cambioProgresion, l, r int, f func(capa, r, c, p int) bool) bool {
	for c := t.cs; c < t.ce; c++ {
		tc := td.tcs[c]
		if r >= len(tc.res) {
			continue
		}
		res := tc.res[r]
		for p := 0; p < res.npx*res.npy; p++ {
			if !td.visitar(l, r, c, p, f) {
				return false
			}
		}
	}
	return true
}

// paqueteEnPosicion es un precinto con su sitio en la rejilla de referencia.
type paqueteEnPosicion struct {
	c, r, p int
	y, x    int64
}

// recorrerPorPosicion hace RPCL, PCRL y CPRL (§B.12.1.3–5).
//
// La norma los describe recorriendo la rejilla de referencia punto a punto y
// visitando un precinto cuando el punto cae en su esquina. Eso es lento con
// precintos pequeños, y es lo mismo que ORDENAR los precintos por esa esquina:
// cada uno aparece una sola vez, en el primer punto que cumple la condición.
func (td *tileDec) recorrerPorPosicion(t cambioProgresion, f func(capa, r, c, p int) bool) bool {
	var lista []paqueteEnPosicion
	for c := t.cs; c < t.ce; c++ {
		tc := td.tcs[c]
		for r := t.rs; r < t.re && r < len(tc.res); r++ {
			res := tc.res[r]
			d := uint(tc.est.niveles - r)
			for p := 0; p < res.npx*res.npy; p++ {
				ipx := int64(floorDiv(res.x0, 1<<uint(res.ppx)) + p%res.npx)
				ipy := int64(floorDiv(res.y0, 1<<uint(res.ppy)) + p/res.npx)
				// La esquina del precinto en la rejilla de referencia; el primero
				// de una fila o columna que empieza a medias se visita en el borde
				// del tile.
				x := ipx << uint(res.ppx)
				if x < int64(res.x0) {
					x = int64(td.tx0)
				} else {
					x = (x << d) * int64(tc.comp.dx)
				}
				y := ipy << uint(res.ppy)
				if y < int64(res.y0) {
					y = int64(td.ty0)
				} else {
					y = (y << d) * int64(tc.comp.dy)
				}
				lista = append(lista, paqueteEnPosicion{c: c, r: r, p: p, y: y, x: x})
			}
		}
	}
	menor := func(a, b paqueteEnPosicion) bool {
		switch t.orden {
		case 2: // RPCL
			return menorTupla([]int64{int64(a.r), a.y, a.x, int64(a.c)}, []int64{int64(b.r), b.y, b.x, int64(b.c)})
		case 3: // PCRL
			return menorTupla([]int64{a.y, a.x, int64(a.c), int64(a.r)}, []int64{b.y, b.x, int64(b.c), int64(b.r)})
		}
		// CPRL
		return menorTupla([]int64{int64(a.c), a.y, a.x, int64(a.r)}, []int64{int64(b.c), b.y, b.x, int64(b.r)})
	}
	sort.SliceStable(lista, func(i, j int) bool { return menor(lista[i], lista[j]) })
	for _, e := range lista {
		for l := 0; l < t.lye; l++ {
			if !td.visitar(l, e.r, e.c, e.p, f) {
				return false
			}
		}
	}
	return true
}

func menorTupla(a, b []int64) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// trozoPaquete es lo que la cabecera promete a un segmento de un bloque.
type trozoPaquete struct {
	b     *bloqueCodigo
	seg   int
	largo int
}

// leerPaquete lee la cabecera de un paquete y reparte su cuerpo. Devuelve false
// si los datos se acabaron.
func (td *tileDec) leerPaquete(cab, cuerpo *lectorBitsJPX, tc *tcJPX, r, p, capa int) bool {
	td.saltarSOP(cuerpo)
	trozos, ok := td.leerCabeceraPaquete(cab, tc, r, p, capa)
	return ok && leerCuerpos(cuerpo, trozos)
}

// saltarSOP salta los seis bytes de un SOP, que van delante de cada paquete y
// no son de nadie.
func (td *tileDec) saltarSOP(l *lectorBitsJPX) {
	if td.sop && l.pos+6 <= len(l.datos) && l.datos[l.pos] == 0xFF && l.datos[l.pos+1] == 0x91 {
		l.pos += 6
	}
}

// leerCabeceraPaquete lee la cabecera de un paquete y dice cuántos bytes de
// cuerpo le tocan a cada segmento.
func (td *tileDec) leerCabeceraPaquete(cab *lectorBitsJPX, tc *tcJPX, r, p, capa int) ([]trozoPaquete, bool) {
	if cab.pos >= len(cab.datos) {
		return nil, false
	}
	res := tc.res[r]
	pr := &res.precintos[p]
	var trozos []trozoPaquete
	// Bit de paquete vacío: un 0 dice que no hay nada y ahí acaba la cabecera.
	if cab.bit() == 1 {
		for k, b := range res.bandas {
			var ok bool
			trozos, ok = td.leerCabeceraBanda(cab, tc, b, &pr.bandas[k], capa, trozos)
			if !ok {
				return nil, false
			}
		}
	}
	cab.alinear()
	if td.eph && cab.pos+2 <= len(cab.datos) && cab.datos[cab.pos] == 0xFF && cab.datos[cab.pos+1] == 0x92 {
		cab.pos += 2
	}
	return trozos, true
}

// leerCuerpos reparte los cuerpos, que van seguidos y en el mismo orden que la
// cabecera. Devuelve false si se acabaron antes de tiempo.
func leerCuerpos(cuerpo *lectorBitsJPX, trozos []trozoPaquete) bool {
	for _, t := range trozos {
		fin := cuerpo.pos + t.largo
		completo := fin <= len(cuerpo.datos)
		if !completo {
			fin = len(cuerpo.datos)
		}
		s := &t.b.segmentos[t.seg]
		s.datos = append(s.datos, cuerpo.datos[cuerpo.pos:fin]...)
		cuerpo.pos = fin
		if !completo {
			return false
		}
	}
	return true
}

// leerCabeceraBanda lee lo que la cabecera dice de los code-blocks de una
// subbanda dentro del precinto.
func (td *tileDec) leerCabeceraBanda(l *lectorBitsJPX, tc *tcJPX, b *bandaJPX, pb *precintoBanda, capa int,
	trozos []trozoPaquete,
) ([]trozoPaquete, bool) {
	for j := 0; j < pb.ncy; j++ {
		for i := 0; i < pb.ncx; i++ {
			bl := &b.bloques[(pb.cby0-b.cby0+j)*b.ncbx+(pb.cbx0-b.cbx0+i)]
			if !bl.incluido {
				// Primera vez: el árbol de inclusión dice si entra en esta capa.
				if _, listo := pb.incl.leer(l, i, j, capa+1); !listo {
					continue
				}
				ceros, ok := leerCeros(l, pb.ceros, i, j)
				if !ok {
					return trozos, false
				}
				bl.incluido, bl.planosCero = true, ceros
			} else if l.bit() == 0 {
				continue // ya incluido antes, pero nada nuevo en esta capa
			}
			n := leerPasadas(l)
			for l.bit() == 1 {
				bl.lblock++
				if bl.lblock > 24 {
					return trozos, false
				}
			}
			bl.pasadas += n
			trozos = bl.repartirPasadas(l, tc.est.estiloCB, n, trozos)
		}
	}
	return trozos, true
}

// repartirPasadas asigna n pasadas nuevas a los segmentos del bloque y lee la
// longitud de cada trozo (§B.10.7.2): con varios segmentos hay una longitud por
// segmento, cada una con Lblock + ⌊log2(pasadas en él)⌋ bits.
func (bl *bloqueCodigo) repartirPasadas(l *lectorBitsJPX, estilo byte, n int, trozos []trozoPaquete) []trozoPaquete {
	for n > 0 {
		k := len(bl.segmentos) - 1
		if k < 0 || bl.segmentos[k].pasadas >= bl.segmentos[k].max {
			previo := 0
			if k >= 0 {
				previo = bl.segmentos[k].max
			}
			bl.segmentos = append(bl.segmentos, segmentoCB{max: maxPasadasSegmento(estilo, k+1, previo)})
			k++
		}
		s := &bl.segmentos[k]
		m := min(n, s.max-s.pasadas)
		largo := int(l.bits(bl.lblock + bitsDe32(m)))
		s.pasadas += m
		n -= m
		trozos = append(trozos, trozoPaquete{b: bl, seg: k, largo: largo})
	}
	return trozos
}

// maxPasadasSegmento dice cuántas pasadas caben en el segmento idx.
//
// Sin estilos, todas en uno. Con TERMALL, una por segmento. Con bypass, el
// primero lleva las diez primeras pasadas (las de los cuatro planos altos, por
// el MQ) y luego se alternan dos en crudo —significancia y refinamiento— y una
// por el MQ —la limpieza—.
func maxPasadasSegmento(estilo byte, idx, previo int) int {
	switch {
	case estilo&cbTermall != 0:
		return 1
	case estilo&cbBypass != 0:
		if idx == 0 {
			return 10
		}
		if previo == 1 || previo == 10 {
			return 2
		}
		return 1
	}
	return 1 << 20
}

// leerCeros lee del tag tree cuántos planos de bits vacíos tiene el bloque.
//
// El valor no está acotado por arriba, así que se sube el tope hasta que cierre
// en vez de leer con un límite inventado.
func leerCeros(l *lectorBitsJPX, t *tagTree, bx, by int) (int, bool) {
	for tope := 1; tope <= 74; tope++ {
		if v, listo := t.leer(l, bx, by, tope); listo {
			return v, true
		}
	}
	return 0, false
}

// leerPasadas decodifica cuántas pasadas de codificación trae el bloque
// (§B.10.6). Es un código de longitud variable, no un número plano.
func leerPasadas(l *lectorBitsJPX) int {
	if l.bit() == 0 {
		return 1
	}
	if l.bit() == 0 {
		return 2
	}
	if v := l.bits(2); v < 3 {
		return 3 + int(v)
	}
	if v := l.bits(5); v < 31 {
		return 6 + int(v)
	}
	return 37 + int(l.bits(7))
}

// bitsDe32 devuelve floor(log2(n)), que es lo que suma a Lblock.
func bitsDe32(n int) int {
	b := 0
	for n > 1 {
		n >>= 1
		b++
	}
	return b
}
