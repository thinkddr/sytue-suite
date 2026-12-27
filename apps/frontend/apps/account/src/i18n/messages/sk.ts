/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const sk: AppCatalog<typeof en> = {
  'app.title': 'Môj účet',
  'app.description': 'Môj účet — profil, zabezpečenie a prístupy k vášmu účtu Sytue.',
  'app.lead': 'Váš profil, ako sa prihlasujete a chránite účet a kde je otvorený.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Kontrola zabezpečenia',
  'checkup.all_good': 'Všetko v poriadku: váš účet je dobre chránený.',
  'checkup.dos_pasos': 'Dvojkrokové overenie je vypnuté: na účet stačí samotné heslo.',
  'checkup.recuperacion':
    'Bez prístupového kľúča alebo e-mailu na obnovenie mimo Sytue vás zabudnuté heslo môže nechať vonku: schránka v Sytue sa bez prihlásenia neotvorí. Pridajte jedno alebo druhé; s prístupovým kľúčom sa prihlásite bez hesla.',
  'checkup.sesiones': 'Relácie otvorené na iných zariadeniach: {count}',
  'checkup.contrasenas_app': 'Heslá aplikácií nepoužité 90 dní: {count}',
  'checkup.dispositivos': 'Dôveryhodné zariadenia nevidené 90 dní: {count}',
  'checkup.turn_on': 'Zapnúť',
  'checkup.add': 'Pridať',
  'checkup.review': 'Skontrolovať',

  'profile.title': 'Profil',
  'profile.name': 'Zobrazované meno',
  'profile.name.hint': 'Takto sa zobrazujete v celom balíku.',
  'profile.username': 'Používateľské meno',
  'profile.username.hint':
    'Ľudia z iných organizácií v Sytue One vás podľa neho nájdu, napíšu vám alebo vám zavolajú.',
  'profile.email': 'E-mailová adresa',
  'profile.email.hint': 'Overená. Zmena je samostatný proces.',
  'profile.save': 'Uložiť zmeny',
  'profile.saving': 'Ukladá sa…',
  'profile.saved': 'Zmeny uložené.',
  'profile.failed': 'Zmeny sa nepodarilo uložiť. Skúste to znova.',
  'profile.avatarChange': 'Zmeniť avatar',
  'profile.avatarAdd': 'Pridať avatar',
  'profile.avatarPresets': 'Preddefinované farby',
  'profile.avatarUpload': 'Nahrať fotku…',
  'profile.avatarRemove': 'Odstrániť avatar',
  'photo.errorFormat': 'Nepodporovaný formát. Použite JPEG, PNG, WebP alebo GIF.',
  'photo.errorProcess': 'Obrázok sa nepodarilo spracovať.',
  'photo.errorTooLarge': 'Obrázok je aj po optimalizácii príliš veľký.',
  'photo.errorRead': 'Obrázok sa nepodarilo prečítať.',
  'sessions.title': 'Otvorené relácie',
  'sessions.current': 'Toto zariadenie',
  'sessions.signed_in': 'Prihlásené {time}',
  'sessions.close_one': 'Ukončiť túto reláciu',
  'sessions.close_named': 'Ukončiť reláciu na zariadení {device}',
  'sessions.close_one_confirm':
    '{device} sa odhlási a na používanie vášho účtu sa bude musieť znova prihlásiť.',
  'sessions.close_others': 'Ukončiť všetky relácie',
  'sessions.close_others_note': 'Vrátane tejto: budete sa musieť znova prihlásiť.',
  'sessions.close_all_confirm':
    'Ukončia sa všetky relácie vrátane tejto. Na každom zariadení sa budete musieť znova prihlásiť.',
  'sessions.empty': 'Žiadne ďalšie relácie nie sú otvorené.',
  'sessions.failed': 'Relácie sa nepodarilo načítať.',
  'common.loading': 'Načítava sa…',
  'common.retry': 'Skúsiť znova',
  'devices.title': 'Zariadenia',
  'devices.current': 'Toto zariadenie',
  'devices.trusted': 'Dôveryhodné',
  'devices.trust': 'Označiť ako dôveryhodné',
  'devices.forget': 'Zabudnúť toto zariadenie',
  'devices.forget_named': 'Zabudnúť {device}',
  'devices.forget_confirm':
    '{device} už nebude rozpoznané a prestane byť dôveryhodné. Ďalšie prihlásenie z neho sa bude považovať za nové zariadenie.',
  'devices.empty': 'Zatiaľ neboli rozpoznané žiadne zariadenia.',
  'devices.failed': 'Zariadenia sa nepodarilo načítať.',
  'signature.title': 'Uložený podpis',
  'signature.help':
    'Podpis, ktorý ste si pri ručnom podpisovaní nechali v CertiPDF zapamätať. Je uložený šifrovane vo vašom účte.',
  'signature.empty':
    'Nemáte uložený žiadny podpis. Pri ručnom podpisovaní v CertiPDF začiarknite «Zapamätať si môj podpis».',
  'signature.failed': 'Uložený podpis sa nepodarilo načítať.',
  'signature.preview': 'Váš uložený podpis',
  'signature.saved_on': 'Uložené {date}',
  'signature.delete': 'Odstrániť uložený podpis',
  'signature.delete_confirm':
    'Váš uložený podpis sa odstráni. Už podpísané dokumenty si ho zachovajú; pri ďalšom ručnom podpise ho budete musieť nakresliť znova.',
  'security.title': 'Zabezpečenie',
  'security.failed': 'Niečo sa pokazilo. Skúste to znova.',
  'security.too_many': 'Príliš veľa pokusov. Počkajte niekoľko minút a skúste to znova.',
  'security.password.not_valid':
    'Nové heslo nespĺňa požiadavky. Skontrolujte zoznam a skúste to znova.',
  'security.mfa.not_verified': 'Kód alebo heslo nie sú správne.',
  'security.mfa.already_on':
    'Overovacia aplikácia je už zapnutá. Pred opätovným nastavením ju vypnite.',
  'security.mfa.code_wrong':
    'Tento kód nie je správny. Skontrolujte čas v zariadení a skúste to znova.',
  'security.mfa.no_setup': 'Neprebieha žiadne nastavenie. Začnite znova.',
  'security.mfa.not_on': 'Overovacia aplikácia nie je zapnutá.',
  'security.session_expired': 'Vaša relácia sa skončila. Ak chcete pokračovať, prihláste sa znova.',
  'security.passkeys.only_way_in':
    'Váš účet nemá heslo, takže tento prístupový kľúč je vaším jediným spôsobom prihlásenia. Skôr ako ho odstránite, pridajte ďalší prístupový kľúč.',
  'security.mfa.required_by_org':
    'Vaša organizácia vyžaduje dvojkrokové overenie, preto vám musí vždy zostať spôsob, ako ho vykonať: overovacia aplikácia alebo prístupový kľúč.',
  'security.passkeys.last_unlocks':
    'Ak vaše šifrované údaje otvára práve tento kľúč, prestanú sa otvárať na zariadeniach, kde ešte nie sú otvorené.',
  'security.passkeys.remove_last_confirm':
    'Pomocou {name} sa už nebudete môcť prihlásiť. Je to váš posledný prístupový kľúč a nepoužívate overovaciu aplikáciu, takže sa dvojkrokové overenie vypne a na otvorenie účtu bude opäť stačiť samotné heslo.',
  'security.mfa.passkeys_off_hint':
    'Ak ho chcete vypnúť, odstráňte nižšie svoje prístupové kľúče. Bez nich bude na otvorenie účtu opäť stačiť samotné heslo.',
  'security.mfa.disable_app_title': 'Odstrániť overovaciu aplikáciu?',
  'security.mfa.disable_warning_passkeys':
    'Kódy na obnovenie prestanú platiť. Dvojkrokové overenie zostane zapnuté s vašimi prístupovými kľúčmi. Na akcie, ktoré vyžadujú potvrdiť, že ste to vy, napríklad odstránenie účtu, budete potrebovať kľúč, ktorý žiada PIN, odtlačok prsta alebo tvár.',
  'security.password.title': 'Heslo',
  'security.password.warning': 'Zmena vás odhlási všade, aj tu.',
  'security.password.current': 'Aktuálne heslo',
  'security.password.new': 'Nové heslo',
  'security.password.requirements': 'Požiadavky na nové heslo:',
  'security.password.req_length': {
    one: 'Aspoň {count} znak',
    few: 'Aspoň {count} znaky',
    many: 'Aspoň {count} znaku',
    other: 'Aspoň {count} znakov',
  },
  'security.password.req_complexity': 'Písmená a aspoň jedna číslica',
  'security.password.req_different': 'Iné ako aktuálne heslo',
  'security.password.req_met': 'Splnené',
  'security.password.req_pending': 'Zatiaľ nie',
  'security.password.submit': 'Zmeniť heslo',
  'security.password.done': 'Heslo zmenené. Všetky relácie boli ukončené, vrátane tejto.',
  'security.password.signin_again': 'Prihlásiť sa znova',
  'security.mfa.title': 'Dvojkrokové overenie',
  'security.mfa.off': 'Nenastavené. Účet otvorí samotné heslo.',
  'security.mfa.required':
    'Táto akcia vyžaduje dvojkrokové overenie. Nastavte ho nižšie a potom sa znova prihláste.',
  'security.mfa.on': 'Zapnuté. Pri prihlásení sa od vás žiada kód.',
  'security.mfa.on_passkeys':
    'Zapnuté pomocou vašich prístupových kľúčov. Môžete si nastaviť aj overovaciu aplikáciu.',
  'security.mfa.enable': 'Nastaviť',
  'security.mfa.scan': 'Naskenujte to overovacou aplikáciou.',
  'security.mfa.qr_alt': 'QR kód na nastavenie dvojkrokového overenia',
  'security.mfa.manual': 'Alebo zadajte tento kľúč ručne:',
  'security.mfa.code': 'Kód z aplikácie',
  'security.mfa.confirm': 'Zapnúť',
  'security.mfa.disable': 'Vypnúť',
  'security.mfa.disable_hint': 'Na vypnutie zadajte aktuálny kód alebo svoje heslo.',
  'security.mfa.code_or_password': 'Kód z aplikácie',
  'security.mfa.new_codes': 'Nové kódy na obnovenie',
  'security.mfa.reautenticar':
    'Zapnúť dvojkrokové overenie alebo vytvoriť nové záchranné kódy sa dá len krátko po prihlásení. Prihláste sa znova a skúste to ešte raz.',
  'security.codes.title': 'Kódy na obnovenie',
  'security.codes.once':
    'Zobrazia sa iba raz. Uložte si ich na bezpečné miesto: každý funguje len jedenkrát.',
  'security.codes.saved': 'Uložil som ich',
  'security.codes.regenerate_confirm':
    'Vaše súčasné kódy na obnovenie okamžite prestanú platiť, aj tie vytlačené alebo uložené.',
  'security.codes.replaced':
    'Nahrádzajú vaše doterajšie kódy na obnovenie: predchádzajúce už neplatia, ani tie vytlačené alebo uložené.',
  'security.mfa.step.need': 'Skôr než začnete',
  'security.mfa.step.need.heading': 'Čo potrebujete',
  'security.mfa.step.need.desc':
    'Overovaciu aplikáciu v telefóne. Každých 30 sekúnd ukazuje nový šesťmiestny kód.',
  'security.mfa.step.need.apps_title': 'Funguje akákoľvek overovacia aplikácia',
  'security.mfa.step.need.apps':
    'Napríklad: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Ak žiadnu nemáte, nainštalujte ju pred pokračovaním.',
  'security.mfa.step.need.next': 'Začať',
  'security.mfa.step.scan': 'Naskenovať',
  'security.mfa.step.scan.heading': 'Pridajte účet do aplikácie',
  'security.mfa.key_label': 'Kľúč na nastavenie',
  'security.mfa.step.code': 'Kód',
  'security.mfa.step.code.heading': 'Zadajte kód z aplikácie',
  'security.mfa.step.code.desc': 'Tým sa pred zapnutím overí, že aplikácia a účet sa zhodujú.',
  'security.mfa.code.hint': 'Šesť číslic. Ak sa počas písania zmení, použite nový.',
  'security.mfa.step.codes.heading': 'Uložte si kódy na obnovenie',
  'security.codes.copy': 'Kopírovať všetky',
  'security.codes.copied': 'Kódy skopírované.',
  'security.codes.copy_failed': 'Kopírovanie zlyhalo. Označte kódy a skopírujte ich ručne.',
  'security.codes.download': 'Stiahnuť .txt',
  'security.codes.file_title': 'Kódy na obnovenie Sytue',
  'security.codes.file_account': 'Účet: {account}',
  'security.codes.file_date': 'Vytvorené: {date}',
  'security.codes.file_note':
    'Každý kód platí iba raz. Uložte tento súbor na bezpečné miesto, mimo telefónu.',
  'security.mfa.step.done': 'Hotovo',
  'security.mfa.step.done.heading': 'Dvojkrokové overenie je zapnuté',
  'security.mfa.step.done.desc': 'Pri ďalšom prihlásení vás požiadame o kód z aplikácie.',
  'security.mfa.passkey_tip.title': 'Pridajte aj prístupový kľúč',
  'security.mfa.passkey_tip':
    'S prístupovým kľúčom sa prihlásite odtlačkom prsta, tvárou alebo zámkou obrazovky, bez písania kódov.',
  'security.mfa.passkey_tip.action': 'Pridať prístupový kľúč',
  'security.mfa.close': 'Zavrieť',
  'security.mfa.disable_title': 'Vypnúť dvojkrokové overenie?',
  'security.mfa.disable_warning': 'Na otvorenie účtu bude opäť stačiť samotné heslo.',
  'common.cancel': 'Zrušiť',
  'profile.given_name': 'Meno',
  'profile.family_name': 'Priezvisko',
  'profile.job_title': 'Pracovná pozícia',
  'profile.department': 'Oddelenie',
  'profile.location': 'Miesto',
  'profile.locale': 'Jazyk',
  'profile.locale.hint': 'Používa sa v celom Sytue a v správach, ktoré vám posielame.',
  'security.passkeys.title': 'Prístupové kľúče',
  'security.passkeys.remove': 'Odstrániť',
  'security.passkeys.remove_named': 'Odstrániť {name}',
  'security.passkeys.remove_confirm': 'Pomocou {name} sa už nebudete môcť prihlásiť.',
  'security.passkeys.unnamed': 'Kľúč bez názvu',
  'app_passwords.title': 'Heslá aplikácií',
  'app_passwords.hint':
    'Pre poštové aplikácie, ktoré vyžadujú heslo. Každé funguje samostatne a dá sa zneplatniť bez zásahu do ostatných.',
  'app_passwords.label': 'Na čo slúži',
  'app_passwords.label.hint': 'Napríklad: pošta v notebooku, telefón.',
  'app_passwords.create': 'Vytvoriť heslo',
  'app_passwords.revoke': 'Zneplatniť',
  'app_passwords.revoke_named': 'Zneplatniť {label}',
  'app_passwords.revoke_confirm':
    'Aplikácie, ktoré používajú {label}, sa už nebudú môcť prihlásiť. Túto akciu nemožno vrátiť.',
  'app_passwords.empty': 'Zatiaľ žiadne heslá aplikácií.',
  'app_passwords.failed': 'Heslá aplikácií sa nepodarilo načítať.',
  'app_passwords.unnamed': 'Bez názvu',
  'app_passwords.once': 'Zobrazí sa iba raz. Skopírujte ho hneď do aplikácie: už sa nedá zobraziť.',
  'app_passwords.saved': 'Skopíroval som ho',
  'app_passwords.never_used': 'Nikdy nepoužité',
  'app_passwords.last_used': 'Naposledy použité {date}',
  'app_passwords.reautenticar':
    'Vytvoriť heslo aplikácie sa dá len do piatich minút od prihlásenia. Prihláste sa znova a skúste to ešte raz.',
  'profile.apple': 'Nastaviť Mail a Kalendár na zariadeniach Apple',
  'profile.apple.hint': 'Stiahne konfiguračný profil pre iPhone, iPad a Mac.',
  'security.passkeys.hint':
    'Prihlasujte sa odtlačkom prsta, tvárou alebo bezpečnostným kľúčom bez písania hesla.',
  'security.passkeys.add': 'Pridať prístupový kľúč',
  'security.passkeys.adding': 'Čaká sa na vaše zariadenie…',
  'security.passkeys.name': 'Pomenujte ho',
  'security.passkeys.name.hint': 'Napríklad: tento notebook, USB kľúč.',
  'security.passkeys.duplicada': 'Tento kľúč je v tomto účte už zaregistrovaný.',
  'security.passkeys.no_soportado': 'Tento prehliadač nepodporuje prístupové kľúče.',
  'security.passkeys.error': 'Prístupový kľúč sa nepodarilo pridať. Skúste to znova.',
  'security.passkeys.reautenticar':
    'Pridať alebo odstrániť prístupový kľúč sa dá len do piatich minút od prihlásenia. Prihláste sa znova a skúste to ešte raz.',
  'security.passkeys.sin_prf':
    'Prístupový kľúč bol pridaný. Slúži na prihlásenie, ale nemôže otvoriť vaše šifrované údaje: tento overovač alebo tento prehliadač to nepodporuje. Pridajte ďalší; kľúč tohto zariadenia zvyčajne stačí.',
  'security.passkeys.codes':
    'S prvým prístupovým kľúčom dostávate kódy na obnovenie. Ak prídete o svoje prístupové kľúče, zadajte jeden z nich, keď vás Sytue ID požiada o potvrdenie totožnosti. Vaše šifrované údaje neodomykajú.',
  'security.passkeys.codes.continue': 'Pokračovať',
  'plan.title': 'Plán a úložisko',
  'plan.loading': 'Načítava sa váš plán…',
  'plan.free': 'Bezplatný plán',
  'plan.pro': 'Plán Pro · 200 GB',
  'plan.enterprise': 'Plán Enterprise · 1 TB · Prémiová podpora',
  'plan.storage': 'Využité úložisko',
  'plan.externalNote': 'Pripojené úložisko rozširuje vašu kapacitu v Sytue.',
  'plan.externalCapacity': 'Pripojené úložisko pridáva {capacity}.',
  'plan.externalUnknown': 'Poskytovateľ neuvádza kapacitu úložiska.',
  'plan.baseUsage': 'Sytue: {used} z {total}',
  'plan.paidUntil': 'Zaplatené do',
  'plan.upgrade': 'Získať viac miesta',
  'plan.upgrade.hint':
    '200 GB za 5 €/Používateľ/Mesiac (Pro) alebo 1 TB s prémiovou podporou za 25 €/Používateľ/Mesiac (Enterprise) pre poštu, súbory, fotky a dokumenty. Zrušte, kedykoľvek chcete.',
  'plan.upgrade.soon': 'Platené plány prídu čoskoro; zatiaľ sa nedajú kúpiť.',
  'plan.unavailable': 'Platby v tejto inštalácii zatiaľ nie sú dostupné.',
  'plan.error': 'Váš plán sa nepodarilo načítať. Skúste to o chvíľu znova.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Prihlásenie a obnovenie',
  'recovery.hint':
    'Prihlásiť sa môžete svojím @používateľským menom, adresou v Sytue, číslom mobilu alebo e-mailom na obnovenie, vždy s rovnakým heslom. Na e-mail na obnovenie príde aj odkaz na obnovenie hesla.',
  'recovery.phone': 'Číslo mobilu',
  'recovery.phone.hint': 'Overené cez SMS pri vytvorení účtu.',
  'recovery.email': 'E-mail na obnovenie',
  'recovery.new': 'Nový e-mail na obnovenie',
  'recovery.send': 'Poslať potvrdzovací odkaz',
  'recovery.sent': 'Odkaz bol odoslaný. Otvorte ho z danej adresy a potvrďte ju.',
  'recovery.remove': 'Odstrániť',
  'recovery.removed': 'E-mail na obnovenie bol odstránený.',
  'recovery.invalid': 'Túto adresu nemožno použiť: musí byť platná a mimo Sytue.',
  'recovery.wrong_password': 'Heslo nie je správne.',
  'recovery.failed': 'Nepodarilo sa uložiť. Skúste to o chvíľu znova.',
  'recovery.password.hint': 'Na každú zmenu na tejto karte je potrebné vaše aktuálne heslo.',
  'recovery.username.new': 'Nové používateľské meno',
  'recovery.username.hint':
    'To, ktoré opúšťate, zostane 30 dní rezervované pre vás a meniť ho možno raz za 30 dní.',
  'recovery.username.change': 'Zmeniť používateľské meno',
  'recovery.username.changed': 'Používateľské meno bolo zmenené.',
  'recovery.username.invalid':
    'Toto používateľské meno nie je platné: použite 3 až 64 písmen, číslic, bodiek alebo pomlčiek.',
  'recovery.username.taken': 'Toto používateľské meno nie je k dispozícii.',
  'recovery.username.recent': 'Používateľské meno ste zmenili pred menej ako 30 dňami.',
  'recovery.username.is_address':
    'Používateľské meno je vašou adresou Sytue a jej schránku sa nepodarilo presunúť, takže sa nič nezmenilo.',
  'recovery.username.address_hint':
    'Používateľské meno je vašou adresou Sytue: jeho zmenou zmeníte adresu. Na pôvodnú adresu vám pošta naďalej chodí a nikto iný ju nemôže prevziať. Zmeniť ho možno raz za 30 dní.',
  'recovery.username.address_changed':
    'Vaša adresa je teraz {address}. Pošta odoslaná na pôvodnú adresu vám naďalej chodí.',
  'recovery.phone.none':
    'Zatiaľ nemáte mobilné číslo: pridajte ho, aby ste sa mohli prihlasovať aj ním.',
  'recovery.phone.new': 'Nové mobilné číslo',
  'recovery.phone.format': 'S predvoľbou krajiny, napríklad +421 900 000 000.',
  'recovery.phone.send': 'Poslať kód',
  'recovery.phone.sent': 'Poslali sme kód SMS správou na {phone}.',
  'recovery.phone.code': 'Kód',
  'recovery.phone.confirm': 'Potvrdiť',
  'recovery.phone.changed': 'Mobilné číslo bolo uložené.',
  'recovery.phone.invalid': 'Toto číslo nie je platné: napíšte ho s predvoľbou krajiny.',
  'recovery.phone.same': 'To už je vaše mobilné číslo.',
  'recovery.phone.wait': 'Pred žiadosťou o ďalší kód počkajte minútu.',
  'recovery.phone.limit': 'Vyžiadalo sa príliš veľa kódov. Skúste to neskôr.',
  'recovery.phone.code_wrong': 'Kód nie je správny.',
  'recovery.phone.code_expired': 'Platnosť kódu vypršala. Požiadajte o nový.',
  'recovery.phone.has_account': 'Toto mobilné číslo už patrí inému účtu.',
  'recovery.phone.unavailable': 'SMS teraz nemožno odoslať. Skúste to neskôr.',
  'delete.title': 'Odstrániť môj účet',
  'delete.hint':
    'Odstránia sa vaše prihlasovacie údaje a všetko, čo patrí len vám; čo patrí vašej organizácii, zostane v nej. Počas 30 dní je možné účet obnoviť.',
  'delete.link': 'Zobraziť, čo sa odstráni, a pokračovať',
  'common.copy': 'Kopírovať',
  'common.save': 'Uložiť',
  'common.copied': 'Skopírované.',
  'common.copy_failed': 'Nepodarilo sa skopírovať. Označte text a skopírujte ho ručne.',
  'security.passkeys.added_on': 'Pridaný {date}',
  'security.passkeys.last_used': 'Naposledy použitý {time}',
  'security.passkeys.never_used': 'Zatiaľ nepoužitý',
  'security.passkeys.rename': 'Premenovať',
  'security.passkeys.rename_named': 'Premenovať {name}',
  'security.passkeys.rename_label': 'Nový názov',
  'security.passkeys.rename_failed': 'Názov sa nepodarilo zmeniť. Skúste to znova.',
  'security.codes.print': 'Vytlačiť',
  'security.password.suggest': 'Navrhnúť silné heslo',
  'security.password.suggested':
    'Pred zmenou si ho uložte do správcu hesiel: budete ho potrebovať na prihlásenie.',
  'activity.title': 'Nedávna aktivita',
  'activity.hint':
    'Prihlásenia a zmeny zabezpečenia vášho účtu za posledných {days} dní, najnovšie navrchu.',
  'activity.empty': 'Za posledných {days} dní nič.',
  'activity.failed': 'Nedávnu aktivitu sa nepodarilo načítať.',
  'activity.more': 'Zobraziť všetko',
  'activity.not_you': 'Niečo nepoznáte? Zmeňte heslo a ukončite otvorené relácie.',
  'activity.change_password': 'Zmeniť heslo',
  'activity.see_sessions': 'Zobraziť otvorené relácie',
  'activity.kind.signin': 'Prihlásenie',
  'activity.kind.signin_locked': 'Prihlásenie zablokované po neúspešných pokusoch',
  'activity.kind.password_changed': 'Heslo zmenené',
  'activity.kind.mfa_enabled': 'Dvojkrokové overenie zapnuté',
  'activity.kind.mfa_disabled': 'Overovacia aplikácia odstránená',
  'activity.kind.recovery_codes': 'Nové kódy na obnovenie',
  'activity.kind.passkey_added': 'Prístupový kľúč pridaný',
  'activity.kind.passkey_removed': 'Prístupový kľúč odstránený',
  'activity.kind.passkey_renamed': 'Prístupový kľúč premenovaný',
  'activity.kind.app_password_created': 'Heslo aplikácie vytvorené',
  'activity.kind.app_password_revoked': 'Heslo aplikácie zrušené',
  'activity.kind.sessions_closed': 'Relácie ukončené',
  'activity.kind.device_trusted': 'Zariadenie označené ako dôveryhodné',
  'activity.kind.device_removed': 'Zariadenie zabudnuté',
  'activity.kind.recovery_changed': 'Možnosti obnovenia zmenené',
  'activity.kind.username_changed': 'Používateľské meno zmenené',
  'activity.kind.other': 'Zmena účtu',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'V poriadku: {ok} z {total}',
  'checkup.unknown': 'Nepodarilo sa skontrolovať: {what}',
  'checkup.ok.recuperacion': 'Ak zabudnete heslo, dostanete sa späť',
  'checkup.ok.sesiones': 'Žiadne relácie na iných zariadeniach',
  'checkup.ok.contrasenas_app': 'Žiadne heslá aplikácií nepoužité 90 dní',
  'checkup.ok.dispositivos': 'Žiadne dôveryhodné zariadenia nevidené 90 dní',

  // --- Buscador del índice ---
  'search.label': 'Nájsť nastavenie',
  'search.empty': 'Žiadne nastavenie nezodpovedá.',
  'search.results': 'Nájdené nastavenia: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Zobraziť: {field}',
  'password.caps': 'Je zapnutý Caps Lock.',
  'password.unset':
    'Tento účet nemá heslo: prihlasujete sa prístupovým kľúčom alebo cez svoju organizáciu.',
  'password.unknown':
    'Nevieme, či sa heslo zmenilo. Skôr než to skúsite znova, vyskúšajte prihlásenie s novým.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Neuložené zmeny',
  'profile.discard': 'Zahodiť zmeny',
  'profile.email.hint_plain': 'Zmena je samostatný proces.',
  'verify.pending':
    'Táto adresa ešte nie je overená: otvorte odkaz v e-maile, ktorý vám posielame.',
  'verify.send': 'Poslať odkaz znova',
  'verify.sent': 'Odkaz bol odoslaný. Otvorte ho v danej schránke a načítajte túto stránku znova.',
  'verify.failed': 'Odkaz sa nepodarilo odoslať. Skúste to neskôr.',
  'verify.unknown':
    'Nevieme, či bol odkaz odoslaný. Skôr než požiadate o ďalší, pozrite sa do pošty.',

  // --- Tarjeta de contacto ---
  'card.title': 'Vaša vizitka',
  'card.hint': 'Súbor s vaším menom, pracovnou pozíciou a e-mailom, ktorý môžete dať, komu chcete.',
  'card.phone': 'Zahrnúť moje mobilné číslo: {phone}',
  'card.download': 'Stiahnuť .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Orezať fotku',
  'crop.hint':
    'Potiahnite fotku alebo použite posúvače, ktoré sa ovládajú aj šípkami na klávesnici.',
  'crop.zoom': 'Zväčšenie',
  'crop.x': 'Vodorovná poloha',
  'crop.y': 'Zvislá poloha',
  'crop.use': 'Použiť fotku',

  // --- Organizaciones ---
  'orgs.title': 'Vaše organizácie',
  'orgs.hint': 'Vstup do organizácie aj odchod z nej rieši jej správa.',
  'orgs.in_use': 'Používa sa',
  'orgs.not_active': 'Neaktívna',
  'orgs.personal': 'Osobný účet',
  'orgs.switch': 'Prepnúť',
  'orgs.switch_named': 'Prepnúť na {org}',
  'orgs.switch_failed': 'Organizáciu sa nepodarilo prepnúť. Skúste to znova.',
  'orgs.failed': 'Vaše organizácie sa nepodarilo načítať.',
  'orgs.empty': 'Tento účet nepatrí do žiadnej organizácie.',
  'orgs.role.owner': 'Vlastník',
  'orgs.role.admin': 'Správca',
  'orgs.role.member': 'Člen',
  'orgs.role.billing': 'Fakturácia',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Úložisko',
  'storage.org_hint': 'Tento priestor patrí celej organizácii a spravuje ho jej správa.',
  'storage.failed': 'Využité miesto sa nepodarilo načítať.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Podrobnosti',
  'sessions.close_rest': 'Ukončiť ostatné relácie',
  'sessions.close_rest_confirm':
    'Otvorené relácie: {total}. Ukončia sa všetky okrem tej, ktorú práve používate.',
  'sessions.close_rest_done': 'Hotovo: ostatné relácie sú ukončené.',
  'sessions.close_rest_failed': 'Neboli ukončené. Ďalšie stále otvorené relácie: {count}',
  'sessions.maybe_this': 'Vyzerá to na tento prehliadač',
  'sessions.how': 'Prihlásenie pomocou',
  'sessions.amr.org': 'Vaša organizácia',
  'sessions.expires': 'Platnosť do',
  'sessions.browser': 'Prehliadač',
  'devices.first_seen': 'Prvýkrát videné',
  'devices.last_seen': 'Naposledy videné',
  'devices.forget_old': 'Zabudnúť tie, ktoré 90 dní nebolo vidieť',
  'devices.forget_old_confirm':
    'Zariadenia, ktoré budú zabudnuté: {count}. Prestanú byť dôveryhodné a znova si vyžiadajú dvojkrokové overenie.',
  'devices.forget_old_kept': 'Zostávajú, pretože sa podobajú tomuto prehliadaču: {device}',
  'cleanup.working': 'Prebieha: {done} z {total}',
  'cleanup.done': 'Odobraté: {done}',
  'cleanup.partial': 'Odobraté: {done}. Zostáva: {left}.',
  'cleanup.wait': 'Príliš veľa požiadaviek za sebou: pokračovať môžete o {seconds} s.',
  'cleanup.unknown': 'Neprišla odpoveď a nevieme, či sa to vykonalo.',
  'cleanup.check': 'Skontrolovať znova',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Zneplatniť nepoužité 90 dní',
  'app_passwords.revoke_old_confirm':
    'Heslá, ktoré budú zneplatnené: {count}. Aplikácie, ktoré ich používajú, sa prestanú pripájať.',
  'connect.title': 'Údaje na pripojenie',
  'connect.hint': 'Čo aplikácia vyžaduje okrem tohto hesla. Oba poštové servery používajú SSL/TLS.',
  'connect.failed': 'Údaje na pripojenie sa nepodarilo načítať.',
  'connect.user': 'Vaša adresa (používateľské meno)',
  'connect.imap_host': 'Server prichádzajúcej pošty (IMAP)',
  'connect.imap_port': 'Port prichádzajúcej pošty',
  'connect.smtp_host': 'Server odchádzajúcej pošty (SMTP)',
  'connect.smtp_port': 'Port odchádzajúcej pošty',
  'connect.caldav': 'Kalendár (CalDAV)',
  'connect.carddav': 'Kontakty (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Zostávajúce kódy na obnovenie: {count}',
  'security.codes.low': 'Vyžiadajte si nové, skôr než sa vám minú.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrovať podľa typu',
  'activity.filter.all': 'Všetko',
  'activity.new_ip': 'IP adresa, ktorá sa v tomto zozname predtým neobjavila',
  'activity.export_hint': 'Riadky: {count}, s dátumom, udalosťou a IP adresou.',
  'activity.csv.date': 'Dátum',
  'activity.csv.event': 'Udalosť',
  'activity.export': 'Stiahnuť .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Toto nie som ja',
  'notme.sessions':
    'Začnite tu: odhlási sa každý, kto sa dostal dnu, a otvorená zostane len vaša relácia.',
  'notme.devices':
    'Označte tie, ktoré nepoznáte: dôveryhodné zariadenie preskakuje dvojkrokové overenie.',
  'notme.apps':
    'Označte tie, ktoré nepoznáte: otvárajú vašu poštu bez dvojkrokového overenia a zmena hesla ich nezneplatní.',
  'notme.second':
    'Skontrolujte, či je dvojkrokové overenie zapnuté a či je všetko, čo tu vidíte, vaše.',
  'notme.elsewhere':
    'Odobrať alebo zmeniť niečo môžete v príslušnej časti. Po návrate budete pokračovať týmto krokom.',
  'notme.password': 'Nechajte to na koniec: zmena ukončí všetky relácie vrátane tejto.',
  'notme.remove': 'Odobrať označené',
};
