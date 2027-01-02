// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # De una capa a sus curvas, y al revés

// enElMarco es la forma de una capa en su sitio, y la caja en la que va.
func enElMarco(p *model.Paso, w, h float64) (marco.Caja, Camino, error) {
	caja := marco.De(p.Params, w, h, 1, 1)
	if p.EsCompuesta() {
		// Lo de dentro ya va en partes del marco.
		return caja, compuesta(p.Pasos, w, h), nil
	}
	c, err := De(p, caja.W, caja.H, max(w, h))
	if err != nil {
		return caja, nil, err
	}
	return caja, c.a(Sitio(caja, p.Params)), nil
}

// loQueSePierde es lo que se puede mover un punto al guardarlo y volverlo a leer, en partes del lado largo.
const loQueSePierde = 3e-6

// compuesta junta las formas de una, sin las que no se ven.
func compuesta(ps []model.Paso, w, h float64) Camino {
	var zonas []zona
	var ops []int
	for i := range ps {
		if ps[i].Oculto {
			continue
		}
		if z, hay := zonaDe(&ps[i], w, h); hay {
			zonas, ops = append(zonas, z), append(ops, int(ps[i].Params["op"]))
		}
	}
	return juntar(zonas, ops, loQueSePierde*max(w, h))
}

func zonaDe(p *model.Paso, w, h float64) (zona, bool) {
	_, c, err := enElMarco(p, w, h)
	return zona{c: c, parImpar: p.Params["parimpar"] == 1}, err == nil
}

// caja es lo que ocupa: sus líneas, y no sus asas.
func (c Camino) caja() (caja, bool) {
	var toda caja
	hay := false
	for _, k := range c {
		for _, t := range k.Tramos() {
			if suya := t.caja(); hay {
				toda = toda.y(suya)
			} else {
				toda, hay = suya, true
			}
		}
	}
	return toda, hay
}

// Lo que mide, por lo menos, la caja de unas curvas, en partes del lado largo del marco: una sin ancho no se
// podría coger. Y lo alta que es la de una recta.
const (
	cajaMinima  = 0.0005
	altoDeRecta = 0.01
)

// conCurvas es una capa con esas curvas, en píxeles del marco. Su caja se ciñe a ellas sin dejar de estar
// girada como estaba, y sus degradados se quedan donde se veían.
func conCurvas(p model.Paso, w, h float64, c Camino) model.Paso {
	antes, era := marco.De(p.Params, w, h, 1, 1), EsRecta(&p)
	q := maps.Clone(p.Params)
	if q == nil {
		q = Params{}
	}
	p.Figura, p.Texto, p.Pasos = "", "", nil
	if a, b, si := deUnaRecta(c); si {
		delete(q, "espejoh")
		delete(q, "espejov")
		delete(q, "inclinar")
		maps.Copy(q, Tendida(w, h, a, b, false, false))
		if !era {
			q["estirar"] = altoDeRecta
		}
		q["angulo"] = derecho(q["angulo"], largoDe(menos(b, a)), loQueSePierde*max(w, h))
		p.Curvas = []model.Curva{{Nudos: []float64{0, 0, 0.5, 0, 0, 0, 0, 0, 1, 0.5, 0, 0, 0, 0}}}
		mudarTintas(p.Params, q, antes, marco.De(q, w, h, 1, 1))
		p.Params = q
		return p
	}
	toda, _ := c.a(EnFigura(antes, q)).caja()
	cenyir(q, w, h, antes, toda)
	ahora := marco.De(q, w, h, 1, 1)
	p.Curvas = c.a(EnFigura(ahora, q)).enPartes(ahora.W, ahora.H)
	mudarTintas(p.Params, q, antes, ahora)
	p.Params = q
	return p
}

// derecho quita de un ángulo los decimales que solo vienen de haber guardado los cabos.
func derecho(grados, largo, cerca float64) float64 {
	for _, k := range []float64{1, 10, 100, 1000} {
		if g := math.Round(grados*k)/k + 0; math.Abs(g-grados)*math.Pi/180*largo/2 <= cerca {
			return g
		}
	}
	return grados
}

// deUnaRecta son los dos cabos de un camino que es una línea recta y nada más.
func deUnaRecta(c Camino) (a, b Punto, si bool) {
	if len(c) != 1 || c[0].Cerrada || len(c[0].Nudos) != 2 {
		return a, b, false
	}
	x, y := c[0].Nudos[0], c[0].Nudos[1]
	for _, n := range c[0].Nudos {
		if n.Clase != model.NudoPico || largoDe(menos(n.Antes, n.P)) > 1e-6 || largoDe(menos(n.Despues, n.P)) > 1e-6 {
			return a, b, false
		}
	}
	return x.P, y.P, largoDe(menos(x.P, y.P)) > 0
}

// cenyir pone la caja donde dice otra, que va en píxeles de la que tenía.
func cenyir(q Params, w, h float64, antes marco.Caja, toda caja) {
	lado := max(w, h)
	medio := Sitio(antes, q)(entre(toda.Min, toda.Max, 0.5))
	ancho, alto := max(cajaMinima*lado, toda.Max[0]-toda.Min[0]), max(cajaMinima*lado, toda.Max[1]-toda.Min[1])
	pon := func(p string, v float64) {
		l := model.LimiteDeTrazado("", p)
		q[p] = marco.Redondeado(min(l[1], max(l[0], v)))
	}
	pon("x", medio[0]/w)
	pon("y", medio[1]/h)
	pon("ancho", ancho/lado)
	pon("estirar", alto/(q["ancho"]*lado))
}

// enPartes son las curvas como se guardan, en partes de una caja de w×h.
func (c Camino) enPartes(w, h float64) []model.Curva {
	dentro := func(v float64) float64 {
		return marco.Redondeado(min(model.MaxAncla, max(-model.MaxAncla, v)))
	}
	sale := make([]model.Curva, len(c))
	for i, k := range c {
		sale[i].Cerrada = k.Cerrada
		for _, n := range k.Nudos {
			sale[i].Nudos = append(
				sale[i].Nudos, float64(n.Clase), dentro(n.P[0]/w), dentro(n.P[1]/h), dentro((n.Antes[0]-n.P[0])/w),
				dentro((n.Antes[1]-n.P[1])/h), dentro((n.Despues[0]-n.P[0])/w), dentro((n.Despues[1]-n.P[1])/h),
			)
		}
	}
	return sale
}

// mudarTintas deja en su sitio los degradados de una forma que cambia de caja.
func mudarTintas(de, a Params, antes, ahora marco.Caja) {
	fuera, dentro := Sitio(antes, de), EnFigura(ahora, a)
	for _, l := range [2]string{"", "l"} {
		for _, n := range [2]string{"0", "1"} {
			x, hay := de[l+"x"+n]
			y, tambien := de[l+"y"+n]
			if !hay && !tambien {
				continue
			}
			p := dentro(fuera(Punto{x * antes.W, y * antes.H}))
			for i, v := range [2]float64{p[0] / ahora.W, p[1] / ahora.H} {
				nombre := l + "xy"[i:i+1] + n
				limite := model.LimiteDeTrazado("", nombre)
				a[nombre] = marco.Redondeado(min(limite[1], max(limite[0], v)))
			}
		}
	}
}

// # Lo que se hace con capas enteras

// Errores que un editor explica.
var (
	ErrNadaQueda = errors.New("trazado: no queda nada")
	ErrNoCabe    = errors.New("trazado: demasiados nudos")
)

// EnCurvas es la capa con la forma hecha curvas: ya no tiene los mandos de su figura, y se le pueden mover los
// nudos.
func EnCurvas(p model.Paso, w, h float64) (model.Paso, error) {
	if p.Tipo != model.PasoTrazado {
		return p, fmt.Errorf("%w: %s no es una forma", model.ErrInvalidInput, p.Tipo)
	}
	if p.Figura == "" {
		return p, nil
	}
	_, c, err := enElMarco(&p, w, h)
	if err != nil {
		return p, err
	}
	return cabe(p, w, h, c)
}

// cabe es la capa con esas curvas, si no son demasiadas para una receta.
func cabe(p model.Paso, w, h float64, c Camino) (model.Paso, error) {
	if len(c) == 0 {
		return p, ErrNadaQueda
	}
	figura := p.Figura
	p.Params = maps.Clone(p.Params)
	sale := conCurvas(p, w, h, c)
	for n := range p.Params {
		if model.EsDeFigura(figura, n) && !model.EsDeFigura("", n) {
			delete(sale.Params, n)
		}
	}
	if len(sale.Curvas) > model.MaxCurvas || sale.NudosDeCurva() > model.MaxNudosDeCurva {
		return p, ErrNoCabe
	}
	return sale, sale.Valida()
}

// Junta es una operación con varias formas.
type Junta struct {
	// Que es: curvas, sumar, restar, cruzar, excluir, dividir, componer, separar o fundir.
	Que string `json:"que"`
	// Op es la de una compuesta.
	Op int `json:"op"`
	// Clave es uno más que la forma a la que se le quitan las demás; cero, a la de más abajo.
	Clave int `json:"clave"`
	// Lineas es que al dividir no se pierdan las líneas que cortan.
	Lineas bool `json:"lineas"`
}

// Juntar la hace con unas capas, de abajo arriba, y devuelve las que quedan en su lugar.
func Juntar(ps []model.Paso, w, h float64, j Junta) ([]model.Paso, error) {
	for i := range ps {
		if ps[i].Tipo != model.PasoTrazado {
			return nil, fmt.Errorf("%w: %s no es una forma", model.ErrInvalidInput, ps[i].Tipo)
		}
	}
	if len(ps) == 0 || j.Clave < 0 || j.Clave > len(ps) {
		return nil, fmt.Errorf("%w: no hay formas que juntar", model.ErrInvalidInput)
	}
	if j.Clave > 0 {
		clave := ps[j.Clave-1]
		ps = slices.Insert(slices.Delete(slices.Clone(ps), j.Clave-1, j.Clave), 0, clave)
	}
	switch j.Que {
	case "curvas":
		return enCurvasTodas(ps, w, h)
	case "sumar":
		return enUna(ps, w, h, model.JuntaSuma)
	case "restar":
		return enUna(ps, w, h, model.JuntaResta)
	case "cruzar":
		return enUna(ps, w, h, model.JuntaCruza)
	case "excluir":
		return enUna(ps, w, h, model.JuntaExcluye)
	case "dividir":
		return divididas(ps, w, h, j.Lineas)
	case "componer":
		return enCompuesta(ps, w, h, j.Op)
	case "separar":
		return separadas(ps, w, h)
	case "fundir":
		return fundidas(ps, w, h)
	}
	return nil, fmt.Errorf("%w: no se puede %q", model.ErrInvalidInput, j.Que)
}

func enCurvasTodas(ps []model.Paso, w, h float64) (sale []model.Paso, err error) {
	sale = make([]model.Paso, len(ps))
	for i := range ps {
		if sale[i], err = EnCurvas(ps[i], w, h); err != nil {
			return nil, err
		}
	}
	return sale, nil
}

func enUna(ps []model.Paso, w, h float64, op int) ([]model.Paso, error) {
	zonas, ops := make([]zona, len(ps)), make([]int, len(ps))
	for i := range ps {
		z, hay := zonaDe(&ps[i], w, h)
		if !hay {
			return nil, ErrNoCabe
		}
		zonas[i], ops[i] = z, op
	}
	base := ps[0]
	base.Params = maps.Clone(base.Params)
	delete(base.Params, "parimpar")
	sale, err := cabe(base, w, h, juntar(zonas, ops, loQueSePierde*max(w, h)))
	if err != nil {
		return nil, err
	}
	return []model.Paso{sale}, nil
}

// suelta es una capa que sale de otra que ya no está: no es la que otras enlazaban.
func suelta(p model.Paso) model.Paso {
	p.Enlace, p.Propios = "", nil
	return p
}

func divididas(ps []model.Paso, w, h float64, conLineas bool) ([]model.Paso, error) {
	var zonas []zona
	var de []int
	for i := range ps {
		z, hay := zonaDe(&ps[i], w, h)
		if !hay {
			return nil, ErrNoCabe
		}
		// Lo cerrado se divide, y lo abierto divide.
		lineas := slices.DeleteFunc(slices.Clone(z.c), func(c Curva) bool { return c.Cerrada })
		if z.c = slices.DeleteFunc(z.c, func(c Curva) bool { return !c.Cerrada }); len(z.c) > 0 {
			zonas, de = append(zonas, z), append(de, i)
		}
		if len(lineas) > 0 {
			zonas, de = append(zonas, zona{c: lineas, corta: true}), append(de, i)
		}
	}
	partes := partidas(zonas, loQueSePierde*max(w, h)).dividir(conLineas)
	slices.SortStableFunc(partes, func(a, b parte) int { return a.z - b.z })
	sale := make([]model.Paso, 0, len(partes))
	for _, x := range partes {
		p, err := cabe(suelta(ps[de[x.z]]), w, h, x.c)
		if err != nil {
			return nil, err
		}
		delete(p.Params, "parimpar")
		sale = append(sale, p)
	}
	if len(sale) == 0 {
		return nil, ErrNadaQueda
	}
	return sale, nil
}

// enCompuesta mete las formas en una capa que las junta sin tocarlas, con las tintas de la de más abajo.
func enCompuesta(ps []model.Paso, w, h float64, op int) ([]model.Paso, error) {
	if op < model.JuntaSuma || op > model.JuntaExcluye {
		return nil, fmt.Errorf("%w: no hay operación %d", model.ErrInvalidInput, op)
	}
	dentro := make([]model.Paso, len(ps))
	for i := range ps {
		dentro[i] = suelta(ps[i])
		dentro[i].Params = maps.Clone(ps[i].Params)
		delete(dentro[i].Params, "op")
		if i > 0 && op != model.JuntaSuma {
			dentro[i].Params["op"] = float64(op)
		}
	}
	estilo := EstiloDe(&ps[0])
	sale := model.Paso{
		Tipo: model.PasoTrazado, Figura: model.FiguraCompuesta, Params: estilo.Params, Pasos: dentro,
		Paradas: estilo.Paradas, ParadasLinea: estilo.ParadasLinea, Puntos: estilo.Puntos,
	}
	sale.Params["opacidad"] = 1
	toda, hay := cajaDeCompuesta(dentro, w, h, func(p Punto) Punto { return p })
	if !hay {
		return nil, ErrNadaQueda
	}
	cenyir(sale.Params, w, h, marco.Caja{Cos: 1}, toda)
	mudarTintas(ps[0].Params, sale.Params, marco.De(ps[0].Params, w, h, 1, 1), marco.De(sale.Params, w, h, 1, 1))
	return []model.Paso{sale}, sale.Valida()
}

// cajaDeCompuesta es la de lo que se ve de una. Si no queda nada a la vista, la de lo que lleva dentro: de algún
// sitio hay que cogerla.
func cajaDeCompuesta(ps []model.Paso, w, h float64, donde func(Punto) Punto) (toda caja, hay bool) {
	toda, hay = compuesta(ps, w, h).a(donde).caja()
	for i := 0; i < len(ps) && !hay; i++ {
		if z, si := zonaDe(&ps[i], w, h); si {
			toda, hay = z.c.a(donde).caja()
		}
	}
	return toda, hay
}

// cenyida es una compuesta con su caja, sin girarla, alrededor de lo que se ve de ella. Sus degradados no se
// mueven.
func cenyida(p model.Paso, w, h float64) model.Paso {
	antes := marco.De(p.Params, w, h, 1, 1)
	toda, hay := cajaDeCompuesta(p.Pasos, w, h, EnFigura(antes, p.Params))
	if !hay {
		return p
	}
	q := maps.Clone(p.Params)
	cenyir(q, w, h, antes, toda)
	if mismoSitio(p.Params, q) {
		return p
	}
	mudarTintas(p.Params, q, antes, marco.De(q, w, h, 1, 1))
	p.Params = q
	return p
}

// separadas da una capa por curva.
func separadas(ps []model.Paso, w, h float64) ([]model.Paso, error) {
	var sale []model.Paso
	for i := range ps {
		c := curvasEnMarco(&ps[i], w, h)
		if ps[i].Figura != "" || len(c) < 2 {
			sale = append(sale, ps[i])
			continue
		}
		for _, k := range c {
			if k.Cerrada && k.area() < 0 {
				// Lo que era un agujero es ahora una forma.
				k.revertir()
			}
			p, err := cabe(suelta(ps[i]), w, h, Camino{k})
			if err != nil {
				return nil, err
			}
			sale = append(sale, p)
		}
	}
	return sale, nil
}

// fundidas pone las curvas de todas en la de más abajo, sin tocarlas.
func fundidas(ps []model.Paso, w, h float64) ([]model.Paso, error) {
	var todas Camino
	for i := range ps {
		_, c, err := enElMarco(&ps[i], w, h)
		if err != nil {
			return nil, err
		}
		todas = append(todas, c...)
	}
	p, err := cabe(ps[0], w, h, todas)
	if err != nil {
		return nil, err
	}
	return []model.Paso{p}, nil
}

// ConSitio es la capa con su caja en otro sitio, y lo que lleva dentro con ella.
func ConSitio(p model.Paso, q Params, w, h float64) model.Paso {
	if p.EsCompuesta() {
		p.Pasos = slices.Clone(p.Pasos)
		de, a := marco.De(p.Params, w, h, 1, 1), marco.De(q, w, h, 1, 1)
		dentro, fuera := EnFigura(de, p.Params), Sitio(a, q)
		for i := range p.Pasos {
			p.Pasos[i] = llevada(p.Pasos[i], w, h, func(x Punto) Punto {
				y := dentro(x)
				return fuera(Punto{y[0] * a.W / de.W, y[1] * a.H / de.H})
			})
		}
	}
	p.Params = q
	return p
}

// llevada es una forma a la que se le hace lo que a un plano: moverlo, girarlo, estirarlo.
func llevada(p model.Paso, w, h float64, donde func(Punto) Punto) model.Paso {
	c := marco.De(p.Params, w, h, 1, 1)
	en := Sitio(c, p.Params)
	q := maps.Clone(p.Params)
	// Dónde van el centro y los dos lados de su caja.
	centro := donde(en(Punto{c.W / 2, c.H / 2}))
	u, v := menos(donde(en(Punto{c.W, c.H / 2})), centro), menos(donde(en(Punto{c.W / 2, c.H})), centro)
	if q["espejoh"] == 1 {
		u = por(u, -1)
	}
	x := rumbo(u)
	a, b := v[0]*x[0]+v[1]*x[1], v[1]*x[0]-v[0]*x[1]
	delete(q, "espejov")
	if b < 0 {
		q["espejov"] = 1
	}
	pon := func(p string, v, callado float64) {
		l := model.LimiteDeTrazado("", p)
		if v = marco.Redondeado(min(l[1], max(l[0], v))); v == callado {
			delete(q, p)
			return
		}
		q[p] = v
	}
	nada := math.NaN()
	pon("x", centro[0]/w, nada)
	pon("y", centro[1]/h, nada)
	pon("ancho", 2*largoDe(u)/max(w, h), nada)
	pon("estirar", math.Abs(b)/max(1e-12, largoDe(u)), 1)
	pon("angulo", math.Atan2(x[1], x[0])*180/math.Pi, 0)
	pon("inclinar", math.Atan(a/b)*180/math.Pi, 0)
	if p.EsCompuesta() {
		p.Pasos = slices.Clone(p.Pasos)
		for i := range p.Pasos {
			p.Pasos[i] = llevada(p.Pasos[i], w, h, donde)
		}
	}
	p.Params = q
	return p
}
