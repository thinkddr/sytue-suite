// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestLosApartadosSonLosDeLaWeb compara la tabla con `APARTADOS` de `Funciones.tsx`: dónde está
// cada uno y en qué orden.
func TestLosApartadosSonLosDeLaWeb(t *testing.T) {
	t.Parallel()
	fuente := webref.Read(t, "apps/frontend/packages/office/src/pdf/Funciones.tsx")
	_, fuente, _ = strings.Cut(fuente, "export const APARTADOS")
	fuente, _, _ = strings.Cut(fuente, "\n];")
	paneles := map[PanelActivo]string{
		PanelIndice: "indice", PanelAdjuntos: "adjuntos", PanelComentarios: "comentarios", PanelCampos: "campos",
		PanelFirmas: "firmas", PanelBuscar: "buscar",
	}
	suyos := regexp.MustCompile(`(?:dialogo|deVista|panel): '(\w+)'|'(pdf\.[\w.]+)'`).FindAllStringSubmatch(fuente, -1)
	web, nativos := make([]string, 0, len(suyos)), make([]string, 0, len(suyos))
	for _, m := range suyos {
		web = append(web, m[1]+m[2])
	}
	for _, a := range apartados {
		donde := nombreDialogo[a.dialogo]
		switch a.dialogo {
		case SinDialogo:
			donde = paneles[a.panel]
		case DialogoDividir:
			donde = "dividir"
		case DialogoRecomponer:
			donde = "recomponer"
		default:
		}
		nativos = append(append(nativos, donde), a.claves...)
	}
	if len(web) < 50 || !slices.Equal(web, nativos) {
		t.Errorf("aquí son\n  %v\ny en la web\n  %v", nativos, web)
	}
}

// conPaleta abre el documento con su paleta y devuelve cómo elegir una función por su nombre,
// dentro de un grupo si se dice.
func conPaleta(t *testing.T, datos []byte) (p *Pantalla, w fyne.Window, elegir func(grupo, rotulo string)) {
	t.Helper()
	p, _, w = abrirDeVerdad(t, datos)
	fyne.DoAndWait(func() { p.PaletaPropia(traductorDePaleta(t), w.Canvas()) })
	return p, w, func(grupo, rotulo string) {
		t.Helper()
		fyne.DoAndWait(func() {
			p.paleta.Abrir()
			for _, c := range p.paleta.Capas()[0].Comandos {
				if c.Rotulo == rotulo && (grupo == "" || c.Grupo == grupo) {
					p.paleta.Elegir(ui.OpcionDePaleta{Comando: &c})
					return
				}
			}
			p.paleta.Cerrar()
			t.Errorf("no está «%s» en «%s»", rotulo, grupo)
		})
	}
}

func traductorDePaleta(t *testing.T) *i18n.Translator {
	t.Helper()
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// conTodo es un documento con lo que hace falta para que cada panel lo enseñe todo.
func conTodo(t *testing.T) []byte {
	return conCamposDeDatos(t, anotado(
		t, conDestinosLlanos(tresDestinos),
		[]motor.Anotacion{{Tipo: motor.AnotNota, Pagina: 0, Rect: [4]float64{300, 300, 320, 320}, Texto: "Una nota"}},
		[]motor.Marcador{{Titulo: "Inicio", Pagina: 0}},
	), "Ana")
}

// Cada apartado queda a la vista y con el foco, en su diálogo o en su panel.
func TestCadaApartadoQuedaDelante(t *testing.T) {
	vistos := map[string]bool{}
	mirar := func(datos []byte, cuales func(apartado) bool) {
		p, w, elegir := conPaleta(t, datos)
		antes := p.Contenido
		for _, a := range apartados {
			if !cuales(a) {
				continue
			}
			for _, clave := range a.claves {
				elegir(p.t(a.titulo(p.Contenido)), p.t(clave))
				fyne.DoAndWait(func() {
					raiz, desplaza := p.panel.raiz, p.panel.desplazador
					if a.dialogo != SinDialogo {
						if p.dialogo == nil {
							t.Errorf("%s: no se abre el diálogo", clave)
							return
						}
						raiz, desplaza = p.dialogo.cuerpo, p.dialogo.dlg.Desplazador()
					}
					vistos[clave] = delante(t, w, p.t(clave), raiz, desplaza) || vistos[clave]
					switch a.dialogo {
					case DialogoOrganizar, DialogoDividir, DialogoRecomponer:
						sitio, _ := porSuNombre(raiz, p.t(clave))
						if o, ok := sitio.(*Accion); ok && o.Fondo != "selected" {
							t.Errorf("%s: no queda elegida", clave)
						}
					default:
					}
					if p.dialogo != nil {
						p.dialogo.cerrar()
					}
					// Buscar una función no es mandar hacerla.
					if p.Contenido != antes || p.Trabajando || w.Canvas().Overlays().Top() != nil {
						t.Errorf("%s: se ha pulsado", clave)
					}
				})
			}
		}
	}
	mirar(conTodo(t), func(a apartado) bool { return a.panel != PanelFirmas })
	mirar(conArticulos(), func(a apartado) bool { return a.panel == PanelIndice })
	mirar(firmado(t), func(a apartado) bool { return a.panel == PanelFirmas })
	var faltan []string
	for _, a := range apartados {
		for _, clave := range a.claves {
			if !vistos[clave] {
				faltan = append(faltan, clave)
			}
		}
	}
	// El reconocimiento es del servicio, y lo encontrado se marca después de buscarlo.
	if quiero := []string{"pdf.tools.ocr", "pdf.markSearch.title"}; !slices.Equal(faltan, quiero) {
		t.Errorf("no están %v, y no solo %v", faltan, quiero)
	}
}

func delante(t *testing.T, w fyne.Window, nombre string, raiz *fyne.Container, desplaza *container.Scroll) bool {
	t.Helper()
	sitio, foco := porSuNombre(raiz, nombre)
	if sitio == nil {
		return false
	}
	switch x := sitio.(type) {
	case *ui.Selector:
		if x.Opciones[x.Elegida] != nombre {
			t.Errorf("%s: queda elegido «%s»", nombre, x.Opciones[x.Elegida])
		}
	case *detalles:
		if !x.abierto {
			t.Errorf("%s: queda plegado", nombre)
		}
	}
	if foco == nil || w.Canvas().Focused() != foco {
		t.Errorf("%s: el foco está en %T y no en %T", nombre, w.Canvas().Focused(), foco)
	}
	if y := absoluta(sitio).Y - absoluta(desplaza).Y; y < -0.5 || y+sitio.Size().Height > desplaza.Size().Height+0.5 {
		t.Errorf("%s: queda en %v, fuera de lo que se ve (%v)", nombre, y, desplaza.Size().Height)
	}
	return true
}

// Todo lo que se puede pulsar en la cinta se encuentra por su nombre.
func TestTodoLoDeLaCintaEstaEnLaPaleta(t *testing.T) {
	p, w, _ := conPaleta(t, conTodo(t))
	fyne.DoAndWait(func() {
		w.Resize(fyne.NewSize(3000, 900))
		suyos := map[string]bool{}
		for _, c := range p.funciones() {
			suyos[c.Rotulo] = true
		}
		trazo := p.t("pdf.ribbon.group.stroke")
		var cuantos int
		for q := PestInicio; q <= PestVer; q++ {
			p.barra.Elegir(q)
			mirar := func(nombre string) {
				cuantos++
				if !suyos[nombre] {
					t.Errorf("«%s», en la pestaña %d, no se encuentra", nombre, q)
				}
			}
			for _, g := range p.barra.grupos {
				if g.Rotulo == trazo {
					continue // cómo se dibuja se ve y se toca
				}
				for _, o := range g.Controles {
					todos(o, func(o fyne.CanvasObject) {
						switch x := o.(type) {
						case *Accion:
							if !x.Inerte && !x.Despliega && x != p.barra.porciento { // lo que da a elegir se encuentra aparte
								mirar(x.Texto)
							}
						case *ui.BotonIcono:
							if !x.Inerte {
								mirar(x.Rotulo)
							}
						case *ui.Selector:
							for _, o := range x.Opciones {
								mirar(o)
							}
						}
					})
				}
			}
		}
		if cuantos < 80 {
			t.Errorf("la cinta solo tiene %d botones", cuantos)
		}
	})
}

// Elegir una función hace lo de su botón, con la paleta ya cerrada.
func TestElegirUnaFuncionEsPulsarSuBoton(t *testing.T) {
	p, _, elegir := conPaleta(t, paginasDeTexto(3, "Una línea"))
	activa := p.barra.activa
	elegir("", p.t("pdf.tool.highlight"))
	fyne.DoAndWait(func() {
		if p.barra.Herramienta != Resaltar || p.paleta.Abierta() {
			t.Errorf("herramienta %v, paleta abierta %v", p.barra.Herramienta, p.paleta.Abierta())
		}
		if p.barra.activa != activa {
			t.Error("buscar cambia la pestaña de la cinta")
		}
	})
	elegir("", p.t("pdf.menu.protect"))
	fyne.DoAndWait(func() {
		if p.dialogo == nil || p.dialogo.dlg.Titulo != p.t("pdf.dialog.proteger.title") {
			t.Error("«Proteger» no abre su diálogo")
			return
		}
		p.dialogo.cerrar()
	})
	elegir("", p.t("pdf.view.paper.night"))
	if p.papel != papelNoche {
		t.Errorf("de una lista de la cinta elige la opción %d", p.papel)
	}
	for range 2 { // la segunda ya está desplegado, y así se queda
		censurar := p.t("pdf.redactSearch.title")
		elegir("", censurar)
		fyne.DoAndWait(func() {
			sitio, _ := porSuNombre(p.panel.raiz, censurar)
			if d, ok := sitio.(*detalles); !ok || !d.abierto {
				t.Errorf("«%s» queda plegado", censurar)
			}
		})
	}
	elegir(p.t("pdf.panel.title"), p.t("pdf.panel.comments"))
	fyne.DoAndWait(func() {
		if p.panel.Abierto() != PanelComentarios {
			t.Errorf("está abierto el panel %v", p.panel.Abierto())
		}
	})
}

// Lo que el autor no deja se encuentra y se dice por qué no; lo que ahora no hace nada, no.
func TestLoQueNoSePuedeSeDicePorQue(t *testing.T) {
	p, _, elegir := conPaleta(t, paginasDeTexto(3, "Una línea"))
	hay := func(rotulo string) (esta bool) {
		fyne.DoAndWait(func() {
			for _, c := range p.funciones() {
				esta = esta || c.Rotulo == rotulo
			}
		})
		return esta
	}
	fyne.DoAndWait(func() {
		p.Contenido.Permisos = Permisos{SoloConClaveDeDueno: true}
		p.Recomponer()
	})
	elegir("", p.t("pdf.menu.print"))
	if quiero := p.t("pdf.blocked.print"); p.Aviso != quiero {
		t.Errorf("dice %q y no %q", p.Aviso, quiero)
	}
	elegir("", p.t("pdf.tools.images"))
	if quiero := p.t("pdf.blocked.copy"); p.Aviso != quiero || p.dialogo != nil {
		t.Errorf("sacar las páginas en imágenes: dice %q y no %q", p.Aviso, quiero)
	}
	comprimir, dividir := p.t("pdf.tools.compress"), p.t("pdf.split.blank")
	if !hay(comprimir) || !hay(dividir) {
		t.Error("no se ofrecen los apartados de los diálogos")
	}
	fyne.DoAndWait(func() { p.Trabajando = true; p.Recomponer() })
	if hay(comprimir) || hay(dividir) || hay(p.t("pdf.press")) {
		t.Error("mientras se guarda se ofrece abrir un diálogo")
	}
	if !hay(p.t("pdf.panel.comments")) || !hay(p.t("pdf.redactSearch.title")) {
		t.Error("mientras se guarda no se ofrecen los paneles")
	}
	fyne.DoAndWait(func() { p.Trabajando = false; p.Recomponer() })
	if hay(p.t("pdf.page.prev")) || !hay(p.t("pdf.page.next")) {
		t.Error("en la primera página se ofrece ir a la anterior")
	}
	fyne.DoAndWait(func() {
		p.comparada = &vistaComparada{}
		if n := len(p.funciones()); n != 0 {
			t.Errorf("comparando ofrece %d, que son de lo que hay debajo", n)
		}
		p.comparada = nil
		p.Contenido = nil
		if n := len(p.funciones()); n != 0 {
			t.Errorf("sin documento ofrece %d", n)
		}
	})
}

// Alt+Q y Ctrl+K la abren, salvo con algo delante, y soltarla se lleva el botón y sus funciones.
func TestLosAtajosDeLaPaletaDeFunciones(t *testing.T) {
	defer func(antes bool) { enMac = antes }(enMac)
	enMac = false // en macOS Alt+Q escribe «œ» y no es atajo
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "Una línea"))
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	fyne.DoAndWait(func() {
		p.PaletaPropia(traductorDePaleta(t), c)
		p.Atajos(c)
	})
	atajo := func(k fyne.KeyName, m fyne.KeyModifier) func() {
		s := &desktop.CustomShortcut{KeyName: k, Modifier: m}
		return func() { c.atajos[s.ShortcutName()](s) }
	}
	altQ, ctrlK := atajo(fyne.KeyQ, fyne.KeyModifierAlt), atajo(fyne.KeyK, fyne.KeyModifierShortcutDefault)
	boton := func() (b *ui.BotonIcono) {
		todos(p.Objeto(), func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.BotonIcono); ok && x.Rotulo == p.t("pdf.functions.search") {
				b = x
			}
		})
		return b
	}
	fyne.DoAndWait(func() {
		pa := p.paleta
		for i, f := range []func(){altQ, ctrlK, boton().AlPulsar} {
			f()
			if !pa.Abierta() || len(pa.Capas()) != 1 || len(pa.Capas()[0].Comandos) < 100 {
				t.Errorf("%d: abierta %v, %d capas", i, pa.Abierta(), len(pa.Capas()))
			}
			pa.Cerrar()
		}
		if e, ok := pa.Campo().(*ui.Entrada); !ok || e.Rotulo != p.t("pdf.functions.search") {
			t.Error("el campo no dice que se buscan funciones")
		}
		p.abrirDialogo(DialogoProteger)
		altQ()
		if pa.Abierta() {
			t.Error("Alt+Q la abre encima de un diálogo")
		}
		if len(p.funciones()) != 0 {
			t.Error("con un diálogo delante se ofrece abrir otro")
		}
		p.dialogo.cerrar()
		p.SoltarPaleta()
		p.Recomponer()
		altQ()
		if pa.Abierta() || len(pa.Capas()) != 0 || boton() != nil {
			t.Errorf("suelta: abierta %v, %d capas, botón %v", pa.Abierta(), len(pa.Capas()), boton() != nil)
		}
		ctrlK()
		if len(pa.Capas()) != 0 {
			t.Error("suelta, al abrirla vuelven sus funciones")
		}
	})
}

// Rehacer un diálogo o el panel, por algo que llega tarde, no le quita el foco a su botón.
func TestRehacerNoQuitaElFoco(t *testing.T) {
	p, w, elegir := conPaleta(t, conTodo(t))
	mirar := func(nombre string, raiz *fyne.Container, rehacer func()) {
		t.Helper()
		fyne.DoAndWait(func() {
			antes := w.Canvas().Focused()
			rehacer()
			_, foco := porSuNombre(raiz, nombre)
			if ahora := w.Canvas().Focused(); ahora == nil || ahora == antes || ahora != foco {
				t.Errorf("%s: el foco está en %T, y es el de antes: %v", nombre, ahora, ahora == antes)
			}
		})
	}
	nombre := p.t("pdf.op.rotar")
	elegir("", nombre)
	fyne.DoAndWait(func() { p.dialogo.espera = nil })
	mirar(nombre, p.dialogo.cuerpo, p.dialogo.rehacer)
	fyne.DoAndWait(p.dialogo.cerrar)
	nombre = p.t("pdf.comments.export")
	elegir("", nombre)
	mirar(nombre, p.panel.raiz, p.panel.rehacerConservando)
}

// motorSinPrisa no dice qué hay que reconocer hasta que le dejan.
type motorSinPrisa struct{ ya chan struct{} }

func (m motorSinPrisa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/api/v1/pdf/content":
		_, _ = io.WriteString(w, `{"paginas":[{"numero":1,"ancho":100,"alto":140,"caja":[0,0,100,140]}],"total":1}`)
	case r.URL.Path == "/api/v1/pdf/ocr" && r.FormValue("op") == "estado":
		<-m.ya
		_, _ = io.WriteString(w, `{"disponible":true,"paginas_sin_texto":[0],"total":1,"idiomas":["spa","eng"]}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// Lo que el diálogo aún no tiene se espera, pero sin quitarle el foco a quien ya hace otra cosa.
func TestLoQueAunNoEstaSeEspera(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		antes  func(a *dialogoAbierto)
		llega  bool
	}{
		{"quieto", func(*dialogoAbierto) {}, true},
		{"en otro campo", func(a *dialogoAbierto) {
			_, foco := porSuNombre(a.cuerpo, a.t("pdf.tools.size"))
			fyne.CurrentApp().Driver().CanvasForObject(a.p.raiz).Focus(foco)
		}, false},
		{"escribiendo", func(a *dialogoAbierto) { a.enfocado().TypedRune('7') }, false},
		{"ha bajado", func(a *dialogoAbierto) { a.dlg.Desplazador().ScrollToOffset(fyne.NewPos(0, 40)) }, false},
		{"tarde", func(a *dialogoAbierto) { a.espera.hasta = time.Now() }, false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			m := motorSinPrisa{make(chan struct{})}
			p, _, _ := dialogoConMotor(t, m, SinDialogo)
			sitio := func() (x fyne.CanvasObject) {
				x, _ = porSuNombre(p.dialogo.cuerpo, p.t("pdf.tools.ocr"))
				return x
			}
			fyne.DoAndWait(func() {
				p.verApartado(apartado{dialogo: DialogoHerramientas}, p.t("pdf.tools.ocr"))
				if sitio() != nil {
					t.Error("ya está antes de que conteste")
				}
				caso.antes(p.dialogo)
			})
			close(m.ya)
			hasta(t, func() bool { return sitio() != nil })
			fyne.DoAndWait(func() {
				_, foco := porSuNombre(p.dialogo.cuerpo, p.t("pdf.tools.ocr"))
				if got := p.dialogo.enfocado() == foco; got != caso.llega {
					t.Errorf("lleva el foco allí: %v; está en %T", got, p.dialogo.enfocado())
				}
			})
		})
	}
}
