// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package silabas

import "strings"

func lista(s string) []string { return strings.Fields(s) }

const (
	conLiquida       = "bl br cl cr dr fl fr gl gr kl kr pl pr tr vl vr"
	conLiquidaEslava = "bl br cl cr dl dr fl fr gl gr hl hr kl kr ml mr pl pr sl tl tr vl vr zl zr"
)

// idiomas son las reglas de cada uno. ponytail: sin diccionario de excepciones ni de palabras compuestas; con
// los patrones de Liang de cada idioma se dividiría más en los germánicos, el inglés y el húngaro.
var idiomas = map[string]*reglas{
	"es": {silabas: true, vocales: "aeiouáéíóúüy", juntas: lista("ch ll rr"), abren: lista(conLiquida)},
	"pt": {silabas: true, vocales: "aeiouáéíóúâêôãõàü", juntas: lista("ch lh nh"), abren: lista(conLiquida)},
	"it": {
		silabas: true, vocales: "aeiouàèéìíòóùúy", juntas: lista("ch gh gn"),
		abren: lista(conLiquida + " chl chr sb sc sch sd sf sg sgh sl sm sn sp sq sr st sv sz"),
	},
	"fr": {silabas: true, vocales: "aeiouyàâæéèêëîïôœùûüÿ", juntas: lista("ch ph th gn"), abren: lista(conLiquida + " chl chr phl phr thr")},
	"ro": {silabas: true, vocales: "aeiouăâîy", juntas: lista("ch gh"), abren: lista(conLiquida + " chl chr ghl")},
	"el": {
		silabas: true, vocales: "αεηιουωάέήίόύώϊϋΐΰ", juntas: lista("μπ ντ γκ τσ τζ"),
		abren: lista("βγ βδ βλ βρ γδ γλ γν γρ δρ θλ θν θρ κβ κλ κν κρ κτ μν πλ πν πρ πτ σβ σγ σγκ σθ σκ σλ σμ σμπ σν σντ σπ στ σφ σχ τμ τρ φθ φλ φρ φτ χθ χλ χν χρ χτ μπλ μπρ ντρ γκλ γκρ"),
	},
	"bg": {silabas: true, vocales: "аеиоуъюяѝ", juntas: lista("дж дз"), abren: lista("бл бр вл вр гл гр дл др кл кр пл пр сл тл тр фл фр хл хр")},
	"hr": {silabas: true, vocales: "aeiou", juntas: lista("dž lj nj"), abren: lista(conLiquidaEslava)},
	"sl": {silabas: true, vocales: "aeiou", juntas: lista("dž lj nj"), abren: lista(conLiquidaEslava)},
	"cs": {silabas: true, vocales: "aeiouyáéěíóúůý", juntas: lista("ch"), abren: lista(conLiquidaEslava + " chl chr př tř kř")},
	"sk": {silabas: true, vocales: "aeiouyáäéíóôúý", juntas: lista("ch dz dž"), abren: lista(conLiquidaEslava + " chl chr")},
	"pl": {silabas: true, vocales: "aeiouyąęó", juntas: lista("ch cz dz dź dż rz sz"), abren: lista(conLiquidaEslava + " chl chr prz trz krz brz drz chrz gł kł pł")},
	"lt": {silabas: true, vocales: "aeiouyąęėįųū", juntas: lista("ch dz dž"), abren: lista(conLiquida)},
	"lv": {silabas: true, vocales: "aeiouāēīū", juntas: lista("dz dž"), abren: lista(conLiquida)},
	"fi": {silabas: true, vocales: "aeiouyäöå", diptongos: lista("ai ei oi ui yi äi öi au eu ou iu äy öy ey iy ie uo yö")},
	"et": {silabas: true, vocales: "aeiouõäöü", diptongos: lista("ae ai ao au ea ei eo iu oa oe oi õe õi õu ui äe äi äu öe öi üi")},

	"en": {
		vocales: "aeiouy", pasan: 3, enteras: "lsfz", ante: "aou", detras: lista("inter under over super con com per sub"),
		antes: lista("tion tions tional sion sions ment ments ness nesses less lessly ful fully ship ships ward wards " +
			"ture tures tive tives tively cial cially tial tially cious ciously tious tiously"),
	},
	"de": {
		vocales: "aeiouyäöü", juntas: lista("sch ch ck ph th"), arrastra: lista("ung ungen ungs ieren iert ierung ierungen"),
		antes: lista("heit heiten keit keiten schaft schaften lich liche lichen licher liches lichem lichkeit tion tionen tional"),
	},
	"nl": {
		vocales: "aeiouyëïöü", juntas: lista("ch"), arrastra: lista("ing ingen"),
		antes: lista("heid heden lijk lijke schap schappen tie ties"),
	},
	"sv": {vocales: "aeiouyåäö", enteras: "l", antes: lista("ning ningar ningen het heten heter skap skapet skapen lig liga ligt tion tionen tioner")},
	"da": {vocales: "aeiouyæøå", antes: lista("ning ninger ningen hed heden heder skab skabet skaber lig lige ligt tion tionen tioner")},
	"nb": {vocales: "aeiouyæøå", antes: lista("ning ninger ningen het heten heter skap skapet lig lige sjon sjonen sjoner")},
	"hu": {vocales: "aeiouáéíóöőúüű", antes: lista("ság ságot ságok sága ságos ség séget ségek sége séges ban ben nak nek val vel")},
}
