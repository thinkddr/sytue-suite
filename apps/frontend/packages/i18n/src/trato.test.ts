/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UN SOLO TRATO POR IDIOMA EN TODA LA SUITE. El de docs/CONVENTIONS.md («Tratamiento y
 * género»): de tú en es, it, pl, sv, da, nb, fi, is, ga, mt y nl; de usted en de, fr, pt,
 * cs, sk, hr, sl, bg, lt, lv, el, ro, hu y et. Un cambio de trato de una pantalla a otra
 * —o dentro de la misma, entre el cromo común y la app— se nota más que cualquier otro
 * fallo de una traducción, y «Mi cuenta» llegó a tener en alemán 39 textos de du y 38 de
 * Sie, y el cromo común (`messages/de.ts`, que se declaraba «de Sie») 48 de du.
 *
 * Esto busca, en cada catálogo de la web, las marcas de la forma que su idioma NO usa:
 * pronombres, posesivos y las formas verbales que solo existen en esa persona. No ve un
 * imperativo sin pronombre que coincide con otra persona («Verifica» en portugués es
 * también tercera), así que no prueba que todo esté bien: impide que vuelva lo que ya se
 * corrigió. Las marcas ambiguas se han dejado fuera a propósito («ti» en croata es
 * también «esos», «si» en eslovaco y esloveno es el reflexivo, «De» en danés es también
 * «ellos», «u» en neerlandés es también «horas»).
 *
 * Las excepciones son textos con la marca que NO es trato, y se comparan por IGUALDAD: una
 * que deje de tener la marca tiene que salir de aquí.
 *
 * VISTO EN ROJO (2026-12-14): con los catálogos de 263125ace falla en 15 idiomas y 1.887
 * textos (de 838, ro 335, et 286, hu 175, pt 68 y los demás entre 13 y 27), entre ellos
 * los dos de «Mi cuenta» que lo destaparon: «Du kannst dich nicht mehr mit {name}
 * anmelden.» (`security.passkeys.remove_confirm`) y «Sie ersetzen deine bisherigen
 * Wiederherstellungscodes…» (`security.codes.replaced`), con sus pares en et, hu y ro.
 * VISTO EN ROJO (2026-12-14): con las marcas ampliadas tras la revisión (el imperativo de
 * tú dentro de una frase en estonio y, con pronombre, en rumano; las formas definidas y
 * los posesivos de segunda del húngaro; los imperativos de du que faltaban), sobre los
 * catálogos de 47e683432, que esta guarda ya daba por buenos, 212 textos más (et 99, hu 62,
 * ro 44, de 7): entre ellos «Seadista see allpool ja logi seejärel uuesti sisse.» (et,
 * `account:security.mfa.required`), la tarjeta «Első lépések» del portal en húngaro, con
 * títulos de usted y cuerpos de tú («Hogy a kollégáid felismerjenek…»), «Elimini
 * calitățile?» y «Hefte eine Notiz über ihr Menü an».
 *
 * Las apps nativas usan estos mismos catálogos (los generan `apps/nucleo/scripts/gen-i18n.ts`
 * y `apps/fyne/scripts/gen-i18n.ts`), pero también tienen textos propios escritos a mano en
 * Go (`textos_idiomas.go`, `equipo_idiomas.go`, `textos_datos.go`…), igual que los avisos de
 * entrega de Mail, y esos no pasan por la web: se leen aquí con las mismas marcas.
 * VISTO EN ROJO (2026-12-14): sobre los catálogos en Go de 47e683432, 47 textos (de 12,
 * et 11, hu 11, ro 11 y nl 2): el aviso de la migración de Bases, Calendar, Contacts y
 * Photos («Sytue Bases verschiebt deine Datenbanken…», «Bazele tale nu au putut fi
 * mutate…») mientras el de Notepads ya trataba de usted, el del nombre repetido de Drive
 * («Wähle, welches durch das hochgeladene ersetzt wird…») y, en neerlandés, que trata de tú,
 * «zodra u de afspraak opslaat» en Calendar.
 *
 * Sytue ID tiene su guarda en Go (`services/id/internal/i18n/trato_test.go`) con la misma
 * regla.
 */
import { describe, expect, test } from 'bun:test';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

/** Casa cualquiera de las formas como palabra entera. El `\b` de JS solo sabe de letras
 *  ASCII: con él, «ta» casaría dentro de «poșta». */
const palabras = (formas: string): RegExp =>
  new RegExp(`(?<![\\p{L}\\p{M}])(?:${formas})(?![\\p{L}\\p{M}])`, 'u');

/** Las formas y la misma con mayúscula inicial, para principio de frase. */
const conMayuscula = (formas: string): string =>
  formas
    .split('|')
    .flatMap((f) => [f, f.charAt(0).toUpperCase() + f.slice(1)])
    .join('|');

/** Imperativos de tú en un texto que es una frase: detrás de un punto («… Zkus to
 *  znovu.») o al principio de un valor que acaba en punto («Escolhe pelo menos uma
 *  qualidade.»). Un botón («Adaugă contact», «Dodaj stupac») no acaba en punto y no
 *  cuenta: es la forma corriente de los botones en estos idiomas y no le habla a nadie.
 *  `ambiguas` son las que también son la tercera persona del presente («Usa o PostgreSQL
 *  deste projeto», «Folosește un algoritm vechi»): al principio de un valor suelen
 *  describir lo que hace la función, y solo cuentan detrás de un punto. */
const trasPunto = (formas: string, ambiguas = ''): RegExp => {
  const todas = ambiguas ? `${formas}|${ambiguas}` : formas;
  return new RegExp(
    `(?<=[.!?:;] )(?:${todas})(?![\\p{L}\\p{M}])|^(?:${formas}) (?=[^]*[.!]$)`,
    'u',
  );
};

/** El imperativo de du alemán no coincide con ninguna otra forma, así que cuenta también
 *  en los botones y los títulos («Wähle einen Kanal»): a principio de un valor o de una
 *  frase, y en minúscula detrás de «und», «oder» o una coma («… und lade sie herunter»).
 *  «Gehe zu» se queda: es el nombre del comando, como en Word, que trata de Sie. «Suche»
 *  es también el sustantivo («Suche läuft»), y solo cuenta con el objeto detrás («Suche
 *  es in Sytue Drive»). */
const imperativoDeDu = (formas: string): RegExp =>
  new RegExp(
    `(?:^|(?<=[.!?:;„(] ))(?:${formas})(?![\\p{L}\\p{M}])|(?<=(?:und|oder|[,;]) )(?:${formas.toLowerCase()})(?![\\p{L}\\p{M}])`,
    'u',
  );

/** La segunda persona del presente eslava acaba en -š/-ш («můžeš», «odobriš», «пишеш»);
 *  `salvo` son las palabras que también acaban así y no lo son («koš», «váš», «още»). */
const segundaEnS = (salvo: string): RegExp =>
  new RegExp(
    `(?<![\\p{L}\\p{M}])(?!(?:${conMayuscula(salvo)})(?![\\p{L}\\p{M}]))\\p{L}+[šш](?![\\p{L}\\p{M}])`,
    'u',
  );

/** Imperativos de tú estonios en una frase. El de usted acaba en -ge/-ke («Proovige»,
 *  «Kontrollige»); el de tú es la raíz desnuda, que en un botón («Salvesta ja sulge», «Jah,
 *  kustuta») es la forma corriente y no le habla a nadie. Cuenta detrás de un punto, dos
 *  puntos o punto y coma («…: kontrolli selle seadeid», «; proovi uuesti»), y, si el valor
 *  acaba en punto, también a principio, detrás de una coma o de «ja», «või», «ning» y
 *  «seejärel» («Seadista see allpool ja logi seejärel uuesti sisse.»). */
const imperativoEstonio = (formas: string): RegExp => {
  const f = conMayuscula(formas);
  return new RegExp(
    `(?<=[.!?:;] )(?:${f})(?![\\p{L}\\p{M}])|(?:^|(?<=, )|(?<=(?:^|[^\\p{L}])(?:ja|või|ning|seejärel) ))(?:${f})(?![\\p{L}\\p{M}])(?=[^]*[.!?]$)`,
    'u',
  );
};

/** Imperativos de tú rumanos con pronombre detrás en una frase («…: reactivează-l în
 *  director», «Încarcă-le din Sytue Drive și…»); el de usted es «reactivați-l», «Încărcați-le».
 *  Sin el pronombre, el imperativo de tú de la primera conjugación es también la tercera
 *  persona («Compară fiecare pagină…» describe lo que hace la función), y en los botones y
 *  menús («Mută-l la coș», «Atașează un fișier și leagă-l în text») es la forma corriente:
 *  cuenta detrás de un punto, dos puntos o punto y coma, y, si el valor acaba en punto,
 *  también a principio, detrás de una coma o de «și»/«sau». */
const imperativoRumanoConPronombre = (): RegExp => {
  const forma = '[\\p{L}]{2,}(?:[ăe]|az|ez)-(?:l|le|o)(?![\\p{L}\\p{M}])';
  return new RegExp(
    `(?<=[.!?:;] )${forma}|(?:^|(?<=, )|(?<=(?:^|[^\\p{L}])(?:și|sau) ))${forma}(?=[^]*[.!?]$)`,
    'u',
  );
};

/** Une varias marcas en una. */
const o = (...marcas: RegExp[]): RegExp => new RegExp(marcas.map((m) => m.source).join('|'), 'u');

/** Marcas de la forma que el idioma NO usa. */
const OTRA_FORMA: Record<string, RegExp> = {
  // --- De usted: lo que delata el tú ---
  de: o(
    palabras(
      conMayuscula(
        'du|dein|deine|deinen|deinem|deiner|deines|dich|dir|kannst|musst|hast|bist|willst|möchtest|solltest|wirst|darfst|brauchst|siehst|findest|bekommst|weißt',
      ),
    ),
    imperativoDeDu(
      'Versuch|Versuche|Probier|Probiere|Prüf|Prüfe|Warte|Öffne|Melde|Wähle|Gib|Nimm|Verwende|Nutze|Klicke|Tippe|Drücke|Bestätige|Aktualisiere|Schließe|Füge|Wende|Lade|Kopiere|Erstelle|Leg|Lege|Markiere|Verschiebe|Schreib|Schreibe|Sende|Schicke|Kehre|Verbinde|Verkleinere|Fordere|Installiere|Erhöhe|Erweitere|Mach|Mache|Richte|Führe|Deploye|Pushe|Filtere|Ziehe|Starte|Erlaube|Ändere|Lass|Korrigiere|Trage|Aktiviere|Zeige|Halte|Spare|Verlinke|Behalte|Fang|Schau|Rücke|Vergleiche|Behebe|Hebe|Berechne|Setze|Ersetze|Entferne|Speichere|Lösche|Archiviere|Reaktiviere|Hefte|Hänge|Werde|Suche(?= (?:es|sie|ihn)\\b)|Hol|Hole|Geh|Gehe(?! zu)',
    ),
  ),
  // «t’» delante de verbo («t’envoyer»), el imperativo de tú con pronombre detrás («Ferme-le»,
  // «Colle-les»; el de usted es «Fermez-le») y, a principio de frase, los imperativos de tú
  // que en mitad de una frase son también tercera persona («qui réessaie»).
  fr: o(
    palabras(conMayuscula('tu|ton|ta|tes|toi|te')),
    /(?<![\p{L}\p{M}])[tT][’'](?=\p{L})/u,
    /\p{L}+e-(?:le|la|les|moi|lui|leur|en)(?![\p{L}-])/u,
    /(?:^|[.!?:;]\s+)(?:[Rr]éessaie|[Rr]éessaye|Choisis|Saisis|Essaie|Attends|Patiente|Rouvre)(?!\p{L})/u,
  ),
  pt: o(
    palabras(
      conMayuscula(
        'tu|teu|tua|teus|tuas|ti|te|contigo|podes|tens|estás|queres|deves|terás|poderás|vês|és|enviares|tentares|usares|saíres|entrares|escolheres|autorizares|abrires|quiseres|guardares|pedires|ligares|criares|usaste',
      ),
    ),
    trasPunto(
      'Tenta|Verifica|Espera|Escolhe|Introduz|Clica|Confirma|Atualiza|Fecha|Adiciona|Contacta|Aguarda',
      'Usa|Abre|Inicia|Volta|Pede',
    ),
  ),
  cs: o(
    palabras(
      conMayuscula(
        'tě|tebe|tobě|tebou|tvůj|tvoje|tvá|tvého|tvém|tvé|tvých|tvým|tvou|tvoji|tvými|tvému|jsi|můžeš|máš|chceš|musíš|budeš|potřebuješ|nemáš|nemůžeš|nechceš',
      ),
    ),
    segundaEnS('koš|příliš|váš|náš|výš|retuš|Lukáš'),
    trasPunto(
      'Zkus|Zkontroluj|Počkej|Otevři|Přihlas|Vyber|Zadej|Použij|Klikni|Ověř|Obnov|Zavři|Přidej|Kontaktuj|Požádej',
    ),
  ),
  sk: o(
    palabras(
      conMayuscula(
        'ťa|teba|tebe|tebou|tvoj|tvoja|tvoje|tvojho|tvojom|tvojej|tvojich|tvoju|tvojim|tvojimi|tvojím|tvojími|tvojmu|môžeš|máš|chceš|musíš|budeš|potrebuješ|nemáš|nemôžeš',
      ),
    ),
    segundaEnS('kôš|príliš|váš|náš|retuš|Lukáš'),
    trasPunto(
      'Skús|Skontroluj|Počkaj|Otvor|Prihlás|Vyber|Zadaj|Použi|Klikni|Over|Obnov|Zatvor|Pridaj|Kontaktuj|Požiadaj',
    ),
  ),
  hr: o(
    palabras(
      conMayuscula(
        'tvoj|tvoja|tvoje|tvoji|tvog|tvojeg|tvojem|tvojoj|tvoju|tvojim|tvojih|tvojima|tebe|tebi|tobom|možeš|imaš|želiš|moraš|trebaš|nemaš|ćeš',
      ),
    ),
    segundaEnS('još|vaš|naš|baš'),
    trasPunto(
      'Pokušaj|Provjeri|Pričekaj|Otvori|Prijavi|Odaberi|Unesi|Klikni|Potvrdi|Osvježi|Zatvori|Dodaj|Obrati|Zatraži',
      'Koristi(?! se)',
    ),
  ),
  sl: o(
    palabras(
      conMayuscula(
        'tvoj|tvoja|tvoje|tvoji|tvojega|tvojem|tvojo|tvojih|tvojim|tvojimi|tvojemu|tebe|tebi|teboj|moraš|želiš|imaš|nimaš|boš|moreš',
      ),
    ),
    segundaEnS('vaš|koš|naš|starš'),
    trasPunto(
      'Poskusi|Preveri|Počakaj|Odpri|Prijavi|Izberi|Vnesi|Uporabi(?! se)|Klikni|Potrdi|Osveži|Zapri|Dodaj|Obrni|Zahtevaj',
    ),
  ),
  bg: o(
    palabras(
      conMayuscula('ти|теб|тебе|твоя|твоят|твоята|твоето|твоите|твой|можеш|имаш|искаш|трябва ти'),
    ),
    segundaEnS('ваш|наш|кеш|сякаш|клавиш|хеш|фиш|ретуш'),
    trasPunto(
      'Опитай|Провери|Изчакай|Отвори|Влез|Избери|Въведи|Използвай|Щракни|Потвърди|Обнови|Затвори|Добави|Свържи|Поискай',
    ),
  ),
  lt: o(
    palabras(conMayuscula('tu|tavo|tave|tau|tavimi|tavęs|tavyje|esi|galėsi|turėsi|būsi')),
    trasPunto(
      'Bandyk|Patikrink|Palauk|Atidaryk|Prisijunk|Pasirink|Įvesk|Naudok|Spustelėk|Patvirtink|Atnaujink|Uždaryk|Pridėk|Kreipkis|Paprašyk',
    ),
  ),
  lv: o(
    palabras(
      conMayuscula(
        'tu|tavs|tava|tavu|tavā|tevi|tev|tavas|tavi|tavus|tavām|taviem|tavos|tavai|tavam|esi|vari|vēlies|būsi|varēsi',
      ),
    ),
    trasPunto(
      'Mēģini|Pārbaudi|Pagaidi|Atver|Piesakies|Izvēlies|Ievadi|Noklikšķini|Apstiprini|Atsvaidzini|Aizver|Pievieno|Sazinies|Pieprasi',
      'Izmanto',
    ),
  ),
  el: o(
    palabras(conMayuscula('σου|εσύ|σένα|μπορείς|έχεις|θέλεις|είσαι')),
    trasPunto(
      'Δοκίμασε|Έλεγξε|Περίμενε|Συνδέσου|Επίλεξε|Εισήγαγε|Χρησιμοποίησε|Κάνε|Επιβεβαίωσε|Ανανέωσε|Κλείσε|Πρόσθεσε|Επικοινώνησε|Ζήτησε',
      'Άνοιξε',
    ),
  ),
  // Las de la guarda de Sytue ID, más «te», «tu», «ți» y «ție».
  ro: o(
    palabras(
      `${conMayuscula('tu|te|ți|ție|tău|ta|tale|tăi|îți|poți|ești|vei|vrei|introdu|aveai|erai|puteai|voiai|doreai|știai|dorești|folosești|primești|găsești|citești|ceri|faci|spui|știi|deschizi|încarci|continui|ștergi|elimini|renunți|participi|încerci|scrii|aduci|readuci|importi|începi|termini|intri|uiți|recunoști|redu|adu-l|adu-le|adu-o')}|vezi|[\\p{L}]+-ți|[\\p{L}]+-te|[\\p{L}]+-ai|[Aa]i(?= (?!\\p{L}+(?:ei|ului|ilor|elor|or|ii)(?!\\p{L})))|(?!(?:V|[Dd]ov|[Cc]hin|[Ee]ngl|[Ff]ranc|[Jj]apon|[Oo]land|[Pp]ortugh|[Dd]an|[Ff]inland|[Ii]rland|[Ii]sland)ezi)[\\p{L}]+ezi`,
    ),
    trasPunto(
      'Încearcă|Reîncearcă|Adaugă|Alege|Verifică|Apasă|Scrie|Contactează|Configurează|Mută|Selectează|Lipește|Reîmprospătează|Revino|Finalizează|Golește|Șterge',
      'Folosește|Salvează|Copiază|Așteaptă|Deschide|Cere|Activează',
    ),
    imperativoRumanoConPronombre(),
  ),
  // El húngaro de usted habla en tercera persona («a fiókja», «Próbálja újra»), así que
  // lo que delata el tú son sus pronombres, el posesivo de segunda («fiókod»,
  // «adataid»), el potencial («megnyithatod») y los imperativos de segunda («próbáld»).
  hu: o(
    palabras(
      `${conMayuscula(
        'te|téged|neked|veled|tiéd|tőled|nálad|rólad|hozzád|rád|benned|belőled|számodra|általad|tudsz|tudod|szeretnéd|szeretnél|akarod|kell neked|törlöd|törölsz|töltesz|mentesz|kapsz|veszel|hozol|létrehozol|nézel|tiltottál|bekapcsolod|szólítod|abbahagyod|elfelejted|elveted|elérted|megnyomnád|hozzányúlnál|beírnod|visszajuss|használj|válaszolj|küldj|olvass|csatlakozz|hozz|csatold|leveled|telefonod|telefonodra|számítógépedre|naptáradban|galériádat|levelezésed|dokumentumod|jegyzetfüzeted|adatbázisod|jogosultságod|jelszavadra|szervezetedre|próbáld|ellenőrizd|kapcsold|nyisd|engedélyezd|mutasd|küldd|válaszd|válassz|írd|töltsd|nézd|használd|állítsd|kattints|jelentkezz|lépj|adj|írj|kérj|várj|add meg|fiókod|fiókodat|fiókodba|fiókodban|fiókodhoz|fiókodból|fiókodon|jelszavad|jelszavadat|szervezeted|szervezetedben|szervezetednek|címed|címedet|céged|tárhelyed|felhasználóneved|vállalkozásod|mobilszámod|profilod|eszközöd|eszközödön|eszközeid|eszközeiden|adataid|adataidat|fájljaid|fájljaidat|leveleid|üzeneteid|naptárad|kulcsod|kulcsaid|munkameneted',
      )}|[\\p{L}]+(?:hatod|heted|hatsz|hetsz|hatod-e|heted-e)|[\\p{L}]+(?:ítod|íted|ítasz|ítesz|ttad|tted)|[\\p{L}]+-(?:od|ed|öd|ad|ád)(?:ba|be|ban|ben|dal|del|at|et|on|en|ra|re)?|[\\p{L}]{2,}[aeáéóúőöű]id(?:at|et|on|en|ban|ben|ba|be|ra|re|hoz|hez|nak|nek|ról|ről|del|dal)?|[\\p{L}]+ítsd|(?!(?:[Kk]ezd|[Ee]lkezd|[Mm]egkezd)(?![\\p{L}]))[\\p{L}]+(?:sd|zd)|(?!(?:[Ee]redet)(?![\\p{L}]))[\\p{L}]+(?:edről|odról|ödről|edhez|odhoz|ödhöz|edben|odban|ödben|edet|odat|ödet|eddel|oddal|öddel)|[\\p{L}]{3,}j?[ae]id(?:et|at|ről|ról|hez|hoz|del|dal|ben|ban)?|[Tt]öröld|[Nn]yisd|[Íí]rd|add|Add(?= meg| hozzá)|[Vv]edd|[Tt]edd|[Hh]agyd|[Kk]üldd|[Zz]árd|[Kk]érd|[Nn]ézd|[Vv]árd|[Mm]ondd|[Vv]idd|[Hh]ozd|[Oo]ldd|be kell jelentkezned|[\\p{L}]+(?:nod|ned|nöd)(?= kell| kellene)`,
    ),
    trasPunto(
      'Próbáld|Ellenőrizd|Várj|Nyisd|Jelentkezz|Válaszd|Add|Használd|Kattints|Erősítsd|Frissítsd|Zárd|Írd|Kérj|Lépj',
    ),
  ),
  et: o(
    palabras(
      conMayuscula(
        'sina|sinu|sind|sulle|sul|sinul|sinust|sinuga|sinult|sa|su|saad|oled|võid|pead|soovid|kirjutad|vajad|näed|tead|tuled|pääsed|leiad|kasutad|lood|tahad|loed|muudad|jätad|sulged|eemaldad|osaled|tegid|muutsid|blokeerisid|tühistasid|laadisid|määrasid|vajutaksid',
      ),
    ),
    trasPunto(
      'Proovi|Kontrolli|Oota|Ava|Vali|Sisesta|Kasuta|Klõpsa|Kinnita|Värskenda|Sulge|Võta|Küsi',
      'Logi|Lisa',
    ),
    imperativoEstonio(
      'proovi|kontrolli|oota|ava|vali|sisesta|kasuta|klõpsa|kinnita|värskenda|sulge|võta|küsi|luba|avalda|kustuta|otsi|lohista|topeltklõpsa|vajuta|allkirjasta|palu|kirjuta|peata|vaata|eemalda|tühista|teisalda|muuda|loo|kopeeri|kleebi|maini|loe|vasta|jätka|mine|seadista|lülita|arvuta|laadi|paranda|seo|suuna|asenda|lõpeta|pööra|käivita|alusta|tühjenda|vii|vähenda|ühenda|näita|liigu|jäta|too',
    ),
  ),

  // --- De tú: lo que delata el usted ---
  es: palabras(conMayuscula('usted|ustedes')),
  it: palabras('Lei|vostro|vostra|vostri|vostre|voi|Voi|Vostro|Vostra'),
  pl: palabras(
    conMayuscula('Pan|Pani|Państwo|Pana|Panu|Panią|Państwa|Państwu|Pański|Pańska|Pańskie'),
  ),
  // «u» después de una cifra o de un `{hours}` es «horas».
  nl: new RegExp(`(?<![\\d}] )${palabras('u|uw|U|Uw|uzelf').source}`, 'u'),
  fi: palabras(conMayuscula('te|teidän|teitä|teille|teillä|teiltä|voitte|olette|haluatte')),
  sv: palabras('Ni|Er|Ert|Era|Eder'),
  // «De» y «Dem» con mayúscula en mitad de frase; a principio de frase es «ellos».
  da: /(?<=[\p{Ll},;:] )(?:De|Dem|Deres)(?!\p{L})/u,
  nb: /(?<=[\p{Ll},;:] )(?:De|Dem|Deres)(?!\p{L})/u,
  is: palabras(conMayuscula('yður|yðar')),
  ga: palabras(conMayuscula('sibh|bhur|daoibh|agaibh|libh|oraibh')),
  mt: palabras(conMayuscula('intom|tagħkom|lilkom|għandkom|tistgħu')),
};

/** `idioma/app:clave` (o `idioma/<ruta del .go>:clave`) → por qué se queda. */
const EXCEPCIONES: Record<string, string> = {
  'fr/mail:editor.ai.formal': '«Ton» es el tono del texto que reescribe la IA, no el posesivo',
  'fr/mail:editor.ai.casual': '«Ton» es el tono del texto que reescribe la IA, no el posesivo',
  'es/drive:storage.external.terms':
    'cláusula de responsabilidad del almacenamiento conectado con la redacción que fija el ADR («son del cliente (usted)», docs/decisions.md)',
  'es/www:home.pricing.thirdParty':
    'la misma cláusula de responsabilidad del almacenamiento conectado, citada en la página de precios',
  'it/portal:ob.dns.cf.title':
    '«configuratelo voi» se lo dice quien lee a Sytue (en inglés, «set it up for me»), no Sytue a quien lee',
  'pl/erp:bank.requestBody':
    'carta que la empresa manda a su banco: el «Państwo» es para el banco, no para quien usa la app',
  'ga/erp:bank.requestBody':
    'carta que la empresa manda a su banco: el plural es para el banco, no para quien usa la app',
  'mt/erp:bank.requestBody':
    'carta que la empresa manda a su banco: el plural es para el banco, no para quien usa la app',
  'nl/erp:send.defaultMessage':
    'mensaje que la empresa manda con la factura a su cliente: el «u» es para quien la recibe, no para quien usa la app',
  'fi/calendar:resources.capacityHint':
    '«kun teitä on 12» es el plural de un grupo de doce personas, no un trato de usted',
  'ga/calendar:resources.capacityHint':
    '«nuair atá 12 agaibh ann» es el plural de un grupo de doce personas, no un trato de usted',
  'mt/calendar:resources.capacityHint':
    '«meta intom 12» es el plural de un grupo de doce personas, no un trato de usted',
  'bg/calendar:repeat.pos3': '«3-ти» es la terminación del ordinal («3.er»), no el pronombre',
  'bg/calendar:repeat.pos4': '«4-ти» es la terminación del ordinal («4.º»), no el pronombre',
  'da/pages:store.shipping_scope': '«De Kanariske Øer» es el nombre de las islas Canarias',
  'da/erp:vf.reason.igic': '«De Kanariske Øer» es el nombre de las islas Canarias',
  'et/cloud-dashboard:monitoring.alerts.empty.desc':
    '«kontrolli olek» es «el estado de la comprobación» (genitivo de «kontroll»), no un imperativo',
  'et/portal:ob.dnsRec.empty':
    '«Salvesta ja kontrolli» entre comillas es el nombre del botón, que como todos los botones va sin -ge',
  'et/notes:import.reviewedReopen':
    'es un botón («Kontrollitud; ava varukoopia»), y los botones van con el imperativo corriente',
  'et/portal:ob.search.useOwn':
    'es un botón («Olen selle juba registreerinud: ühenda»), y los botones van con el imperativo corriente',
  // Catálogos escritos a mano en Go.
  'de/services/mail/internal/delivery/avisos_idiomas.go:etiqueta.intentos':
    '«Versuche» es el sustantivo («Intentos», la etiqueta del número de intentos de entrega), no el imperativo',
  'nl/apps/nucleo/local/erp/textos_idiomas.go:cuerpo':
    'mensaje que la empresa manda con la factura a su cliente: el «u» es para quien la recibe, no para quien usa la app',
  'nl/apps/nucleo/local/erp/textos_idiomas.go:cuerpoVence':
    'mensaje que la empresa manda con la factura a su cliente: el «u» es para quien la recibe, no para quien usa la app',
  'da/apps/fyne/local/apps/photos/textos_idiomas.go:importar.carpetaTexto':
    '«De bliver, hvor de er» detrás de dos puntos es «ellos» (las fotos), no el trato de usted',
  'nb/apps/fyne/local/apps/photos/textos_idiomas.go:importar.carpetaTexto':
    '«De blir der de er» detrás de dos puntos es «ellos» (las fotos), no el trato de usted',
  'pt/apps/fyne/local/apps/rooms/textos_idiomas.go:teamsFicheros':
    '«Pede à Microsoft mais uma permissão» describe la casilla en tercera persona («Pide a Microsoft un permiso más»)',
  'pt/apps/fyne/local/apps/rooms/textos_idiomas.go:googleDirectos':
    '«Pede à Google mais uma permissão» describe la casilla en tercera persona («Pide a Google un permiso más»)',
  'ro/apps/fyne/local/apps/rooms/textos_idiomas.go:teamsFicheros':
    '«Cere Microsoft încă o permisiune» describe la casilla en tercera persona («Pide a Microsoft un permiso más»)',
  'ro/apps/fyne/local/apps/rooms/textos_idiomas.go:googleDirectos':
    '«Cere Google încă o permisiune» describe la casilla en tercera persona («Pide a Google un permiso más»)',
  'ro/apps/fyne/apps/certipdf/edicionlocal_idiomas.go:sistemaOpcion':
    'es una casilla («Confiar también en los certificados raíz del sistema»), y las casillas, como los botones, van con el imperativo corriente',
};

const FRONTEND = join(import.meta.dir, '..', '..', '..');
// Las mismas carpetas que la guarda de la forma neutra (`neutro.test.ts`).
const carpetas = [
  join(import.meta.dir, 'messages'),
  join(FRONTEND, 'packages', 'office', 'src/i18n/messages'),
  join(FRONTEND, 'apps', 'console', 'src/i18n/acceso/messages'),
  join(FRONTEND, 'apps', 'console', 'src/i18n/privacidad/messages'),
  join(FRONTEND, 'apps', 'console', 'src/i18n/gestion/messages'),
  ...readdirSync(join(FRONTEND, 'apps'))
    .map((a) => join(FRONTEND, 'apps', a, 'src/i18n/messages'))
    .filter(existsSync),
];
const app = (d: string): string => {
  const rel = d.slice(FRONTEND.length + 1).split('/');
  if (rel[0] === 'packages') return rel[1] === 'office' ? 'office' : 'i18n';
  // apps/console/src/i18n/<sección>/messages → console-<sección>
  return rel[4] === 'messages' ? rel[1]! : `${rel[1]}-${rel[4]}`;
};

const RAIZ = join(FRONTEND, '..', '..');
/** Los catálogos escritos a mano en Go, por su nombre: `*_idiomas.go` y `textos_*.go`. Los de
 *  Sytue ID (`catalogo*.go`) tienen su guarda en Go. */
const ficherosGo = ['apps/fyne', 'apps/nucleo', 'services'].flatMap((base) =>
  (readdirSync(join(RAIZ, base), { recursive: true }) as string[])
    .filter((f) => /(?:^|\/)(?:\w+_idiomas|textos_\w+)\.go$/.test(f) && !f.endsWith('_test.go'))
    .map((f) => `${base}/${f}`)
    .sort(),
);

/** Los textos de un idioma en un catálogo Go, por clave. Todos tienen la forma
 *  `"de": {"clave": "texto", …}`; se admite también la clave fuera (`"clave": {"de": …}`)
 *  para que uno escrito así no se quede sin leer. */
const textosGo = (ruta: string, l: string): Map<string, string> => {
  const vistos = new Map<string, string>();
  let idioma: string | undefined;
  let clave: string | undefined;
  for (const linea of readFileSync(join(RAIZ, ruta), 'utf8').split('\n')) {
    if (linea.startsWith('}')) {
      idioma = clave = undefined;
      continue;
    }
    const abre = /^\s*"([^"]+)":\s*\{\s*$/.exec(linea);
    if (abre) {
      if (abre[1]! in OTRA_FORMA || abre[1] === 'en') idioma = abre[1];
      else [idioma, clave] = [undefined, abre[1]];
      continue;
    }
    for (const [, k, v] of linea.matchAll(/"((?:[^"\\]|\\.)*)":\s*("(?:[^"\\]|\\.)*")/g)) {
      const [de, c] = idioma ? [idioma, k] : [k, clave];
      if (de !== l || c === undefined) continue;
      let t: string;
      try {
        t = JSON.parse(v!) as string;
      } catch {
        t = v!.slice(1, -1);
      }
      vistos.set(c, t);
    }
  }
  return vistos;
};

/** Las páginas sin conexión que sirve el service worker (`public/sw.js`, `public/offline.html`)
 *  llevan sus textos dentro, en una tabla `idioma: ['…', …]`, porque se sirven sin servidor; y
 *  el SDK de Sytue Cloud tiene su propio catálogo de errores. Ninguno es un catálogo de los de
 *  arriba, y por eso la página sin conexión de Rooms y los errores del SDK siguieron tuteando
 *  en alemán.
 *  VISTO EN ROJO (2026-12-14): con los textos de 47e683432, 6 en alemán: las páginas sin
 *  conexión de Rooms y DevX («Versuche es erneut, sobald du wieder online bist.») y cuatro
 *  errores del SDK («Prüfe den Namen oder lege sie im Dashboard an»). */
const paginasSinConexion = readdirSync(join(FRONTEND, 'apps'))
  .flatMap((a) => ['sw.js', 'offline.html'].map((f) => `apps/${a}/public/${f}`))
  .filter(
    (r) =>
      existsSync(join(FRONTEND, r)) && /^\s*de: \[/m.test(readFileSync(join(FRONTEND, r), 'utf8')),
  )
  .sort();
const textosSinConexion = (ruta: string, l: string): string[] => {
  const tabla = new RegExp(`^\\s*${l}: \\[([^\\]]*)\\]`, 'm').exec(
    readFileSync(join(FRONTEND, ruta), 'utf8'),
  );
  return [...(tabla?.[1] ?? '').matchAll(/'((?:[^'\\]|\\.)*)'/g)].map((m) =>
    m[1]!.replace(/\\(.)/g, '$1'),
  );
};
/** Los textos del SDK son cadenas o funciones de uno o dos argumentos («la tabla t»). */
const textosDelSdk = async (l: string): Promise<[string, string][]> => {
  const { messages } = (await import(
    join(FRONTEND, 'packages', 'cloud', 'src', 'messages.ts')
  )) as {
    messages: (l: string) => Record<string, string | ((a: string, b: string) => string)>;
  };
  return Object.entries(messages(l)).map(([clave, v]) => [
    clave,
    typeof v === 'string' ? v : v('x', 'y'),
  ]);
};

const textos = (v: unknown): string[] =>
  typeof v === 'string'
    ? [v]
    : v && typeof v === 'object'
      ? Object.values(v as Record<string, string>)
      : [];

describe('un solo trato por idioma', () => {
  test.each(Object.keys(OTRA_FORMA))('%s no cambia de trato', async (l) => {
    const vistas = new Map<string, string>();
    for (const d of carpetas) {
      if (!existsSync(join(d, `${l}.ts`))) continue;
      const cat = ((await import(join(d, `${l}.ts`))) as Record<string, Record<string, unknown>>)[
        l
      ]!;
      for (const [clave, v] of Object.entries(cat)) {
        const t = textos(v).find((s) => OTRA_FORMA[l]!.test(s));
        if (t !== undefined) vistas.set(`${app(d)}:${clave}`, t);
      }
    }
    for (const ruta of ficherosGo)
      for (const [clave, t] of textosGo(ruta, l))
        if (OTRA_FORMA[l]!.test(t)) vistas.set(`${ruta}:${clave}`, t);
    for (const ruta of paginasSinConexion) {
      const t = textosSinConexion(ruta, l).find((s) => OTRA_FORMA[l]!.test(s));
      if (t !== undefined) vistas.set(ruta, t);
    }
    for (const [clave, t] of await textosDelSdk(l))
      if (OTRA_FORMA[l]!.test(t)) vistas.set(`cloud:${clave}`, t);
    const esperadas = Object.keys(EXCEPCIONES)
      .filter((k) => k.startsWith(`${l}/`))
      .map((k) => k.slice(3));
    const sobran = [...vistas.keys()].filter((k) => !esperadas.includes(k));
    if (sobran.length > 0 && process.env.TRATO_DETALLE)
      for (const k of sobran) console.warn(`${l}/${k}\t${vistas.get(k)}`);
    expect([...vistas.keys()].sort()).toEqual(esperadas.sort());
  });

  // Si el lector de Go dejara de entender los ficheros, la guarda pasaría sin mirar nada.
  // VISTO EN ROJO (2026-12-14): con el filtro de nombres sin casar ningún fichero, falla
  // esta y, por las excepciones de Go que ya no aparecen, los seis idiomas que las tienen.
  test('lee los catálogos escritos a mano en Go', () => {
    expect(ficherosGo).toContain('apps/fyne/local/apps/notes/textos_idiomas.go');
    expect(ficherosGo).toContain('services/mail/internal/delivery/avisos_idiomas.go');
    for (const ruta of ficherosGo)
      expect([ruta, textosGo(ruta, 'de').size > 0]).toEqual([ruta, true]);
    expect(
      textosGo('apps/fyne/local/apps/notes/textos_idiomas.go', 'de').get('migrar.texto'),
    ).toStartWith('Sytue Notepads verschiebt Ihre Notizen');
  });

  // VISTO EN ROJO (2026-12-14): con la tabla de idiomas sin casar, ninguna página da textos.
  test('lee las páginas sin conexión y el SDK de Sytue Cloud', async () => {
    expect(paginasSinConexion).toEqual([
      'apps/cloud-dashboard/public/sw.js',
      'apps/portal/public/offline.html',
      'apps/rooms/public/sw.js',
    ]);
    for (const ruta of paginasSinConexion)
      expect(textosSinConexion(ruta, 'de').length).toBeGreaterThan(2);
    expect(new Map(await textosDelSdk('de')).get('noTable')).toStartWith(
      'Es gibt keine Tabelle „x“.',
    );
  });

  test('cada excepción es de un idioma vigilado y dice por qué', () => {
    for (const [k, motivo] of Object.entries(EXCEPCIONES)) {
      expect(OTRA_FORMA[k.slice(0, 2)]).toBeDefined();
      expect(motivo.length).toBeGreaterThan(20);
    }
  });
});
