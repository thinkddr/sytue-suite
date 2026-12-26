// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Guardar un documento protegido SIN quitarle la protección.
//
// Hasta aquí, cualquier cambio sobre un PDF con contraseña —una nota, un campo
// rellenado, una página girada— lo reescribía EN CLARO y sin decirlo: quien lo
// abría con su contraseña, lo anotaba y lo devolvía a su carpeta dejaba ahí una
// copia que ya no pedía nada. Acrobat y Foxit guardan con la misma protección que
// traía el documento, y eso es lo que se hace ahora:
//
//   - el /Encrypt se copia TAL CUAL (sus /O, /U, /OE, /UE, /Perms o
//     /Recipients), así que la misma contraseña —o el mismo certificado— lo
//     sigue abriendo, con los mismos permisos;
//   - la clave es la del original, y con ella se cifra cada objeto como pide su
//     /Encrypt: RC4 o AES-128 con la clave derivada del número del objeto, o
//     AES-256 con la del fichero;
//   - el primer /ID se conserva, porque en las revisiones 2 a 4 entra en la
//     derivación de la clave: con otro, la contraseña dejaría de valer.
//
// Lo que NO hereda la protección, y por qué: quitarla (DesprotegerPDF, que es
// justo eso), ponerle otra (ProtegerPDF), archivarlo (PDF/A prohíbe el cifrado)
// y la reescritura con que se firma un documento que no admite anexo, que se
// documenta en la interfaz.
package pdf

import "bytes"

// cifradorHeredado devuelve el cifrador que reproduce la protección del
// documento, o nil si no la tiene o no se puede reproducir: un documento que
// solo cifra sus adjuntos y se abrió sin su contraseña no tiene con qué cifrar
// uno nuevo.
func (d *PDFDoc) cifradorHeredado() *cifradorPDF {
	c := d.cripto
	if c == nil || c.sinClave || c.encrypt == nil {
		return nil
	}
	return &cifradorPDF{heredado: c, id: c.id0, sinCifrar: map[int]bool{}}
}

// longitudesDeLaClave corrige, en el /Encrypt heredado, las longitudes que no
// cuadran con la clave con que se descifró: la de fuera va en bits, y la de cada
// filtro de /CF en bytes o en bits según quién lo escribiera. El lector tolera un
// /Length 0 —en AES-256 no entra en la clave—, pero copiado tal cual deja una
// copia que PDFium no abre («Incorrect password»: medido con 0; con 128, con 256
// o sin /Length, sí). Lo que ya cuadra no se toca, y una protección sana sale
// idéntica.
func longitudesDeLaClave(enc pdfDict, n int) {
	if enc == nil || n == 0 {
		return
	}
	if v, hay := enc["Length"]; hay {
		if l, ok := comoEntero(v); !ok || l != int64(8*n) {
			enc["Length"] = int64(8 * n)
		}
	}
	cf, _ := enc["CF"].(pdfDict)
	for _, f := range cf {
		filtro, _ := f.(pdfDict)
		v, hay := filtro["Length"]
		if !hay {
			continue
		}
		if l, ok := comoEntero(v); !ok || (l != int64(n) && l != int64(8*n)) {
			filtro["Length"] = int64(n)
		}
	}
}

// cifradorDelAnexo es el cifrador con que se escribe lo que se anexe al
// documento (nil: en claro) y si se puede anexar. Uno que solo cifra sus
// adjuntos y se abrió sin su contraseña admite el anexo en claro, que es como su
// /Encrypt pide las cadenas y los flujos; lo que no admite es un adjunto nuevo,
// y eso lo mira quien adjunta.
func (d *PDFDoc) cifradorDelAnexo() (*cifradorPDF, bool) {
	if d.cripto == nil || d.cripto.sinClave {
		return nil, true
	}
	c := d.cifradorHeredado()
	return c, c != nil
}

// xmpEnClaroAlAnexar deja fuera del cifrado el XMP del catálogo si el documento
// lo pide en claro. `raizNueva` es el catálogo que se anexa, si se reescribe; si
// no, el XMP es el del catálogo que hay.
func (c *cifradorPDF) xmpEnClaroAlAnexar(d *PDFDoc, raizNueva pdfObj) {
	if c == nil {
		return
	}
	xmp := d.xmpDelCatalogo()
	if raiz, hay := raizNueva.(pdfDict); hay {
		xmp = 0
		if r, ok := raiz["Metadata"].(pdfRef); ok {
			xmp = r.Num
		}
	}
	if c.heredado.metadatosEnClaro(xmp, xmp) {
		c.sinCifrar[xmp] = true
	}
}

// codigoDeIntegridad: si la protección heredada lleva código de integridad
// (pdfmac.go), pone en el tráiler el /AuthCode que se sella al terminar y
// devuelve la clave con que sellarlo. Nil si no lo lleva, o si el tráiler ya
// trae el suyo: el de la firma que se anexa, que lo lleva dentro.
func (c *cifradorPDF) codigoDeIntegridad(trailer pdfDict) []byte {
	if c == nil || c.heredado == nil {
		return nil
	}
	kek := c.heredado.kekMAC()
	if kek == nil {
		return nil
	}
	if _, enFirma := trailer["AuthCode"]; enFirma {
		return nil
	}
	trailer["AuthCode"] = authCodeProvisional()
	return kek
}

// anexoCifrable: lo que se anexe se puede escribir como pide su /Encrypt.
func (d *PDFDoc) anexoCifrable() bool {
	_, ok := d.cifradorDelAnexo()
	return ok
}

// releer abre unos bytes salidos de este documento con lo mismo con que se abrió
// él: como conservan su protección, sin la contraseña no se leerían.
func (d *PDFDoc) releer(datos []byte) (*PDFDoc, error) {
	clave := ""
	if d.cripto != nil {
		clave = d.cripto.contrasena
	}
	return LeerPDFConClave(datos, clave)
}

// cifrar es lo contrario de aplicar: cifra los datos del objeto num con el
// filtro dado.
func (c *criptoPDF) cifrar(modo modoCifrado, datos []byte, num, gen int) []byte {
	if modo == modoNinguno {
		return datos
	}
	clave := c.claveDeObjeto(num, gen, modo)
	if modo == modoAES {
		return cifrarAES(clave, datos)
	}
	return rc4Aplicar(clave, datos)
}

// modoDelFlujo es el filtro con que va cifrado un flujo: el de los adjuntos si es
// un fichero incrustado y el que nombre su propio /Crypt si lo lleva; si no, el
// de los flujos. Lo usan la lectura y la escritura: si no coincidieran, lo que se
// guarda no se podría volver a leer. `resolver` es el del documento al leer; al
// escribir, el diccionario ya va con sus valores directos.
func (c *criptoPDF) modoDelFlujo(dict pdfDict, resolver func(pdfObj) pdfObj) modoCifrado {
	modo := c.flujos
	if t, _ := resolver(dict["Type"]).(pdfName); t == "EmbeddedFile" {
		modo = c.adjuntos
	}
	filtros := nombresDeFiltro(resolver(dict["Filter"]), resolver)
	if len(filtros) == 0 || filtros[0] != "Crypt" {
		return modo
	}
	nombre := pdfName("Identity")
	parms := resolver(dict["DecodeParms"])
	if a, ok := parms.(pdfArray); ok && len(a) > 0 {
		parms = resolver(a[0])
	}
	if p, ok := parms.(pdfDict); ok {
		if n, ok := resolver(p["Name"]).(pdfName); ok {
			nombre = n
		}
	}
	if m, ok := c.porNombre[nombre]; ok {
		return m
	}
	return modo
}

// nombresDeFiltro lee /Filter, que puede ser un nombre o una lista de nombres.
func nombresDeFiltro(f pdfObj, resolver func(pdfObj) pdfObj) []pdfName {
	switch v := f.(type) {
	case pdfName:
		return []pdfName{v}
	case pdfArray:
		out := make([]pdfName, 0, len(v))
		for _, x := range v {
			if n, ok := resolver(x).(pdfName); ok {
				out = append(out, n)
			}
		}
		return out
	}
	return nil
}

// directo es el resolver de un objeto que se va a escribir: sus valores ya son
// directos, o referencias del documento NUEVO, que aquí no se pueden seguir.
func directo(o pdfObj) pdfObj { return o }

// metadatosEnClaro dice si el objeto num es el XMP del documento y este pide
// dejarlo sin cifrar (/EncryptMetadata false, §7.6.5): así lo puede leer un
// buscador que no tenga la contraseña. Solo el del catálogo; los de páginas o
// imágenes van cifrados como todo lo demás.
func (c *criptoPDF) metadatosEnClaro(num, xmpDelCatalogo int) bool {
	return !c.metadatos && num != 0 && num == xmpDelCatalogo
}

// xmpDelCatalogo es el número del flujo /Metadata del catálogo, o 0.
func (d *PDFDoc) xmpDelCatalogo() int {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if r, ok := raiz["Metadata"].(pdfRef); ok {
		return r.Num
	}
	return 0
}

// esDiccionarioDeFirma: un /Sig o un /DocTimeStamp, que son los que llevan
// /ByteRange. Su /Contents NO va cifrado (§7.6.2): es el hueco que se rellena
// DESPUÉS de cifrar el resto, con la firma de los bytes ya escritos.
func esDiccionarioDeFirma(d pdfDict) bool {
	_, br := d["ByteRange"]
	_, contenido := d["Contents"]
	return br && contenido
}

// copiaDirecta copia un objeto resolviendo sus referencias: el /Encrypt se lee
// antes de tener la clave y se escribe en otro documento, donde los números de
// objeto del original ya no significan nada.
func (d *PDFDoc) copiaDirecta(o pdfObj, prof int) pdfObj {
	if prof > 16 {
		return pdfNull{}
	}
	switch v := d.resolver(o).(type) {
	case pdfDict:
		out := make(pdfDict, len(v))
		for k, x := range v {
			out[k] = d.copiaDirecta(x, prof+1)
		}
		return out
	case pdfArray:
		out := make(pdfArray, len(v))
		for i, x := range v {
			out[i] = d.copiaDirecta(x, prof+1)
		}
		return out
	case pdfString:
		return pdfString(bytes.Clone([]byte(v)))
	case nil:
		return pdfNull{}
	default:
		return v
	}
}
