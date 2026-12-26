// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"encoding/json"
	"maps"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Deshacer y rehacer lo escrito en las celdas (`lib/celdas.ts`)
//
// También un pegado, un relleno o un valor puesto a muchas filas, que es UN paso. Aquí no
// se guarda la tabla sino qué celdas cambiaron y de qué a qué: deshacer es volver a
// escribir lo de antes, con la misma operación de celda. Y solo si la celda sigue como se
// dejó: si otra persona ha escrito encima, deshacer lo mío se llevaría lo suyo.
//
// Crear, duplicar y borrar registros no entran: volver a crear un registro borrado le
// daría otro id y dejaría sin destino a quien lo enlazaba.

type cambioDeCelda struct {
	registro, campo string
	// enlace: el campo es un enlace, y antes y después son ids de registros ([]string).
	enlace         bool
	antes, despues any
}

// valorDeCelda es lo que tiene ahora una celda, con la forma en que se guarda en un cambio.
func valorDeCelda(r api.BasesRecord, campo string, enlace bool) any {
	if !enlace {
		return r.Data[campo]
	}
	if ids := r.Links[campo]; ids != nil {
		return ids
	}
	return []string{}
}

// mismoValor dice si dos valores son el mismo; en un enlace, sin mirar el orden, que lo
// pone el servicio.
func mismoValor(a, b any, enlace bool) bool {
	norma := func(v any) string {
		if ids, ok := v.([]string); ok && enlace {
			v = slices.Sorted(slices.Values(ids))
		}
		j, _ := json.Marshal(v)
		return string(j)
	}
	return norma(a) == norma(b)
}

// alReves es un paso al revés: lo que hay que escribir para deshacerlo.
func alReves(paso []cambioDeCelda) []cambioDeCelda {
	out := make([]cambioDeCelda, len(paso))
	for i, c := range paso {
		c.antes, c.despues = c.despues, c.antes
		out[len(paso)-1-i] = c
	}
	return out
}

// escritura es cómo ha ido escribir unas celdas de un registro.
type escritura struct {
	registro api.BasesRecord
	// chocan son las que no se han escrito: otra persona las ha cambiado (choque.go).
	chocan []choque
	// pisado: alguna tenía ya otro valor, y un servicio anterior ha escrito igual.
	pisado bool
	// paso es lo que se puede deshacer. Lo que ha pisado a otra persona no entra: lo de
	// antes era suyo, no lo que había en esta pantalla.
	paso []cambioDeCelda
	err  error
}

// escribirCeldas escribe celdas de un registro (y los enlaces de sus campos), una operación
// por celda. Habla con la red: va dentro de `fondo`.
func (p *Pantalla) escribirCeldas(b *Base, r api.BasesRecord, datos map[string]any, enlaces map[string][]string) escritura {
	x := escritura{registro: r}
	escribir := func(campo string, enlace bool, celda api.BasesCell) {
		if x.err != nil {
			return
		}
		var res api.BasesCellResult
		var hay any
		enviar := func(visto any) {
			celda.Expected, celda.IfUnchanged = visto, true
			op := idAleatorio()
			b.propias.anadir(op) // antes de escribir: el eco puede llegar antes que la respuesta
			x.err = p.pedir(func(ctx context.Context) (err error) {
				res, err = p.svc.WriteCell(ctx, r.ID, campo, celda, op)
				return err
			})
			hay = valorDeCelda(res.Record, campo, enlace)
		}
		antes := valorDeCelda(r, campo, enlace)
		enviar(antes)
		// Si lo que hay lo ha escrito esta ventana, no choca con nadie: `r` es de antes de que
		// volviera la respuesta (la misma celda dos veces seguidas, con una red lenta).
		if x.err == nil && res.Rejected && b.propias.escribio(r.ID, campo, hay, enlace) {
			antes = hay
			enviar(antes)
		}
		if x.err != nil {
			return
		}
		x.registro = res.Record
		if res.Rejected {
			mio := celda.Value
			if enlace {
				mio = celda.Links
			}
			x.chocan = append(x.chocan, choque{res.Record, campo, enlace, mio})
			return
		}
		b.propias.escrita(r.ID, campo, hay)
		if x.pisado = x.pisado || res.Conflict; !res.Conflict {
			x.paso = append(x.paso, cambioDeCelda{registro: r.ID, campo: campo, enlace: enlace, antes: antes, despues: hay})
		}
	}
	for _, campo := range slices.Sorted(maps.Keys(datos)) {
		escribir(campo, false, api.BasesCell{Value: datos[campo]})
	}
	for _, campo := range slices.Sorted(maps.Keys(enlaces)) {
		ids := enlaces[campo]
		if ids == nil {
			ids = []string{}
		}
		escribir(campo, true, api.BasesCell{Links: ids})
	}
	return x
}

// apuntar añade un paso a lo que se puede deshacer. Un cambio nuevo deja sin sentido lo que
// se había deshecho.
func (b *Base) apuntar(paso []cambioDeCelda) {
	if len(paso) > 0 {
		b.hechos, b.rehechos = append(b.hechos, paso), nil
	}
}

// ponerRegistros cambia en lo que hay en memoria los registros que han vuelto escritos.
func (b *Base) ponerRegistros(nuevos map[string]api.BasesRecord) {
	b.vent.editar(func(x api.BasesRecord) (api.BasesRecord, bool) {
		if n, hay := nuevos[x.ID]; hay {
			return n, true
		}
		return x, true
	})
}

// cambiarVarios escribe celdas de muchas filas (pegar, rellenar, vaciar, un valor a las
// marcadas): un trabajo que se ve y se para, y un solo paso que se deshace entero.
func (p *Pantalla) cambiarVarios(cambios []cambioDeFila) { p.cambiarVariosY(cambios, nil) }

func (p *Pantalla) cambiarVariosY(cambios []cambioDeFila, luego func()) {
	b := p.abierta
	tabla := b.Activa
	var paso []cambioDeCelda
	var chocan []choque
	pisado, nuevos := false, map[string]api.BasesRecord{}
	conLote(p, p.t("batch.saving"), cambios, func(c cambioDeFila) error {
		x := p.escribirCeldas(b, c.registro, c.datos, nil)
		nuevos[c.registro.ID] = x.registro
		paso, pisado = append(paso, x.paso...), pisado || x.pisado
		chocan = append(chocan, x.chocan...)
		return x.err
	}, func(resultadoLote) {
		// La historia es de la tabla que se mira.
		sigue := func() bool { return p.abierta == b && b.Activa == tabla }
		poner := func(nuevos map[string]api.BasesRecord, paso []cambioDeCelda, err error) {
			if !sigue() {
				return
			}
			b.ponerRegistros(nuevos)
			b.apuntar(paso)
			b.Estado = p.t("grid.saved")
			if pisado {
				b.Estado = p.t("rt.overwrote")
			}
			if err != nil {
				b.Aviso, b.Estado = juntar(b.Aviso, p.mensajeDeError(err)), ""
			}
			p.ponerRejilla()
			p.pedirResumen()
			p.Repintar()
		}
		poner(nuevos, paso, nil)
		p.resolver(b, chocan, poner, func() {
			if sigue() && luego != nil {
				luego()
			}
		})
	})
}

// historia es el icono y el rótulo de deshacer o rehacer, y si ahora no se puede.
func (p *Pantalla) historia(rehacer bool) (icono iconos.Icono, rotulo string, inerte bool) {
	b := p.abierta
	if rehacer {
		return iconos.Rehacer, p.t("history.redo"), len(b.rehechos) == 0 || b.lote != nil
	}
	return iconos.Deshacer, p.t("history.undo"), len(b.hechos) == 0 || b.lote != nil
}

// registroAhora es el de esos, o el del servicio si no está entre ellos.
func (p *Pantalla) registroAhora(cargados map[string]api.BasesRecord, id string) (r api.BasesRecord, err error) {
	if r, hay := cargados[id]; hay {
		return r, nil
	}
	err = p.pedir(func(ctx context.Context) (err error) {
		r, err = p.svc.GetRecord(ctx, id)
		return err
	})
	return r, err
}

// escribirCambio deja una celda en su valor de después.
func (p *Pantalla) escribirCambio(b *Base, r api.BasesRecord, c cambioDeCelda) escritura {
	if ids, ok := c.despues.([]string); ok && c.enlace {
		return p.escribirCeldas(b, r, nil, map[string][]string{c.campo: ids})
	}
	return p.escribirCeldas(b, r, map[string]any{c.campo: c.despues}, nil)
}

// moverHistoria deshace el último paso, o vuelve a hacer el último deshecho.
func (p *Pantalla) moverHistoria(rehacer bool) {
	b := p.abierta
	if b == nil || b.lote != nil || b.sinAcceso() || !puedeEscribir(b.rol()) {
		return
	}
	de, a := &b.hechos, &b.rehechos
	if rehacer {
		de, a = a, de
	}
	if len(*de) == 0 {
		return
	}
	tabla, paso := b.Activa, (*de)[len(*de)-1]
	cosas := paso
	if !rehacer {
		cosas = alReves(paso)
	}
	// Cada registro se pide al servicio: lo de la pantalla puede ir por detrás de lo que otra
	// persona acaba de escribir.
	ahora := map[string]api.BasesRecord{}
	saltadas, pisado := 0, false
	_, rotulo, _ := p.historia(rehacer)
	conLote(p, rotulo, cosas, func(c cambioDeCelda) error {
		r, err := p.registroAhora(ahora, c.registro)
		if err != nil {
			return err
		}
		if !mismoValor(valorDeCelda(r, c.campo, c.enlace), c.antes, c.enlace) {
			saltadas++
			ahora[c.registro] = r
			return nil
		}
		x := p.escribirCambio(b, r, c)
		ahora[c.registro], pisado = x.registro, pisado || x.pisado
		// Cambiada entre leerla y escribirla: se deja como está, igual que las de arriba.
		saltadas += len(x.chocan)
		return x.err
	}, func(r resultadoLote) {
		if b.Activa != tabla {
			return
		}
		// Sin red o sin sesión no se ha movido nada: el paso se queda para volver a intentarlo.
		if r.hechas > 0 || esDeLaFila(r.err) {
			*de, *a = (*de)[:len(*de)-1], append(*a, paso)
		}
		b.ponerRegistros(ahora)
		b.Estado = p.t("grid.saved")
		if pisado {
			b.Estado = p.t("rt.overwrote")
		}
		if saltadas > 0 {
			b.Aviso = juntar(b.Aviso, p.t("history.skipped", i18n.Vars{"n": saltadas}))
			b.Estado = ""
		}
		p.ponerRejilla()
		p.pedirResumen()
		for _, r := range ahora {
			if r.TableID != tabla { // el nombre de un registro enlazado se lee en esta tabla
				p.cargarRegistros("inicio")
				break
			}
		}
	})
}
