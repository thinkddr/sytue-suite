// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import "git.sytue.eu/sytue/one/apps/nucleo/i18n"

// textosCierre es lo que se dice al cerrar la ventana sin poder guardar: la web no tiene esta
// pantalla.
var textosCierre = i18n.Propios{Base: map[string][2]string{
	"titulo": {"No se ha podido guardar", "Couldn’t save"},
	"texto":  {"Quedan cambios sin guardar. Si cierras otra vez, se pierden.", "There are unsaved changes. If you close again, they will be lost."},
}, Traducciones: map[i18n.Locale]map[string]string{
	"bg": {"titulo": "Не можа да се запази", "texto": "Има незапазени промени. Ако затворите отново, те ще се загубят."},
	"cs": {"titulo": "Nepodařilo se uložit", "texto": "Zůstaly neuložené změny. Pokud okno zavřete znovu, přijdete o ně."},
	"da": {"titulo": "Det kunne ikke gemmes", "texto": "Der er ændringer, som ikke er gemt. Lukker du igen, går de tabt."},
	"de": {"titulo": "Speichern nicht möglich", "texto": "Es gibt nicht gespeicherte Änderungen. Wenn Sie noch einmal schließen, gehen sie verloren."},
	"el": {"titulo": "Δεν ήταν δυνατή η αποθήκευση", "texto": "Υπάρχουν μη αποθηκευμένες αλλαγές. Αν κλείσετε ξανά, θα χαθούν."},
	"et": {"titulo": "Salvestamine ebaõnnestus", "texto": "Osa muudatusi on salvestamata. Kui sulgete uuesti, lähevad need kaduma."},
	"fi": {"titulo": "Tallennus ei onnistunut", "texto": "Osa muutoksista on tallentamatta. Jos suljet uudelleen, ne häviävät."},
	"fr": {"titulo": "Enregistrement impossible", "texto": "Il reste des modifications non enregistrées. Si vous fermez à nouveau, elles seront perdues."},
	"ga": {"titulo": "Níorbh fhéidir é a shábháil", "texto": "Tá athruithe ann nár sábháladh. Má dhúnann tú arís, caillfear iad."},
	"hr": {"titulo": "Spremanje nije uspjelo", "texto": "Ima nespremljenih promjena. Ako ponovno zatvorite, izgubit će se."},
	"hu": {"titulo": "Nem sikerült menteni", "texto": "Vannak nem mentett módosítások. Ha újra bezárja, elvesznek."},
	"is": {"titulo": "Ekki tókst að vista", "texto": "Til eru óvistaðar breytingar. Ef þú lokar aftur glatast þær."},
	"it": {"titulo": "Impossibile salvare", "texto": "Ci sono modifiche non salvate. Se chiudi di nuovo, andranno perse."},
	"lt": {"titulo": "Nepavyko įrašyti", "texto": "Liko neįrašytų pakeitimų. Jei uždarysite dar kartą, jie bus prarasti."},
	"lv": {"titulo": "Neizdevās saglabāt", "texto": "Ir nesaglabātas izmaiņas. Ja aizvērsiet vēlreiz, tās pazudīs."},
	"mt": {"titulo": "Ma setax jiġi ssejvjat", "texto": "Hemm bidliet mhux issejvjati. Jekk terġa’ tagħlaq, jintilfu."},
	"nb": {"titulo": "Kunne ikke lagre", "texto": "Det finnes endringer som ikke er lagret. Lukker du igjen, går de tapt."},
	"nl": {"titulo": "Opslaan is niet gelukt", "texto": "Er zijn wijzigingen die niet zijn opgeslagen. Bij nogmaals sluiten gaan ze verloren."},
	"pl": {"titulo": "Nie udało się zapisać", "texto": "Są niezapisane zmiany. Ponowne zamknięcie spowoduje ich utratę."},
	"pt": {"titulo": "Não foi possível guardar", "texto": "Há alterações por guardar. Se fechar outra vez, perdem-se."},
	"ro": {"titulo": "Nu s-a putut salva", "texto": "Există modificări nesalvate. Dacă închideți din nou, se pierd."},
	"sk": {"titulo": "Nepodarilo sa uložiť", "texto": "Zostali neuložené zmeny. Ak okno zavriete znova, prídete o ne."},
	"sl": {"titulo": "Shranjevanje ni uspelo", "texto": "Nekatere spremembe niso shranjene. Če znova zaprete, bodo izgubljene."},
	"sv": {"titulo": "Det gick inte att spara", "texto": "Det finns ändringar som inte har sparats. Stänger du igen försvinner de."},
}}
