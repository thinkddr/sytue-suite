// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/mesa"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/retoque"
)

// # Los mandos que no son de un número
//
// La curva, la fórmula, los pesos y lo que una capa lleva varias veces —puntos, luces, tramas—,
// que se elige también sobre la foto o en la de sus ondas (`MandoDeFiltro.tsx`).

func (t *taller) mandoDeFiltro(v Vista, d Editor, capa api.PasoReceta, m mandoDeCapa) fyne.CanvasObject {
	switch m.Que {
	case mandoCurva:
		return t.curva(v, d, curvaDe{id: "curva", puntos: capa.Puntos, plana: curvaPlana}, func(puntos []float64, clave string) {
			t.conCapa(clave, func(p *api.PasoReceta) {
				if p.Puntos = puntos; puntos == nil && !m.Opcional {
					p.Puntos = curvaPlana // una capa de curvas lleva siempre la suya
				}
			})
		})
	case mandoFormula:
		return t.formula(v, capa, m)
	case mandoMatriz:
		return t.pesos(v, d, capa.Puntos)
	case mandoFichas:
		return t.fichas(v, d, capa, m)
	case mandoFoto:
		return t.foto(v, d, capa, m)
	case mandoForma:
		return t.mandosDeForma(v, d, capa)
	}
	return t.texto(v, d, capa)
}

// ---- La fórmula ----

// formula es donde se escribe, dónde está mal y lo que entiende. Mal escrita la capa no hace
// nada: se guarda igual, que a medias está siempre.
func (t *taller) formula(v Vista, capa api.PasoReceta, m mandoDeCapa) fyne.CanvasObject {
	rotulo := v.Traduce("editor.formula")
	campo := t.escrito(capa, func() *AreaFicha {
		a := NuevaAreaFicha("", tema.TextoXS, 4, tema.Espacio(3), tema.Espacio(2), tema.RadioMD, "surface")
		a.Rotulo, a.Editor.TextStyle.Monospace = rotulo, true
		return a
	})
	bloques := []ui.Bloque{
		{Obj: ParrafoEn(rotulo, tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1)},
		{Obj: campo, Margen: tema.Espacio(1)},
	}
	if linea, columna := mesa.RevisarFormula(capa); linea > 0 && (capa.Texto != "" || capa.Tipo != model.PasoAplicar) {
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.formulaBad", i18n.Vars{"line": linea, "column": columna}),
			tema.TextoXS, ui.Normal, "danger-text", v.Variante), tema.Espacio(1)))
	}
	nombres := m.Variables[min(int(capa.Params["espacio"]), len(m.Variables)-1)]
	return ui.PilaBloques(append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.formulaNames", i18n.Vars{"names": nombres}),
		tema.TextoXS, ui.Normal, "text-muted", v.Variante), 0))...)
}

// ---- Los pesos ----

// maxPeso es lo que puede valer uno, para un lado y para el otro.
const maxPeso = 100

// enCuadricula son los mismos pesos en otra: el del centro sigue en el centro.
func enCuadricula(pesos []float64, lado int) []float64 {
	antes := ladoDe(pesos)
	d := (antes - lado) / 2
	nuevos := make([]float64, lado*lado)
	for i := range nuevos {
		if x, y := i%lado+d, i/lado+d; x >= 0 && y >= 0 && x < antes && y < antes {
			nuevos[i] = pesos[y*antes+x]
		}
	}
	return nuevos
}

func ladoDe(pesos []float64) int { return int(math.Sqrt(float64(len(pesos)))) }

// pesos es la cuadrícula en que se escriben, de 3 o de 5 de lado.
func (t *taller) pesos(v Vista, d Editor, pesos []float64) fyne.CanvasObject {
	lado := ladoDe(pesos)
	lados := ui.NuevoSegmentado(v.Traduce("editor.size"), []string{"3 × 3", "5 × 5"}, func(i int) {
		t.conCapa("", func(p *api.PasoReceta) { p.Puntos = enCuadricula(p.Puntos, 3+2*i) })
	})
	lados.Rejilla, lados.Elegida = 2, (lado-3)/2
	celdas := make([]fyne.CanvasObject, len(pesos))
	for i, peso := range pesos {
		campo := vivo(t, fmt.Sprintf("%speso%d:%d", deCapa, lado, i), func() *ui.Entrada {
			e := ui.NuevaEntrada("0").Con(ui.CampoSM)
			e.Rotulo = v.Traduce("editor.kernelCell", i18n.Vars{"row": i/lado + 1, "column": i%lado + 1})
			return e
		})
		campo.AlCambiar(nil)
		// «-» o nada: aún se está escribiendo.
		if escrito, vale := numeroDe(campo.Texto()); !vale && !campo.Enfocado() || vale && acotado(escrito, -maxPeso, maxPeso) != peso {
			campo.PonerTexto(strconv.FormatFloat(peso, 'f', -1, 64))
		}
		campo.AlCambiar(func(s string) {
			if escrito, vale := numeroDe(s); vale {
				t.conCapa(fmt.Sprint("peso", i), func(p *api.PasoReceta) {
					if i < len(p.Puntos) {
						p.Puntos[i] = redondeado(acotado(escrito, -maxPeso, maxPeso))
					}
				})
			}
		})
		campo.Inerte(d.apagado())
		celdas[i] = campo
	}
	return ui.PilaBloques(
		ui.Bloque{Obj: ParrafoEn(v.Traduce("editor.kernel"), tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(2)},
		ui.Bloque{Obj: lados, Margen: tema.Espacio(2)},
		ui.Bloque{Obj: container.New(ui.Rejilla{Fijas: lado, Hueco: tema.Espacio(1)}, celdas...)})
}

// numeroDe lee un número con coma o con punto.
func numeroDe(s string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

// ---- Puntos, luces y tramas ----

// deFichas es el mando de los puntos, las luces o las tramas de esa capa.
func deFichas(tipo string) (mandoDeCapa, bool) {
	mandos := catalogo().Mandos[tipo]
	i := slices.IndexFunc(mandos, func(m mandoDeCapa) bool { return m.Que == mandoFichas })
	if i < 0 {
		return mandoDeCapa{}, false
	}
	return mandos[i], true
}

// fichas es cada una en su renglón, con sus mandos si está abierta.
func (t *taller) fichas(v Vista, d Editor, capa api.PasoReceta, m mandoDeCapa) fyne.CanvasObject {
	deCada := len(m.Nueva)
	cuantas := len(capa.Puntos) / deCada
	poner := func(ficha []float64) {
		if cuantas < m.Maximo && t.editor() != nil {
			t.ficha = cuantas
			t.conCapa("", func(p *api.PasoReceta) { p.Puntos = append(slices.Clone(p.Puntos), ficha...) })
		}
	}
	var bloques []ui.Bloque
	if m.Espectro {
		bloques = append(bloques, t.visorDeOndas(v, d, capa.Puntos, m, poner)...)
	}
	for i := range cuantas {
		bloques = append(bloques, ui.Bloque{Obj: t.ficha1(v, d, capa.Puntos[i*deCada:(i+1)*deCada], i, cuantas > m.Minimo, m), Margen: tema.Espacio(2)})
	}
	if cuantas < m.Maximo {
		b := ui.NuevoBoton(v.Traduce(m.Anyadir), func() { poner(m.Nueva) }).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Mas, 0)
		b.Inerte = d.apagado()
		bloques = append(bloques, ui.Bloque{Obj: enFlujo(0, b)})
	}
	return ui.PilaBloques(bloques...)
}

func (t *taller) ficha1(v Vista, d Editor, ficha []float64, i int, sePuedeQuitar bool, m mandoDeCapa) fyne.CanvasObject {
	nombre, abierta := v.Traduce(m.Una, i18n.Vars{"n": i + 1}), t.ficha == i
	galon := iconos.ChevronDerecha
	if abierta {
		galon = iconos.ChevronAbajo
	}
	fila := []fyne.CanvasObject{}
	if sePuedeQuitar {
		quitar := botonChico(iconos.Papelera, v.Traduce("editor.removeNamed", i18n.Vars{"name": nombre}), func() {
			t.ficha = -1
			t.conCapa("", func(p *api.PasoReceta) {
				if p.Puntos = slices.Delete(slices.Clone(p.Puntos), i*len(ficha), (i+1)*len(ficha)); len(p.Puntos) == 0 {
					p.Puntos = nil
				}
			})
		})
		quitar.Inerte = d.apagado()
		fila = append(fila, quitar)
	}
	cabecera := t.renglon(v, false, nil, filaPlana(v, nombre, galon, func() { t.abrirFicha(i, !abierta) }), fila...)
	if !abierta {
		return cabecera
	}
	params := make(map[string]float64, len(ficha))
	for p, x := range ficha {
		params[strconv.Itoa(p)] = x
	}
	bloques := []ui.Bloque{{Obj: cabecera, Margen: tema.Espacio(3)}}
	for _, o := range t.mandos(v, d, m.Mandos, mandosDeAlgo{
		id: fmt.Sprintf("ficha%d:", i), params: params,
		al: func(nuevos map[string]float64, clave string) {
			t.conCapa(fmt.Sprintf("ficha%d-%s", i, clave), func(q *api.PasoReceta) {
				for p, x := range nuevos {
					if n, err := strconv.Atoi(p); err == nil && i*len(ficha)+n < len(q.Puntos) {
						q.Puntos[i*len(ficha)+n] = x
					}
				}
			})
		},
	}) {
		bloques = append(bloques, ui.Bloque{Obj: o, Margen: tema.Espacio(3)})
	}
	return ui.PilaBloques(bloques...)
}

func (t *taller) abrirFicha(i int, si bool) {
	t.ajustar(func() {
		if t.ficha = i; !si {
			t.ficha = -1
		}
	})
}

// sitiosDeFicha dice qué números de una ficha son un sitio en la foto: el de un punto, o de
// dónde a dónde va una luz.
func sitiosDeFicha(tipo string) []int {
	switch tipo {
	case model.PasoCampo:
		return []int{0}
	case model.PasoIluminacion:
		return []int{1, 3}
	case model.PasoAnclas: // de dónde sale y dónde se ve
		return []int{0, 2}
	}
	return nil
}

func asasDeFichas(capa api.PasoReceta) (asas []asaDeCapa) {
	sitios := sitiosDeFicha(capa.Tipo)
	if len(sitios) == 0 {
		return nil
	}
	m, _ := deFichas(capa.Tipo)
	for i := 0; i+len(m.Nueva) <= len(capa.Puntos); i += len(m.Nueva) {
		for _, s := range sitios {
			asas = append(asas, asaDeCapa{
				en: punto{capa.Puntos[i+s], capa.Puntos[i+s+1]}, ficha: 1 + i/len(m.Nueva),
				mover: func(p *api.PasoReceta, a punto) {
					if i+s+1 < len(p.Puntos) {
						p.Puntos[i+s], p.Puntos[i+s+1] = cercaDelMarco(a[0]), cercaDelMarco(a[1])
					}
				},
			})
		}
	}
	return asas
}

// cercaDelMarco es una coordenada a la que se puede llevar algo: hasta un marco más allá.
func cercaDelMarco(x float64) float64 { return redondeado(acotado(x, -1, 2)) }

// elipseEnfocada es lo que queda nítido con profundidad de campo; en franja, sin principio ni
// fin a lo ancho.
func elipseEnfocada(q map[string]float64, en render.Encuadre) (e elipse, franja bool) {
	ancho, alto := en.LargoEnElMarco()
	e = elipse{q["x"], q["y"], q["ancho"], q["alto"], q["angulo"], punto{ancho, alto}}
	if franja = q["modo"] == 1; franja {
		e.rx = 0.25
	}
	return e, franja
}

func asasDeProfundidad(capa api.PasoReceta, en render.Encuadre) (asas []asaDeCapa) {
	if capa.Tipo != model.PasoProfundidad {
		return nil
	}
	e, _ := elipseEnfocada(capa.Params, en)
	for i, desde := range e.asas() {
		asas = append(asas, asaDeCapa{en: desde, mover: func(p *api.PasoReceta, a punto) {
			e, franja := elipseEnfocada(p.Params, en)
			q := e.con(i, punto{cercaDelMarco(a[0]), cercaDelMarco(a[1])})
			for de, a := range map[string]string{"rx": "ancho", "ry": "alto"} {
				if x, hay := q[de]; hay {
					delete(q, de)
					if !franja || de != "rx" { // una franja no tiene ancho: esa asa solo la gira
						q[a] = x
					}
				}
			}
			*p = conParams(*p, q)
		}})
	}
	return asas
}

// guiasDeCapa son las líneas de lo que hace una, en fracciones del marco.
func guiasDeCapa(capa api.PasoReceta, en render.Encuadre) (lineas [][]punto) {
	if copiaDeSitio(capa.Tipo) {
		de := retoque.Centro(retoque.Pinceladas(capa))
		return [][]punto{enElMarco(en, []punto{de, {de[0] + capa.Params["dx"], de[1] + capa.Params["dy"]}})}
	}
	if capa.Tipo == model.PasoProfundidad {
		e, franja := elipseEnfocada(capa.Params, en)
		if !franja {
			return [][]punto{e.borde()}
		}
		return [][]punto{{e.en(-0.5, e.ry), e.en(0.5, e.ry)}, {e.en(-0.5, -e.ry), e.en(0.5, -e.ry)}}
	}
	if capa.Tipo == model.PasoIluminacion || capa.Tipo == model.PasoAnclas {
		for par := range slices.Chunk(asasDeFichas(capa), 2) {
			lineas = append(lineas, []punto{par[0].en, par[1].en})
		}
	}
	return lineas
}

// ---- Las ondas ----

// ladoDeOndas es el de la foto en que se cuentan: hasta mil de lado a lado, las del mando.
const ladoDeOndas = 2048

// ondasDeFoto son las de lo que hay debajo de la capa elegida.
type ondasDeFoto struct {
	// de y clave son de qué foto y con qué capas se han pedido.
	de    *image.NRGBA
	clave string
	// img las dibuja (véase [render.Espectro]), y cuantas caben de lado a lado de ella.
	img     *image.NRGBA
	cuantas float64
}

// contarOndas las cuenta aparte si no son las de ahora, y repinta al acabar.
func (t *taller) contarOndas() {
	if t.a == nil || t.a.ed == nil || t.a.ed.fuente == nil {
		return
	}
	e := t.a.ed
	debajo := arbol.Hasta(model.Receta(e.receta), e.capaElegida, false)
	fuente, origen, clave := e.fuente, e.origen(), api.Receta(debajo).Canonica()
	avance := render.Avance{Otras: render.OtrasDeEditar(e.otras.buscar)}
	if e.aprisa || t.ondas.de == fuente && t.ondas.clave == clave {
		return
	}
	t.ondas.de, t.ondas.clave = fuente, clave
	go func() {
		img := avance.Capas(enPequenyo(fuente, ladoDeOndas), debajo, origen)
		espectro, cuantas := render.Espectro(img), render.EncuadreDe(origen, debajo).Ondas(img.Bounds().Dx())
		fyne.Do(func() {
			if t.a.ed != e || t.ondas.de != fuente || t.ondas.clave != clave {
				return
			}
			t.ondas.img, t.ondas.cuantas = espectro, cuantas
			t.a.pintarEditor()
		})
	}()
}

// visorDeOndas las enseña: tocar una la añade, y tocar una puesta la abre.
func (t *taller) visorDeOndas(v Vista, d Editor, puestas []float64, m mandoDeCapa, poner func([]float64)) []ui.Bloque {
	t.contarOndas()
	x := vivo(t, deCapa+"ondas", NuevoVisorDeOndas)
	x.Inerte = d.apagado()
	x.AlTocar = func(en punto) {
		if i := x.puestaEn(en); i >= 0 {
			t.abrirFicha(i, true)
			return
		}
		onda := ondaEn(t.ondas.img, t.ondas.cuantas, en)
		poner(append([]float64{onda[0], onda[1]}, m.Nueva[2:]...))
	}
	x.Poner(t.ondas.img, t.ondas.cuantas, puestas, t.ficha)
	return []ui.Bloque{
		{Obj: x, Margen: tema.Espacio(2)},
		bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.spectrum"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), tema.Espacio(2)),
	}
}

// ---- Exportar como LUT ----

// compartirLUT dice si el fichero sale por el menú Compartir: en un teléfono no hay carpeta de
// descargas que se abra desde otra app. Una prueba lo cambia.
var compartirLUT = func() bool { return ui.EsTactil() && ui.PuedeCompartir() }

// botonDeLUT abre los formatos en que se puede llevar a otro programa lo que hacen las capas.
func (t *taller) botonDeLUT(v Vista, d Editor) fyne.CanvasObject {
	rotulo := v.Traduce("editor.lutExport")
	var b *ui.BotonIcono
	b = botonChico(iconos.Descargar, rotulo, func() {
		opciones := make([]fyne.CanvasObject, 0, 1+len(render.FormatosDeLUT))
		opciones = append(opciones, rotuloDeMenu(v, "editor.lutExport"))
		for _, formato := range render.FormatosDeLUT {
			opciones = append(opciones, ui.NuevoElementoMenu("."+formato, iconos.Ninguno, func() { t.exportarLUT(formato, b) }))
		}
		mostrarMenu(rotulo, b, opciones)
	})
	b.Inerte = d.apagado() || model.Receta(d.Receta).CuantosPasos() == 0
	return b
}

func (t *taller) exportarLUT(formato string, de fyne.CanvasObject) {
	a, e := t.a, t.a.ed
	if e == nil {
		return
	}
	titulo := letreroLimpio(strings.TrimSuffix(e.foto.Name, filepath.Ext(e.foto.Name)))
	if titulo == "" {
		titulo = a.v.Traduce("editor.lut")
	}
	receta, compartir := model.Receta(e.receta.Clonar()), compartirLUT()
	go func() {
		fichero, fuera := render.EscribirLUT(formato, titulo, receta)
		var ruta string
		var err error
		if nombre := titulo + "." + formato; compartir {
			ruta, _, err = ficheros.Temporal(nombre, strings.NewReader(string(fichero)))
		} else if a.Guardar != nil {
			ruta, err = a.Guardar(nombre, fichero)
		}
		fyne.Do(func() {
			if a.ed != e {
				return
			}
			switch {
			case err != nil:
				e.aviso = a.textoDeFallo(err)
			case compartir:
				_ = compartirCon(nil, de, []string{ruta}, "")
				e.aviso = ""
			default:
				e.aviso = a.v.Traduce("editor.lutSaved", i18n.Vars{"path": carpetaDe(ruta)})
			}
			if len(fuera) > 0 && err == nil {
				nombres := make([]string, len(fuera))
				for i, p := range fuera {
					nombres[i] = nombreDeCapa(a.v, p)
				}
				e.aviso = strings.TrimSpace(e.aviso + " " + a.v.Traduce("editor.lutSkipped", i18n.Vars{"names": i18n.FormatList(a.v.T.Locale(), nombres)}))
			}
			a.pintarEditor()
		})
	}()
}
