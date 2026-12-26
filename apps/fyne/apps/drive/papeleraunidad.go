// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// dialogoPapelera es `PapeleraDialog` de TeamDrives.tsx: lo que se ha tirado en una unidad
// de equipo, para devolverlo. Solo la abre quien puede escribir en ella.
type dialogoPapelera struct {
	p       *Pantalla
	id      string
	d       *ui.Dialogo
	cuerpo  *fyne.Container
	ancho   float32
	tirados []Elemento // nil, cargando
	fallo   bool
	ocupado bool
}

// abrirPapeleraDeEquipo abre el diálogo y lo devuelve (para el guardián).
func (p *Pantalla) abrirPapeleraDeEquipo() *dialogoPapelera {
	q := p.sec.equipos
	if p.win == nil || q.Abierta == nil {
		return nil
	}
	dp := &dialogoPapelera{p: p, id: q.Abierta.ID, cuerpo: container.NewStack(), ancho: AnchoCuerpoDialogo(ui.DialogoMD, q.Ventana)}
	dp.d = ui.NuevoDialogo(dp.t("trash.title"), dp.cuerpo)
	dp.d.RotuloCerrar = dp.t("ui.close")
	dp.pintar()
	dp.d.Mostrar(p.win.Canvas())
	p.enSegundoPlano(dp.cargar)
	return dp
}

func (dp *dialogoPapelera) t(k string) string { return dp.p.tr.T(k, nil) }

func (dp *dialogoPapelera) cargar() {
	ctx, cancelar := dp.p.ctx()
	defer cancelar()
	papelera, err := dp.p.svc.TeamDriveTrash(ctx, dp.id)
	enHilo(func() {
		dp.tirados, dp.fallo = append([]Elemento{}, DePapelera(papelera)...), err != nil
		dp.pintar()
	})
}

func (dp *dialogoPapelera) pintar() {
	v := dp.p.variante()
	var dentro fyne.CanvasObject
	switch {
	case dp.fallo:
		texto := lineaTexto(ui.Texto(dp.t("trash.errorTitle"), tema.TextoSM, ui.Normal, tema.Color("text-muted", v)), tema.TextoSM)
		dentro = container.NewBorder(nil, nil, texto, ui.NuevoBoton(dp.t("team.retry"), func() {
			dp.fallo, dp.tirados = false, nil
			dp.pintar()
			dp.p.enSegundoPlano(dp.cargar)
		}).Con(ui.Secundario, ui.TallaSM))
	case dp.tirados == nil:
		carga := ui.NuevosBloquesEsqueleto()
		barras := make([]fyne.CanvasObject, 3)
		for i := range barras {
			barras[i] = carga.Bloque(0, 2.25*tema.Rem)
		}
		dentro = carga.Con(container.New(ui.Columna{Hueco: tema.Espacio(2)}, barras...))
	case len(dp.tirados) == 0:
		dentro = container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoParrafo(dp.t("trash.emptyTitle"), tema.TextoBase, ui.SemiNegrita, "text", v).A(dp.ancho),
			ui.NuevoParrafo(dp.t("trash.emptyBody"), tema.TextoSM, ui.Normal, "text-muted", v).A(dp.ancho))
	default:
		filas := make([]fyne.CanvasObject, 0, len(dp.tirados))
		for i, el := range dp.tirados {
			filas = append(filas, dp.fila(el, i > 0, v))
		}
		dentro = container.New(ui.Columna{}, filas...)
	}
	dp.cuerpo.Objects = []fyne.CanvasObject{container.New(&pilaSeparada{separas: []float32{0}, ancho: &dp.ancho}, dentro)}
	dp.cuerpo.Refresh()
	dp.d.Recolocar()
}

func (dp *dialogoPapelera) restaurar(el Elemento) {
	if dp.ocupado {
		return
	}
	dp.ocupado = true
	dp.pintar()
	dp.p.enSegundoPlano(func() {
		ok := dp.p.restaurarEnEquipo(dp.id, el)
		enHilo(func() {
			dp.ocupado = false
			if ok {
				dp.tirados = slices.DeleteFunc(dp.tirados, func(x Elemento) bool { return x.ID == el.ID })
			}
			dp.pintar()
		})
	})
}

// restaurarEnEquipo saca algo de la papelera de una unidad y lo dice. Corre fuera de la
// interfaz.
func (p *Pantalla) restaurarEnEquipo(unidad string, el Elemento) bool {
	ctx, cancelar := p.ctx()
	defer cancelar()
	como, err := p.svc.RestoreTeamDriveItem(ctx, unidad, claseDe(el), el.ID)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("trash.restoreFailed", nil), "")
		return false
	}
	p.avisar(ui.AvisoExito, p.tr.T("trash.restored", i18n.Vars{"name": como}), "")
	p.cargarUnidad()
	return true
}

// fila es uno de los tirados: su tesela, su nombre, lo que ocupa y «Restaurar».
func (dp *dialogoPapelera) fila(el Elemento, filete bool, v tema.Variante) fyne.CanvasObject {
	meta := dp.t("team.folder.label")
	if !el.Carpeta {
		meta = Tamano(dp.p.tr.Locale(), el.Tamano)
	}
	f := &filaTirado{
		tesela:   ui.NuevaTeselaTipo(Extension(el.Nombre), el.Carpeta, ui.TeselaDrive),
		nombre:   ui.Texto(el.Nombre, tema.TextoBase, ui.Medio, tema.Color("text", v)),
		meta:     ui.Texto(meta, tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
		boton:    ui.NuevoBoton(dp.t("trash.restore"), func() { dp.restaurar(el) }).Con(ui.Secundario, ui.TallaSM),
		linea:    canvas.NewRectangle(tema.Color("border", v)),
		completo: el.Nombre,
	}
	f.boton.Inerte = dp.ocupado
	f.linea.Hidden = !filete
	return container.New(f, append(f.tesela.Objetos(), f.linea, f.nombre, f.meta, f.boton)...)
}

type filaTirado struct {
	tesela       *ui.TeselaTipo
	nombre, meta *canvas.Text
	boton        *ui.Boton
	linea        *canvas.Rectangle
	completo     string
}

func (f *filaTirado) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, 2*tema.Espacio(2)+max(f.boton.MinSize().Height, tema.TextoBase.Linea+tema.TextoXS.Linea))
}

func (f *filaTirado) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	f.linea.Move(fyne.NewPos(0, 0))
	f.linea.Resize(fyne.NewSize(t.Width, tema.Borde))
	b := f.boton.MinSize()
	f.boton.Move(fyne.NewPos(t.Width-b.Width, (t.Height-b.Height)/2))
	f.boton.Resize(b)
	f.tesela.Colocar(0, (t.Height-ui.TeselaDrive)/2)
	x := ui.TeselaDrive + tema.Espacio(3)
	y := (t.Height - tema.TextoBase.Linea - tema.TextoXS.Linea) / 2
	ui.Truncar(f.nombre, f.completo, tema.TextoBase, ui.Medio, max(t.Width-b.Width-tema.Espacio(3)-x, 0))
	ui.ColocarTexto(f.nombre, tema.TextoBase, x, y)
	ui.ColocarTexto(f.meta, tema.TextoXS, x, y+tema.TextoBase.Linea)
}
