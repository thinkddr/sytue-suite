// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # La cabecera de vista de Sytue Drive, medida
//
// No es `ui.CabeceraApp` (SectionHeader): esa lleva título y subtítulo y `px-4`, y esta
// lleva la RUTA y `sm:px-6`. En la web tampoco es el mismo componente — está escrita a
// mano en FileBrowser.tsx.
//
// Medido a 1280×800 sobre `corporate.sytue.eu/drive`:
//
//	cabecera   48,5 de alto = `py-2.5` (8,75) × 2 + 30 de contenido + `border-b` (1)
//	canalón    21 desde `sm:` (`sm:px-6`), 14 por debajo (`px-4`)
//	ruta       el primer segmento en x=281 = 260 (carril) + 21
//	buscador   28 × 196, en x=833,25
//	«Nuevo»    28 × 76,25, en x=1036,25  ·  «Subir» 28 × 71, en x=1119,5
//	conmutador 62 × 32, el `SegmentedControl` de iconos solos (dos `w-7` y el `p-0.5`)
//
// Antes el conmutador llevaba `border` y medía 30 (28 + 2): era el hijo más alto y
// estiraba la línea. Ahora es un carril sin borde del alto de un control, así que la
// línea la ponen todos por igual y la cabecera mide 2 menos.
const (
	// altoControlCromoBase es el `h-8` de los controles de la cabecera con puntero fino.
	altoControlCromoBase float32 = 8 * 0.25 * tema.Rem
	// RellenoYCabecera es `py-2.5`.
	RellenoYCabecera float32 = 2.5 * 0.25 * tema.Rem
	// HuecoCabecera es `gap-x-3` entre la ruta y el grupo de acciones.
	HuecoCabecera float32 = 3 * 0.25 * tema.Rem
	// HuecoAcciones es `gap-2` dentro del grupo.
	HuecoAcciones float32 = 2 * 0.25 * tema.Rem
	// AnchoBuscador es `sm:w-56`.
	AnchoBuscador float32 = 56 * 0.25 * tema.Rem
	// MargenCromo es `ml-1` entre «Subir» y el conmutador.
	MargenCromo float32 = 1 * 0.25 * tema.Rem
)

// AltoControlCromo es el `h-8` de los controles de la cabecera (`pointer-coarse:min-h-[44px]`
// en táctil, como el buscador y los botones de FileBrowser.tsx y PrivateFileBrowser.tsx).
func AltoControlCromo() float32 { return ui.SueloTactil(altoControlCromoBase) }

// AltoLineaCabecera es lo que mide la línea de la cabecera: la de un control, que es lo que
// miden el buscador, los botones y el conmutador de vista (32 con ratón, 44 con el dedo).
func AltoLineaCabecera() float32 { return AltoControlCromo() }

// AltoCabeceraVista es el total de una cabecera de una fila, con el `border-b` por dentro
// de la caja.
func AltoCabeceraVista() float32 { return 2*RellenoYCabecera + AltoLineaCabecera() + tema.Borde }

// CanalonCabecera es `px-4 sm:px-6`, resuelto contra el ancho de la VENTANA porque
// `sm:` es una media query y se mide con el rem inicial del navegador, no con el 14.
func CanalonCabecera(ventana float32) float32 {
	if ventana == 0 || ventana >= ui.CorteSM {
		return 6 * 0.25 * tema.Rem
	}
	return 4 * 0.25 * tema.Rem
}

// ---- El conmutador de vista (lista / cuadrícula) ----

// NuevoConmutadorVista es el `SegmentedControl` de iconos solos de FileBrowser.tsx: el
// `ui.Segmentado` de la suite en su talla mediana, dos cuadrados `w-7 h-7` con el menú y
// la rejilla dentro, sobre el carril `bg-subtle` con su `p-0.5` (62 × 32). La elegida
// va sobre `surface` en `primary-text`. Antes era un par de botones con borde y
// `divide-x` escrito aquí a mano, la tercera copia de la misma receta.
//
// Es un grupo de radios: una parada de Tab y las flechas; los rótulos, ya traducidos,
// quedan como nombre accesible de cada opción.
func NuevoConmutadorVista(grupo, lista, rejilla string, enRejilla bool, alCambiar func(bool)) *ui.Segmentado {
	s := ui.NuevoSegmentado(grupo, []string{lista, rejilla}, func(i int) {
		if alCambiar != nil {
			alCambiar(i == 1)
		}
	})
	s.Talla, s.SoloIcono = ui.SegmentoMD, true
	s.SubeTeclas = true // «v», «?», Supr o F2 justo después de cambiar de vista con un clic
	s.Iconos = []iconos.Icono{iconos.Menu, iconos.Rejilla}
	if enRejilla {
		s.Elegida = 1
	}
	return s
}

// ---- La cabecera de vista ----

// CabeceraVista es la barra de arriba del explorador: la ruta a la izquierda y el
// grupo de acciones a la derecha, sobre `surface` y con su `border-b`.
//
// Es un CONTENEDOR y no un widget: no se pulsa, no se enfoca y no se anuncia; lo
// interactivo son sus hijos, que ya son widgets. La regla del paquete `ui` es elegir por
// comportamiento, y este no tiene ninguno.
type CabeceraVista struct {
	// Ruta son las migas, de la raíz a la carpeta actual.
	Ruta *ui.Migas
	// Acciones van a la derecha, en el orden de la web: el buscador y, detrás, el
	// conmutador de vista. «Nuevo» y «Subir» estaban aquí hasta el 2026-11-25: ahora son
	// el «+» flotante de la pantalla.
	Acciones []fyne.CanvasObject
	// Conmutador va el último y se separa con `ml-1` ADEMÁS del `gap-2` del grupo:
	// 10,5 en total. Medido: «Subir» acababa en 1190,5 y el conmutador empezaba en 1201.
	Conmutador fyne.CanvasObject
	// Orden es el selector «Ordenar» (`SelectorOrden` de la web), delante del
	// conmutador: en la cuadrícula, que no tiene cabeceras de columna, y en la lista por
	// debajo de 768, donde «Tamaño» y «Modificado» no se pintan. Nil: no se ofrece.
	Orden fyne.CanvasObject
	// Refrescar es «Actualizar», entre los dos. Nil: con el dedo se tira de la lista.
	Refrescar fyne.CanvasObject
	// Mas es el «⋯» de la derecha del todo; en dos filas baja junto al buscador, que
	// arriba no quedaría sitio para la ruta. Nil: no lo hay.
	Mas fyne.CanvasObject
	// Ventana es el ancho de la VENTANA en px de CSS: decide el canalón (`sm:px-6`).
	Ventana float32
	// AlCambiarAlto lo llama Layout cuando el ancho cambia el número de líneas: quien la
	// apila vuelve a colocarla.
	AlCambiarAlto func()

	ancho float32 // el de la última vez que se colocó
}

var _ fyne.Layout = (*CabeceraVista)(nil)

// Objeto arma la cabecera. Los dos primeros hijos son SIEMPRE el fondo y el filete, y
// es lo único que `Layout` da por hecho de la lista: el resto lo coloca por los campos.
func (c *CabeceraVista) Objeto(v tema.Variante) fyne.CanvasObject {
	hijos := []fyne.CanvasObject{
		canvas.NewRectangle(tema.Color("surface", v)),
		canvas.NewRectangle(tema.Color("border", v)),
	}
	if c.Ruta != nil {
		hijos = append(hijos, c.Ruta)
	}
	hijos = append(hijos, c.Acciones...)
	if c.Orden != nil {
		hijos = append(hijos, c.Orden)
	}
	if c.Refrescar != nil {
		hijos = append(hijos, c.Refrescar)
	}
	if c.Conmutador != nil {
		hijos = append(hijos, c.Conmutador)
	}
	if c.Mas != nil {
		hijos = append(hijos, c.Mas)
	}
	return container.New(c, hijos...)
}

// enRejilla dice si la cabecera va en las DOS FILAS de la web por debajo de 768
// (`max-md:grid max-md:grid-cols-[minmax(0,1fr)_auto_auto]` en FileBrowser.tsx): las migas,
// el selector «Ordenar» y el conmutador de vista arriba; el buscador abajo, a todo el
// ancho (`max-md:col-span-full`). Era una fila que envolvía, y a 360 daba tres. Abajo iban
// también «Nuevo» y «Subir», que desde el 2026-11-25 son el «+» flotante.
func (c *CabeceraVista) enRejilla() bool {
	return c.Ventana > 0 && c.Ventana < ui.Estrecho && c.Ruta != nil && c.Conmutador != nil && len(c.Acciones) == 1
}

// AltoCabeceraRejilla es lo que mide en dos filas cuando manda el suelo de control:
// 93 con puntero fino (32 + 8 + 32 + 20 + 1) y 117 con puntero grueso (44 + 8 + 44 + 20 + 1).
func AltoCabeceraRejilla() float32 {
	return 2*RellenoYCabecera + AltoLineaCabecera() + HuecoAcciones + AltoControlCromo() + tema.Borde
}

// altoFila es el alto real de una fila de cabecera: nunca menos que AltoLineaCabecera(),
// y crece si algún hijo (como el Segmentado en táctil, con su `p-0.5` alrededor del blanco
// de 44) pide más para que las dos filas nunca choquen entre sí.
func altoFila(hijos ...fyne.CanvasObject) float32 {
	h := AltoLineaCabecera()
	for _, o := range hijos {
		if o != nil {
			h = max(h, o.MinSize().Height)
		}
	}
	return h
}

func (c *CabeceraVista) colocarRejilla(ancho float32) {
	canalon := CanalonCabecera(c.Ventana)
	hArriba := c.altoArriba()
	hAbajo := altoFila(c.Acciones[0], c.Mas)

	// Arriba, el conmutador en la tercera columna, pegado al canalón; el selector
	// «Ordenar» en la segunda, pegado a la derecha (`max-md:col-start-2 max-md:row-start-1
	// max-md:justify-self-end`), y las migas en lo que quede, recortadas si no caben.
	y := RellenoYCabecera
	conmutador := c.Conmutador.MinSize().Width
	x := ancho - canalon - conmutador
	centrarEnLinea(c.Conmutador, x, y, conmutador, hArriba)
	for _, o := range []fyne.CanvasObject{c.Refrescar, c.Orden} {
		if o != nil {
			w := o.MinSize().Width
			x -= HuecoAcciones + w
			centrarEnLinea(o, x, y, w, hArriba)
		}
	}
	// `max-md:-ml-2`: el texto de la primera miga, y no su relleno, en el margen del buscador.
	ruta := canalon - tema.Espacio(2)
	centrarEnLinea(c.Ruta, ruta, y, min(c.Ruta.MinSize().Width, max(x-HuecoAcciones-ruta, 0)), hArriba)

	// Abajo, el buscador de canalón a canalón, con el «⋯» a su derecha.
	y += hArriba + HuecoAcciones
	derecha := ancho - canalon
	if c.Mas != nil {
		w := c.Mas.MinSize().Width
		derecha -= w
		centrarEnLinea(c.Mas, derecha, y, w, hAbajo)
		derecha -= HuecoAcciones
	}
	centrarEnLinea(c.Acciones[0], canalon, y, max(derecha-canalon, 0), hAbajo)
}

// altoArriba es el de la primera de las dos filas.
func (c *CabeceraVista) altoArriba() float32 {
	return altoFila(c.Ruta, c.Orden, c.Refrescar, c.Conmutador)
}

// MinSize es el alto de las líneas que ocupa en el ancho de la última vez que se colocó
// (o en el de la ventana, antes de la primera); el ancho lo pone la pantalla.
func (c *CabeceraVista) MinSize([]fyne.CanvasObject) fyne.Size {
	ancho := c.ancho
	if ancho <= 0 {
		ancho = c.Ventana
	}
	return fyne.NewSize(0, c.AltoCon(nil, ancho))
}

// AltoCon permite que ui.Pila mida el salto del buscador antes de colocarlo,
// con el ancho útil de la hoja en vez de conservar el de la ventana anterior.
func (c *CabeceraVista) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	if c.enRejilla() {
		return 2*RellenoYCabecera + c.altoArriba() + HuecoAcciones + altoFila(c.Acciones[0], c.Mas) + tema.Borde
	}
	lineas := c.lineas(ancho)
	if len(lineas) == 0 {
		return AltoCabeceraVista()
	}
	alto := 2*RellenoYCabecera + tema.Borde
	for i, l := range lineas {
		if i > 0 {
			alto += HuecoAcciones
		}
		alto += altoFila(l.hijos...)
	}
	return alto
}

// AltoCabeceraEn es lo que mide la cabecera con `n` líneas: el `py-2.5`, las líneas con
// su `gap-y-2` y el `border-b`.
func AltoCabeceraEn(n int) float32 {
	n = max(n, 1)
	return 2*RellenoYCabecera + float32(n)*AltoLineaCabecera() + float32(n-1)*HuecoAcciones + tema.Borde
}

// linea es una línea de la cabecera: sus hijos de izquierda a derecha, y si va pegada a
// la derecha (el `ml-auto` del grupo cuando cabe entero).
type linea struct {
	hijos   []fyne.CanvasObject
	derecha bool
}

// lineas reparte la cabecera como el `flex-wrap` de la web: todo en una línea si cabe;
// si no, la ruta arriba y el grupo de acciones debajo, partido en tantas líneas como haga
// falta. Antes no se partía y, a 360, el grupo se salía por la izquierda tapando la ruta:
// «Mi unidad» no se veía (visto en una ventana real el 2026-09-27).
func (c *CabeceraVista) lineas(ancho float32) []linea {
	grupo := append([]fyne.CanvasObject{}, c.Acciones...)
	if c.Orden != nil {
		grupo = append(grupo, c.Orden)
	}
	if c.Refrescar != nil {
		grupo = append(grupo, c.Refrescar)
	}
	if c.Conmutador != nil {
		grupo = append(grupo, c.Conmutador)
	}
	if c.Mas != nil {
		grupo = append(grupo, c.Mas)
	}
	hueco := func(i int) float32 { // lo que va delante del hijo i del grupo en su línea
		if i < len(grupo) && grupo[i] == c.Conmutador {
			return HuecoAcciones + MargenCromo
		}
		return HuecoAcciones
	}
	var anchoGrupo float32
	for i, o := range grupo {
		if i > 0 {
			anchoGrupo += hueco(i)
		}
		anchoGrupo += o.MinSize().Width
	}
	libre := ancho - 2*CanalonCabecera(c.Ventana)
	var ruta float32
	if c.Ruta != nil {
		ruta = c.Ruta.MinSize().Width + HuecoCabecera
	}
	if ancho <= 0 || ruta+anchoGrupo <= libre {
		return []linea{{hijos: append(soloRuta(c.Ruta), grupo...), derecha: true}}
	}
	out := []linea{}
	if c.Ruta != nil {
		out = append(out, linea{hijos: soloRuta(c.Ruta)})
	}
	if anchoGrupo <= libre {
		return append(out, linea{hijos: grupo, derecha: true})
	}
	// Las líneas partidas del grupo de acciones van alineadas a la derecha (`ml-auto flex
	// flex-wrap items-center justify-end gap-2` de PrivateFileBrowser.tsx y FileBrowser.tsx).
	actual := linea{derecha: true}
	var usado float32
	for i, o := range grupo {
		w := o.MinSize().Width
		if len(actual.hijos) > 0 && usado+hueco(i)+w > libre {
			out, actual, usado = append(out, actual), linea{derecha: true}, 0
		}
		if len(actual.hijos) > 0 {
			usado += hueco(i)
		}
		actual.hijos = append(actual.hijos, o)
		usado += w
	}
	return append(out, actual)
}

func soloRuta(r *ui.Migas) []fyne.CanvasObject {
	if r == nil {
		return nil
	}
	return []fyne.CanvasObject{r}
}

// Layout coloca cada línea centrada en su alto de 30: la de una sola pieza, con la ruta a
// la izquierda y las acciones pegadas a la derecha; partida, la ruta arriba y el grupo
// debajo.
func (c *CabeceraVista) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) >= 2 {
		objs[0].Move(fyne.NewPos(0, 0))
		objs[0].Resize(t)
		// El `border-b` va DENTRO de la caja: `box-sizing: border-box`.
		objs[1].Move(fyne.NewPos(0, t.Height-tema.Borde))
		objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	}
	if c.enRejilla() {
		c.ancho = t.Width
		c.colocarRejilla(t.Width)
		return
	}
	lineas := c.lineas(t.Width)
	if c.ancho != t.Width {
		antes := len(c.lineas(c.ancho))
		c.ancho = t.Width
		// El alto depende del ancho y `MinSize` no lo recibe: si cambia el número de
		// líneas, el padre tiene que volver a preguntarlo.
		if antes != len(lineas) && c.AlCambiarAlto != nil {
			go fyne.Do(c.AlCambiarAlto)
		}
	}
	arriba := RellenoYCabecera
	for _, l := range lineas {
		h := altoFila(l.hijos...)
		if l.derecha {
			c.colocarADerecha(l, arriba, t.Width, h)
		} else {
			c.colocarAIzquierda(l, arriba, t.Width, h)
		}
		arriba += h + HuecoAcciones
	}
}

// centrarEnLinea coloca un hijo con ese ancho centrado en el alto de la línea que
// empieza en y (`items-center`).
func centrarEnLinea(o fyne.CanvasObject, x, y, ancho, altoLinea float32) {
	alto := o.MinSize().Height
	if _, campo := o.(*ui.Entrada); campo {
		// `pointer-coarse:min-h-[max(44px,2.75rem)]` del buscador: la talla del cromo se
		// queda en 32 al lado de controles de 44.
		alto = ui.SueloTactil(alto)
	}
	o.Move(fyne.NewPos(x, y+(altoLinea-alto)/2))
	o.Resize(fyne.NewSize(ancho, alto))
}

// colocarAIzquierda es una línea partida: de izquierda a derecha desde el canalón.
func (c *CabeceraVista) colocarAIzquierda(l linea, y, ancho, altoLinea float32) {
	canalon := CanalonCabecera(c.Ventana)
	x := canalon
	for i, o := range l.hijos {
		if i > 0 {
			x += HuecoAcciones
			if o == c.Conmutador {
				x += MargenCromo
			}
		}
		w := o.MinSize().Width
		if o == fyne.CanvasObject(c.Ruta) {
			w = min(w, max(ancho-2*canalon, 0))
		}
		centrarEnLinea(o, x, y, w, altoLinea)
		x += w
	}
}

// colocarADerecha es la línea entera (o una fila del grupo con `justify-end`): las
// acciones pegadas a la derecha y la ruta, si va en esa fila, con lo que quede.
func (c *CabeceraVista) colocarADerecha(l linea, y, ancho, altoLinea float32) {
	canalon := CanalonCabecera(c.Ventana)
	derecha := ancho - canalon
	for _, o := range slices.Backward(l.hijos) {
		if o == fyne.CanvasObject(c.Ruta) {
			// `grow`: la ruta se lleva lo que quede, y se recorta si no cabe.
			resto := max(derecha-canalon+HuecoAcciones-HuecoCabecera, 0)
			centrarEnLinea(o, canalon, y, min(resto, c.Ruta.MinSize().Width), altoLinea)
			continue
		}
		m := o.MinSize()
		centrarEnLinea(o, derecha-m.Width, y, m.Width, altoLinea)
		derecha -= m.Width + HuecoAcciones
		if o == c.Conmutador {
			derecha -= MargenCromo
		}
	}
}
