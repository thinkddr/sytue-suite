// SPDX-License-Identifier: Apache-2.0
package certipdf

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/apps/certipdf"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/subida"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/certificados"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
)

// pdfVista es un presentador y su control montados sobre el repositorio privado de
// Drive del dispositivo verificado.
type pdfVista struct {
	pantalla *certipdf.Pantalla
	control  *control
}

// pdfStorage activa CertiPDF con un dispositivo: es la app CONSUMIDORA del
// repositorio privado de Drive, al que pide abrir, guardar, copiar, renombrar y
// papelera. El motor de PDF corre en LOCAL: nada del documento sale al servicio
// de transformación. Sin repositorio verificado no hay portada legible.
type pdfStorage struct {
	suite      *sesion.Suite
	aplicacion fyne.App
	ventana    fyne.Window
	traductor  *i18n.Translator

	// paleta es la de la barra mientras la sección está al frente; nil, si no.
	paleta func() *ui.PaletaDeLaSuite
	// alFrente dice si la sección es la que se ve.
	alFrente func() bool

	drive     *cifrado.AplicacionDrive
	errores   error
	vista     atomic.Pointer[pdfVista]
	montadaMu sync.Mutex
	montadaCh chan struct{}
	cerradaCh chan struct{}
}

func newPDFStorage(suite *sesion.Suite, application fyne.App, window fyne.Window, translate *i18n.Translator) (*pdfStorage, error) {
	host := &pdfStorage{
		suite: suite, aplicacion: application, ventana: window, traductor: translate,
		montadaCh: make(chan struct{}), cerradaCh: make(chan struct{}),
	}
	texto := func(key string) string { return translate.T(key, nil) }
	// El repositorio de Drive va siempre sobre la bóveda directa (ADR 0086).
	host.drive, host.errores = cifrado.NuevaAplicacionDrive(cifrado.AplicacionDriveConfig{
		Suite:     suite,
		Translate: texto,
		MontarBoveda: func(_ context.Context, cuenta cifrado.Cuenta, repository *privateDrive.Repository) (cifrado.ApplicationView, error) {
			return host.montar(cuenta, repository) //nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
		},
	})
	if host.drive == nil && host.errores == nil {
		host.errores = cifrado.ErrPrivateResources
	}
	return host, host.errores
}

// montar es el arranque real de la app: la pantalla de CertiPDF sobre la fachada
// privada de Drive. Lo que sube va al repositorio cifrado y lo que transforma corre
// en el dispositivo; el servicio de IA recibe el texto —o las páginas de un escaneo— solo
// cuando la persona le pregunta, sin el nombre ni el identificador del fichero (ADR 0098).
func (h *pdfStorage) montar(resources cifrado.Cuenta, repository *privateDrive.Repository) (cifrado.ApplicationView, error) {
	pdf, err := api.NewPDF(h.suite.URL("docs"), h.suite.URL("drive"), resources.HTTP(), nil).WithPrivateDrive(repository)
	if err != nil {
		return cifrado.ApplicationView{}, err
	}
	drive, err := api.NewDrive(h.suite.URL("drive"), resources.HTTP(), nil).WithPrivateData(repository)
	if err != nil {
		return cifrado.ApplicationView{}, err
	}
	drive = drive.ConAviso(h.suite.AvisarEscritura)
	// Las firmas hechas aquí se sellan con la autoridad del despliegue, a la que solo
	// llega el servicio de Docs: le va el resumen de la firma, nunca el documento. Y un
	// escaneo se reconoce en el equipo (tesseract o el OCR de Windows) o no se reconoce:
	// el servicio de OCR no lee la bóveda.
	local := api.PDFLocalDeLaBoveda(h.suite.URL("docs"), resources.HTTP())
	// Lo que se guarda, sube, renombra, firma o se manda a la papelera va al Drive
	// privado, que no pasa por HTTP: avisa al widget como ClienteConAviso.
	pdf = pdf.ConAviso(h.suite.AvisarEscritura)
	// El widget lee la carpeta «PDF» de ESTE Drive mientras esté abierto, y las peticiones
	// de firma del servicio: el Drive del servidor de la cuenta está congelado.
	h.suite.WidgetDesdePDFPrivado(resources.Context(), pdf, api.NewPDF(h.suite.URL("docs"), h.suite.URL("drive"), resources.HTTP(), nil))
	p := certipdf.NuevaPantalla(h.traductor.T)
	p.IA = api.NewIA(h.suite.URL("ai"), resources.HTTP(), nil)
	p.Idioma = string(h.traductor.Locale())
	// Dónde se dejó cada documento y cómo se lee, en este equipo: por el identificador del
	// fichero, nunca por su nombre ni por su carpeta.
	p.Almacen = h.suite.PorPersona()
	if ocr, ok := local.Reconocedor.(*api.PDFOCRDelEquipo); ok {
		p.NotaOCR = func() string { return certipdf.NotaOCRDelEquipo(h.traductor.Locale(), ocr.Donde()) }
	}
	// Las tarjetas y los almacenes del sistema, para firmar en dos pasos (ADR 0051).
	p.Almacenes = certificados.DelSistema
	// La rúbrica que la persona pidió recordar vive en su cuenta, no en el Drive: solo
	// viajan sus trazos, nunca el documento.
	p.Rubrica = api.NewAccount(h.suite.URL("id"), resources.HTTP(), nil)
	c := &control{a: h.aplicacion, s: h.suite, w: h.ventana, t: h.traductor, pdf: pdf, p: p}
	local.Autor = c.autor
	pdf.ConLocal(local)
	p.AlVolver = c.salir
	// Lo que falle al abrir desde la propia ventana se enseña en ella: no hay enlace
	// entrante al que devolverle el error.
	p.AlAbrirRuta = func(ruta string) { go func() { _ = c.abrirRuta(context.Background(), ruta, c.carpeta()) }() }
	p.AlReintentar = func() {
		if r, v := c.ultima(); r != "" {
			go func() { _ = c.abrirRuta(context.Background(), r, v) }()
		}
	}
	// Sin sesión se entra con Sytue ID en el navegador del sistema y, al volver, se
	// reintenta lo que se estaba abriendo.
	p.AlEntrar = func() {
		go func() {
			if err := h.suite.Entrar(context.Background()); err != nil {
				return
			}
			if r, v := c.ultima(); r != "" {
				_ = c.abrirRuta(context.Background(), r, v)
			}
		}()
	}
	// «Crear nuevo», «Abrir un archivo» y «Escanear»: en la portada y, abierto un
	// documento, en el grupo «Archivo» de la cinta.
	p.AlCrear = func() { go c.crear() }
	p.AlElegir = c.elegir
	p.AlAbrirLocal = func(ruta string) {
		go func() {
			c.abrirElegido(ruta)
			if dir := filepath.Dir(ruta); strings.HasPrefix(filepath.Base(dir), "sytue-firma-") {
				_ = os.RemoveAll(dir)
			}
		}()
	}
	p.AlEscanear = c.escanear
	p.AlPegar = c.pegar
	p.Atajos(h.ventana.Canvas())
	// Sin documento es la portada de la web (`PortadaPdf`): lo que hay en la carpeta
	// «PDF» del repositorio privado.
	p.MostrarPortada(pdf, h.traductor.Locale())
	// Lo que se anota va firmado con el nombre de quien ha entrado, como en la web.
	c.conocerAutor(h.suite.Estado())
	vista := &pdfVista{pantalla: p, control: c}
	h.vista.Store(vista)
	h.montadaMu.Lock()
	select {
	case <-h.montadaCh:
	default:
		close(h.montadaCh)
	}
	h.montadaMu.Unlock()
	h.usarPaleta()
	// Lo que se guardó en este equipo sin cuenta, para quien quiera tenerlo también en ella.
	subida.Ofrecer(subida.Oferta{
		App: h.aplicacion, Ventana: h.ventana, Idioma: h.traductor.Locale(), Producto: "pdf", Vida: resources.Context(), Alcance: resources.PrivateStorageScope(),
		Memoria:  "drive",
		AlFrente: h.alFrente,
		Abrir: func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error) {
			return subir.Ficheros(ctx, filepath.Join(e.Rutas.Datos, "Drive"), api.PDFCarpeta, drive)
		},
		AlCopiar: func() {
			if r := p.Portada.Refresco; r.Puede() {
				r.Actualizar()
			}
		},
	})
	return cifrado.ApplicationView{
		Object: p.Objeto(),
		Detach: func() {
			p.Cerrar()
			p.SoltarPaleta()
			if h.vista.Load() == vista {
				h.vista.Store(nil)
				h.montadaMu.Lock()
				h.montadaCh = make(chan struct{})
				h.montadaMu.Unlock()
			}
		},
	}, nil
}

// usarPaleta le da a la pantalla la paleta de la barra, si ya está montada y al frente. Se llama
// al montarla y cada vez que la sección pasa delante.
func (h *pdfStorage) usarPaleta() {
	if vista := h.vista.Load(); vista != nil && h.paleta != nil {
		vista.pantalla.UsarPaleta(h.paleta())
	}
}

func (h *pdfStorage) soltarPaleta() {
	if vista := h.vista.Load(); vista != nil {
		vista.pantalla.SoltarPaleta()
	}
}

// abrirFichero atiende un PDF pulsado en Drive (`sytue-pdf:/pdf?path=…&volver=…`) o
// uno de la máquina: sin repositorio montado no hay nada legible que abrir, y el
// fallo es explícito, nunca una portada vacía.
func (h *pdfStorage) abrirFichero(ctx context.Context, ap api.Apertura) error {
	vista := h.vista.Load()
	if vista == nil && h.suite != nil && h.suite.Estado().Dentro() {
		h.montadaMu.Lock()
		ch, cerrada := h.montadaCh, h.cerradaCh
		h.montadaMu.Unlock()
		if vista = h.vista.Load(); vista == nil {
			select {
			case <-ch:
				vista = h.vista.Load()
			case <-cerrada:
				return context.Canceled
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	if vista != nil {
		if ap.Local != "" {
			return vista.control.abrirLocal(ctx, ap.Local)
		}
		return vista.control.abrirRuta(ctx, ap.Ref.Ruta, ap.Volver)
	}
	return api.ErrPrivatePDFOperation
}

func (h *pdfStorage) Objeto() fyne.CanvasObject {
	if h.drive != nil {
		return h.drive.Objeto()
	}
	return container.NewStack()
}

func (h *pdfStorage) Start() {
	if h.drive != nil {
		h.drive.Start()
	}
}

func (h *pdfStorage) Close() {
	h.montadaMu.Lock()
	select {
	case <-h.cerradaCh:
	default:
		close(h.cerradaCh)
	}
	h.montadaMu.Unlock()
	if vista := h.vista.Load(); vista != nil {
		vista.pantalla.Cerrar()
	}
	if h.drive != nil {
		h.drive.Close()
	}
}
