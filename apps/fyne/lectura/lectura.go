// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package lectura es «Leer en voz alta» con sus mandos: pausar y seguir, saltar a lo de al lado, la
// velocidad y la voz. Lo usan CertiPDF, que lleva el visor a la página que se oye, y Docus, que marca
// la frase. Es `voz/lectura.tsx` de la web.
//
// Se lee por frases, porque pausar es callar y seguir es repetir la frase, que es lo único que saben
// hacer todas las voces. En el idioma que declara el documento; si de ese no hay voz, con una de la
// interfaz, y se dice.
package lectura

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/voz"
)

// HablarCon y Voces son del sistema; las pruebas las cambian por unas que no suenan.
var (
	HablarCon = voz.LeerCon
	Voces     = voz.Voces
)

var (
	// ErrSinTexto es que de ahí en adelante no hay nada que leer.
	ErrSinTexto = errors.New("lectura: no hay texto que leer")
	// ErrNoSuena es que la voz acaba nada más empezar: no está hablando.
	ErrNoSuena = errors.New("lectura: la voz no suena")
)

// Velocidades son las que se ofrecen; 1 es la de la voz.
var Velocidades = []float64{0.75, 1, 1.25, 1.5, 2}

// FraseImposible: ni la frase más corta se dice en menos. Una voz que acaba así tres veces seguidas no
// está hablando, y sin mirarlo se pasaría todo el documento de golpe.
var FraseImposible = 40 * time.Millisecond

// Trozo es lo que se dice de una vez: de qué texto —una página o un párrafo— y dónde está en él, en runas.
type Trozo struct {
	Texto                string
	Unidad, Desde, Hasta int
}

// \s en Go no son los espacios de Unicode, que sí lo son en la web.
var palabras = regexp.MustCompile(`[^\s\p{Z}\x{feff}]+`)

func finDeFrase(palabra string) bool {
	r, _ := utf8.DecodeLastRuneInString(palabra)
	return strings.ContainsRune(".!?…:;", r)
}

// Trozos parte un texto en lo que se dice de una vez: la voz de un sistema no sabe pararse a medias.
func Trozos(texto string) []Trozo {
	var out []Trozo
	var va Trozo
	runas, visto := 0, 0
	for _, m := range palabras.FindAllStringIndex(texto, -1) {
		palabra := texto[m[0]:m[1]]
		desde := runas + utf8.RuneCountInString(texto[visto:m[0]])
		runas, visto = desde+utf8.RuneCountInString(palabra), m[1]
		if va.Texto == "" {
			va = Trozo{Texto: palabra, Desde: desde}
		} else {
			va.Texto += " " + palabra
		}
		va.Hasta = runas
		if n := utf8.RuneCountInString(va.Texto); n >= 240 || n >= 80 && finDeFrase(palabra) {
			out, va = append(out, va), Trozo{}
		}
	}
	if va.Texto != "" {
		out = append(out, va)
	}
	return out
}

// Ajustes es lo que se guarda, con la forma de la web.
type Ajustes struct {
	Velocidad float64 `json:"velocidad"`
	Voz       string  `json:"voz"`
}

// Lectura es la que está en marcha. Vacía, no hay ninguna.
type Lectura struct {
	// AlDecir se llama con cada frase; `nueva`, que es la primera de su página o de su párrafo.
	AlDecir func(x Trozo, nueva bool)
	// AlCambiar es que los mandos ya no son los mismos.
	AlCambiar func()
	// AlAcabar avisa de que ha terminado sola: porque no queda nada (nil) o porque la voz no puede.
	AlAcabar func(err error)
	// NombreDe es cómo se llama un idioma en su lengua.
	NombreDe func(codigo string) string
	// AlAjustar es que se ha elegido otra velocidad u otra voz, para recordarlas.
	AlAjustar func(Ajustes)

	trozos []Trozo
	cual   int
	pausa  bool
	callar func()
	// turno cambia con cada frase que se manda decir: callar una también avisa de que ha acabado, y esa
	// no cuenta.
	turno int
	// rapidas son las frases seguidas que han acabado nada más empezar.
	rapidas int

	ajustes Ajustes
	quienLee
}

// quienLee es en qué idioma se lee y qué voces hay de él.
type quienLee struct {
	// idiomas son los que valen, el del documento delante; conVoces, que ya se sabe cuál.
	idiomas  []string
	conVoces bool
	voces    []string
	// falta es que del idioma del documento no hay ninguna.
	falta bool
}

func (q *quienLee) idioma() string {
	if q.falta {
		return q.idiomas[1]
	}
	return q.idiomas[0]
}

// EnMarcha dice si se está leyendo, o en pausa.
func (l *Lectura) EnMarcha() bool { return len(l.trozos) > 0 }

// EnPausa dice si se ha pausado.
func (l *Lectura) EnPausa() bool { return l.pausa }

// Quien son las voces que hay del idioma en que se lee, si ya se sabe, y si del idioma del documento no
// hay ninguna.
func (l *Lectura) Quien() (voces []string, falta, seSabe bool) { return l.voces, l.falta, l.conVoces }

// Empezar lee desde la frase de esa letra de `textos[desde]`. `idiomas` son el del documento, si dice
// uno, y el de la interfaz.
func (l *Lectura) Empezar(textos []string, desde, letra int, idiomas []string, a Ajustes) error {
	l.Callar()
	var trozos []Trozo
	for i, t := range textos {
		for _, x := range Trozos(t) {
			x.Unidad = i
			trozos = append(trozos, x)
		}
	}
	cual := slices.IndexFunc(trozos, func(x Trozo) bool { return x.Unidad > desde || x.Unidad == desde && x.Hasta > letra })
	if cual < 0 {
		return ErrSinTexto
	}
	if !slices.Contains(Velocidades, a.Velocidad) {
		a.Velocidad = 1
	}
	l.trozos, l.cual, l.ajustes = trozos, cual, a
	if !slices.Equal(idiomas, l.idiomas) {
		l.quienLee = quienLee{idiomas: idiomas}
	}
	if !l.conVoces && (a.Voz != "" || len(idiomas) > 1) {
		// La voz recordada puede no estar ya en el equipo, y entonces no sonaría nada; y del idioma del
		// documento puede no haber ninguna.
		l.pedirVoces(func() {
			l.decirOAcabar()
			l.cambiado()
		})
		return nil
	}
	if err := l.decir(); err != nil {
		l.Callar()
		return err
	}
	l.pedirVoces(l.cambiado)
	return nil
}

// pedirVoces pregunta al sistema qué voces hay, una vez, y luego sigue si se sigue leyendo.
func (l *Lectura) pedirVoces(luego func()) {
	if l.conVoces {
		luego()
		return
	}
	// Voces se lee antes de la gorutina: las pruebas lo sustituyen y lo restauran al salir
	// sin esperar a que vuelva la consulta del sistema.
	turno, voces, sale := l.turno, Voces, quienLee{idiomas: slices.Clone(l.idiomas), conVoces: true}
	go func() {
		// Sin ninguna de ninguno no se sabe qué hay, y lee la que ponga el sistema.
		for i, idioma := range sale.idiomas {
			if sale.voces = voces(idioma); len(sale.voces) > 0 {
				sale.falta = i > 0
				break
			}
		}
		fyne.Do(func() {
			if !slices.Equal(l.idiomas, sale.idiomas) {
				return // ya se está leyendo otro documento
			}
			l.quienLee = sale
			if l.EnMarcha() && (l.callar != nil || l.turno == turno) {
				luego()
			}
		})
	}()
}

// Callar la para del todo; las voces que hay se conservan.
func (l *Lectura) Callar() {
	l.turno++
	if l.callar != nil {
		l.callar()
	}
	l.trozos, l.cual, l.pausa, l.callar, l.rapidas = nil, 0, false, nil, 0
}

func (l *Lectura) cambiado() {
	if l.AlCambiar != nil {
		l.AlCambiar()
	}
}

func (l *Lectura) acabar(err error) {
	l.Callar()
	if l.AlAcabar != nil {
		l.AlAcabar(err)
	}
}

// decir dice la frase que toca y, cuando acabe, la siguiente.
func (l *Lectura) decir() error {
	l.turno++
	turno, empezo, x := l.turno, time.Now(), l.trozos[l.cual]
	if l.AlDecir != nil {
		l.AlDecir(x, l.cual == 0 || l.trozos[l.cual-1].Unidad != x.Unidad)
	}
	nombre := l.ajustes.Voz
	if !slices.Contains(l.voces, nombre) {
		nombre = ""
	}
	callar, err := HablarCon(x.Texto, l.idioma(), nombre, l.ajustes.Velocidad, func() {
		tarda := time.Since(empezo)
		fyne.Do(func() {
			if l.turno == turno && !l.pausa {
				l.trasElTrozo(tarda)
			}
		})
	})
	if err != nil {
		return err
	}
	l.callar = callar
	return nil
}

// decirOAcabar es decir cuando ya no hay a quien devolverle el error.
func (l *Lectura) decirOAcabar() {
	if err := l.decir(); err != nil {
		l.acabar(err)
	}
}

func (l *Lectura) trasElTrozo(tarda time.Duration) {
	l.rapidas++
	if tarda >= FraseImposible {
		l.rapidas = 0
	}
	if l.rapidas >= 3 {
		l.acabar(ErrNoSuena)
		return
	}
	if l.cual+1 >= len(l.trozos) {
		l.acabar(nil)
		return
	}
	l.cual++
	l.decirOAcabar()
}

// repetir vuelve a decir la frase que toca.
func (l *Lectura) repetir() {
	l.turno++
	if l.callar != nil {
		l.callar()
	}
	l.decirOAcabar()
}

// Pausar la calla o la sigue desde el principio de la frase.
func (l *Lectura) Pausar(pausa bool) {
	if !l.EnMarcha() || l.pausa == pausa {
		return
	}
	l.pausa = pausa
	if pausa {
		l.turno++
		if l.callar != nil {
			l.callar()
		}
	} else {
		l.decirOAcabar()
	}
	l.cambiado()
}

// Saltar va a la página o al párrafo de al lado; hacia atrás, primero al principio del que se lee.
func (l *Lectura) Saltar(paso int) {
	if !l.EnMarcha() {
		return
	}
	primero := func(u int) int { return slices.IndexFunc(l.trozos, func(x Trozo) bool { return x.Unidad == u }) }
	u := l.trozos[l.cual].Unidad
	i := primero(u)
	if paso > 0 {
		if i = slices.IndexFunc(l.trozos, func(x Trozo) bool { return x.Unidad > u }); i < 0 {
			l.acabar(nil)
			return
		}
	} else if i == l.cual && i > 0 {
		i = primero(l.trozos[i-1].Unidad)
	}
	l.cual, l.pausa = i, false
	l.repetir()
	l.cambiado()
}

// Ajustar cambia la velocidad o la voz, y repite la frase a medias como se acaba de pedir.
func (l *Lectura) Ajustar(a Ajustes) {
	l.ajustes = a
	if l.AlAjustar != nil {
		l.AlAjustar(a)
	}
	if l.EnMarcha() && !l.pausa {
		l.repetir()
	}
	l.cambiado()
}

// Mandos es lo que dice la franja y con qué se manda. `boton` hace los suyos, con la clave de su rótulo;
// `parar` es el de dejarlo. Con `saltos`, los del párrafo anterior y el siguiente.
func (l *Lectura) Mandos(t func(string, i18n.Vars) string, idioma string, saltos bool,
	boton func(iconos.Icono, string, func()) fyne.CanvasObject, parar func(),
) (texto string, mandos []fyne.CanvasObject) {
	velocidades := make([]string, len(Velocidades))
	for i, v := range Velocidades {
		velocidades[i] = i18n.FormatNumber(i18n.Locale(idioma), v) + "×"
	}
	a := l.ajustes
	mandos = append(mandos, ui.NuevoSelectorDeFranja(t("pdf.speak.speed", nil), velocidades,
		slices.Index(Velocidades, a.Velocidad), func(i int) { l.Ajustar(Ajustes{Velocidades[i], a.Voz}) }))
	if len(l.voces) > 1 {
		nombres := append([]string{t("pdf.speak.voice.auto", nil)}, l.voces...)
		mandos = append(mandos, ui.NuevoSelectorDeFranja(t("pdf.speak.voice", nil), nombres,
			slices.Index(l.voces, a.Voz)+1, func(i int) {
				if i == 0 {
					l.Ajustar(Ajustes{a.Velocidad, ""})
				} else {
					l.Ajustar(Ajustes{a.Velocidad, nombres[i]})
				}
			}))
	}
	clave, alternar := "pdf.speak.reading", boton(iconos.Pausa, "slides.presenter.pause", func() { l.Pausar(true) })
	if l.pausa {
		clave, alternar = "pdf.speak.paused", boton(iconos.Reproducir, "slides.presenter.resume", func() { l.Pausar(false) })
	}
	if saltos {
		mandos = append(mandos, boton(iconos.ChevronIzquierda, "speak.previous", func() { l.Saltar(-1) }), alternar,
			boton(iconos.ChevronDerecha, "speak.next", func() { l.Saltar(1) }))
	} else {
		mandos = append(mandos, alternar)
	}
	mandos = append(mandos, boton(iconos.Cerrar, "pdf.speak.stop", parar))
	texto = t(clave, nil)
	if l.falta {
		texto += ". " + t("pdf.speak.noVoice", i18n.Vars{"language": l.NombreDe(l.idiomas[0])})
	}
	return texto, mandos
}
