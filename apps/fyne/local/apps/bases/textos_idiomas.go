// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las traducciones de `textos` (textos.go). Un texto nuevo o cambiado va en los 26
// idiomas: TestLosTextosDeBasesEstanEnTodosLosIdiomas exige las mismas claves en todos.

package bases

import "git.sytue.eu/sytue/one/apps/nucleo/i18n"

// traducciones son los textos propios de Bases en los idiomas que no son el español ni
// el inglés, traducidos del inglés con el nombre que da a las bases el catálogo de la
// pantalla («bases.title») y la forma de los mismos textos de Calendar.
var traducciones = map[i18n.Locale]map[string]string{
	"bg": {
		"migrar":       "Обновяване на базите",
		"migrar.texto": "Sytue Dashboards премества базите ви в новото, по-бързо хранилище. Това става само веднъж и старото хранилище се запазва.",
		"migrar.fallo": "Базите ви не можаха да бъдат преместени в новото хранилище. Те са такива, каквито бяха; ще се опита отново, когато отворите Sytue Dashboards.",
	},
	"cs": {
		"migrar":       "Aktualizace databází",
		"migrar.texto": "Sytue Dashboards přesouvá vaše databáze do nového, rychlejšího úložiště. Stane se to jen jednou a staré úložiště se zachová.",
		"migrar.fallo": "Vaše databáze se nepodařilo přesunout do nového úložiště. Zůstaly, jak byly; zkusí se to znovu při dalším otevření Sytue Dashboards.",
	},
	"da": {
		"migrar":       "Opdaterer dine databaser",
		"migrar.texto": "Sytue Dashboards flytter dine databaser til sit nye, hurtigere lager. Det sker kun én gang, og det gamle lager gemmes.",
		"migrar.fallo": "Dine databaser kunne ikke flyttes til det nye lager. De er, som de var; det forsøges igen, når du åbner Sytue Dashboards.",
	},
	"de": {
		"migrar":       "Datenbanken werden aktualisiert",
		"migrar.texto": "Sytue Dashboards verschiebt Ihre Datenbanken in den neuen, schnelleren Speicher. Das passiert nur einmal, und der alte Speicher bleibt erhalten.",
		"migrar.fallo": "Ihre Datenbanken konnten nicht in den neuen Speicher verschoben werden. Sie sind unverändert; beim nächsten Öffnen von Sytue Dashboards wird es erneut versucht.",
	},
	"el": {
		"migrar":       "Ενημέρωση των βάσεων",
		"migrar.texto": "Το Sytue Dashboards μεταφέρει τις βάσεις σας στον νέο, ταχύτερο χώρο αποθήκευσής του. Αυτό γίνεται μόνο μία φορά και ο παλιός χώρος αποθήκευσης διατηρείται.",
		"migrar.fallo": "Δεν ήταν δυνατή η μεταφορά των βάσεών σας στον νέο χώρο αποθήκευσης. Παραμένουν όπως ήταν· θα γίνει νέα προσπάθεια όταν ανοίξετε το Sytue Dashboards.",
	},
	"et": {
		"migrar":       "Andmebaaside uuendamine",
		"migrar.texto": "Sytue Dashboards tõstab teie andmebaasid uude, kiiremasse hoidlasse. See juhtub ainult üks kord ja vana hoidla jääb alles.",
		"migrar.fallo": "Teie andmebaase ei õnnestunud uude hoidlasse tõsta. Need on endised; rakenduse Sytue Dashboards järgmisel avamisel proovitakse uuesti.",
	},
	"fi": {
		"migrar":       "Tietokantoja päivitetään",
		"migrar.texto": "Sytue Dashboards siirtää tietokantasi uuteen, nopeampaan tallennustilaan. Tämä tehdään vain kerran, ja vanha tallennustila säilytetään.",
		"migrar.fallo": "Tietokantojasi ei voitu siirtää uuteen tallennustilaan. Ne ovat ennallaan; siirtoa yritetään uudelleen, kun avaat Sytue Dashboards -ohjelman.",
	},
	"fr": {
		"migrar":       "Mise à jour de vos bases",
		"migrar.texto": "Sytue Dashboards transfère vos bases vers son nouvel espace de stockage, plus rapide. Cela ne se fait qu’une fois, et l’ancien est conservé.",
		"migrar.fallo": "Vos bases n’ont pas pu être transférées vers le nouvel espace de stockage. Elles sont restées telles quelles ; une nouvelle tentative aura lieu à la prochaine ouverture de Sytue Dashboards.",
	},
	"ga": {
		"migrar":       "Do bhunachair á nuashonrú",
		"migrar.texto": "Tá Sytue Dashboards ag aistriú do bhunachar chuig a stóras nua, níos tapúla. Ní dhéantar é seo ach uair amháin, agus coinnítear an seanstóras.",
		"migrar.fallo": "Níorbh fhéidir do bhunachair a aistriú chuig an stóras nua. Tá siad mar a bhí; déanfar iarracht arís nuair a osclóidh tú Sytue Dashboards.",
	},
	"hr": {
		"migrar":       "Ažuriranje baza",
		"migrar.texto": "Sytue Dashboards premješta vaše baze u novu, bržu pohranu. To se radi samo jednom, a stara pohrana se čuva.",
		"migrar.fallo": "Vaše baze nisu se mogle premjestiti u novu pohranu. Ostale su kakve su bile; ponovno će se pokušati kad otvorite Sytue Dashboards.",
	},
	"hu": {
		"migrar":       "Az adatbázisok frissítése",
		"migrar.texto": "A Sytue Dashboards áthelyezi az adatbázisait az új, gyorsabb tárhelyére. Ez csak egyszer történik meg, és a régi tárhely megmarad.",
		"migrar.fallo": "Az adatbázisait nem sikerült áthelyezni az új tárhelyre. Úgy maradtak, ahogy voltak; a Sytue Dashboards következő megnyitásakor újra megpróbálja.",
	},
	"is": {
		"migrar":       "Uppfærir gagnagrunnana",
		"migrar.texto": "Sytue Dashboards er að færa gagnagrunnana þína í nýju og hraðvirkari geymsluna sína. Þetta er aðeins gert einu sinni og gamla geymslan er varðveitt.",
		"migrar.fallo": "Ekki tókst að færa gagnagrunnana þína í nýju geymsluna. Þeir eru eins og þeir voru; reynt verður aftur þegar þú opnar Sytue Dashboards.",
	},
	"it": {
		"migrar":       "Aggiornamento delle basi",
		"migrar.texto": "Sytue Dashboards sta spostando le tue basi nel suo nuovo archivio, più veloce. Succede una sola volta e il vecchio archivio viene conservato.",
		"migrar.fallo": "Non è stato possibile spostare le tue basi nel nuovo archivio. Sono rimaste come erano; si riproverà alla prossima apertura di Sytue Dashboards.",
	},
	"lt": {
		"migrar":       "Atnaujinamos duomenų bazės",
		"migrar.texto": "Sytue Dashboards perkelia jūsų duomenų bazes į naują, greitesnę saugyklą. Tai daroma tik kartą, o senoji saugykla išsaugoma.",
		"migrar.fallo": "Nepavyko perkelti jūsų duomenų bazių į naują saugyklą. Jos liko tokios, kokios buvo; bus bandoma dar kartą, kai atidarysite Sytue Dashboards.",
	},
	"lv": {
		"migrar":       "Datubāzu atjaunināšana",
		"migrar.texto": "Sytue Dashboards pārvieto jūsu datubāzes uz jauno, ātrāko krātuvi. Tas notiek tikai vienreiz, un vecā krātuve tiek saglabāta.",
		"migrar.fallo": "Jūsu datubāzes neizdevās pārvietot uz jauno krātuvi. Tās ir tādas pašas kā iepriekš; tiks mēģināts vēlreiz, kad atvērsiet Sytue Dashboards.",
	},
	"mt": {
		"migrar":       "Id-databases qed jiġu aġġornati",
		"migrar.texto": "Sytue Dashboards qed iċċaqlaq id-databases tiegħek għall-ħażna l-ġdida u aktar mgħaġġla tiegħu. Dan isir darba biss, u l-ħażna l-qadima tinżamm.",
		"migrar.fallo": "Id-databases tiegħek ma setgħux jiċċaqilqu għall-ħażna l-ġdida. Baqgħu kif kienu; se jerġa' jiġi ppruvat meta tiftaħ Sytue Dashboards.",
	},
	"nb": {
		"migrar":       "Oppdaterer databasene",
		"migrar.texto": "Sytue Dashboards flytter databasene dine til den nye, raskere lagringen. Dette skjer bare én gang, og den gamle lagringen blir tatt vare på.",
		"migrar.fallo": "Databasene dine kunne ikke flyttes til den nye lagringen. De er som før; det prøves igjen når du åpner Sytue Dashboards.",
	},
	"nl": {
		"migrar":       "Databases bijwerken",
		"migrar.texto": "Sytue Dashboards zet je databases over naar de nieuwe, snellere opslag. Dit gebeurt maar één keer en de oude opslag blijft bewaard.",
		"migrar.fallo": "Je databases konden niet naar de nieuwe opslag worden overgezet. Ze zijn zoals ze waren; het wordt opnieuw geprobeerd wanneer je Sytue Dashboards opent.",
	},
	"pl": {
		"migrar":       "Aktualizowanie baz",
		"migrar.texto": "Sytue Dashboards przenosi Twoje bazy do nowego, szybszego magazynu. Dzieje się to tylko raz, a stary magazyn zostaje zachowany.",
		"migrar.fallo": "Nie udało się przenieść Twoich baz do nowego magazynu. Zostały bez zmian; ponowna próba nastąpi przy następnym otwarciu Sytue Dashboards.",
	},
	"pt": {
		"migrar":       "A atualizar as bases",
		"migrar.texto": "O Sytue Dashboards está a passar as suas bases para o novo armazenamento, mais rápido. Só acontece uma vez, e o armazenamento antigo é guardado.",
		"migrar.fallo": "Não foi possível passar as suas bases para o novo armazenamento. Continuam como estavam; será tentado de novo quando abrir o Sytue Dashboards.",
	},
	"ro": {
		"migrar":       "Se actualizează bazele",
		"migrar.texto": "Sytue Dashboards vă mută bazele în noul său spațiu de stocare, mai rapid. Se întâmplă o singură dată, iar spațiul vechi se păstrează.",
		"migrar.fallo": "Bazele dumneavoastră nu au putut fi mutate în noul spațiu de stocare. Au rămas cum erau; se va încerca din nou când deschideți Sytue Dashboards.",
	},
	"sk": {
		"migrar":       "Aktualizácia databáz",
		"migrar.texto": "Sytue Dashboards presúva vaše databázy do nového, rýchlejšieho úložiska. Stane sa to len raz a staré úložisko sa zachová.",
		"migrar.fallo": "Vaše databázy sa nepodarilo presunúť do nového úložiska. Zostali tak, ako boli; skúsi sa to znova pri ďalšom otvorení Sytue Dashboards.",
	},
	"sl": {
		"migrar":       "Posodabljanje zbirk",
		"migrar.texto": "Sytue Dashboards premika vaše zbirke v novo, hitrejšo shrambo. To se zgodi samo enkrat, stara shramba pa se ohrani.",
		"migrar.fallo": "Vaših zbirk ni bilo mogoče premakniti v novo shrambo. Ostale so takšne, kot so bile; poskus se bo ponovil, ko boste odprli Sytue Dashboards.",
	},
	"sv": {
		"migrar":       "Uppdaterar databaserna",
		"migrar.texto": "Sytue Dashboards flyttar dina databaser till sin nya, snabbare lagring. Det sker bara en gång, och den gamla lagringen sparas.",
		"migrar.fallo": "Dina databaser kunde inte flyttas till den nya lagringen. De är som de var; det görs ett nytt försök när du öppnar Sytue Dashboards.",
	},
}
