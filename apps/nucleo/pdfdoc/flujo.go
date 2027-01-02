// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Un documento que se reparte en las páginas de sus secciones. Aquí se maqueta de corrido y se pinta;
// en qué página cae cada renglón lo dice folio.Paginar, con las reglas y los casos de la web.

// Flujo es el documento entero.
type Flujo struct {
	Secciones []SeccionFlujo // al menos una
	Bloques   []BloqueFlujo
	Notas     []NotaFlujo // las que llama Fragmento.Nota, la primera con un 1

	Papel  string        // «RRGGBB»; vacío = blanco
	Detras func(f Folio) // lo que va en cada página detrás de su texto: una marca de agua, un borde
}

// SeccionFlujo es una sección con su papel.
type SeccionFlujo struct {
	Folio
	Desde *int // el número de su primera página; nil, sigue la cuenta
	// Banda es el encabezado (o el pie) de la página de ese número, de total; nil si no lleva.
	Banda  func(pie bool, numero, total int, primera bool) *BloqueCuadro
	Lineas numeracion.Lineas // la numeración de sus renglones
}

// BloqueFlujo es un párrafo, un elemento de lista, una tabla, una raya, un cuadro de texto o unas columnas.
type BloqueFlujo struct {
	BloqueCuadro
	Columnas *ColumnasFlujo
	// Salto, si no es "", dice que empieza página, y Seccion, la que empieza (0, ninguna).
	Salto   folio.Salto
	Seccion int
	Solo    bool // no es más que el salto: acaba su página, aunque no lleve nada
	Unido   bool // va con el que le sigue: un título
	Entero  bool // no se parte
	Sueltas bool // al partirse puede dejar un renglón suelto
}

// NotaFlujo es una nota: al pie de la página en la que se la llama o, si es Final, detrás del texto.
type NotaFlujo struct {
	BloqueCuadro // con su número en Etiqueta
	Final        bool
}

// Lo que rodea a un encabezado o a un pie, en puntos: lo que lo separa del texto y, al menos, del borde
// del papel; y su raya con su aire, que dentro del alto mínimo ya cuentan.
const (
	aireBanda    = 2.25
	bordeBanda   = 12.0
	altoBanda    = 15.0
	rellenoBanda = 4.5
	rayaBanda    = 0.75

	tintaRaya     = "0F172A"
	opacidadRaya  = 0.16
	opacidadNotas = 0.4

	anchoRayaNotas = 144.0
	altoRegla      = 0.75
	antesDeRegla   = 12.0
)

// tramoFlujo es un tramo con lo que se pinta de él.
type tramoFlujo struct {
	folio.Tramo
	pasos []paso // los renglones de un párrafo o una raya
	tabla *tablaPuesta
	de, a int // sus filas
	fijas int // las de título que se repiten encima
}

type repartoFlujo struct {
	Flujo
	d      *Doc
	hojas  []folio.Hoja
	trozos []tramoFlujo
	y      float64 // hasta dónde llega lo maquetado, de corrido
	margen float64 // el de debajo del último bloque
	flotan flotantes
	// salto y seccion son los que esperan al siguiente bloque.
	salto   folio.Salto
	seccion int
	en      int // la sección en la que se está

	notas  []notaPuesta
	lineas []lineaPuesta
	paginado
}

// notaPuesta es una nota ya maquetada.
type notaPuesta struct {
	e      *Elem
	en     int // la sección en la que se la llama; -1, en ninguna
	cuerpo colocado
}

// paginado es el reparto, en puntos y con los cortes por su ruta.
type paginado struct {
	folio.Paginado
	base  int                // la primera página del flujo en el documento
	baja  map[string]float64 // lo que baja cada renglón que empieza página
	crece map[string]float64 // y lo que crece cada fila que se parte
}

// Flujo escribe el documento en sus propias páginas.
func (d *Doc) Flujo(f Flujo) {
	if len(f.Secciones) == 0 {
		return
	}
	d.listas = nil
	defer func(alto float64, con bool) { d.altoImagen, d.conTitulos = alto, con }(d.altoImagen, d.conTitulos)
	d.conTitulos = true
	r := &repartoFlujo{Flujo: f, d: d, notas: make([]notaPuesta, len(f.Notas))}
	for i := range r.notas {
		r.notas[i] = notaPuesta{e: &Elem{Tipo: "Note", id: "nota-" + strconv.Itoa(d.nNotas+i+1)}, en: -1}
	}
	d.nNotas += len(r.notas)
	r.hojas = make([]folio.Hoja, len(f.Secciones))
	for i := range f.Secciones {
		r.hojas[i] = d.hojaDe(&f.Secciones[i])
	}
	r.y = r.primeraLinea()
	r.entrar(0)
	for i := range f.Bloques {
		r.bloque(&f.Bloques[i])
	}
	r.maquetarNotas()
	r.repartir()
	r.pintar()
	d.irA(len(d.pages) - 1)
	d.listas, d.y = nil, 0 // lo siguiente, en otra página
}

// hojaDe es el papel de una sección, con el margen que pide cada una de sus bandas.
func (d *Doc) hojaDe(s *SeccionFlujo) folio.Hoja {
	con := func(numero int, primera bool) folio.Margenes {
		lado := func(pie bool, margen float64) float64 {
			if s.Banda == nil {
				return margen
			}
			b := s.Banda(pie, numero, numero, primera)
			if b == nil {
				return margen
			}
			_, alto := d.banda(b, s.Folio)
			return max(margen, alto+aireBanda+bordeBanda)
		}
		return folio.Margenes{Arriba: lado(false, s.Arriba), Abajo: lado(true, s.Abajo)}
	}
	h := folio.Hoja{Margenes: con(101, false), Alto: s.Alto, Desde: s.Desde}
	if par := con(100, false); par != h.Margenes {
		h.Par = &par
	}
	// Sin una banda propia, la primera es una impar o una par como las demás.
	if primera := con(1, true); primera != h.Margenes || con(2, true) != con(100, false) {
		h.Primera = &primera
	}
	return h
}

// banda maqueta un encabezado o un pie, que no son contenido del documento.
func (d *Doc) banda(b *BloqueCuadro, f Folio) (c colocado, alto float64) {
	defer func(mudo bool, h int, alto float64) { d.mudo, d.hUltimo, d.altoImagen = mudo, h, alto }(d.mudo, d.hUltimo, d.altoImagen)
	d.mudo, d.altoImagen = true, f.Alto/2
	ancho, _ := f.Util()
	c = d.colocar(&Elem{Tipo: "Document"}, []BloqueCuadro{*b}, f.Izquierda, max(ancho, 1))
	return c, max(altoBanda, c.alto+rellenoBanda+rayaBanda)
}

// primeraLinea es dónde empieza el texto en la primera página, que es la que mira folio.
func (r *repartoFlujo) primeraLinea() float64 {
	return folio.Paginar(nil, r.hojas, nil, 0).Paginas[0].Arriba
}

// entrar empieza a maquetar en esa sección.
func (r *repartoFlujo) entrar(seccion int) {
	r.en = seccion
	r.d.altoImagen = max(r.util(seccion)-20, 20) // con su renglón
}

// util es el alto que queda para el texto en cualquier página de esa sección.
func (r *repartoFlujo) util(seccion int) float64 {
	h := &r.hojas[seccion]
	arriba, abajo := h.Arriba, h.Abajo
	for _, m := range [2]*folio.Margenes{h.Primera, h.Par} {
		if m != nil {
			arriba, abajo = max(arriba, m.Arriba), max(abajo, m.Abajo)
		}
	}
	return h.Alto - arriba - abajo
}

// caja es dónde empieza el texto de una sección y lo que mide de ancho.
func (r *repartoFlujo) caja(seccion int) (x, ancho float64) {
	f := &r.Secciones[seccion].Folio
	ancho, _ = f.Util()
	return f.Izquierda, max(ancho, 1)
}

func (r *repartoFlujo) bloque(b *BloqueFlujo) {
	if b.Salto != "" {
		r.despejar()
		if b.Solo {
			if b.Seccion > 0 && r.seccion == 0 { // dos seguidos dejan una en blanco; un salto y luego una sección, no
				r.salto = ""
			}
			r.anadir(tramoFlujo{Tramo: folio.Tramo{Y: r.y, Y2: r.y}})
		}
		r.salto = b.Salto
		if b.Seccion > 0 {
			r.seccion = b.Seccion
			r.entrar(b.Seccion)
		}
	}
	x, ancho := r.caja(r.en)
	switch {
	case b.Solo:
	case b.Caja != nil:
		r.d.listas = nil
		r.cuadro(b, x, ancho)
	case b.Columnas != nil:
		r.columnas(b, x, ancho)
	case b.Regla:
		r.d.listas = nil
		r.separar(b.Antes)
		izq, der := r.flotan.franja(r.y, 0, x, x+ancho)
		r.parrafo(r.d.regla(izq, der-izq, opacidadRaya), b)
		r.margen = b.Despues
	case b.Tabla != nil:
		r.d.listas = nil
		r.separar(b.Antes)
		r.despejar()
		r.tabla(b.Tabla, x+b.Sangria, max(ancho-b.Sangria-b.Derecha, 1))
		r.margen = b.Despues
	default:
		antes, previo := r.y, r.margen
		r.separar(b.Antes)
		if r.y < r.flotan.fondo() || hayFlotantes(b.Fragmentos) { // va entero, como en la web
			b.al, b.Entero = &rodeo{flotantes: &r.flotan, y: r.y}, true
		}
		c := r.d.colocarParrafo(r.d.contenedor(), b.BloqueCuadro, x, ancho)
		r.parrafo(c, b)
		r.margen = b.Despues
		if c.alto == 0 { // solo lleva algo que flota: sus márgenes se funden con los de los demás
			r.y, r.margen = antes, max(previo, b.Antes, b.Despues)
		}
	}
}

// despejar baja hasta debajo de lo que flota.
func (r *repartoFlujo) despejar() {
	r.y, r.flotan = max(r.y, r.flotan.fondo()), nil
}

// cuadro maqueta uno de texto. El que flota no ocupa: lo que le sigue empieza donde él y, si no cabe
// en su página, baja con él.
func (r *repartoFlujo) cuadro(b *BloqueFlujo, x, ancho float64) {
	q := b.Caja
	w := r.d.anchoDeCaja(q, ancho)
	if q.Flota == SinFlotar {
		r.separar(q.Margen[0])
		r.despejar()
		if x += q.Margen[3]; q.Centrada {
			x += max(ancho-w, 0)/2 - q.Margen[3]
		}
		c := r.d.caja(r.d.contenedor(), q, x, w)
		b.Entero = b.Entero || c.alto <= r.util(r.en)
		r.parrafo(c, b)
		r.margen = q.Margen[2]
		return
	}
	desde := r.y + r.margen
	f := r.flotan.poner(q.Flota, w+q.Margen[1]+q.Margen[3], 0, desde, x, x+ancho)
	c := colocado{alto: f.y0 - desde + q.Margen[0]}
	c.poner(r.d.caja(r.d.contenedor(), q, f.x0+q.Margen[3], w))
	r.flotan.cerrar(q, f.y0, desde+c.alto)
	t := tramoFlujo{Tramo: r.tramoDe(c.pasos, desde, c.alto), pasos: c.pasos}
	t.Renglones, t.Unido = nil, true // cambia de página con lo que lo rodea
	r.anadir(t)
}

// separar deja el margen de encima de un bloque, que se funde con el de debajo del anterior.
func (r *repartoFlujo) separar(antes float64) {
	r.y += max(antes, r.margen)
	r.margen = 0
}

// anadir pone un tramoFlujo, con el salto que lo esperaba.
func (r *repartoFlujo) anadir(t tramoFlujo) {
	t.Salto, t.Hoja = r.salto, r.seccion
	r.salto, r.seccion = "", 0
	r.trozos = append(r.trozos, t)
}

func (r *repartoFlujo) parrafo(c colocado, b *BloqueFlujo) {
	t := tramoFlujo{Tramo: r.tramoDe(c.pasos, r.y, c.alto), pasos: c.pasos}
	t.Unido, t.Sueltas = b.Unido, b.Sueltas
	if b.Entero {
		t.Renglones = nil
	}
	r.anadir(t)
	r.y += c.alto
}

// tramoDe es el de unos pasos que empiezan en y, con lo que se cita en ellos.
func (r *repartoFlujo) tramoDe(pasos []paso, y, alto float64) folio.Tramo {
	rs := make([]folio.Renglon, len(pasos))
	t := folio.Tramo{Y: y, Y2: y + alto, Renglones: func() []folio.Renglon { return rs }}
	for i, p := range pasos {
		if p.cuelga > 0 { // con una imagen que flota va entero
			t.Y2, t.Renglones = max(t.Y2, y+p.y+p.cuelga), nil
		}
		rs[i] = folio.Renglon{Y: y + p.y, Y2: y + p.y + p.alto + p.debajo}
		for _, l := range p.notas {
			if l.n > len(r.notas) || r.notas[l.n-1].en >= 0 { // de dos llamadas a la misma vale la primera
				continue
			}
			nota := &r.notas[l.n-1]
			nota.en, nota.e.padre = r.en, l.de
			if !r.Notas[l.n-1].Final {
				rs[i].Notas = append(rs[i].Notas, l.n-1)
			}
		}
		t.Notas = append(t.Notas, rs[i].Notas...)
	}
	return t
}

func (d *Doc) regla(x, ancho, opacidad float64) colocado {
	return colocado{alto: altoRegla, pasos: []paso{{alto: altoRegla, nuevo: true, pinta: func(arriba float64) {
		d.artefacto(func(b *strings.Builder) {
			d.lado(b, Borde{Grosor: altoRegla, Color: tintaRaya, Opacidad: opacidad}, x, arriba-altoRegla/2, x+ancho, arriba-altoRegla/2)
		})
	}}}}
}

// tabla maqueta una tabla y la reparte por filas: las que se combinan van juntas si caben en una página.
func (r *repartoFlujo) tabla(t *TablaCuadro, x, ancho float64) {
	d := r.d
	xs := make([]float64, len(t.Columnas)+1)
	xs[0] = x
	for j, c := range t.Columnas {
		xs[j+1] = xs[j] + ancho*c/sumar(t.Columnas)
	}
	p := d.tablaPuesta(d.celdasDe(d.nuevo("Table", d.contenedor(), true), t, xs), len(t.Filas), xs)
	fijas := t.titulos()
	cabecera := sumar(p.alturas[:fijas])
	if p.hasta(fijas) != fijas || cabecera > r.menorHoja()/3 { // unos títulos que se comen la página no se repiten
		cabecera = 0
	}
	p.sueltas(r.util(r.en) - cabecera)
	for i := 0; i < len(t.Filas); {
		fin := p.hasta(i + 1)
		tr := tramoFlujo{tabla: p, de: i, a: fin}
		tr.Y, tr.Y2, tr.Unido = r.y, r.y+sumar(p.alturas[i:fin]), i < fijas
		if i >= fijas && cabecera > 0 {
			tr.Cabecera, tr.fijas = cabecera, fijas
		}
		for _, c := range p.celdas {
			if c.i >= i && c.i < fin {
				tr.Celdas = append(tr.Celdas, r.tramosDeCelda(&c, r.y+sumar(p.alturas[i:c.i])))
			}
		}
		for _, c := range tr.Celdas {
			for _, q := range c {
				tr.Notas = append(tr.Notas, q.Notas...)
			}
		}
		r.anadir(tr)
		r.y = tr.Y2
		i = fin
	}
}

func (r *repartoFlujo) menorHoja() float64 {
	return slices.MinFunc(r.hojas, func(a, b folio.Hoja) int { return cmp.Compare(a.Alto, b.Alto) }).Alto
}

// titulos son las filas de cabecera con las que empieza la tabla, si no lo son todas.
func (t *TablaCuadro) titulos() int {
	n := 0
	for ; n < len(t.Filas)-1; n++ {
		if slices.ContainsFunc(t.Filas[n], func(c CeldaCuadro) bool { return !c.Cubierta && !c.Encabezado }) {
			break
		}
	}
	return n
}

// hasta es la fila en la que acaban las que se combinan con alguna de las n primeras.
func (t *tablaPuesta) hasta(n int) int {
	for cambia := true; cambia; {
		cambia = false
		for _, c := range t.celdas {
			if c.i < n && c.i+c.rs > n {
				n, cambia = c.i+c.rs, true
			}
		}
	}
	return n
}

// sueltas deshace las combinaciones de filas que juntas no caben en una página: cada fila va por su
// cuenta, con lo de la celda en la primera.
func (t *tablaPuesta) sueltas(util float64) {
	for i := 0; i < len(t.alturas); {
		fin := t.hasta(i + 1)
		if fin > i+1 && sumar(t.alturas[i:fin]) > util {
			clear(t.alturas[i:fin])
			for k := range t.celdas {
				if c := &t.celdas[k]; c.i >= i && c.i < fin {
					c.rs = 1
					t.alturas[c.i] = max(t.alturas[c.i], c.alto)
				}
			}
		}
		i = fin
	}
	t.bordes = bordesFundidos(t.celdas)
}

// tramosDeCelda son los bloques de una celda de una fila que empieza en y.
func (r *repartoFlujo) tramosDeCelda(c *celdaColocada, y float64) []folio.Tramo {
	bloques := porBloques(c.dentro.pasos)
	out := make([]folio.Tramo, 0, len(bloques))
	for _, ps := range bloques {
		out = append(out, r.tramoDe(ps, y+c.arriba, ps[len(ps)-1].y+ps[len(ps)-1].alto))
		out[len(out)-1].Y += ps[0].y
	}
	return out
}

// porBloques reparte los pasos por el bloque al que pertenecen.
func porBloques(ps []paso) [][]paso {
	var out [][]paso
	for i, p := range ps {
		if i == 0 || p.nuevo {
			out = append(out, nil)
		}
		out[len(out)-1] = append(out[len(out)-1], p)
	}
	return out
}

// maquetarNotas maqueta las que se llaman: las finales, detrás del texto.
func (r *repartoFlujo) maquetarNotas() {
	d := r.d
	r.despejar()
	primera := true
	var sect *Elem
	for i := range r.notas {
		n := &r.notas[i]
		if n.en < 0 {
			continue
		}
		final := r.Notas[i].Final
		en := n.en
		if final {
			if primera {
				sect = d.nuevo("Sect", d.contenedor(), true)
			}
			en, n.e.padre = r.en, sect
			n.e.registrar()
		}
		x, ancho := r.caja(en)
		n.cuerpo = d.colocarParrafo(n.e, r.Notas[i].BloqueCuadro, x, ancho)
		if !final {
			n.cuerpo.alto += r.Notas[i].Despues
			continue
		}
		if primera {
			primera = false
			r.separar(antesDeRegla)
			r.parrafo(d.regla(x, min(anchoRayaNotas, ancho), opacidadNotas), &BloqueFlujo{Unido: true})
			r.margen = r.Notas[i].Despues
		}
		r.separar(0)
		r.parrafo(n.cuerpo, &BloqueFlujo{})
		r.margen = r.Notas[i].Despues
	}
}

func rutaDe(ruta ...int) string {
	var b strings.Builder
	for _, n := range ruta {
		b.WriteString(strconv.Itoa(n) + ",")
	}
	return b.String()
}

// pxPorPt pasa a px, que es en lo que cuenta folio: lo que ocupa la raya de las notas y lo que un renglón
// puede asomar son medidas suyas.
const pxPorPt = 4.0 / 3

// paginar reparte lo maquetado y apunta los cortes.
func (r *repartoFlujo) paginar() {
	tramos := make([]folio.Tramo, len(r.trozos))
	for i := range r.trozos {
		tramos[i] = r.trozos[i].Tramo
	}
	hojas := slices.Clone(r.hojas)
	for i := range hojas {
		h := &hojas[i]
		h.Alto *= pxPorPt
		h.Margenes = porEscala(h.Margenes, pxPorPt)
		for _, m := range [2]**folio.Margenes{&h.Primera, &h.Par} {
			if *m != nil {
				suyos := porEscala(**m, pxPorPt)
				*m = &suyos
			}
		}
	}
	altos := make([]float64, len(r.notas))
	for i := range r.notas {
		altos[i] = r.notas[i].cuerpo.alto * pxPorPt
	}
	r.paginado = paginado{Paginado: folio.Paginar(enPx(tramos), hojas, altos, 0), baja: map[string]float64{}, crece: map[string]float64{}}
	for i := range r.Paginas {
		p := &r.Paginas[i]
		p.Margenes = porEscala(p.Margenes, 1/pxPorPt)
		p.Y, p.Alto, p.YNotas = p.Y/pxPorPt, p.Alto/pxPorPt, p.YNotas/pxPorPt
	}
	for _, c := range r.Cortes {
		r.baja[rutaDe(append(slices.Clone(c.Ruta), c.Renglon)...)] = c.Baja / pxPorPt
	}
	for _, f := range r.Filas {
		r.crece[rutaDe(f.Ruta...)] = f.Crece / pxPorPt
	}
}

func porEscala(m folio.Margenes, k float64) folio.Margenes {
	return folio.Margenes{Arriba: m.Arriba * k, Abajo: m.Abajo * k}
}

func enPx(ts []folio.Tramo) []folio.Tramo {
	out := slices.Clone(ts)
	for i := range out {
		t := &out[i]
		t.Y, t.Y2, t.Cabecera = t.Y*pxPorPt, t.Y2*pxPorPt, t.Cabecera*pxPorPt
		if rs := t.Renglones; rs != nil {
			t.Renglones = func() []folio.Renglon {
				suyos := slices.Clone(rs())
				for k := range suyos {
					suyos[k].Y, suyos[k].Y2 = suyos[k].Y*pxPorPt, suyos[k].Y2*pxPorPt
				}
				return suyos
			}
		}
		t.Celdas = slices.Clone(t.Celdas)
		for k := range t.Celdas {
			t.Celdas[k] = enPx(t.Celdas[k])
		}
	}
	return out
}

// repartir abre las páginas.
func (r *repartoFlujo) repartir() {
	d := r.d
	r.paginar()
	for i := range r.Paginas {
		p := &r.Paginas[i]
		s := &r.Secciones[p.Hoja]
		f := s.Folio
		f.Alto = p.Alto // lo que no se puede partir ni cabe en una hoja la alarga
		d.abrirFolio(f, "")
		if i == 0 {
			r.base = len(d.pages) - 1
		}
		d.Fondo(0, f.Alto, f.Ancho, f.Alto, r.Papel)
		d.cur.sinPie = true
		if p.Blanca {
			continue
		}
		if r.Detras != nil {
			d.Adorno(func() { r.Detras(f) })
		}
		if s.Banda != nil {
			d.cur.bandas = func(total int) {
				for _, pie := range [2]bool{false, true} {
					if b := s.Banda(pie, p.Numero, total, p.Primera); b != nil {
						d.pintarBanda(b, pie, f, p.Margenes)
					}
				}
			}
		}
	}
}

// pintarBanda pinta un encabezado o un pie en la página en curso, con su raya.
func (d *Doc) pintarBanda(b *BloqueCuadro, pie bool, f Folio, m folio.Margenes) {
	c, alto := d.banda(b, f)
	arriba, texto := f.Alto-m.Arriba+aireBanda+alto, alto-rellenoBanda-rayaBanda-c.alto
	raya, tipo := alto-rayaBanda/2, "Header"
	if pie {
		arriba, texto, raya, tipo = m.Abajo-aireBanda, rellenoBanda+rayaBanda, rayaBanda/2, "Footer"
	}
	d.mudo = true
	d.cur.contenido.WriteString("/Artifact <</Type /Pagination /Subtype /" + tipo + ">> BDC\n")
	c.pintar(arriba - texto)
	d.artefacto(func(s *strings.Builder) {
		d.lado(s, Borde{Grosor: rayaBanda, Color: tintaRaya, Opacidad: opacidadRaya}, f.Izquierda, arriba-raya, f.Ancho-f.Derecha, arriba-raya)
	})
	d.cur.contenido.WriteString("EMC\n")
	d.mudo = false
}

// irA sigue en esa página del documento.
func (d *Doc) irA(i int) {
	if p := d.pages[i]; p != d.cur {
		d.cerrarMC()
		d.cur = p
	}
}

// pintarEn pinta algo cuyo borde de arriba cae en y, contando con todas las páginas seguidas.
func (r *repartoFlujo) pintarEn(y float64, pinta func(arriba float64)) {
	k, arriba := r.sitio(y)
	r.d.irA(r.base + k)
	pinta(arriba)
}

// sitio es la página en la que cae una altura, y su sitio en ella.
func (r *repartoFlujo) sitio(y float64) (pagina int, arriba float64) {
	k := len(r.Paginas) - 1
	for k > 0 && r.Paginas[k].Y > y+0.01 {
		k--
	}
	p := &r.Paginas[k]
	return k, p.Alto - (y - p.Y)
}

func (r *repartoFlujo) pintar() {
	baja := 0.0 // lo que ha bajado el texto hasta aquí
	pagina := 0
	pasar := func(hasta int) { // las notas de una página, al acabarla
		for ; pagina < hasta; pagina++ {
			r.pintarNotas(&r.Paginas[pagina])
		}
	}
	for i := range r.trozos {
		t := &r.trozos[i]
		if t.tabla == nil {
			baja = r.pintarPasos(t.pasos, t.Y+inicioDe(t.pasos), baja, []int{i})
		} else {
			baja = r.pintarFilas(t, baja, i)
		}
		k, _ := r.sitio(t.Y2 + baja - 0.02)
		pasar(k)
	}
	pasar(len(r.Paginas))
	r.numerarLineas()
}

// pintarPasos pinta los renglones de un tramo que empieza en y, cada uno en su página, y devuelve lo que
// ha bajado el último. Detrás del párrafo van en la estructura las notas que llama.
func (r *repartoFlujo) pintarPasos(ps []paso, y, baja float64, ruta []int) float64 {
	y -= inicioDe(ps)
	if len(ps) == 0 {
		return baja + r.baja[rutaDe(append(ruta, 0)...)]
	}
	corte := func(j int) (float64, bool) {
		b, ok := r.baja[rutaDe(append(ruta, j)...)]
		return b, ok
	}
	var abiertos []marcoAbierto
	for j, p := range ps {
		b, cortado := corte(j)
		baja += b
		// Los recuadros que sigue la página, y los que empiezan aquí.
		abiertos = slices.DeleteFunc(abiertos, func(m marcoAbierto) bool { return m.fin <= j })
		nuevos := 0
		if !cortado {
			nuevos = len(abiertos)
		}
		for _, m := range p.marcos {
			abiertos = append(abiertos, marcoAbierto{m, j, min(j+m.n, len(ps))})
		}
		for _, m := range abiertos[nuevos:] {
			k := j
			for k+1 < m.fin {
				if _, otro := corte(k + 1); otro {
					break
				}
				k++
			}
			r.pintarEn(y+p.y+baja, func(arriba float64) {
				abajo := arriba - (ps[k].y + ps[k].alto - p.y)
				if m.de == j {
					arriba += m.antes
				}
				if k == m.fin-1 {
					abajo -= m.despues
				}
				m.pinta(arriba, abajo, m.de == j, k == m.fin-1)
			})
		}
		r.pintarEn(y+p.y+baja, func(arriba float64) { p.pinta(arriba + p.y) })
		if len(ruta) == 1 { // en una tabla no cuentan
			r.apuntarLineas(p.bases, y+p.y+baja)
		}
	}
	r.registrarNotas(ps)
	return baja
}

// marcoAbierto es un recuadro desde su paso hasta antes de fin.
type marcoAbierto struct {
	marco
	de, fin int
}

func inicioDe(ps []paso) float64 {
	if len(ps) == 0 {
		return 0
	}
	return ps[0].y
}

func (r *repartoFlujo) registrarNotas(ps []paso) {
	for _, p := range ps {
		for _, l := range p.notas {
			if l.n <= len(r.notas) && r.notas[l.n-1].e.padre == l.de {
				r.notas[l.n-1].e.registrar()
			}
		}
	}
}

// pintarFilas pinta unas filas de tabla, enteras o partidas, y devuelve lo que ha bajado lo que las sigue.
func (r *repartoFlujo) pintarFilas(t *tramoFlujo, baja float64, i int) float64 {
	suya, cortada := r.baja[rutaDe(i, 0)]
	baja += suya
	if cortada && t.fijas > 0 {
		r.pintarEn(t.Y+baja, func(arriba float64) {
			r.d.Adorno(func() { t.tabla.pintar(r.d, 0, t.fijas, arriba+t.Cabecera) })
		})
	}
	if crece, partida := r.crece[rutaDe(i)]; partida {
		r.pintarPartida(t, baja, crece, i)
		return baja + crece
	}
	r.pintarEn(t.Y+baja, func(arriba float64) { t.tabla.pintar(r.d, t.de, t.a, arriba) })
	for _, c := range t.tabla.celdas {
		if c.i >= t.de && c.i < t.a {
			r.registrarNotas(c.dentro.pasos)
		}
	}
	return baja
}

// pintarPartida pinta una fila que sigue en otras páginas: en cada una, su marco llega hasta lo último que
// lleva.
func (r *repartoFlujo) pintarPartida(t *tramoFlujo, baja, crece float64, i int) {
	primera, _ := r.sitio(t.Y + baja)
	ultima, _ := r.sitio(t.Y2 + baja + crece - 0.02)
	fondos := make([]float64, ultima-primera+1) // por página, hasta dónde llega el texto
	type puesto struct {
		ps   []paso
		y    float64
		ruta []int
		baja float64
	}
	var puestos []puesto
	j := -1
	for _, c := range t.tabla.celdas {
		if c.i < t.de || c.i >= t.a {
			continue
		}
		j++
		suya := baja
		for k, ps := range porBloques(c.dentro.pasos) {
			ruta := []int{i, j, k}
			y := t.Celdas[j][k].Y
			puestos = append(puestos, puesto{ps, y, ruta, suya})
			for m, p := range ps {
				suya += r.baja[rutaDe(i, j, k, m)]
				abajo := y + p.y - ps[0].y + suya + p.alto
				q, _ := r.sitio(abajo - 0.02)
				q = min(max(q-primera, 0), len(fondos)-1)
				fondos[q] = max(fondos[q], abajo)
			}
		}
	}
	for q, fondo := range fondos {
		p := &r.Paginas[primera+q]
		arriba, abajo := p.Y+p.Arriba-rellenoPartida, fondo+rellenoPartida
		if q == 0 {
			arriba = t.Y + baja
		}
		if q == len(fondos)-1 {
			abajo = t.Y2 + baja + crece
		}
		if abajo <= arriba {
			continue
		}
		r.d.irA(r.base + primera + q)
		alturas := make([]float64, len(t.tabla.alturas))
		alturas[t.de] = abajo - arriba
		t.tabla.marco(r.d, t.de, t.de+1, p.Alto-(arriba-p.Y), alturas, true, true)
	}
	for _, p := range puestos {
		r.pintarPasos(p.ps, p.y, p.baja, p.ruta)
	}
}

// rellenoPartida es lo que separa el texto de una fila partida del marco que la cierra y la abre.
const rellenoPartida = 3.0

// pintarNotas pinta las de una página, con su raya.
func (r *repartoFlujo) pintarNotas(p *folio.Pagina) {
	if len(p.Notas) == 0 {
		return
	}
	x, ancho := r.caja(p.Hoja)
	y := p.YNotas
	raya := r.d.regla(x, min(anchoRayaNotas, ancho), opacidadNotas)
	r.pintarEn(y-folio.RayaDeNotas/2/pxPorPt, raya.pasos[0].pinta)
	for _, n := range p.Notas {
		c := &r.notas[n].cuerpo
		r.pintarEn(y, c.pintar)
		y += c.alto
	}
}

// encajarImagenes encoge las que no caben en ese ancho o en la página.
func (d *Doc) encajarImagenes(frs []Fragmento, ancho float64) []Fragmento {
	var out []Fragmento
	for i, fr := range frs {
		if fr.Imagen == nil {
			continue
		}
		l, err := d.medirImagen(*fr.Imagen, ancho, d.altoImagen)
		if err != nil {
			continue
		}
		if out == nil {
			out = slices.Clone(frs)
		}
		im := *fr.Imagen
		im.Ancho, im.Alto, im.Baja = l.w, l.h, l.baja
		out[i].Imagen = &im
	}
	if out == nil {
		return frs
	}
	return out
}
