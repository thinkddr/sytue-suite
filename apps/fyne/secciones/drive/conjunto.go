// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build conjunto

package drive

// subcarpetaDocumentos: dentro de Sytue One (la etiqueta `conjunto`, solo en las tiendas
// de Apple) ~/Documents no es solo de Drive: ahí guardan también Docus, Photos y las
// demás secciones. Sin File Provider, la copia de Drive en «En mi iPhone» va a su
// propia carpeta, para no subir al Drive lo que nadie ha puesto en él
// (documentos.Textos.Subcarpeta). Desde el 2026-12-27 ningún conjunto lleva a Drive; esto
// es lo que hace falta si vuelve a ir dentro de uno.
const subcarpetaDocumentos = "Drive"
