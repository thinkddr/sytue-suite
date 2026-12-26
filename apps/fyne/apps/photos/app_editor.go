// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// paridad-web: apps/frontend/apps/photos/src/pages/edit.astro

package photos

import (
	"bytes"
	"context"
	"image"
	"io"
	"math"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
)

// El editor vivo: el estado que en la web vive en los `useState` de Editor.tsx. Se abre a
// pantalla completa sobre la app, como la página `/edit` de la web, y al salir vuelve a
// la galería (o a la carpeta de Drive de la que se vino).

// maxPrevia es lo más que se acepta de la previa (2048 px de lado, unos 2 MB en JPEG).
const maxPrevia = 32 << 20

type estadoEditor struct {
	foto      api.Photo
	volver    string // la carpeta de Drive de la que se vino; vacía, el álbum o la galería
	album     string // el álbum del que se vino, propio o cifrado; vacío, la galería
	historial        // la receta de ahora y lo que se puede rehacer (ajustes.go)
	guardada  api.Receta
	base      string
	pendiente *api.EdicionPhotos
	original  image.Image
	claveGeo  string
	fuente    *image.NRGBA

	cargando, guardando bool
	fallo               bool // la foto no ha llegado
	comparar            bool
	// Lo del panel (mandos_editor.go): la foto reducida para contar su luz, y lo contado.
	conHistograma, equilibrada bool
	reducida, reducidaDe       *image.NRGBA
	cuenta                     *Histograma
	contada                    api.Receta
	cortina                    bool
	enderezando                bool // se mueve el deslizador: el lienzo enseña su cuadrícula
	aviso                      string
	pestanaIA                  bool
	recortando                 bool
	proporcion                 float64

	iaCargando  bool
	iaError     string
	iaResultado *api.EdicionIA

	lienzo   *LienzoEditor
	mandos   map[string]*ui.Deslizador
	hayMarco bool
	peticion *AreaFicha
	capa     *capaVisor
	atajos   []fyne.Shortcut

	// cifrada es la foto de la galería cifrada que se edita (editor_cifrado.go); nil,
	// una del servidor.
	cifrada *galeriacifrada.Foto
}

// AbrirEditor abre el editor con esa foto. `volver` es la carpeta de Drive de la que se
// vino, si se vino de allí.
func (a *App) AbrirEditor(f api.Photo, volver string) { a.abrirEditorCon(f, volver, nil) }

func (a *App) abrirEditorCon(f api.Photo, volver string, cifrada *galeriacifrada.Foto) {
	album := ""
	if a.vis != nil && a.vis.origen == desdeAlbum {
		album = a.uno.id
	} else if a.vis != nil && a.vis.origen == desdeAlbumCifrado {
		album = a.cif.album
	}
	a.cerrarVisor()
	a.cerrarEditor()
	e := &estadoEditor{
		foto: f, volver: volver, album: album, historial: historial{receta: api.RecetaVacia()}, guardada: api.RecetaVacia(),
		cargando: true, lienzo: NuevoLienzoEditor(), cifrada: cifrada,
	}
	e.peticion = NuevaAreaPeticion(a.v)
	// «Editar con IA» se enciende al escribir: se repinta solo cuando cambia si hay
	// algo o no, no a cada letra.
	vacia := true
	e.peticion.AlCambiar = func(s string) {
		if nueva := strings.TrimSpace(s) == ""; nueva != vacia {
			vacia = nueva
			a.pintarEditor()
		}
	}
	e.mandos = map[string]*ui.Deslizador{}
	for _, tipo := range append(Deslizadores[:], api.PasoEnderezar) {
		lo, hi := rangoAjuste(tipo)
		m := ui.NuevoDeslizador(lo, hi, 0, func(x float64) { a.moverAjuste(tipo, x) }).Con(a.v.Traduce(claveAjuste(tipo)))
		// `onDblClick`: el doble clic devuelve el ajuste a 0 (y quita su paso).
		m.AlDobleClic = func() {
			if !e.editable() {
				return
			}
			m.Valor = 0
			a.moverAjuste(tipo, 0)
		}
		if tipo == api.PasoEnderezar {
			m.Paso = pasoGrados
			m.AlSoltar = func() { a.enderezar(false) }
		}
		e.mandos[tipo] = m
	}
	// Arrastrar el marco no rehace la pantalla a cada píxel: solo cuando «Aplicar» pasa
	// de apagado a encendido (o al revés).
	e.lienzo.AlMarco = func() {
		if e.lienzo.aplicable() != e.hayMarco {
			a.pintarEditor()
		}
	}
	e.lienzo.AlAplicar = a.aplicarRecorte
	e.lienzo.Rotulo = func(cortina bool, division float64) string {
		if cortina {
			return a.v.Traduce("editor.splitHandle") + ": " + i18n.FormatPercent(a.v.T.Locale(), division)
		}
		return a.v.Traduce("editor.cropFrame")
	}
	e.capa = nuevaCapaVisor(a.salirDelEditor)
	a.ed = e
	a.prestarAvisos(e.capa)
	a.pintarEditor()
	if a.w != nil {
		c := a.w.Canvas()
		e.capa.mostrar(c)
		c.Unfocus()
		// Los atajos con modificador (Ctrl o Cmd, según el sistema). Ctrl+Z y Ctrl+Y no le
		// llegan a la ventana como tecla: Fyne los traduce a deshacer y rehacer. Con Mayús
		// sí, y ese es el otro rehacer.
		atajo := func(s fyne.Shortcut, hacer func()) {
			e.atajos = append(e.atajos, s)
			c.AddShortcut(s, func(fyne.Shortcut) { hacer() })
		}
		atajo(&fyne.ShortcutUndo{}, a.deshacerEditor)
		atajo(&fyne.ShortcutRedo{}, a.rehacerEditor)
		atajo(&desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}, a.rehacerEditor)
		atajo(&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}, func() {
			if a.ed != nil && a.ed.sucia() && !a.ed.guardando && !a.ed.cargando {
				a.guardarEdicion()
			}
		})
	}
	a.cargarEditor(e)
}

func (e *estadoEditor) sucia() bool { return e.pendiente != nil || !e.receta.Igual(e.guardada) }

func (e *estadoEditor) editable() bool {
	return e.original != nil && !e.cargando && !e.guardando && e.pendiente == nil
}

// cargarEditor trae, a la vez, la receta guardada y la previa del ORIGINAL. La derivada
// vigente lleva la receta horneada, y volver a aplicársela enseñaría cada ajuste dos
// veces; el original se pide por la huella de la receta vacía.
func (a *App) cargarEditor(e *estadoEditor) {
	if e.cifrada != nil {
		a.cargarEditorCifrado(e)
		return
	}
	if a.cli == nil {
		return
	}
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		var receta api.Receta
		var pendiente *api.EdicionPhotos
		var original image.Image
		errReceta := make(chan error, 1)
		go func() {
			var err error
			receta, err = a.cli.LeerReceta(c, e.foto.ID)
			if err == nil {
				pendiente, err = a.cli.EdicionPendiente(c, e.foto.ID)
			}
			errReceta <- err
		}()
		cuerpo, err := a.cli.VariantDe(c, e.foto.ID, api.PhotoPreview, api.RecetaVacia().Huella())
		if err == nil {
			var datos []byte
			datos, err = io.ReadAll(io.LimitReader(cuerpo, maxPrevia))
			_ = cuerpo.Close()
			if err == nil {
				original, _, err = image.Decode(bytes.NewReader(datos))
			}
			if err == nil {
				original = nrgba(original) // aquí, y no a cada cambio de geometría
			}
		}
		if e2 := <-errReceta; err == nil {
			err = e2
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			e.cargando = false
			if e.fallo = err != nil; e.fallo {
				a.pintarEditor()
				return
			}
			e.original, e.receta, e.guardada = original, receta, receta.Clonar()
			e.base, e.pendiente = receta.Huella(), pendiente
			if pendiente != nil {
				e.receta, e.base = pendiente.Receta.Clonar(), pendiente.Base
				e.aviso = a.v.Traduce("editor.saveFailed")
			}
			a.pintarEditor()
		})
	})
}

// cerrarEditor retira la capa y los atajos.
func (a *App) cerrarEditor() {
	e := a.ed
	if e == nil {
		return
	}
	a.ed = nil
	a.recogerAvisos(e.capa)
	if a.w != nil {
		c := a.w.Canvas()
		c.Overlays().Remove(e.capa)
		for _, s := range e.atajos {
			c.RemoveShortcut(s)
		}
	}
}

// reintentarEditor vuelve a pedir la foto que no llegó.
func (a *App) reintentarEditor() {
	if e := a.ed; e != nil && e.fallo {
		e.cargando, e.fallo = true, false
		a.pintarEditor()
		a.cargarEditor(e)
	}
}

// salirDelEditor es «← Volver a la galería» (o al álbum, o a Drive). Escape y el gesto de
// atrás también, salvo que se esté recortando: ahí cancelan el recorte. Con cambios sin
// guardar, pregunta antes.
func (a *App) salirDelEditor() {
	e := a.ed
	if e == nil {
		return
	}
	if e.recortando {
		a.cancelarRecorte()
		return
	}
	if !e.sucia() {
		a.volverDelEditor(e)
		return
	}
	a.confirmar(a.v.Traduce("editor.leave"), a.v.Traduce("editor.leaveConfirm"), a.v.Traduce("editor.leave"), func() {
		if a.ed == e {
			a.volverDelEditor(e)
		}
	})
}

// volverDelEditor lo cierra y deja a quien edita donde estaba: en la carpeta de Drive, en
// el álbum con la foto a la vista, o en la galería. Lo que se ve se pide otra vez: lo
// editado sale con su derivada nueva.
func (a *App) volverDelEditor(e *estadoEditor) {
	a.cerrarEditor()
	switch {
	case e.volver != "" && a.AbrirApp != nil:
		a.AbrirApp("drive", "?path="+url.QueryEscape(e.volver))
	case e.album == "":
		a.Ir(RutaFotos)
	case e.cifrada == nil:
		a.AbrirAlbum(e.album)
		a.uno.buscada = e.foto.ID
		a.enfocarBuscada() // si ya ha llegado
	default: // el álbum cifrado sigue abierto debajo, con sus fotos en memoria
		a.pintar()
		a.enfocarFoto(e.foto.ID)
	}
}

// pintarEditor rehace el editor con su estado. La geometría solo se rehace si cambió un
// paso de geometría; el color lo pone el lienzo al pintar.
func (a *App) pintarEditor() {
	e := a.ed
	if e == nil {
		return
	}
	recetaVista := e.receta
	if e.comparar {
		recetaVista = sinColor(e.receta)
	}
	girada := false
	if e.original != nil {
		if k := claveGeometria(recetaVista); e.fuente == nil || k != e.claveGeo {
			e.fuente, e.claveGeo = aplicarGeometria(e.original, recetaVista), k
			girada = true
		}
		e.lienzo.PonerCortina(e.cortina)
		e.lienzo.Poner(e.fuente, recetaVista, a.fondoLienzo())
	}
	e.lienzo.Recortando, e.lienzo.Proporcion, e.lienzo.Cuadricula = e.recortando, e.proporcion, e.enderezando
	if girada && e.recortando {
		e.lienzo.AjustarProporcion(e.proporcion)
	}
	e.hayMarco = e.lienzo.aplicable()
	d := Editor{
		Foto: e.foto, Receta: e.receta, Sucia: e.sucia(), Lienzo: e.lienzo,
		Cargando: e.cargando, Guardando: e.guardando, Pendiente: e.pendiente != nil, Aviso: e.aviso,
		Fallo: e.fallo, AlReintentar: a.reintentarEditor,
		VolverDrive: e.volver != "", VolverAlbum: e.album != "", PestanaIA: e.pestanaIA && e.cifrada == nil, Cifrada: e.cifrada != nil,
		Comparar: e.comparar, Cortina: e.cortina, Rehacible: len(e.deshechos) > 0,
		ConHistograma: e.conHistograma, Histograma: e.contar(recetaVista), Equilibrada: e.equilibrada, Propios: a.filtrosPropios(),
		Recortando: e.recortando, HayMarco: e.hayMarco,
		Proporcion: e.proporcion, Fondo: a.fondoLienzo(),
		Peticion: e.peticion, Mandos: e.mandos, IACargando: e.iaCargando, IAError: e.iaError, IAResultado: e.iaResultado,

		AlVolver:   a.salirDelEditor,
		AlDeshacer: a.deshacerEditor, AlRehacer: a.rehacerEditor,
		AlGuardar:  a.guardarEdicion,
		AlComparar: a.alternarComparar, AlCortina: a.alternarCortina,
		AlHistograma: a.alternarHistograma, AlAutomatico: a.equilibrar,
		AlGuardarFiltro: a.guardarFiltro, AlQuitarFiltro: a.quitarFiltro,
		AlAjuste:   a.moverAjuste,
		AlFiltro:   func(f Filtro) { a.cambiarReceta(conFiltro(e.receta, f)) },
		AlPestana:  func(ia bool) { e.pestanaIA = ia; a.pintarEditor() },
		AlRecortar: a.alternarRecorte,
		AlGirar:    func() { a.anyadirPaso(api.PasoReceta{Tipo: api.PasoGiro, Params: map[string]float64{"grados": 90}}) },
		AlEspejoH:  func() { a.anyadirPaso(api.PasoReceta{Tipo: api.PasoEspejo, Eje: "h"}) },
		AlEspejoV:  func() { a.anyadirPaso(api.PasoReceta{Tipo: api.PasoEspejo, Eje: "v"}) },
		AlRestablecer: func() {
			if e.editable() {
				a.ponerHistorial(e.restablecer())
			}
		},
		AlProporcion: func(p float64) {
			e.proporcion = p
			e.lienzo.AjustarProporcion(p)
			a.pintarEditor()
		},
		AlAplicarRecorte:  a.aplicarRecorte,
		AlCancelarRecorte: a.cancelarRecorte,
		AlFondo: func(f FondoLienzo) {
			a.ponerFondo(f)
			a.pintarEditor()
		},
		AlIA: a.editarConIA,
	}
	e.capa.poner(PantallaEditor(a.v, d))
}

// ponerHistorial es por donde pasa todo cambio de la receta.
func (a *App) ponerHistorial(h historial) {
	e := a.ed
	e.historial, e.equilibrada = h, false
	hayColor := conAjusteDeColor(h.receta)
	e.comparar, e.cortina = e.comparar && hayColor, e.cortina && hayColor
	a.pintarEditor()
}

// cambiarReceta es un cambio de quien edita: lo deshecho antes ya no se puede rehacer.
func (a *App) cambiarReceta(r api.Receta) {
	if e := a.ed; e != nil && e.editable() {
		a.ponerHistorial(e.editar(r))
	}
}

// anyadirPaso añade un paso de geometría (girar, espejar).
func (a *App) anyadirPaso(p api.PasoReceta) {
	if a.ed != nil {
		a.cambiarReceta(conPaso(a.ed.receta, p))
	}
}

// pasoGrados es de cuánto en cuánto se endereza.
const pasoGrados = 0.5

// moverAjuste es mover un deslizador. El de enderezar cambia la geometría y enseña su
// cuadrícula mientras se mueve.
func (a *App) moverAjuste(tipo string, x float64) {
	e := a.ed
	if e == nil {
		return
	}
	if !e.editable() {
		a.pintarEditor() // el pulgar vuelve a su sitio
		return
	}
	if tipo != api.PasoEnderezar {
		a.cambiarReceta(conValor(e.receta, tipo, x))
		return
	}
	e.enderezando = true
	a.cambiarReceta(conGrados(e.receta, math.Round(x/pasoGrados)*pasoGrados))
}

func (a *App) enderezar(moviendo bool) {
	if e := a.ed; e != nil && e.enderezando != moviendo {
		e.enderezando = moviendo
		a.pintarEditor()
	}
}

// deshacerEditor quita el último paso; rehacerEditor lo vuelve a poner.
func (a *App) deshacerEditor() {
	if e := a.ed; e != nil && e.editable() && len(e.receta.Pasos) > 0 {
		a.ponerHistorial(e.deshacer())
	}
}

func (a *App) rehacerEditor() {
	if e := a.ed; e != nil && e.editable() && len(e.deshechos) > 0 {
		a.ponerHistorial(e.rehacer())
	}
}

// alternarComparar enseña la foto sin ajustes de color («Comparar con el original»).
// La tecla `\` y el botón con el icono de ojo también la alternan.
func (a *App) alternarComparar() {
	e := a.ed
	if e == nil || e.cargando || !conAjusteDeColor(e.receta) {
		return
	}
	e.comparar, e.cortina = !e.comparar, false
	a.pintarEditor()
}

// alternarCortina pone la mitad de cada una, con la línea que se arrastra. Recortando no:
// el marco se arrastra en el mismo sitio.
func (a *App) alternarCortina() {
	e := a.ed
	if e == nil || e.cargando || e.recortando || !conAjusteDeColor(e.receta) {
		return
	}
	e.cortina, e.comparar = !e.cortina, false
	a.pintarEditor()
}

// alternarRecorte es la tecla «c» y el mando del recorte: entra, con el marco entero y el
// foco en él para moverlo con las flechas, o sale y lo olvida.
func (a *App) alternarRecorte() {
	e := a.ed
	if e == nil || !e.editable() {
		return
	}
	if e.recortando {
		a.cancelarRecorte()
		return
	}
	e.recortando, e.cortina = true, false
	e.lienzo.EmpezarRecorte(e.proporcion)
	a.pintarEditor()
	e.lienzo.enfocarMando()
}

// aplicarRecorte añade el recorte, si el marco quita algo.
func (a *App) aplicarRecorte() {
	e := a.ed
	if e == nil || !e.editable() {
		return
	}
	if !e.lienzo.aplicable() {
		return
	}
	m := *e.lienzo.Marco
	a.cancelarRecorte()
	a.anyadirPaso(api.PasoReceta{Tipo: api.PasoRecorte, Params: map[string]float64{
		"x": m.X, "y": m.Y, "ancho": m.W, "alto": m.H,
	}})
}

func (a *App) cancelarRecorte() {
	if e := a.ed; e != nil {
		e.lienzo.Marco, e.recortando = nil, false
		a.pintarEditor()
		if a.w != nil && a.w.Canvas().Focused() == e.lienzo.mando {
			a.w.Canvas().Unfocus() // el marco ya no está: los atajos vuelven a la ventana
		}
	}
}

// guardarEdicion manda la receta ENTERA. La galería verá lo editado al volver a pedirla.
func (a *App) guardarEdicion() {
	e := a.ed
	if e == nil || e.cargando || e.original == nil || e.guardando || a.cli == nil && e.cifrada == nil || !e.sucia() {
		return
	}
	if e.cifrada != nil {
		a.guardarEdicionCifrada(e)
		return
	}
	e.guardando = true
	a.pintarEditor()
	receta, gen := e.receta.Clonar(), a.gen
	base := e.base
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		huella, err := a.cli.GuardarRecetaDesde(c, e.foto.ID, receta, base)
		var pendiente *api.EdicionPhotos
		if err != nil {
			var pendingErr error
			pendiente, pendingErr = a.cli.EdicionPendiente(c, e.foto.ID)
			if pendingErr != nil {
				pendiente = &api.EdicionPhotos{Receta: receta.Clonar(), Base: base}
			}
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			e.guardando = false
			if err != nil {
				e.pendiente = pendiente
				e.aviso = a.v.Traduce("editor.saveFailed")
				if noEndereza(err, receta) {
					e.aviso = a.v.Traduce("editor.straightenUnsupported")
				}
			} else {
				e.base, e.pendiente = huella, nil
				e.guardada, e.aviso = receta, a.v.Traduce("editor.saved")
				// Lo que la galería y el visor tenían de esta foto ya no es lo que el
				// servicio sirve.
				a.huellas.Store(e.foto.ID, huella)
				for _, t := range []*Fototeca{a.v.Teca, a.v.TecaGrande} {
					if t != nil {
						t.Tirar(e.foto.ID)
					}
				}
			}
			a.pintarEditor()
		})
	})
}

// editarConIA pide a Sytue AI un revelado (un preajuste o lo escrito) y aplica lo que
// propone a la receta: el recorte como un paso más y cada ajuste en su deslizador.
func (a *App) editarConIA(accion string) {
	e := a.ed
	// Sytue AI no ve las fotos cifradas: su editor no tiene esa pestaña.
	if e == nil || !e.editable() || e.iaCargando || a.cli == nil || e.cifrada != nil {
		return
	}
	peticion := strings.TrimSpace(e.peticion.Texto())
	if accion == "" && peticion == "" {
		return
	}
	if a.IA == nil {
		e.iaError = a.v.Traduce("editor.aiFailed")
		a.pintarEditor()
		return
	}
	e.iaCargando, e.iaError = true, ""
	a.pintarEditor()
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctxIA(vida)
		defer fin()
		r, err := a.cli.EditarConIA(c, a.IA, e.foto.ID, accion, peticion, a.idioma())
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			e.iaCargando = false
			if !e.editable() {
				return
			}
			if err != nil {
				e.iaError = a.v.Traduce("editor.aiFailed")
				a.pintarEditor()
				return
			}
			e.iaResultado = &r
			nueva := e.receta
			if rc := r.Recorte; rc != nil {
				nueva = conPaso(nueva, api.PasoReceta{Tipo: api.PasoRecorte, Params: map[string]float64{
					"x": rc.X, "y": rc.Y, "ancho": rc.Ancho, "alto": rc.Alto,
				}})
			}
			// En el orden de DESLIZADORES: el orden de los pasos de color cambia la foto.
			for i, v := range [...]*float64{r.Ajustes.Exposicion, r.Ajustes.Contraste, r.Ajustes.Saturacion, r.Ajustes.Temperatura} {
				if v != nil {
					nueva = conValor(nueva, Deslizadores[i], *v)
				}
			}
			e.aviso = a.v.Traduce("editor.aiResultTitle")
			a.cambiarReceta(nueva)
		})
	})
}

// teclaEditor: Escape cancela el recorte o sale.
func (a *App) teclaEditor(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyEscape {
		a.salirDelEditor()
	}
}

// runaEditor: «r» gira y «c» entra o sale del recorte, como en la web; sin modificador,
// y nunca escribiendo en un campo (a un campo enfocado no le llega la runa suelta).
func (a *App) runaEditor(r rune) {
	switch r {
	case 'r', 'R':
		a.anyadirPaso(api.PasoReceta{Tipo: api.PasoGiro, Params: map[string]float64{"grados": 90}})
	case 'c', 'C':
		a.alternarRecorte()
	case '\\':
		a.alternarComparar()
	}
}
