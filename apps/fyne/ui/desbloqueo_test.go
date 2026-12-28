// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"os"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

const textoLargoDesbloqueo = "Los datos cifrados de esta app se cerraron con una clave de desbloqueo de Sytue ID distinta de la de este dispositivo. " +
	"Vuelve a entrar en Sytue ID para traer aquí la clave actual. Si la clave anterior se perdió, puedes vaciar los datos cifrados de esta app y empezar de nuevo."

func muestrasDesbloqueo() map[string]*Desbloqueo {
	abre := NuevoDesbloqueo(DesbloqueoAbriendo, "Desbloqueando tus datos cifrados…", "Se descifran en este dispositivo. Suele tardar unos segundos.")
	navega := NuevoDesbloqueo(DesbloqueoNavegador, "Termina en el navegador", "Identifícate en Sytue ID con tu contraseña o tu passkey. Al volver aquí, tus datos se abren solos.").
		Con(NuevoBoton("Cancelar", nil).Con(Secundario, TallaLG))
	entra := NuevoDesbloqueo(DesbloqueoLlave, "Desbloquea tus datos", "Tu inicio de sesión en Sytue ID desbloquea tus datos cifrados en este dispositivo. Vuelve a iniciar sesión para abrirlos aquí.").
		Con(NuevoBoton("Iniciar sesión en Sytue ID", nil).Con(Primario, TallaLG), NuevoBoton("Reintentar", nil).Con(Secundario, TallaLG))
	falla := NuevoDesbloqueo(DesbloqueoFallo, "Tus datos cifrados necesitan atención", textoLargoDesbloqueo).
		Con(NuevoBoton("Volver a entrar en Sytue ID", nil).Con(Primario, TallaLG), NuevoBoton("Reintentar", nil).Con(Secundario, TallaLG))
	falla.Codigo = "wrong_key · 409"
	falla.Discreta = NuevoBoton("Vaciar los datos cifrados", nil).Con(Fantasma, TallaSM)
	casilla := NuevaCasilla("Entiendo que se borrarán los datos cifrados con la clave perdida", nil)
	casilla.AnchoEtiqueta = AnchoDesbloqueo
	borra := NuevoDesbloqueo(DesbloqueoBorrado, "Vaciar los datos cifrados de esta app", textoLargoDesbloqueo).
		Con(NuevoBoton("Vaciar los datos cifrados", nil).Con(Peligro, TallaLG), NuevoBoton("Cancelar", nil).Con(Secundario, TallaLG))
	borra.Cuerpo = []fyne.CanvasObject{casilla}
	todas := map[string]*Desbloqueo{"abriendo": abre, "navegador": navega, "entrar": entra, "fallo": falla, "borrar": borra}
	for _, d := range todas {
		d.Marca, d.Nota = "Sytue Drive", "Solo se abren en tus dispositivos. Sytue no puede leerlos."
	}
	return todas
}

// TestCapturasDelDesbloqueo deja en SYTUE_CAPTURAS cada estado, en claro y oscuro, en una
// ventana y en un teléfono. No es un guardián, es la cámara.
func TestCapturasDelDesbloqueo(t *testing.T) {
	destino := os.Getenv("SYTUE_CAPTURAS")
	if destino == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Setenv("SYTUE_CAPTURA_DIALOGOS", destino)
	t.Cleanup(func() { tema.ElegirForma(""); tema.Elegir("") })
	tema.ElegirForma("carril")
	for _, tam := range []struct {
		nombre  string
		ventana fyne.Size
	}{{"1280", fyne.NewSize(1280, 800)}, {"390", fyne.NewSize(390, 844)}} {
		for _, tono := range []string{"claro", "oscuro"} {
			tema.Elegir(tono)
			for nombre, d := range muestrasDesbloqueo() {
				v := tema.De(0)
				w := test.NewTempWindow(t, container.NewStack(fcanvas.NewRectangle(tema.Color("bg", v)), d))
				w.SetPadded(false)
				w.Canvas().(interface{ SetScale(float32) }).SetScale(2)
				w.Resize(tam.ventana)
				guardarDialogoMovil(t, w.Canvas(), fmt.Sprintf("desbloqueo-%s-%s-%s", nombre, tam.nombre, tono))
			}
			d := muestrasDesbloqueo()["fallo"]
			d.Franja = true
			v := tema.De(0)
			w := test.NewTempWindow(t, container.NewStack(fcanvas.NewRectangle(tema.Color("bg", v)), container.NewBorder(d, nil, nil, nil)))
			w.SetPadded(false)
			w.Canvas().(interface{ SetScale(float32) }).SetScale(2)
			w.Resize(tam.ventana)
			guardarDialogoMovil(t, w.Canvas(), fmt.Sprintf("desbloqueo-franja-%s-%s", tam.nombre, tono))
		}
	}
}

// TestLaFranjaDelDesbloqueoRepintaSusBotones: los botones son los mismos de un estado a otro,
// con otra variante. La tarjeta los repintaba y la franja no.
func TestLaFranjaDelDesbloqueoRepintaSusBotones(t *testing.T) {
	b := NuevoBoton("Reintentar", nil).Con(Primario, TallaMD)
	d := muestrasDesbloqueo()["fallo"]
	d.Franja = true
	d.Con(b)
	w := test.NewTempWindow(t, d)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(900, 300))
	antes := w.Canvas().Capture()
	b.Variante = Secundario
	d.Refresh()
	con := w.Canvas().Capture()
	if reflect.DeepEqual(antes, con) {
		t.Error("el botón cambia de variante y la franja sigue pintando la de antes")
	}
	b.Refresh()
	if !reflect.DeepEqual(con, w.Canvas().Capture()) {
		t.Error("la franja no ha dejado el botón como es")
	}
}

// La tarjeta va centrada y cabe entera; lo escondido no ocupa; en un teléfono el contenido
// usa el ancho, sin salirse, y lo que no cabe de alto se desplaza en vez de agrandar la
// ventana.
func TestElDesbloqueoSeCentraYNoSeSale(t *testing.T) {
	for _, ancho := range []float32{1280, 390, 320} {
		for nombre, d := range muestrasDesbloqueo() {
			w := test.NewTempWindow(t, d)
			w.SetPadded(false)
			w.Resize(fyne.NewSize(ancho, 360))
			if m := d.MinSize(); m.Width > 320 || m.Height > 360 {
				t.Errorf("%s a %v: pide %v y agranda la ventana", nombre, ancho, m)
			}
			for _, o := range visibles(d.Cuerpo) {
				p := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
				if p.X < 0 || p.X+o.Size().Width > ancho+0.5 {
					t.Errorf("%s a %v: una casilla se sale: %v %v", nombre, ancho, p, o.Size())
				}
			}
			for _, o := range visibles(d.Acciones) {
				p := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
				if p.X < 0 || p.X+o.Size().Width > ancho+0.5 {
					t.Errorf("%s a %v: una acción se sale: %v %v", nombre, ancho, p, o.Size())
				}
				if centro := p.X + o.Size().Width/2; centro < ancho/2-1 || centro > ancho/2+1 {
					t.Errorf("%s a %v: la acción no está centrada: %v", nombre, ancho, centro)
				}
			}
		}
	}
	d := muestrasDesbloqueo()["entrar"]
	w := test.NewTempWindow(t, d)
	w.Resize(fyne.NewSize(1280, 800))
	antes := fyne.CurrentApp().Driver().AbsolutePositionForObject(d.Acciones[0]).Y
	d.Acciones[1].Hide()
	d.Refresh()
	if ahora := fyne.CurrentApp().Driver().AbsolutePositionForObject(d.Acciones[0]).Y; ahora <= antes {
		t.Errorf("el botón escondido sigue ocupando su sitio: %v y %v", antes, ahora)
	}
}

// Si abrir tarda, la explicación cambia sola, y al acabar no queda nada esperando.
func TestElDesbloqueoDiceQueEstaTardando(t *testing.T) {
	d := muestrasDesbloqueo()["abriendo"]
	d.Tarda = "Sigue trabajando."
	r := d.CreateRenderer().(*desbloqueoRenderer)
	if r.reloj == nil || r.explicacion() != d.Descripcion {
		t.Fatal("abriendo, no vigila lo que tarda")
	}
	r.tarde = true
	if r.explicacion() != d.Tarda {
		t.Fatal("no dice que está tardando")
	}
	d.Estado = DesbloqueoFallo
	r.Refresh()
	if r.reloj != nil || r.explicacion() != d.Descripcion {
		t.Fatal("fuera de abrir, sigue diciendo que tarda")
	}
}
