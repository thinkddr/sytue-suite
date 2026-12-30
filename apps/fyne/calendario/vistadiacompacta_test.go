// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// PEDIDO (2026-12-28, «tienes que mejorar la vista de agenda de día en calendar … sobre
// todo en fyne apps móviles y web apps móviles»): el día del teléfono era la rejilla de
// escritorio encogida, con su cabecera, su «15 min» y un arrastre que el dedo no puede
// hacer. Ahora es la hoja plegada a la semana con sus horas debajo (vistadiacompacta.go).
// En la web, `dia-telefono.test.tsx`, y las cuentas en `timeLayout.test.ts`.

// ---- Las cuentas: los mismos vectores, con el mismo nombre, que en la web ----

func TestLasCuentasDelDiaDelTelefono(t *testing.T) {
	// T1 un toque cae en la media hora que lo contiene.
	for _, c := range []struct {
		m    float64
		want int
	}{{0, 0}, {29, 0}, {30, 30}, {614, 600}, {629.9, 600}, {1439, 1410}, {-5, 0}, {2000, 1410}} {
		if got := MinutoTocado(c.m); got != c.want {
			t.Errorf("T1 %v: %d y es %d", c.m, got, c.want)
		}
	}
	// T2 cubre el día solo si va de medianoche a medianoche.
	if !CubreElDia(Intervalo{0, MinutosDia}) || CubreElDia(Intervalo{0, 1439}) || CubreElDia(Intervalo{1, MinutosDia}) {
		t.Error("T2: solo cubre el día [0, 1440)")
	}
	jornada := &Intervalo{480, 900}
	for _, c := range []struct {
		nombre  string
		bloques []Intervalo
		ahora   int
		visible *Intervalo
		reserva int
		want    int
		mover   bool
	}{
		{"E1 hoy, ahora", []Intervalo{{540, 600}}, 1176, nil, 480, 1116, true},
		{"E1 otro día, su primer evento", []Intervalo{{840, 900}, {660, 720}}, sinAhora, nil, 480, 600, true},
		{"E1 vacío, la reserva", nil, sinAhora, nil, 480, 420, true},
		{"E1 vacío, otra reserva", nil, sinAhora, nil, 360, 300, true},
		{"E1 sin pasar de medianoche", []Intervalo{{30, 60}}, sinAhora, nil, 480, 0, true},
		{"E2 si se ve, no se mueve", []Intervalo{{540, 600}}, sinAhora, jornada, 480, 0, false},
		{"E2 vacío, no se mueve", nil, sinAhora, jornada, 480, 0, false},
		{"E2 si no se ve, va", []Intervalo{{1200, 1260}}, sinAhora, jornada, 480, 1140, true},
		{"E3 hoy manda ahora", []Intervalo{{540, 600}}, 1176, jornada, 480, 1116, true},
		{"E3 y si se ve, no se mueve", nil, 600, jornada, 480, 0, false},
		{"E4 lo que viene de anoche no cuenta", []Intervalo{{0, 60}, {660, 720}}, sinAhora, nil, 480, 600, true},
		{"E4 salvo que sea lo único", []Intervalo{{0, 60}}, sinAhora, nil, 480, 0, true},
	} {
		got, mover := EncuadreDia(c.bloques, c.ahora, c.visible, c.reserva)
		if mover != c.mover || (mover && got != c.want) {
			t.Errorf("%s: %d, %v y es %d, %v", c.nombre, got, mover, c.want, c.mover)
		}
	}
}

// ---- La pantalla ----

// appDia es appTelefono con el dedo y en la vista de día.
func appDia(t *testing.T) (*App, fyne.Window) {
	t.Helper()
	t.Cleanup(ui.TactilDePrueba(true))
	a, w := appTelefono(t)
	a.P.AlCambiarVista(VistaDia)
	return a, w
}

// horasDe son las horas del día del teléfono.
func horasDe(t *testing.T, raiz fyne.CanvasObject) *cuerpoDeslizable {
	t.Helper()
	c, _ := buscarObjeto(raiz, func(o fyne.CanvasObject) bool { _, es := o.(*cuerpoDeslizable); return es }).(*cuerpoDeslizable)
	if c == nil {
		t.Fatal("no están las horas del día del teléfono")
	}
	return c
}

func hay[T fyne.CanvasObject](raiz fyne.CanvasObject) bool {
	return buscarObjeto(raiz, func(o fyne.CanvasObject) bool { _, es := o.(T); return es }) != nil
}

// TestElDiaDelTelefonoEsLaHojaConSusHoras: la tira de la semana y su asa, que dice «Día»;
// el título; y las horas en vez de la lista, sin la cabecera de escritorio ni su imantado.
func TestElDiaDelTelefonoEsLaHojaConSusHoras(t *testing.T) {
	a, w := appDia(t)
	raiz := w.Content()
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		a.pintar()
		guardar(t, w.Canvas().Capture(), "calendario-dia-telefono-"+modo)
	}
	t.Cleanup(func() { tema.Elegir("") })

	m := mesDe(t, raiz)
	if h := m.Size().Height; h != AltoDiasCompacta+AltoSemanaCompacta+medidaAsaMes() {
		t.Errorf("la hoja mide %v y va plegada a la semana", h)
	}
	if n := m.asa.Nombre; !strings.HasPrefix(n, "Día. ") {
		t.Errorf("el asa se llama %q y la vista es el día", n)
	}
	horasDe(t, raiz)
	if hay[*filaEventoDia](raiz) || hay[*CabeceraVista](raiz) || hay[*botonIman](raiz) {
		t.Error("asoma la lista del día, la cabecera de vista o el imantado")
	}
	if !textos(raiz)["viernes, 6 de noviembre de 2026"] {
		t.Error("falta la fecha entera en el título")
	}
	// El asa y la tira siguen siendo las de la semana: elegir otro día no sale del día.
	test.Tap(diaN(t, m, 3))
	if a.P.Vista != VistaDia || a.P.Cursor.Day() != 3 {
		t.Errorf("elegir el 3 en la tira deja la vista %d en %v", a.P.Vista, a.P.Cursor)
	}
	test.Tap(mesDe(t, w.Content()).asa)
	if a.P.Vista != VistaMes {
		t.Errorf("tocar el asa lleva a la vista %d y es el mes", a.P.Vista)
	}
}

// TestElBotonDelTituloCambiaEntreLaListaYLasHoras, y el foco se queda en él.
func TestElBotonDelTituloCambiaEntreLaListaYLasHoras(t *testing.T) {
	a, w := appTelefono(t)
	p := a.P
	if got := p.conmutadorDia.AccessibilityLabel(); got != "Ver el día 6 de noviembre" {
		t.Errorf("en la lista el botón se anuncia como %q", got)
	}
	w.Canvas().Focus(p.conmutadorDia)
	test.Tap(p.conmutadorDia)
	if p.Vista != VistaDia || w.Canvas().Focused() != p.conmutadorDia {
		t.Fatalf("el botón deja la vista %d y el foco en %T", p.Vista, w.Canvas().Focused())
	}
	if got := p.conmutadorDia.AccessibilityLabel(); got != "Semana" {
		t.Errorf("en las horas el botón se anuncia como %q", got)
	}
	test.Tap(p.conmutadorDia)
	if p.Vista != VistaSemana || !hay[*filaEventoDia](w.Content()) {
		t.Errorf("de vuelta: vista %d y sin la lista del día", p.Vista)
	}
	// El botón no hace más alta la fila del título.
	fila := p.tituloDia()
	if h := fila.MinSize().Height; h != espacio4+tema.TextoMD.Linea+espacio2 {
		t.Errorf("la fila del título mide %v", h)
	}
	// Y si la fecha no cabe entera pierde el año, no la mitad de una palabra.
	fila.Resize(fyne.NewSize(240, 48))
	if got := fila.(*fyne.Container).Objects[0].(*ui.Rotulo).Texto; got != "viernes, 6 de noviembre" {
		t.Errorf("a 240 el título es %q", got)
	}
}

// TestDeslizarEnLasHorasPasaDeDia: en horizontal, un día; desde el eje de las horas o en
// vertical, nada; en la tira, una semana. Todo dentro del mes ya pedido.
func TestDeslizarEnLasHorasPasaDeDia(t *testing.T) {
	a, w := appDia(t)
	p := a.P
	desde, hasta := p.rango()
	if d, h := Rango(VistaMes, p.Cursor, p.zona()); !d.Equal(desde) || !h.Equal(hasta) {
		t.Errorf("el día del teléfono pide [%v, %v) y es el mes", desde, hasta)
	}
	paso := func(que string, quiero int) {
		t.Helper()
		if p.Vista != VistaDia || p.Cursor.Day() != quiero {
			t.Errorf("%s: vista %d, día %d y es el %d", que, p.Vista, p.Cursor.Day(), quiero)
		}
	}
	deslizar(horasDe(t, w.Content()), 300, -120)
	paso("a la izquierda", 7)
	deslizar(horasDe(t, w.Content()), 100, 120)
	paso("a la derecha", 6)
	deslizar(horasDe(t, w.Content()), 20, 120)
	paso("desde el eje", 6)
	c := horasDe(t, w.Content())
	c.Dragged(&fyne.DragEvent{Position: fyne.NewPos(200, 200), Dragged: fyne.NewDelta(8, -60)})
	if !c.gesto.haciaDesplaz {
		t.Error("un gesto vertical no se le da al desplazable")
	}
	c.DragEnd()
	paso("en vertical", 6)
	deslizar(mesDe(t, w.Content()), 120, -120)
	paso("en la tira", 13)
	a.Atajo('n')
	paso("con «n»", 14)
}

// TestTocarUnHuecoCreaEnSuMediaHora, con la duración de los ajustes; en el eje, no.
func TestTocarUnHuecoCreaEnSuMediaHora(t *testing.T) {
	a, w := appDia(t)
	var creados []string
	a.P.AlCrearRango = func(ini, fin time.Time) {
		creados = append(creados, ini.Format("15:04")+"-"+fin.Format("15:04"))
	}
	c := horasDe(t, w.Content())
	y := float32(9*60+40) * PxPorMinuto
	c.Tapped(&fyne.PointEvent{Position: fyne.NewPos(200, y)})
	c.Tapped(&fyne.PointEvent{Position: fyne.NewPos(20, y)})
	if len(creados) != 1 || creados[0] != "09:30-10:30" {
		t.Errorf("tocar a las 9:40 crea %v", creados)
	}
}

// TestLoQueOcupaElDiaEnteroVaALaFranja: con hora, pero de medianoche a medianoche. En las
// horas sería una columna que estrecha a todas las demás.
func TestLoQueOcupaElDiaEnteroVaALaFranja(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	p := pantallaCaptura(t)
	p.Vista = VistaDia
	p.Eventos = append(p.Eventos, conHora("Viaje", ahoraCaptura.AddDate(0, 0, -1), ahoraCaptura.AddDate(0, 0, 1), color.NRGBA{}))
	w, _ := telefono(t, p)
	c := horasDe(t, w.Content())
	if n := len(c.renderer.bloques); n != 1 || c.renderer.bloques[0].titulo() != "Tenis" {
		t.Fatalf("en las horas hay %d bloques y es solo «Tenis»", n)
	}
	if got, quiero := c.renderer.bloques[0].Size().Width, 390-AnchoEje-HuecoBloque; got != quiero {
		t.Errorf("«Tenis» mide %v de ancho y tiene la columna entera, %v", got, quiero)
	}
	b, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool { _, es := o.(*barraEvento); return es }).(*barraEvento)
	if b == nil || b.rotulo != "Viaje" {
		t.Error("«Viaje» no está en la franja de arriba")
	}
}

// TestLaSegundaZonaTieneNombreSinFilaDeDias: su ciudad va en la franja.
func TestLaSegundaZonaTieneNombreSinFilaDeDias(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	p := pantallaCaptura(t)
	p.Vista = VistaDia
	p.Ajustes = AjustesPorDefecto()
	if AltoFranja(p.disponer(p.diasHorarios(), nil, true)) != 0 {
		t.Error("sin segunda zona ni día completo hay franja")
	}
	p.Ajustes.ZonaExtra = "Asia/Tokyo"
	w, _ := telefono(t, p)
	if !textos(w.Content())["Tokyo"] {
		t.Error("el segundo eje de horas no dice de dónde es")
	}
}

// TestElTituloDelBloqueVaEnDosLineas en el teléfono, si no cabe en una y hay alto.
func TestElTituloDelBloqueVaEnDosLineas(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(tema.Sytue{})
	p := pantallaDeMuestra(t)
	o := p.Eventos[0]
	o.Event.Summary = "Seguimiento del proyecto europeo de infraestructuras con el equipo de seguridad"
	partes := func(minutos int, enTelefono bool) *bloqueRenderer {
		b := nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: o, Intervalo: Intervalo{600, 600 + minutos}}, 0, "(sin título)")
		b.enTelefono = enTelefono
		b.Resize(fyne.NewSize(320, float32(minutos)*PxPorMinuto))
		return test.WidgetRenderer(b).(*bloqueRenderer)
	}
	r := partes(120, true)
	if r.sigue.Hidden || strings.Join(strings.Fields(r.titulo.Text+" "+r.sigue.Text), " ") != o.Event.Summary {
		t.Errorf("con dos horas el título es %q / %q", r.titulo.Text, r.sigue.Text)
	}
	if y, linea := r.rango.Position().Y, r.sigue.Position().Y; y <= linea {
		t.Errorf("la franja horaria (%v) pisa la segunda línea del título (%v)", y, linea)
	}
	if !partes(60, true).sigue.Hidden || !partes(120, false).sigue.Hidden {
		t.Error("en una hora, o fuera del teléfono, el título va en una línea")
	}
}

// TestCadaDiaSeEncuadraUnaVez: hoy, ahora; otro día, sus eventos si no se ven ya; y al
// volver al día, como nuevo.
func TestCadaDiaSeEncuadraUnaVez(t *testing.T) {
	a, w := appDia(t)
	p := a.P
	arriba := func() float32 { return p.horasDesplaz.Offset.Y }
	ahora := float32(19*60+36) * PxPorMinuto
	if y := arriba(); y > ahora || y+p.horasDesplaz.Size().Height <= ahora {
		t.Errorf("hoy abre en %v y la hora actual, en %v, no se ve", y, ahora)
	}
	ir := func(dia int) {
		p.AlElegirDia(time.Date(2026, 11, dia, 0, 0, 0, 0, time.UTC))
		w.Canvas().Capture()
	}
	// El 13 tiene «Reunión» a las 10: desde las 14:35 no se ve, así que sube a las 9.
	p.horasDesplaz.Offset = fyne.NewPos(0, 700)
	ir(13)
	if y, quiero := arriba(), 9*HoraPx-AireEncuadre; y != quiero {
		t.Errorf("el 13 abre en %v y es %v", y, quiero)
	}
	// Donde lo deje el dedo se queda, si el evento del día siguiente se ve o no hay.
	p.horasDesplaz.Offset = fyne.NewPos(0, 300)
	for _, dia := range []int{17, 14} {
		ir(dia)
		if arriba() != 300 {
			t.Errorf("pasar al %d mueve las horas a %v", dia, arriba())
		}
	}
	// Un repintado del mismo día no lo vuelve a colocar; volver al día, sí.
	a.pintar()
	if arriba() != 300 {
		t.Errorf("repintar mueve las horas a %v", arriba())
	}
	p.AlCambiarVista(VistaSemana)
	p.AlCambiarVista(VistaDia)
	if y, quiero := arriba(), float32(p.ajustes().InicioLaboral-2)*HoraPx-AireEncuadre; y != quiero {
		t.Errorf("al volver, el 14 vacío abre en %v y es la jornada, %v", y, quiero)
	}
}

// TestEsperandoLosDatosLasHorasYaEstan, vacías y anunciadas; y con error, el panel.
func TestEsperandoLosDatosLasHorasYaEstan(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	p := pantallaCaptura(t)
	p.Vista, p.Estado = VistaDia, ui.EstadoCargando
	w, _ := telefono(t, p)
	c := horasDe(t, w.Content())
	if len(c.renderer.bloques) != 0 || c.AccessibilityLabel() != p.t("grid.loading", nil) {
		t.Errorf("cargando: %d bloques y se anuncia %q", len(c.renderer.bloques), c.AccessibilityLabel())
	}
	p = pantallaCaptura(t)
	p.Vista, p.Cursor = VistaDia, time.Date(2026, 11, 7, 0, 0, 0, 0, time.UTC)
	w, _ = telefono(t, p)
	if got := horasDe(t, w.Content()).AccessibilityLabel(); got != "No hay eventos este día" {
		t.Errorf("un día vacío se anuncia %q", got)
	}
	p = pantallaCaptura(t)
	p.Vista, p.Estado = VistaDia, ui.EstadoError
	w, _ = telefono(t, p)
	mesDe(t, w.Content())
	if hay[*cuerpoDeslizable](w.Content()) {
		t.Error("con error siguen las horas en vez del panel")
	}
}

// TestElDiaEstrechoConRatonSigueArrastrando: una ventana estrecha de escritorio lleva la
// misma hoja, y sus horas se arrastran como siempre.
func TestElDiaEstrechoConRatonSigueArrastrando(t *testing.T) {
	p := pantallaCaptura(t)
	p.Vista = VistaDia
	w, _ := telefono(t, p)
	mesDe(t, w.Content())
	if p.cuerpoHorario == nil || p.cuerpoHorario.arrastrable == nil {
		t.Error("con ratón las horas no se arrastran")
	}
}
