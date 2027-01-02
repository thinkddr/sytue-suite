// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"context"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # La narración
//
// La voz de cada diapositiva, que se graba en la web y aquí se oye al presentar
// (`slides/narracion.ts` y `slides/useNarracion.ts`): suena al llegar a su diapositiva, se calla
// al irse y, con el avance automático, la diapositiva espera a que acabe. El modelo solo la cita;
// el audio es un medio del documento ([Medios]).

// tiposNarracion son los que se guardan; los demás no son una voz.
var tiposNarracion = []string{"audio/mp4", "audio/webm", "audio/ogg", "audio/wav", "audio/mpeg"}

// narracionMax es lo que dura como mucho (ms): lo que el avance automático.
const narracionMax = avanceMax * 1000

// pasosMax son los pasos de animación que se apuntan como mucho en una diapositiva.
const pasosMax = 500

// NarracionDe es la voz guardada en la diapositiva, o false si no lleva o no vale. Una que no
// dice lo que dura lleva MS a nil.
func NarracionDe(d Diapo) (Narracion, bool) {
	n := d.Narracion
	if n == nil || !model.IDDeMedio(n.Medio) || !slices.Contains(tiposNarracion, n.Tipo) {
		return Narracion{}, false
	}
	out := Narracion{Medio: n.Medio, Tipo: n.Tipo, Pasos: momentosDe(n.Pasos)}
	if n.MS != nil && *n.MS > 0 {
		out.MS = puntero(math.Round(min(*n.MS, narracionMax)))
	}
	return out, true
}

// momentosDe son los momentos guardados, si son de verdad: números que no van hacia atrás.
func momentosDe(pasos []float64) []float64 {
	if len(pasos) == 0 || len(pasos) > pasosMax {
		return nil
	}
	out := make([]float64, len(pasos))
	antes := 0.0
	for i, x := range pasos {
		out[i] = math.Round(min(x, narracionMax))
		if !(out[i] >= antes) {
			return nil
		}
		antes = out[i]
	}
	return out
}

// pasosGrabados es cuándo se enseñó cada paso de las animaciones al grabar la voz; nil si no se
// sabe o la diapositiva ya no tiene los mismos.
func pasosGrabados(d Diapo) []float64 {
	n, ok := NarracionDe(d)
	if !ok || len(n.Pasos) != Pasos(d) {
		return nil
	}
	return n.Pasos
}

// quitarNarracion quita la voz de la diapositiva y el tiempo que le daba; uno que se haya
// cambiado a mano después se queda.
func quitarNarracion(d *Diapo) {
	if n, ok := NarracionDe(*d); ok && n.MS != nil {
		suyo, _ := AvanceDe(Diapo{Avance: puntero(*n.MS / 1000)})
		if a, ok := AvanceDe(*d); ok && a == suyo {
			d.Avance = nil
		}
	}
	d.Narracion = nil
}

// Medios son los audios del documento abierto. Se llaman fuera del hilo de la interfaz.
type Medios struct {
	Traer   func(ctx context.Context, id string) (model.Medio, error)
	Guardar func(ctx context.Context, m model.Medio) error
}

// mediosDelDocumento son los del documento `id`; nil si no se guardan medios con este cliente.
func mediosDelDocumento(docs *api.Docs, id string) *Medios {
	if !docs.GuardaMedios() {
		return nil
	}
	return &Medios{
		Traer:   func(ctx context.Context, medio string) (model.Medio, error) { return docs.Medio(ctx, id, medio) },
		Guardar: func(ctx context.Context, m model.Medio) error { return docs.SubirMedio(ctx, id, m) },
	}
}

// mediosDeFichero son los que venían en un fichero que se enseña sin guardarlo.
func mediosDeFichero(medios []model.Medio) *Medios {
	return &Medios{Traer: func(_ context.Context, id string) (model.Medio, error) {
		if i := slices.IndexFunc(medios, func(m model.Medio) bool { return m.ID == id }); i >= 0 {
			return medios[i], nil
		}
		return model.Medio{}, model.ErrNotFound
	}}
}

// plazoMedio es lo que se espera a uno: puede pesar 25 MiB.
const plazoMedio = 2 * time.Minute

// fichero deja el medio en la carpeta temporal de la app, que es de donde lo leen los
// descodificadores, y dice dónde. Uno que ya está no se vuelve a pedir: su nombre es la huella
// de lo que contiene.
func (m *Medios) fichero(n Narracion) (string, error) {
	dir, err := carpetaMedios()
	if err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, n.Medio+"."+model.ExtensionDeMedio(n.Tipo))
	if _, err := os.Stat(ruta); err == nil {
		return ruta, nil
	}
	ctx, cancelar := context.WithTimeout(context.Background(), plazoMedio)
	defer cancelar()
	medio, err := m.Traer(ctx, n.Medio)
	if err != nil {
		return "", err
	}
	// Entero o nada: la siguiente se va bajando mientras suena esta, y se puede llegar a ella
	// a medias.
	f, err := os.CreateTemp(dir, "voz-")
	if err != nil {
		return "", err
	}
	_, err = f.Write(medio.Data)
	if errCierre := f.Close(); err == nil {
		err = errCierre
	}
	if err == nil {
		err = os.Rename(f.Name(), ruta)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return ruta, nil
}

// Sonido es un audio abierto: la voz de una diapositiva, o un medio mientras se recorta. Empieza
// en pausa. Lo cumple `video.Reproductor`.
type Sonido interface {
	Reproducir()
	Pausar()
	Buscar(t time.Duration)
	Posicion() time.Duration
	Duracion() time.Duration
	Pausado() bool
	Terminado() bool
	Err() error
	Cerrar()
}

// AbreSonido abre un fichero que suena; `alCambiar` avisa, desde otra rutina, de que ha
// cambiado (pausa, fin, error).
type AbreSonido func(ruta string, alCambiar func()) (Sonido, error)

// estadoVoz es el de la voz de la diapositiva: `nada`, sin voz o ya ha acabado; `fallo`, tiene y
// no suena.
type estadoVoz uint8

const (
	vozNada estadoVoz = iota
	vozPausada
	vozSonando
	vozFallo
)

// voz lleva la de la presentación en marcha. La usa solo el hilo de la interfaz.
type voz struct {
	p      *Presentacion
	medios *Medios
	abrir  AbreSonido
	lanzar func(func())
	estado estadoVoz
	suena  Sonido
	// turno sube con cada diapositiva: lo que llega tarde es de otra.
	turno int
	// callada: está en pausa porque algo tapa la diapositiva, y sigue cuando se quite.
	callada bool
}

// PonerVoz da a la presentación los audios de su narración y empieza la de la diapositiva en
// que está. Sin llamarla, la presentación es muda.
func (p *Presentacion) PonerVoz(m *Medios, abrir AbreSonido, lanzar func(func())) {
	if m == nil || m.Traer == nil {
		return
	}
	p.voz = &voz{p: p, medios: m, abrir: abrir, lanzar: lanzar}
	p.voz.empezar()
}

// callar para la voz del todo.
func (v *voz) callar() {
	if v == nil {
		return
	}
	v.turno++
	v.estado, v.callada = vozNada, false
	if s := v.suena; s != nil {
		v.suena = nil
		v.lanzar(s.Cerrar) // cerrar la tarjeta espera a lo último que suena
	}
}

// empezar hace sonar la de la diapositiva en que se está. En un ensayo no suena nada: se está
// cronometrando a quien habla.
func (v *voz) empezar() {
	if v == nil {
		return
	}
	v.callar()
	diapos, i := v.p.M.Diapos, v.p.Diapo
	n, ok := NarracionDe(diapos[i])
	if v.p.ensayo != nil {
		return
	}
	turno := v.turno
	if ok {
		v.estado = vozPausada
	}
	var despues Narracion
	sig := SiguienteVisible(Saltables(diapos), i, 1)
	hayMas := false
	if sig > i && sig < len(diapos) {
		despues, hayMas = NarracionDe(diapos[sig])
	}
	if !ok && !hayMas {
		return
	}
	v.lanzar(func() {
		if ok {
			ruta, err := v.medios.fichero(n)
			var s Sonido
			if err == nil {
				s, err = v.abrir(ruta, func() { fyne.Do(func() { v.mirar(turno) }) })
			}
			fyne.Do(func() { v.lista(turno, s, err) })
		}
		if hayMas {
			// Que no haya un silencio al pasar. Si falla, se verá al llegar.
			_, _ = v.medios.fichero(despues)
		}
	})
}

// lista recibe la voz ya abierta, o por qué no se ha podido.
func (v *voz) lista(turno int, s Sonido, err error) {
	switch {
	case turno != v.turno:
		if s != nil {
			v.lanzar(s.Cerrar)
		}
		return
	case err != nil:
		slog.Warn("diapos: la narración no suena", "error", err)
		v.estado = vozFallo
		v.p.Refresh()
		v.p.anunciar()
		v.p.acabaLaVoz()
		return
	}
	v.suena = s
	if v.p.tapada() {
		v.callada = true
	} else {
		v.sonar()
	}
	v.p.Refresh()
}

func (v *voz) sonar() {
	v.estado = vozSonando
	v.suena.Reproducir()
}

// mirar pone al día el estado con lo que dice el reproductor: que ha acabado o que ha fallado.
func (v *voz) mirar(turno int) {
	if turno != v.turno || v.suena == nil || v.estado != vozSonando || !v.suena.Terminado() {
		return
	}
	v.estado = vozNada
	if err := v.suena.Err(); err != nil {
		slog.Warn("diapos: la narración se ha cortado", "error", err)
		v.estado = vozFallo
	}
	v.p.Refresh()
	v.p.acabaLaVoz()
}

// alternar es su botón: pausa, sigue o, si ya acabó, vuelve a empezar.
func (v *voz) alternar() {
	if v == nil || v.suena == nil {
		return
	}
	if v.estado == vozSonando {
		v.estado = vozPausada
		v.suena.Pausar()
	} else {
		v.sonar()
	}
	v.callada = false
	v.p.Refresh()
}

// tapar la calla mientras algo tapa la diapositiva —la pantalla en negro, la lista de teclas, la
// cuadrícula— y la deja seguir donde iba al quitarse; solo si sonaba.
func (v *voz) tapar() {
	switch {
	case v == nil || v.suena == nil:
	case v.p.tapada() && v.estado == vozSonando:
		v.estado, v.callada = vozPausada, true
		v.suena.Pausar()
	case !v.p.tapada() && v.callada:
		v.callada = false
		v.sonar()
	}
}

// queda dice si aún hay voz por oír: lo mira el avance automático antes de pasar.
func (v *voz) queda() bool { return v != nil && (v.estado == vozSonando || v.estado == vozPausada) }

// faltaVoz es lo que falta para el momento de la voz en que toca el paso; false si no va con ella.
func (p *Presentacion) faltaVoz(paso PasoSolo) (time.Duration, bool) {
	if paso.En == 0 || !p.voz.queda() {
		return 0, false
	}
	if p.voz.suena == nil { // aún se está abriendo
		return paso.En, true
	}
	return paso.En - p.voz.suena.Posicion(), true
}

// tapada dice si no se está viendo la diapositiva.
func (p *Presentacion) tapada() bool {
	return p.Pantalla != Encendida || p.ayudaAbierta() || p.cuadricula != nil || p.medio != nil && p.medio.Abierto()
}

// acabaLaVoz pasa de diapositiva si el avance automático estaba esperándola.
func (p *Presentacion) acabaLaVoz() {
	if f := p.espera; f != nil {
		p.espera = nil
		f()
	}
}

// vozFalla dice si la diapositiva lleva narración y no suena.
func (p *Presentacion) vozFalla() bool { return p.voz != nil && p.voz.estado == vozFallo }

// avisar coloca el aviso de que la narración no suena, arriba y centrado.
func (r *presentacionRenderer) avisar(t fyne.Size) {
	if !r.p.vozFalla() {
		return
	}
	r.aviso.Text = r.p.t("slides.narration.playFailed", nil)
	r.aviso.Refresh()
	ancho := ui.Medir(r.aviso.Text, tema.TextoSM, ui.Normal).Width
	x, y := (t.Width-ancho)/2, MargenBotonesVisor
	r.papelAviso.Move(fyne.NewPos(x-tema.Espacio(2), y))
	r.papelAviso.Resize(fyne.NewSize(ancho+2*tema.Espacio(2), tema.TextoSM.Linea+2*tema.Espacio(1)))
	ui.ColocarTexto(r.aviso, tema.TextoSM, x, y+tema.Espacio(1))
}

// tieneVoz dice si la diapositiva en que se está lleva narración y hay con qué oírla: es cuando
// sale su botón.
func (p *Presentacion) tieneVoz() bool {
	if p.voz == nil || p.ensayo != nil {
		return false
	}
	_, ok := NarracionDe(p.M.Diapos[p.Diapo])
	return ok
}

// vocesDe son las narraciones de esas diapositivas, sin repetir medio.
func vocesDe(m *Modelo, indices []int) []Narracion {
	var out []Narracion
	for _, i := range indices {
		if !m.valida(i) {
			continue
		}
		n, ok := NarracionDe(m.Diapos[i])
		if ok && !slices.ContainsFunc(out, func(x Narracion) bool { return x.Medio == n.Medio }) {
			out = append(out, n)
		}
	}
	return out
}

// copiarVoces lleva los audios de unos medios a otros y devuelve los que no se han podido. Fuera
// del hilo de la interfaz.
func copiarVoces(de, a *Medios, voces []Narracion) (faltan []string) {
	for _, n := range voces {
		if err := copiarVoz(de, a, n); err != nil {
			slog.Warn("diapos: una narración no se ha podido traer", "error", err)
			faltan = append(faltan, n.Medio)
		}
	}
	return faltan
}

func copiarVoz(de, a *Medios, n Narracion) error {
	if de == nil || de.Traer == nil || a == nil || a.Guardar == nil {
		return model.ErrNotFound
	}
	ctx, cancelar := context.WithTimeout(context.Background(), plazoMedio)
	defer cancelar()
	m, err := de.Traer(ctx, n.Medio)
	if err != nil {
		return err
	}
	return a.Guardar(ctx, m)
}

// sinVoces es la presentación sin la narración de esos medios; no toca la suya.
func (m *Modelo) sinVoces(medios []string) *Modelo {
	out := *m
	out.Diapos = slices.Clone(m.Diapos)
	for i := range out.Diapos {
		if n, ok := NarracionDe(out.Diapos[i]); ok && slices.Contains(medios, n.Medio) {
			quitarNarracion(&out.Diapos[i])
		}
	}
	return &out
}
