// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image"
	"log/slog"
	"math"
	"reflect"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
)

// # Las herramientas de seleccionar
//
// Marco, lazo, varita, pincel y objeto (`useSeleccion.ts`): traducen el puntero a una máscara y
// se la dan al historial. Qué es una selección se cuenta en `nucleo/photos/seleccion`.
//
// Al pulsar, Mayús suma, Alt resta y las dos se quedan con lo que cogen ambas. Ya arrastrando,
// Mayús hace el marco cuadrado y Alt lo abre desde su centro.

const (
	marcoRectangulo = "rectangulo"
	marcoElipse     = "elipse"
	marcoFila       = "fila"
	marcoColumna    = "columna"

	lazoLibre     = "libre"
	lazoPoligonal = "poligonal"
	lazoMagnetico = "magnetico"

	brochaSeleccionar = "seleccionar"

	// llevarSeleccion es lo que hace el marco o el lazo cuando se pulsa dentro de lo que ya hay.
	llevarSeleccion = "mover"

	// ladoSeleccion es el de la foto que se mira para saber qué se coge.
	ladoSeleccion = 1024
	// cercaDelGolpe: un toque así de cerca del primero cierra el lazo, y uno así de cerca del
	// último también. En puntos.
	cercaDelGolpe = 9

	toleranciaMinima, toleranciaMaxima = 0.01, 0.6
)

// opcionesDeSeleccion es cómo están las herramientas.
type opcionesDeSeleccion struct {
	modo                   seleccion.Modo
	forma, lazo, brocha    string
	cuadrada, centrada     bool
	bordes                 bool // el pincel se para en los bordes de lo que hay en la foto
	unida                  bool // la varita coge solo lo que está junto
	tolerancia, difuminado float64
	modelo                 int
}

// lazoAbierto es uno que se hace a golpes, todavía sin cerrar. Los puntos, en fracciones de la
// foto de partida.
type lazoAbierto struct {
	camino []punto
	// golpes es cuánto medía el camino en cada uno, para poder quitar el último.
	golpes []int
	// hasta es por donde iría hasta el puntero, y ultimo, dónde se dio el último golpe.
	hasta  []punto
	ultimo punto
	modo   seleccion.Modo
	// va es a dónde ha ido el puntero, si se está buscando por dónde.
	va    *punto
	yendo bool
}

// gestoDeSeleccion es lo de un gesto que selecciona.
type gestoDeSeleccion struct {
	que        string
	modo       seleccion.Modo
	mayus, alt bool // ya estaban pulsadas: dicen cómo se junta, y no la forma
	movido     bool
}

// loSeleccionado es lo que el taller sabe de la selección. Cuál es, lo dice el historial.
type loSeleccionado struct {
	op    opcionesDeSeleccion
	vista string
	// moviendo es que se está llevando a otro sitio, con sus asas.
	moviendo bool
	abierto  *lazoAbierto
	// ocupadas son las cuentas que no han vuelto.
	ocupadas int
	ultima   *model.Mascara
	// mirada es la foto que se mira, reducida, y miradaDe, de cuál salió.
	mirada, miradaDe *image.NRGBA
	// iman e imanDe son del lazo magnético; solo los toca la cola.
	iman   *zona.Iman
	imanDe *image.NRGBA
	cola   []func() func()
	coge   loQueCoge
	// llegadas son las fotos de otras capas que han llegado: con ellas cambia lo que ocupa una.
	llegadas int
}

func nuevaSeleccion() loSeleccionado {
	return loSeleccionado{
		vista: catalogo().Seleccion.Vistas[0].ID,
		op: opcionesDeSeleccion{
			modo: seleccion.Nueva, forma: marcoRectangulo, lazo: lazoLibre, brocha: brochaSeleccionar,
			bordes: true, unida: true, tolerancia: 0.12,
		},
	}
}

// altPulsada dice si lo está: resta de lo seleccionado, o vuelve a apuntar de dónde se clona. En
// variable, para que las pruebas la pulsen sin teclado.
var altPulsada = func() bool {
	d, hay := fyne.CurrentApp().Driver().(desktop.Driver)
	return hay && d.CurrentKeyModifiers()&fyne.KeyModifierAlt != 0
}

// ---- Fuera del hilo de la interfaz ----

// aparte hace fuera del hilo de la interfaz lo que tarda, de una en una y en su orden; lo que
// devuelve corre ya en él.
func (t *taller) aparte(hacer func() (acabar func())) {
	t.sel.cola = append(t.sel.cola, hacer)
	if len(t.sel.cola) == 1 {
		t.siguiente()
	}
}

func (t *taller) siguiente() {
	e, hacer := t.a.ed, t.sel.cola[0]
	t.a.enSesion(func(context.Context) {
		acabar := hacer()
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, func() {
			acabar()
			if t.sel.cola = t.sel.cola[1:]; len(t.sel.cola) > 0 {
				t.siguiente()
			}
		})
	})
}

// siSigue dirá si se sigue en la misma foto, y se puede tocar: lo que se empezó en la vista de una capa
// no es de la foto que la lleva.
func (t *taller) siSigue() func() bool {
	suyo := t.a.ed.loEditado
	return func() bool { return t.editor() != nil && t.a.ed.loEditado == suyo }
}

// deVueltaA vuelve al hilo de la interfaz, si se sigue en ese editor. No mira la generación, como
// [App.hilo]: la galería puede refrescarse debajo mientras se edita.
func (a *App) deVueltaA(e *estadoEditor, f func()) {
	fyne.Do(func() {
		if !a.cerrada && a.ed == e {
			f()
		}
	})
}

// pidiendo es [taller.aparte] diciéndolo: buscar el sujeto de una foto tarda un segundo.
func (t *taller) pidiendo(hacer func() (acabar func())) {
	e, espera, sigue := t.a.ed, t.a.v.Traduce("editor.selWorking"), t.siSigue()
	t.sel.ocupadas++
	e.aviso = espera
	t.a.pintarEditor()
	t.aparte(func() func() {
		acabar := hacer()
		return func() {
			t.sel.ocupadas--
			if e.aviso == espera {
				e.aviso = ""
			}
			if sigue() {
				acabar()
			}
			t.a.pintarEditor()
		}
	})
}

// loQueCoge es la cobertura de una máscara, que se calcula aparte: con el borde refinado, la de
// una foto grande tarda medio segundo.
type loQueCoge struct {
	coge     *image.Alpha
	de       *image.NRGBA
	k        *model.Mascara
	con      int // [loSeleccionado.llegadas]
	pidiendo bool
}

// cobertura es la de esa máscara en esa foto, colocada con esa receta, o, mientras llega, la última;
// nil si no hay ninguna.
func (t *taller) cobertura(c *loQueCoge, r model.Receta, foto *image.NRGBA, k *model.Mascara) *image.Alpha {
	if k == nil || foto == nil {
		c.coge, c.de, c.k = nil, nil, nil
		return nil
	}
	if c.pidiendo || c.de == foto && c.con == t.sel.llegadas && reflect.DeepEqual(c.k, k) {
		return c.coge
	}
	if seleccion.EsToda(k) {
		toda := image.NewAlpha(foto.Rect)
		for i := range toda.Pix {
			toda.Pix[i] = 255
		}
		c.coge, c.de, c.k, c.con = toda, foto, k, t.sel.llegadas
		return toda
	}
	e, con := t.a.ed, t.sel.llegadas
	origen, otras := e.origen(), render.OtrasDeEditar(e.otras.buscar)
	c.pidiendo = true
	t.a.enSesion(func(context.Context) {
		coge := render.Cobertura(foto, foto, r, k, origen, otras)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, func() {
			c.pidiendo, c.coge, c.de, c.k, c.con = false, coge, foto, k, con
			// Y, si mientras tanto ha cambiado, la de ahora. Los mandos de una copia van con lo que ocupa, y
			// los visores, con lo que coge.
			if t.gesto == nil && (c == &t.trozo.loQueCoge || c == &t.sel.coge && t.luz.abierto && t.luz.seleccion) {
				t.a.pintarEditor()
			} else {
				t.a.pintarEncima()
			}
		})
	})
	return c.coge
}

// ---- Lo que hay seleccionado ----

func (e *estadoEditor) seleccionada() *model.Mascara { return e.receta.Seleccion }

// seleccionar cambia lo seleccionado. Los cambios seguidos con la misma clave se deshacen juntos.
func (t *taller) seleccionar(k *model.Mascara, clave string) {
	e := t.editor()
	if e == nil {
		return
	}
	if k != nil {
		t.sel.ultima = k
	}
	t.a.ponerHistorial(e.seleccionar(k, clave))
}

// dejar la deja seleccionada, por su contorno si ya no cabe de otra manera.
func (t *taller) dejar(k *model.Mascara, clave string) {
	if seleccion.Cabe(k) {
		t.seleccionar(k, clave)
		return
	}
	t.aplanada(*k, func(z model.Trazo) { t.seleccionar(deZona(z), clave) })
}

// ponerEnLaSeleccion la junta con lo que ya hay.
func (t *taller) ponerEnLaSeleccion(k model.Mascara, modo seleccion.Modo) {
	if e := t.editor(); e != nil {
		t.dejar(seleccion.Junta(e.seleccionada(), k, modo), "")
	}
}

func deZona(z ...model.Trazo) *model.Mascara {
	return &model.Mascara{Tipo: model.MascaraPincel, Trazos: z}
}

// suave es con el borde difuminado, si se ha pedido.
func (t *taller) suave(k model.Mascara) model.Mascara {
	if t.sel.op.difuminado <= 0 {
		return k
	}
	p := "suavizado"
	if k.Tipo == model.MascaraPincel {
		p = "difuminado"
	}
	k.Params = conParams(api.PasoReceta{Params: k.Params}, map[string]float64{p: t.sel.op.difuminado}).Params
	return k
}

// laMirada es la foto en la que se busca qué coger: la que se ve, sin capas.
func (t *taller) laMirada() *image.NRGBA {
	s, fuente := &t.sel, t.a.ed.fuente
	if s.miradaDe != fuente {
		s.mirada, s.miradaDe = enPequenyo(fuente, ladoSeleccion), fuente
	}
	return s.mirada
}

// rodeada es la línea de lo que coge una cobertura, en fracciones de la foto de partida.
func rodeada(coge *image.Alpha, en render.Encuadre) (model.Trazo, bool) {
	z, hay := zona.Rodear(coge, zona.MaxPuntos)
	if !hay {
		return z, false
	}
	for i := 0; i+1 < len(z.Puntos); i += 2 {
		x, y := en.AFoto(z.Puntos[i], z.Puntos[i+1])
		z.Puntos[i], z.Puntos[i+1] = zona.AlAlcance(x), zona.AlAlcance(y)
	}
	return z, true
}

// aplanada la rodea por su contorno: pierde lo que cogía a medias, y a cambio cabe en cualquier
// sitio.
func (t *taller) aplanada(k model.Mascara, al func(model.Trazo)) {
	e := t.a.ed
	foto, en, r, origen, otras := t.laMirada(), e.encuadre(), model.Receta(e.receta), e.origen(), render.OtrasDeEditar(e.otras.buscar)
	t.pidiendo(func() func() {
		z, hay := rodeada(render.Cobertura(foto, foto, r, &k, origen, otras), en)
		return func() {
			if hay {
				al(z)
			}
		}
	})
}

// cogerDeLaFoto selecciona lo que se encuentre en ella.
func (t *taller) cogerDeLaFoto(busca func(foto *image.NRGBA) *image.Alpha, modo seleccion.Modo) {
	e := t.editor()
	if e == nil || e.fuente == nil {
		return
	}
	foto, en, antes := t.laMirada(), e.encuadre(), e.seleccionada()
	t.pidiendo(func() func() {
		z, hay := rodeada(busca(foto), en)
		return func() {
			switch {
			case !hay:
				e.aviso = t.a.v.Traduce("editor.wandNothing")
			// Si mientras tanto se ha seleccionado otra cosa, llega tarde para ponerse en su lugar.
			case modo != seleccion.Nueva || reflect.DeepEqual(antes, e.seleccionada()):
				t.ponerEnLaSeleccion(t.suave(*deZona(z)), modo)
			}
		}
	})
}

func (t *taller) alSujeto() { t.cogerDeLaFoto(render.Sujeto, t.sel.op.modo) }

// volverASeleccionar pone la última que hubo.
func (t *taller) volverASeleccionar() {
	if t.sePuedeVolver() {
		t.seleccionar(t.sel.ultima, "")
	}
}

func (t *taller) sePuedeVolver() bool {
	e := t.editor()
	return e != nil && e.seleccionada() == nil && t.sel.ultima != nil
}

// corregirSeleccion tapa lo seleccionado con lo que haya al lado.
func (t *taller) corregirSeleccion() {
	e := t.editor()
	if e == nil || e.seleccionada() == nil {
		return
	}
	tapar := func(trazos ...model.Trazo) {
		i := slices.IndexFunc(trazos, func(z model.Trazo) bool { return !z.Borrar })
		if i >= 0 {
			paso := t.copia(model.PasoCorregir, trazos[i], nil)
			paso.Mascara = deZona(trazos...)
			t.ponerPaso(paso)
		}
	}
	if k := e.seleccionada(); k.Tipo == model.MascaraPincel && !k.Invertida {
		tapar(k.Trazos...)
	} else {
		t.aplanada(*k, func(z model.Trazo) { tapar(z) })
	}
}

// ---- El puntero ----

// modoDelGesto es cómo se junta lo que se empieza ahora.
func (t *taller) modoDelGesto(mayus, alt bool) seleccion.Modo {
	switch {
	case mayus && alt:
		return seleccion.Cortar
	case mayus:
		return seleccion.Sumar
	case alt:
		return seleccion.Restar
	}
	return t.sel.op.modo
}

// empezarASeleccionar es pulsar con una de seleccionar. Dice si hay algo que arrastrar.
func (t *taller) empezarASeleccionar(g *gesto, donde punto) bool {
	s, que := &t.sel, t.puesta
	mayus, alt := mayusPulsada(), altPulsada()
	modo := t.modoDelGesto(mayus, alt || t.pulso.quita())
	if que == herramientaLazo && s.op.lazo != lazoLibre {
		t.golpe(donde, modo)
		return false
	}
	if (que == herramientaMarco || que == herramientaLazo) && modo == seleccion.Nueva && t.dentroDeLaSeleccion(g.desde) {
		que = llevarSeleccion
	}
	if que == herramientaMarco {
		g.desde = t.pegarPunto(g.desde, comoVa{})
	}
	g.sel, g.puntos = &gestoDeSeleccion{que: que, modo: modo, mayus: mayus, alt: alt}, []punto{donde}
	t.gesto = g
	switch que {
	case herramientaVarita:
		t.probar(g, s.op.tolerancia)
	case herramientaBrocha:
		t.trazo = g.puntos
		t.a.pintarEncima()
	}
	return true
}

// dentroDeLaSeleccion dice si ese punto del marco ya está cogido.
func (t *taller) dentroDeLaSeleccion(p punto) bool {
	coge := t.sel.coge.coge
	if t.a.ed.seleccionada() == nil || coge == nil {
		return false
	}
	w, h := coge.Rect.Dx(), coge.Rect.Dy()
	return coge.Pix[min(h-1, int(p[1]*float64(h)))*coge.Stride+min(w-1, int(p[0]*float64(w)))] > 127
}

// seguirSeleccionando es arrastrar con una de ellas.
func (t *taller) seguirSeleccionando(g *gesto, p punto) {
	e, s := t.a.ed, &t.sel
	g.sel.movido = true
	donde := e.aFoto(p)
	switch g.sel.que {
	case llevarSeleccion:
		de, m := g.puntos[0], e.origen()
		k := seleccion.Movida(g.antes.Seleccion, punto{donde[0] - de[0], donde[1] - de[1]}, punto{float64(m.X), float64(m.Y)})
		t.seleccionar(k, g.clave)
		return
	case herramientaVarita: // hacia la derecha, más tolerancia
		corrido := (p[0] - g.desde[0]) * float64(e.lienzo.tamPx.Width)
		t.probar(g, math.Round(100*acotado(s.op.tolerancia+corrido/400, toleranciaMinima, toleranciaMaxima))/100)
		return
	case herramientaMarco:
		// Con el Alt que ya estaba al empezar se quita de la selección: no es el de soltarse.
		if !altPulsada() || g.sel.alt {
			p = t.pegarPunto(p, comoVa{})
		} else {
			t.despegar()
		}
		g.puntos = t.marcoEntre(g.desde, p, s.op.cuadrada || mayusPulsada() && !g.sel.mayus, s.op.centrada || altPulsada() && !g.sel.alt)
	case herramientaObjeto:
		g.puntos = figuraEntre(g.desde, p, false)
	default:
		t.recorrer(g, p)
	}
	if g.sel.que == herramientaMarco || g.sel.que == herramientaObjeto {
		for i, q := range g.puntos {
			g.puntos[i] = e.aFoto(q)
		}
	}
	t.trazo = g.puntos
	t.a.pintarEncima()
}

// marcoEntre son los puntos del marco que va de un punto a otro, en fracciones del marco.
func (t *taller) marcoEntre(a, b punto, cuadrada, centrada bool) []punto {
	ancho, alto := t.a.ed.encuadre().Medidas()
	dx, dy := b[0]-a[0], b[1]-a[1]
	// De lado a lado, y al menos de un píxel de grueso.
	banda := func(v, d, n float64) (float64, float64) {
		de, hasta := math.Floor(min(v, v+d)*n), math.Ceil(max(v, v+d)*n)
		return de / n, max(de+1, hasta) / n
	}
	switch t.sel.op.forma {
	case marcoFila:
		de, hasta := banda(a[1], dy, alto)
		return figuraEntre(punto{0, de}, punto{1, hasta}, false)
	case marcoColumna:
		de, hasta := banda(a[0], dx, ancho)
		return figuraEntre(punto{de, 0}, punto{hasta, 1}, false)
	}
	if cuadrada {
		lado := max(math.Abs(dx)*ancho, math.Abs(dy)*alto)
		dx, dy = math.Copysign(lado/ancho, dx), math.Copysign(lado/alto, dy)
	}
	de := a
	if centrada {
		de = punto{a[0] - dx, a[1] - dy}
	}
	return figuraEntre(de, punto{a[0] + dx, a[1] + dy}, t.sel.op.forma == marcoElipse)
}

// probar es la varita: selecciona lo que se parece a donde se pulsó.
func (t *taller) probar(g *gesto, tolerancia float64) {
	e, s := t.a.ed, &t.sel
	var k model.Mascara
	if s.op.unida {
		z, hay := zona.Parecida(t.enLaMesa(), g.puntos[0], tolerancia, true)
		if !hay {
			t.avisar("editor.wandNothing")
			return
		}
		k = *deZona(z)
	} else {
		c := colorEn(e.fuente, g.desde)
		k = model.Mascara{Tipo: model.MascaraMuestra, Params: map[string]float64{
			"r": redondeado(c[0]), "g": redondeado(c[1]), "b": redondeado(c[2]),
			"modelo": float64(s.op.modelo), "tolerancia": tolerancia, "suavidad": 0,
		}}
	}
	e.aviso = ""
	t.dejar(seleccion.Junta(g.antes.Seleccion, t.suave(k), g.sel.modo), g.clave)
}

// soltarSeleccionando acaba uno de sus gestos.
func (t *taller) soltarSeleccionando(g *gesto) {
	switch s := g.sel; {
	case s.que == herramientaBrocha:
		t.pasada(g)
	case s.que == herramientaVarita, s.que == llevarSeleccion && s.movido:
	case !s.movido: // un toque sin arrastrar es soltar lo que había
		if s.modo == seleccion.Nueva {
			t.seleccionar(nil, "")
		}
	case s.que == herramientaObjeto:
		en := t.a.ed.encuadre()
		x0, y0 := en.AMarco(g.puntos[0][0], g.puntos[0][1])
		x1, y1 := en.AMarco(g.puntos[2][0], g.puntos[2][1])
		t.cogerDeLaFoto(func(foto *image.NRGBA) *image.Alpha {
			w, h := float64(foto.Rect.Dx()), float64(foto.Rect.Dy())
			px := func(v, n float64) int { return int(math.Round(acotado(v, 0, 1) * n)) }
			return render.Objeto(foto, image.Rect(px(x0, w), px(y0, h), px(x1, w), px(y1, h)))
		}, s.modo)
	default:
		fino := finoDeZona
		if s.que == herramientaMarco {
			fino = finoDeFigura
		}
		if z, hay := zonaDe(g.puntos, fino); hay {
			t.ponerEnLaSeleccion(t.suave(*deZona(z)), s.modo)
		}
	}
}

// pasada es una del pincel: coge lo que hay debajo, hasta donde cambia, o repasa el borde.
func (t *taller) pasada(g *gesto) {
	e, s := t.a.ed, &t.sel
	nuevo := trazoDe(g.puntos, t.radio, t.dureza, false)
	if s.op.brocha != brochaSeleccionar {
		t.dejar(seleccion.Retocada(e.seleccionada(), *deZona(nuevo), s.op.brocha), "")
		return
	}
	modo := g.sel.modo
	if modo == seleccion.Nueva { // cada pasada suma: pintar en dos veces no es empezar otra vez
		modo = seleccion.Sumar
	}
	if !s.op.bordes {
		t.ponerEnLaSeleccion(t.suave(*deZona(nuevo)), modo)
		return
	}
	en := e.encuadre()
	ancho, alto := en.LargoEnElMarco()
	radio := t.radio * min(ancho, alto)
	linea := make([]punto, len(nuevo.Puntos)/2)
	for i := range linea {
		linea[i][0], linea[i][1] = en.AMarco(nuevo.Puntos[2*i], nuevo.Puntos[2*i+1])
	}
	t.cogerDeLaFoto(func(foto *image.NRGBA) *image.Alpha { return zona.Pasada(foto, linea, radio) }, modo)
}

// ---- El lazo que se hace a golpes ----

// separados es a cuántos puntos de la pantalla están dos de la foto.
func (t *taller) separados(a, b punto) float64 {
	m, tam := enElMarco(t.a.ed.encuadre(), []punto{a, b}), t.a.ed.lienzo.tamPx
	return math.Hypot((m[0][0]-m[1][0])*float64(tam.Width), (m[0][1]-m[1][1])*float64(tam.Height))
}

func (t *taller) golpe(p punto, modo seleccion.Modo) {
	l := t.sel.abierto
	if l == nil {
		t.sel.abierto = &lazoAbierto{camino: []punto{p}, golpes: []int{1}, ultimo: p, modo: modo}
		t.a.pintarEditor()
		return
	}
	if t.separados(p, l.ultimo) < cercaDelGolpe || len(l.golpes) > 2 && t.separados(p, l.camino[0]) < cercaDelGolpe {
		t.cerrarLazo()
		return
	}
	l.ultimo, l.hasta = p, nil
	apuntar := func(va ...punto) {
		l.camino = append(l.camino, va...)
		l.golpes = append(l.golpes, len(l.camino))
		t.a.pintarEncima()
	}
	if t.sel.op.lazo == lazoMagnetico {
		t.porElBorde(func() (punto, punto) { return l.camino[len(l.camino)-1], p }, func(va []punto) { apuntar(va...) })
		return
	}
	apuntar(p)
}

// porElBorde busca el camino por los bordes de la foto entre dos puntos, sin el primero. Los
// pregunta al ir a buscarlo: el golpe de antes puede estar todavía en la cola.
func (t *taller) porElBorde(entre func() (de, a punto), al func([]punto)) {
	foto, en, s, sigue := t.laMirada(), t.a.ed.encuadre(), &t.sel, t.siSigue()
	t.aparte(func() func() {
		if s.imanDe != foto {
			s.iman, s.imanDe = zona.NuevoIman(foto), foto
		}
		de, a := entre()
		m := enElMarco(en, []punto{de, a})
		va := s.iman.Camino(m[0], m[1])[1:]
		for i, p := range va {
			va[i][0], va[i][1] = en.AFoto(p[0], p[1])
		}
		return func() {
			if sigue() {
				al(va)
			}
		}
	})
}

// pasar es mover el puntero sin pulsar: con un lazo a medias, por dónde iría hasta ahí.
func (t *taller) pasar(p punto) {
	if t.editor() != nil {
		t.senyalarEnLasReglas(&p)
		t.pasarMidiendo(p)
		t.pasarPorLosNudos(&p)
	}
	l := t.sel.abierto
	if l == nil || t.editor() == nil {
		return
	}
	va := t.a.ed.aFoto(p)
	if t.sel.op.lazo != lazoMagnetico {
		l.hasta = []punto{va}
		t.a.pintarEncima()
		return
	}
	l.va = &va
	t.irHasta(l)
}

// irHasta busca el camino hasta el último sitio por el que ha pasado, uno cada vez.
func (t *taller) irHasta(l *lazoAbierto) {
	if l.yendo || l.va == nil || t.sel.abierto != l {
		return
	}
	a, golpes := *l.va, len(l.golpes)
	l.va, l.yendo = nil, true
	t.porElBorde(func() (punto, punto) { return l.camino[len(l.camino)-1], a }, func(va []punto) {
		if l.yendo = false; t.sel.abierto == l && len(l.golpes) == golpes {
			l.hasta = va
			t.a.pintarEncima()
		}
		t.irHasta(l)
	})
}

// soltarLazo olvida el que hay a medias, y dice si lo había.
func (t *taller) soltarLazo() bool {
	habia := t.sel.abierto != nil
	t.sel.abierto = nil
	return habia
}

// cerrarLazo lo cierra con lo que lleve, y dice si lo había.
func (t *taller) cerrarLazo() bool {
	l := t.sel.abierto
	if l == nil || t.editor() == nil {
		return false
	}
	t.sel.abierto = nil
	fino := finoDeZona
	if t.sel.op.lazo == lazoPoligonal {
		fino = finoDeFigura
	}
	cerrar := func(resto []punto) {
		if z, hay := zonaDe(append(l.camino, resto...), fino); hay {
			t.ponerEnLaSeleccion(t.suave(*deZona(z)), l.modo)
		}
		t.a.pintarEditor()
	}
	if t.sel.op.lazo != lazoMagnetico || len(l.golpes) < 2 && len(t.sel.cola) == 0 {
		cerrar(nil)
		return true
	}
	t.porElBorde(func() (punto, punto) { return l.camino[len(l.camino)-1], l.camino[0] }, cerrar)
	return true
}

// tecla es una sin nada enfocado, o la foto: dice si era de lo que hay puesto.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay unas pocas con sentido.
func (t *taller) tecla(k fyne.KeyName) bool {
	if t.editor() != nil && conNudos(t.puesta) && (t.dibuja() || t.puesta == herramientaPluma && t.teclaDePluma(k) || t.teclaDeNudos(k)) {
		return true
	}
	if n, es := cifraDe(k); es {
		return t.cifra(n)
	}
	switch k {
	case fyne.KeyLeft:
		return t.girarPunta(-1)
	case fyne.KeyRight:
		return t.girarPunta(1)
	case fyne.KeyReturn, fyne.KeyEnter:
		return t.cerrarLazo()
	case fyne.KeyBackspace:
		return t.quitarGolpe()
	}
	return false
}

// quitarGolpe quita el último, y dice si había un lazo a medias.
func (t *taller) quitarGolpe() bool {
	l := t.sel.abierto
	if l == nil {
		return false
	}
	quitar := func() {
		if n := len(l.golpes) - 1; n == 0 {
			t.sel.abierto = nil
		} else {
			l.golpes, l.hasta = l.golpes[:n], nil
			l.camino = l.camino[:l.golpes[n-1]]
			l.ultimo = l.camino[len(l.camino)-1]
		}
		t.a.pintarEditor()
	}
	if t.sel.op.lazo == lazoMagnetico { // detrás de los que aún se están buscando
		t.aparte(func() func() { return quitar })
	} else {
		quitar()
	}
	return true
}

// encimaDeLaSeleccion pone lo seleccionado y lo que se está rodeando.
func (t *taller) encimaDeLaSeleccion(s *sobreLaFoto, sitio render.Encuadre) {
	e, sel, k := t.a.ed, &t.sel, t.a.ed.seleccionada()
	if k == nil || e.fuente == nil {
		t.cobertura(&sel.coge, model.Receta{}, nil, nil)
	} else {
		s.Seleccion, s.Vista = t.cobertura(&sel.coge, model.Receta(e.receta), t.laMirada(), k), sel.vista
	}
	switch l := sel.abierto; {
	case l != nil: // no se cierra solo: se ve por dónde va, y dónde se cerraría
		s.Lineas = append(s.Lineas, enElMarco(sitio, slices.Concat(l.camino, l.hasta)))
		s.Asas = append(s.Asas, asaPuesta{En: enElMarco(sitio, l.camino[:1])[0]})
	case len(t.trazo) == 0 || !t.herramienta().selecciona:
	case t.puesta == herramientaBrocha:
		s.Trazo = enElMarco(sitio, t.trazo)
	default:
		s.Lineas = append(s.Lineas, enElMarco(sitio, append(slices.Clone(t.trazo), t.trazo[0])))
	}
	if k != nil && sel.moviendo {
		var borde []punto
		w, h := e.medidas()
		t.asas, borde = asasDeSeleccion(k, sitio, w, h)
		s.Lineas, s.Asas = append(s.Lineas, borde), t.asasPuestas()
	}
}

// ---- Llevarla a otro sitio ----

// asasDeSeleccion son las de moverla, estirarla y girarla, y la línea de su caja.
func asasDeSeleccion(k *model.Mascara, en render.Encuadre, w, h float64) (asas []asaDeCapa, borde []punto) {
	aqui := func(k *model.Mascara) map[string]float64 {
		if k.Sitio != nil {
			return k.Sitio
		}
		return seleccion.SinMover(seleccion.Punto{w, h})
	}
	asas, borde = asasEnLaFoto(aqui(k), caja.Punto{w, h}, en, w, h, conSitioEnPx(w, h), func(como sitioLlevado) asaDeCapa {
		return asaDeCapa{llevar: func(k *model.Mascara, a punto) *model.Mascara {
			sale := *k
			sale.Sitio = como(aqui(k), deMarcoAPx(en, a, w, h))
			return &sale
		}}
	})
	// Llevarla sin más no le pone un sitio, si puede ir a él por sus puntos.
	asas[len(caja.Asas)].llevar = func(k *model.Mascara, a punto) *model.Mascara {
		x, y := en.AFoto(a[0], a[1])
		q := aqui(k)
		return seleccion.Movida(k, seleccion.Punto{x - q["x"], y - q["y"]}, seleccion.Punto{w, h})
	}
	return asas, borde
}

// aOtroSitio cambia uno de los números de dónde está.
func (t *taller) aOtroSitio(params map[string]float64, clave string) {
	e := t.editor()
	if e == nil || e.seleccionada() == nil {
		return
	}
	k, m := *e.seleccionada(), e.origen()
	if k.Sitio == nil {
		k.Sitio = seleccion.SinMover(seleccion.Punto{float64(m.X), float64(m.Y)})
	}
	k.Sitio = conParams(api.PasoReceta{Params: k.Sitio}, params).Params
	t.dejar(&k, "seleccion:"+clave)
}

// ---- Las que se quedan con la foto ----

// conGuardadas cambia las guardadas, si caben.
func (t *taller) conGuardadas(como func(model.Receta) model.Receta) {
	e := t.editor()
	if e == nil {
		return
	}
	r := como(model.Receta(e.receta))
	if err := r.Valida(); err != nil {
		slog.Info("photos: la selección no se puede guardar", "error", err)
		t.avisar("editor.tooManyPoints")
		return
	}
	t.a.ponerHistorial(e.editar(api.Receta(r), ""))
}
