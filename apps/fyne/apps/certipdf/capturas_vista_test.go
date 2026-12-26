// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// TestCapturasDeLaVista deja en SYTUE_CAPTURAS lo de esta tanda —mandos, franjas y
// diálogos— en claro y en oscuro, a 1280 y a 390 con el dedo. Sin la variable no hace
// nada: no es un guardián, es la cámara.
func TestCapturasDeLaVista(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	antes, reloj := esperaAlEscribir, relojDeBajada
	esperaAlEscribir, relojDeBajada = 0, func(<-chan struct{}, func(float32)) {}
	defer func() { esperaAlEscribir, relojDeBajada = antes, reloj }()
	datos, err := os.ReadFile(filepath.Join("testdata", "paginas-variadas.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		for _, m := range []struct {
			nombre string
			tam    fyne.Size
			dedo   bool
		}{{"escritorio", fyne.NewSize(1280, 800), false}, {"telefono", fyne.NewSize(390, 844), true}} {
			restaurar := ui.TactilDePrueba(m.dedo)
			ponerVozDePrueba(t, "Mónica", "Jorge")
			p, _, w := abrirDeVerdad(t, datos, func(p *Pantalla) {
				p.Almacen, p.Autor = memoriaDePrueba{claveSellos: `["Recibido en ventanilla"]`}, "Ada Lovelace"
			})
			foto := func(nombre string) {
				w.Resize(m.tam.AddWidthHeight(0, 1))
				w.Resize(m.tam)
				f, err := os.Create(filepath.Join(dir, nombre+"-"+m.nombre+"-"+modo+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, w.Canvas().Capture()); err != nil {
					t.Error(err)
				}
				_ = f.Close()
			}
			// correr lleva la cinta hasta el final, que en el teléfono no cabe.
			correr := func(nombre string) {
				todos(w.Canvas().Content(), func(o fyne.CanvasObject) {
					if s, ok := o.(*ui.DesplazaLado); ok {
						s.Mostrar(s.AnchoContenido()-1, 1)
					}
				})
				foto(nombre)
			}
			pestana := func(x PestanaCinta) { p.barra.Elegir(x); p.Recomponer() }
			dialogo := func(nombre string, armar func(*dialogoAbierto) pintaDialogo) {
				p.dialogo.pintar = armar(p.dialogo)
				p.dialogo.rehacer()
				foto(nombre)
				p.dialogo.cerrar()
			}
			w.Resize(m.tam)

			pestana(PestVer)
			p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas, v.Cuadricula = true, true })
			p.ponerGuia(guia{pagina: 1, vertical: true, en: 85}, false)
			p.ponerGuia(guia{pagina: 1, en: 113}, true)
			p.bandas[0].Dragged(arrastre(p.origenDeHoja(p.hojas[0]).X+60, gruesoDeRegla+180, 0, 0))
			correr("ver-reglas")
			p.bandas[0].CancelarArrastre()
			p.guias = nil
			p.ponerMedidas(func(v *vistaDeReglas) { v.Reglas, v.Cuadricula = false, false })
			p.alternarLupa()
			p.lupa.mover(p.origenDeHoja(p.hojas[0]).AddXY(150, 140))
			hasta(t, func() bool { return p.lupa.nitida != nil })
			foto("ver-lupa")
			p.alternarLupa()
			p.IrA(4)
			p.ponerPapel(papelSepia)
			p.alternarBajada()
			foto("ver-bajada-sepia")
			correr("ver-lectura-fin")
			p.pararBajada()
			p.alternarLectura()
			foto("ver-modo-lectura")
			p.alternarLectura()
			p.ponerPapel(papelNoche)
			p.leer()
			hasta(t, func() bool { return p.lee.enMarcha() && p.lee.conVoces })
			foto("ver-lectura-noche")
			p.Callar()
			p.ponerPapel(papelBlanco)
			p.girarVista()
			foto("ver-girada")
			p.ponerGiro(0)

			pestana(PestAnotar)
			elegir(p, Rectangulo)
			p.barra.ponerTrazo(cambioDeTrazo{Relleno: new("#ffd54a"), Opacidad: new(60)})
			foto("anotar-trazo")
			correr("anotar-trazo-fin")
			p.elegirColor(p.t("pdf.color.other"), "#22c55e", func(string) {})
			foto("color")
			w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
			elegir(p, Mano)

			pestana(PestOrganizar)
			p.Aviso, p.vuelta = p.t("pdf.saved.annotated"), vuelta{dejada: 2, previa: 1, aviso: p.t("pdf.saved.annotated")}
			p.Recomponer()
			foto("organizar-deshacer")
			p.Aviso = ""
			p.Recomponer()
			p.dibujarElRecorte()
			foto("recorte-dibujando")
			p.dejarDeCortar()

			p.PanelAbierto = true
			p.panel.Abrir(PanelBuscar)
			p.Recomponer()
			p.panel.buscarP.campo.PonerTexto("de")
			hasta(t, func() bool { return !p.halla.buscando })
			foto("buscar")
			p.PanelAbierto = false
			p.Recomponer()
			foto("buscar-hoja")
			p.panel.Abrir(PanelPaginas)

			p.abrirDialogo(DialogoPaginas)
			o := nuevoOrganizador(p.dialogo)
			p.dialogo.pintar = o.vista
			p.dialogo.rehacer()
			hasta(t, func() bool { return !o.pidiendo })
			hasta(t, func() bool { return !o.pidiendo })
			o.elegidas = elegidas{2: true, 3: true}
			o.poner(girarCartas(o.cartas, elegidas{3: true}, 90))
			o.marcarHueco(4)
			foto("organizador")
			p.dialogo.cerrar()

			p.abrirDialogo(DialogoCapas)
			dialogo("capas", func(a *dialogoAbierto) pintaDialogo {
				k := nuevoDialogoCapas(a, "bates")
				k.desplegadas = true
				return k.vista
			})
			p.abrirDialogo(DialogoCapas)
			dialogo("capas-fichero", func(a *dialogoAbierto) pintaDialogo {
				k := nuevoDialogoCapas(a, "marca-agua")
				k.deFichero, k.desplegadas, k.fichero = true, true, ficheroElegido{nombre: "Membrete.pdf", datos: []byte("%PDF")}
				return k.vista
			})
			p.abrirDialogo(DialogoDividir)
			dialogo("dividir", func(a *dialogoAbierto) pintaDialogo {
				d := nuevoDialogoDividir(a)
				d.modo = "escritos"
				d.escritos.PonerTexto("1-2, 9")
				return d.vista
			})
			for i, r := range recomposiciones {
				p.abrirDialogo(DialogoRecomponer)
				dialogo("recomponer-"+r.op, func(a *dialogoAbierto) pintaDialogo {
					d := nuevoDialogoRecomponer(a)
					d.cual = i
					return d.vista
				})
			}
			p.montarDialogo(p.t("pdf.print.some"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoImprimir(a).vista })
			dialogo("imprimir", func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoImprimir(a).vista })
			for _, f := range formatosDeExportar[:2] {
				p.abrirDialogo(DialogoExportar)
				dialogo("exportar-"+string(f), func(a *dialogoAbierto) pintaDialogo {
					d := nuevoDialogoExportar(a)
					d.Formato = f
					return d.vista
				})
			}
			p.abrirDialogo(DialogoResumen)
			dialogo("resumen", func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoResumen(a).vista })
			p.abrirDialogo(DialogoRotulos)
			dialogo("rotulos", func(a *dialogoAbierto) pintaDialogo {
				d := nuevoDialogoRotulos(a)
				d.filas[0].estilo = "r"
				d.filas = append(d.filas, d.fila(motor.TramoDeRotulos{Desde: 3, Estilo: "D", Primero: 1}),
					d.fila(motor.TramoDeRotulos{Desde: 9, Prefijo: "Anexo"}))
				d.revisarFilas()
				return d.vista
			})
			p.pedirSello(func(selloPropio) {})
			dialogo("sello", func(a *dialogoAbierto) pintaDialogo {
				d := &dialogoSello{dialogoDePaginas: dialogoDePaginas{a: a}, ahora: time.Now(), con: selloPropio{Fecha: true, Hora: true, Nombre: true}}
				d.preparar()
				d.texto.PonerTexto("Recibido en ventanilla\n[N.º de entrada]")
				return d.vista
			})
			p.abrirDialogo(DialogoImagenes)
			dialogo("imagenes", func(a *dialogoAbierto) pintaDialogo {
				d := nuevoDialogoImagenes(a)
				d.turno = 1
				for range 5 {
					d.halladas = append(d.halladas, imagenHallada{mini: paginaDePrueba(0.3)})
				}
				return d.vista
			})
			p.abrirDialogo(DialogoHerramientas)
			foto("herramientas")
			p.dialogo.cerrar()

			p.presentar()
			x := p.presenta
			x.w.Resize(m.tam)
			hasta(t, func() bool { return x.dibujos[x.n] != nil })
			f, err := os.Create(filepath.Join(dir, "presentar-"+m.nombre+"-"+modo+".png"))
			if err != nil {
				t.Fatal(err)
			}
			_ = png.Encode(f, x.w.Canvas().Capture())
			_ = f.Close()
			x.salir()
			p.dejarDocumento()
			restaurar()
		}
	}
	tema.Elegir("")
}
