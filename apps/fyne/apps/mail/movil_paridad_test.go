// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestCabeceraYBusquedaSinBordeYDinamicas(t *testing.T) {
	tr := traductor(t)
	b := NuevaBandeja(tr, "es")
	b.Ahora = reloj()
	b.Titulo, b.Estado = "Recibidos", Listo
	b.Conversaciones = ejemplo()

	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 744))
	w.Canvas().Capture()
	r := b.r

	// Cabecera sin borde inferior y `py-2` por debajo de 768 px.
	if got := r.cabecera.py(390); got != cabListaPYMov {
		t.Errorf("en móvil py = %v y tocaba %v", got, cabListaPYMov)
	}
	w.Resize(fyne.NewSize(1280, 744))
	if got := r.cabecera.py(1280); got != cabListaPYEscr {
		t.Errorf("en escritorio py = %v y tocaba %v", got, cabListaPYEscr)
	}
	// Franja de búsqueda: `py-1.5` sin borde, 48 en escritorio y 56 en táctil.
	if AltoBusqueda != 48 || altoFranjaBusqueda() != 48 {
		t.Errorf("búsqueda en escritorio: %v / %v (tocaba 48)", AltoBusqueda, altoFranjaBusqueda())
	}
	restaurar := ui.TactilDePrueba(true)
	defer restaurar()
	if got := altoFranjaBusqueda(); got != 56 {
		t.Errorf("búsqueda en táctil: %v (tocaba 56)", got)
	}
}

func TestFiltrosConRecuentosSelectedYDifuminado(t *testing.T) {
	tr := traductor(t)
	cs := ejemplo()
	cs[0].Destacada = true
	cs[1].ConAdjunto = true

	b := NuevaBandeja(tr, "es")
	b.Ahora = reloj()
	b.Titulo, b.Estado = "Recibidos", Listo
	conteos := ContarFiltros(cs)
	b.ConteosFiltro = &conteos
	b.Conversaciones = cs
	b.Filtro = FiltroDestacadas

	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(320, 744))
	w.Canvas().Capture()
	r := b.r

	if r.tiraFiltros.Difuminar != "surface" || !r.tiraFiltros.AnchoPropio {
		t.Errorf("tira de filtros: Difuminar=%q AnchoPropio=%v", r.tiraFiltros.Difuminar, r.tiraFiltros.AnchoPropio)
	}
	if r.filtros[0].Cuenta != 1 || r.filtros[1].Cuenta != 1 || r.filtros[2].Cuenta != 1 {
		t.Errorf("recuentos de filtros: %d, %d, %d", r.filtros[0].Cuenta, r.filtros[1].Cuenta, r.filtros[2].Cuenta)
	}
	if !r.filtros[1].Activo || r.filtros[0].Activo {
		t.Error("solo «Destacados» debería estar activo")
	}
	fr := test.WidgetRenderer(r.filtros[1]).(*botonFiltroRenderer)
	if fr.fondo.FillColor != tema.Color("selected", tema.De(fyne.CurrentApp().Settings().ThemeVariant())) {
		t.Errorf("el filtro activo no lleva relleno `selected`: %v", fr.fondo.FillColor)
	}
}

func TestBarraSeleccionDinamicaCasilla24YDifuminado(t *testing.T) {
	tr := traductor(t)
	barra := nuevaBarraSeleccion(tr, &Lote{
		Leer: func() {}, NoLeer: func() {}, Archivar: func() {}, Papelera: func() {},
		Spam: func() {}, Purgar: func() {}, Todas: func() {}, Quitar: func() {},
	})
	barra.Cuantas = 2
	r := test.WidgetRenderer(barra).(*barraSeleccionRenderer)
	if r.tira.Difuminar != "bg-subtle" {
		t.Errorf("tira de selección sin Difuminar=\"bg-subtle\": %q", r.tira.Difuminar)
	}
	if ladoCasillaSeleccion() != ui.LadoEleccion || AltoBarraSeleccionActual() != AltoBarraSeleccion {
		t.Errorf("en escritorio: casilla=%v alto=%v", ladoCasillaSeleccion(), AltoBarraSeleccionActual())
	}

	restaurar := ui.TactilDePrueba(true)
	defer restaurar()
	if ladoCasillaSeleccion() != tema.Espacio(6) {
		t.Errorf("en táctil la casilla mide %v y tocaba 24", ladoCasillaSeleccion())
	}
	if AltoBarraSeleccionActual() <= AltoBarraSeleccion {
		t.Errorf("en táctil el alto (%v) no crece sobre escritorio (%v)", AltoBarraSeleccionActual(), AltoBarraSeleccion)
	}
	barra.Refresh()
	if got := barra.MinSize().Height; got != AltoBarraSeleccionActual() {
		t.Errorf("MinSize de barra en táctil = %v y tocaba %v", got, AltoBarraSeleccionActual())
	}
}

func TestGruposDeFechaPegajososEnBandeja(t *testing.T) {
	ahora := time.Date(2026, 9, 25, 18, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		fecha time.Time
		want  GrupoDeFecha
	}{
		{ahora.Add(-2 * time.Hour), GrupoHoy},
		{ahora.AddDate(0, 0, -1), GrupoAyer},
		{ahora.AddDate(0, 0, -4), GrupoEstaSemana},
		{time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC), GrupoEsteMes},
		{time.Date(2026, 8, 15, 10, 0, 0, 0, time.UTC), GrupoAnteriores},
	} {
		if got := GrupoDeFechaDe(c.fecha, ahora); got != c.want {
			t.Errorf("GrupoDeFechaDe(%v) = %d, quiero %d", c.fecha, got, c.want)
		}
	}

	tr := traductor(t)
	b := NuevaBandeja(tr, "es")
	b.Ahora = func() time.Time { return ahora }
	b.Titulo, b.Estado = "Recibidos", Listo
	b.Conversaciones = AgruparPorHilo([]Mensaje{
		{ID: "1", HiloID: "h1", Asunto: "Hoy 1", Recibido: ahora.Add(-time.Hour)},
		{ID: "2", HiloID: "h2", Asunto: "Ayer 1", Recibido: ahora.AddDate(0, 0, -1)},
		{ID: "3", HiloID: "h3", Asunto: "Antes 1", Recibido: ahora.AddDate(0, -2, 0)},
	})
	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 260))
	w.Canvas().Capture()
	r := b.r

	if len(r.gruposY) != 3 {
		t.Fatalf("esperaba 3 separadores cronológicos y hay %d", len(r.gruposY))
	}
	if r.grupoFijo.Visible() {
		t.Error("arriba del todo el separador pegajoso no debe tapar el primero")
	}
	// Al desplazar más allá del primer grupo, el pegajoso enseña el tramo actual.
	r.lista.ScrollToOffset(r.gruposY[1].y + 10)
	if !r.grupoFijo.Visible() || r.grupoFijo.Texto != tr.T("list.group.yesterday", nil) {
		t.Errorf("pegajoso tras desplazar: visible=%v texto=%q", r.grupoFijo.Visible(), r.grupoFijo.Texto)
	}

	// En vista móvil también salen los separadores cronológicos y el pegajoso al desplazar.
	b.ModoMovil = true
	b.Refresh()
	w.Canvas().Capture()
	if len(r.gruposY) != 3 {
		t.Fatalf("en móvil esperaba 3 separadores cronológicos y hay %d", len(r.gruposY))
	}
	r.lista.ScrollToOffset(r.gruposY[1].y + 10)
	if !r.grupoFijo.Visible() || r.grupoFijo.Texto != tr.T("list.group.yesterday", nil) {
		t.Errorf("pegajoso en móvil tras desplazar: visible=%v texto=%q", r.grupoFijo.Visible(), r.grupoFijo.Texto)
	}
}

func TestFilaDeslizarPulsacionLargaYEtiquetasTopeDos(t *testing.T) {
	restaurar := ui.TactilDePrueba(true)
	defer restaurar()

	f := NuevaFilaConversacion()
	f.T = traductor(t)
	var archivadas, borradas, marcadas int
	f.GestoDerecha = &GestoFila{Accion: "archive", Hacer: func(Conversacion) { archivadas++ }}
	f.GestoIzquierda = &GestoFila{Accion: "trash", Hacer: func(Conversacion) { borradas++ }}
	f.AlMarcar = func() { marcadas++ }
	f.Chips = []Etiqueta{
		{ID: "1", Nombre: "A", Color: "teal"},
		{ID: "2", Nombre: "B", Color: "blue"},
		{ID: "3", Nombre: "C", Color: "amber"},
		{ID: "4", Nombre: "D", Color: "rose"},
	}
	f.Poner(ejemplo()[0], "Sofía", "Asunto", "9:30")
	w := test.NewWindow(f)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, AltoFilaCon(f.Chips, AnchoTextoFila(360))))
	r := test.WidgetRenderer(f).(*filaRenderer)

	// Tope de 2 etiquetas visibles + píldora `+2`.
	if len(r.chips) != 3 || !r.chips[2].esExtra || r.chips[2].texto != "+2" {
		t.Fatalf("chips visibles: %d, último=%+v", len(r.chips), r.chips[len(r.chips)-1])
	}

	// Pulsación larga marca la fila.
	f.TappedSecondary(&fyne.PointEvent{})
	if marcadas != 1 {
		t.Errorf("pulsación larga: marcadas=%d (tocaba 1)", marcadas)
	}

	// Deslizar a la derecha archiva; a la izquierda manda a papelera.
	f.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 120, DY: 0}})
	f.DragEnd()
	if archivadas != 1 || borradas != 0 {
		t.Errorf("deslizar derecha: archivadas=%d borradas=%d", archivadas, borradas)
	}
	f.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: -120, DY: 0}})
	f.DragEnd()
	if archivadas != 1 || borradas != 1 {
		t.Errorf("deslizar izquierda: archivadas=%d borradas=%d", archivadas, borradas)
	}

	// CancelarArrastre descarta la acción antes del DragEnd.
	f.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 120, DY: 0}})
	f.CancelarArrastre()
	f.DragEnd()
	if archivadas != 1 {
		t.Errorf("un arrastre cancelado no debe disparar la acción: archivadas=%d", archivadas)
	}

	// Con selección activa el deslizamiento se inhibe.
	f.SeleccionActiva = true
	f.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 120, DY: 0}})
	f.DragEnd()
	if archivadas != 1 {
		t.Errorf("con selección activa no debe archivar al deslizar: archivadas=%d", archivadas)
	}
}

func TestLectorMovilMuelleConPosponerYTarjetasPlanas(t *testing.T) {
	tr := traductor(t)
	x := NuevoLector(tr, "es")
	x.Ahora = reloj()
	conv := ejemplo()[0]
	conv.Mensajes = append(conv.Mensajes, ejemplo()[1].Mensajes[0])
	conv.Total = len(conv.Mensajes)
	x.Estado, x.Conversacion = Listo, conv
	x.AlOriginal = func(Mensaje) {}
	x.Acciones = &Acciones{
		Archivar: func(Conversacion) {},
		Posponer: func(Conversacion, time.Time) {},
		Papelera: func(Conversacion) {},
		Destacar: func(Conversacion) {},
	}
	w := test.NewWindow(x)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 800))
	x.Refresh()
	w.Canvas().Capture()

	r := test.WidgetRenderer(x).(*lectorRenderer)
	if r.barra.Visible() {
		t.Error("por debajo de 768 px la barra superior debe estar oculta")
	}
	if r.dock == nil || !r.dock.Visible() || len(r.dock.Objects) != 6 {
		t.Fatalf("muelle de pulgar: dock=%v hijos=%d (esperaba 6 con Posponer y «Más acciones»)", r.dock, len(r.dock.Objects))
	}
	if r.dockFondo.Size().Height != AltoDockMovil {
		t.Errorf("altura del muelle = %v, tocaba %v", r.dockFondo.Size().Height, AltoDockMovil)
	}
	// Tarjetas: planas en <640, AvatarMD (40 px) siempre, y el último oculta Responder/Reenviar.
	tarjetas := r.tarjetas()
	if len(tarjetas) != 2 {
		t.Fatalf("esperaba 2 tarjetas y hay %d", len(tarjetas))
	}
	anterior, ultima := tarjetas[0], tarjetas[1]
	if !ultima.plana() || ultima.bordeX() != 0 || ultima.margenX() != tema.Espacio(4) {
		t.Errorf("tarjeta móvil no es plana: plana=%v bordeX=%v margenX=%v", ultima.plana(), ultima.bordeX(), ultima.margenX())
	}
	if anterior.talla() != ui.AvatarMD || ultima.talla() != ui.AvatarMD {
		t.Errorf("avatar de tarjeta: plegada=%v desplegada=%v (ambas AvatarMD)", anterior.talla(), ultima.talla())
	}
	if anterior.EsUltimo || !ultima.EsUltimo {
		t.Errorf("EsUltimo: anterior=%v ultima=%v", anterior.EsUltimo, ultima.EsUltimo)
	}
	trUlt := test.WidgetRenderer(ultima).(*tarjetaRenderer)
	if len(trUlt.pie.Objects) != 1 {
		t.Errorf("la última tarjeta debe ocultar Responder/Reenviar y dejar solo Original: %d botones", len(trUlt.pie.Objects))
	}
	trAnt := test.WidgetRenderer(anterior).(*tarjetaRenderer)
	if len(trAnt.pie.Objects) != 3 {
		t.Errorf("una tarjeta anterior debe conservar Responder, Reenviar y Original: %d botones", len(trAnt.pie.Objects))
	}
}

func TestRedactorPieEnvuelveYDianasTactiles44(t *testing.T) {
	// Pie del redactor: una fila en escritorio, envuelve en móvil con `max-md:flex-1`.
	herr := []fyne.CanvasObject{
		ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaMD),
		ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaMD),
		ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaMD),
		ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaMD),
	}
	guardar := ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaMD)
	enviar := ui.NuevoBoton("Enviar", nil).Con(ui.Primario, ui.TallaMD)
	pie := &pieRedactor{
		ancho:     300,
		izquierda: herr,
		derecha:   []fyne.CanvasObject{guardar, enviar},
		estirar:   []fyne.CanvasObject{enviar},
	}
	caja := container.New(pie, append(append([]fyne.CanvasObject(nil), herr...), guardar, enviar)...)
	w := test.NewWindow(caja)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 200))
	alto := pie.MinSize(caja.Objects).Height
	caja.Resize(fyne.NewSize(300, alto))
	pie.Layout(caja.Objects, fyne.NewSize(300, alto))

	if enviar.Position().Y <= herr[0].Position().Y {
		t.Errorf("en móvil el pie no ha envuelto: herr.Y=%v enviar.Y=%v", herr[0].Position().Y, enviar.Position().Y)
	}
	if enviar.Size().Width <= enviar.MinSize().Width {
		t.Errorf("en móvil «Enviar» no se estira (`max-md:flex-1`): ancho=%v min=%v", enviar.Size().Width, enviar.MinSize().Width)
	}

	// Dianas táctiles de 44 px en CC/CCO y el aspa de quitar adjunto.
	restaurar := ui.TactilDePrueba(true)
	defer restaurar()
	cc := nuevoBotonTexto("CC / CCO", func() {})
	if cc.MinSize().Height < 44 {
		t.Errorf("CC/CCO en táctil mide %v de alto (mínimo 44)", cc.MinSize().Height)
	}
	adj := nuevaFichaAdjunto("contrato.pdf", "12 KB", "Quitar", func() {})
	if adj.MinSize().Height < 44 {
		t.Errorf("ficha de adjunto en táctil mide %v de alto (mínimo 44)", adj.MinSize().Height)
	}
	test.WidgetRenderer(adj)
	adj.Resize(adj.MinSize())
	if adj.aspa.Size().Width < 44 || adj.aspa.Size().Height < 44 {
		t.Errorf("aspa de adjunto en táctil mide %v (mínimo 44×44)", adj.aspa.Size())
	}
}

// TestBarraMovilLlevaLeerTodoYVaciarSinDuplicar vigila la paridad con `mobileBarActions`
// de MailApp.tsx: «Marcar todo como leído» y «Vaciar carpeta» van en la barra superior
// móvil (no duplicados junto a las categorías) y se ocultan en detalle, búsqueda o Ajustes.
func TestBarraMovilLlevaLeerTodoYVaciarSinDuplicar(t *testing.T) {
	tr := traductor(t)
	p := NuevaPantalla(tr, "es")
	p.Bandeja.Estado = Listo
	p.Bandeja.Rol = "trash"
	p.Bandeja.ConLeerTodo, p.Bandeja.ConVaciar = true, true
	leidos, vaciados := 0, 0
	p.Bandeja.AlLeerTodo = func() { leidos++ }
	p.Bandeja.AlVaciar = func() { vaciados++ }

	w := test.NewTempWindow(t, p.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))
	p.Refrescar()

	if len(p.Movil.Acciones) != 2 || p.Movil.Acciones[0] != p.accionLeerTodo || p.Movil.Acciones[1] != p.accionVaciar {
		t.Fatalf("acciones móviles = %d; esperaba [accionLeerTodo, accionVaciar]", len(p.Movil.Acciones))
	}
	test.Tap(p.accionLeerTodo)
	test.Tap(p.accionVaciar)
	if leidos != 1 || vaciados != 1 {
		t.Fatalf("pulsaciones: leidos=%d vaciados=%d", leidos, vaciados)
	}
	// En búsqueda móvil y en detalle se ocultan.
	test.Tap(p.btnBuscarMovil)
	if len(p.Movil.Acciones) != 0 {
		t.Errorf("en búsqueda móvil siguen %d acciones en la barra", len(p.Movil.Acciones))
	}
	test.Tap(p.Bandeja.r.cerrarBusqueda)
	if len(p.Movil.Acciones) != 2 {
		t.Errorf("al cerrar búsqueda móvil no vuelven las acciones: %d", len(p.Movil.Acciones))
	}
	p.DetalleAbierto(true)
	if len(p.Movil.Acciones) != 0 {
		t.Errorf("en detalle siguen %d acciones en la barra", len(p.Movil.Acciones))
	}
	p.DetalleAbierto(false)
	p.Ajustes = &PaginaAjustes{T: tr}
	p.Refrescar()
	if len(p.Movil.Acciones) != 0 {
		t.Errorf("en Ajustes siguen %d acciones en la barra", len(p.Movil.Acciones))
	}
}

// TestDesplazamientoMovilFluidoSobreFilasYReciclado vigila la fluidez del desplazamiento
// vertical en móvil sobre filas con gestos de deslizamiento: arranca sin quedarse
// bloqueado 10 dp, no se corta cuando `widget.List` recicla la fila que inició el gesto
// a mitad del arrastre o de la inercia, y actualiza el separador pegajoso.
func TestDesplazamientoMovilFluidoSobreFilasYReciclado(t *testing.T) {
	restaurar := ui.TactilDePrueba(true)
	defer restaurar()

	ahora := time.Date(2026, 9, 15, 14, 0, 0, 0, time.UTC)
	ms := make([]Mensaje, 0, 40)
	for i := range 40 {
		fecha := ahora.Add(-time.Duration(i) * time.Minute)
		if i >= 10 {
			fecha = ahora.AddDate(0, 0, -1).Add(-time.Duration(i) * time.Minute)
		}
		if i >= 22 {
			fecha = ahora.AddDate(0, 0, -5).Add(-time.Duration(i) * time.Minute)
		}
		ms = append(ms, Mensaje{
			ID:       "m" + numero(i+1),
			HiloID:   "h" + numero(i+1),
			Asunto:   "Correo " + numero(i+1),
			De:       []Direccion{{Nombre: "Ana", Correo: "ana@sytue.eu"}},
			Recibido: fecha,
		})
	}
	tr := traductor(t)
	b := NuevaBandeja(tr, "es")
	b.Ahora = func() time.Time { return ahora }
	b.ModoMovil = true
	b.Titulo, b.Estado = "Recibidos", Listo
	b.Conversaciones = AgruparPorHilo(ms)
	disparos := 0
	b.GestoDerecha = &GestoFila{Accion: "archive", Hacer: func(Conversacion) { disparos++ }}
	b.GestoIzquierda = &GestoFila{Accion: "trash", Hacer: func(Conversacion) { disparos++ }}

	w := test.NewTempWindow(t, b)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 420))
	w.Canvas().Capture()

	// Tomar la primera fila visible (la que recibe el dedo al empezar a desplazar).
	var fila *FilaConversacion
	for f := range b.filas {
		if fila == nil || f.Conv.HiloID < fila.Conv.HiloID {
			fila = f
		}
	}
	if fila == nil {
		t.Fatal("no hay filas pintadas en la bandeja móvil")
	}
	hiloInicial := fila.Conv.HiloID
	r := b.r

	// 1) Un movimiento vertical claro (6 dp) desplaza inmediatamente sin retener 10 dp.
	fila.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 0, DY: -6}})
	if off := r.lista.GetScrollOffset(); off <= 0 {
		t.Fatalf("arrastre vertical de 6 dp bloqueado: offset=%v", off)
	}

	// 2) Desplazar más allá de una pantalla entera para que la fila se recicle a mitad
	// del arrastre: el gesto vertical sigue vivo y un paso corto de cola de inercia (-5 dp)
	// sigue moviendo la lista sin volver a bloquearse.
	for range 45 {
		fila.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 0, DY: -20}})
	}
	if off := r.lista.GetScrollOffset(); off < 420 {
		t.Fatalf("esperaba desplazar más de una pantalla (offset=%v)", off)
	}
	// Bajo `-race`, `sync.Pool` de widget.List puede descartar celdas al azar; si esta
	// fila aún no se ha reciclado, simular el reciclado explícitamente con `Poner`.
	if fila.Conv.HiloID == hiloInicial {
		otra := b.Conversaciones[20]
		fila.Poner(otra, "Ana", otra.Ultimo.Asunto, "11 sept")
	}
	antes := r.lista.GetScrollOffset()
	fila.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 0, DY: -5}})
	despues := r.lista.GetScrollOffset()
	if despues-antes < 4 {
		t.Fatalf("tras reciclar la fila el impulso se cortó: antes=%v despues=%v", antes, despues)
	}
	if fila.desplazaX != 0 {
		t.Errorf("un desplazamiento vertical desplazó la fila en X (%v)", fila.desplazaX)
	}
	if !r.grupoFijo.Visible() {
		t.Error("tras desplazar en móvil el separador cronológico pegajoso debe seguir visible")
	}

	// 3) DragEnd cierra el desplazamiento sin disparar gestos horizontales.
	fila.DragEnd()
	if disparos != 0 {
		t.Errorf("un desplazamiento vertical disparó %d acciones de deslizamiento", disparos)
	}
}
