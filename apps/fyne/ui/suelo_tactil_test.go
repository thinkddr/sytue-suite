// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Los «ROJO DEDUCIDO» de las pruebas salen de leer el código anterior: aún no se han visto
// fallar.

// TestElEnlaceConDianaLlegaA44SinEncogerSuSangria: `ConDiana` crece por la sangría, respeta
// la que ya fuera mayor y con el ratón no toca nada.
//
// ROJO DEDUCIDO con la línea a pelo: 14 el de `text-xs`.
func TestElEnlaceConDianaLlegaA44SinEncogerSuSangria(t *testing.T) {
	enlace := func(sangria float32) float32 {
		e := NuevoEnlace("Reintentar", tema.TextoXS, Normal, "text", nil)
		e.Sangria = sangria
		return MedidaEnlace(e.ConDiana()).Height
	}
	restaurar := TactilDePrueba(false)
	if got := enlace(4); got != tema.TextoXS.Linea+8 {
		t.Errorf("con el ratón mide %v", got)
	}
	restaurar()
	t.Cleanup(TactilDePrueba(true))
	if got := enlace(4); got != SueloTactilBarra {
		t.Errorf("con el dedo mide %v y el suelo son 44", got)
	}
	if got := enlace(20); got != tema.TextoXS.Linea+40 {
		t.Errorf("con 20 de sangría mide %v: la encoge", got)
	}
}

// TestElBotonDeIconoNoBajaDe44ConElDedo: el `pointer-coarse:min-h/min-w-[max(44px,2.75rem)]`
// que IconButton.tsx pone en sus tres tallas. Con el ratón, cada una mide lo suyo.
//
// ROJO DEDUCIDO sin el SueloTactil de MedidaBotonIcono: 24, 28 y 32 también con el dedo,
// en los más de cien botones de las quince apps que no lo ponían a mano.
func TestElBotonDeIconoNoBajaDe44ConElDedo(t *testing.T) {
	for _, lado := range []float32{LadoIconoSM, LadoIconoMD, LadoIconoLG} {
		b := NuevoBotonIcono(iconos.Cerrar, "Cerrar", nil)
		b.Lado = lado
		restaurar := TactilDePrueba(false)
		if got := b.MinSize(); got != fyne.NewSquareSize(lado) {
			t.Errorf("con el ratón, el de %v mide %v", lado, got)
		}
		TactilDePrueba(true)
		if got := b.MinSize(); got != fyne.NewSquareSize(SueloTactilBarra) {
			t.Errorf("con el dedo, el de %v mide %v y el suelo son 44", lado, got)
		}
		// Lo que en la web no es un IconButton trae ya su medida para el dedo.
		b.SinSuelo = true
		if got := b.MinSize(); got != fyne.NewSquareSize(lado) {
			t.Errorf("con SinSuelo, el de %v mide %v", lado, got)
		}
		restaurar()
	}
}

// TestElAspaDelAvisoLlegaA44SinEstrecharElTexto: la diana crece hacia los márgenes de la
// tarjeta (`pointer-coarse:-mx-2 pointer-coarse:mt-0`), así que el texto se reparte igual
// con el dedo que con el ratón y el aspa no se sale de la tarjeta. Y «Deshacer», que dura
// diez segundos, también tiene su zona de 44.
//
// ROJO DEDUCIDO con el aspa de 28 y la acción a la altura de su línea.
func TestElAspaDelAvisoLlegaA44SinEstrecharElTexto(t *testing.T) {
	defer TactilDePrueba(false)()
	conRaton := anchoTextoAviso(AnchoPilaAvisos)
	TactilDePrueba(true)
	if got := anchoTextoAviso(AnchoPilaAvisos); got != conRaton {
		t.Errorf("con el dedo el texto mide %v y con el ratón %v", got, conRaton)
	}

	a := NuevoAviso(AvisoExito, "Conversación archivada", "")
	a.RotuloAccion, a.AlPulsarAccion = "Deshacer", func() {}
	w := test.NewWindow(a)
	defer w.Close()
	m := MedidaAviso(a, AnchoPilaAvisos)
	a.Resize(m)
	test.WidgetRenderer(a).Layout(m)
	p, s := a.aspa.Position(), a.aspa.Size()
	if s.Width < SueloTactilBarra || s.Height < SueloTactilBarra {
		t.Errorf("el aspa mide %v", s)
	}
	if p.X < 0 || p.Y < 0 || p.X+s.Width > m.Width || p.Y+s.Height > m.Height {
		t.Errorf("el aspa va de %v con %v y se sale de la tarjeta de %v", p, s, m)
	}
	if got := a.accion.Size().Height; got < SueloTactilBarra {
		t.Errorf("la zona de «Deshacer» mide %v de alto", got)
	}

	// Un aviso de un solo título crece lo justo para el aspa, no los 4 del `mt-1` además.
	solo := MedidaAviso(NuevoAviso(AvisoExito, "Guardado", ""), AnchoPilaAvisos).Height
	if quiero := max(2*margenYAviso+tema.TextoBase.Linea, SueloTactilBarra) + 2*tema.Borde; solo != quiero {
		t.Errorf("un aviso de solo título mide %v con el dedo y son %v", solo, quiero)
	}
}

// TestLaAccionDelLateralLlegaA44SinCrecerSuEncabezado: SIDEBAR_ACTION_CLASS con el dedo.
// El botón sobresale lo mismo por arriba que por abajo (`-my-2.5`) y el encabezado mide lo
// de siempre; en una fila, el rótulo y el contador le dejan sus 44.
//
// ROJO DEDUCIDO con MedidaAccionLateral en 24 y el `pr-9` también con el dedo.
func TestLaAccionDelLateralLlegaA44SinCrecerSuEncabezado(t *testing.T) {
	defer TactilDePrueba(false)()
	s := NuevaSeccionLateral("Carpetas")
	a := NuevaAccionLateral("Gestionar carpetas", iconoFalso(), nil)
	s.Acciones = []fyne.CanvasObject{a}
	conRaton := AltoEncabezadoSeccion(s)

	TactilDePrueba(true)
	if got := AltoEncabezadoSeccion(s); got != conRaton {
		t.Errorf("con el dedo el encabezado mide %v y con el ratón %v", got, conRaton)
	}
	w := test.NewWindow(s)
	defer w.Close()
	tam := fyne.NewSize(AnchoUtilMenu, s.MinSize().Height)
	s.Resize(tam)
	test.WidgetRenderer(s).Layout(tam)
	if got := a.Size(); got != fyne.NewSquareSize(SueloTactilBarra) {
		t.Fatalf("la acción mide %v", got)
	}
	linea := conRaton - tema.Espacio(1) - tema.Espacio(1.5)
	if centro, quiero := a.Position().Y+a.Size().Height/2, tema.Espacio(1)+linea/2; centro != quiero {
		t.Errorf("la acción va centrada en %v y su línea en %v", centro, quiero)
	}

	f := NuevaFilaLateral("Recibidos", nil, nil)
	f.Contador = "3"
	f.Accion = NuevaAccionLateral("Actualizar", iconoFalso(), nil)
	f.Resize(fyne.NewSize(AnchoUtilMenu, MedidaFilaLateral(f).Height))
	r := test.WidgetRenderer(f).(*filaRenderer)
	r.Layout(f.Size())
	if der := r.contador.Position().X + r.contador.Size().Width; der > f.Accion.Position().X {
		t.Errorf("el contador acaba en %v, bajo la acción, que empieza en %v", der, f.Accion.Position().X)
	}
}

// TestElAsistenteNoSaltaAlHacersePulsableUnPaso: la barra mide sus 44 desde el primer paso,
// el paso hecho es una diana de 44 con el círculo en su centro, y cinco pasos caben en el
// ancho de un diálogo de teléfono.
//
// ROJO DEDUCIDO con la barra de 28 y con el filete de 16 también en el teléfono.
func TestElAsistenteNoSaltaAlHacersePulsableUnPaso(t *testing.T) {
	defer TactilDePrueba(true)()
	const ancho = 288
	p := NuevosPasos("Empezar", "Tu organización", "Tu equipo", "Facturación", "Listo")
	p.Ventana, p.AlElegir = 320, func(int) {}
	w := test.NewWindow(p)
	defer w.Close()
	for actual := range p.Titulos {
		p.Actual = actual
		if got := p.MinSize().Height; got != SueloTactilBarra {
			t.Errorf("en el paso %d la barra mide %v", actual+1, got)
		}
		p.Resize(fyne.NewSize(ancho, AltoPasos()))
		p.Refresh()
		fin := float32(0)
		for i, m := range p.marcas {
			if m.Position().X < fin-0.01 {
				t.Errorf("en el paso %d, la marca %d empieza en %v y la anterior acaba en %v", actual+1, i+1, m.Position().X, fin)
			}
			fin = m.Position().X + m.Size().Width
			if i < actual && m.Size().Width < SueloTactilBarra {
				t.Errorf("en el paso %d, volver al %d mide %v", actual+1, i+1, m.Size().Width)
			}
			c := test.WidgetRenderer(m).(*marcaRenderer).fondo
			if centro := c.Position().X + LadoCirculoPaso/2; centro-m.Size().Width/2 > 0.01 || m.Size().Width/2-centro > 0.01 {
				t.Errorf("el círculo del paso %d va en %v y su diana mide %v", i+1, centro, m.Size().Width)
			}
		}
		if fin > ancho+0.01 {
			t.Errorf("en el paso %d la barra acaba en %v y el diálogo deja %v", actual+1, fin, float32(ancho))
		}
	}
}

// TestLasMigasLleganA44SinCrecerSuLinea: en Migas.tsx, `pointer-coarse:-my-[7px]` y
// `pointer-coarse:py-[11px]`: cada segmento sobresale lo mismo por arriba que por abajo y
// la ruta mide lo de siempre, así que la cabecera del explorador no cambia.
//
// ROJO DEDUCIDO con el segmento a la altura de su línea.
func TestLasMigasLleganA44SinCrecerSuLinea(t *testing.T) {
	defer TactilDePrueba(false)()
	m := NuevasMigas("Ruta", []string{"Mi unidad", "Contratos"}, nil)
	conRaton := MedidaMigas(m)
	TactilDePrueba(true)
	if got := MedidaMigas(m); got != conRaton {
		t.Errorf("con el dedo la ruta mide %v y con el ratón %v", got, conRaton)
	}
	m.Resize(conRaton)
	test.WidgetRenderer(m).Layout(conRaton)
	for i, s := range m.segmentos {
		if got := s.Size().Height; got != SueloTactilBarra {
			t.Errorf("el segmento %d mide %v de alto", i, got)
		}
		if centro := s.Position().Y + s.Size().Height/2; centro != conRaton.Height/2 {
			t.Errorf("el segmento %d va centrado en %v y la ruta en %v", i, centro, conRaton.Height/2)
		}
	}
}

// TestElEditarDelResumenLlegaA44SinMoverSuRotulo: la zona del «Editar» crece hacia el aire
// de su fila y el rótulo —que empieza donde empieza ella y va centrado en su alto— se
// queda donde estaba; dos filas seguidas no se la disputan.
//
// ROJO DEDUCIDO con la zona del tamaño del rótulo: 36×16.
func TestElEditarDelResumenLlegaA44SinMoverSuRotulo(t *testing.T) {
	defer TactilDePrueba(false)()
	r := NuevoResumen(nil,
		FilaResumen{Clave: "Dominio", Valor: "ejemplo.es", AlEditar: func() {}},
		FilaResumen{Clave: "Personas", Valor: "12", AlEditar: func() {}},
	)
	r.RotuloEditar, r.Ventana = "Editar", 375
	coloca := func() (x, centro float32) {
		m := MedidaResumen(r, 343)
		r.Resize(m)
		test.WidgetRenderer(r).Layout(m)
		e := r.editar[0]
		return e.Position().X, e.Position().Y + e.Size().Height/2
	}
	x, centro := coloca()
	TactilDePrueba(true)
	if x1, c1 := coloca(); x1 != x || c1 != centro {
		t.Errorf("con el dedo el rótulo pasa de (%v, %v) a (%v, %v)", x, centro, x1, c1)
	}
	for i, e := range r.editar {
		if s := e.Size(); s.Width < SueloTactilBarra || s.Height < SueloTactilBarra {
			t.Errorf("la zona del «Editar» %d mide %v", i, s)
		}
		if der := e.Position().X + e.Size().Width; der > 343 {
			t.Errorf("la zona del «Editar» %d acaba en %v, fuera de la caja", i, der)
		}
	}
	if fin, empieza := r.editar[0].Position().Y+r.editar[0].Size().Height, r.editar[1].Position().Y; fin > empieza {
		t.Errorf("la zona de la primera fila acaba en %v y la de la segunda empieza en %v", fin, empieza)
	}
}

// TestLasMuestrasDelAvatarMiden44EnLaHoja: en el teléfono el menú de la foto es una hoja a
// todo el ancho (`max-md:w-full`) y sus seis colores miden 44 (`max-md:h-11`); en
// escritorio siguen en 28 dentro de los 224.
//
// ROJO DEDUCIDO con las muestras de 28 en los dos.
func TestLasMuestrasDelAvatarMiden44EnLaHoja(t *testing.T) {
	s := NuevoSelectorAvatar(NuevoAvatar("Ana Ruiz").Con(AvatarLG))
	s.RotuloAnadir, s.RotuloColores, s.RotuloSubir = "Añadir foto", "Colores predefinidos", "Subir una foto…"
	w := test.NewWindow(s)
	defer w.Close()
	for _, c := range []struct{ ventana, lado float32 }{{360, SueloTactilBarra}, {1280, LadoBotonCamara}} {
		w.Resize(fyne.NewSize(c.ventana, 800))
		s.abrir()
		encima := w.Canvas().Overlays().Top()
		if encima == nil {
			t.Fatalf("a %v no se abre el menú", c.ventana)
		}
		hay := 0
		for _, o := range test.LaidOutObjects(encima) {
			if m, es := o.(*muestraAvatar); es {
				hay++
				if m.Size() != fyne.NewSquareSize(c.lado) {
					t.Errorf("a %v la muestra mide %v y son %v", c.ventana, m.Size(), c.lado)
				}
			}
		}
		if hay != len(ColoresAvatar) {
			t.Errorf("a %v hay %d muestras y son %d", c.ventana, hay, len(ColoresAvatar))
		}
		w.Canvas().Overlays().Remove(encima)
	}
}

// TestLaCasillaSinEtiquetaCreceConElDedo: `h-4 w-4 pointer-coarse:h-6 pointer-coarse:w-6` de
// las listas de Drive. Con ratón, o sin LadoDedo, sigue en 16; con el dedo mide 24 y va
// centrada en la diana que le den.
//
// EN ROJO, deducido leyendo y sin ejecutar: sin LadoDedo se dibujaba siempre a 16.
func TestLaCasillaSinEtiquetaCreceConElDedo(t *testing.T) {
	for _, c := range []struct {
		tactil         bool
		pedido, quiero float32
	}{{false, LadoEleccionDedo, 16}, {true, 0, 16}, {true, LadoEleccionDedo, 24}} {
		quitar := TactilDePrueba(c.tactil)
		e := NuevaCasilla("Seleccionar informe.pdf", nil)
		e.SinEtiqueta, e.LadoDedo = true, c.pedido
		r := e.CreateRenderer().(*eleccionRenderer)
		if r.pieza.lado != c.quiero || e.MinSize().Width != c.quiero {
			t.Errorf("tactil %v y LadoDedo %v: dibuja %v y pide %v; quiero %v", c.tactil, c.pedido, r.pieza.lado, e.MinSize().Width, c.quiero)
		}
		r.Layout(fyne.NewSquareSize(44))
		if got, quiero := r.pieza.tic.Objeto().Position(), fyne.NewSquareOffsetPos((44-c.quiero)/2); got != quiero {
			t.Errorf("tactil %v y LadoDedo %v: en 44 va en %v; centrada es %v", c.tactil, c.pedido, got, quiero)
		}
		quitar()
	}
}
