// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// agendaDeMuestra es la pantalla de muestra en la vista de agenda.
func agendaDeMuestra(t *testing.T) *Pantalla {
	t.Helper()
	p := pantallaDeMuestra(t)
	p.Vista, p.Estado = VistaAgenda, ui.EstadoExito
	p.Cursor = time.Date(2026, 9, 11, 0, 0, 0, 0, time.UTC)
	return p
}

// vacioDe saca el `ui.Vacio` de un árbol.
func vacioDe(o fyne.CanvasObject) *ui.Vacio {
	x, _ := buscarObjeto(o, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Vacio); return es }).(*ui.Vacio)
	return x
}

// TestLaAgendaVaciaEsElVacioDeLaCasa: la agenda sin eventos enseña el `EmptyState` de
// las demás apps —su ilustración, el título en su jerarquía y el botón que la llena—,
// y sin coincidencias, el de la búsqueda, sin botón. Y el estado vacío de la pantalla
// no repite su título como descripción.
//
// VISTO EN ROJO con el renglón de antes: un `canvas.Text` gris suelto, sin `ui.Vacio`;
// y con la descripción `agenda.empty`, que dice lo mismo que el título.
func TestLaAgendaVaciaEsElVacioDeLaCasa(t *testing.T) {
	p := agendaDeMuestra(t)
	tr := traductor(t)

	sin := vacioDe(p.agendaVacia(false))
	if sin == nil {
		t.Fatal("la agenda vacía no es el `ui.Vacio` de la casa")
	}
	if sin.Titulo != tr.T("cal.noUpcoming", nil) || sin.Descripcion != "" {
		t.Errorf("título %q y descripción %q", sin.Titulo, sin.Descripcion)
	}
	if sin.Ilustracion == nil {
		t.Error("la agenda vacía va sin la ilustración del vacío de Calendar")
	}
	if b, es := sin.Accion.(*ui.Boton); !es || b.Texto != tr.T("nav.createEvent", nil) {
		t.Errorf("la agenda vacía no ofrece «Crear evento»: %T", sin.Accion)
	}

	buscando := vacioDe(p.agendaVacia(true))
	if buscando == nil || buscando.Titulo != tr.T("agenda.noMatches", nil) {
		t.Fatalf("sin coincidencias no dice «%s»", tr.T("agenda.noMatches", nil))
	}
	if buscando.Ilustracion == nil || buscando.Accion != nil {
		t.Errorf("sin coincidencias: ilustración %v, acción %v (sin acción: no es que falten eventos)",
			buscando.Ilustracion != nil, buscando.Accion != nil)
	}

	p.Estado = ui.EstadoVacia
	textos := p.textosDeEstado()
	if textos.Titulo == "" || textos.Descripcion == textos.Titulo {
		t.Errorf("el estado vacío repite su título como descripción: %q / %q", textos.Titulo, textos.Descripcion)
	}
	if textos.Ilustracion == nil {
		t.Error("el estado vacío va sin ilustración")
	}
}

// TestElBuscadorDeLaAgendaEsElCampoDeLaCasa: el `Input` de Form.tsx con su lupa, como
// el buscador de Mail y de Contactos, y con el alto de siempre (`h-9`).
//
// VISTO EN ROJO con el `ui.CampoPropio` de antes: sin lupa.
func TestElBuscadorDeLaAgendaEsElCampoDeLaCasa(t *testing.T) {
	p := agendaDeMuestra(t)
	w := test.NewWindow(p.Construir())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	b := p.buscadorAgenda
	if b == nil {
		t.Fatal("la agenda no tiene buscador")
	}
	if b.Icono != iconos.Buscar {
		t.Error("el buscador de la agenda va sin lupa")
	}
	if h := b.MinSize().Height; h != ui.AltoCampo(ui.CampoMD) {
		t.Errorf("el buscador mide %v de alto y el `h-9` del campo son %v", h, ui.AltoCampo(ui.CampoMD))
	}
}

// TestLaColumnaDeLaHoraSeCineASusRotulos: si todas las horas de la agenda son de cinco
// letras («10:00») la columna va estrecha (`w-11`) y el título empieza 36 px antes; con
// un «todo el día» en la lista vuelve a los 80 (`w-20`) EN TODAS las filas, para que
// los títulos sigan alineados. La lista de «+N más» del mes no cambia.
//
// VISTO EN ROJO con la columna fija a 80: entre «10:00» y el título quedaban 47 px.
func TestLaColumnaDeLaHoraSeCineASusRotulos(t *testing.T) {
	p := agendaDeMuestra(t)
	grupos := p.porDia("")
	if got := p.anchoHoraAgenda(grupos); got != AnchoHoraCortaAgenda {
		t.Fatalf("con todas las horas en «10:00» la columna mide %v y son %v", got, AnchoHoraCortaAgenda)
	}
	if ancho := ui.Medir("23:59", tema.TextoXS, ui.Medio).Width; ancho > AnchoHoraCortaAgenda {
		t.Fatalf("«23:59» mide %v y no cabe en la columna estrecha de %v", ancho, AnchoHoraCortaAgenda)
	}

	// Una fila montada: el título empieza tras el punto, la hora estrecha y sus huecos.
	w := test.NewWindow(p.Construir())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	fila, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool { _, es := o.(*filaAgenda); return es }).(*filaAgenda)
	if fila == nil {
		t.Fatal("la agenda no tiene filas")
	}
	r := test.WidgetRenderer(fila).(*filaAgendaRenderer)
	quiero := tema.Borde + espacio2 + AnchoBarraAgenda + HuecoFilaCalendario + AnchoHoraCortaAgenda + HuecoFilaCalendario
	if x := r.titulo.Position().X; x != quiero {
		t.Errorf("el título empieza en x = %v y con la hora estrecha son %v", x, quiero)
	}

	// Con un evento de todo el día en la lista, la columna ancha para todas.
	dia := time.Date(2026, 9, 13, 0, 0, 0, 0, time.UTC)
	p.Eventos = append(p.Eventos, ocurrencia("td", "Festivo", dia, dia.AddDate(0, 0, 1), true))
	ordenar(p.Eventos)
	if got := p.anchoHoraAgenda(p.porDia("")); got != AnchoHoraAgenda {
		t.Errorf("con un «todo el día» la columna mide %v y son los %v de siempre", got, AnchoHoraAgenda)
	}

	// Fuera de la agenda (la lista de «+N más»), la de siempre.
	if suelta := p.nuevaFilaAgenda(p.Eventos[0]); suelta.columnaHora() != AnchoHoraAgenda {
		t.Errorf("una fila suelta mide %v de hora y son %v", suelta.columnaHora(), AnchoHoraAgenda)
	}
}

// TestLaAgendaMovilApilaHoraYTituloYUsaSombras comprueba la vista de agenda por debajo de
// `CorteSM`: fila apilada en 2 líneas (`3×24` + rango `inicio – fin` sobre el título),
// relleno de cabecera de 10 px, separación de 6 px entre filas, sombra XS en píldora
// activa y círculo de hoy de 32×32 con sombra XS.
func TestLaAgendaMovilApilaHoraYTituloYUsaSombras(t *testing.T) {
	p := agendaDeMuestra(t)
	hoy := inicioDelDia(time.Now().In(time.UTC), time.UTC)
	p.Cursor = hoy
	p.Eventos = []Ocurrencia{
		ocurrencia("m1", "Revisión semanal", hoy.Add(10*time.Hour), hoy.Add(11*time.Hour), false),
		ocurrencia("m2", "Comida", hoy.Add(13*time.Hour), hoy.Add(14*time.Hour), false),
	}
	w := test.NewWindow(p.Construir())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 788))

	grupo, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool { _, es := o.(*grupoAgenda); return es }).(*grupoAgenda)
	if grupo == nil {
		t.Fatal("la agenda móvil no montó ningún grupo de día")
	}
	rg := test.WidgetRenderer(grupo).(*grupoAgendaRenderer)
	if rg.circuloHoy.Size() != fyne.NewSize(32, 32) {
		t.Errorf("el círculo de hoy mide %v y debe medir 32×32", rg.circuloHoy.Size())
	}
	if rg.sombraHoy == nil {
		t.Error("el círculo de hoy no lleva tema.SombraXS")
	}
	if len(grupo.filas) < 2 {
		t.Fatalf("esperaba 2 filas en hoy y hay %d", len(grupo.filas))
	}
	if hueco := grupo.filas[1].Position().Y - (grupo.filas[0].Position().Y + grupo.filas[0].Size().Height); hueco != espacio1p5 {
		t.Errorf("el hueco entre filas es %v y debe ser %v (6 px)", hueco, espacio1p5)
	}
	rf := test.WidgetRenderer(grupo.filas[0]).(*filaAgendaRenderer)
	if rf.punto.Size() != fyne.NewSize(AnchoBarraAgenda, AltoBarraAgenda) {
		t.Errorf("la barra de color mide %v y debe ser 3×24", rf.punto.Size())
	}
	if rf.titulo.Position().Y <= rf.hora.Position().Y {
		t.Errorf("en móvil el título (y=%v) debe quedar debajo del rango horario (y=%v)", rf.titulo.Position().Y, rf.hora.Position().Y)
	}
	if rf.hora.Position().X != rf.titulo.Position().X {
		t.Errorf("en móvil hora (x=%v) y título (x=%v) deben compartir columna", rf.hora.Position().X, rf.titulo.Position().X)
	}
	if rf.hora.Text == "10:00" {
		t.Errorf("en móvil la hora debería incluir el fin (`10:00 – 11:00`), salió %q", rf.hora.Text)
	}
	pildora, _ := buscarObjeto(w.Content(), func(o fyne.CanvasObject) bool {
		f, es := o.(*pildoraFiltroAgenda)
		return es && f.activa
	}).(*pildoraFiltroAgenda)
	if pildora == nil {
		t.Fatal("falta la píldora de filtro activa")
	}
	rp := test.WidgetRenderer(pildora).(*pildoraFiltroRenderer)
	if rp.sombra == nil || !rp.sombra.Objeto().Visible() {
		t.Error("la píldora activa debe mostrar tema.SombraXS")
	}
}

// TestCapturasDeLaAgenda deja en SYTUE_CAPTURAS la agenda —con eventos, vacía y sin
// coincidencias— a 1280 y a 390, en claro y en oscuro. Sin la variable no hace nada.
func TestCapturasDeLaAgenda(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		for _, m := range []struct {
			nombre string
			tam    fyne.Size
		}{{"escritorio", fyne.NewSize(ventana, altoUtil)}, {"telefono", fyne.NewSize(390, 788)}} {
			for _, escena := range []string{"llena", "vacia", "sin-coincidencias"} {
				p := agendaDeMuestra(t)
				switch escena {
				case "vacia":
					p.Eventos = nil
				case "sin-coincidencias":
					p.consultaAgenda = "zzz"
				}
				w := test.NewWindow(p.Construir())
				w.SetPadded(false)
				w.Resize(m.tam)
				guardar(t, w.Canvas().Capture(), "calendario-agenda-"+escena+"-"+m.nombre+"-"+modo)
				w.Close()
			}
		}
	}
}
