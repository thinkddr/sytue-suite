// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

func textosDelMenu(els []fyne.CanvasObject) []string {
	var out []string
	for _, o := range els {
		if e, es := o.(*ui.ElementoMenu); es {
			out = append(out, e.Texto)
		}
	}
	return out
}

// De lo que se escribe uno mismo no se ofrece «importante» ni «Limpiar».
//
// VISTO EN ROJO: salían las dos.
func TestLoPropioNiImportaNiSeLimpia(t *testing.T) {
	l, _ := lectorEnVentana(t, 1280)
	if n := len(l.elementosDeImportante()); n != 2 {
		t.Fatalf("de otro se ofrecen %d", n)
	}
	l.EsPropia = func(string) bool { return true }
	if els := textosDelMenu(l.elementosDeImportante()); len(els) != 0 {
		t.Errorf("de uno mismo se ofrece %q", els)
	}
}

// El tamaño del texto se elige con el menú abierto, y al llegar al tope se apaga.
//
// VISTO EN ROJO: cada paso cerraba el menú.
func TestElTamanoSeEligeSinCerrarElMenu(t *testing.T) {
	l, _ := lectorEnVentana(t, 1280)
	l.Tamano = TamanosTexto[len(TamanosTexto)-3]
	els := l.elementosDeLectura()
	i := slices.Index(textosDelMenu(els), l.T.T("reader.textLarger", nil))
	mas, menos := els[i].(*ui.ElementoMenu), els[i+1].(*ui.ElementoMenu)
	ancla := ui.NuevoBoton("x", nil)
	w := test.NewTempWindow(t, ancla)
	ui.NuevoMenu(els...).Mostrar(ancla)
	mas.Tapped(nil)
	if w.Canvas().Overlays().Top() == nil || mas.Inerte {
		t.Fatal("se ha cerrado, o se ha apagado antes del tope")
	}
	mas.Tapped(nil)
	if l.Tamano != TamanosTexto[len(TamanosTexto)-1] || !mas.Inerte || menos.Inerte {
		t.Errorf("tras dos pasos va a %v; más inerte: %v, menos inerte: %v", l.Tamano, mas.Inerte, menos.Inerte)
	}
}

// Los botones de la cabecera dicen su tecla, como los `title` de la web.
//
// VISTO EN ROJO: ninguno llevaba ayuda.
func TestLosBotonesDelLectorDicenSuTecla(t *testing.T) {
	l, r := lectorEnVentana(t, 1280)
	quiero := map[string]string{
		"reader.reply": "R", "reader.replyAll": "A", "reader.forward": "F",
		"action.archive": "E", "action.trash": "#", "reader.older": "J", "reader.newer": "K",
	}
	var botones []*ui.Boton
	var recorrer func([]fyne.CanvasObject)
	recorrer = func(objs []fyne.CanvasObject) {
		for _, o := range objs {
			switch x := o.(type) {
			case *ui.Boton:
				botones = append(botones, x)
			case *fyne.Container:
				recorrer(x.Objects)
			}
		}
	}
	recorrer([]fyne.CanvasObject{r.barra, r.nav})
	for clave, tecla := range quiero {
		rotulo := l.T.T(clave, nil)
		i := slices.IndexFunc(botones, func(b *ui.Boton) bool { return b.Rotulo == rotulo })
		if i < 0 {
			t.Errorf("no está «%s»", rotulo)
			continue
		}
		if b := botones[i]; b.Ayuda != rotulo+" ("+tecla+")" {
			t.Errorf("«%s» dice %q", rotulo, b.Ayuda)
		}
	}
}

// La cabecera de una tarjeta es un botón: se llega con el tabulador, Intro y Espacio la
// despliegan, y las letras siguen siendo los atajos del lector.
//
// VISTO EN ROJO: un hilo no se podía desplegar sin ratón.
func TestLaTarjetaSeDespliegaConElTeclado(t *testing.T) {
	l, r := lectorEnVentana(t, 1280)
	tj := r.todas[0]
	var f fyne.CanvasObject = tj
	enfocable, es := f.(fyne.Focusable)
	if !es {
		t.Fatal("la tarjeta no coge el foco")
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(l)
	c.Focus(enfocable)
	if !test.WidgetRenderer(tj).(*tarjetaRenderer).aro.Objetos()[0].Visible() {
		t.Error("con el foco no se ve el aro")
	}
	antes := tj.Expandida
	enfocable.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if tj.Expandida == antes {
		t.Error("Intro no la despliega ni la pliega")
	}
	enfocable.TypedRune(' ')
	if tj.Expandida != antes {
		t.Error("Espacio no la devuelve a como estaba")
	}
	var letra rune
	c.SetOnTypedRune(func(x rune) { letra = x })
	enfocable.TypedRune('e')
	if letra != 'e' {
		t.Error("con el foco en una tarjeta se pierden los atajos")
	}
}

// Abajo se dice a dónde va el enlace que hay bajo el puntero, con y sin formato.
//
// VISTO EN ROJO: «www.mibanco.es» podía llevar a cualquier sitio sin que se notara.
func TestSeVeADondeVaUnEnlace(t *testing.T) {
	l, r := lectorEnVentana(t, 1280)
	l.verDestino("https://ladrones.example/entrar")
	d := r.destinoEnlace
	if !d.texto.Visible() || d.texto.Text != "https://ladrones.example/entrar" {
		t.Fatalf("dice %q", d.texto.Text)
	}
	if fin := d.caja.Position().Y + d.caja.Size().Height; fin > l.Size().Height || fin < l.Size().Height-20 {
		t.Errorf("acaba en y = %v de %v", fin, l.Size().Height)
	}
	l.verDestino("")
	if d.texto.Visible() || d.caja.Visible() {
		t.Error("al salir del enlace sigue ahí")
	}

	tj, _ := conCuerpo(t, Cuerpo{Texto: "En https://example.org/a está.", TextoPropio: true})
	z := tj.zonas[0]
	tj.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: z.pos.AddXY(2, 2)}})
	if tj.L.destinoVisto != "https://example.org/a" {
		t.Errorf("en el texto, el puntero está sobre %q", tj.L.destinoVisto)
	}
	tj.MouseOut()
	if tj.L.destinoVisto != "" {
		t.Error("al salir de la tarjeta se queda puesto")
	}
}

// Si «Guardar en Drive» falla porque falta la clave de la bóveda, el aviso lleva el botón para
// ir a por ella; y vuelve si al final no se entra.
//
// VISTO EN ROJO: decía «vuelve a entrar» sin dar por dónde.
func TestGuardarSinClaveOfreceEntrar(t *testing.T) {
	b := buzonConAvisos(t, servicioConTodas())
	sinClave := errors.New("sin clave")
	b.ConDriveCifrado(func(context.Context) (*api.Drive, error) { return nil, sinClave },
		func(error) string { return claveDriveSinClave })
	entradas := 0
	b.Entrar = func(context.Context) error { entradas++; return errors.New("cancelado") }
	guardar := func() {
		b.P.Lector.AlGuardarEnDrive(MensajeDe(api.MailMessage{ID: "m1"}), AdjuntoVisible{Adjunto: eml.Adjunto{Nombre: "a.pdf"}})
	}
	guardar()
	av := b.P.Avisos.Avisos()
	if len(av) != 1 || av[0].AlPulsarAccion == nil || av[0].RotuloAccion != b.P.T.T("drive.signInAgain", nil) {
		t.Fatalf("avisos: %+v", av)
	}
	av[0].AlPulsarAccion()
	if av = b.P.Avisos.Avisos(); entradas != 1 || av[len(av)-1].AlPulsarAccion == nil {
		t.Errorf("entradas %d, avisos %d", entradas, len(av))
	}

	b.ConDriveCifrado(func(context.Context) (*api.Drive, error) { return nil, sinClave }, func(error) string { return "" })
	guardar()
	if av = b.P.Avisos.Avisos(); av[len(av)-1].AlPulsarAccion != nil {
		t.Error("por otro fallo no hay que volver a entrar")
	}
}
