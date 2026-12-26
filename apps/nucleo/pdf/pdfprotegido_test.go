// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"crypto/x509"
	"errors"
	"os"
	"strings"
	"testing"
)

// protegidoDePrueba es un documento protegido, la clave con que se abre y lo que
// dice su primera página.
type protegidoDePrueba struct {
	nombre, clave, texto string
	datos                []byte
	// pide: sin la clave no se abre (una contraseña de apertura o un certificado).
	pide bool
}

// protegidosDePrueba son las protecciones que existen en la práctica: RC4 y
// AES-128 (revisiones 3 y 4, con la clave derivada del número de cada objeto y
// del /ID), AES-256 con y sin contraseña de apertura —tres de ellos cifrados y
// firmados por pyHanko— y los dos con certificado de PDFBox.
func protegidosDePrueba(t *testing.T) []protegidoDePrueba {
	t.Helper()
	propio, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]protegidoDePrueba, 0, 5+len(casosPubSec))
	out = append(out, protegidoDePrueba{nombre: "aes256-propio", clave: "x", texto: "Contrato confidencial", datos: propio, pide: true})
	for _, c := range []struct{ nombre, clave string }{
		{"rc4", ""}, {"aes128", ""}, {"aes256", ""}, {"aes256-con-clave", "abrir"},
	} {
		b, err := os.ReadFile("testdata/cifrado-firmado/firmado-" + c.nombre + ".pdf")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, protegidoDePrueba{nombre: c.nombre, clave: c.clave, texto: "Firmado y cifrado", datos: b, pide: c.clave != ""})
	}
	for _, c := range casosPubSec {
		b := leerPubSec(t, c.pdf)
		out = append(out, protegidoDePrueba{nombre: c.pdf, clave: fichaDe(t, b, c.p12, c.clave), texto: strings.Fields(c.texto)[0], datos: b, pide: true})
	}
	return out
}

// mismoEncrypt compara el /Encrypt de dos documentos tal como está en el fichero.
func mismoEncrypt(a, b *PDFDoc) bool {
	if a.cripto == nil || b.cripto == nil {
		return false
	}
	return bytes.Equal(serializarObjetoPDF(a.cripto.encrypt), serializarObjetoPDF(b.cripto.encrypt))
}

// Girar (reescribe el documento entero) y anotar (lo reescribe, o lo anexa si
// está firmado) dejan el documento con SU protección: el mismo /Encrypt, la misma
// contraseña o el mismo certificado, y el contenido legible con ellos. Antes salía
// en claro y sin avisar.
func TestGuardarUnProtegidoConservaSuProteccion(t *testing.T) {
	nota := []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "Revisado"}}
	for _, p := range protegidosDePrueba(t) {
		t.Run(p.nombre, func(t *testing.T) {
			original, err := LeerPDFConClave(p.datos, p.clave)
			if err != nil {
				t.Fatal(err)
			}
			operaciones := map[string]func(*PDFDoc) ([]byte, error){
				"girar": func(d *PDFDoc) ([]byte, error) {
					d.PermitirInvalidarFirmas()
					return RotarPaginasPDF(d, map[int]int{0: 90})
				},
				"anotar":  func(d *PDFDoc) ([]byte, error) { return AnadirAnotacionesPDF(d, nota) },
				"extraer": func(d *PDFDoc) ([]byte, error) { return ExtraerPaginasPDF(d, []int{0}) },
			}
			for op, hacer := range operaciones {
				d, err := LeerPDFConClave(p.datos, p.clave)
				if err != nil {
					t.Fatal(err)
				}
				salida, err := hacer(d)
				if err != nil {
					t.Fatalf("%s: %v", op, err)
				}
				if _, err := LeerPDF(salida); p.pide && err == nil {
					t.Errorf("%s: se abre sin su clave", op)
				}
				d2, err := LeerPDFConClave(salida, p.clave)
				if err != nil {
					t.Fatalf("%s: no se abre con su clave: %v", op, err)
				}
				if !d2.EstaCifrado() || !mismoEncrypt(original, d2) {
					t.Errorf("%s: la protección cambió", op)
				}
				if txt, err := d2.TextoPlano(0); err != nil || !strings.Contains(txt, p.texto) {
					t.Errorf("%s: texto %q, %v; quería %q", op, txt, err, p.texto)
				}
				if op == "anotar" {
					if a := d2.AnotacionesDelDocumento(); len(a) == 0 || a[len(a)-1].Texto != "Revisado" {
						t.Errorf("anotar: la nota no se lee: %+v", a)
					}
				}
			}
		})
	}
}

// La contraseña de propietario sigue abriendo con todos los permisos: el /Encrypt
// es el mismo, con su /O y su /U.
func TestLaContrasenaDePropietarioSobreviveAlGuardar(t *testing.T) {
	b, err := os.ReadFile("testdata/cifrado-firmado/firmado-rc4.pdf")
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	d.PermitirInvalidarFirmas()
	girado, err := RotarPaginasPDF(d, map[int]int{0: 90})
	if err != nil {
		t.Fatal(err)
	}
	dueno, err := LeerPDFConClave(girado, "propietario")
	if err != nil {
		t.Fatal(err)
	}
	if dueno.PermisosDelDocumento().SoloConClaveDeDueno {
		t.Error("la contraseña de propietario ya no abre como propietario")
	}
}

// Un /Encrypt con una longitud dañada que el lector toleró —en AES-256 no entra
// en la clave— no se copia tal cual al reescribir: con /Length 0, PDFium no abre
// la copia («Incorrect password»). Sale la de la clave con que se descifró, y la
// contraseña sigue abriéndola.
func TestReescribirUnProtegidoConLaLongitudDanada(t *testing.T) {
	propio, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ nombre, viejo, nuevo string }{
		{"fuera", "/Length 256 ", "/Length 0   "},
		{"filtro", "/Length 32 ", "/Length 0  "},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if n := bytes.Count(propio, []byte(c.viejo)); n != 1 {
				t.Fatalf("%q aparece %d veces", c.viejo, n)
			}
			danado := bytes.Replace(propio, []byte(c.viejo), []byte(c.nuevo), 1)
			d, err := LeerPDFConClave(danado, "x")
			if err != nil {
				t.Fatal(err)
			}
			salida, err := CombinarPDF(d)
			if err != nil {
				t.Fatal(err)
			}
			d2, err := LeerPDFConClave(salida, "x")
			if err != nil {
				t.Fatal(err)
			}
			enc := d2.cripto.encrypt
			filtro, _ := enc["CF"].(pdfDict)["StdCF"].(pdfDict)
			if l, _ := comoEntero(enc["Length"]); l != 256 {
				t.Errorf("/Length %v; quería 256", enc["Length"])
			}
			if l, _ := comoEntero(filtro["Length"]); l != 32 {
				t.Errorf("/CF /StdCF /Length %v; quería 32", filtro["Length"])
			}
			if txt, err := d2.TextoPlano(0); err != nil || !strings.Contains(txt, "Contrato confidencial") {
				t.Errorf("texto %q, %v", txt, err)
			}
		})
	}
}

// Quitar la protección y archivar siguen saliendo en claro: es lo que piden.
func TestDesprotegerYArchivarNoHeredan(t *testing.T) {
	for _, p := range protegidosDePrueba(t)[:1] {
		d, err := LeerPDFConClave(p.datos, p.clave)
		if err != nil {
			t.Fatal(err)
		}
		claro, err := DesprotegerPDF(d)
		if err != nil {
			t.Fatal(err)
		}
		if d2, err := LeerPDF(claro); err != nil || d2.EstaCifrado() {
			t.Errorf("desproteger: %v, cifrado %v", err, d2 != nil && d2.EstaCifrado())
		}
	}
}

// Firmar un documento protegido va por anexo y lo deja protegido: lo nuevo se
// cifra con su clave y el /Contents de la firma no (§7.6.2). La firma que ya
// tenía sigue íntegra y sin cambios detrás que no se permitan, y la nueva
// también. Antes se negaba y el servidor caía a reescribirlo en claro.
func TestFirmarUnProtegidoPorAnexo(t *testing.T) {
	anclas := x509.NewCertPool()
	b, err := os.ReadFile("testdata/cifrado-firmado/autoridad.crt")
	if err != nil {
		t.Fatal(err)
	}
	anclas.AppendCertsFromPEM(b)
	certPEM, clavePEM := identidadDePrueba(t)
	for _, p := range protegidosDePrueba(t)[1:5] {
		t.Run(p.nombre, func(t *testing.T) {
			d, err := LeerPDFConClave(p.datos, p.clave)
			if err != nil {
				t.Fatal(err)
			}
			firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Motivo: "Visto bueno"})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(firmado, p.datos) {
				t.Fatal("no se anexó")
			}
			d2, err := LeerPDFConClave(firmado, p.clave)
			if err != nil {
				t.Fatal(err)
			}
			if !mismoEncrypt(d, d2) {
				t.Error("la protección cambió")
			}
			fs := d2.VerificarFirmas(OpcionesVerificacion{Anclas: anclas})
			if len(fs) != 2 {
				t.Fatalf("%d firmas", len(fs))
			}
			if f := fs[0]; !f.Integra || f.Veredicto != VeredictoValida {
				t.Errorf("la primera: íntegra %v, veredicto %q, motivos %v", f.Integra, f.Veredicto, f.Motivos)
			}
			if f := fs[1]; !f.Integra || f.Motivo != "Visto bueno" {
				t.Errorf("la nueva: íntegra %v, motivo %q", f.Integra, f.Motivo)
			}
			// Lo nuevo va cifrado: el motivo no está en claro en el fichero.
			if bytes.Contains(firmado[len(p.datos):], []byte("Visto bueno")) {
				t.Error("el motivo de la firma va en claro")
			}
		})
	}
}

// El índice, las propiedades, los campos nuevos y las respuestas van por anexo, y
// sobre un documento protegido se negaban. Ahora se anexan cifrados.
func TestAnexarAUnProtegido(t *testing.T) {
	p := protegidosDePrueba(t)[4] // aes256-con-clave, firmado
	operaciones := map[string]func(*PDFDoc) ([]byte, error){
		"indice": func(d *PDFDoc) ([]byte, error) {
			return EscribirIndicePDF(d, []Marcador{{Titulo: "Portada", Pagina: 0}})
		},
		"metadatos": func(d *PDFDoc) ([]byte, error) {
			out, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Título nuevo")})
			return out, err
		},
		"campo": func(d *PDFDoc) ([]byte, error) {
			return AnadirCamposPDF(d, []CampoNuevo{{Nombre: "dni", Tipo: CampoTexto, Pagina: 0, Rect: [4]float64{50, 50, 200, 70}}})
		},
	}
	for op, hacer := range operaciones {
		d, err := LeerPDFConClave(p.datos, p.clave)
		if err != nil {
			t.Fatal(err)
		}
		salida, err := hacer(d)
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		if !bytes.HasPrefix(salida, p.datos) {
			t.Errorf("%s: no se anexó", op)
		}
		if _, err := LeerPDF(salida); !errors.Is(err, ErrPDFClaveIncorrecta) {
			t.Errorf("%s: sin su contraseña: %v", op, err)
		}
		d2, err := LeerPDFConClave(salida, p.clave)
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		switch op {
		case "indice":
			if m := d2.IndiceDelDocumento(); len(m) != 1 || m[0].Titulo != "Portada" {
				t.Errorf("indice: %+v", m)
			}
		case "metadatos":
			if m := d2.Huella(); m.Titulo != "Título nuevo" {
				t.Errorf("metadatos: %+v", m)
			}
		case "campo":
			if c := d2.CamposDelFormulario(); len(c) == 0 {
				t.Errorf("campo: no hay campos")
			}
		}
		if f := d2.VerificarFirmas(OpcionesVerificacion{}); len(f) != 1 || !f[0].Integra {
			t.Errorf("%s: la firma: %+v", op, f)
		}
	}
}

// /EncryptMetadata false deja el XMP del catálogo en claro (§7.6.5), y leerlo
// descifrándolo daba basura. Es el AES256ExposedMeta de PDFBox.
func TestElXMPEnClaroSeLeeEnClaro(t *testing.T) {
	c := casosPubSec[1]
	b := leerPubSec(t, c.pdf)
	d, err := LeerPDFConClave(b, fichaDe(t, b, c.p12, c.clave))
	if err != nil {
		t.Fatal(err)
	}
	if d.cripto.metadatos {
		t.Fatal("el caso de prueba ya no es /EncryptMetadata false")
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	st, ok := d.resolver(raiz["Metadata"]).(*pdfStream)
	if !ok {
		t.Fatal("no tiene XMP")
	}
	xmp, err := d.datosDeFlujo(st)
	if err != nil || !bytes.Contains(xmp, []byte("xmpmeta")) {
		t.Errorf("XMP = %.60q, %v", xmp, err)
	}
}

// Un AES-256 de pyHanko lleva el código de integridad de ISO/TS 32004: lo
// comprueba el lector al abrirlo y, si lo anexado no lo renueva, da el documento
// por alterado. Lo que guardamos lo renueva, tanto suelto (anotar, girar, índice)
// como dentro de la firma (firmar), y el de pyHanko se comprueba con el mismo
// código: si los dos lados cuadran, no es una convención privada.
func TestElCodigoDeIntegridadSeRenueva(t *testing.T) {
	certPEM, clavePEM := identidadDePrueba(t)
	nota := []Anotacion{{Pagina: 0, Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "Revisado"}}
	operaciones := map[string]func(*PDFDoc) ([]byte, error){
		"anotar": func(d *PDFDoc) ([]byte, error) { return AnadirAnotacionesPDF(d, nota) },
		"girar": func(d *PDFDoc) ([]byte, error) {
			d.PermitirInvalidarFirmas()
			return RotarPaginasPDF(d, map[int]int{0: 90})
		},
		"indice": func(d *PDFDoc) ([]byte, error) {
			return EscribirIndicePDF(d, []Marcador{{Titulo: "Portada", Pagina: 0}})
		},
		"rotulos": func(d *PDFDoc) ([]byte, error) {
			return EscribirRotulosPDF(d, []TramoDeRotulos{{Desde: 1, Estilo: "r", Prefijo: "ñ", Primero: 1}})
		},
		"para la web": func(d *PDFDoc) ([]byte, error) {
			salida, _, err := ComprimirParaLaWebPDF(d, CompresionSinPerdida)
			return salida, err
		},
		"firmar": func(d *PDFDoc) ([]byte, error) {
			return FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM})
		},
	}
	conCodigo := 0
	for _, p := range protegidosDePrueba(t) {
		d, err := LeerPDFConClave(p.datos, p.clave)
		if err != nil {
			t.Fatal(err)
		}
		if d.cripto.kekMAC() == nil {
			continue
		}
		conCodigo++
		t.Run(p.nombre, func(t *testing.T) {
			if err := d.comprobarMAC(); err != nil {
				t.Fatalf("el de pyHanko: %v", err)
			}
			for op, hacer := range operaciones {
				d, err := LeerPDFConClave(p.datos, p.clave)
				if err != nil {
					t.Fatal(err)
				}
				salida, err := hacer(d)
				if err != nil {
					t.Fatalf("%s: %v", op, err)
				}
				d2, err := LeerPDFConClave(salida, p.clave)
				if err != nil {
					t.Fatalf("%s: %v", op, err)
				}
				if err := d2.comprobarMAC(); err != nil {
					t.Errorf("%s: %v", op, err)
				}
				enFirma, _ := d2.trailer["AuthCode"].(pdfDict)["MACLocation"].(pdfName)
				if quiere := pdfName("Standalone"); op == "firmar" {
					if enFirma != "AttachedToSig" {
						t.Errorf("firmar: el código va en %q, no en la firma", enFirma)
					}
				} else if enFirma != quiere {
					t.Errorf("%s: el código va en %q", op, enFirma)
				}
				// Un byte cambiado en lo cubierto y deja de cuadrar.
				alterado := bytes.Clone(salida)
				i := bytes.LastIndex(alterado, []byte("startxref"))
				alterado[i-2] ^= 0x01
				d3, err := LeerPDFConClave(alterado, p.clave)
				if err != nil {
					t.Fatalf("%s: alterado: %v", op, err)
				}
				if err := d3.comprobarMAC(); !errors.Is(err, errMACNoCuadra) {
					t.Errorf("%s: alterado: %v", op, err)
				}
			}
		})
	}
	if conCodigo != 2 {
		t.Errorf("%d documentos con código; los AES-256 de pyHanko son dos", conCodigo)
	}
}
