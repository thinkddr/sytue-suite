// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"maps"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// EstiloDe es lo que una forma nueva toma de otra: sus tintas y su línea, y no su figura ni su sitio.
func EstiloDe(p *model.Paso) model.Paso {
	return model.Paso{
		Params: soloCon(p.Params, model.EsDeEstilo), Paradas: p.Paradas, ParadasLinea: p.ParadasLinea, Puntos: p.Puntos,
	}
}

// SuyosDe es lo de su figura: cuántas puntas tiene, dónde acaba.
func SuyosDe(p *model.Paso) Params {
	return soloCon(p.Params, func(n string) bool { return model.EsDeFigura(p.Figura, n) })
}

func soloCon(q Params, vale func(string) bool) Params {
	sale := Params{}
	for p, v := range q {
		if vale(p) {
			sale[p] = v
		}
	}
	return sale
}

// Nueva es una forma como `de` con ese estilo, todavía sin sitio; `suyos` son los de su figura, si no son los
// que ya trae. Alguna tinta lleva: sin ninguna no se vería.
func Nueva(de, estilo model.Paso, suyos Params) model.Paso {
	q := Params{"opacidad": 1}
	maps.Copy(q, de.Params)
	maps.Copy(q, suyos)
	maps.Copy(q, estilo.Params)
	switch {
	case EsRecta(&de):
		if q["lineatinta"] == 0 {
			q["lineatinta"], q["lr"], q["lg"], q["lb"] = model.TintaLisa, q["r"], q["g"], q["b"]
			if q["grosor"] == 0 {
				q["grosor"] = GrosorDeOficio
			}
		}
	case q["tinta"] == 0 && q["lineatinta"] == 0:
		q["tinta"] = model.TintaLisa
	}
	return model.Paso{
		Tipo: model.PasoTrazado, Figura: de.Figura, Curvas: de.Curvas, Texto: de.Texto, Params: q,
		Paradas: estilo.Paradas, ParadasLinea: estilo.ParadasLinea, Puntos: estilo.Puntos,
	}
}

// ConFigura es la misma capa con la figura de otra: en su sitio, con sus tintas y con lo demás que lleve.
func ConFigura(p, de model.Paso) model.Paso {
	nueva := Nueva(de, EstiloDe(&p), nil)
	q := soloCon(p.Params, func(n string) bool { return !model.EsDeFigura(p.Figura, n) })
	delete(nueva.Params, "opacidad")
	maps.Copy(q, nueva.Params)
	// Una línea no tiene alto, y un código es cuadrado.
	if de.Figura == model.FiguraQR || EsRecta(&p) {
		q["estirar"] = 1
	}
	p.Figura, p.Curvas, p.Texto, p.Params = nueva.Figura, nueva.Curvas, nueva.Texto, q
	return p
}

// # Lo que hacen los mandos de un editor
//
// El navegador hace lo mismo en `apps/frontend/apps/photos/src/editor/trazando.ts`, y los dos pasan los
// casos de `testdata/mandos.json`.

// Params son los de una capa.
type Params = map[string]float64

func vale(q Params, p string) float64 {
	if v, hay := q[p]; hay {
		return v
	}
	if p == "inglete" {
		return model.IngleteDeSiempre
	}
	if slices.Contains([]string{"opacidad", "interior", "tapa", "ltapa", "talla1", "talla2", "estirar", "grueso", "lgrueso"}, p) {
		return 1
	}
	return 0
}

// Las medidas: lo que se enseña de un parámetro cuando no es él.
const (
	MedidaTotal   = "total"   // los grados que ocupa una tarta que acaba en él
	MedidaEnteras = "enteras" // las vueltas enteras
	MedidaResto   = "resto"   // los grados de la última
	MedidaAncho   = "ancho"   // el ancho de la caja, sin tocar su alto
	MedidaAlto    = "alto"
)

// Medir es lo que se enseña de un parámetro, sea él o una medida suya.
func Medir(q Params, p, medida string) float64 {
	v := vale(q, p)
	switch medida {
	case MedidaTotal:
		total := math.Mod(v-vale(q, "inicio")+720, 360)
		if total == 0 {
			return 360
		}
		return total
	case MedidaEnteras:
		return math.Floor(v)
	case MedidaResto:
		return marco.Redondeado((v - math.Floor(v)) * 360)
	case MedidaAlto:
		return v * vale(q, "estirar")
	}
	return v
}

// Medido son los parámetros que cambian al poner ese valor donde lo enseña [Medir].
func Medido(q Params, p, medida string, v float64) Params {
	switch medida {
	case MedidaTotal:
		fin := vale(q, "inicio") + v
		if fin > 360 {
			fin -= 360
		}
		return Params{p: marco.Redondeado(fin)}
	case MedidaEnteras:
		ahora := vale(q, p)
		return Params{p: marco.Redondeado(v + ahora - math.Floor(ahora))}
	case MedidaResto:
		return Params{p: marco.Redondeado(math.Floor(vale(q, p)) + v/360)}
	case MedidaAncho:
		return Params{p: v, "estirar": marco.Redondeado(vale(q, p) * vale(q, "estirar") / v)}
	case MedidaAlto:
		return Params{"estirar": marco.Redondeado(v / vale(q, p))}
	}
	return Params{p: v}
}

// Con es una forma con esos parámetros puestos, y lo que arrastran: las esquinas que se separan empiezan
// iguales, lo que deja de crecer con ella se queda como estaba, y un degradado nuevo trae sus colores y su
// sitio.
func Con(p model.Paso, nuevos Params) model.Paso {
	q := maps.Clone(p.Params)
	if q == nil {
		q = Params{}
	}
	if nuevos["sueltas"] == 1 && q["sueltas"] == 0 {
		for _, n := range []string{"2", "3", "4"} {
			q["esquina"+n], q["clase"+n] = q["esquina1"], q["clase1"]
		}
	}
	if fijas, hay := nuevos["fijas"]; hay && fijas != q["fijas"] {
		fijar(q, p.Figura, fijas == 1)
	}
	p.Params = q
	if clase, hay := nuevos["tinta"]; hay {
		p.Paradas = conTinta(q, "", int(q["tinta"]), int(clase), p.Paradas)
	}
	if clase, hay := nuevos["lineatinta"]; hay {
		p.ParadasLinea = conTinta(q, "l", int(q["lineatinta"]), int(clase), p.ParadasLinea)
		if clase != model.TintaNinguna && q["grosor"] == 0 {
			q["grosor"] = GrosorDeOficio
		}
	}
	maps.Copy(q, nuevos)
	return p
}

// GrosorDeOficio es el de una línea que no tenía ninguno.
const GrosorDeOficio = 0.005

// fijar pasa los tamaños que crecían con la forma a partes del marco, o al revés.
func fijar(q Params, figura string, fijas bool) {
	w, h := q["ancho"], q["ancho"]*vale(q, "estirar")
	k, suyos := h, []string{"cola"}
	switch figura {
	case model.FiguraRectangulo:
		k, suyos = min(w, h)/2, []string{"esquina1", "esquina2", "esquina3", "esquina4"}
	case model.FiguraBocadillo:
		k, suyos = min(w, h*(1-q["cola"]))/2, []string{"esquina1", "esquina2", "esquina3", "esquina4"}
	case model.FiguraGota:
		suyos = []string{"bola"}
	}
	if !fijas {
		k = 1 / max(1e-9, k)
	}
	for _, p := range suyos {
		if v, hay := q[p]; hay {
			q[p] = marco.Redondeado(min(1, v*k))
		}
	}
}

// Sitios son los cuatro parámetros de dónde empieza y dónde acaba un degradado, sin su `l`.
var sitios = [4]string{"x0", "y0", "x1", "y1"}

// sitioDeOficio es el de uno que se estrena: de lado a lado, o del centro a un lado.
func sitioDeOficio(clase int) [4]float64 {
	if clase == model.TintaLineal {
		return [4]float64{0, 0.5, 1, 0.5}
	}
	return [4]float64{0.5, 0.5, 1, 0.5}
}

// conTinta deja listos los parámetros de una tinta que pasa de una clase a otra, y devuelve sus colores.
func conTinta(q Params, l string, de, a int, paradas []float64) []float64 {
	if a == model.TintaLisa && de > model.TintaLisa && len(paradas) > 0 {
		q[l+"r"], q[l+"g"], q[l+"b"] = paradas[1], paradas[2], paradas[3]
	}
	if a <= model.TintaLisa {
		return paradas
	}
	estrena, suyo := true, true
	for i, p := range sitios {
		v, hay := q[l+p]
		estrena = estrena && !hay
		suyo = suyo && hay && v == sitioDeOficio(de)[i]
	}
	if estrena || suyo {
		for i, p := range sitios {
			q[l+p] = sitioDeOficio(a)[i]
		}
	}
	if len(paradas) > 0 {
		return paradas
	}
	r, g, b := q[l+"r"], q[l+"g"], q[l+"b"]
	// Acaba en blanco o en negro, en lo que más se aparte del suyo.
	fin := 1.0
	if 0.299*r+0.587*g+0.114*b > 0.5 {
		fin = 0
	}
	return []float64{0, r, g, b, 1, 1, fin, fin, fin, 1}
}

// Valor es lo que pasa a valer un parámetro: lo de otro, por algo, más algo.
type Valor struct {
	De  string  `json:"de"`
	Por float64 `json:"por"`
	Mas float64 `json:"mas"`
}

// Accion es un botón que cambia varios de una vez.
type Accion struct {
	Pone map[string]Valor `json:"pone"`
	// Figura es en la que se convierte, e Invierte, los colores a los que les da la vuelta.
	Figura   string `json:"figura"`
	Invierte string `json:"invierte"`
}

// Colores que se pueden invertir.
const ParadasDeLinea = "paradaslinea"

// En es la forma con el botón pulsado.
func (a Accion) En(p model.Paso) model.Paso {
	q := maps.Clone(p.Params)
	figura := p.Figura
	if a.Figura != "" {
		figura = a.Figura
	}
	for n, v := range a.Pone {
		l := model.LimiteDeTrazado(figura, n)
		q[n] = marco.Redondeado(min(l[1], max(l[0], v.Por*vale(p.Params, v.De)+v.Mas)))
	}
	p.Params, p.Figura = q, figura
	switch a.Invierte {
	case "":
	case ParadasDeLinea:
		p.ParadasLinea = alReves(p.ParadasLinea)
	default:
		p.Paradas = alReves(p.Paradas)
	}
	return p
}

// Puesta dice si pulsarlo no cambiaría nada.
func (a Accion) Puesta(p model.Paso) bool {
	for n, v := range a.Pone {
		if vale(p.Params, n) != marco.Redondeado(v.Por*vale(p.Params, v.De)+v.Mas) {
			return false
		}
	}
	return true
}

func alReves(paradas []float64) []float64 {
	const n = model.NumerosPorParada
	var sale []float64
	for i := len(paradas) - n; i >= 0; i -= n {
		sale = append(append(sale, marco.Redondeado(1-paradas[i])), paradas[i+1:i+n]...)
	}
	return sale
}

// Pareja son unos parámetros que cambian a la vez si se quiere: todos salen de un mismo número, y cada uno es
// Por veces él más Mas.
type Pareja []Valor

// Emparejados son los que cambian con uno que pasa a valer `v`, de los que la forma lleva.
func Emparejados(q Params, parejas []Pareja, p string, v float64) Params {
	sale := Params{p: v}
	for _, juntos := range parejas {
		i := slices.IndexFunc(juntos, func(x Valor) bool { return x.De == p })
		if i < 0 {
			continue
		}
		base := (v - juntos[i].Mas) / juntos[i].Por
		for _, x := range juntos {
			if _, hay := q[x.De]; hay && x.De != p {
				sale[x.De] = marco.Redondeado(x.Por*base + x.Mas)
			}
		}
	}
	return sale
}

// # Dibujar una nueva
//
// Todo en píxeles del marco. Se tira de una esquina: `va` es de la fija a la otra, en los ejes de la forma,
// que puede estar girada.

// HaciaDe es eso, para un puntero que ha ido de un punto a otro.
func HaciaDe(desde, hasta Punto, grados float64) Punto {
	sen, cos := math.Sincos(grados * math.Pi / 180)
	d := menos(hasta, desde)
	return Punto{d[0]*cos + d[1]*sen, d[1]*cos - d[0]*sen}
}

// GiroDe son los grados que hay que girarla para que esa esquina quede en la recta del puntero; `recto`, de
// quince en quince.
func GiroDe(desde, hasta, va Punto, recto bool) float64 {
	d := menos(hasta, desde)
	g := (math.Atan2(d[1], d[0]) - math.Atan2(va[1], va[0])) * 180 / math.Pi
	if recto {
		g = 15 * math.Floor(g/15+0.5)
	}
	return marco.Redondeado(entreMedias(g))
}

// entreMedias deja unos grados entre -180 y 180.
func entreMedias(g float64) float64 {
	return g - 360*math.Ceil((g-180)/360)
}

// ladoMinimo es lo que mide, por lo menos, una que se dibuja sin moverse a los lados: medio píxel.
const ladoMinimo = 0.5

// Arrastrada son los parámetros de una que se dibuja así en un marco de w×h. Con `igual` es tan alta como
// ancha, y con `centro` crece a los dos lados del primer punto.
func Arrastrada(w, h float64, desde, va Punto, grados float64, igual, centro bool) Params {
	ancho, alto := max(ladoMinimo, math.Abs(va[0])), max(ladoMinimo, math.Abs(va[1]))
	if igual {
		ancho = max(ancho, alto)
		alto = ancho
	}
	medio := Punto{math.Copysign(ancho/2, va[0]), math.Copysign(alto/2, va[1])}
	if centro {
		ancho, alto, medio = 2*ancho, 2*alto, Punto{}
	}
	sen, cos := math.Sincos(grados * math.Pi / 180)
	c := mas(desde, Punto{medio[0]*cos - medio[1]*sen, medio[0]*sen + medio[1]*cos})
	return Params{
		"x": marco.Redondeado(c[0] / w), "y": marco.Redondeado(c[1] / h), "angulo": grados,
		"ancho": marco.Redondeado(ancho / max(w, h)), "estirar": marco.Redondeado(alto / ancho),
	}
}

// Tendida son los de una línea recta entre dos puntos; `recta`, de 45 en 45 grados, y con `centro`, tan larga
// al otro lado del primero.
func Tendida(w, h float64, desde, hasta Punto, recta, centro bool) Params {
	d := menos(hasta, desde)
	g := math.Atan2(d[1], d[0]) * 180 / math.Pi
	if recta {
		g = 45 * math.Floor(g/45+0.5)
		sen, cos := math.Sincos(g * math.Pi / 180)
		d = por(Punto{cos, sen}, d[0]*cos+d[1]*sen)
	}
	medio, largo := entre(desde, mas(desde, d), 0.5), max(ladoMinimo, largoDe(d))
	if centro {
		medio, largo = desde, 2*largo
	}
	return Params{
		"x": marco.Redondeado(medio[0] / w), "y": marco.Redondeado(medio[1] / h), "angulo": marco.Redondeado(entreMedias(g)),
		"ancho": marco.Redondeado(largo / max(w, h)),
	}
}

// Medidas es dónde tiene una forma una de sus anclas y lo que mide, en píxeles del marco.
type Medidas struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// MedidasDe son las suyas. El ancla es un asa, o el centro: `{0, 0}`.
func MedidasDe(q Params, w, h float64, ancla marco.Asa) Medidas {
	c := marco.De(q, w, h, 1, 1)
	p := c.Donde(ancla)
	return Medidas{p[0], p[1], c.W, c.H}
}

// ConMedidas son los parámetros con esas medidas, y esa ancla en su sitio.
func ConMedidas(q Params, w, h float64, ancla marco.Asa, m Medidas) Params {
	pon := func(p string, v float64) float64 {
		l := limiteDeCaja(p)
		return marco.Redondeado(min(l[1], max(l[0], v)))
	}
	sale := maps.Clone(q)
	sale["ancho"], sale["estirar"], sale["x"], sale["y"] = pon("ancho", m.W/max(w, h)), pon("estirar", m.H/m.W), 0, 0
	d := marco.De(sale, w, h, 1, 1).Donde(ancla)
	sale["x"], sale["y"] = pon("x", (m.X-d[0])/w), pon("y", (m.Y-d[1])/h)
	return sale
}

// ConCabo son los parámetros de una línea recta con uno de sus cabos, el primero o el segundo, llevado a ese
// punto. El otro no se mueve; `recta`, de 45 en 45 grados.
func ConCabo(q Params, w, h float64, cual int, a Punto, recta bool) Params {
	c := marco.De(q, w, h, 1, 1)
	cabo := func(i int) Punto { return Sitio(c, q)(Punto{float64(i) * c.W, c.H / 2}) }
	sale := maps.Clone(q)
	maps.Copy(sale, Tendida(w, h, cabo(1-cual), a, recta, false))
	if cual == 0 {
		sale["angulo"] = marco.Redondeado(entreMedias(sale["angulo"] + 180))
	}
	// Con los dos cabos en su sitio, darle la vuelta ya no dice nada.
	delete(sale, "espejoh")
	delete(sale, "inclinar")
	return sale
}

// EsRecta dice si es una línea entre dos puntos, que se coge por ellos y no por su caja.
func EsRecta(p *model.Paso) bool {
	const n = model.NumerosPorNudoDeCurva
	if p.Figura != "" || len(p.Curvas) != 1 || p.Curvas[0].Cerrada || len(p.Curvas[0].Nudos) != 2*n {
		return false
	}
	a, b := p.Curvas[0].Nudos[:n], p.Curvas[0].Nudos[n:]
	return a[1] == 0 && b[1] == 1 && a[2] == 0.5 && b[2] == 0.5 && !slices.ContainsFunc(append(slices.Clone(a[3:]), b[3:]...), func(v float64) bool { return v != 0 })
}

// Estirada son los parámetros con un asa de la caja llevada a ese punto, como [marco.ConAsa]. La línea crece
// con la forma si así lo dice.
func Estirada(q Params, w, h float64, a marco.Asa, hasta Punto, libre bool) Params {
	sale := marco.ConAsaDe(limiteDeCaja, q, w, h, 1, 1, a, hasta, libre)
	if q["conescala"] == 1 && q["grosor"] > 0 {
		crece := math.Sqrt(sale["ancho"] * sale["ancho"] * vale(sale, "estirar") / (q["ancho"] * q["ancho"] * vale(q, "estirar")))
		sale["grosor"] = marco.Redondeado(min(4, q["grosor"]*crece))
	}
	return sale
}

// limiteDeCaja deja que se aplaste hasta donde aún se puede coger.
func limiteDeCaja(p string) [2]float64 {
	switch p {
	case "ancho":
		return [2]float64{0.0005, 100}
	case "estirar":
		return [2]float64{0.0005, 2000}
	}
	return model.LimiteDeTrazado("", p)
}

// EnFigura lleva un punto del marco al de la caja de una forma: el camino de vuelta de [Sitio].
func EnFigura(c marco.Caja, q Params) func(Punto) Punto {
	sx, sy := 1-2*q["espejoh"], 1-2*q["espejov"]
	return func(p Punto) Punto {
		u, v := c.Dentro(p)
		return Punto{sx*u + c.W/2, sy*v + c.H/2}
	}
}

// AsasDeTinta son dónde empieza y dónde acaba un degradado, en píxeles de su caja, y dónde se coge lo que se
// ensancha uno elíptico.
func AsasDeTinta(q Params, l string, w, h float64) (empieza, acaba, ancho Punto) {
	empieza, acaba = Punto{q[l+"x0"] * w, q[l+"y0"] * h}, Punto{q[l+"x1"] * w, q[l+"y1"] * h}
	return empieza, acaba, mas(empieza, por(deLado(menos(acaba, empieza)), vale(q, l+"grueso")))
}

// Las tres asas de una tinta.
const (
	AsaEmpieza = iota
	AsaAcaba
	AsaAncho
)

// ConAsaDeTinta son los parámetros con una de ellas llevada a ese punto de su caja.
func ConAsaDeTinta(q Params, l string, w, h float64, asa int, a Punto) Params {
	sale := maps.Clone(q)
	if asa != AsaAncho {
		n := string("01"[asa])
		l0, l1 := model.LimiteDeTrazado("", l+"x"+n), model.LimiteDeTrazado("", l+"y"+n)
		sale[l+"x"+n] = marco.Redondeado(min(l0[1], max(l0[0], a[0]/w)))
		sale[l+"y"+n] = marco.Redondeado(min(l1[1], max(l1[0], a[1]/h)))
		return sale
	}
	empieza, acaba, _ := AsasDeTinta(q, l, w, h)
	largo, hacia := largoDe(menos(acaba, empieza)), rumbo(deLado(menos(acaba, empieza)))
	if largo == 0 {
		return sale
	}
	d := menos(a, empieza)
	sale[l+"grueso"] = marco.Redondeado(min(100, max(0.01, math.Abs(d[0]*hacia[0]+d[1]*hacia[1])/largo)))
	return sale
}

// Lo que se separa un asa de otra que cae encima, y lo cerca que están para eso, en puntos de la pantalla.
const (
	loQueSeAparta = 18
	cercaDeOtra   = 9
)

// Apartadas es dónde se enseña cada una de las asas de su figura, en píxeles del marco: en su sitio o, si ahí
// ya hay otra, un poco más allá, que si no la de debajo no se podría coger. De una de estirar se aparta hacia
// dentro, y de otra de la figura, por donde sube lo que vale. `uno` es lo que ocupa un punto de la pantalla.
func Apartadas(q Params, w, h, uno float64, asas []Asa) []Punto {
	c := marco.De(q, w, h, 1, 1)
	enMarco, centro := Sitio(c, q), Punto{c.CX, c.CY}
	hay := make([]Punto, 0, len(marco.Asas)+len(asas))
	for _, a := range marco.Asas {
		hay = append(hay, c.Donde(a))
	}
	tapa := func(hay []Punto, en Punto) bool {
		return slices.ContainsFunc(hay, func(p Punto) bool { return math.Hypot(p[0]-en[0], p[1]-en[1]) < cercaDeOtra*uno })
	}
	hacia := func(en, a Punto) Punto {
		dx, dy := a[0]-en[0], a[1]-en[1]
		k := min(1, loQueSeAparta*uno/max(1e-9, math.Hypot(dx, dy)))
		return Punto{en[0] + dx*k, en[1] + dy*k}
	}
	for _, a := range asas {
		en := enMarco(a.En)
		switch {
		case !tapa(hay, en):
		case a.Gira || tapa(hay[:len(marco.Asas)], en):
			if en = hacia(en, centro); tapa(hay, en) {
				en = hacia(en, centro)
			}
		default:
			en = hacia(en, enMarco(a.Hasta))
		}
		hay = append(hay, en)
	}
	return hay[len(marco.Asas):]
}
