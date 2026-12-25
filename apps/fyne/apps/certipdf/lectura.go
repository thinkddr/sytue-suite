// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ortografia"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/voz"
)

// Los mandos de «Leer en voz alta»: pausar y seguir, la velocidad, la voz, y el visor en la
// página que se está oyendo. Es `lectura.tsx` de la web: se lee por frases, porque pausar es
// callar y seguir es repetir la frase, que es lo único que saben hacer todas las voces. En el
// idioma que declara el documento; si de ese no hay voz, con una de la interfaz, y se dice.

// frase es un trozo que se dice de una vez, y de qué página (1-based) es.
type frase struct {
	texto  string
	pagina int
}

// lectura es la que está en marcha; sin frases no hay ninguna.
type lectura struct {
	frases []frase
	cual   int
	pausa  bool
	callar func()
	// acabar avisa a quien la empezó de que ha terminado sola.
	acabar func()
	// turno cambia con cada frase que se manda decir: callar una también avisa de que ha
	// acabado, y esa no cuenta.
	turno int
	// rapidas son las frases seguidas que han acabado nada más empezar.
	rapidas int

	velocidad float64
	voz       string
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

// idiomasDeLectura son el que declara el documento, si declara uno, y el de la interfaz, si es
// otro.
func (p *Pantalla) idiomasDeLectura() []string {
	if p.Contenido != nil {
		if i := ortografia.Idiomas(p.Contenido.Huella.Idioma, p.Idioma); len(i) > 0 {
			return i
		}
	}
	return []string{p.Idioma}
}

func (l *lectura) enMarcha() bool { return len(l.frases) > 0 }

// ajustesDeVoz es lo que se guarda, con la forma de la web.
type ajustesDeVoz struct {
	Velocidad float64 `json:"velocidad"`
	Voz       string  `json:"voz"`
}

// hablarCon y vocesDelSistema son del sistema; las pruebas las cambian por unas que no
// suenan.
var (
	hablarCon       = voz.LeerCon
	vocesDelSistema = voz.Voces
)

// fraseImposible: ni la frase más corta se dice en menos. Una voz que acaba así tres veces
// seguidas no está hablando, y sin mirarlo se pasarían todas las páginas de golpe.
const fraseImposible = 40 * time.Millisecond

// leerPorFrases empieza a leer desde esa página (1-based) y devuelve con qué callarla.
func (p *Pantalla) leerPorFrases(paginas [][]Fragmento, desde int, acabar func()) (func(), error) {
	l := &p.lee
	p.callarLectura()
	var a ajustesDeVoz
	_ = json.Unmarshal([]byte(p.leerGuardado(claveVoz)), &a)
	l.velocidad, l.voz, l.acabar = 1, a.Voz, acabar
	if slices.Contains(velocidadesDeVoz, a.Velocidad) {
		l.velocidad = a.Velocidad
	}
	for i := max(desde-1, 0); i < len(paginas); i++ {
		for _, t := range frasesDe(TextoParaLeer(paginas[i])) {
			l.frases = append(l.frases, frase{texto: t, pagina: i + 1})
		}
	}
	if i := p.idiomasDeLectura(); !slices.Equal(i, l.idiomas) {
		l.quienLee = quienLee{idiomas: i}
	}
	if !l.conVoces && (l.voz != "" || len(l.idiomas) > 1) {
		// La voz recordada puede no estar ya en el equipo, y entonces no sonaría nada; y del
		// idioma del documento puede no haber ninguna.
		p.pedirVoces(func() {
			p.decirOParar()
			p.Recomponer()
		})
		return p.callarLectura, nil
	}
	if err := p.decir(); err != nil {
		p.callarLectura()
		return nil, err
	}
	p.pedirVoces(p.Recomponer)
	return p.callarLectura, nil
}

// pedirVoces pregunta al sistema qué voces hay, una vez, y luego sigue si se sigue leyendo.
func (p *Pantalla) pedirVoces(luego func()) {
	if p.lee.conVoces {
		luego()
		return
	}
	turno, sale := p.lee.turno, quienLee{idiomas: p.lee.idiomas, conVoces: true}
	go func() {
		// Sin ninguna de ninguno no se sabe qué hay, y lee la que ponga el sistema.
		for i, idioma := range sale.idiomas {
			if sale.voces = vocesDelSistema(idioma); len(sale.voces) > 0 {
				sale.falta = i > 0
				break
			}
		}
		fyne.Do(func() {
			if !slices.Equal(p.lee.idiomas, sale.idiomas) {
				return // ya se está leyendo otro documento
			}
			p.lee.quienLee = sale
			if p.lee.enMarcha() && (p.lee.callar != nil || p.lee.turno == turno) {
				luego()
			}
		})
	}()
}

// callarLectura la para del todo; las voces que hay se conservan.
func (p *Pantalla) callarLectura() {
	l := &p.lee
	if l.callar != nil {
		l.callar()
	}
	*l = lectura{turno: l.turno + 1, quienLee: l.quienLee}
}

// decir dice la frase que toca y, cuando acabe, la siguiente.
func (p *Pantalla) decir() error {
	l := &p.lee
	l.turno++
	turno, empezo, f := l.turno, time.Now(), l.frases[l.cual]
	nombre := l.voz
	if !slices.Contains(l.voces, nombre) {
		nombre = ""
	}
	fin := func() {
		tarda := time.Since(empezo)
		fyne.Do(func() {
			if p.lee.turno == turno && !p.lee.pausa {
				p.trasLaFrase(tarda)
			}
		})
	}
	var callar func()
	var err error
	if nombre == "" && l.velocidad == 1 {
		callar, err = hablar(f.texto, l.idioma(), fin)
	} else {
		callar, err = hablarCon(f.texto, l.idioma(), nombre, l.velocidad, fin)
	}
	if err != nil {
		return err
	}
	l.callar = callar
	return nil
}

// decirOParar es decir cuando ya no hay a quien devolverle el error: se dice y se para.
func (p *Pantalla) decirOParar() {
	if p.decir() == nil {
		return
	}
	p.Aviso, p.Error = p.t("pdf.speak.unsupported"), ""
	p.Callar()
}

// trasLaFrase pasa a la siguiente, y el visor con ella si es de otra página.
func (p *Pantalla) trasLaFrase(tarda time.Duration) {
	l := &p.lee
	l.rapidas++
	if tarda >= fraseImposible {
		l.rapidas = 0
	}
	if l.rapidas >= 3 {
		p.Aviso, p.Error = p.t("pdf.speak.unsupported"), ""
		p.Callar()
		return
	}
	l.cual++
	if l.cual >= len(l.frases) {
		acabar := l.acabar
		p.callarLectura()
		if acabar != nil {
			acabar()
		}
		return
	}
	if n := l.frases[l.cual].pagina; n != l.frases[l.cual-1].pagina {
		p.irSinApuntar(n)
	}
	p.decirOParar()
}

func (p *Pantalla) pausarLectura(pausa bool) {
	l := &p.lee
	if !l.enMarcha() || l.pausa == pausa {
		return
	}
	l.pausa = pausa
	if pausa {
		l.turno++
		if l.callar != nil {
			l.callar()
		}
	} else {
		p.decirOParar()
	}
	p.Recomponer()
}

// ajustarVoz cambia la velocidad o la voz, lo recuerda, y repite la frase a medias como se
// acaba de pedir.
func (p *Pantalla) ajustarVoz(velocidad float64, nombre string) {
	l := &p.lee
	l.velocidad, l.voz = velocidad, nombre
	p.guardarJSON(claveVoz, ajustesDeVoz{Velocidad: velocidad, Voz: nombre}, false)
	if l.enMarcha() && !l.pausa {
		if l.callar != nil {
			l.turno++
			l.callar()
		}
		p.decirOParar()
	}
	p.Recomponer()
}

// franjaLectura es qué se está leyendo y con qué se manda.
func (p *Pantalla) franjaLectura() fyne.CanvasObject {
	l := &p.lee
	if !l.enMarcha() {
		return nil
	}
	velocidades := make([]string, len(velocidadesDeVoz))
	for i, v := range velocidadesDeVoz {
		velocidades[i] = i18n.FormatNumber(i18n.Locale(p.Idioma), v) + "×"
	}
	mandos := []fyne.CanvasObject{selectorDeFranja(p.t("pdf.speak.speed"), velocidades,
		slices.Index(velocidadesDeVoz, l.velocidad), func(i int) { p.ajustarVoz(velocidadesDeVoz[i], l.voz) })}
	if len(l.voces) > 1 {
		nombres := append([]string{p.t("pdf.speak.voice.auto")}, l.voces...)
		mandos = append(mandos, selectorDeFranja(p.t("pdf.speak.voice"), nombres,
			slices.Index(l.voces, l.voz)+1, func(i int) {
				if i == 0 {
					p.ajustarVoz(l.velocidad, "")
				} else {
					p.ajustarVoz(l.velocidad, nombres[i])
				}
			}))
	}
	clave, alternar := "pdf.speak.reading", p.mandoDeFranja(iconos.Pausa, "slides.presenter.pause", func() { p.pausarLectura(true) })
	if l.pausa {
		clave, alternar = "pdf.speak.paused", p.mandoDeFranja(iconos.Reproducir, "slides.presenter.resume", func() { p.pausarLectura(false) })
	}
	mandos = append(mandos, p.barra.conPista(alternar),
		p.barra.conPista(p.mandoDeFranja(iconos.Cerrar, "pdf.speak.stop", p.Callar)))
	texto := p.t(clave)
	if l.falta {
		texto += ". " + p.tv("pdf.speak.noVoice", i18n.Vars{"language": nombreEnSuLengua(l.idiomas[0])})
	}
	return p.franjaDeMandos(texto, mandos...)
}

// anchoSelectorFranja es el `max-w-40`.
var anchoSelectorFranja = tema.Espacio(40)

// selectorDeFranja es el `<select>` pequeño de una franja o de la cinta: `rounded-md border
// px-2 py-1 text-xs`.
func selectorDeFranja(rotulo string, opciones []string, elegida int, f func(int)) fyne.CanvasObject {
	s := ui.NuevoSelector(opciones, f)
	s.Elegida, s.Rotulo = max(elegida, 0), rotulo
	campo := campoPanel(tema.Espacio(1))
	campo.Radio = tema.RadioMD
	s.Propio = &ui.SelectorPropio{Campo: campo, Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
	if s.MinSize().Width > anchoSelectorFranja {
		s.Ancho = anchoSelectorFranja
	}
	return s
}

// centradoEnAlto le da a su hijo un alto mínimo y lo centra en él; con `llena`, el alto
// entero es del hijo, para que se pulse en todo él.
type centradoEnAlto struct {
	alto  float32
	llena bool
}

func (c *centradoEnAlto) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width, max(m.Height, c.alto))
}

func (c *centradoEnAlto) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	m.Width = t.Width
	if c.llena {
		m.Height = t.Height
	}
	objs[0].Move(fyne.NewPos(0, (t.Height-m.Height)/2))
	objs[0].Resize(m)
}
