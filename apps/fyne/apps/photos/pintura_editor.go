// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"fmt"
	"image"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/historia"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
)

// # Las herramientas que pintan
//
// Pintar, borrar, el bote y el pincel de ajuste (`usePintura.ts`). Qué deja cada gesto en la receta
// lo dice el núcleo, en `pintando`; aquí está lo que hace la mano, que se ve a la vez que se mueve.
//
// De lo que varía un pincel se notan la velocidad de la mano y, con un lápiz, lo que aprieta
// (lapiz.go); lo demás va como con un ratón.

const (
	// sinRumbo es lo que se mueve la mano antes de saber si va de lado o de arriba abajo.
	sinRumbo = 4
	// ladoAlMirar es el lado de lo que mira un bote o un cuentagotas.
	ladoAlMirar = 1024
	// seguidas es lo que puede haber entre dos cifras de un mismo número.
	seguidas = 900 * time.Millisecond
)

// Lo que hace un gesto de los de pintar: un trazo, rellenar donde se toca, coger un color o cambiar
// el pincel.
const (
	hacerTrazo   = "trazo"
	hacerToque   = "toque"
	hacerColor   = "color"
	hacerDePunta = "pincel"
)

// loDePintar es lo que hay puesto para pintar y no es de los mandos de siempre: cómo se usa cada
// herramienta y con qué pincel.
type loDePintar struct {
	op      map[string]pintando.Opciones
	cogidos map[string]pincelPuesto
	// De la biblioteca (pinceles.go): la clase que se mira con cada una, lo que se busca, cuántos se
	// enseñan y si ya se han leído los propios; y el diálogo de cambiar el puesto, si está abierto.
	clases   map[string]string
	buscado  string
	cuantos  int
	leidos   bool
	editando *editorDePincel
	otro     [3]float64 // el color de fondo
	// cuerda va de la mano al pincel, en fracciones del marco: lo que tira de él.
	cuerda []punto
	// toque es el último gesto de rellenar, que puede estar mirándose cuando ya se ha soltado.
	toque   *gesto
	acabado *finDeTrazo
	cifras  cifras
	mirada  loMirado
	// haciendo es que se está mirando la foto, y falta, lo último que se ha pedido mientras.
	haciendo bool
	falta    func() (acabar func())
	muestras muestrasDePincel // pinceles.go
}

// finDeTrazo es dónde acabó el último, en la foto, y con qué: con Mayús, de ahí sale el siguiente.
type finDeTrazo struct {
	con   string
	donde punto
}

// loMirado es lo último que se ha pintado para mirar en ello.
type loMirado struct {
	de    *image.NRGBA
	clave string
	img   *image.NRGBA
}

func paraPintar() loDePintar {
	p := loDePintar{
		op: map[string]pintando.Opciones{}, cogidos: map[string]pincelPuesto{}, clases: map[string]string{},
		otro: [3]float64{1, 1, 1}, muestras: muestrasDePincel{},
	}
	primero := catalogo().Pintar.Clases[0].Pinceles[0]
	for h := range catalogo().Pintar.Usos {
		p.op[h], p.cogidos[h] = pintando.DeEntrada(), pincelPuesto{id: primero.ID, punta: primero.Punta}
	}
	return p
}

// gestoDePintar es lo que lleva uno de estos.
type gestoDePintar struct {
	con, que string
	// n y parte son la capa que estaba elegida y lo que se retoca de su máscara; enMascara, que pinta
	// en ella, y no en una capa.
	n, parte  int
	enMascara bool
	obra      pintando.Obra
	captura   *puntas.Captura
	empezo    time.Time
	ultimo    punto // en el marco
	// visto es cuándo pasó por el último punto, en segundos, y presion, lo último que se sabe que
	// apretaba.
	visto   float64
	presion float32
	// recta es que se empezó con Mayús, que hace otra cosa que pulsarla después.
	recta bool
	eje   *ejeDeTrazo
	// deja es la última receta que ha dejado: si hay otra puesta, llega tarde.
	deja api.Receta
	// vale es que ya se ha comprobado lo que deja, y lleno, que no cabe más.
	vale, lleno bool
	// radio y dureza son los de al empezar.
	radio, dureza float64
}

// ejeDeTrazo es por dónde se va recto; sin rumbo, todavía no se sabe.
type ejeDeTrazo struct {
	de    punto
	hacia int
}

const sinEje = -1

// usoDePintar es cómo se usa la que está puesta, si es de las que pintan; nil, si no lo es.
func (t *taller) usoDePintar() *modoDePintar {
	usos := catalogo().Pintar.Usos[t.puesta]
	if len(usos) == 0 {
		return nil
	}
	return &usos[min(len(usos)-1, int(t.pintura.op[t.puesta]["modo"]))]
}

// conOpciones cambia cómo se usa la puesta.
func (t *taller) conOpciones(nuevas map[string]float64) {
	p := &t.pintura
	p.op[t.puesta] = p.op[t.puesta].Con(nuevas)
	if nuevas["antes"] == pintando.AntesFijada && t.a.ed.fijada == nil {
		t.fijarAhora()
	}
}

// coger pone un pincel, con el tamaño y lo demás que lleve, si la herramienta trabaja con uno.
func (t *taller) coger(id string, p puntas.Pincel) { t.ponerPincel(id, p, t.presionCon(p.Punta)) }

// ponerPincel es [taller.coger] diciendo si además «El tamaño sigue la presión».
func (t *taller) ponerPincel(id string, p puntas.Pincel, presion float64) {
	if uso := t.usoDePintar(); uso == nil || !uso.Punta {
		return
	}
	t.ajustar(func() {
		t.pintura.cogidos[t.puesta], t.radio, t.dureza = pincelPuesto{id, p.Con, p.Punta}, p.Radio, p.Dureza
		op := pintando.AlCoger(p.Punta)
		op["mezcla"] = float64(max(0, slices.IndexFunc(catalogo().Mezclas, func(m conRotulo) bool { return m.ID == p.Mezcla })))
		op["presion"] = presion
		t.conOpciones(op)
	})
}

// mezclaPuesta es cómo se funde lo que se pinta; vacía, normal.
func (t *taller) mezclaPuesta(h string) string {
	if m := catalogo().Mezclas[int(t.pintura.op[h]["mezcla"])].ID; m != model.MezclaNormal {
		return m
	}
	return ""
}

// coloresAlReves cambia el de pintar por el de fondo.
func (t *taller) coloresAlReves() {
	t.ajustar(func() { t.color, t.pintura.otro = t.pintura.otro, t.color })
}

// puestoParaPintar es con qué lo hace esa.
func (t *taller) puestoParaPintar(h string) pintando.Puesto {
	p, op := &t.pintura, t.pintura.op[h]
	q := pintando.Puesto{
		Punta: p.cogidos[h].punta, Radio: t.radio, Dureza: t.dureza, Color: t.color, Otro: p.otro,
		Mezcla: t.mezclaPuesta(h),
	}
	switch int(op["antes"]) {
	case pintando.AntesAbierta:
		q.Edicion = t.a.ed.abierta.Pasos
	case pintando.AntesFijada:
		q.Edicion = t.a.ed.receta.Pasos
		if fijada := t.a.ed.fijada; fijada != nil {
			q.Edicion = fijada.receta.Pasos
		}
	}
	return q
}

// ---- La mano ----

// empezarAPintar es pulsar con una de estas, y dice si hay algo que arrastrar.
func (t *taller) empezarAPintar(g *gesto, alt bool) bool {
	e, p, h := t.a.ed, &t.pintura, t.puesta
	sigue := h == herramientaPincel && sePinta(e.activa()) && t.seSigue()
	if h == herramientaPincel && (t.borrar || t.pulso.quita()) && !sigue {
		return false // sin una máscara en la que seguir, no hay nada que borrar
	}
	op := p.op[h]
	que := t.quePinta(op, alt)
	if t.pulso.goma && h != herramientaPincel { // la del lápiz borra, y no otra cosa, esté lo que esté puesto
		h, que, alt = herramientaBorrar, hacerTrazo, false
		op = p.op[h].Con(map[string]float64{"modo": pintando.Goma})
	}
	q := &gestoDePintar{
		con: h, que: que, n: e.capaElegida, parte: e.parte, enMascara: sigue,
		empezo: time.Now(), ultimo: g.desde, deja: e.receta, radio: t.radio, dureza: t.dureza,
	}
	if h == herramientaPincel {
		q.obra = pintando.ObraDeAjuste(capaDePincel(t.pincel, t.op.tonos, t.op.mandos["conserva"]), op, t.puestoParaPintar(h), t.borrar || t.pulso.quita())
	} else {
		q.obra = pintando.ObraDe(h, op, t.puestoParaPintar(h), alt)
	}
	g.pinta, t.gesto, p.toque = q, g, nil
	switch q.que {
	case hacerTrazo:
		t.empezarTrazo(g, op)
	case hacerToque:
		p.toque = g
		t.rellenar(g, op["tolerancia"])
	case hacerColor:
		t.tomarColor(g.desde)
	}
	return true
}

// quePinta es lo que hace un gesto con la puesta: Alt coge el color y, con Ctrl, cambia el pincel.
func (t *taller) quePinta(op pintando.Opciones, alt bool) string {
	uso, enPixeles := t.usoDePintar(), t.puesta == herramientaPintar && op["modo"] == pintando.ConPixeles
	switch {
	case alt && conCtrl() && uso.Punta:
		return hacerDePunta
	case alt && uso.Color && !enPixeles:
		return hacerColor
	case pintando.EsDeUnToque(t.puesta, op):
		return hacerToque
	}
	return hacerTrazo
}

func (t *taller) empezarTrazo(g *gesto, op pintando.Opciones) {
	q, ultimo := g.pinta, t.pintura.acabado
	q.recta = mayusPulsada() && ultimo != nil && ultimo.con == q.con
	modo, largo := op.Estabilizador()
	if q.recta {
		modo, largo = puntas.SinEstabilizar, 0
	}
	q.captura = puntas.Capturar(modo, largo, t.radio, pintando.CanalesDe(q.obra.Punta))
	t.a.ed.lienzo.PonerDeprisa(true)
	if q.recta {
		x, y := t.enLargos(ultimo.donde)
		q.captura.Mover(puntas.Pulso{X: x, Y: y, T: -0.25, Canales: q.canales(t.pulso.presion)})
	}
	t.moverPincel(q, g.desde, time.Since(q.empezo).Seconds(), t.pulso.presion)
	t.trazado(g)
}

// enLargos es un punto de la foto en veces su lado largo, que es como los quiere la captura, y
// deLargos, al revés.
func (t *taller) enLargos(p punto) (x, y float64) {
	w, h := t.a.ed.medidas()
	largo := max(w, h)
	return p[0] * w / largo, p[1] * h / largo
}

func (t *taller) deLargos(p puntas.Pulso) punto {
	w, h := t.a.ed.medidas()
	largo := max(w, h)
	return punto{p.X * largo / w, p.Y * largo / h}
}

func (t *taller) moverPincel(q *gestoDePintar, p punto, cuando float64, presion float32) {
	q.ultimo, q.visto = p, cuando
	x, y := t.enLargos(t.a.ed.aFoto(p))
	q.captura.Mover(puntas.Pulso{X: x, Y: y, T: cuando, Canales: q.canales(presion)})
}

// canales es lo que cuenta un lápiz de sí mismo; un ratón y un dedo no aprietan. Al levantarlo ya no
// se sabe cuánto: vale lo de antes.
func (q *gestoDePintar) canales(presion float32) map[string]float64 {
	if presion > 0 {
		q.presion = presion
	}
	if q.presion <= 0 {
		return nil
	}
	return map[string]float64{model.CanalPresion: float64(q.presion)}
}

// entrePuntos es lo menos que tarda un lápiz de uno de los que mide al siguiente, en segundos.
const entrePuntos = 1.0 / 240

// llevarPincel es ir hasta ese punto del marco, y antes, por donde haya pasado el lápiz. De esos no
// se sabe cuándo: se reparten el tiempo.
func (t *taller) llevarPincel(q *gestoDePintar, p punto, ancho, alto float64) {
	ahora, por := time.Since(q.empezo).Seconds(), append(slices.Clone(t.pulso.antes), pasoDeLapiz{p, t.pulso.presion})
	cada := ahora - q.visto
	if n := len(por); n > 1 {
		cada = max(cada/float64(n), entrePuntos)
	}
	for _, paso := range por {
		if donde, hay := q.enSuEje(t.alPintar(paso.en), mayusPulsada(), ancho, alto); hay {
			t.moverPincel(q, donde, q.visto+cada, paso.presion)
		}
	}
}

// seguirPintando es llevar la mano a otro punto del marco.
func (t *taller) seguirPintando(g *gesto, p punto) {
	e, q := t.a.ed, g.pinta
	ancho, alto := e.lienzo.medida()
	dx, dy := (p[0]-g.desde[0])*ancho, (p[1]-g.desde[1])*alto
	switch q.que {
	case hacerColor:
		t.tomarColor(p)
	case hacerDePunta:
		t.radio = redondeado(acotado(q.radio*math.Exp(dx/150), radioMinimo, radioMaximo))
		t.dureza = redondeado(acotado(q.dureza-dy/200, 0, 1))
		t.a.pintarEncima()
	case hacerToque: // hacia la derecha, más tolerancia
		if math.Abs(dx) > sinRumbo {
			t.rellenar(g, math.Round(100*acotado(t.pintura.op[q.con]["tolerancia"]+dx/400, 0, 0.6))/100)
		}
	default:
		t.llevarPincel(q, p, ancho, alto)
		if t.pintura.op[q.con]["estabiliza"] == puntas.Cuerda {
			quieto := t.deLargos(q.captura.Quieto())
			t.pintura.cuerda = append([]punto{p}, enElMarco(e.encuadre(), []punto{quieto})...)
		}
		t.trazado(g)
	}
}

// enSuEje es por dónde pasa el pincel: con Mayús, de lado o de arriba abajo desde donde se pulsó.
// False mientras no se sabe.
func (q *gestoDePintar) enSuEje(p punto, mayus bool, ancho, alto float64) (punto, bool) {
	if !mayus {
		q.recta, q.eje = false, nil
	}
	if !mayus || q.recta {
		return p, true
	}
	if q.eje == nil {
		q.eje = &ejeDeTrazo{q.ultimo, sinEje}
	}
	de := q.eje.de
	if q.eje.hacia == sinEje {
		dx, dy := math.Abs(p[0]-de[0])*ancho, math.Abs(p[1]-de[1])*alto
		if max(dx, dy) < sinRumbo {
			return p, false
		}
		if q.eje.hacia = 0; dy >= dx {
			q.eje.hacia = 1
		}
	}
	if q.eje.hacia == 0 {
		return punto{p[0], de[1]}, true
	}
	return punto{de[0], p[1]}, true
}

// soltarPintando acaba el gesto.
func (t *taller) soltarPintando(g *gesto) {
	q := g.pinta
	if q.que != hacerTrazo {
		return
	}
	q.captura.Acabar()
	t.trazado(g)
	hechos := q.captura.Puntos()
	t.pintura.acabado = &finDeTrazo{q.con, t.deLargos(hechos[len(hechos)-1])}
}

// anularPintura deja como estaba lo que se esté pintando, y dice si había algo.
func (t *taller) anularPintura() bool {
	if t.gesto == nil || t.gesto.pinta == nil {
		return false
	}
	t.anular()
	return true
}

// ---- Lo que queda ----

// trazado pone en la receta lo capturado hasta ahora.
func (t *taller) trazado(g *gesto) {
	q := g.pinta
	de := q.obra.Trazo
	// Con el pincel de siempre, un trazo de los de siempre.
	if q.obra.Punta == nil && len(de.Params) == 0 && (q.enMascara || q.obra.Capa.Tipo != model.PasoPintura) {
		hechos := q.captura.Puntos()
		linea := make([]punto, len(hechos))
		for i, p := range hechos {
			linea[i] = t.deLargos(p)
		}
		t.dejarTrazo(g, trazoDe(linea, de.Radio, de.Dureza, de.Borrar))
		return
	}
	w, h := t.a.ed.medidas()
	t.dejarTrazo(g, q.captura.EnTrazo(de, [2]float64{w, h}))
}

// dejarTrazo lo pone en lugar del que hubiera dejado el mismo gesto.
func (t *taller) dejarTrazo(g *gesto, nuevo model.Trazo) {
	e, q := t.a.ed, g.pinta
	if q.lleno {
		return
	}
	r, n, err := q.conEse(model.Receta(g.antes), nuevo)
	// Lo que no son puntos solo puede dejar de valer con lo primero que se deja.
	if err == nil && (r.PuntosDePincel() > model.MaxPuntosPincel || !q.vale && r.Valida() != nil) {
		err = pintando.ErrLlena
	}
	if err != nil {
		q.lleno = true
		t.avisar(map[error]string{pintando.ErrBloqueada: "editor.layerIsLocked", pintando.ErrLlena: "editor.tooManyPoints"}[err])
		return
	}
	g.n, q.vale = n, true
	t.poniendo(g, r)
	q.deja = e.receta
}

// conEse es la receta con ese trazo, y en qué capa cae.
func (q *gestoDePintar) conEse(r model.Receta, nuevo model.Trazo) (_ model.Receta, n int, err error) {
	if !q.enMascara {
		return pintando.Pintado(r, q.n, q.obra, nuevo, r.Seleccion)
	}
	r = arbol.Cambiar(r, []int{q.n}, func(p *api.PasoReceta) {
		if p.Bloqueo {
			err = pintando.ErrBloqueada
			return
		}
		conParte(q.parte, func(p *api.PasoReceta) {
			if con, cabe := pintando.EnSuMascara(*p, nuevo, q.obra.Punta); cabe {
				*p = con
			} else {
				err = pintando.ErrLlena
			}
		})(p)
	})
	return r, q.n, err
}

// ---- Lo que mira ----

// loUltimo hace aparte lo que se le pide. Mientras haya algo haciéndose, solo se guarda lo último,
// que es lo que cuenta al arrastrar.
func (t *taller) loUltimo(hacer func() (acabar func())) {
	p := &t.pintura
	if p.haciendo {
		p.falta = hacer
		return
	}
	p.haciendo = true
	sigue := t.siSigue()
	t.aparte(func() func() {
		acabar := hacer()
		return func() {
			if p.haciendo = false; sigue() {
				acabar()
			}
			if falta := p.falta; falta != nil {
				p.falta = nil
				t.loUltimo(falta)
			}
		}
	})
}

// mirar es lo que se ve con esa receta, para mirar en ello: se pinta al pedirlo, y la última se
// guarda. Lo que devuelve va fuera del hilo de la interfaz.
func (t *taller) mirar(r model.Receta) func() *image.NRGBA {
	e, m := t.a.ed, &t.pintura.mirada
	fuente, origen, clave := e.fuente, e.origen(), api.Receta(r).Canonica()
	otras := render.OtrasDeEditar(e.otras.buscar)
	return func() *image.NRGBA {
		if m.de != fuente || m.clave != clave {
			a := render.Avance{Otras: otras}
			*m = loMirado{fuente, clave, render.NRGBA(a.Capas(enPequenyo(fuente, ladoAlMirar), r, origen))}
		}
		return m.img
	}
}

// loQueMira es de dónde saca un bote lo que se parece.
func (t *taller) loQueMira(g *gesto) model.Receta {
	r, q := model.Receta(g.antes), g.pinta
	switch mira := t.pintura.op[q.con]["mira"]; {
	case mira == pintando.MiraTodo:
		return r
	case q.n < 0 && mira == pintando.MiraCapa:
		return model.Receta(sinCapas(g.antes))
	case q.n < 0:
		return r
	case mira == pintando.MiraCapa:
		return arbol.Aislar(r, q.n)
	}
	return arbol.Hasta(r, q.n, true)
}

// rellenar pinta lo que se parece a donde se tocó.
func (t *taller) rellenar(g *gesto, tolerancia float64) {
	e, q := t.a.ed, g.pinta
	mirada, unido, sitio := t.mirar(t.loQueMira(g)), t.pintura.op[q.con]["unido"] != 0, e.encuadre()
	t.loUltimo(func() func() {
		z, hay := zona.Parecida(mirada(), g.desde, tolerancia, unido)
		return func() {
			if t.pintura.toque != g || !historia.LaMisma(model.Receta(e.receta), model.Receta(q.deja)) {
				return
			}
			if !hay {
				t.avisar("editor.wandNothing")
				return
			}
			e.aviso = ""
			nuevo := q.obra.Trazo
			for i := 0; i+1 < len(z.Puntos); i += 2 {
				x, y := sitio.AFoto(z.Puntos[i], z.Puntos[i+1])
				nuevo.Puntos = append(nuevo.Puntos, zona.AlAlcance(x), zona.AlAlcance(y))
			}
			t.dejarTrazo(g, nuevo)
		}
	})
}

// tomarColor pone para pintar el que se ve ahí.
func (t *taller) tomarColor(p punto) {
	mirada := t.mirar(model.Receta(t.a.ed.receta))
	t.loUltimo(func() func() {
		c, hay := colorVisto(mirada(), p)
		return func() {
			if hay {
				t.color = c
			}
			if t.gesto == nil { // y si no, el panel va al soltar
				t.a.pintarEditor()
			}
		}
	})
}

// colorVisto es la media de lo que hay alrededor de un punto, sin lo que se transparenta; false si no
// hay nada.
func colorVisto(img *image.NRGBA, p punto) (c [3]float64, hay bool) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	x, y := int(math.Floor(acotado(p[0], 0, 1)*float64(w))), int(math.Floor(acotado(p[1], 0, 1)*float64(h)))
	tapa := 0.0
	trozo := image.Rect(x-1, y-1, x+2, y+2).Intersect(img.Rect)
	for j := trozo.Min.Y; j < trozo.Max.Y; j++ {
		for i := trozo.Min.X; i < trozo.Max.X; i++ {
			px := img.Pix[img.PixOffset(i, j):]
			a := float64(px[3])
			for k := range c {
				c[k] += float64(px[k]) * a
			}
			tapa += a
		}
	}
	if tapa == 0 {
		return c, false
	}
	for k := range c {
		c[k] = redondeado(c[k] / tapa / 255)
	}
	return c, true
}

// ---- El teclado ----

// cifras es un número que se escribe con las del teclado, que se recuerdan de una a otra.
type cifras struct {
	antes  int
	cuando time.Time
	que    string
}

// valor es lo que vale lo escrito: una, de diez en diez, y dos seguidas, lo justo.
func (c *cifras) valor(que string, n int, ahora time.Time) float64 {
	sigue := c.que == que && ahora.Sub(c.cuando) < seguidas
	junto := 10*c.antes + n
	c.antes, c.cuando, c.que = n, ahora, que
	switch {
	case !sigue:
		return float64(cmp.Or(n, 10)) / 10
	case junto == 0:
		junto = 1
	}
	c.cuando = time.Time{} // con dos, lo que venga es otro número
	return float64(junto) / 100
}

// cifra es una del teclado: la opacidad de lo que se pinta —con Mayús, el flujo— o, moviendo, la de
// la capa elegida. Dice si era de alguien.
func (t *taller) cifra(n int) bool {
	e, que := t.editor(), mandoOpacidad
	if e == nil {
		return false
	}
	if mayusPulsada() {
		que = "flujo"
	}
	if uso := t.usoDePintar(); uso != nil {
		suyo := func(m mandoDeCapa) bool { return m.P == que }
		if !slices.ContainsFunc(uso.Grupos, func(g grupoDeMandos) bool { return slices.ContainsFunc(g.Mandos, suyo) }) {
			return false
		}
		t.ajustar(func() { t.conOpciones(map[string]float64{que: t.pintura.cifras.valor(t.puesta+que, n, time.Now())}) })
		return true
	}
	capa := e.elegida()
	if t.puesta != herramientaMover || que != mandoOpacidad || capa == nil {
		return false
	}
	if _, hay := capa.Params[que]; !hay {
		return false
	}
	x := t.pintura.cifras.valor(fmt.Sprint("capa", e.capaElegida), n, time.Now())
	t.conCapa(que, func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{que: x}) })
	return true
}

// girarPunta la gira con las flechas, de quince en quince grados o, con Mayús, de uno en uno.
func (t *taller) girarPunta(hacia float64) bool {
	if t.usoDePintar() == nil {
		return false
	}
	if !mayusPulsada() {
		hacia *= 15
	}
	giro := math.Round(pintando.EnVuelta(t.pintura.op[t.puesta]["giro"] + hacia))
	t.ajustar(func() { t.conOpciones(map[string]float64{"giro": giro}) })
	return true
}

// cifraDe es la de una tecla, si es de una.
func cifraDe(k fyne.KeyName) (n int, es bool) {
	if len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
		return int(k[0] - '0'), true
	}
	return 0, false
}

// ---- Lo que se dibuja encima ----

// encimaDeLaPintura son la cuerda que tira del pincel y los ejes en los que se repite lo que se
// pinta, con sus asas.
func (t *taller) encimaDeLaPintura(s *sobreLaFoto, sitio render.Encuadre) {
	uso := t.usoDePintar()
	if uso == nil {
		return
	}
	if len(t.pintura.cuerda) > 0 {
		s.Lineas = append(s.Lineas, t.pintura.cuerda)
	}
	op := t.pintura.op[t.puesta]
	if !uso.Punta || op["simetria"] == 0 {
		return
	}
	w, h := t.a.ed.medidas()
	lineas, asas := ejesDeSimetria(op, sitio, w, h, t.conOpciones)
	s.Lineas = append(s.Lineas, lineas...)
	if op["fija"] == 0 {
		t.asas = asas
		s.Asas = append(s.Asas, t.asasPuestas()...)
	}
}

// ejesDeSimetria son sus líneas, de borde a borde de la foto, y las asas de llevarlos a otro sitio y
// de girarlos.
func ejesDeSimetria(op pintando.Opciones, sitio render.Encuadre, w, h float64, poner func(map[string]float64)) (lineas [][]punto, asas []asaDeCapa) {
	cx, cy := op["sx"]*w, op["sy"]*h
	// eje es hacia dónde va uno, y cuánto hay hasta el borde de la foto por cada lado.
	eje := func(grados float64) (en func(d float64) punto, lejos, detras float64) {
		sen, cos := math.Sincos(grados * math.Pi / 180)
		dx, dy := -sen, cos
		hasta := func(x, y float64) float64 {
			d := math.Inf(1)
			for _, l := range [...][3]float64{{x, cx, w}, {y, cy, h}} {
				if l[0] > 0 {
					d = min(d, (l[2]-l[1])/l[0])
				} else if l[0] < 0 {
					d = min(d, -l[1]/l[0])
				}
			}
			return d
		}
		return func(d float64) punto {
			x, y := sitio.AMarco((cx+dx*d)/w, (cy+dy*d)/h)
			return punto{x, y}
		}, hasta(dx, dy), hasta(-dx, -dy)
	}
	for k := range int(op["simetria"]) {
		en, lejos, detras := eje(op["sangulo"] + 180*float64(k)/op["simetria"])
		lineas = append(lineas, []punto{en(-detras), en(lejos)})
	}
	en, lejos, detras := eje(op["sangulo"])
	signo := 1.0
	if lejos <= detras {
		signo, lejos = -1, detras
	}
	centro := en(0)
	return lineas, []asaDeCapa{
		{en: centro, ajustar: func(a punto) {
			x, y := sitio.AFoto(a[0], a[1])
			poner(map[string]float64{"sx": redondeado(acotado(x, 0, 1)), "sy": redondeado(acotado(y, 0, 1))})
		}},
		{en: en(signo * min(0.2*max(w, h), lejos*0.9)), suelta: true, ajustar: func(a punto) {
			x, y := sitio.AFoto(a[0], a[1])
			paso := 1.0
			if mayusPulsada() {
				paso = 15
			}
			grados := math.Atan2(-(x*w-cx)*signo, (y*h-cy)*signo) * 180 / math.Pi
			poner(map[string]float64{"sangulo": pintando.EnVuelta(paso * math.Round(grados/paso))})
		}},
	}
}
