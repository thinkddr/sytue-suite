// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"errors"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/lectura"
	"git.sytue.eu/sytue/one/apps/fyne/ortografia"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Leer en voz alta» en el visor, que va con la voz: los mandos y las frases son de `lectura`.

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

// leer es «Leer en voz alta» (`leerEnVozAlta` de la web): desde la página que se mira
// hasta el final —empezar por la 1 obligaría a escuchar lo ya leído—. Pulsado otra vez,
// calla. Sin voz en el sistema lo DICE (`pdf.speak.unsupported`), y un escaneo sin OCR,
// que no hay texto (`pdf.speak.noText`): callarse se leería como que el botón está roto.
func (p *Pantalla) leer() {
	if p.barra.Leyendo {
		p.Callar()
		return
	}
	p.barra.Leyendo = true
	p.Recomponer()
	desde := p.PaginaActual
	p.cargarTexto(func(paginas [][]Fragmento) {
		if !p.barra.Leyendo {
			return // se paró mientras llegaba el texto
		}
		textos := make([]string, len(paginas))
		for i, frags := range paginas {
			textos[i] = TextoParaLeer(frags)
		}
		l := &p.lee
		l.AlDecir = func(x lectura.Trozo, nueva bool) {
			if n := x.Unidad + 1; nueva && n != p.PaginaActual {
				p.irSinApuntar(n)
			}
		}
		l.AlCambiar, l.AlAcabar, l.NombreDe = p.Recomponer, p.lecturaAcabada, nombreEnSuLengua
		l.AlAjustar = func(a lectura.Ajustes) { p.guardarJSON(claveVoz, a, false) }
		var a lectura.Ajustes
		_ = json.Unmarshal([]byte(p.leerGuardado(claveVoz)), &a)
		if err := l.Empezar(textos, desde-1, 0, p.idiomasDeLectura(), a); err != nil {
			p.lecturaAcabada(err)
		}
	})
}

// lecturaAcabada: ha terminado sola, y si es por algo se dice.
func (p *Pantalla) lecturaAcabada(err error) {
	p.barra.Leyendo = false
	switch {
	case errors.Is(err, lectura.ErrSinTexto):
		p.Aviso, p.Error = p.t("pdf.speak.noText"), ""
	case err != nil:
		p.Aviso, p.Error = p.t("pdf.speak.unsupported"), ""
	}
	p.Recomponer()
}

// Callar para la lectura en voz alta, si la hay. Al cambiar de documento o cerrar la
// ventana TIENE que callarse: la voz del sistema seguiría leyendo sobre otra cosa.
func (p *Pantalla) Callar() {
	p.apuntarSitio()
	p.lee.Callar()
	p.barra.Leyendo = false
	p.Recomponer()
}

// franjaLectura es qué se está leyendo y con qué se manda.
func (p *Pantalla) franjaLectura() fyne.CanvasObject {
	if !p.lee.EnMarcha() {
		return nil
	}
	texto, mandos := p.lee.Mandos(func(clave string, v i18n.Vars) string { return p.tv(clave, v) }, p.Idioma, false,
		func(i iconos.Icono, clave string, f func()) fyne.CanvasObject {
			return p.barra.conPista(p.mandoDeFranja(i, clave, f))
		}, p.Callar)
	return p.franjaDeMandos(texto, mandos...)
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
