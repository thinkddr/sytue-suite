// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	temafyne "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// cajaSuelta es una `Caja` con cáscara, para poder pintarla sola. Sin cáscara no se
// pinta: el recorrido de Fyne solo desciende en `*fyne.Container` y en `fyne.Widget`.
type cajaSuelta struct {
	widget.BaseWidget
	c   *Caja
	tam fyne.Size
}

func nuevaCajaSuelta(c *Caja, tam fyne.Size) *cajaSuelta {
	o := &cajaSuelta{c: c, tam: tam}
	o.ExtendBaseWidget(o)
	o.Resize(tam)
	return o
}

func (o *cajaSuelta) CreateRenderer() fyne.WidgetRenderer { return &cajaSueltaR{o: o} }

type cajaSueltaR struct{ o *cajaSuelta }

func (r *cajaSueltaR) MinSize() fyne.Size           { return r.o.tam }
func (r *cajaSueltaR) Objects() []fyne.CanvasObject { return r.o.c.Objetos() }
func (r *cajaSueltaR) Destroy()                     {}
func (r *cajaSueltaR) Layout(t fyne.Size)           { r.o.c.Redimensionar(t) }
func (r *cajaSueltaR) Refresh()                     {}

// TestElInerteNoApilaDosCapasTranslucidas es el guardián de `atenuar`, y está escrito
// sobre el defecto MEDIDO que lo motivó.
//
// `disabled:opacity-50` se aplica en la web UNA vez sobre el grupo. Bajando el alfa
// color a color, los dos rectángulos de una `Caja` se componen por separado y el
// interior sale `0,75 × relleno + 0,25 × borde`. Medido antes del arreglo, con una
// entrada inerte sobre blanco y el pintor de software a ×2:
//
//	franja del borde   (193,200,203) contra (193,201,204)   error  0 / −1 / −1
//	interior           (224,228,229) contra (255,255,255)   error −31 / −27 / −26
//
// La franja ya salía bien porque los tokens `border*` llegan APLANADOS de
// `apps/nucleo/tokens`: ahí no había dos translúcidas. El fallo estaba en el relleno.
// Este test exige los dos a cero, así que volver a bajar el alfa lo pone en rojo.
func TestElInerteNoApilaDosCapasTranslucidas(t *testing.T) {
	v := tema.Claro
	superficie, borde := tema.Color("surface", v), tema.Color("border-strong", v)
	caja := NuevaCaja(atenuar(superficie, true, superficie), atenuar(borde, true, superficie), tema.RadioMD)
	tam := fyne.NewSize(60, 30)
	img := pinta(t, tam.Width+10, tam.Height+10, nuevaCajaSuelta(caja, tam))

	// La web: el control entero, y el resultado al 50 % sobre la superficie.
	web := func(x color.NRGBA) color.NRGBA {
		m := func(f, fondo uint8) uint8 { return uint8(float64(f)*0.5 + float64(fondo)*0.5 + 0.5) }
		return color.NRGBA{R: m(x.R, superficie.R), G: m(x.G, superficie.G), B: m(x.B, superficie.B), A: 255}
	}
	y := 15 * int(escala)
	if got := px(img, 0, y); !cerca(got, web(borde)) {
		t.Errorf("la franja del borde inerte pinta %v y la web da %v", got, web(borde))
	}
	if got := px(img, 30*int(escala), y); !cerca(got, web(superficie)) {
		t.Errorf("el interior inerte pinta %v y la web da %v: se están apilando dos capas translúcidas", got, web(superficie))
	}
}

// TestUnColorYaTransparenteNoGanaFondoAlAtenuarse: sin esta salvaguarda, mezclar un
// color de alfa cero con la superficie devuelve la superficie OPACA, y un botón
// fantasma inerte —que en reposo no tiene relleno— pasaría a tener fondo blanco encima
// de lo que sea que esté debajo.
func TestUnColorYaTransparenteNoGanaFondoAlAtenuarse(t *testing.T) {
	superficie := tema.Color("surface", tema.Claro)
	if got := atenuar(color.NRGBA{}, true, superficie); got.A != 0 {
		t.Errorf("atenuar un color transparente devuelve %v y tiene que seguir siendo transparente", got)
	}
	// Y sin inercia no toca nada, ni siquiera el alfa.
	c := tema.Color("border-strong", tema.Claro)
	if got := atenuar(c, false, superficie); got != c {
		t.Errorf("atenuar sin inercia ha devuelto %v en vez de %v", got, c)
	}
}

// rgbCerca compara un color con el que da la web sumando la diferencia de los tres
// canales, con la tolerancia de siempre (4): la web guarda el `opacity` en un byte
// redondeando (.5 → 128) y aquí el alfa se trunca (127), y Skia redondea a su manera.
func rgbCerca(got color.NRGBA, want [3]uint8) bool {
	d := func(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
	return d(got.R, want[0])+d(got.G, want[1])+d(got.B, want[2]) <= 4
}

// TestElMenuApagadoSeComponeSobreSuPanel: un MenuItem `disabled` es el rótulo al 50 %
// sobre lo que tiene detrás, que es el PANEL del menú (`sytue-menu-surface`), no
// `surface`. En claro son el mismo blanco; en oscuro, #24292b frente a #1d2224.
//
// A mano, source-over con el `opacity: .5` en un byte (128/255 = .50196):
//
//	claro   text (15,29,32) sobre menu-surface (255,255,255):
//	        255 + .50196·(15−255, 29−255, 32−255) = (134,53 141,56 143,06) → (135,142,143)
//	        Chromium 158 (134,141,142)
//	oscuro  text (229,235,236) sobre menu-surface (36,41,43):
//	        (36,41,43) + .50196·(193,194,193) = (132,88 138,38 139,88) → (133,138,140)
//	        Chromium 158 (133,138,140)
//
// Chromium medido con un `<span class="bg-current">` dentro de un MenuItem apagado (el
// color del texto, pintado macizo) en un panel con las clases de Dropdown.tsx.
//
// VISTO EN ROJO (2026-12-14, `go test -overlay` con el desplegable.go de antes): en
// oscuro sobre `surface` (29,34,36) salía (129,134,136), diez por debajo sumando.
func TestElMenuApagadoSeComponeSobreSuPanel(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		v      tema.Variante
		texto  [3]uint8
	}{
		{"claro", tema.Claro, [3]uint8{135, 142, 143}},
		{"oscuro", tema.Oscuro, [3]uint8{133, 138, 140}},
	} {
		e := NuevoElementoMenu("Renombrar", 0, nil)
		e.Inerte = true
		fondo, texto, _ := e.colores(caso.v)
		if fondo.A != 0 {
			t.Errorf("%s: el ítem apagado pinta fondo %v y en reposo no lleva", caso.nombre, fondo)
		}
		if !rgbCerca(texto, caso.texto) {
			t.Errorf("%s: el rótulo apagado es %v y la web da %v", caso.nombre, texto, caso.texto)
		}
	}
}

// TestElGlifoPropioDeUnMenuInerteTambienSeApaga: el `disabled:opacity-50` de MenuItem es
// del ítem entero, también del dibujo que trae quien llama (los del menú de una pestaña de
// Sheets). Volver a abrir el menú no lo apaga dos veces y dejar de ser inerte lo repone.
//
// EN ROJO, deducido leyendo y sin ejecutar: antes el Refresh se saltaba el `Glifo` y la
// papelera de «Eliminar» seguía a plena tinta con su rótulo al 50 %.
func TestElGlifoPropioDeUnMenuInerteTambienSeApaga(t *testing.T) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	plena := tema.Color("danger-text", v)
	e := NuevoElementoMenu("Eliminar", iconos.Ninguno, nil)
	e.Glifo = iconos.Trazo(iconos.Papelera, 16, "danger-text", v)
	e.Inerte = true
	quiero := atenuar(plena, true, tema.Color("menu-surface", v))
	for vez := range 2 {
		e.CreateRenderer().Refresh()
		if got := e.Glifo.Tinta(); got != quiero {
			t.Errorf("apertura %d: el glifo inerte va en %v y al 50 %% es %v", vez+1, got, quiero)
		}
	}
	e.Inerte = false
	e.CreateRenderer().Refresh()
	if got := e.Glifo.Tinta(); got != plena {
		t.Errorf("el glifo que vuelve a valer va en %v y su tinta es %v", got, plena)
	}
}

// TestElPieDelDialogoSeComponeSobreElPanel: el pie de Modal.tsx no lleva fondo, así que
// sus botones apagados se componen sobre el panel, `panel-surface`. Se pinta un diálogo
// entero con un secundario y un primario apagados en el pie, y se lee el relleno a 4 px
// del canto izquierdo de cada uno, a media altura.
//
// A mano (.5 → 128/255 = .50196):
//
//	claro   primario  primary (15,118,128) sobre panel-surface (255,255,255):
//	                  255 + .50196·(−240, −137, −127) = (134,53 186,23 191,25)
//	                  → (135,186,191); Chromium 158 (134,185,191)
//	        secundario surface sobre panel-surface, los dos blancos: (255,255,255);
//	                  Chromium (255,255,255)
//	oscuro  primario  primary (60,196,204) sobre panel-surface (36,41,43):
//	                  (36,41,43) + .50196·(24,155,161) = (48,05 118,80 123,82)
//	                  → (48,119,124); Chromium (48,119,124)
//	        secundario surface (29,34,36) sobre (36,41,43): (36,41,43) − .50196·7
//	                  = (32,49 37,49 39,49) → (32,37,39); Chromium (32,37,39)
//
// VISTO EN ROJO con el dialogo.go de antes (sin `PonerSobre` en el pie): en oscuro
// el primario salía (44,115,120) y el secundario (29,34,36), los de `surface`.
func TestElPieDelDialogoSeComponeSobreElPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		modo      string
		prim, sec [3]uint8
	}{
		{"claro", [3]uint8{135, 186, 191}, [3]uint8{255, 255, 255}},
		{"oscuro", [3]uint8{48, 119, 124}, [3]uint8{32, 37, 39}},
	} {
		tema.Elegir(caso.modo)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		w := test.NewTempWindow(t, fcanvas.NewRectangle(tema.Color("bg", v)))
		w.SetPadded(false)
		w.Resize(fyne.NewSize(1280, 800))
		sec := NuevoBoton("Exportar", nil).Con(Secundario, TallaMD)
		prim := NuevoBoton("Guardar", nil).Con(Primario, TallaMD)
		sec.Inerte, prim.Inerte = true, true
		d := NuevoDialogo("Exportar el informe", cuerpoDe(20)).Con(DialogoSM, container.New(Fila{Hueco: HuecoPieDialogo}, sec, prim))
		d.Mostrar(w.Canvas())
		img := w.Canvas().Capture()
		for _, b := range []struct {
			que  string
			bot  *Boton
			want [3]uint8
		}{{"el primario", prim, caso.prim}, {"el secundario", sec, caso.sec}} {
			p := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.bot)
			x, y := int(p.X)+4, int(p.Y+b.bot.Size().Height/2)
			if got := px(img, x, y); !rgbCerca(got, b.want) {
				t.Errorf("%s: %s apagado del pie pinta %v en (%d,%d) y la web %v", caso.modo, b.que, got, x, y, b.want)
			}
		}
		d.Cerrar()
	}
}

// TestElCuerpoDelDialogoSeComponeSobreElPanel: el cuerpo de Modal.tsx
// (`data-sytue-dialog-body`, `text-text … px-6 pt-3`) tampoco lleva fondo, así que un
// control apagado en él —un formulario con un campo o un botón inertes— se compone sobre
// `panel-surface` igual que en el pie. Salvo dentro de una caja con relleno propio: ahí
// lo de detrás es la caja (aquí `surface`, la de una tarjeta). Una caja HUECA (`border`
// sin `bg-*`, `Caja.ConTrazo` sin relleno) deja ver el panel, y en ella va sobre él; lo
// mismo dentro de un desplazamiento (`overflow-auto`), que tampoco pinta fondo.
//
// En claro `panel-surface` y `surface` son el mismo blanco; esto se ve en oscuro. A mano
// (.5 → 128/255 = .50196), el secundario es `surface` (29,34,36):
//
//	en el cuerpo  sobre panel-surface (36,41,43): (36,41,43) − .50196·7 = (32,49 37,49
//	              39,49) → (32,37,39); Chromium 158 (32,37,39), el mismo que en el pie
//	en la caja    sobre surface: el propio (29,34,36); Chromium (29,34,36)
//	en la hueca   como en el cuerpo, (32,37,39), y en el desplazamiento también
//	claro         todos (255,255,255)
//
// VISTO EN ROJO (2026-12-14, `go test -overlay`) con el dialogo.go sin PonerSobre en el
// cuerpo: el del cuerpo salía (29,34,36), el hueco `surface` de antes. Y con PonerSobre
// entrando también en las cajas con relleno: el de la caja salía (33,38,40); y tomando
// la hueca por una caja con fondo, el de la hueca salía (29,34,36). Y con PonerSobre
// parándose en el desplazamiento, el de dentro salía (29,34,36).
func TestElCuerpoDelDialogoSeComponeSobreElPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		modo                  string
		suelto, enCaja, hueca [3]uint8 // en el desplazamiento, como suelto
	}{
		{"claro", [3]uint8{255, 255, 255}, [3]uint8{255, 255, 255}, [3]uint8{255, 255, 255}},
		{"oscuro", [3]uint8{32, 37, 39}, [3]uint8{29, 34, 36}, [3]uint8{32, 37, 39}},
	} {
		tema.Elegir(caso.modo)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		w := test.NewTempWindow(t, fcanvas.NewRectangle(tema.Color("bg", v)))
		w.SetPadded(false)
		w.Resize(fyne.NewSize(1280, 800))
		suelto := NuevoBoton("Exportar", nil).Con(Secundario, TallaMD)
		enCaja := NuevoBoton("Importar", nil).Con(Secundario, TallaMD)
		enHueca := NuevoBoton("Copiar", nil).Con(Secundario, TallaMD)
		enScroll := NuevoBoton("Mover", nil).Con(Secundario, TallaMD)
		suelto.Inerte, enCaja.Inerte, enHueca.Inerte, enScroll.Inerte = true, true, true, true
		caja := DentroDeCaja(NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioLG), MargenXY(16, 16), container.NewHBox(enCaja))
		hueca := DentroDeCaja(NuevaCaja(color.NRGBA{}, tema.Color("border", v), tema.RadioLG).ConTrazo(), MargenXY(16, 16), container.NewHBox(enHueca))
		desplaza := container.NewHScroll(container.NewHBox(enScroll))
		d := NuevoDialogo("Exportar el informe", container.NewVBox(container.NewHBox(suelto), caja, hueca, desplaza)).Con(DialogoSM, nil)
		d.Mostrar(w.Canvas())
		img := w.Canvas().Capture()
		for _, b := range []struct {
			que  string
			bot  *Boton
			want [3]uint8
		}{
			{"suelto en el cuerpo", suelto, caso.suelto},
			{"dentro de una caja", enCaja, caso.enCaja},
			{"dentro de una caja hueca", enHueca, caso.hueca},
			{"dentro de un desplazamiento", enScroll, caso.suelto},
		} {
			p := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.bot)
			x, y := int(p.X)+4, int(p.Y+b.bot.Size().Height/2)
			if got := px(img, x, y); !rgbCerca(got, b.want) {
				t.Errorf("%s: el secundario apagado %s pinta %v en (%d,%d) y la web %v", caso.modo, b.que, got, x, y, b.want)
			}
		}
		d.Cerrar()
	}
}

// TestLaAccionApagadaDelLoteSeComponeSobreLaFranja: BulkActionBar.tsx es una franja
// `bg-bg-subtle`, y una acción `disabled` se compone sobre ella. Un secundario `sm`
// apagado, leído a 4 px de su canto izquierdo:
//
//	claro   surface (255,255,255) sobre bg-subtle (236,238,239):
//	        (236,238,239) + .50196·(19,17,16) = (245,54 246,53 247,03) → (246,247,247)
//	        Chromium 158 (245,246,247)
//	oscuro  surface (29,34,36) sobre bg-subtle (42,47,49):
//	        (42,47,49) − .50196·13 = (35,47 40,47 42,47) → (35,40,42); Chromium (35,40,42)
//
// VISTO EN ROJO con el barralote.go de antes: el relleno salía el de `surface`,
// (255,255,255) y (29,34,36), nueve y diez niveles fuera.
func TestLaAccionApagadaDelLoteSeComponeSobreLaFranja(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		modo string
		want [3]uint8
	}{
		{"claro", [3]uint8{246, 247, 247}},
		{"oscuro", [3]uint8{35, 40, 42}},
	} {
		tema.Elegir(caso.modo)
		b := NuevoBoton("Restaurar", nil).Con(Secundario, TallaSM)
		b.Inerte = true
		barra := NuevaBarraDeLote("1 seleccionado", "Acciones", "Quitar selección", []*Boton{b}, nil)
		tam := fyne.NewSize(420, barra.MinSize().Height)
		barra.Resize(tam)
		img := pinta(t, tam.Width, tam.Height, barra)
		p := b.Position()
		x, y := int((p.X+4)*escala), int((p.Y+b.Size().Height/2)*escala)
		if got := px(img, x, y); !rgbCerca(got, caso.want) {
			t.Errorf("%s: la acción apagada del lote pinta %v en (%d,%d) y la web %v", caso.modo, got, x, y, caso.want)
		}
	}
}

// TestElBotonApagadoSeComponeSobreLoQueDiceSobre: en la hoja (`bg`), un botón apagado
// se compone sobre ella si se le dice (`Sobre`). Medido en Chromium 158 con la barra
// de una lista apoyada en `.erp-main`, que pinta `--sytue-bg`:
//
//	claro   primario  bg (245,247,248) + .50196·(15−245, 118−247, 128−248)
//	                  = (129,55 182,25 187,76) → (130,182,188); Chromium (129,181,187)
//	        secundario bg + .50196·(10,8,7) = (250,02 251,02 251,51) → (250,251,252);
//	                  Chromium (250,251,251)
//	oscuro  primario  bg (22,27,29) + .50196·(38,169,175) = (41,07 111,83 116,84)
//	                  → (41,112,117); Chromium (41,112,117)
//	        secundario bg + .50196·(7,7,7) = (25,51 30,51 32,51) → (26,31,33);
//	                  Chromium (25,30,32)
//
// Sobre `surface` (lo de antes, y lo que sigue dando `Sobre` vacío) el primario claro
// sale (135,187,192) y el secundario oscuro (29,34,36). Visto en rojo con el mutante
// que hace que FondoDe ignore el token.
func TestElBotonApagadoSeComponeSobreLoQueDiceSobre(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		modo      string
		prim, sec [3]uint8
	}{
		{"claro", [3]uint8{130, 182, 188}, [3]uint8{250, 251, 252}},
		{"oscuro", [3]uint8{41, 112, 117}, [3]uint8{26, 31, 33}},
	} {
		tema.Elegir(caso.modo)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		fondo := fcanvas.NewRectangle(tema.Color("bg", v))
		fondo.Resize(fyne.NewSize(300, 60))
		objs := make([]fyne.CanvasObject, 0, 3)
		objs = append(objs, fondo)
		botones := make([]*Boton, 0, 2)
		for i, variante := range []Variante{Primario, Secundario} {
			b := NuevoBoton("Guardar", nil).Con(variante, TallaMD)
			b.Inerte, b.Sobre = true, "bg"
			b.Move(fyne.NewPos(10+float32(i)*140, 10))
			b.Resize(b.MinSize())
			objs, botones = append(objs, b), append(botones, b)
		}
		img := pinta(t, 300, 60, objs...)
		for i, want := range [][3]uint8{caso.prim, caso.sec} {
			b := botones[i]
			x, y := int((b.Position().X+4)*escala), int((b.Position().Y+b.Size().Height/2)*escala)
			if got := px(img, x, y); !rgbCerca(got, want) {
				t.Errorf("%s: el botón %d apagado sobre la hoja pinta %v y la web %v", caso.modo, i, got, want)
			}
		}
	}
}

// conBoton es un widget con un botón dentro: lo que PonerSobre no debe tocar.
type conBoton struct {
	widget.BaseWidget
	b *Boton
}

func (c *conBoton) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(c.b) }

// TestPonerSobreNoPisaLoDicho: PonerSobre llega a los controles de los contenedores
// anidados, pero respeta el `Sobre` que ya traen —el de quien sabe más— y no entra en
// otros widgets, que ponen su propio fondo (una tarjeta dentro del pie de un diálogo).
// Visto en rojo con dos mutantes: el que asigna sin mirar si ya había uno y el que
// recorre también los widgets.
func TestPonerSobreNoPisaLoDicho(t *testing.T) {
	suelto, dicho := NuevoBoton("A", nil), NuevoBoton("B", nil)
	dicho.Sobre = "surface"
	envuelto := &conBoton{b: NuevoBoton("C", nil)}
	envuelto.ExtendBaseWidget(envuelto)
	PonerSobre(container.NewVBox(container.NewHBox(suelto), dicho, envuelto), "panel-surface")
	if suelto.Sobre != "panel-surface" {
		t.Errorf("el botón de un contenedor anidado se queda con Sobre %q", suelto.Sobre)
	}
	if dicho.Sobre != "surface" {
		t.Errorf("PonerSobre ha pisado el Sobre que ya traía el botón: %q", dicho.Sobre)
	}
	if envuelto.b.Sobre != "" {
		t.Errorf("PonerSobre ha entrado en otro widget: %q", envuelto.b.Sobre)
	}
}

// TestCadaControlApagadoSeComponeSobreSuSobre: el `Sobre` de cada control de `ui`, no
// solo el del botón, es contra lo que se compone su apagado, y PonerSobre llega a los
// seis tipos que conoce. Todos sobre la franja `bg-subtle` (BulkActionBar, la caja del
// TPV), que en claro y en oscuro es otra cosa que `surface`; el tic de un ítem de menú,
// sobre `menu-surface`, que en claro es el mismo blanco y en oscuro no.
//
// A mano, source-over en sRGB con la opacidad en un byte (.5 → 128/255 = .50196; .4 y
// .6 son 102 y 153, exactos), desde colors.css. bg-subtle es (236,238,239) en claro y
// (42,47,49) en oscuro:
//
//	rótulo al 50 %  text (15,29,32) / (229,235,236)
//	                claro  236 − .50196·(221,209,207) = (125,07 133,09 135,09) → (125,133,135)
//	                oscuro 42 + .50196·(187,188,187)  = (135,87 141,37 142,87) → (136,141,143)
//	                Chromium 158 (126,134,135) y (136,141,142)
//	campo al 50 %   surface (255,255,255) / (29,34,36)
//	                claro  236 + .50196·(19,17,16)    = (245,54 246,53 247,03) → (246,247,247)
//	                oscuro 42 − .50196·13             = (35,47 40,47 42,47)    → (35,40,42)
//	                Chromium (245,246,247) y (35,40,42)
//	«+» al 50 %     primary (15,118,128) / (60,196,204)
//	                claro  236 − .50196·(221,120,111) = (125,07 177,76 183,28) → (125,178,183)
//	                oscuro 42 + .50196·(18,149,155)   = (51,04 121,79 126,80)  → (51,122,127)
//	                Chromium (126,178,183) y (51,121,126)
//	glifo al 40 %   primary-text (12,99,107) / (127,211,216)
//	                claro  236 − .4·(224,139,132)     = (146,4 182,4 186,2)    → (146,182,186)
//	                oscuro 42 + .4·(85,164,167)       = (76,0 112,6 115,8)     → (76,113,116)
//	                Chromium (146,183,186) y (76,112,115)
//	tarjeta al 60 % text: claro 236 − .6·(221,209,207) = (103,4 112,6 114,8)  → (103,113,115)
//	                oscuro 42 + .6·(187,188,187)      = (154,2 159,8 161,2)    → (154,160,161)
//	                Chromium (103,112,115) y (153,159,161)
//	tic al 50 %     primary-text sobre menu-surface (255,255,255) / (36,41,43):
//	                claro  255 − .50196·(243,156,148) = (133,02 176,69 180,71) → (133,177,181)
//	                oscuro 36 + .50196·(91,170,173)   = (81,68 126,33 129,84)  → (82,126,130)
//	                Chromium (133,177,181) y (82,126,129)
//
// Chromium medido con el color pintado macizo (`bg-current`) dentro de un elemento con
// esa opacidad, sobre `bg-bg-subtle` o en un `sytue-menu-surface`, con la hoja de este
// árbol compilada.
//
// VISTO EN ROJO (2026-12-14, `go test -overlay`), uno a uno, con cada control
// componiendo sobre `surface` aunque diga otra cosa —el conmutador, la etiqueta de la
// casilla, el botón de icono, el relleno del campo, el texto escrito en él, el selector,
// la tarjeta, el botón flotante y el tic del menú— y con PonerSobre saltándose el campo
// o el conmutador. Antes de este test el paquete entero seguía en verde con todos ellos.
// La pieza de la casilla (nativos.go) no se mira aquí: su apagado en crudo es una medida
// a ×2 sobre `surface` y a ×1 sobre `bg-subtle`, en claro, Chromium da (239,240,241)
// donde ese crudo da (242,243,243).
func TestCadaControlApagadoSeComponeSobreSuSobre(t *testing.T) {
	tema.ElegirColor("")
	tema.ElegirApp("") // otra barra de este proceso pudo decir su producto
	t.Cleanup(func() { tema.Elegir("") })
	const sobre = "bg-subtle"
	for _, caso := range []struct {
		modo                                    string
		rotulo, campo, mas, glifo, tarjeta, tic [3]uint8
	}{
		{"claro", [3]uint8{125, 133, 135}, [3]uint8{246, 247, 247}, [3]uint8{125, 178, 183}, [3]uint8{146, 182, 186}, [3]uint8{103, 113, 115}, [3]uint8{133, 177, 181}},
		{"oscuro", [3]uint8{136, 141, 143}, [3]uint8{35, 40, 42}, [3]uint8{51, 122, 127}, [3]uint8{76, 113, 116}, [3]uint8{154, 160, 161}, [3]uint8{82, 126, 130}},
	} {
		tema.Elegir(caso.modo)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())

		conm := NuevoConmutador("Avisos", nil)
		casilla := NuevaCasilla("Recordar", nil)
		icono := NuevoBotonIcono(iconos.Cerrar, "Cerrar", nil)
		entrada := NuevaEntrada("")
		selector := NuevoSelector([]string{"Uno"}, nil)
		boton := NuevoBoton("Guardar", nil)
		PonerSobre(container.NewVBox(conm, container.NewHBox(casilla, icono), entrada, selector, boton), sobre)
		for que, got := range map[string]string{
			"el conmutador": conm.Sobre, "la casilla": casilla.Sobre, "el botón de icono": icono.Sobre,
			"el campo": entrada.Sobre, "el selector": selector.Sobre, "el botón": boton.Sobre,
		} {
			if got != sobre {
				t.Errorf("PonerSobre no llega a %s: Sobre %q", que, got)
			}
		}
		conm.Disable()
		casilla.Disable()
		icono.Inerte = true
		entrada.Inerte(true)
		selector.Inerte(true)
		tarjeta := NuevaTarjetaEleccion("Mensual", "", nil)
		tarjeta.Inerte, tarjeta.Sobre = true, sobre
		flotante := NuevoBotonFlotante("Crear", nil)
		flotante.Inerte, flotante.Sobre = true, sobre
		menu := NuevoElementoMenu("Etiqueta", 0, nil)
		menu.Inerte, menu.Marcada, menu.TintaTic = true, true, "primary-text"

		rc := test.WidgetRenderer(conm).(*conmutadorRenderer) //nolint:forcetypeassert // es su renderer
		rc.Refresh()
		re := test.WidgetRenderer(casilla).(*eleccionRenderer) //nolint:forcetypeassert // es su renderer
		re.Refresh()
		_, glifo := icono.colores(v)
		campo, _, _, _ := entrada.paleta()(v, false, false, true)
		test.WidgetRenderer(entrada).Refresh()
		escrito := color.NRGBAModel.Convert(entrada.temaEd.Color(temafyne.ColorNameForeground, fyne.CurrentApp().Settings().ThemeVariant())).(color.NRGBA) //nolint:forcetypeassert // el modelo devuelve eso
		desplegado, _, _, _ := selector.colores(v)
		rf := test.WidgetRenderer(flotante).(*flotanteRenderer) //nolint:forcetypeassert // es su renderer
		rf.Refresh()
		rt := test.WidgetRenderer(tarjeta).(*tarjetaEleccionRenderer) //nolint:forcetypeassert // es su renderer
		rm := test.WidgetRenderer(menu).(*elementoRenderer)           //nolint:forcetypeassert // es su renderer
		for _, c := range []struct {
			que  string
			got  color.NRGBA
			want [3]uint8
		}{
			{"el rótulo del conmutador", rc.texto.Color.(color.NRGBA), caso.rotulo}, //nolint:forcetypeassert // lo pone atenuar
			{"el rótulo de la casilla", re.texto.Color.(color.NRGBA), caso.rotulo},  //nolint:forcetypeassert // lo pone atenuar
			{"el glifo del botón de icono", glifo, caso.glifo},
			{"el relleno del campo", campo, caso.campo},
			{"el texto escrito en el campo", escrito, caso.rotulo},
			{"el relleno del selector", desplegado, caso.campo},
			{"el «+» del botón flotante", rf.fondo.FillColor.(color.NRGBA), caso.mas}, //nolint:forcetypeassert // lo pone atenuar
			{"el título de la tarjeta", rt.tinta("text", v), caso.tarjeta},
			{"el tic del menú", rm.tintaTic(color.NRGBA{}), caso.tic},
		} {
			if c.got.A != 0xff || !rgbCerca(c.got, c.want) {
				t.Errorf("%s: %s apagado sobre %s pinta %v y la web %v", caso.modo, c.que, sobre, c.got, c.want)
			}
		}
	}
}
