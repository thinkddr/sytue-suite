// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import "git.sytue.eu/sytue/one/apps/nucleo/i18n"

// textosDeLapiz son los que la web no tiene: allí se retoca igual con lápiz que con ratón.
var textosDeLapiz = i18n.Propios{Base: baseDeLapiz, Traducciones: lapizEnLosDemas}

const (
	textoPresion = "presion"
	textoSinGoma = "singoma"
)

var baseDeLapiz = map[string][2]string{
	textoPresion: {"Grosor según la presión del lápiz", "Width follows pen pressure"},
	textoSinGoma: {"Esta herramienta no borra. Para quitar un retoque, deshazlo o elimina su paso.", "This tool can’t erase. To remove a retouch, undo it or delete its step."},
}

var lapizEnLosDemas = map[i18n.Locale]map[string]string{
	"bg": {textoPresion: "Дебелина според натиска на писалката", textoSinGoma: "Този инструмент не изтрива. За да премахнете ретуш, отменете го или изтрийте стъпката му."},
	"cs": {textoPresion: "Tloušťka podle tlaku pera", textoSinGoma: "Tento nástroj neumí mazat. Retuš odstraníte vrácením zpět nebo smazáním jejího kroku."},
	"da": {textoPresion: "Bredde efter pennens tryk", textoSinGoma: "Dette værktøj kan ikke viske ud. Fjern en retouchering ved at fortryde den eller slette dens trin."},
	"de": {textoPresion: "Breite nach Stiftdruck", textoSinGoma: "Dieses Werkzeug kann nicht radieren. Um eine Retusche zu entfernen, mach sie rückgängig oder lösche ihren Schritt."},
	"el": {textoPresion: "Πάχος ανάλογα με την πίεση της γραφίδας", textoSinGoma: "Αυτό το εργαλείο δεν σβήνει. Για να αφαιρέσετε ένα ρετουσάρισμα, αναιρέστε το ή διαγράψτε το βήμα του."},
	"et": {textoPresion: "Laius pliiatsi surve järgi", textoSinGoma: "See tööriist ei kustuta. Retuši eemaldamiseks võta see tagasi või kustuta selle samm."},
	"fi": {textoPresion: "Leveys kynän paineen mukaan", textoSinGoma: "Tällä työkalulla ei voi pyyhkiä. Poista retusointi kumoamalla se tai poistamalla sen vaihe."},
	"fr": {textoPresion: "Épaisseur selon la pression du stylet", textoSinGoma: "Cet outil ne gomme pas. Pour retirer une retouche, annulez-la ou supprimez son étape."},
	"ga": {textoPresion: "Leithead de réir bhrú an phinn", textoSinGoma: "Ní féidir leis an uirlis seo scriosadh. Chun athdhéanamh a bhaint, cealaigh é nó scrios a chéim."},
	"hr": {textoPresion: "Debljina prema pritisku olovke", textoSinGoma: "Ovaj alat ne briše. Da biste uklonili retuš, poništite ga ili izbrišite njegov korak."},
	"hu": {textoPresion: "Vastagság a toll nyomása szerint", textoSinGoma: "Ez az eszköz nem töröl. Retus eltávolításához vond vissza, vagy töröld a lépését."},
	"is": {textoPresion: "Breidd eftir þrýstingi pennans", textoSinGoma: "Þetta verkfæri strokar ekki út. Til að fjarlægja lagfæringu skaltu afturkalla hana eða eyða skrefi hennar."},
	"it": {textoPresion: "Spessore in base alla pressione della penna", textoSinGoma: "Questo strumento non cancella. Per togliere un ritocco, annullalo o elimina il suo passaggio."},
	"lt": {textoPresion: "Storis pagal rašiklio spaudimą", textoSinGoma: "Šis įrankis netrina. Norėdami pašalinti retušą, atšaukite jį arba ištrinkite jo žingsnį."},
	"lv": {textoPresion: "Biezums pēc pildspalvas spiediena", textoSinGoma: "Šis rīks nedzēš. Lai noņemtu retušu, atsauciet to vai izdzēsiet tā soli."},
	"mt": {textoPresion: "Ħxuna skont il-pressjoni tal-pinna", textoSinGoma: "Din l-għodda ma tħassarx. Biex tneħħi rtokk, annullah jew ħassar il-pass tiegħu."},
	"nb": {textoPresion: "Bredde etter pennens trykk", textoSinGoma: "Dette verktøyet kan ikke viske ut. Fjern en retusjering ved å angre den eller slette trinnet."},
	"nl": {textoPresion: "Dikte volgens pendruk", textoSinGoma: "Dit gereedschap kan niet gummen. Maak een retouche ongedaan of verwijder de stap om die weg te halen."},
	"pl": {textoPresion: "Grubość według nacisku rysika", textoSinGoma: "To narzędzie nie wymazuje. Aby usunąć retusz, cofnij go lub usuń jego krok."},
	"pt": {textoPresion: "Espessura consoante a pressão da caneta", textoSinGoma: "Esta ferramenta não apaga. Para remover um retoque, anule-o ou elimine o passo."},
	"ro": {textoPresion: "Grosime după apăsarea stiloului", textoSinGoma: "Acest instrument nu șterge. Ca să elimini un retuș, anulează-l sau șterge-i pasul."},
	"sk": {textoPresion: "Hrúbka podľa tlaku pera", textoSinGoma: "Tento nástroj nevie mazať. Retuš odstránite vrátením späť alebo vymazaním jej kroku."},
	"sl": {textoPresion: "Debelina glede na pritisk peresa", textoSinGoma: "To orodje ne briše. Če želite odstraniti retušo, jo razveljavite ali izbrišite njen korak."},
	"sv": {textoPresion: "Bredd efter pennans tryck", textoSinGoma: "Det här verktyget suddar inte. Ta bort en retusch genom att ångra den eller radera dess steg."},
}
