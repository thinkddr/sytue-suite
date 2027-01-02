// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"image"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # Las otras fotos de una edición
//
// Elegirlas de la galería, subirlas, soltarlas o pegarlas, y el mando de la que lleva una capa
// (`OtrasFotos.tsx`). Al ponerla se copia lo que tiene hecho: editarla después no cambia esta, y
// el mando ofrece ponerla al día.

// alPonerla es lo que ocupa en la foto una recién puesta, y plazoDeOtra, lo que se espera a que
// llegue una, que puede ser subirla.
const (
	alPonerla    = 0.6
	plazoDeOtra  = 10 * time.Minute
	ladoRetrato  = 40
	retratoEnPx  = 2 * ladoRetrato
	deLaElegida  = "" // la capa elegida cambia de foto, en vez de estrenarse una
	paraClonar   = "clonar"
	unaSubiendo  = "subiendo"
	rotuloDeFoto = "editor.photo"
)

// otraFoto es una como se sabe ahora. Con img ya se puede pintar; con fallo, no se ha podido.
type otraFoto struct {
	img     *image.NRGBA
	fallo   error
	foto    api.Photo
	edicion []api.PasoReceta
	// conocida es que foto y edicion son las suyas: sin contestar eso, la imagen puede haber llegado.
	conocida bool
}

// otrasFotos son las de un editor. Las cambia el hilo de la interfaz; el cerrojo es porque las
// buscan también quienes pintan.
type otrasFotos struct {
	mu     sync.Mutex
	cuales map[string]otraFoto
	// partida es la que se edita, según llegó: la que enseña el pincel de deshacer.
	partida *image.NRGBA
	subidas []galeriacifrada.Foto

	eligiendo *elegirFoto
}

func nuevasOtrasFotos() *otrasFotos {
	return &otrasFotos{cuales: map[string]otraFoto{}}
}

func (o *otrasFotos) una(id string) otraFoto {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.cuales[id]
}

// buscar es de dónde las sacan quienes pintan: sin la que falta, la foto se pinta sin ella. La que
// se edita no tiene nombre.
func (o *otrasFotos) buscar(_ context.Context, id string) (render.Original, error) {
	f := o.una(id)
	if id == "" {
		o.mu.Lock()
		f.img = o.partida
		o.mu.Unlock()
	}
	if f.img != nil {
		return render.Original{Imagen: f.img}, nil
	}
	return render.Original{}, model.ErrNotFound
}

func (o *otrasFotos) subida(es func(galeriacifrada.Foto) bool) (f galeriacifrada.Foto, hay bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if i := slices.IndexFunc(o.subidas, es); i >= 0 {
		return o.subidas[i], true
	}
	return f, false
}

func (o *otrasFotos) apuntarSubida(f galeriacifrada.Foto) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.subidas = append(o.subidas, f)
}

// medida es lo que mide la de una capa con lo que tiene hecho; false si aún no ha llegado.
func (o *otrasFotos) medida(capa api.PasoReceta) (caja.Punto, bool) {
	f := o.una(capa.Foto)
	if f.img == nil {
		return caja.Punto{}, false
	}
	return medidaCon(f.img.Rect.Size(), capa.Edicion), true
}

func medidaCon(entera image.Point, edicion []api.PasoReceta) caja.Punto {
	w, h := render.EncuadreDe(entera, recetaCon(edicion)).Medidas()
	return caja.Punto{w, h}
}

func recetaCon(pasos []api.PasoReceta) model.Receta {
	return model.Receta{Version: model.VersionReceta, Pasos: pasos}
}

// ---- Traerlas ----

// traerOtra pide una: su imagen, si no se tiene ya, y lo que tiene hecho. Fuera del hilo de la
// interfaz.
func traerOtra(c context.Context, g galeriaDelEditor, id string, img *image.NRGBA) otraFoto {
	o := otraFoto{img: img}
	var err error
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		o.foto, o.edicion, err = g.una(c, id)
	}()
	if img == nil {
		img, o.fallo = g.abrir(c, id)
	}
	<-hecho
	switch o.conocida = err == nil; {
	case errors.Is(err, errSinFoto):
		return otraFoto{fallo: errSinFoto}
	case o.fallo == nil:
		o.img = img
	}
	return o
}

// pedirOtras trae las que le falten a la receta de ahora. Las que ya no lleva se sueltan cuando no
// caben más: deshacer puede volver a ponerlas.
func (a *App) pedirOtras() {
	e := a.ed
	o, usadas := e.otras, model.Receta(e.receta).Fotos()
	o.mu.Lock()
	var faltan []string
	for _, id := range usadas {
		if _, hay := o.cuales[id]; !hay {
			faltan = append(faltan, id)
		}
	}
	for id := range o.cuales {
		if len(o.cuales)+len(faltan) <= model.MaxFotos {
			break
		}
		if !slices.Contains(usadas, id) {
			delete(o.cuales, id)
		}
	}
	for _, id := range faltan {
		o.cuales[id] = otraFoto{} // está de camino
	}
	o.mu.Unlock()
	if len(faltan) == 0 {
		return
	}
	g, gen := a.galeriaDelEditor(e), a.gen
	a.enSesion(func(vida context.Context) {
		for _, id := range faltan { // de una en una: abrir una cifrada es descifrarla entera
			f := traerOtra(vida, g, id, nil)
			//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
			a.hilo(gen, func() {
				if a.ed == e {
					a.llegaOtra(id, f)
					a.pintarEditor()
				}
			})
		}
	})
}

// llegaOtra la deja lista para pintar; lo pintado sin ella ya no vale.
func (a *App) llegaOtra(id string, f otraFoto) {
	e := a.ed
	e.otras.mu.Lock()
	e.otras.cuales[id] = f
	e.otras.mu.Unlock()
	e.lienzo.OlvidarOtras()
	e.taller.ondas.de = nil
	e.taller.sel.llegadas++
}

// ---- Ponerlas ----

// ponerFoto trae una y la pone: en una capa nueva de ese tipo o, con deLaElegida, en la que hay
// elegida; con paraClonar, en una para pintar con ella. `cual` dice cuál, y puede ser subirla. `al` recibe por qué no, o nil. Mientras se
// pregunta por ella se sigue pudiendo editar.
func (t *taller) ponerFoto(tipo string, cual func(context.Context, galeriaDelEditor) (string, error), al func(error)) {
	a, e := t.a, t.a.ed
	g, gen, sigue := a.galeriaDelEditor(e), a.gen, t.siSigue()
	a.enSesion(func(vida context.Context) {
		c, fin := context.WithTimeout(vida, plazoDeOtra)
		defer fin()
		var f otraFoto
		id, err := cual(c, g)
		if err == nil {
			ya := e.otras.una(id)
			f = traerOtra(c, g, id, ya.img)
			if err = f.fallo; err == nil && !f.conocida {
				err = errors.New("photos: no se sabe qué tiene hecho esa foto")
			}
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			if err == nil && sigue() {
				a.llegaOtra(id, f)
				t.colocar(tipo, id, f)
			}
			al(err)
			a.pintarEditor()
		})
	})
}

// colocar la mete en la receta. Si con lo que tiene hecho no cabe, va sin ello; y si ni así, no va.
func (t *taller) colocar(tipo, id string, f otraFoto) {
	e := t.a.ed
	nombre := nombreDeFoto(f.foto.Name)
	var capa api.PasoReceta
	if tipo == deLaElegida {
		elegida := e.elegida()
		if elegida == nil {
			return
		}
		capa = elegida.Clonar()
		// Con el nombre de la que sale, la capa pasa a llamarse como la que entra.
		if antes := e.otras.una(capa.Foto); nombre != "" && capa.Nombre != "" && capa.Nombre == nombreDeFoto(antes.foto.Name) {
			capa.Nombre = nombre
		}
	} else {
		capa = t.deFotoNueva(tipo, f)
		capa.Nombre = nombre
	}
	cabe := func(p api.PasoReceta) bool {
		r := model.Receta(e.receta)
		if tipo == deLaElegida {
			r = arbol.Cambiar(r, []int{e.capaElegida}, func(q *api.PasoReceta) { *q = p })
		} else {
			r, _ = arbol.Anyadir(r, p, e.capaElegida)
		}
		return r.Valida() == nil
	}
	e.aviso = ""
	puesta := conFoto(capa, id, f.edicion)
	if !cabe(puesta) {
		if puesta = conFoto(capa, id, nil); !cabe(puesta) {
			e.aviso = t.a.v.Traduce("editor.photoTooMany")
			return
		}
		e.aviso = t.a.v.Traduce("editor.photoPlain")
	}
	if tipo == deLaElegida {
		t.conCapa("", func(p *api.PasoReceta) { *p = puesta })
		return
	}
	if tipo == paraClonar {
		t.poner(herramientaPincel, true)
	} else {
		t.poner(herramientaMover)
	}
	t.estrenar(puesta)
}

// deFotoNueva es una capa para esa foto. Para clonar de ella va entera y tapada: se ve donde se pinte.
func (t *taller) deFotoNueva(tipo string, f otraFoto) api.PasoReceta {
	parte := alPonerla
	if tipo == paraClonar {
		tipo, parte = model.PasoImagen, 1
	}
	capa := capaNueva(tipo)
	if tipo == model.PasoImagen {
		ancho, alto := t.a.ed.encuadre().Medidas()
		suya := medidaCon(f.img.Rect.Size(), f.edicion)
		capa.Params = caja.Ajustada(capa.Params, ancho, alto, suya[0], suya[1], parte, false)
	}
	if parte == 1 {
		capa.Mascara = &model.Mascara{Tipo: model.MascaraPincel}
	}
	return capa
}

// conFoto es la capa con esa foto dentro, tal como está ahora; con "", sin ninguna.
func conFoto(p api.PasoReceta, id string, edicion []api.PasoReceta) api.PasoReceta {
	p = p.Clonar()
	p.Foto, p.Edicion = id, slices.Clone(edicion)
	if id != "" && p.Tipo == model.PasoDesplazar && p.Params["modo"] == 2 {
		p.Params["modo"] = 0 // empujar con nubes no mira a ninguna
	}
	return p
}

// nombreDeFoto es como se llama su capa: como su fichero, sin la extensión.
func nombreDeFoto(fichero string) string {
	return letreroLimpio(strings.TrimSuffix(fichero, filepath.Ext(fichero)))
}

// ponerFicheros sube a la galería las imágenes que se han soltado o pegado en el editor, y las
// pone una detrás de otra. `alAcabar` corre cuando ya no hacen falta los ficheros.
func (a *App) ponerFicheros(rutas []string, alAcabar ...func()) {
	acabar := func() {
		for _, f := range alAcabar {
			f()
		}
	}
	e := a.ed
	rutas = slices.DeleteFunc(slices.Clone(rutas), func(r string) bool { return !esImagen(r) })
	if len(rutas) == 0 || !a.mandaElEditor() || e.taller.editor() == nil {
		acabar()
		return
	}
	var una func(i int)
	una = func(i int) {
		if i == len(rutas) {
			acabar()
			return
		}
		e.aviso = a.v.T.T("gallery.uploading", i18n.Vars{"done": i, "total": len(rutas)})
		a.pintarEditor()
		e.taller.ponerFoto(model.PasoImagen, subiendo(rutas[i]), func(err error) {
			if err != nil {
				e.aviso = a.porQue(err)
				acabar()
				return
			}
			una(i + 1)
		})
	}
	una(0)
}

func subiendo(ruta string) func(context.Context, galeriaDelEditor) (string, error) {
	return func(c context.Context, g galeriaDelEditor) (string, error) { return g.subir(c, ruta) }
}

func esa(id string) func(context.Context, galeriaDelEditor) (string, error) {
	return func(context.Context, galeriaDelEditor) (string, error) { return id, nil }
}

// mandaElEditor es que está abierto y no tiene ningún diálogo encima.
func (a *App) mandaElEditor() bool {
	return a.ed != nil && (a.w == nil || a.w.Canvas().Overlays().Top() == fyne.CanvasObject(a.ed.capa))
}

// ---- Elegirla ----

// elegirFoto es el diálogo de la galería para elegir una.
type elegirFoto struct {
	rejillaParaElegir
	t    *taller
	tipo string
	// ocupada es la que se está poniendo, o unaSubiendo; vacía, se puede elegir.
	ocupada string
	subir   *ui.Boton
}

// elegirFoto lo abre, para una capa nueva de ese tipo o, con deLaElegida, para la que hay.
func (t *taller) elegirFoto(tipo string) {
	a, e := t.a, t.editor()
	if e == nil || e.otras.eligiendo != nil {
		return
	}
	x := &elegirFoto{t: t, tipo: tipo}
	x.a, x.vestir, x.pagina = a, x.vestida, a.galeriaDelEditor(e).pagina
	var pie fyne.CanvasObject
	if a.Elegir != nil {
		x.subir = ui.NuevoBoton(a.v.Traduce("editor.photoUpload"), x.elegirFichero).Con(ui.Secundario, ui.TallaMD).ConIcono(iconos.Subir, 0)
		pie = container.New(ui.PieAcciones{}, x.subir)
	}
	x.d = ui.NuevoDialogo(a.v.Traduce("editor.photoPick"), x.armar()).Con(ui.DialogoLG, pie)
	x.d.RotuloCerrar = a.v.Traduce("ui.close")
	x.d.AlCerrar = e.otras.cerrarEleccion
	e.otras.eligiendo = x
	x.cargar(true)
	if a.w != nil {
		x.d.Mostrar(a.w.Canvas())
	}
}

func (o *otrasFotos) cerrarEleccion() {
	if x := o.eligiendo; x != nil {
		o.eligiendo = nil
		x.cerrar()
	}
}

func (x *elegirFoto) vestida(_ int, m *Miniatura) {
	id := m.Foto.ID
	m.Seleccionada = x.ocupada == id
	m.Seleccionando = m.Seleccionada
	if m.Atenuada = x.ocupada != "" && !m.Seleccionada; x.ocupada == "" {
		m.AlPulsar = func() { x.poner(id, esa(enLaReceta(id))) }
	}
}

// poner la pone y cierra; si no se puede, dice por qué y se queda abierto.
func (x *elegirFoto) poner(cual string, trae func(context.Context, galeriaDelEditor) (string, error)) {
	if x.ocupada != "" {
		return
	}
	poniendo := func(cual string) {
		if x.ocupada = cual; x.subir != nil {
			x.subir.Cargando, x.subir.Inerte = cual == unaSubiendo, cual != ""
			x.subir.Refresh()
		}
		x.pintar()
	}
	x.error = ""
	poniendo(cual)
	o := x.a.ed.otras
	x.t.ponerFoto(x.tipo, trae, func(err error) {
		switch {
		case o.eligiendo != x:
		case err == nil:
			o.cerrarEleccion()
		default:
			x.error, x.deNuevo = x.a.porQue(err), func() { x.poner(cual, trae) }
			poniendo("")
		}
	})
}

// elegirFichero abre el selector del sistema y sube lo elegido.
func (x *elegirFoto) elegirFichero() {
	a, gen := x.a, x.a.gen
	go func() {
		rutas, err := a.Elegir()
		if i := slices.IndexFunc(rutas, esImagen); err == nil && i >= 0 {
			a.hilo(gen, func() {
				if a.ed != nil && a.ed.otras.eligiendo == x {
					x.poner(unaSubiendo, subiendo(rutas[i]))
				}
			})
		}
	}()
}

// ---- El mando ----

// foto es la que lleva una capa: cuál es, cambiarla y si se ha editado desde que se puso.
func (t *taller) foto(v Vista, d Editor, capa api.PasoReceta, m mandoDeCapa) fyne.CanvasObject {
	bloques := []ui.Bloque{{Obj: ParrafoEn(v.Traduce(rotuloDeFoto), tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1)}}
	elegir := func() { t.elegirFoto(deLaElegida) }
	if capa.Foto == "" {
		b := ui.NuevoBoton(v.Traduce("editor.photoPick"), elegir).Con(ui.Secundario, ui.TallaSM)
		b.Inerte = d.apagado()
		return ui.PilaBloques(append(bloques,
			bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.photoNone"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(2)),
			ui.Bloque{Obj: enFlujo(0, b)})...)
	}
	o := t.a.ed.otras
	f := o.una(capa.Foto)
	nombre := v.Traduce(rotuloDeFoto)
	if f.conocida {
		nombre = f.foto.Name
	} else if capa.Nombre != "" {
		nombre = capa.Nombre
	}
	cambiar := botonChico(iconos.Intercambiar, v.Traduce("editor.photoReplace"), elegir)
	cambiar.Inerte = d.apagado()
	detras := []fyne.CanvasObject{cambiar}
	if m.Opcional {
		quitar := botonChico(iconos.Cerrar, v.Traduce("editor.removeNamed", i18n.Vars{"name": nombre}), func() {
			t.conCapa("", func(p *api.PasoReceta) { *p = conFoto(*p, "", nil) })
		})
		quitar.Inerte = d.apagado()
		detras = append(detras, quitar)
	}
	bloques = append(bloques, ui.Bloque{
		Obj:    t.renglon(v, false, t.retrato(v, capa, f), filaPlana(v, nombre, iconos.Ninguno, elegir), detras...),
		Margen: tema.Espacio(2),
	})
	bloques = append(bloques, t.comoEsta(v, d, capa, f)...)
	if capa.Tipo == model.PasoImagen {
		bloques = append(bloques, ui.Bloque{Obj: t.enTodo(v, d, capa)})
	}
	return ui.PilaBloques(bloques...)
}

// comoEsta dice si falta, si no ha llegado o si la han editado, y qué se puede hacer.
func (t *taller) comoEsta(v Vista, d Editor, capa api.PasoReceta, f otraFoto) []ui.Bloque {
	decir := func(clave, accion string, al func()) []ui.Bloque {
		bloques := []ui.Bloque{bloqueLargo(ui.NuevoParrafo(v.Traduce(clave), tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(1))}
		if accion != "" {
			bloques = append(bloques, ui.Bloque{Obj: enFlujo(0, fantasma(d, v.Traduce(accion), al)), Margen: tema.Espacio(2)})
		}
		return bloques
	}
	id := capa.Foto
	switch {
	case errors.Is(f.fallo, errSinFoto):
		return decir("editor.photoMissing", "", nil)
	case f.fallo != nil:
		return decir("editor.photoFailed", "action.retry", func() {
			o := t.a.ed.otras
			o.mu.Lock()
			delete(o.cuales, id)
			o.mu.Unlock()
			t.a.pintarEditor()
		})
	case f.conocida && recetaCon(f.edicion).Canonica() != recetaCon(capa.Edicion).Canonica():
		return decir("editor.photoStale", "editor.photoRefresh", func() {
			t.ponerFoto(deLaElegida, esa(id), func(err error) {
				if err != nil {
					t.a.ed.aviso = t.a.porQue(err)
				}
			})
		})
	}
	return nil
}

// enTodo son los dos botones que la ponen en toda la foto: tapándola o entera.
func (t *taller) enTodo(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	suya, hay := t.a.ed.otras.medida(capa)
	botones := make([]fyne.CanvasObject, 0, 2)
	for _, clave := range []string{"editor.fitFill", "editor.fitWhole"} {
		b := ui.NuevoBoton(v.Traduce(clave), func() {
			ancho, alto := t.a.ed.encuadre().Medidas()
			t.conCapa("", func(p *api.PasoReceta) {
				p.Params = caja.Ajustada(p.Params, ancho, alto, suya[0], suya[1], 1, clave == "editor.fitFill")
			})
		}).Con(ui.Secundario, ui.TallaSM)
		b.Inerte = d.apagado() || !hay
		botones = append(botones, b)
	}
	return container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(1)}, botones...)
}

// retrato es la foto de la capa, con lo que tiene hecho, pequeña y cuadrada; mientras no llega, un
// icono en su sitio.
func (t *taller) retrato(v Vista, capa api.PasoReceta, f otraFoto) fyne.CanvasObject {
	if f.img == nil {
		return container.New(fijo{ancho: ladoRetrato, alto: ladoRetrato}, container.NewCenter(iconos.Trazo(iconos.Imagen, 18, "text-muted", v.Variante).Objeto()))
	}
	receta := recetaCon(capa.Edicion)
	img := vivo(t, deCapa+"foto "+capa.Foto+receta.Canonica(), func() *canvas.Image {
		menor := enPequenyo(f.img, 4*retratoEnPx)
		con := render.Avance{Otras: render.OtrasDeEditar(t.a.ed.otras.buscar)}
		m := canvas.NewImageFromImage(cuadrada(render.NRGBA(con.Capas(fuenteDe(menor, api.Receta(receta), render.Previa{Lado: 4 * retratoEnPx}), receta, menor.Rect.Size())), retratoEnPx))
		m.CornerRadius = tema.RadioSM
		return m
	})
	return container.New(fijo{ancho: ladoRetrato, alto: ladoRetrato}, img)
}

// cuadrada es el centro de la imagen, a ese lado.
func cuadrada(m *image.NRGBA, lado int) *image.NRGBA {
	menor := min(m.Rect.Dx(), m.Rect.Dy())
	de := image.Rect(0, 0, menor, menor).Add(image.Pt((m.Rect.Dx()-menor)/2, (m.Rect.Dy()-menor)/2))
	sale := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	xdraw.ApproxBiLinear.Scale(sale, sale.Rect, m, de, xdraw.Src, nil)
	return sale
}

// ---- Su marco en la foto ----

// marcoDeImagen es la caja de una puesta sobre una foto de ancho×alto; la suya mide `suya`.
func marcoDeImagen(capa api.PasoReceta, ancho, alto float64, suya caja.Punto) *marcoDeCapa {
	c := caja.De(capa.Params, ancho, alto, suya[0], suya[1])
	return &marcoDeCapa{
		X: (c.CX - c.W/2) / ancho, Y: (c.CY - c.H/2) / alto, Ancho: c.W / ancho, Alto: c.H / alto,
		Grados: capa.Params["angulo"], Inclina: capa.Params["inclinar"],
	}
}

// asasDeImagen son las ocho de estirarla —las esquinas guardan la proporción, y con Mayús no— y,
// por arriba, la de girarla, que con Mayús va de quince en quince grados.
func asasDeImagen(capa api.PasoReceta, ancho, alto float64, suya caja.Punto) []asaDeCapa {
	c := caja.De(capa.Params, ancho, alto, suya[0], suya[1])
	enMarco := func(p caja.Punto) punto { return punto{p[0] / ancho, p[1] / alto} }
	enPx := func(p punto) caja.Punto { return caja.Punto{p[0] * ancho, p[1] * alto} }
	asas := make([]asaDeCapa, 0, len(caja.Asas)+1)
	for _, cual := range caja.Asas {
		aqui, enfrente := enMarco(c.Donde(cual)), enMarco(c.Donde(deEnfrente(cual)))
		recta, estirar := porSuRecta(ancho, alto, aqui, enfrente), conTallas(enfrente, cual)
		asas = append(asas, asaDeCapa{en: aqui, mover: func(p *api.PasoReceta, a punto) {
			p.Params = caja.ConAsa(p.Params, ancho, alto, suya[0], suya[1], cual, enPx(a), mayusPulsada())
		}, pega: func(p punto) (punto, comoVa) {
			if esEsquina(cual) && mayusPulsada() {
				return estirar(p)
			}
			return recta(p)
		}})
	}
	return append(asas, asaDeCapa{
		en:     enMarco(caja.Punto{c.CX + c.Sen*c.H/2, c.CY - c.Cos*c.H/2}),
		fuera:  punto{c.Sen, -c.Cos},
		suelta: true,
		mover: func(p *api.PasoReceta, a punto) {
			p.Params = caja.ConGiro(p.Params, ancho, alto, enPx(a), mayusPulsada())
		},
	})
}
