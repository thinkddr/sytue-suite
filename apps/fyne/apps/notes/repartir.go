// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"errors"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// REPARTIR UNA NOTA EN VARIAS: «Dividir por sus títulos» y «Convertir las casillas en tareas».
// Las dos sacan trozos del cuerpo a notas nuevas, justo detrás de la original, y son UN paso
// de deshacer. Primero se crean las nuevas y al final se recorta la original: un corte a mitad
// deja texto repetido, nunca perdido.
//
// Las partes que calculan son las de la web, con sus mismos casos (`testdata/dividir.json` y
// `testdata/casillas.json`).

// parteNota es una nota que sale de otra.
type parteNota struct {
	Titulo    string `json:"titulo"`
	Contenido string `json:"contenido"`
}

// division es lo que queda en la original, las que salen y el nivel de los títulos del corte.
type division struct {
	Titulo    string      `json:"titulo"`
	Contenido string      `json:"contenido"`
	Partes    []parteNota `json:"partes"`
	nivel     int
}

// dividirNota corta por el nivel de título más alto que tenga dos o más en la raíz del cuerpo;
// falso si no hay ninguno. Lo de antes del primero se queda; si no hay nada antes, se queda el
// primer apartado, que da su título a una nota que no lo tenga.
func dividirNota(titulo, fuente string) (division, bool) {
	nodos, err := fragmento(fuente)
	if err != nil {
		return division{}, false
	}
	nivelDe := func(n *html.Node) int {
		if n.Type == html.ElementNode && len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' && textoLlano(n) != "" {
			return int(n.Data[1] - '0')
		}
		return 0
	}
	var cuantos [7]int
	for _, n := range nodos {
		cuantos[nivelDe(n)]++
	}
	nivel := 1 + slices.IndexFunc(cuantos[1:], func(k int) bool { return k > 1 })
	if nivel == 0 {
		return division{}, false
	}
	type apartado struct {
		titulo, encabezado string
		cuerpo             strings.Builder
	}
	apartados := []*apartado{{}}
	for _, n := range nodos {
		if nivelDe(n) == nivel {
			apartados = append(apartados, &apartado{titulo: textoLlano(n), encabezado: serializar(n)})
			continue
		}
		apartados[len(apartados)-1].cuerpo.WriteString(serializar(n))
	}
	d := division{Titulo: titulo, Contenido: apartados[0].cuerpo.String(), nivel: nivel}
	resto := apartados[1:]
	if sinTextoHTML(d.Contenido) {
		primero := resto[0]
		resto = resto[1:]
		if strings.TrimSpace(titulo) == "" {
			d.Titulo = primero.titulo
		} else {
			d.Contenido += primero.encabezado
		}
		d.Contenido += primero.cuerpo.String()
	}
	for _, a := range resto {
		x := parteNota{Titulo: a.titulo, Contenido: a.cuerpo.String()}
		// Un encabezado que no cabe en un título se queda también en el cuerpo, entero.
		if corto, cortado := enTitulo(a.titulo); cortado {
			x = parteNota{Titulo: corto, Contenido: a.encabezado + x.Contenido}
		}
		d.Partes = append(d.Partes, x)
	}
	return d, true
}

// textoLlano es el texto de un nodo en una línea.
func textoLlano(n *html.Node) string {
	var b strings.Builder
	escribirTexto(&b, n)
	return unBlanco(b.String())
}

// enTitulo recorta un texto a lo que admite el título de una nota, por runas como el servicio.
func enTitulo(s string) (corto string, cortado bool) {
	if r := []rune(s); len(r) > MaxTituloTarea {
		return string(r[:MaxTituloTarea-1]) + "…", true
	}
	return s, false
}

// maxCasillasATareas es lo que se convierte de una vez: cada una es una nota nueva.
const maxCasillasATareas = 100

// casillasATareas saca las casillas pendientes con texto: el cuerpo sin ellas y una tarea por
// cada una. Un enlace o una imagen, o un texto que no cabe en el título, van también en el
// cuerpo de la tarea.
func casillasATareas(fuente string) (contenido string, tareas []parteNota) {
	nodos, err := fragmento(fuente)
	if err != nil {
		return fuente, nil
	}
	raiz := &html.Node{Type: html.DocumentNode}
	for _, n := range nodos {
		raiz.AppendChild(n)
	}
	var filas []*html.Node
	enOrden(raiz, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "div" && atributo(n, "class") == "task-row" {
			filas = append(filas, n)
		}
		return true
	})
	for _, f := range filas {
		casilla := f.FirstChild
		for casilla != nil && casilla.Data != "input" {
			casilla = casilla.NextSibling
		}
		texto := textoLlano(f)
		if casilla == nil || tiene(casilla, "checked") || texto == "" {
			continue
		}
		titulo, cortado := enTitulo(texto)
		t := parteNota{Titulo: titulo}
		if cortado || contiene(f, "a", "img") {
			f.RemoveChild(casilla)
			t.Contenido = "<p>" + strings.TrimSpace(cuerpoDeFila(f)) + "</p>"
		}
		f.Parent.RemoveChild(f)
		tareas = append(tareas, t)
	}
	if len(tareas) == 0 {
		return fuente, nil
	}
	return interior(raiz), tareas
}

// cuerpoDeFila es lo de dentro de una fila sin el `<span>` que envuelve su texto.
func cuerpoDeFila(f *html.Node) string {
	var b strings.Builder
	for h := f.FirstChild; h != nil; h = h.NextSibling {
		if h.Type == html.ElementNode && h.Data == "span" && len(h.Attr) == 0 {
			b.WriteString(interior(h))
		} else {
			b.WriteString(serializar(h))
		}
	}
	return b.String()
}

// repartirAdjuntos da a cada parte los adjuntos que nombra, y a la original los que no se han
// ido con nadie o sigue nombrando ella.
func repartirAdjuntos(as []Adjunto, partes []parteNota, resto string) (deCada [][]Adjunto, quedan []Adjunto) {
	deCada = make([][]Adjunto, len(partes))
	quedan = []Adjunto{}
	for _, a := range as {
		nombre, ido := EsquemaAdjunto+a.ID, false
		for i, x := range partes {
			if strings.Contains(x.Contenido, nombre) {
				deCada[i], ido = append(deCada[i], a), true
			}
		}
		if !ido || strings.Contains(resto, nombre) {
			quedan = append(quedan, a)
		}
	}
	return deCada, quedan
}

// puedeRepartir es lo común de las dos: se puede escribir y se puede leer la nota.
func (p *Pantalla) puedeRepartir(n Nota) bool {
	return p.puedeEscribir() && !p.bloqueado && !n.Cifrada && !n.Protegida()
}

func (p *Pantalla) puedeDividir(n Nota) bool {
	if n.Tipo != "text" || !p.puedeRepartir(n) {
		return false
	}
	_, ok := dividirNota(n.Titulo, n.Contenido)
	return ok
}

func (p *Pantalla) puedePasarCasillas(n Nota) bool {
	if !p.puedeRepartir(n) || !strings.Contains(n.Contenido, "task-row") {
		return false
	}
	_, tareas := casillasATareas(n.Contenido)
	return len(tareas) > 0 && len(tareas) <= maxCasillasATareas
}

// reparto es lo que cambia en la original y las que salen, con su tipo.
type reparto struct {
	titulo, contenido, tipo string
	partes                  []parteNota
}

// dividir pregunta con cuántas notas nuevas salen y las saca.
func (p *Pantalla) dividir(n Nota) {
	contar := func(n Nota) (reparto, bool) {
		d, ok := dividirNota(n.Titulo, n.Contenido)
		return reparto{titulo: d.Titulo, contenido: d.Contenido, tipo: "text", partes: d.Partes}, ok
	}
	// Lo que se está escribiendo cuenta: se guarda antes de preguntar.
	p.trasGuardar(func() error {
		p.enHilo(func() {
			actual, ok := p.nota(n.ID)
			if !ok {
				return
			}
			r, ok := contar(actual)
			if !ok {
				return
			}
			t := p.tr.T
			p.preguntar(t("note.split", nil), t("note.splitConfirm", i18n.Vars{"count": len(r.partes)}), t("note.split", nil), false,
				func() { p.lanzar(func() error { return p.repartir(n.ID, "history.split", "note.splitDone", contar) }) })
		})
		return nil
	})
}

// pasarCasillas hace tarea cada casilla pendiente.
func (p *Pantalla) pasarCasillas(n Nota) {
	p.trasGuardar(func() error {
		return p.repartir(n.ID, "history.boxes", "note.boxesDone", func(n Nota) (reparto, bool) {
			contenido, tareas := casillasATareas(n.Contenido)
			return reparto{titulo: n.Titulo, contenido: contenido, tipo: "todo", partes: tareas}, len(tareas) > 0 && len(tareas) <= maxCasillasATareas
		})
	})
}

// entradasDeReparto son las notas que se crean y lo que cambia en la original: cada una con los
// adjuntos y los enlaces de su trozo.
func (p *Pantalla) entradasDeReparto(n Nota, r reparto) ([]api.NoteInput, Parche, error) {
	deCada, quedan := repartirAdjuntos(n.Adjuntos, r.partes, r.contenido)
	pa := Parche{Titulo: &r.titulo, Contenido: &r.contenido}
	var err error
	if len(quedan) != len(n.Adjuntos) {
		if pa.Datos, err = conAdjuntos(n.Datos, quedan); err != nil {
			return nil, Parche{}, err
		}
	}
	if !p.activo.Cifrado {
		pa.Enlaces = enlacesSincronizados(n.Crudo, Leer(r.contenido), p.AppURL)
	}
	entrada := make([]api.NoteInput, len(r.partes))
	for i, x := range r.partes {
		in := api.NoteInput{Kind: r.tipo, Title: x.Titulo, Content: x.Contenido}
		if len(deCada[i]) > 0 {
			if in.Data, err = conAdjuntos(nil, deCada[i]); err != nil {
				return nil, Parche{}, err
			}
		}
		if !p.activo.Cifrado {
			in.Links = enlacesSincronizados(api.Note{}, Leer(x.Contenido), p.AppURL)
		}
		entrada[i] = in
	}
	return entrada, pa, nil
}

// repartir crea las partes detrás de la nota, la recorta y lo apunta como un paso. Fuera del hilo.
func (p *Pantalla) repartir(id, etiqueta, hecho string, partir func(Nota) (reparto, bool)) error {
	var (
		n       Nota
		r       reparto
		entrada []api.NoteInput
		pa      Parche
		listo   bool
		fallo   error
	)
	p.enHiloEsperar(func() {
		var ok bool
		if n, ok = p.nota(id); !ok || !p.puedeRepartir(n) {
			return
		}
		if r, ok = partir(n); !ok {
			return
		}
		entrada, pa, fallo = p.entradasDeReparto(n, r)
		listo = fallo == nil
	})
	if fallo != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return fallo
	}
	if !listo {
		return nil
	}
	nuevas, err := p.crearDetras(n, entrada)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), p.motivo(err))
		return err
	}
	if err := p.guardarNota(id, pa); err != nil {
		// Con un conflicto abierto las nuevas se quedan: si se elige «la mía», la original se
		// recorta, y su texto solo está en ellas.
		if !errors.Is(err, errSinConfirmar) {
			_ = p.repetir(nuevas, func(n Nota) error { return p.aLaPapelera(n.ID) })
		}
		return err
	}
	vuelta := Parche{Titulo: new(n.Titulo), Contenido: new(n.Contenido), Enlaces: pa.Enlaces}
	if pa.Datos != nil {
		vuelta.Datos = n.Datos
	}
	if pa.Enlaces != nil {
		vuelta.Enlaces = previo(baseEnClaro(n)).Enlaces
	}
	p.registrarLote(nil, etiqueta, p.tr.T(hecho, i18n.Vars{"count": len(nuevas)}),
		func() error {
			if err := p.guardarNota(id, vuelta); err != nil {
				return err
			}
			return p.repetir(nuevas, func(n Nota) error { return p.aLaPapelera(n.ID) })
		},
		func() error {
			if err := p.repetir(nuevas, func(n Nota) error { return p.deLaPapelera(n.ID) }); err != nil {
				return err
			}
			return p.guardarNota(id, pa)
		})
	return nil
}

// crearDetras crea las notas justo detrás de `n`, en su grupo y en orden, sin moverse de donde
// se está ni apuntarlo en el historial. Si una no sale, las creadas van a la papelera.
//
// Van una a una y con la posición de `n`: a igual posición manda cuándo se crearon.
func (p *Pantalla) crearDetras(n Nota, entradas []api.NoteInput) ([]Nota, error) {
	var nuevas []Nota
	for i, in := range entradas {
		var fallo error
		listo := false
		p.enHiloEsperar(func() {
			if p.activo.ID != n.Cuaderno || !p.puedeEscribir() || p.bloqueado {
				return
			}
			in.GroupID, in.Col, in.Position = n.Crudo.GroupID, new(n.Crudo.Col), new(n.Crudo.Position)
			in.X, in.Y = new(n.Crudo.X+(i+1)*PasoCascada), new(n.Crudo.Y+(i+1)*PasoCascada)
			fallo = p.cifrarConOriginal(&in, "")
			listo = fallo == nil
		})
		if !listo && fallo == nil {
			fallo = errSinConfirmar
		}
		var creada api.Note
		if fallo == nil {
			ctx, cancelar := p.ctx()
			creada, fallo = p.svc.CreateNote(ctx, n.Cuaderno, in.ConClientID(nuevoClientID()))
			cancelar()
		}
		if fallo != nil {
			for _, x := range nuevas {
				_ = p.aLaPapelera(x.ID)
			}
			p.releer()
			return nil, fallo
		}
		p.enHiloEsperar(func() {
			x := p.deNota(creada)
			nuevas = append(nuevas, x)
			p.añadir(x)
		})
	}
	return nuevas, nil
}

// errSinConfirmar es un guardado que no ha llegado a hacerse: ya no se puede escribir, o la nota
// ha cambiado en otro sitio y se está preguntando cuál se queda.
var errSinConfirmar = errors.New("notes: la nota no se ha guardado")

// guardarNota es `editar` sin historial, y falla también si no ha llegado a guardar: de él
// cuelga lo que se hace después. El aviso lo da quien guarda; si no ha llegado a hacerlo, aquí.
func (p *Pantalla) guardarNota(id string, pa Parche) error {
	ctx, cancelar := p.ctx()
	defer cancelar()
	n, err := p.editarConEntrada(ctx, id, pa, false, "")
	if err == nil && n.ID == "" {
		p.enHilo(func() {
			if p.conflicto == nil {
				p.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), ""))
			}
		})
		return errSinConfirmar
	}
	return err
}

func (p *Pantalla) aLaPapelera(id string) error {
	ctx, cancelar := p.ctx()
	defer cancelar()
	return p.svc.DeleteNote(ctx, id)
}

func (p *Pantalla) deLaPapelera(id string) error {
	ctx, cancelar := p.ctx()
	defer cancelar()
	return p.svc.RestoreNote(ctx, id)
}
