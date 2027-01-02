// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"bytes"
	"image/png"
	"io"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que el reproductor hace además de sonar: recordar los gustos, el menú «Más
// opciones» (fotograma, tramo, subtítulos, temporizador), los capítulos, el modo cine y
// el paso de fotograma. Es el MenuDelPlayer y las teclas de Player.tsx.

// apagado es el temporizador: a una hora, o al acabar el vídeo. Vive en App y no en la
// página: quien se duerme viendo una lista no quiere que el siguiente vídeo lo olvide.
// «Al acabar» sí es de este vídeo, y lo borra AbrirVideo.
type apagado struct {
	minutos int
	final   bool
	reloj   *time.Timer
}

// apagadoMinutos son las esperas que se ofrecen (lib/apagado.ts).
var apagadoMinutos = []int{15, 30, 60}

func (t apagado) activo() bool { return t.minutos > 0 || t.final }

// aplicarGustos pone en un reproductor nuevo la velocidad, el volumen y el silencio que
// se dejaron la última vez.
func (a *App) aplicarGustos(r *video.Reproductor) {
	g := a.gustos()
	r.PonerVelocidad(g.Velocidad)
	r.Volumen(g.Volumen)
	r.Silenciar(g.Silencio)
	if a.visor != nil {
		a.visor.volumen = g.Volumen
	}
}

// aviso corto de algo que se ha pulsado en el reproductor.
func (a *App) decir(texto string) { a.avisar(ui.AvisoInfo, texto) }

// ponerCapitulos y lo demás de «Más opciones» en el visor de un vídeo bajo demanda.
func (a *App) prepararMas() {
	x := a.visor
	x.Capitulos = CapitulosDe(a.ver.video.Description)
	x.AlCapitulo = a.saltarCapitulo
	x.AlMas = a.menuMas
	x.AlVolumen = func(f float64) { a.anotarGusto(func(g *Gustos) { g.Volumen = f }) }
}

// saltarCapitulo va al anterior (−1) o al siguiente (1).
func (a *App) saltarCapitulo(sentido int) {
	r := a.deVer()
	if r == nil || a.visor == nil {
		return
	}
	if destino, hay := CapituloVecino(a.visor.Capitulos, r.Posicion(), sentido); hay {
		r.Buscar(destino)
		a.visor.Avanzar()
	}
}

// marcarMas repinta el botón «Más opciones», resaltado si hay algo en marcha.
func (a *App) marcarMas() {
	if a.visor == nil {
		return
	}
	a.visor.Tramo = a.ver.tramo
	a.visor.MasActivo = a.ver.tramo.HayA || a.apagado.activo()
	a.visor.Rehacer()
}

// menuMas abre «Más opciones» (MenuDelPlayer.tsx).
func (a *App) menuMas(disparador fyne.CanvasObject) {
	if a.deVer() == nil {
		return
	}
	var es []fyne.CanvasObject
	if a.Guardar != nil {
		es = append(es, ui.NuevoElementoMenu(a.v.Traduce("player.saveFrame"), iconos.Ninguno, a.guardarFotograma))
	}
	if portapapeles.CopiaImagenes {
		es = append(es, ui.NuevoElementoMenu(a.v.Traduce("player.copyFrame"), iconos.Ninguno, a.copiarFotograma))
	}
	es = append(es, ui.NuevoElementoMenu(a.textoTramo(), iconos.Ninguno, a.marcarTramo))
	if a.ElegirSubtitulos != nil {
		es = append(es, ui.NuevoSeparadorMenu(), a.tituloDeGrupo("player.captions"),
			ui.NuevoElementoMenu(a.v.Traduce("player.captionsOpen"), iconos.Ninguno, a.elegirSubtitulos))
		if a.ver.frases != nil {
			es = append(es, ui.NuevoElementoMenu(a.v.Traduce("player.captionsOff", i18n.Vars{"name": a.ver.subtitulos}), iconos.Ninguno, a.quitarSubtitulos))
		}
	}
	es = append(es, ui.NuevoSeparadorMenu(), a.tituloDeGrupo("player.timer"))
	opcion := func(texto string, marcada bool, al func()) {
		e := ui.NuevoElementoMenu(texto, iconos.Ninguno, al)
		// «15 minutos» a secas no dice de qué: el grupo va en el nombre que se lee.
		e.Rotulo, e.Marcada = a.v.Traduce("player.timer")+": "+texto, marcada
		es = append(es, e)
	}
	opcion(a.v.Traduce("player.timerOff"), !a.apagado.activo(), func() { a.ponerApagado(0, false) })
	for _, m := range apagadoMinutos {
		opcion(a.textoMinutos(m), a.apagado.minutos == m, func() { a.ponerApagado(m, false) })
	}
	opcion(a.v.Traduce("player.timerEnd"), a.apagado.final, func() { a.ponerApagado(0, true) })
	m := ui.NuevoMenu(es...)
	m.Rotulo, m.Arriba = a.v.Traduce("player.more"), true
	m.Mostrar(disparador)
}

// tituloDeGrupo encabeza un grupo del menú (el `titulo` de SeparadorDelMenu): «15 minutos»
// sin él no dice de qué.
func (a *App) tituloDeGrupo(clave string) fyne.CanvasObject {
	texto := a.v.Traduce(clave)
	return container.New(tituloDeMenu{ancho: ui.Medir(texto, tema.TextoXS, ui.Normal).Width},
		ui.Texto(texto, tema.TextoXS, ui.Normal, tema.Color("text-muted", a.v.Variante)))
}

// tituloDeMenu es su `px-3 py-1`.
type tituloDeMenu struct{ ancho float32 }

func (l tituloDeMenu) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.ancho+2*tema.Espacio(3), tema.TextoXS.Linea+2*tema.Espacio(1))
}

func (tituloDeMenu) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	if t, ok := objs[0].(*canvas.Text); ok {
		ui.ColocarTexto(t, tema.TextoXS, tema.Espacio(3), tema.Espacio(1))
	}
}

func (a *App) textoMinutos(m int) string {
	return a.v.Traduce("player.timerMinutes", i18n.Vars{"count": m})
}

// ---- Tramo A–B ----

// textoTramo es lo que hace la entrada del menú en cada momento.
func (a *App) textoTramo() string {
	t := a.ver.tramo
	switch {
	case t.HayB:
		return a.v.Traduce("player.loopClear", i18n.Vars{"from": Duracion(t.A), "to": Duracion(t.B)})
	case t.HayA:
		return a.v.Traduce("player.loopEnd")
	default:
		return a.v.Traduce("player.loopStart")
	}
}

func (a *App) marcarTramo() {
	r := a.deVer()
	if r == nil {
		return
	}
	a.ver.tramo = a.ver.tramo.Marcar(r.Posicion())
	switch t := a.ver.tramo; {
	case t.HayB:
		a.decir(a.v.Traduce("player.loop") + ": " + Duracion(t.A) + "–" + Duracion(t.B))
		if r.Pausado() {
			break
		}
		r.Buscar(t.A)
	case t.HayA:
		a.decir(a.v.Traduce("player.loopStart") + ": " + Duracion(t.A))
	default:
		a.decir(a.v.Traduce("player.loopOff"))
	}
	a.marcarMas()
}

// alAvanzar es lo que depende de por dónde va el vídeo: la vuelta del tramo y el
// subtítulo. Lo llaman cada fotograma y el reloj de medio segundo.
func (a *App) alAvanzar(r *video.Reproductor) {
	pos := r.Posicion()
	if !r.Pausado() {
		if destino, vuelve := a.ver.tramo.Vuelta(pos); vuelve {
			r.Buscar(destino)
			return
		}
	}
	if a.visor != nil {
		a.visor.Frase(FraseEn(a.ver.frases, pos))
	}
}

// ---- Subtítulos propios ----

// elegirSubtitulos abre un .srt o .vtt del equipo. No se sube a ninguna parte y se pierde
// al salir del vídeo. Uno que no se entiende se dice y deja puesto el que hubiera.
func (a *App) elegirSubtitulos() {
	gen := a.gen
	a.lanzar(func() {
		ruta, err := a.ElegirSubtitulos()
		if err != nil || ruta == "" {
			return // cancelado
		}
		defer a.soltarCopia(ruta)
		clave := "player.captionsBad"
		var frases []Frase
		if datos, err := a.leerCorto(ruta, SubtitulosMax); err == nil {
			if len(datos) > SubtitulosMax {
				clave = "player.captionsTooBig"
			} else if fs, ok := LeerSubtitulos(textoDeFichero(datos)); ok {
				clave, frases = "", fs
			}
		}
		a.hilo(gen, func() {
			if clave != "" {
				a.avisar(ui.AvisoPeligro, a.v.Traduce(clave))
				return
			}
			a.ver.frases, a.ver.subtitulos = frases, filepath.Base(ruta)
			a.decir(a.v.Traduce("player.captions") + ": " + a.ver.subtitulos)
			if r := a.deVer(); r != nil {
				a.alAvanzar(r)
			}
		})
	})
}

func (a *App) quitarSubtitulos() {
	a.ver.frases, a.ver.subtitulos = nil, ""
	if a.visor != nil {
		a.visor.Frase("")
	}
}

// leerCorto lee un fichero elegido, como mucho un byte más del tope: basta para saber que
// se pasa sin traerse a memoria un vídeo elegido por error.
func (a *App) leerCorto(ruta string, tope int64) ([]byte, error) {
	abrir := a.AbrirFichero
	if abrir == nil {
		abrir = abrirLocal
	}
	f, _, err := abrir(ruta)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, tope+1))
}

// ---- Fotograma ----

// guardarFotograma deja en Descargas la imagen que se está viendo, en PNG.
func (a *App) guardarFotograma() {
	if a.Guardar == nil {
		return
	}
	a.conFotograma("player.frameSaved", func(b []byte, nombre string) (string, error) {
		return a.Guardar(nombre, bytes.NewReader(b))
	})
}

// ponerImagen es portapapeles.PonerImagenPNG; las pruebas no tocan el del sistema.
var ponerImagen = portapapeles.PonerImagenPNG

// copiarFotograma la deja en el portapapeles.
func (a *App) copiarFotograma() {
	a.conFotograma("player.frameCopied", func(b []byte, _ string) (string, error) {
		c, fin := ctx()
		defer fin()
		return "", ponerImagen(c, b)
	})
}

// conFotograma hace `f`, fuera de la interfaz, con lo que se está viendo en PNG y un nombre
// de fichero con su minuto, y dice cómo ha ido.
func (a *App) conFotograma(hecho string, f func(png []byte, nombre string) (detalle string, err error)) {
	r := a.deVer()
	if r == nil {
		return
	}
	img, en := r.UltimoFotograma()
	if img == nil {
		a.avisar(ui.AvisoPeligro, a.v.Traduce("player.frameError"))
		return
	}
	nombre := nombreDescarga(a.ver.video.Title+" "+strings.ReplaceAll(Duracion(en), ":", "."), ".png")
	a.lanzar(func() {
		var b bytes.Buffer
		err := png.Encode(&b, img)
		var detalle string
		if err == nil {
			detalle, err = f(b.Bytes(), nombre)
		}
		a.enLaInterfaz(func() {
			if err != nil {
				a.avisar(ui.AvisoPeligro, a.v.Traduce("player.frameError"))
				return
			}
			a.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, a.v.Traduce(hecho), detalle))
		})
	})
}

// ---- Temporizador ----

// ponerApagado lo pone a esos minutos, al acabar el vídeo o (0, false) lo quita.
func (a *App) ponerApagado(minutos int, final bool) {
	a.quitarApagado()
	a.apagado = apagado{minutos: minutos, final: final}
	texto := a.v.Traduce("player.timerOff")
	switch {
	case final:
		texto = a.v.Traduce("player.timerEnd")
	case minutos > 0:
		texto = a.textoMinutos(minutos)
		a.apagado.reloj = time.AfterFunc(time.Duration(minutos)*time.Minute, func() { a.enLaInterfaz(a.apagar) })
	}
	a.decir(a.v.Traduce("player.timer") + ": " + texto)
	a.marcarMas()
}

func (a *App) quitarApagado() {
	if a.apagado.reloj != nil {
		a.apagado.reloj.Stop()
	}
	a.apagado = apagado{}
}

// apagar es la hora: se para lo que suene, aquí o en la ventana, y no empieza otro.
func (a *App) apagar() {
	a.quitarApagado()
	a.cancelarSiguiente()
	if a.reproductor != nil {
		a.reproductor.Pausar()
	}
	if a.pip != nil {
		a.pip.r.Pausar()
	}
	a.decir(a.v.Traduce("player.timerDone"))
	a.marcarMas()
}

// esDeVer dice si es el vídeo de la página de ver, suene en ella o en la ventana. El de
// Gestionar usa el mismo reproductor, y allí no hay tramo, ni lista, ni repetir.
func (a *App) esDeVer(r *video.Reproductor) bool { return a.ruta != RutaGestionar && r == a.deVer() }

// alTerminar decide qué pasa cuando el vídeo llega al final; true si vuelve a sonar.
func (a *App) alTerminar(r *video.Reproductor) bool {
	if a.apagado.final {
		// Lo que se pidió al dormirse manda sobre repetir y sobre la lista.
		a.apagar()
		return false
	}
	desde := time.Duration(-1)
	if t := a.ver.tramo; t.HayB {
		desde = t.A
	} else if a.ver.repetir {
		desde = 0
	}
	if desde >= 0 {
		r.Buscar(desde)
		r.Reproducir()
		return true
	}
	if a.ruta == RutaVer {
		a.alAcabar()
	}
	return false
}

// ---- Modo cine ----

// conCine dice si se ofrece: en el teléfono el vídeo ya va de borde a borde.
func (a *App) conCine() bool { return !a.Movil && a.v.Ventana >= ui.CorteLG }

func (a *App) alternarCine() {
	if !a.conCine() || a.visor == nil || a.visor.Directo || a.visor.Mando == nil {
		return
	}
	a.cine = !a.cine
	a.scroll.Offset = fyne.NewPos(0, 0)
	a.pintar()
}

// ajustarCine pone en el visor si hay modo cine y si está puesto; dice si lo está.
func (a *App) ajustarCine() bool {
	x := a.visor
	hay := a.conCine() && x.Mando != nil && !x.Directo
	si := hay && a.cine
	if hay != (x.AlCine != nil) || si != x.Cine {
		x.Cine, x.AlCine = si, nil
		if hay {
			x.AlCine = a.alternarCine
		}
		x.Rehacer()
	}
	return si
}

// ---- Teclas de letra ----

// runa recibe lo escrito sin nada enfocado, así que nunca mientras se escribe un
// comentario o una nota: «?» la hoja, «,» y «.» el fotograma, «<» y «>» la velocidad. Son
// runas y no teclas porque dónde está cada una depende del teclado.
func (a *App) runa(c rune) {
	if a.ruta != RutaVer || a.tapado() {
		return
	}
	a.despertarMandos()
	switch c {
	case '?':
		a.verAtajos()
	case ',':
		a.pasoFotograma(-1)
	case '.':
		a.pasoFotograma(1)
	case '<':
		a.pasoVelocidad(-1)
	case '>':
		a.pasoVelocidad(1)
	}
}

// pasoFotograma va al de al lado, solo en pausa: con el vídeo en marcha no se vería.
func (a *App) pasoFotograma(sentido int) {
	if r := a.deVer(); r != nil && r.Pausado() && a.visor != nil {
		r.Paso(sentido)
		a.visor.Avanzar()
	}
}

func (a *App) pasoVelocidad(sentido int) {
	r := a.deVer()
	if r == nil {
		return
	}
	for i, v := range video.Velocidades {
		if j := i + sentido; v == r.Velocidad() && j >= 0 && j < len(video.Velocidades) {
			a.elegirVelocidad(video.Velocidades[j])
			a.decir(a.v.Traduce("player.speed") + ": " + a.velocidadX(video.Velocidades[j]))
			return
		}
	}
}

// GruposDeAtajos son los de esta pantalla para la hoja «?» (lib/atajos.ts); nil fuera de
// la página de un vídeo, que es donde funcionan.
func (a *App) GruposDeAtajos() []ui.GrupoDeAtajos {
	if a.ruta != RutaVer {
		return nil
	}
	t := a.v.Traduce
	saltar := func(s int) string { return t("shortcuts.seek", i18n.Vars{"count": s}) }
	fila := func(descripcion string, teclas ...string) ui.AtajoDeTeclado {
		return ui.AtajoDeTeclado{Teclas: teclas, Descripcion: descripcion}
	}
	filas := []ui.AtajoDeTeclado{
		fila(t("shortcuts.playPause"), "K"),
		fila(saltar(5), "←", "→"),
		fila(saltar(10), "J", "L"),
		fila(t("shortcuts.percent"), "0", "9"),
		fila(t("shortcuts.frame"), ",", "."),
		fila(t("shortcuts.speed"), "<", ">"),
		fila(t("player.mute"), "M"),
		fila(t("player.fullscreen"), "F"),
	}
	if a.visor != nil && a.visor.AlPiP != nil {
		filas = append(filas, fila(t("player.pip"), "P"))
	}
	if a.conCine() {
		filas = append(filas, fila(t("player.cinema"), "T"))
	}
	grupos := []ui.GrupoDeAtajos{{Titulo: t("player.region"), Atajos: filas}}
	if !a.SinComentarios {
		grupos = append(grupos, ui.GrupoDeAtajos{Titulo: t("comments.title"), Atajos: []ui.AtajoDeTeclado{fila(t("comments.send"), "↵")}})
	}
	return grupos
}

// verAtajos abre la hoja. En la edición local no hay barra de la suite, y con ella no hay
// atajos de suite que enseñar.
func (a *App) verAtajos() {
	if a.w == nil {
		return
	}
	if a.HojaPropia {
		ui.MostrarHojaAtajos(a.w.Canvas(), a.v.Traduce("shell.shortcuts.title"), a.v.Traduce("ui.close"), a.GruposDeAtajos())
		return
	}
	ui.MostrarHojaAtajosDeSuite(a.w.Canvas(), a.v.T.Locale(), a.GruposDeAtajos())
}
