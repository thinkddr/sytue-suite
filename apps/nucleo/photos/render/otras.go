// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"math/bits"

	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Las otras fotos de una receta
//
// Una capa puede llevar otra foto de la galería, con lo que tenía hecho (`model/otras.go`). De
// dónde sale lo dice quien pinta: en el servicio y en la bóveda es un original que hay que
// traer y decodificar; en un editor, la previa que ya está en la mesa.
//
// Se preparan TODAS antes de pintar, y antes de decodificar la foto principal: cada una se
// reduce a lo que va a ocupar y suelta su original, y así nunca hay dos enteras en memoria.

// Original es una foto de partida, sin su receta: ya decodificada y derecha, sus bytes, o cómo
// traerlos, y entonces quien pinta los borra al acabar con ellos.
type Original struct {
	Imagen      image.Image
	Bytes       []byte
	Cargar      func(context.Context) ([]byte, error)
	Orientacion domain.Orientacion
}

func (o Original) leer(ctx context.Context) (raw []byte, soltar func(), err error) {
	if o.Cargar == nil {
		return o.Bytes, func() {}, nil
	}
	raw, err = o.Cargar(ctx)
	return raw, func() { clear(raw) }, err
}

// Buscar da una foto por su identificador. Con [domain.ErrNotFound] ya no está, y se pinta sin
// ella; cualquier otro error para, para no dar por bueno un resultado al que le falta algo.
type Buscar func(ctx context.Context, id string) (Original, error)

type claveFotos struct{}

// ConFotos dice de dónde salen las otras fotos de las recetas que se pinten con ese contexto.
func ConFotos(ctx context.Context, buscar Buscar) context.Context {
	return context.WithValue(ctx, claveFotos{}, buscar)
}

// ErrSinFotos es pintar una receta que lleva otras sin haber dicho de dónde salen: un fallo de
// quien llama, y no una foto a la que le falta una capa.
var ErrSinFotos = errors.New("photos: la receta lleva otras fotos y no se sabe de dónde salen")

// maxVeces son las pinturas que se guarda una foto ya preparada que nadie usa: el editor pinta
// lo mismo a dos o tres tamaños, y esconder una capa y volver a enseñarla es lo normal.
const maxVeces = 12

// Otras son las que lleva una receta, listas para ponerlas. No es para usarla desde varias
// gorutinas a la vez.
type Otras struct {
	buscar  Buscar
	lienzos *almacen
	// aOjo las prepara a un tamaño redondo, para no rehacerlas a cada paso de quien estira una.
	aOjo   bool
	hechas map[string]*otra
	vez    int
	// cambios cuenta las que se han puesto o quitado: lo pintado antes ya no vale.
	cambios int
	soltar  []func()
	// propia es la foto que se está pintando, y duenya, cómo se llama: la usan las capas que la ponen
	// como estaba antes ([domain.PasoAntes]). Sin ella se le pide a `buscar` la que no tiene nombre.
	propia *Original
	duenya string
}

// otra es una foto con su edición, a los tamaños a los que se ha usado.
type otra struct {
	w, h int // lo que mide entera
	a    map[int]*aTamanyo
}

type aTamanyo struct {
	img *image.NRGBA
	vez int
}

func otrasDe(ctx context.Context) *Otras {
	buscar, _ := ctx.Value(claveFotos{}).(Buscar)
	return &Otras{buscar: buscar, lienzos: almacenDe(ctx), hechas: map[string]*otra{}}
}

// OtrasDeEditar son las de un editor: las que se le van poniendo a `buscar`.
func OtrasDeEditar(buscar Buscar) *Otras {
	return &Otras{buscar: buscar, lienzos: enMemoria(), aOjo: true, hechas: map[string]*otra{}}
}

// Olvidar tira lo preparado: ha llegado una foto, o se ha ido.
func (o *Otras) Olvidar() {
	o.cambios++
	clear(o.hechas)
}

func (o *Otras) version() int {
	if o == nil {
		return 0
	}
	return o.cambios
}

func (o *Otras) cerrar() {
	for _, soltar := range o.soltar {
		soltar()
	}
	o.soltar = nil
}

func edicionDe(p domain.Paso) domain.Receta {
	return domain.Receta{Version: domain.VersionReceta, Pasos: p.Edicion}
}

func (o *Otras) claveDe(p domain.Paso) string {
	de := p.Foto
	if p.Tipo == domain.PasoAntes {
		de = "antes:" + o.duenya
	}
	return de + " " + edicionDe(p).Canonica()
}

// uso es una capa que lleva otra foto, y dónde se pinta.
type uso struct {
	domain.Paso
	en sitioDePintar
}

// usosDe junta las capas que se ven y llevan otra foto, por la que llevan.
func (o *Otras) usosDe(pasos []domain.Paso, en sitioDePintar, usos map[string][]uso) {
	for _, p := range pasos {
		if !p.EsCapa() || !seVe(p) {
			continue
		}
		switch {
		case p.Tipo == domain.PasoAntes && en.vista:
			o.usosDe(p.Edicion, en, usos) // la de antes es la vista, que no hay que ir a buscarla
		case p.Foto != "" || p.Tipo == domain.PasoAntes:
			usos[o.claveDe(p)] = append(usos[o.claveDe(p)], uso{p, en})
		}
		if p.Tipo == domain.PasoProyeccion {
			if z, vale := planoEnMarco(p, en.marco, en.w); vale {
				suyo := sitioEn(z.marco(), z.ancho, z.alto)
				suyo.vista = true
				o.usosDe(p.Pasos, suyo, usos)
			}
		} else {
			o.usosDe(p.Pasos, en, usos)
		}
		o.usosDe(p.Mascara.Siluetas(), en, usos)
	}
}

// sitioDePintar es el marco en el que se pinta una receta: lo que mide, y cuántos de sus píxeles son
// uno de la foto.
type sitioDePintar struct {
	w, h   int
	escala float64
	marco  image.Point // lo que mide entero
	vista  bool        // es el de una proyección
}

func sitioEn(t transformacion, w, h int) sitioDePintar {
	return sitioDePintar{w: w, h: h, escala: t.enTamanyo(w).escalaMarco, marco: image.Pt(t.w, t.h)}
}

// preparar deja listas las que se ven en un marco.
func (o *Otras) preparar(ctx context.Context, r domain.Receta, en sitioDePintar) error {
	if o == nil {
		if r.LlevaFotos() {
			return ErrSinFotos
		}
		return nil
	}
	usos := map[string][]uso{}
	o.usosDe(r.Pasos, en, usos)
	if len(usos) == 0 {
		return nil
	}
	if o.buscar == nil && (o.propia == nil || len(r.Fotos()) > 0) {
		return ErrSinFotos
	}
	o.vez++
	for clave, pasos := range usos {
		if err := o.una(ctx, clave, pasos); err != nil {
			return err
		}
	}
	for clave, x := range o.hechas {
		for lado, t := range x.a {
			if o.vez-t.vez > maxVeces {
				delete(x.a, lado)
			}
		}
		if len(x.a) == 0 {
			delete(o.hechas, clave)
		}
	}
	return nil
}

// siEsta es un fallo de una foto que está: la que no está, o no se puede abrir, no es ninguno.
func siEsta(err error) error {
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrInvalidInput) {
		return nil
	}
	return err
}

func (o *Otras) una(ctx context.Context, clave string, pasos []uso) error {
	ladoCon := func(ow, oh int) (lado int) {
		for _, p := range pasos {
			lado = max(lado, o.lado(p.Paso, p.en, ow, oh))
		}
		return lado
	}
	x := o.hechas[clave]
	if x != nil {
		if t := x.a[ladoCon(x.w, x.h)]; t != nil {
			t.vez = o.vez
			return nil
		}
	}
	original, err := o.original(ctx, pasos[0].Paso)
	if err != nil {
		return siEsta(err)
	}
	if id := pasos[0].Foto; id != "" {
		defer func(duenya string) { o.duenya = duenya }(o.duenya)
		o.duenya = id
	}
	receta := edicionDe(pasos[0].Paso)
	nueva := &otra{a: map[int]*aTamanyo{}}
	img, err := o.pintar(ctx, original, receta, func(ow, oh int) int {
		t := transformacionDe(ow, oh, receta)
		nueva.w, nueva.h = t.w, t.h
		return ladoCon(t.w, t.h)
	})
	if err != nil {
		return siEsta(err)
	}
	if x == nil {
		x = nueva
		o.hechas[clave] = x
	}
	lado := ladoCon(x.w, x.h)
	m := NRGBA(reducirA(img, lado))
	if o.lienzos.tope >= 0 {
		suyo, soltar := o.lienzos.copia(m, m.Rect)
		m, o.soltar = suyo, append(o.soltar, soltar)
	}
	x.a[lado] = &aTamanyo{img: m, vez: o.vez}
	return nil
}

// original es la foto de una capa, sin lo que lleva hecho.
func (o *Otras) original(ctx context.Context, p domain.Paso) (Original, error) {
	if p.Tipo == domain.PasoAntes && o.propia != nil {
		return *o.propia, nil
	}
	return o.buscar(ctx, p.Foto)
}

// de es la foto de una capa, para ese marco; nil si no está.
func (o *Otras) de(p domain.Paso, en sitioDePintar) *image.NRGBA {
	if o == nil || (p.Foto == "" && p.Tipo != domain.PasoAntes) {
		return nil
	}
	x := o.hechas[o.claveDe(p)]
	if x == nil {
		return nil
	}
	lado := o.lado(p, en, x.w, x.h)
	var mejor *image.NRGBA
	cual := 0
	for este, t := range x.a {
		// La más pequeña de las que llegan; si no llega ninguna, la mayor.
		if mejor == nil || (este >= lado && (cual < lado || este < cual)) || (cual < lado && este > cual) {
			mejor, cual = t.img, este
		}
	}
	return mejor
}

// lado es el largo que necesita la foto de una capa, que entera mide ow×oh, en un marco.
func (o *Otras) lado(p domain.Paso, en sitioDePintar, ow, oh int) int {
	k := max(float64(en.w)/float64(ow), float64(en.h)/float64(oh))
	entera := max(ow, oh)
	switch p.Tipo {
	case domain.PasoImagen:
		k = p.Params["ancho"] * float64(max(en.w, en.h)) / float64(ow) * max(1, oUno(p.Params, "estirar"))
	case domain.PasoAntes:
		// Es la misma foto: a su mismo tamaño, píxel sobre píxel, y sin redondear.
		return min(entera, max(1, int(math.Round(en.escala*float64(entera)))))
	}
	if k >= 1 {
		return entera
	}
	lado := max(1, int(math.Ceil(k*float64(entera))))
	if o.aOjo {
		lado = 1 << bits.Len(uint(lado-1)) //nolint:gosec // de uno en adelante
	}
	return min(lado, entera)
}

// pintar hace la imagen de un original con su receta, a lo que diga `lado` de largo como mucho
// (con cero, entera), que lo sabe cuando sabe lo que mide.
func (o *Otras) pintar(ctx context.Context, de Original, r domain.Receta, lado func(ow, oh int) int) (image.Image, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := r.Valida(); err != nil {
		return nil, err
	}
	defer func(suya *Original) { o.propia = suya }(o.propia)
	o.propia = &de
	src := de.Imagen
	if src == nil {
		var err error
		if src, err = o.decodificar(ctx, de, r, lado); err != nil {
			return nil, err
		}
	} else if err := o.prepararPara(ctx, r, src.Bounds().Size(), lado); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b := src.Bounds()
	hasta := lado(b.Dx(), b.Dy())
	img := o.aplicar(ctx, reducidaPara(src, r, hasta), r, Previa{Origen: b.Size(), Lado: hasta})
	return img, ctx.Err()
}

// maxEsperando son los bytes de una foto que se guardan mientras se preparan las demás; los que
// pasan de ahí se sueltan y se vuelven a pedir.
var maxEsperando = 16 << 20

func (o *Otras) decodificar(ctx context.Context, de Original, r domain.Receta, lado func(ow, oh int) int) (image.Image, error) {
	raw, soltar, err := de.leer(ctx)
	defer func() { soltar() }() //nolint:gocritic // la de cuando acabe: abajo cambia
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxOriginal {
		return nil, domain.ErrInvalidInput
	}
	if r.LlevaFotos() {
		cfg, _, err := miniatura.Cabecera(raw)
		if err != nil || !miniatura.Cabe(cfg) {
			return nil, errNoSoportada
		}
		mide := image.Pt(cfg.Width, cfg.Height)
		if de.Orientacion.Transformacion().Grados%180 != 0 {
			mide.X, mide.Y = mide.Y, mide.X
		}
		suelta := len(raw) > maxEsperando
		if suelta {
			soltar()
			raw, soltar = nil, func() {}
		}
		if err := o.prepararPara(ctx, r, mide, lado); err != nil {
			return nil, err
		}
		if suelta {
			if raw, soltar, err = de.leer(ctx); err != nil {
				return nil, err
			}
		}
	}
	img, err := miniatura.Decodificar(raw)
	if err != nil {
		return nil, errNoSoportada
	}
	return Orientar(img, de.Orientacion), nil
}

var errNoSoportada = fmt.Errorf("%w: imagen no soportada o demasiado grande para procesarla", domain.ErrInvalidInput)

// prepararPara deja listas las de una receta que se va a pintar a ese largo.
func (o *Otras) prepararPara(ctx context.Context, r domain.Receta, mide image.Point, lado func(ow, oh int) int) error {
	t := transformacionDe(mide.X, mide.Y, r)
	w, h := t.w, t.h
	if hasta := lado(mide.X, mide.Y); hasta > 0 {
		w, h = miniatura.Dimensiones(w, h, hasta)
	}
	return o.preparar(ctx, r, sitioEn(t, w, h))
}

func (o *Otras) aplicar(ctx context.Context, src image.Image, r domain.Receta, de Previa) image.Image {
	if len(r.Pasos) == 0 {
		return src
	}
	f, origen := conFuente(ctx.Err, src, r, de), src.Bounds().Size()
	if CambiaElLienzo(r) {
		origen = de.de(src).Origen // un tamaño en píxeles es de la foto, y no de su copia
	}
	return conCapas(ctx.Err, o.lienzos, o, f, r, origen, f != src)
}

// colocada es dónde cae una foto de sw×sh en el marco. Del revés, mide menos que nada.
type colocada struct {
	marco.Caja
	sw, sh float64
	motivo int
}

// colocar es la de una capa de [domain.PasoImagen].
func colocar(v map[string]float64, w, h int, src *image.NRGBA) colocada {
	c := colocada{sw: float64(src.Rect.Dx()), sh: float64(src.Rect.Dy()), motivo: int(v["motivo"])}
	c.Caja = marco.De(v, float64(w), float64(h), c.sw, c.sh)
	if v["espejoh"] != 0 {
		c.W = -c.W
	}
	if v["espejov"] != 0 {
		c.H = -c.H
	}
	return c
}

// encajar es la que cubre el marco: estirada (0), llenándolo (1) o entera (2).
func encajar(encaje, w, h int, src *image.NRGBA) colocada {
	fw, fh := float64(w), float64(h)
	c := colocada{Caja: marco.Caja{CX: fw / 2, CY: fh / 2, W: fw, H: fh, Cos: 1}, sw: float64(src.Rect.Dx()), sh: float64(src.Rect.Dy())}
	k := max(fw/c.sw, fh/c.sh)
	if encaje == 2 {
		k = min(fw/c.sw, fh/c.sh)
	}
	if encaje != 0 {
		c.W, c.H = c.sw*k, c.sh*k
	}
	return c
}

// caja es el trozo de un marco que tapa.
func (c colocada) caja(todo image.Rectangle) image.Rectangle {
	if c.motivo != 0 {
		return todo
	}
	// Las esquinas son ±: basta con la que más se aleja de cada lado.
	mw, mh := math.Abs(c.W)/2, math.Abs(c.H)/2
	mw += math.Abs(c.Tan) * mh
	dx := mw*math.Abs(c.Cos) + mh*math.Abs(c.Sen) + 1
	dy := mw*math.Abs(c.Sen) + mh*math.Abs(c.Cos) + 1
	// Con lo que se salga del marco ya quitado: un entero de lejos no cabe en ninguna máquina.
	enX := func(x float64) int { return int(min(max(x, -1), float64(todo.Max.X+1))) }
	enY := func(y float64) int { return int(min(max(y, -1), float64(todo.Max.Y+1))) }
	return image.Rect(enX(c.CX-dx), enY(c.CY-dy), enX(c.CX+dx)+1, enY(c.CY+dy)+1).Intersect(todo)
}

// maxTomas es cuántos píxeles de la foto se miran a lo largo y a lo ancho de uno del marco.
const maxTomas = 8

// en pinta la foto en `dst`, que es un trozo del marco.
func (c colocada) en(dst, src *image.NRGBA) {
	kx, ky := c.sw/math.Abs(c.W), c.sh/math.Abs(c.H) // píxeles suyos por cada uno del marco
	nx, ny := min(maxTomas, max(1, int(math.Ceil(kx-0.05)))), min(maxTomas, max(1, int(math.Ceil(ky-0.05))))
	fuera := [...]int{fueraSigue, fueraRepite, fueraEspejo, fueraSigue}[c.motivo]
	recto := math.Hypot(1, c.Tan) // lo que se junta el borde de una inclinada
	porFilas(dst.Rect.Dy(), func(fila int) {
		y := dst.Rect.Min.Y + fila
		for x := dst.Rect.Min.X; x < dst.Rect.Max.X; x++ {
			u, v := c.Dentro(marco.Punto{float64(x) + 0.5, float64(y) + 0.5})
			tapa := 1.0
			if c.motivo == 0 {
				tapa = clamp01((math.Abs(c.W)/2-math.Abs(u))/recto+0.5) * clamp01(math.Abs(c.H)/2-math.Abs(v)+0.5)
				if tapa <= 0 {
					continue
				}
			}
			sx, sy := (u/c.W+0.5)*c.sw-0.5, (v/c.H+0.5)*c.sh-0.5
			out := dst.Pix[dst.PixOffset(x, y):][:4]
			if nx*ny == 1 {
				muestra(src, sx, sy, fuera, out)
			} else {
				var suma [4]float64
				for i := range nx * ny {
					var p [4]uint8
					muestra(src, sx+((float64(i%nx)+0.5)/float64(nx)-0.5)*kx, sy+((float64(i/nx)+0.5)/float64(ny)-0.5)*ky, fuera, p[:])
					a := float64(p[3])
					suma[0], suma[1], suma[2], suma[3] = suma[0]+a*float64(p[0]), suma[1]+a*float64(p[1]), suma[2]+a*float64(p[2]), suma[3]+a
				}
				if suma[3] > 0 {
					for j := range 3 {
						out[j] = uint8(min(255, math.Floor(suma[j]/suma[3]+0.5)))
					}
				}
				out[3] = uint8(math.Floor(suma[3]/float64(nx*ny) + 0.5))
			}
			if tapa < 1 {
				out[3] = uint8(math.Floor(float64(out[3])*tapa + 0.5))
			}
		}
	})
}

func (q *pintor) enSitio() sitioDePintar {
	return sitioDePintar{w: q.w, h: q.h, escala: q.t.escalaMarco}
}

// comoAntes es la foto como estaba con los pasos que lleva una capa, en el marco de ahora: si se ha
// recortado o girado después, cada píxel sigue siendo el de la misma cosa.
func (q *pintor) comoAntes(p domain.Paso) *image.NRGBA {
	if q.vista != nil {
		m := q.hoja(q.vista.rect())
		copy(m.Pix, q.vista.foto.Pix)
		q.deVista(q.vista, m, p.Edicion)
		return m
	}
	src := q.otras.de(p, q.enSitio())
	if src == nil {
		return &image.NRGBA{}
	}
	suya := transformacionDe(q.t.ow, q.t.oh, edicionDe(p)).enTamanyo(src.Rect.Dx())
	a := suya.aOrigen.Inversa().Por(q.t.aOrigen)
	todo := image.Rect(0, 0, q.w, q.h)
	if src.Rect == todo && a.Quieta() {
		return src
	}
	m := q.hoja(todo)
	porFilas(q.h, func(y int) {
		for x := range q.w {
			u, v := a.Aplicar(float64(x)+0.5, float64(y)+0.5)
			muestra(src, u-0.5, v-0.5, fueraNada, m.Pix[m.PixOffset(x, y):][:4])
		}
	})
	return m
}

// puesta es la foto de una capa donde le toca, en una hoja de lo que ocupa.
func (q *pintor) puesta(p domain.Paso) *image.NRGBA {
	src := q.otras.de(p, q.enSitio())
	if src == nil {
		return &image.NRGBA{}
	}
	caja := q.cajaDe(p)
	m := q.hoja(caja)
	colocar(p.Params, q.w, q.h, src).en(m, src)
	return m
}

// enElMarco es la foto de una capa que la usa entera, en una hoja del tamaño del marco; nil si
// no está.
func (q *pintor) enElMarco(p domain.Paso, encaje int) *image.NRGBA {
	src := q.otras.de(p, q.enSitio())
	if src == nil {
		return nil
	}
	m := q.hoja(image.Rect(0, 0, q.w, q.h))
	encajar(encaje, q.w, q.h, src).en(m, src)
	return m
}
