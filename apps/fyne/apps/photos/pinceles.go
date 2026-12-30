// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # La biblioteca de pinceles
//
// Los que vienen puestos y los de cada uno, por clases (`Pinceles.tsx`). El que se coge se cambia en
// editor_pincel.go; lo que se hace con las clases lo sabe el núcleo, en `puntas`.
//
// Los propios van a un fichero de este dispositivo, uno por persona, con el mismo JSON que la web
// guarda en el suyo (`lib/pinceles.ts`). De aquí no salen si no se exportan.

// ---- Guardarlos ----

// RutaPinceles es el fichero de los de una persona.
func RutaPinceles(persona string) (string, error) {
	if persona == "" {
		return "", errSinSitio
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sytue", "photos", "pinceles", persona+".json"), nil
}

// errSinSitio es que no hay dónde guardarlos: valen mientras no se cierre la app.
var errSinSitio = errors.New("photos: no hay dónde guardar los pinceles")

// pincelesMu es de quien toca el fichero: cada cambio lo lee, se hace y se escribe, y dos ventanas no
// se pisan.
var pincelesMu sync.Mutex

func (a *App) guardadosEn() (string, error) {
	if a.RutaPinceles == nil {
		return "", errSinSitio
	}
	return a.RutaPinceles()
}

// leerBiblioteca es la de ese fichero. Si está y no se puede leer es un error, y no una vacía: lo
// siguiente que se guardara se llevaría lo que hay.
func leerBiblioteca(ruta string) (puntas.Biblioteca, error) {
	crudo, err := os.ReadFile(ruta) //nolint:gosec // G304: la ruta la hace la app, con la persona.
	if errors.Is(err, fs.ErrNotExist) {
		return puntas.Biblioteca{}, nil
	}
	return puntas.LeerBiblioteca(crudo), err
}

// guardarBiblioteca le hace algo a la de ese fichero, y dice cómo queda.
func guardarBiblioteca(ruta string, como func(puntas.Biblioteca) puntas.Biblioteca) (puntas.Biblioteca, error) {
	pincelesMu.Lock()
	defer pincelesMu.Unlock()
	b, err := leerBiblioteca(ruta)
	if err != nil {
		return nil, err
	}
	b = como(b)
	datos, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	return b, escribirAparte(ruta, datos)
}

// leerPinceles trae los guardados la primera vez que se miran.
func (t *taller) leerPinceles() {
	if t.pintura.leidos || t.a == nil || t.a.ed == nil {
		return
	}
	t.pintura.leidos = true
	a := t.a
	ruta, err := a.guardadosEn() // aquí, que luego puede haber entrado otra persona
	t.aparte(func() func() {
		var b puntas.Biblioteca
		if err == nil {
			b, err = leerBiblioteca(ruta)
		}
		return func() {
			if err != nil {
				slog.Warn("photos: no se han podido leer los pinceles", "error", err)
				return
			}
			a.pinceles = b
			a.pintarEditor()
		}
	})
}

// cambiarPinceles le hace algo a la biblioteca y la guarda. Si no se puede guardar lo dice, y vale
// mientras no se cierre la app. `al` recibe cómo queda.
func (t *taller) cambiarPinceles(como func(puntas.Biblioteca) puntas.Biblioteca, al func(puntas.Biblioteca)) {
	a := t.a
	ruta, err := a.guardadosEn()
	t.aparte(func() func() {
		var b puntas.Biblioteca
		if err == nil {
			b, err = guardarBiblioteca(ruta, como)
		}
		return func() {
			if err != nil {
				slog.Warn("photos: no se han podido guardar los pinceles", "error", err)
				b = como(a.pinceles)
				a.avisar(ui.AvisoAdvertencia, a.v.Traduce("editor.brushNotKept"), "")
			}
			a.pinceles = b
			if al != nil {
				al(b)
			}
			a.pintarEditor()
		}
	})
}

// ---- Cogerlos ----

// pincelPuesto es el que se ha cogido: lo que no dicen los mandos.
type pincelPuesto struct {
	id, con string
	punta   model.Punta
}

// pincelDeAhora es el que está puesto, con lo que se le haya cambiado al usarlo.
func (t *taller) pincelDeAhora() puntas.Pincel {
	p := t.pintura.cogidos[t.puesta]
	return puntas.Pincel{
		Radio: t.radio, Dureza: t.dureza, Mezcla: t.mezclaPuesta(t.puesta), Con: p.con,
		Punta: pintando.ComoEsta(p.punta, t.pintura.op[t.puesta]),
	}
}

// claseALaVista es una de la biblioteca, de las que trae la app o de las de uno.
type claseALaVista struct {
	puntas.Clase
	propia bool
}

func (t *taller) clasesDePinceles(v Vista) []claseALaVista {
	serie := catalogo().Pintar.Clases
	var propias puntas.Biblioteca
	if t.a != nil {
		propias = t.a.pinceles
	}
	clases := make([]claseALaVista, 0, len(serie)+len(propias))
	for _, c := range serie {
		una := puntas.Clase{ID: c.ID, Nombre: v.Traduce(c.Rotulo), Pinceles: make([]puntas.Propio, len(c.Pinceles))}
		for i, p := range c.Pinceles {
			una.Pinceles[i] = p.pincel(v.Traduce(p.Rotulo))
		}
		clases = append(clases, claseALaVista{Clase: una})
	}
	for _, c := range propias {
		clases = append(clases, claseALaVista{c, true})
	}
	return clases
}

func (p pincelDeSerie) pincel(nombre string) puntas.Propio {
	return puntas.Propio{ID: p.ID, Pincel: puntas.Pincel{Nombre: nombre, Radio: p.Radio, Dureza: p.Dureza, Punta: p.Punta}}
}

// enLaBiblioteca es el que está puesto, si sigue en ella, y su clase.
func (t *taller) enLaBiblioteca(clases []claseALaVista) (puesto *puntas.Propio, suya *claseALaVista) {
	id := t.pintura.cogidos[t.puesta].id
	for i, c := range clases {
		for n := range c.Pinceles {
			if c.Pinceles[n].ID == id {
				return &c.Pinceles[n], &clases[i]
			}
		}
	}
	return nil, nil
}

// claseMirada es la que se ve: la que se ha elegido, la del pincel puesto o la primera.
func (t *taller) claseMirada(clases []claseALaVista) claseALaVista {
	if i := slices.IndexFunc(clases, func(c claseALaVista) bool { return c.ID == t.pintura.clases[t.puesta] }); i >= 0 {
		return clases[i]
	}
	if _, suya := t.enLaBiblioteca(clases); suya != nil {
		return *suya
	}
	return clases[0]
}

// ---- El panel ----

// aLaVista son los que se enseñan de una vez: en los ficheros que se reparten van cientos.
const aLaVista = 60

// pinceles es el que está puesto, y los demás por clases.
func (t *taller) pinceles(v Vista, d Editor) fyne.CanvasObject {
	clases := t.clasesDePinceles(v)
	puesto, suya := t.enLaBiblioteca(clases)
	rotulo := v.Traduce("editor.brushes")
	if puesto != nil {
		rotulo += ": " + puesto.Nombre
	}
	return t.grupoDicho(v, deHerramienta+"editor.brushes", rotulo, false, func() []fyne.CanvasObject {
		t.leerPinceles()
		buscador := vivo(t, deHerramienta+"buscar", func() *ui.Entrada {
			e := ui.NuevoBuscador(v.Traduce("editor.brushSearch")).Con(ui.CampoSM)
			e.Rotulo = v.Traduce("editor.brushSearch")
			return e
		})
		buscador.AlCambiar(nil)
		if buscador.Texto() != t.pintura.buscado {
			buscador.PonerTexto(t.pintura.buscado)
		}
		buscador.AlCambiar(func(s string) { t.ajustar(func() { t.pintura.buscado, t.pintura.cuantos = s, 0 }) })
		buscador.Inerte(d.apagado())
		objs := []fyne.CanvasObject{buscador}

		clase := t.claseMirada(clases)
		vistos, ninguno := clase.Pinceles, "editor.brushEmpty"
		if strings.TrimSpace(t.pintura.buscado) == "" {
			objs = append(objs, t.filaDeClases(v, d, clases, clase))
		} else {
			vistos, ninguno = nil, "editor.brushNone"
			for _, c := range clases {
				for _, p := range c.Pinceles {
					if coincide(t.pintura.buscado, p.Nombre, c.Nombre) {
						vistos = append(vistos, p)
					}
				}
			}
		}
		if len(vistos) == 0 {
			objs = append(objs, ui.NuevoParrafo(v.Traduce(ninguno), tema.TextoXS, ui.Normal, "text-muted", v.Variante))
		} else {
			objs = append(objs, t.rejillaDePinceles(v, d, vistos)...)
		}
		return append(objs, t.pieDePinceles(v, d, puesto, suya))
	})
}

// filaDeClases es cuál se mira, y lo que se puede hacer con ella.
func (t *taller) filaDeClases(v Vista, d Editor, clases []claseALaVista, clase claseALaVista) fyne.CanvasObject {
	nombres, cual := make([]string, len(clases)), 0
	for i, c := range clases {
		if nombres[i] = c.Nombre; c.ID == clase.ID {
			cual = i
		}
	}
	mas := t.botonDeMenu(d, iconos.Puntos, v.Traduce("editor.selMore", i18n.Vars{"name": clase.Nombre}), func() []fyne.CanvasObject {
		return t.menuDeClase(v, clase)
	})
	return container.NewBorder(nil, nil, nil, enMedio(mas), lista(v, d, v.Traduce("editor.brushGroup"), nombres, cual, func(i int) {
		t.ajustar(func() { t.mirarClase(clases[i].ID) })
	}))
}

func (t *taller) mirarClase(id string) {
	t.pintura.clases[t.puesta], t.pintura.buscado, t.pintura.cuantos = id, "", 0
}

// botonDeMenu es uno pequeño, de icono, que abre un menú.
func (t *taller) botonDeMenu(d Editor, icono iconos.Icono, rotulo string, elems func() []fyne.CanvasObject) *ui.BotonIcono {
	var b *ui.BotonIcono
	b = botonChico(icono, rotulo, func() { mostrarMenu(rotulo, b, elems()) })
	b.Inerte = d.apagado()
	return b
}

func (t *taller) menuDeClase(v Vista, clase claseALaVista) []fyne.CanvasObject {
	uno := func(rotulo string, icono iconos.Icono, vale bool, al func()) *ui.ElementoMenu {
		m := ui.NuevoElementoMenu(v.Traduce(rotulo), icono, al)
		m.Inerte = !vale
		return m
	}
	ordenar := func(porNombre bool) func() {
		return func() {
			t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.EnOrden(porNombre) }, nil)
		}
	}
	varias := len(t.a.pinceles) > 1
	quitar := uno("editor.layerDelete", iconos.Papelera, clase.propia, func() {
		t.quitarDePinceles(clase.Nombre, func(b puntas.Biblioteca) puntas.Biblioteca { return b.SinClase(clase.ID) })
	})
	quitar.Peligro = true
	return gruposConFilete([]fyne.CanvasObject{
		uno("editor.brushGroupNew", iconos.Mas, true, t.nuevaClase),
		uno("editor.layerRename", iconos.Lapiz, clase.propia, func() {
			t.pedirNombreDe("editor.layerRename", "editor.brushGroupName", clase.Nombre, func(nombre string) {
				t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.Renombrada(clase.ID, nombre) }, nil)
			})
		}),
		uno("editor.layerDuplicate", iconos.Copias, true, func() {
			otra := claseNueva(clase.Nombre)
			for _, p := range clase.Pinceles {
				p.ID = uuid.NewString()
				otra.Pinceles = append(otra.Pinceles, p)
			}
			t.ponerClase(otra, clase.ID)
		}),
		uno("editor.brushExport", iconos.Descargar, len(clase.Pinceles) > 0, func() { t.sacarClase(clase.Clase) }),
		uno("editor.brushImport", iconos.Subir, true, t.traerPinceles),
	}, []fyne.CanvasObject{
		uno("editor.brushSortName", iconos.Ninguno, varias, ordenar(true)),
		uno("editor.brushSortDate", iconos.Ninguno, varias, ordenar(false)),
	}, []fyne.CanvasObject{quitar})
}

// rejillaDePinceles son esos, cada uno con un trazo suyo, y cómo ver los que falten.
func (t *taller) rejillaDePinceles(v Vista, d Editor, vistos []puntas.Propio) []fyne.CanvasObject {
	id := t.pintura.cogidos[t.puesta].id
	hasta := min(len(vistos), max(t.pintura.cuantos, aLaVista))
	quedan := vistos[hasta:]
	vistos = vistos[:hasta]
	tinta := func(p puntas.Propio) string {
		if p.ID == id {
			return "primary-text"
		}
		return "text"
	}
	t.pedirMuestras(v, vistos, tinta)
	botones := make([]fyne.CanvasObject, len(vistos))
	for i, p := range vistos {
		b := opcionDelEditor(p.Nombre, p.ID == id, d.apagado(), func() { t.cogerDeLaBiblioteca(p) })
		b.Debajo, b.Hueco, b.MargenY = "bg-subtle", tema.Espacio(1), tema.Espacio(1)
		b.Dibujo, b.AltoDibujo = dibujoDeMuestra(t.pintura.muestras[claveDeMuestra(v, p, tinta(p))]), altoDeMuestra
		botones[i] = b
	}
	objs := []fyne.CanvasObject{container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(1)}, botones...)}
	if len(quedan) > 0 {
		objs = append(objs, container.New(centradoH{}, fantasma(d, v.Traduce("notifications.loadMore"), func() {
			t.ajustar(func() { t.pintura.cuantos = hasta + aLaVista })
		})))
	}
	return objs
}

// pieDePinceles es editar el puesto, hacerse uno y, si es propio, lo que se puede hacer con él.
func (t *taller) pieDePinceles(v Vista, d Editor, puesto *puntas.Propio, suya *claseALaVista) fyne.CanvasObject {
	editar := ui.NuevoBoton(v.Traduce("editor.brushEdit"), t.editarPincel).Con(ui.Secundario, ui.TallaSM)
	editar.Inerte = d.apagado()
	chicos := []fyne.CanvasObject{t.botonDeMenu(d, iconos.Mas, v.Traduce("editor.brushCreate"), func() []fyne.CanvasObject {
		de := func(rotulo string, p puntas.Pincel) fyne.CanvasObject {
			nombre := v.Traduce(rotulo)
			return ui.NuevoElementoMenu(nombre, iconos.Ninguno, func() {
				p.Nombre = nombre
				t.guardarPincel(p, "", t.editarPincel)
			})
		}
		return gruposConFilete(
			[]fyne.CanvasObject{de("editor.tipRound", puntas.NuevoRedondo()), de("editor.tipSquare", puntas.NuevoCuadrado())},
			t.menuDeUnaImagen(v, func(deLoSeleccionado, color bool) {
				t.imagenParaForma(deLoSeleccionado, func(img *image.NRGBA, nombre string) {
					p, err := puntas.NuevoDeImagen(img, color)
					if err != nil {
						t.a.avisar(ui.AvisoAdvertencia, v.Traduce("editor.tipFailed"), "")
						return
					}
					p.Nombre = nombre
					t.guardarPincel(p, "", t.editarPincel)
				})
			}))
	})}
	if puesto != nil && suya.propia {
		chicos = append(chicos, t.botonDeMenu(d, iconos.Puntos, v.Traduce("editor.selMore", i18n.Vars{"name": puesto.Nombre}), func() []fyne.CanvasObject {
			return t.menuDePincel(v, *puesto, suya.ID)
		}))
	}
	return container.NewBorder(nil, nil, nil, enMedio(chicos...), enFlujo(0, editar))
}

func (t *taller) menuDePincel(v Vista, p puntas.Propio, suya string) []fyne.CanvasObject {
	primero := []fyne.CanvasObject{
		ui.NuevoElementoMenu(v.Traduce("editor.layerRename"), iconos.Lapiz, func() {
			t.pedirNombreDe("editor.layerRename", "editor.brushName", p.Nombre, func(nombre string) {
				t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca {
					return b.Cambiado(p.ID, func(q *puntas.Pincel) { q.Nombre = nombre })
				}, nil)
			})
		}),
		ui.NuevoElementoMenu(v.Traduce("editor.layerDuplicate"), iconos.Copias, func() {
			copia := p
			copia.ID = uuid.NewString()
			t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.ConPinceles(suya, p.ID, copia) }, nil)
		}),
	}
	grupos := [][]fyne.CanvasObject{primero}
	for _, rotulo := range []string{"editor.brushMoveTo", "editor.selCopyTo"} {
		var destinos []fyne.CanvasObject
		for _, c := range t.a.pinceles {
			if c.ID == suya {
				continue
			}
			destinos = append(destinos, ui.NuevoElementoMenu(c.Nombre, iconos.Ninguno, func() {
				copia := ""
				if rotulo == "editor.selCopyTo" {
					copia = uuid.NewString()
				}
				t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.Llevado(p.ID, c.ID, copia) }, nil)
			}))
		}
		if len(destinos) > 0 {
			grupos = append(grupos, append([]fyne.CanvasObject{rotuloDeMenu(v, rotulo)}, destinos...))
		}
	}
	quitar := ui.NuevoElementoMenu(v.Traduce("editor.layerDelete"), iconos.Papelera, func() {
		t.quitarDePinceles(p.Nombre, func(b puntas.Biblioteca) puntas.Biblioteca { return b.SinPincel(p.ID) })
	})
	quitar.Peligro = true
	return gruposConFilete(append(grupos, []fyne.CanvasObject{quitar})...)
}

// ---- Lo que se hace con ellos ----

// cogerDeLaBiblioteca pone ese; el que es para otra herramienta se la pone.
func (t *taller) cogerDeLaBiblioteca(p puntas.Propio) {
	if t.editor() == nil {
		return
	}
	if p.Con != "" && p.Con != t.puesta {
		t.poner(p.Con)
	}
	t.coger(p.ID, p.Pincel)
}

func claseNueva(nombre string) puntas.Clase {
	return puntas.Clase{ID: uuid.NewString(), Nombre: nombre, Creada: time.Now().UnixMilli(), Pinceles: []puntas.Propio{}}
}

// ponerClase la añade, detrás de otra o al final, y la mira.
func (t *taller) ponerClase(c puntas.Clase, tras string) {
	t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.ConClase(c, tras) }, func(puntas.Biblioteca) { t.mirarClase(c.ID) })
}

func (t *taller) nuevaClase() {
	t.pedirNombreDe("editor.brushGroupNew", "editor.brushGroupName", "", func(nombre string) { t.ponerClase(claseNueva(nombre), "") })
}

// guardarPincel mete uno nuevo en la clase que se mira, si es propia, detrás de `tras`, y lo pone. `al`
// corre si cabe.
func (t *taller) guardarPincel(p puntas.Pincel, tras string, al func()) {
	v := t.a.v
	nuevo, nueva := puntas.Propio{ID: uuid.NewString(), Pincel: p}, claseNueva(v.Traduce("editor.brushMine"))
	mirada := t.claseMirada(t.clasesDePinceles(v)).ID
	t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.ConPincel(nuevo, mirada, nueva, tras) }, func(b puntas.Biblioteca) {
		_, suya, cabe := b.Busca(nuevo.ID)
		if !cabe { // su clase está llena
			t.a.avisar(ui.AvisoAdvertencia, v.Traduce("editor.brushNotKept"), "")
			return
		}
		t.mirarClase(suya)
		t.coger(nuevo.ID, nuevo.Pincel)
		if al != nil {
			al()
		}
	})
}

// quitarDePinceles quita algo y ofrece volver a ponerlo como estaba.
func (t *taller) quitarDePinceles(nombre string, como func(puntas.Biblioteca) puntas.Biblioteca) {
	a, antes := t.a, t.a.pinceles
	t.cambiarPinceles(como, func(puntas.Biblioteca) {
		a.avisarDeshacer(a.v.Traduce("editor.brushDeleted", i18n.Vars{"name": nombre}), func() {
			t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.Devuelta(antes) }, nil)
		})
	})
}

func (t *taller) sacarClase(c puntas.Clase) {
	datos, err := c.EnFichero()
	if err != nil {
		slog.Error("photos: los pinceles no se pueden escribir", "error", err)
		return
	}
	t.aUnFichero(t.a.v.Traduce("editor.brushExport"), c.Nombre, datos)
}

// traerPinceles pone una clase con los de un fichero, de los de aquí o en ABR.
func (t *taller) traerPinceles() {
	a, v := t.a, t.a.v
	t.delFichero(func(ruta string) func() {
		c := claseNueva(nombreDeFoto(filepath.Base(ruta)))
		if datos, vale := leerHasta(ruta, puntas.MaxFichero); vale {
			if f, err := puntas.Leer(datos); err == nil {
				c.Nombre, c.Pinceles = cmp.Or(f.Nombre, c.Nombre), f.Propios(v.Traduce("editor.paintBrush"), uuid.NewString)
			}
		}
		return func() {
			if len(c.Pinceles) == 0 {
				a.avisar(ui.AvisoAdvertencia, v.Traduce("editor.brushBad"), "")
				return
			}
			t.cambiarPinceles(func(b puntas.Biblioteca) puntas.Biblioteca { return b.ConClase(c, "") }, func(b puntas.Biblioteca) {
				if _, _, cabe := b.Busca(c.Pinceles[0].ID); !cabe {
					a.avisar(ui.AvisoAdvertencia, v.Traduce("editor.brushNotKept"), "")
					return
				}
				t.mirarClase(c.ID)
				a.avisar(ui.AvisoExito, v.Traduce("editor.brushImported", i18n.Vars{"count": len(c.Pinceles)}), "")
			})
		}
	})
}

// ---- De qué imagen se saca una forma ----

const (
	// ladoDeForma es a lo que se mira la imagen de la que sale una forma.
	ladoDeForma = 1024
	// maxImagenDeForma es lo más que puede pesar su fichero.
	maxImagenDeForma = 100 << 20
)

// menuDeUnaImagen son de cuál, con sus colores o sin ellos.
func (t *taller) menuDeUnaImagen(v Vista, al func(deLoSeleccionado, color bool)) []fyne.CanvasObject {
	hay := t.a.ed.seleccionada() != nil
	elems := make([]fyne.CanvasObject, 0, 4)
	for i, rotulo := range []string{"editor.tipOfImage", "editor.tipOfImageColor", "editor.tipOfSelection", "editor.tipOfSelectionColor"} {
		seleccionado, icono := i > 1, iconos.Imagen
		if seleccionado {
			icono = iconos.Marquesina
		}
		m := ui.NuevoElementoMenu(v.Traduce(rotulo), icono, func() { al(seleccionado, i%2 == 1) })
		m.Inerte = seleccionado && !hay
		elems = append(elems, m)
	}
	return elems
}

// imagenParaForma trae una de un fichero o de lo seleccionado, con su nombre; si no la hay, lo dice.
//
//nolint:contextcheck // el trabajo va ligado a la vida de la sesión capturada aquí, no al contexto de quien lo pide.
func (t *taller) imagenParaForma(deLoSeleccionado bool, al func(img *image.NRGBA, nombre string)) {
	v := t.a.v
	poner := func(img *image.NRGBA, nombre, sin string) {
		if img == nil {
			t.a.avisar(ui.AvisoAdvertencia, v.Traduce(sin), "")
			return
		}
		al(img, nombre)
	}
	if deLoSeleccionado {
		t.recorteDeLoSeleccionado(func(img *image.NRGBA) { poner(img, v.Traduce("editor.tabSelection"), "editor.tipNothing") })
		return
	}
	vida := t.a.vida
	t.delFichero(func(ruta string) func() {
		var img *image.NRGBA
		if datos, vale := leerHasta(ruta, maxImagenDeForma); vale {
			var err error
			if img, err = render.DeFichero(vida, datos, ladoDeForma); err != nil {
				slog.Warn("photos: no se ha podido abrir la imagen de una forma", "error", err)
			}
		}
		return func() { poner(img, nombreDeFoto(filepath.Base(ruta)), "editor.tipFailed") }
	})
}

// recorteDeLoSeleccionado es lo que se ve ahí, de la capa elegida o, sin ninguna, de todo; nil si no
// hay nada.
func (t *taller) recorteDeLoSeleccionado(al func(*image.NRGBA)) {
	e := t.a.ed
	k := e.seleccionada()
	if k == nil {
		al(nil)
		return
	}
	entera := model.Receta(e.receta)
	r := entera
	if e.capaElegida >= 0 {
		r = arbol.Aislar(r, e.capaElegida)
	}
	fuente, origen, otras := e.fuente, e.origen(), render.OtrasDeEditar(e.otras.buscar)
	t.pidiendo(func() func() {
		foto := enPequenyo(fuente, ladoDeForma)
		a := render.Avance{Otras: otras}
		img := puntas.Recortada(render.NRGBA(a.Capas(foto, r, origen)), render.Cobertura(foto, foto, entera, k, origen, otras))
		return func() { al(img) }
	})
}

// ---- Las muestras ----

// Lo que mide la muestra de un pincel en su botón, y radioDeMuestra, lo más que se enseña: uno gordo
// no enseña más que un borrón.
const (
	anchoDeMuestra = 128
	altoDeMuestra  = 36
	radioDeMuestra = 0.06
	// maxMuestras son las que se guardan.
	maxMuestras = 600
)

// muestrasDePincel son las ya pintadas, por su pincel y su tinta; con nil, se está en ello.
type muestrasDePincel map[string]*image.NRGBA

func claveDeMuestra(v Vista, p puntas.Propio, tinta string) string {
	return fmt.Sprint(p.ID, " ", tema.Color(tinta, v.Variante))
}

// olvidarMuestra tira las de uno que ha cambiado.
func (t *taller) olvidarMuestra(id string) {
	for clave := range t.pintura.muestras {
		if strings.HasPrefix(clave, id+" ") {
			delete(t.pintura.muestras, clave)
		}
	}
}

func dibujoDeMuestra(m *image.NRGBA) fyne.CanvasObject {
	if m == nil { // sin nil dentro de la interfaz, que no es lo mismo que no llevar ninguna
		return canvas.NewImageFromImage(nil)
	}
	dibujo := canvas.NewImageFromImage(m)
	dibujo.FillMode, dibujo.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
	return dibujo
}

// pedirMuestras pinta aparte las que falten, y al tenerlas las enseña.
func (t *taller) pedirMuestras(v Vista, de []puntas.Propio, tinta func(puntas.Propio) string) {
	type falta struct {
		clave string
		p     puntas.Pincel
		c     color.NRGBA
	}
	if t.a == nil || t.a.ed == nil {
		return
	}
	var faltan []falta
	if len(t.pintura.muestras) > maxMuestras {
		t.pintura.muestras = muestrasDePincel{}
	}
	for _, p := range de {
		clave := claveDeMuestra(v, p, tinta(p))
		if _, hay := t.pintura.muestras[clave]; !hay {
			t.pintura.muestras[clave] = nil
			faltan = append(faltan, falta{clave, p.Pincel, tema.Color(tinta(p), v.Variante)})
		}
	}
	if len(faltan) == 0 {
		return
	}
	e := t.a.ed
	t.a.enSesion(func(context.Context) {
		hechas := make([]*image.NRGBA, len(faltan))
		for i, f := range faltan {
			hechas[i] = render.Muestra(f.p.Punta, min(f.p.Radio, radioDeMuestra), f.p.Dureza, aCanales(f.c), 2*anchoDeMuestra, 2*altoDeMuestra)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, func() {
			for i, f := range faltan {
				t.pintura.muestras[f.clave] = hechas[i]
			}
			if t.gesto == nil { // y si no, el panel va al soltar
				t.a.pintarEditor()
			}
		})
	})
}
