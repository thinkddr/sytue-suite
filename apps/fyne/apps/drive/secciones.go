// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/peticion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Las secciones del carril que no son «Mi unidad» ni la papelera
//
// Se quedaban en «Cargando» para siempre: la pantalla no sabía pedirlas. Cada una tiene
// su vista (vistas.go, compartido.go) y aquí vive lo que habla con el servicio.

// secciones son las vistas de las secciones planas, creadas con la pantalla.
type secciones struct {
	compartido *VistaCompartido
	servidor   *VistaServidor
	documentos *VistaDocumentos
	equipos    *VistaEquipos
	nube       *VistaNube
	// cursorRecientes es el de la página siguiente de «Recientes».
	cursorRecientes string
	// buscarDocs es el rebote del buscador de «Documentos».
	buscarDocs *time.Timer
}

func (p *Pantalla) montarSecciones() {
	s := &p.sec
	s.compartido = NuevaVistaCompartido(p.tr)
	c := s.compartido
	c.AlReintentar = p.reintentarCon(CompartidoConmigo, func() { go p.cargarCompartido() })
	c.AlAbrirRaiz = p.abrirRaizCompartida
	c.AlAbrir = p.abrirEnCompartido
	c.AlVolver = func() {
		c.Raiz, c.Subcamino, c.Carpeta, c.Denegada = nil, "", nil, false
		p.Repintar()
		go p.cargarCompartido()
	}
	c.AlIr = func(sub string) { c.Subcamino = sub; go p.cargarCarpetaCompartida() }
	c.AlReintentarCarpeta = func() { go p.cargarCarpetaCompartida() }
	c.AlDescargar = func(raiz, sub, nombre string) { go p.descargarCompartido(raiz, sub, nombre) }
	c.AlSubir = p.subirACompartida
	p.montarServidor()

	s.documentos = NuevaVistaDocumentos(p.tr)
	d := s.documentos
	d.AlReintentar = p.reintentarCon(Documentos, func() { go p.cargarDocumentos(strings.TrimSpace(d.Consulta)) })
	d.AlAbrir = p.abrirDocumento
	d.AlBuscar = func(q string) {
		d.Consulta = q
		if s.buscarDocs != nil {
			s.buscarDocs.Stop()
		}
		// El filtro va AL SERVICIO, con el mismo rebote de 300 ms que el explorador.
		s.buscarDocs = time.AfterFunc(RetrasoBusqueda, func() { p.cargarDocumentos(strings.TrimSpace(q)) })
	}
}

// reintentarCon es el botón de los estados de error de una sección: entrar si la sesión
// caducó, pedirla otra vez si no.
func (p *Pantalla) reintentarCon(s Seccion, recargar func()) func() {
	return func() {
		if p.faseDe(s) == SinSesion {
			p.entrar()
			return
		}
		recargar()
	}
}

func (p *Pantalla) faseDe(s Seccion) Fase {
	switch s {
	case CompartidoConmigo:
		return p.sec.compartido.Fase
	case Documentos:
		return p.sec.documentos.Fase
	case MiUnidad, Recientes, Favoritos:
		return p.explor.Fase
	case Papelera:
		return p.papelera.Fase
	case UnidadesDeEquipo:
		return p.sec.equipos.Fase
	case Nube:
		return p.sec.nube.Fase
	}
	return Cargando
}

// ---- «Recientes» y «Favoritos» ----

func (p *Pantalla) cargarRecientes() {
	p.cargarPlana(Recientes, func(ctx context.Context) (api.Compartidos, string, error) { return p.svc.Recent(ctx, "") })
}

func (p *Pantalla) cargarDestacados() {
	p.cargarPlana(Favoritos, func(ctx context.Context) (api.Compartidos, string, error) {
		items, err := p.svc.Favorites(ctx)
		return items, "", err
	})
}

// cargarPlana pide una de las dos y la pinta en el explorador, si es lo que se sigue
// mirando cuando llega. Corre en su propia rutina.
func (p *Pantalla) cargarPlana(s Seccion, pedir func(context.Context) (api.Compartidos, string, error)) {
	epoca, e := p.epocaPlana.Add(1), p.explor
	enHilo(func() {
		if e.Plana != s {
			return
		}
		e.Fase, e.HayMas, e.CargandoMas, e.MasFallida = Cargando, false, false, false
		p.sec.cursorRecientes = ""
		e.AlPrincipio()
		p.Repintar()
	})
	if p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	items, cursor, err := pedir(ctx)
	elementos := DePlanos(items)
	enHilo(func() {
		if e.Plana != s || p.epocaPlana.Load() != epoca {
			return
		}
		e.Elementos, p.sec.cursorRecientes = elementos, cursor
		e.HayMas = err == nil && cursor != ""
		clear(e.Seleccion)
		p.ancla = -1
		if s == Favoritos {
			// Todo lo listado lo es: así la estrella sale bien aunque la carga del conjunto
			// no haya vuelto todavía.
			for _, el := range elementos {
				p.favoritos[el.ID] = true
			}
		}
		e.Fase = FaseDe(err, p.hayRed() || err == nil, len(elementos))
		p.Repintar()
	})
}

// masRecientes pide la tanda siguiente. Un fallo no tumba lo ya pintado: se avisa y se
// conserva el cursor para volver a intentarlo.
func (p *Pantalla) masRecientes() {
	e, cursor, epoca := p.explor, p.sec.cursorRecientes, p.epocaPlana.Load()
	if e.CargandoMas || cursor == "" || p.svc == nil {
		return
	}
	e.CargandoMas, e.MasFallida = true, false
	go func() {
		// Aparte y no aquí: la lista lo pide mientras se pinta.
		enHilo(p.Repintar)
		ctx, cancelar := p.ctx()
		defer cancelar()
		items, sig, err := p.svc.Recent(ctx, cursor)
		enHilo(func() {
			if e.Plana != Recientes || p.epocaPlana.Load() != epoca {
				return
			}
			e.CargandoMas = false
			if err != nil {
				e.MasFallida = true
				p.avisar(ui.AvisoPeligro, p.tr.T("files.loadMoreFailed", nil), "")
				p.Repintar()
				return
			}
			e.Elementos = append(e.Elementos, DePlanos(items)...)
			p.sec.cursorRecientes = sig
			e.HayMas = sig != ""
			p.Repintar()
		})
	}()
}

// DePlanos convierte una lista del servicio en elementos SIN reordenarla: «Recientes» y
// «Destacados» van en el orden en que el servicio los manda.
func DePlanos(c api.Compartidos) []Elemento {
	out := make([]Elemento, 0, len(c))
	for _, x := range c {
		e := deCompartido(x)
		e.Ruta = x.Path
		out = append(out, e)
	}
	return out
}

// ---- «Compartido conmigo» ----

func (p *Pantalla) cargarCompartido() {
	c := p.sec.compartido
	enHilo(func() { c.Fase = Cargando; p.Repintar() })
	if p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	raices, err := p.cuenta().SharedWithMe(ctx)
	enHilo(func() {
		c.Raices = raices
		c.Fase = FaseDe(err, p.hayRed() || err == nil, len(raices))
		p.Repintar()
		if id := p.pedidoCompartido; id != "" && err == nil {
			p.pedidoCompartido = ""
			if i := slices.IndexFunc(raices, func(r api.Compartido) bool { return r.ID == id }); i >= 0 {
				p.abrirRaizCompartida(raices[i])
			}
		}
	})
	if p.enBoveda() {
		p.cargarServidor()
	}
}

// abrirRaizCompartida entra en una carpeta compartida o descarga un fichero compartido.
func (p *Pantalla) abrirRaizCompartida(r api.Compartido) {
	if r.ID == "" {
		return
	}
	if !r.IsDir {
		p.verODescargarCompartido(r, r.ID, "")
		return
	}
	c := p.sec.compartido
	raiz := r
	c.Raiz, c.Subcamino, c.Permiso = &raiz, "", r.Permission
	p.engancharPeticion(r)
	go p.cargarCarpetaCompartida()
}

// engancharPeticion pone la salida de la franja de una raíz en lectura: pedir acceso a
// quien la compartió, y, al llegar su concesión por el Hub, volver a leerla con permiso.
func (p *Pantalla) engancharPeticion(r api.Compartido) {
	c := p.sec.compartido
	if p.svc == nil || r.Permission == "edit" {
		c.Peticion.Soltar()
		c.Peticion = peticion.Estado{}
		return
	}
	pedida := r.EditRequested
	peticion.Enganchar(&c.Peticion, p.cuenta().Peticiones(r.ID), peticion.Opciones{
		SinPermiso: true,
		YaPedida:   func(context.Context) (bool, error) { return pedida, nil },
		Recomponer: p.Repintar,
		T:          p.tr.T,
		Concedido:  "drive.access.granted", Recurso: r.ID,
		AlConceder: func() {
			if c.Raiz != nil && c.Raiz.ID == r.ID {
				c.Permiso = "edit"
				go p.cargarCarpetaCompartida()
			}
		},
	})
}

// abrirEnCompartido entra en una subcarpeta, o enseña o descarga el fichero.
func (p *Pantalla) abrirEnCompartido(x api.Compartido) {
	c := p.sec.compartido
	if c.Raiz == nil {
		return
	}
	if x.IsDir {
		c.Subcamino = x.Path
		go p.cargarCarpetaCompartida()
		return
	}
	p.verODescargarCompartido(x, c.Raiz.ID, x.Path)
}

// verODescargarCompartido enseña en la vista previa un texto (hasta 1 MB) o una imagen
// ráster compartidos contigo, con su «Descargar» en el pie; lo demás se descarga, como
// antes. Ninguna app de la suite abre un fichero de otra persona, de ahí el `sinApp`.
func (p *Pantalla) verODescargarCompartido(x api.Compartido, raiz, sub string) {
	bajar := func() { go p.descargarCompartido(raiz, sub, x.Name) }
	el := deCompartido(x)
	if p.svc == nil || TipoVista(el, true) == "" {
		bajar()
		return
	}
	p.abrirVista(el, true, func(ctx context.Context) (io.ReadCloser, error) { return p.cuenta().SharedContent(ctx, raiz, sub) }, bajar)
}

// cargarCarpetaCompartida pide lo de dentro. Un 403 o un 404 es que el share se revocó o
// caducó mientras se miraba: el servicio deniega por defecto y no dice si existe.
func (p *Pantalla) cargarCarpetaCompartida() {
	c := p.sec.compartido
	var raiz, sub string
	fyne.DoAndWait(func() {
		c.FaseCarpeta, c.Denegada = Cargando, false
		if c.Raiz != nil {
			raiz, sub = c.Raiz.ID, c.Subcamino
		}
		p.Repintar()
	})
	if raiz == "" || p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	l, err := p.cuenta().SharedList(ctx, raiz, sub)
	enHilo(func() {
		if c.Raiz == nil || c.Raiz.ID != raiz || c.Subcamino != sub {
			return
		}
		codigoErr := codigo(err)
		c.Denegada = codigoErr == http.StatusForbidden || codigoErr == http.StatusNotFound
		c.Carpeta = l.Items
		if l.Permission != "" {
			c.Permiso = l.Permission
		}
		c.FaseCarpeta = FaseDe(err, p.hayRed() || err == nil, len(l.Items))
		p.Repintar()
	})
}

// descargarCompartido baja un fichero compartido a la carpeta de descargas.
func (p *Pantalla) descargarCompartido(raiz, sub, nombre string) {
	if p.svc == nil {
		return
	}
	ctx, cancelar := conPlazo(context.Background(), -1)
	defer cancelar()
	ruta, err := DescargarCompartido(ctx, p.cuenta(), raiz, sub, nombre)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("files.error.network", nil), motivo(err))
		return
	}
	p.avisar(ui.AvisoExito, nombre, ruta)
}

// subirACompartida es «Subir aquí»: el selector del sistema y, fichero a fichero, a la
// carpeta compartida. Con permiso de solo lectura el servicio dice 403, y se dice.
func (p *Pantalla) subirACompartida() {
	c := p.sec.compartido
	if p.ElegirFicheros == nil || c.Raiz == nil || !c.PuedeEditar() || c.Subiendo {
		return
	}
	raiz, sub := c.Raiz.ID, c.Subcamino
	p.ElegirFicheros(func(entradas []Entrada) {
		if len(entradas) == 0 {
			return
		}
		c.Subiendo = true
		p.Repintar()
		go func() {
			ctx := context.Background() // el plazo es de cada fichero (conPlazo)
			// Uno que falla no para los demás, y se dice cuáles faltan. Sin permiso, ninguno.
			var fallidos []string
			var fallo error
			for i, e := range entradas {
				err := subirACompartidaUno(ctx, p.cuenta(), raiz, sub, e)
				if err == nil {
					continue
				}
				fallidos, fallo = append(fallidos, e.nombre()), err
				if codigo(err) == http.StatusForbidden {
					cerrar(entradas[i+1:])
					fallidos = append(fallidos, nombresDeEntradas(entradas[i+1:])...)
					break
				}
			}
			enHilo(func() { c.Subiendo = false; p.Repintar() })
			tono, titulo := resumenSubida(p.tr, len(entradas)-len(fallidos), len(entradas), fallo)
			if codigo(fallo) == http.StatusForbidden {
				titulo = p.tr.T("shared.uploadDenied", nil)
			}
			p.avisar(tono, titulo, primerosNombres(p.tr, fallidos))
			p.cargarCarpetaCompartida()
		}()
	})
}

// ---- «Documentos» ----

// cargarDocumentos pide los documentos de Docs, filtrados por título en el servicio.
func (p *Pantalla) cargarDocumentos(q string) {
	d := p.sec.documentos
	enHilo(func() { d.Fase = Cargando; p.Repintar() })
	if p.Docs == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	docs, _, err := p.Docs.List(ctx, api.DocsFilter{Query: q, Limit: 50})
	out := make([]Documento, 0, len(docs))
	for _, x := range docs {
		out = append(out, Documento{ID: x.ID, Titulo: x.Title, Tipo: x.Kind, Cambiado: x.UpdatedAt})
	}
	enHilo(func() {
		if strings.TrimSpace(d.Consulta) != q {
			return // se ha seguido escribiendo
		}
		d.Documentos, d.Ahora = out, time.Now()
		d.Fase = FaseDe(err, p.hayRed() || err == nil, len(out))
		p.Repintar()
	})
}

// abrirDocumento lleva al editor de Docs, que es una página web (ver crearDoc).
func (p *Pantalla) abrirDocumento(d Documento) {
	_ = api.AbrirFuera(p.abridor(), api.EnlaceDocumento(p.apex(), p.org(), d.ID, d.Tipo))
}
