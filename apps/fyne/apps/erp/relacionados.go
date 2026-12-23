// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"errors"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Lo que apunta a un registro (`Relacionados.tsx`)
//
// Las facturas, los pedidos y las tareas de un cliente, desde su ficha. Sale del catálogo:
// cualquier campo de relación hacia este modelo. Plegado y sin pedir nada hasta que se abre.

// PorClaseRelacionados es cuántos se enseñan de cada clase; para el resto está su lista.
const PorClaseRelacionados = 5

// apunta es un campo del catálogo que apunta al modelo de la ficha.
type apunta struct {
	modelo Modelo
	campo  Campo
}

// queApuntanA son los campos de `modelos` que apuntan a `clave`.
func queApuntanA(clave string, modelos []Modelo) []apunta {
	var out []apunta
	for _, m := range modelos {
		for _, c := range m.Campos {
			if c.Tipo == api.ERPRelacion && c.Modelo == clave {
				out = append(out, apunta{m, c})
			}
		}
	}
	return out
}

// grupoRelacionado son los de una clase.
type grupoRelacionado struct {
	apunta
	registros []Registro
	hayMas    bool
}

// Relacionados es el bloque de la ficha.
type Relacionados struct {
	pares   []apunta
	abierto bool
	// listo: ya ha contestado; grupos, lo que hay, solo lo que tiene algo.
	listo   bool
	grupos  []grupoRelacionado
	fallo   string
	AlAbrir func(modelo, id string)
	// AlVerTodos abre la lista de ese modelo acotada a este registro.
	AlVerTodos func(Modelo, FiltroCampo)
	alPlegar   func()
}

// engancharRelacionados prepara el bloque, si el catálogo tiene quien le apunte.
func (p *Pantalla) engancharRelacionados(f *Ficha) {
	if p.svc == nil || f.Registro == nil || f.EnPapelera {
		return
	}
	pares := queApuntanA(f.Modelo.Clave, p.modelosVisibles())
	if len(pares) == 0 {
		return
	}
	x := &Relacionados{pares: pares, AlAbrir: p.abrirRegistro}
	x.AlVerTodos = func(m Modelo, filtro FiltroCampo) {
		p.dejarFicha(func() { p.abrirCon(m, filtro) })
	}
	x.alPlegar = func() {
		x.abierto = !x.abierto
		if x.abierto && !x.listo {
			p.cargarRelacionados(f, x)
		}
		p.Repintar()
	}
	f.Relacionados = x
}

func (p *Pantalla) cargarRelacionados(f *Ficha, x *Relacionados) {
	id := f.Registro.ID
	x.fallo = ""
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		var grupos []grupoRelacionado
		var fallo error
		for _, a := range x.pares {
			pag, err := p.svc.ListarCon(ctx, a.modelo.Clave, api.ERPFiltro{Campo: a.campo.Clave, Valor: id, Limite: PorClaseRelacionados})
			if e, es := errors.AsType[*api.Error](err); es && (e.Status == http.StatusForbidden || e.Status == http.StatusNotFound) {
				continue // un módulo apagado o sin permiso no es un fallo: no hay nada suyo que enseñar
			}
			if err != nil {
				fallo = err
				break
			}
			if len(pag.Registros) > 0 {
				grupos = append(grupos, grupoRelacionado{a, pag.Registros, pag.Siguiente != ""})
			}
		}
		enHilo(func() {
			if fallo != nil {
				x.fallo = MensajeDeError(fallo, p.tr)
			} else {
				x.grupos, x.listo = grupos, true
			}
			if p.esta(f) {
				p.Repintar()
			}
		})
	})
}

// seccionRelacionados es el bloque plegable de la ficha: `border-t pt-4`.
func (f *Ficha) seccionRelacionados(v tema.Variante) (fyne.CanvasObject, float32) {
	x, ancho := f.Relacionados, f.anchoCampos()
	hijos := []fyne.CanvasObject{fileteEn(v), espacio(SeguimientoPT)}
	flecha := iconos.ChevronDerecha
	if x.abierto {
		flecha = iconos.ChevronAbajo
	}
	titulo := ui.NuevaFilaPulsable(f.t("related.title"), container.New(ui.Fila{Hueco: HuecoDos},
		iconos.Trazo(flecha, 14, "text-muted", v).Objeto(),
		ui.NuevoRotulo(f.t("related.title"), tema.TextoSM, ui.SemiNegrita, "text")), x.alPlegar)
	titulo.SinRelleno, titulo.AltoMinimo = true, ui.SueloTactil(tema.TextoSM.Linea+HuecoUno)
	hijos = append(hijos, titulo)
	switch {
	case !x.abierto:
	case x.fallo != "":
		hijos = append(hijos, espacio(tema.Espacio(3)), avisoEn(x.fallo, ui.AyudaPeligro, ancho))
	case !x.listo:
		b := ui.NuevosBloquesEsqueleto()
		hijos = append(hijos, espacio(tema.Espacio(3)), b.Con(b.BloqueFraccion(1, 4*tema.Rem)))
	case len(x.grupos) == 0:
		vacio := ui.NuevoVacio(f.t("related.empty"), "")
		vacio.Compacto = true
		hijos = append(hijos, vacio)
	default:
		for _, g := range x.grupos {
			hijos = append(hijos, espacio(tema.Espacio(3)), f.grupoRelacionado(v, g, ancho))
		}
	}
	o := columna(0, hijos...)
	return o, ui.AltoA(o, ancho)
}

func (f *Ficha) grupoRelacionado(v tema.Variante, g grupoRelacionado, ancho float32) fyne.CanvasObject {
	x := f.Relacionados
	rotulo, veces := g.modelo.Etiqueta, 0
	for _, a := range x.pares {
		if a.modelo.Clave == g.modelo.Clave {
			veces++
		}
	}
	if veces > 1 { // dos campos hacia el mismo sitio (origen y destino): el modelo solo no lo dice
		rotulo += " · " + g.campo.Etiqueta
	}
	filas := make([]fyne.CanvasObject, len(g.registros))
	for i, r := range g.registros {
		var der []fyne.CanvasObject
		if r.Ref != "" && r.Ref != NombreDe(r) {
			der = append(der, ui.NuevoRotulo(r.Ref, tema.TextoXS, ui.Mono, "text-muted"))
		}
		if r.Estado != "" {
			der = append(der, ui.NuevaInsignia(RotuloEstado(g.modelo, r.Estado), tonosEstado[Tono(r.Estado)]))
		}
		alto := ui.SueloTactil(tema.TextoSM.Linea + tema.Espacio(3))
		fila := ui.NuevaFilaPulsable(NombreDe(r), conAire(alto, tema.TextoSM, extremos(ancho, func(libre float32) fyne.CanvasObject {
			return parrafoEn(NombreDe(r), tema.TextoSM, ui.Normal, "text", v, libre)
		}, der...)), func() { x.AlAbrir(g.modelo.Clave, r.ID) })
		fila.SinRelleno, fila.AltoMinimo = true, alto
		filas[i] = fila
	}
	hijos := []fyne.CanvasObject{
		parrafoEn(rotulo, tema.TextoXS, ui.SemiNegrita, "text-muted", v, ancho), espacio(HuecoUno), listaConFiletes(v, filas...),
	}
	if g.hayMas {
		todos := ui.NuevoBoton(f.tr.T("related.all", i18n.Vars{"name": g.modelo.Etiqueta}), func() {
			x.AlVerTodos(g.modelo, FiltroCampo{Campo: g.campo.Clave, Valor: f.Registro.ID, Texto: NombreDe(*f.Registro)})
		}).Con(ui.Fantasma, ui.TallaXS)
		hijos = append(hijos, container.New(ui.Fila{}, todos))
	}
	return columna(0, hijos...)
}
