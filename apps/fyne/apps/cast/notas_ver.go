// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"crypto/rand"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Notas son los datos del panel de notas privadas (Notas.tsx).
type Notas struct {
	Lista []Nota
	Campo *ui.AreaTexto
	// En es el minuto de la que se escribe; nil, sin empezar. Cambiando: es una de la lista.
	En        *time.Duration
	Cambiando bool

	AlPoner, AlDejar, AlExportar func()
	AlIr                         func(time.Duration)
	AlCambiar, AlBorrar          func(Nota)
}

// PanelNotas son las notas de un vídeo: el campo y la lista por minuto.
func PanelNotas(v Vista, d Notas) fyne.CanvasObject {
	var extras []fyne.CanvasObject
	if len(d.Lista) > 0 && d.AlExportar != nil {
		extras = append(extras, ui.NuevoBoton(v.Traduce("notes.export"), d.AlExportar).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Descargar, iconos.TallaSM))
	}
	var pie []fyne.CanvasObject
	if d.En != nil {
		pie = append(pie, ui.Texto(Duracion(*d.En), tema.TextoXS, ui.Medio, tema.Color("text-muted", v.Variante)))
	}
	aLaDerecha := len(pie)
	poner := "notes.add"
	if d.Cambiando {
		poner = "ui.save"
		pie = append(pie, ui.NuevoBoton(v.Traduce("ui.cancel"), d.AlDejar).Con(ui.Fantasma, ui.TallaSM))
	}
	anadir := ui.NuevoBoton(v.Traduce(poner), d.AlPoner).Con(ui.Secundario, ui.TallaSM)
	anadir.Inerte = strings.TrimSpace(d.Campo.Texto()) == ""
	pie = append(pie, anadir)
	bloques := []ui.Bloque{
		{Obj: TituloSeccion(v, v.Traduce("notes.title"), extras...), Margen: tema.Espacio(1)},
		{Obj: Parrafo(v, v.Traduce("notes.hint"), tema.TextoXS, ui.Normal, "text-muted"), Margen: tema.Espacio(3)},
		{Obj: d.Campo, Margen: tema.Espacio(2)},
		{Obj: container.New(ui.FilaAuto{Hueco: HuecoFila, Derecha: aLaDerecha}, pie...), Margen: tema.Espacio(3)},
	}
	if len(d.Lista) == 0 {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("notes.empty"), tema.TextoSM, ui.Normal, "text-muted"), Margen: HuecoSeccion})
		return ui.PilaBloques(bloques...)
	}
	for _, n := range d.Lista {
		en := time.Duration(n.S) * time.Second
		cuando := i18n.Vars{"time": Duracion(en)}
		cambiar := ui.NuevoBotonIcono(iconos.Lapiz, v.Traduce("notes.edit", cuando), func() { d.AlCambiar(n) })
		borrar := ui.NuevoBotonIcono(iconos.Papelera, v.Traduce("notes.delete", cuando), func() { d.AlBorrar(n) })
		for _, b := range []*ui.BotonIcono{cambiar, borrar} {
			b.Lado = max(ui.LadoIconoSM, ui.SueloTactil(ui.LadoIconoSM))
		}
		filete := canvas.NewRectangle(tema.Color("border-subtle", v.Variante))
		bloques = append(bloques,
			ui.Bloque{Obj: container.New(ui.AltoFijo(1), filete), Margen: tema.Espacio(1.5)},
			ui.Bloque{Obj: container.New(ui.FilaAuto{Hueco: HuecoFila, Derecha: 2, Elastico: 2, Partir: true},
				enlaceMinuto(v, en, d.AlIr),
				Parrafo(v, n.Texto, tema.TextoSM, ui.Normal, "text"),
				Fila2(cambiar, borrar),
			), Margen: tema.Espacio(1.5)})
	}
	bloques[len(bloques)-1].Margen = HuecoSeccion
	return ui.PilaBloques(bloques...)
}

// Fila2 junta dos botones que no se separan al partir la fila.
func Fila2(a, b fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 2}, a, b)
}

// enlaceMinuto es «1:23», que lleva el vídeo a ese momento.
func enlaceMinuto(v Vista, en time.Duration, ir func(time.Duration)) fyne.CanvasObject {
	e := ui.NuevoEnlace(Duracion(en), tema.TextoSM, ui.SemiNegrita, "primary-text", func() { ir(en) })
	e.Boton = true
	e.Nombre = v.Traduce("watch.jumpTo", i18n.Vars{"time": Duracion(en)})
	if extra := (ui.SueloTactil(tema.TextoSM.Linea) - tema.TextoSM.Linea) / 2; extra > 0 {
		e.Sangria = extra
	}
	return e
}

// ---- En la app ----

// conListas dice si este vídeo se puede anotar y dejar para después: hay dónde guardarlo
// y se puede ver entero (un directo no tiene minutos a los que volver).
func (a *App) conListas() bool { return a.recuerda() && a.ver.video.Status == "ready" }

func (a *App) datosNotas() *Notas {
	return &Notas{
		Lista: a.todasLasNotas()[a.ver.id], Campo: a.nota, En: a.ver.notaEn, Cambiando: a.ver.notaCambia != "",
		AlPoner: a.ponerNota, AlDejar: a.dejarNota, AlExportar: a.exportarNotas, AlIr: a.irAlMinuto,
		AlCambiar: func(n Nota) {
			en := time.Duration(n.S) * time.Second
			a.ver.notaCambia, a.ver.notaEn = n.ID, &en
			a.nota.PonerTexto(n.Texto)
			a.pintar()
			a.enfocar(a.nota)
		},
		AlBorrar: func(n Nota) {
			a.confirmar(a.v.Traduce("notes.deleteTitle"), n.Texto, a.v.Traduce("comments.delete"), func() {
				quedan := slices.DeleteFunc(a.todasLasNotas()[a.ver.id], func(x Nota) bool { return x.ID == n.ID })
				a.guardarNotas(a.ver.id, quedan)
				if a.ver.notaCambia == n.ID {
					a.dejarNota()
				}
				a.pintar()
			})
		},
	}
}

// irAlMinuto lleva el vídeo a un momento.
func (a *App) irAlMinuto(d time.Duration) { a.irACapitulo(d.Milliseconds()) }

// ahora es por dónde va el vídeo de la página, al segundo.
func (a *App) ahora() time.Duration {
	if r := a.deVer(); r != nil {
		return r.Posicion().Truncate(time.Second)
	}
	return 0
}

// notaEscrita fija el minuto con la primera letra: al acabar de escribir, el vídeo ya va
// por otro sitio. Solo repinta cuando el campo pasa de vacío a escrito o al revés.
func (a *App) notaEscrita(s string) {
	if a.ruta != RutaVer || a.ver.notaCambia != "" {
		return
	}
	switch vacia := strings.TrimSpace(s) == ""; {
	case vacia && a.ver.notaEn != nil:
		a.ver.notaEn = nil
	case !vacia && a.ver.notaEn == nil:
		en := a.ahora()
		a.ver.notaEn = &en
	default:
		return
	}
	a.pintar()
}

func (a *App) dejarNota() {
	a.ver.notaCambia, a.ver.notaEn = "", nil
	a.nota.PonerTexto("")
	a.pintar()
}

func (a *App) ponerNota() {
	texto := strings.TrimSpace(a.nota.Texto())
	if texto == "" || a.ver.notaEn == nil {
		return
	}
	notas := a.todasLasNotas()[a.ver.id]
	n := Nota{ID: a.ver.notaCambia, S: int(*a.ver.notaEn / time.Second), Texto: texto}
	if n.ID == "" {
		if len(notas) >= NotasMax {
			a.avisar(ui.AvisoAdvertencia, a.v.Traduce("notes.full", i18n.Vars{"count": NotasMax}))
			return
		}
		n.ID = rand.Text()
	}
	a.guardarNotas(a.ver.id, PonerNota(notas, n))
	a.dejarNota()
}

// exportarNotas las deja en un .txt en Descargas: es la única forma de que salgan de aquí.
func (a *App) exportarNotas() {
	if a.Guardar == nil {
		return
	}
	texto := TextoDeNotas(a.ver.video.Title, a.todasLasNotas()[a.ver.id])
	nombre := nombreDescarga(a.ver.video.Title, ".txt")
	a.lanzar(func() {
		donde, err := a.Guardar(nombre, strings.NewReader(texto))
		a.enLaInterfaz(func() {
			if err != nil {
				a.avisar(ui.AvisoPeligro, textoDeFallo(a.v, err))
			} else {
				a.avisar(ui.AvisoExito, donde)
			}
		})
	})
}

// ---- Los comentarios: el minuto, el orden y la búsqueda ----

// ponerMinuto escribe el minuto de ahora donde esté el cursor, separado de lo de al lado.
func (a *App) ponerMinuto() {
	en, _ := a.comentario.Pegar("")
	texto, r := Duracion(a.ahora()), []rune(a.comentario.Texto())
	if en > 0 && r[en-1] != ' ' {
		texto = " " + texto
	}
	if en >= len(r) || r[en] != ' ' {
		texto += " "
	}
	a.comentario.Pegar(texto)
	a.enfocar(a.comentario)
}

// comentariosAMedias dice si lo que se enseña depende de haberlos traído todos.
func (a *App) comentariosAMedias() bool {
	return a.ver.ordenCom != "" || strings.TrimSpace(a.busca.Texto()) != ""
}

// paginasDeSobra es el tope de páginas que se traen solas para ordenar o buscar.
const paginasDeSobra = 20

// filtrarComentarios repinta con el orden y la búsqueda de ahora, y trae lo que falte:
// el servicio los da a páginas, por fecha, y ordenar solo la primera engaña.
func (a *App) filtrarComentarios() {
	if a.ruta != RutaVer {
		return
	}
	a.ver.paginasCom = 0
	a.traerMasComentarios()
	a.pintar()
}

func (a *App) traerMasComentarios() {
	if a.comentariosAMedias() && a.ver.cursorCom != "" && !a.ver.cargandoCom && a.ver.paginasCom < paginasDeSobra {
		a.ver.paginasCom++
		a.pedirComentarios(true)
	}
}
