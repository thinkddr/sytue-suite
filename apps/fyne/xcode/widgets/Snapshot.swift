// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

import CryptoKit
import Foundation

// Only declared, local actions are allowed. Neither a snapshot nor its counters
// can supply a URL, a query, an account or a destination outside the host app.
enum SytueWidgetActions {
    // «Buscar» ya no es una acción de los widgets (2026-11-24, ADR 0078): el dueño los
    // quitó porque no aportaban. Un `search` que siga declarado en un FyneApp.toml no da
    // ruta ni widget.
    static let order = ["open", "compose", "create", "upload"]

    // Las acciones rápidas de cada producto, además de «open» (ADR 0078): cada una abre un
    // formulario, una pregunta o el selector del sistema que la persona confirma. La misma
    // tabla en tools/internal/catalogo, tools/android-widgets y WidgetSnapshot.accionPermitida (Java).
    static let allowed: [String: Set<String>] = [
        "mail": ["compose"], "calendar": ["create"], "contacts": ["create"], "notes": ["create"],
        "photos": ["upload"], "docs": ["create"], "sheets": ["create"], "slides": ["create"],
    ]

    // El rótulo traducido de una acción en su producto: «create» es «Crear evento» en
    // Calendar, «Nuevo contacto» en Contacts, «Nueva nota» en Notes y «Nuevo documento»,
    // «Nueva hoja de cálculo» y «Nueva presentación» en Docus, Calcus y Diapos, que
    // preguntan antes de crear.
    static func label(for action: String, product: String = "calendar") -> String {
        switch (action, product) {
        case ("create", "contacts"): return "widgets.newContact"
        case ("create", "notes"): return "widgets.newNote"
        case ("create", "docs"): return "widgets.newDocument"
        case ("create", "sheets"): return "widgets.newSpreadsheet"
        case ("create", "slides"): return "widgets.newPresentation"
        case ("upload", _): return "widgets.addPhotos"
        default: return "widgets." + action
        }
    }

    static func symbol(for action: String, product: String = "calendar") -> String {
        switch (action, product) {
        case ("compose", _): return "square.and.pencil"
        case ("create", "contacts"): return "person.crop.circle.badge.plus"
        case ("create", "notes"): return "note.text.badge.plus"
        case ("create", "docs"): return "doc.badge.plus"
        case ("create", "sheets"): return "tablecells.badge.ellipsis"
        case ("create", "slides"): return "rectangle.stack.badge.plus"
        case ("create", _): return "calendar.badge.plus"
        case ("upload", _): return "photo.on.rectangle.angled"
        default: return "arrow.up.right"
        }
    }

    // A dónde lleva una fila (formato 3): su ruta dentro de ESTA app, que la app escribió
    // con widgets.Ruta (el día de un evento, `?date=AAAA-MM-DD`; una nota, un contacto, un
    // documento…). Se le antepone el esquema firmado de la extensión, así que no puede
    // llevar a otra app, a la web ni a otra cuenta; una ruta fuera de su forma ya dejó el
    // snapshot sin enseñar al leerlo. Sin ruta, nil: la fila abre la app.
    static func route(of item: SytueWidgetItem, product: String, scheme: String) -> URL? {
        guard !product.isEmpty, scheme == "sytue-" + product, !item.routeText.isEmpty,
              SytueWidgetSnapshot.isValidRoute(item.routeText) else { return nil }
        return URL(string: scheme + ":" + item.routeText)
    }

    static func routes(product: String, scheme: String, declared: [String]) -> [String: URL] {
        guard !product.isEmpty, scheme == "sytue-" + product else { return [:] }
        var routes = [String: URL]()
        for action in declared {
            if action == "open" {
                routes[action] = URL(string: scheme + ":/")
            } else if allowed[product]?.contains(action) == true {
                routes[action] = URL(string: scheme + ":/?action=" + action)
            }
        }
        return routes
    }
}

// Medidas que no dependen de la extensión ni de una pantalla conectada.
enum SytueWidgetLayout {
    // Negro o blanco según el contraste con el color real de la agenda.
    static func prefersBlack(on hex: String) -> Bool {
        guard SytueWidgetSnapshot.isHexColor(hex),
              let rgb = UInt32(hex.dropFirst(), radix: 16) else { return false }
        func channel(_ shift: Int) -> Double {
            let c = Double((rgb >> shift) & 255) / 255
            return c <= 0.04045 ? c / 12.92 : pow((c + 0.055) / 1.055, 2.4)
        }
        return 0.2126 * channel(16) + 0.7152 * channel(8) + 0.0722 * channel(0) > 0.179
    }

    static func monogram(_ source: String, locale: Locale = .autoupdatingCurrent) -> String {
        guard let first = source.trimmingCharacters(in: .whitespacesAndNewlines).first else { return "•" }
        return String(first).uppercased(with: locale)
    }

    static func fill(width: CGFloat, fraction: Double, minimum: CGFloat) -> CGFloat {
        guard width > 0, fraction.isFinite, fraction > 0 else { return 0 }
        return min(width, max(minimum, width * CGFloat(min(1, fraction))))
    }
}

struct SytueWidgetCounter: Decodable {
    let kind: String
    let value: Int64

    var localizationKey: String {
        switch kind {
        case "files", "documents", "contacts": return "dataflow.item." + kind
        case "unread": return "notifications.unread"
        case "storage_percent": return "widgets.storage"
        default: return "widgets." + kind
        }
    }
}

struct SytueWidgetItem: Decodable, Equatable {
    let title: String
    let subtitle: String?
    let badge: String?
    let color: String?
    let start_at: Int64?
    let end_at: Int64?
    let all_day: Bool?
    let unread: Bool?
    let done: Bool?
    // La ruta de la fila dentro de la propia app (widgets.Item.Route en Go).
    var route: String? = nil
    // El id opaco y la acción que ofrece la fila (ADR 0096): la casilla de una tarea.
    var ref: String? = nil
    var action: String? = nil

    var subtitleText: String { subtitle ?? "" }
    var routeText: String { route ?? "" }
    var badgeText: String { badge ?? "" }
    var colorText: String { color ?? "" }
    var startAt: Int64 { start_at ?? 0 }
    var endAt: Int64 { end_at ?? 0 }
    var isAllDay: Bool { all_day ?? false }
    var isUnread: Bool { unread ?? false }
    var isDone: Bool { done ?? false }
    var refText: String { ref ?? "" }
    var actionText: String { action ?? "" }
    var isCompletable: Bool { actionText == "complete" && !isDone }

    // La misma fila ya pedida desde el widget: sale hecha hasta que la app publique.
    func markedDone() -> SytueWidgetItem {
        SytueWidgetItem(title: title, subtitle: subtitle, badge: badge, color: color, start_at: start_at,
                        end_at: end_at, all_day: all_day, unread: false, done: true, route: route, ref: ref, action: action)
    }
}

struct SytueWidgetCalendar: Decodable, Equatable {
    let year: Int
    let month: Int
    let busy_days: [Int]?
    let day_colors: [String: String]?

    var busyDays: [Int] { busy_days ?? [] }
    var dayColors: [String: String] { day_colors ?? [:] }
}

// Lo que el lector comprueba FUERA del snapshot (widgets.Entorno en Go, formato 3): la
// época de identidad (primera línea de `sesion.epoca`), la marca con que se confirmó
// (cuarta), la `sesion.marca` actual, si hay un `*.cerrada` y el bloqueo de la suite. O,
// sin cuenta, la época de este equipo (`equipo.epoca`): si la hay, manda ella y lo de la
// sesión no cuenta.
struct SytueWidgetEntorno: Equatable {
    let epoca: String
    let confirmada: String
    let marca: String
    let cerrada: Bool
    let bloqueo: Bool
    var equipo: String = ""

    // La única época cuyos snapshots se pueden enseñar; "" si ninguno.
    var generacion: String {
        if !equipo.isEmpty { return equipo }
        return !bloqueo && !cerrada && !marca.isEmpty && confirmada == marca ? epoca : ""
    }

    var permite: Bool { !generacion.isEmpty }
}

struct SytueWidgetSnapshot: Decodable {
    // El contrato común con Go y Java (apps/nucleo/widgets/testdata/contrato.tsv): solo el
    // formato 3, como mucho 24 h, y a partir de 15 min el widget dice de cuándo es el dato.
    // Cada fila puede llevar su ruta dentro de la app, de como mucho `maxRouteBytes`.
    static let version = 3
    static let maxAge: Int64 = 86400
    static let fresco: Int64 = 900
    static let maxRouteBytes = 512

    let version: Int
    let product: String
    let generation: String
    let updated_at: Int64
    let expires_at: Int64
    let active: Bool
    let counters: [SytueWidgetCounter]
    let items: [SytueWidgetItem]?
    let calendar: SytueWidgetCalendar?
    // La rejilla del mes que viene, si el snapshot puede seguir a la vista en él
    // (Snapshot.CalendarNext en Go; SytueWidgetTimeline.grid elige).
    var calendar_next: SytueWidgetCalendar? = nil
    // `app_only`: lo publicado salió del repositorio privado, que solo se relee con la app
    // abierta (Snapshot.SoloConLaApp en Go). Ya rancio, el widget lo dice (asksToOpen).
    let app_only: Bool?

    var visualItems: [SytueWidgetItem] { items ?? [] }

    static let kinds: Set<String> = [
        "unread", "files", "events", "documents", "contacts", "notes", "rows",
        "pending", "channels", "photos", "episodes", "apps", "calendars", "address_books",
        "storage_percent",
    ]

    private static let maxTimestamp: Int64 = 10_000_000_000

    static func daysInMonth(year: Int, month: Int) -> Int {
        switch month {
        case 1, 3, 5, 7, 8, 10, 12: return 31
        case 4, 6, 9, 11: return 30
        case 2:
            let leap = (year % 4 == 0 && year % 100 != 0) || (year % 400 == 0)
            return leap ? 29 : 28
        default: return 0
        }
    }

    static func isHexColor(_ value: String) -> Bool {
        let bytes = Array(value.utf8)
        guard bytes.count == 7, bytes[0] == 0x23 else { return false }
        for b in bytes.dropFirst() {
            let isDigit = b >= 0x30 && b <= 0x39
            let isLowerHex = b >= 0x61 && b <= 0x66
            if !isDigit && !isLowerHex { return false }
        }
        return true
    }

    // widgets.ValidRoute: vacía, o de 1 a `maxRouteBytes` bytes que empiezan por UNA barra,
    // solo con letras y cifras ASCII, `-._~/?=&` y escapes `%XX` en mayúsculas, y sin el
    // marcador de cifrado escapado.
    static func isValidRoute(_ value: String) -> Bool {
        let bytes = Array(value.utf8)
        if bytes.isEmpty { return true }
        guard bytes.count <= maxRouteBytes, bytes[0] == 0x2F, !(bytes.count > 1 && bytes[1] == 0x2F),
              !value.uppercased().contains("ENC%3AV1%3A") else { return false }
        func unreserved(_ b: UInt8) -> Bool {
            (b >= 0x61 && b <= 0x7A) || (b >= 0x41 && b <= 0x5A) || (b >= 0x30 && b <= 0x39)
                || b == 0x2D || b == 0x2E || b == 0x5F || b == 0x7E
        }
        func upperHex(_ b: UInt8) -> Bool { (b >= 0x30 && b <= 0x39) || (b >= 0x41 && b <= 0x46) }
        var i = 0
        while i < bytes.count {
            let b = bytes[i]
            if unreserved(b) || b == 0x2F || b == 0x3F || b == 0x3D || b == 0x26 {
                i += 1
            } else if b == 0x25, i + 2 < bytes.count, upperHex(bytes[i + 1]), upperHex(bytes[i + 2]) {
                i += 3
            } else {
                return false
            }
        }
        return true
    }

    private static func validText(_ value: String, maxBytes: Int) -> Bool {
        let bytes = Array(value.utf8)
        guard bytes.count <= maxBytes, !value.lowercased().contains("enc:v1:") else { return false }
        for b in bytes where b < 0x20 || b == 0x7f {
            return false
        }
        return true
    }

    func isVisible(product expectedProduct: String, entorno: SytueWidgetEntorno, now: Int64) -> Bool {
        guard entorno.permite, version == Self.version, product == expectedProduct, active,
              !generation.isEmpty, generation.utf8.count <= 128, generation == entorno.generacion,
              updated_at > 0, updated_at <= now + 5, expires_at > now,
              expires_at > updated_at, expires_at - updated_at <= Self.maxAge,
              counters.count <= 12, visualItems.count <= 8 else { return false }
        var seen = Set<String>()
        for counter in counters {
            guard Self.kinds.contains(counter.kind), counter.value >= 0,
                  counter.value <= 1_000_000_000_000,
                  (counter.kind != "storage_percent" || counter.value <= 100),
                  seen.insert(counter.kind).inserted else { return false }
        }
        for item in visualItems {
            guard !item.title.trimmingCharacters(in: .whitespaces).isEmpty,
                  Self.validText(item.title, maxBytes: 120),
                  Self.validText(item.subtitleText, maxBytes: 160),
                  Self.validText(item.badgeText, maxBytes: 24),
                  (item.colorText.isEmpty || Self.isHexColor(item.colorText)),
                  item.startAt >= 0, item.startAt <= Self.maxTimestamp,
                  item.endAt >= 0, item.endAt <= Self.maxTimestamp,
                  (item.endAt == 0 || item.startAt == 0 || item.endAt >= item.startAt),
                  Self.isValidRoute(item.routeText),
                  item.refText.isEmpty && item.actionText.isEmpty
                    || SytueWidgetQueue.isValid(ref: item.refText, action: item.actionText) else { return false }
        }
        return Self.isValidCalendar(calendar) && Self.isValidCalendar(calendar_next)
    }

    private static func isValidCalendar(_ calendar: SytueWidgetCalendar?) -> Bool {
        guard let cal = calendar else { return true }
        guard (1970...2200).contains(cal.year), (1...12).contains(cal.month) else { return false }
        let maxDay = daysInMonth(year: cal.year, month: cal.month)
        guard cal.busyDays.count <= 31, cal.dayColors.count <= 31 else { return false }
        var previous = 0
        for day in cal.busyDays {
            guard day >= 1, day <= maxDay, day > previous else { return false }
            previous = day
        }
        for (key, color) in cal.dayColors {
            guard let day = Int(key), String(day) == key, day >= 1, day <= maxDay,
                  isHexColor(color) else { return false }
        }
        return true
    }

    // Snapshot.Rancio: a partir de aquí el widget dice «Actualizado hace X».
    func isStale(now: Int64) -> Bool { now - updated_at >= Self.fresco }

    // Snapshot.PideAbrir: un dato ya rancio del repositorio privado, que ni el refresco de
    // iOS puede releer sin la clave; el widget añade «Se actualiza con la app abierta».
    func asksToOpen(now: Int64) -> Bool { app_only == true && isStale(now: now) }

    var updatedDate: Date { Date(timeIntervalSince1970: TimeInterval(updated_at)) }
}

enum SytueWidgetTimeline {
    static func expiry(snapshot: SytueWidgetSnapshot?, now: Date) -> Date? {
        guard let snapshot else { return nil }
        let date = Date(timeIntervalSince1970: TimeInterval(snapshot.expires_at))
        return date > now ? date : nil
    }

    // widgets.Vigentes: en Calendar, un evento con hora vale mientras no haya terminado (o
    // no haya empezado); uno de día completo es FLOTANTE —medianoche UTC— y vale hasta la
    // medianoche local que sigue a su último día, con el final exclusivo. Sin fechas, vale.
    static func isCurrent(_ item: SytueWidgetItem, now: Int64, calendar: Calendar) -> Bool {
        if item.startAt == 0 && item.endAt == 0 { return true }
        guard item.isAllDay else { return item.endAt > now || item.startAt >= now }
        guard let end = allDayEnd(item, calendar: calendar) else { return false }
        return now < Int64(end.timeIntervalSince1970)
    }

    static func allDayEnd(_ item: SytueWidgetItem, calendar: Calendar) -> Date? {
        let last = item.endAt > item.startAt ? item.endAt - 1 : item.startAt
        var utc = Calendar(identifier: .gregorian)
        guard let zone = TimeZone(identifier: "UTC") else { return nil }
        utc.timeZone = zone
        let day = utc.dateComponents([.year, .month, .day], from: Date(timeIntervalSince1970: TimeInterval(last)))
        guard let start = calendar.date(from: DateComponents(year: day.year, month: day.month, day: day.day)) else { return nil }
        return calendar.date(byAdding: .day, value: 1, to: start)
    }

    // Lo que pesa una entrada en la pila inteligente y en StandBy: un evento en curso, un
    // directo o una firma pendiente, un evento a menos de una hora y, por debajo, lo no
    // leído. Solo un número, sin ningún dato; sin snapshot no se dice nada.
    static func relevance(_ snapshot: SytueWidgetSnapshot, at date: Date, calendar: Calendar) -> Float {
        let now = Int64(date.timeIntervalSince1970)
        var score: Float = 0
        for item in currentItems(snapshot, at: date, calendar: calendar) {
            if item.badgeText == "LIVE" || item.badgeText == "FIRMAR" { score = max(score, 80) }
            guard ["calendar", "one"].contains(snapshot.product), !item.isAllDay, item.startAt > 0 else { continue }
            if item.startAt <= now && item.endAt > now {
                score = max(score, 90)
            } else if item.startAt > now && item.startAt - now <= 3600 {
                score = max(score, 70)
            }
        }
        if let unread = snapshot.counters.first(where: { $0.kind == "unread" })?.value, unread > 0 {
            score = max(score, min(60, 20 + Float(unread)))
        }
        return score
    }

    // Las filas que se enseñan en `date`. En Calendar, las que no han terminado, por día —lo
    // que empezó antes de hoy cuenta como de hoy— y, dentro del día, primero lo que tiene
    // hora (widgets.Vigentes en Go, donde está el porqué).
    static func currentItems(_ snapshot: SytueWidgetSnapshot?, at date: Date, calendar: Calendar) -> [SytueWidgetItem] {
        guard let snapshot else { return [] }
        guard snapshot.product == "calendar" else { return snapshot.visualItems }
        let now = Int64(date.timeIntervalSince1970)
        let today = civilDay(date, calendar: calendar)
        let rows = snapshot.visualItems.filter { isCurrent($0, now: now, calendar: calendar) }
        // La posición, al final: `sorted` no promete ser estable.
        let keyed = rows.enumerated().map { index, item -> (key: [Int64], item: SytueWidgetItem) in
            ([max(startDay(item, calendar: calendar), today), isLong(item) ? 1 : 0, item.startAt, item.endAt, Int64(index)], item)
        }
        return keyed.sorted { $0.key.lexicographicallyPrecedes($1.key) }.map { $0.item }
    }

    // La muestra de la galería de widgets y del marcador de WidgetKit: datos inventados, nunca
    // los de la persona. En Calendar, la rejilla del mes y dos eventos de hoy; en el resto,
    // sus contadores. `text` da el rótulo traducido de una clave.
    static func sample(product: String, now date: Date, calendar: Calendar, text: (String) -> String) -> SytueWidgetSnapshot? {
        let samples: [String: [(String, Int64)]] = [
            "mail": [("unread", 3)], "rooms": [("unread", 2), ("channels", 6)], "one": [("unread", 3), ("events", 2)],
            "calendar": [("calendars", 2)], "contacts": [("address_books", 2)], "notes": [("notes", 12)],
            "docs": [("documents", 8)], "sheets": [("documents", 5)], "slides": [("documents", 3)], "bases": [("documents", 4)],
            "drive": [("files", 24), ("storage_percent", 42)], "photos": [("photos", 128)], "cast": [("episodes", 6)],
            "pdf": [("pending", 1), ("files", 9)], "erp": [("pending", 4)],
        ]
        guard let counters = samples[product] else { return nil }
        let now = Int64(date.timeIntervalSince1970)
        var items: [SytueWidgetItem]?
        var grid: SytueWidgetCalendar?
        if product == "calendar" {
            var gregorian = Calendar(identifier: .gregorian)
            gregorian.timeZone = calendar.timeZone
            let day = gregorian.dateComponents([.year, .month, .day], from: date)
            guard let year = day.year, let month = day.month, let today = day.day else { return nil }
            let last = SytueWidgetSnapshot.daysInMonth(year: year, month: month)
            let busy = Set([today, today + 1, today + 4, today - 3, today - 8, today + 9].filter { (1...last).contains($0) })
            grid = SytueWidgetCalendar(year: year, month: month, busy_days: busy.sorted(), day_colors: nil)
            // La primera, a la siguiente hora en punto; la segunda, dos horas después.
            let hour = (now / 3600 + 1) * 3600
            items = [("widgets.sampleMeeting", hour, "#1a6fbb"), ("widgets.sampleLunch", hour + 7200, "#e0564f")].map { key, start, color in
                SytueWidgetItem(title: text(key), subtitle: nil, badge: nil, color: color, start_at: start,
                                end_at: start + 3600, all_day: nil, unread: nil, done: nil)
            }
        }
        return SytueWidgetSnapshot(version: SytueWidgetSnapshot.version, product: product, generation: "sample",
                                   updated_at: now, expires_at: now + SytueWidgetSnapshot.maxAge, active: true,
                                   counters: counters.map { SytueWidgetCounter(kind: $0.0, value: $0.1) },
                                   items: items, calendar: grid, app_only: nil)
    }

    // widgets.Item.Largo: de día completo, de 24 h o más, o sin fecha.
    static func isLong(_ item: SytueWidgetItem) -> Bool {
        item.isAllDay || item.startAt == 0 || item.endAt - item.startAt >= 86400
    }

    // El día en que empieza, contado desde 1970; el de uno de día completo es flotante (UTC).
    private static func startDay(_ item: SytueWidgetItem, calendar: Calendar) -> Int64 {
        item.isAllDay ? item.startAt / 86400
            : civilDay(Date(timeIntervalSince1970: TimeInterval(item.startAt)), calendar: calendar)
    }

    private static func civilDay(_ date: Date, calendar: Calendar) -> Int64 {
        let local = Int64(date.timeIntervalSince1970) + Int64(calendar.timeZone.secondsFromGMT(for: date))
        return local >= 0 ? local / 86400 : (local - 86399) / 86400
    }

    // Snapshot.ContadoresVigentes: los eventos de hoy (`events`, de One) solo valen el día en
    // que se publicaron.
    static func currentCounters(_ snapshot: SytueWidgetSnapshot?, at date: Date, calendar: Calendar) -> [SytueWidgetCounter] {
        guard let snapshot else { return [] }
        if civilDay(snapshot.updatedDate, calendar: calendar) == civilDay(date, calendar: calendar) { return snapshot.counters }
        return snapshot.counters.filter { $0.kind != "events" }
    }

    // Snapshot.Rejilla: la del mes de `date`, sea la publicada o la siguiente; nil si ninguna.
    static func grid(_ snapshot: SytueWidgetSnapshot?, at date: Date, calendar: Calendar) -> SytueWidgetCalendar? {
        var gregorian = Calendar(identifier: .gregorian)
        gregorian.timeZone = calendar.timeZone
        let day = gregorian.dateComponents([.year, .month], from: date)
        return [snapshot?.calendar, snapshot?.calendar_next].compactMap { $0 }
            .first { $0.year == day.year && $0.month == day.month }
    }

    // Las entradas de una línea de tiempo `.atEnd`, precalculadas para que el widget cambie
    // sin que nadie lo recargue: ahora; a los 15, 30 y 45 min y a la hora de la última
    // comprobación, y después cada hora (el «Actualizado hace X»); cada medianoche (el
    // «hoy» y la rejilla del mes); cuando empieza cada evento con hora (la fila pasa a
    // «Ahora» y el siguiente cambia) y cuando termina (Vigentes; en One, apagado), en
    // Calendar y en la agenda de One. La última, la caducidad, va sin datos y la añade
    // quien llama. Como mucho `maxEntries` en total.
    static let maxEntries = 40

    // Las horas a las que cambia el saludo del widget de One: mañana, tarde y noche.
    static let greetingHours = [5, 12, 20]

    static func entryDates(snapshot: SytueWidgetSnapshot, now: Date, calendar: Calendar) -> [Date] {
        guard let expiry = Self.expiry(snapshot: snapshot, now: now) else { return [] }
        var dates = Set<Date>()
        let updated = snapshot.updatedDate
        for minutes in [15, 30, 45] {
            dates.insert(updated.addingTimeInterval(TimeInterval(minutes * 60)))
        }
        var hour = updated.addingTimeInterval(3600)
        while hour < expiry {
            dates.insert(hour)
            hour = hour.addingTimeInterval(3600)
        }
        var midnight = calendar.startOfDay(for: now)
        while let next = calendar.date(byAdding: .day, value: 1, to: midnight), next < expiry {
            dates.insert(next)
            midnight = next
        }
        if snapshot.product == "calendar" || snapshot.product == "one" {
            for item in snapshot.visualItems {
                if !item.isAllDay && item.startAt > 0 {
                    dates.insert(Date(timeIntervalSince1970: TimeInterval(item.startAt)))
                }
                if item.isAllDay {
                    if let end = allDayEnd(item, calendar: calendar) { dates.insert(end) }
                } else if item.endAt > 0 {
                    dates.insert(Date(timeIntervalSince1970: TimeInterval(item.endAt)))
                } else if item.startAt > 0 {
                    dates.insert(Date(timeIntervalSince1970: TimeInterval(item.startAt + 1)))
                }
            }
        }
        // El saludo de One cambia a las 5, a las 12 y a las 20 (hub.MomentoDelDia).
        if snapshot.product == "one" {
            var day = calendar.startOfDay(for: now)
            while day < expiry {
                for hour in greetingHours {
                    if let cut = calendar.date(bySettingHour: hour, minute: 0, second: 0, of: day) { dates.insert(cut) }
                }
                guard let next = calendar.date(byAdding: .day, value: 1, to: day) else { break }
                day = next
            }
        }
        let future = dates.filter { $0 > now && $0 < expiry }.sorted()
        // Hueco para la primera y para las tres sin datos de la caducidad (blankDates).
        return [now] + future.prefix(maxEntries - 4)
    }

    // Qué línea de tiempo pide WidgetKit (Widgets.swift la traduce).
    enum Plan: Equatable {
        // Las fechas con datos y, al final, la caducidad sin ellos; se vuelve a leer a los
        // `reread` (o en la caducidad, si llega antes).
        case entries([Date], expiry: Date)
        // La lectura falló por la protección de datos (el teléfono bloqueado): no es «no
        // hay datos». Se pinta el marco con el marcador y se vuelve a pedir en 5 min, sin
        // la entrada vacía de 24 h que borraría lo que ya había.
        case protected(retry: Date)
        // Sin datos que enseñar: se vuelve a mirar a los `reread`, por si la app publicó
        // con su recarga sin presupuesto.
        case empty
    }

    static let protectedRetry: TimeInterval = 5 * 60

    // Cada cuánto vuelve WidgetKit a leer el snapshot aunque la app no lo recargue: lo que
    // publicaron la tarea de refresco o el aviso silencioso con la app al fondo llega aunque
    // su reloadAllTimelines se quedara sin presupuesto. Es lo que la app pide a iOS para esa
    // tarea (sesion.CadaRefrescoEnFondo); WidgetKit lo toma como un mínimo.
    static let reread: TimeInterval = 15 * 60

    static func rereadDate(now: Date, expiry: Date? = nil) -> Date {
        let next = now.addingTimeInterval(reread)
        guard let expiry else { return next }
        return min(next, expiry)
    }

    // Las entradas sin datos: ahora y las dos medianoches siguientes. La rejilla del mes se
    // pinta igual sin datos, con el día de hoy señalado; con una sola entrada, si WidgetKit
    // retrasaba la relectura, el widget amanecía señalando el día de ayer.
    static func blankDates(now: Date, calendar: Calendar) -> [Date] {
        let today = calendar.startOfDay(for: now)
        return [now] + [1, 2].compactMap { calendar.date(byAdding: .day, value: $0, to: today) }
    }

    static func plan(for reading: SytueWidgetReading, now: Date, calendar: Calendar) -> Plan {
        switch reading {
        case .visible(let snapshot):
            guard let expiry = Self.expiry(snapshot: snapshot, now: now) else { return .empty }
            return .entries(entryDates(snapshot: snapshot, now: now, calendar: calendar), expiry: expiry)
        case .protected:
            return .protected(retry: now.addingTimeInterval(protectedRetry))
        case .hidden:
            return .empty
        }
    }
}

// El resultado de leer: visible, oculto (no hay, caducado, de otra sesión, bloqueo de la
// suite…) o protegido (el sistema no deja leer el contenedor: dispositivo bloqueado).
enum SytueWidgetReading {
    case visible(SytueWidgetSnapshot)
    case hidden
    case protected

    var snapshot: SytueWidgetSnapshot? {
        if case .visible(let snapshot) = self { return snapshot }
        return nil
    }

    var isProtected: Bool {
        if case .protected = self { return true }
        return false
    }
}

enum SytueWidgetSnapshots {
    private static let requiredFields: Set<String> = [
        "version", "product", "generation", "updated_at", "expires_at", "active", "counters",
    ]
    private static let allowedFields: Set<String> = requiredFields.union(["items", "calendar", "calendar_next", "app_only"])
    private static let itemAllowedFields: Set<String> = [
        "title", "subtitle", "badge", "color", "start_at", "end_at", "all_day", "unread", "done", "route",
        "ref", "action",
    ]
    private static let calendarRequiredFields: Set<String> = ["year", "month"]
    private static let calendarAllowedFields: Set<String> = ["year", "month", "busy_days", "day_colors"]

    private static func validObjectStructure(_ object: [String: Any]) -> Bool {
        let keys = Set(object.keys)
        guard requiredFields.isSubset(of: keys), keys.isSubset(of: allowedFields),
              !object.values.contains(where: { $0 is NSNull }),
              let rows = object["counters"] as? [[String: Any]],
              rows.allSatisfy({ Set($0.keys) == ["kind", "value"] }) else { return false }
        if let rawItems = object["items"] {
            guard let itemRows = rawItems as? [[String: Any]] else { return false }
            for row in itemRows {
                let rowKeys = Set(row.keys)
                guard rowKeys.contains("title"), rowKeys.isSubset(of: itemAllowedFields),
                      !row.values.contains(where: { $0 is NSNull }) else { return false }
            }
        }
        for rawCal in [object["calendar"], object["calendar_next"]].compactMap({ $0 }) {
            guard let calObj = rawCal as? [String: Any] else { return false }
            let calKeys = Set(calObj.keys)
            guard calendarRequiredFields.isSubset(of: calKeys),
                  calKeys.isSubset(of: calendarAllowedFields),
                  !calObj.values.contains(where: { $0 is NSNull }) else { return false }
            if let colors = calObj["day_colors"], !(colors is [String: String]) {
                return false
            }
        }
        return true
    }

    // El fichero del snapshot, la regla de widgets.FicheroSnapshot (Go): el producto
    // principal del binario en `<bundle>.json`; una sección de un conjunto (Sytue One lleva
    // Docus, Notes…) en `<bundle>.<sección>.json`, con la clave del esquema de su producto.
    // nil si no sigue la regla: un nombre de fichero no se compone con lo que llegue.
    static func fileName(bundle: String, section: String = "") -> String? {
        guard bundle.range(of: #"^eu\.sytue\.[a-z][a-z0-9]*$"#, options: .regularExpression) != nil else { return nil }
        if section.isEmpty { return bundle + ".json" }
        guard section.range(of: #"^[a-z]+$"#, options: .regularExpression) != nil else { return nil }
        return bundle + "." + section + ".json"
    }

    // All paths are derived from signed bundle metadata. JSON cannot name a
    // file, account, server or URL. The extension never opens the Keychain.
    static func load(directory: URL, bundle: String, product: String, section: String = "", now: Int64) -> SytueWidgetSnapshot? {
        reading(directory: directory, bundle: bundle, product: product, section: section, now: now).snapshot
    }

    static func reading(directory: URL, bundle: String, product: String, section: String = "", now: Int64) -> SytueWidgetReading {
        guard let name = fileName(bundle: bundle, section: section) else { return .hidden }
        do {
            let before = try entorno(directory)
            guard before.permite else { return .hidden }
            let data = try read(directory.appendingPathComponent("widgets").appendingPathComponent(name), limit: 16 << 10)
            guard let object = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
                  validObjectStructure(object),
                  let snapshot = try? JSONDecoder().decode(SytueWidgetSnapshot.self, from: data),
                  snapshot.isVisible(product: product, entorno: before, now: now),
                  try entorno(directory) == before else { return .hidden }
            return .visible(snapshot)
        } catch let error where isProtected(error) {
            return .protected
        } catch {
            return .hidden
        }
    }

    // Formato 3: la época y su confirmación de `sesion.epoca`, la `sesion.marca`, el
    // bloqueo de `ajustes.json` y si queda algún `*.cerrada` (un cierre de sesión). Sin
    // cuenta (ADR 0116), `equipo.epoca` y nada más; una que no tiene su forma («?») no es la
    // de nada publicado, y no se enseña nada.
    static func entorno(_ directory: URL) throws -> SytueWidgetEntorno {
        if let equipo = try deviceEpoch(directory) {
            return SytueWidgetEntorno(epoca: "", confirmada: "", marca: "", cerrada: false, bloqueo: false, equipo: equipo)
        }
        let marker = try read(directory.appendingPathComponent("sesion.marca"), limit: 1024)
        let epoch = try read(directory.appendingPathComponent("sesion.epoca"), limit: 1024)
        let lines = (String(data: epoch, encoding: .utf8) ?? "").components(separatedBy: "\n")
        let marca = String(data: marker, encoding: .utf8) ?? ""
        guard lines.count == 5, lines[0].utf8.count == 32, lines[4].isEmpty else {
            return SytueWidgetEntorno(epoca: "", confirmada: "", marca: marca, cerrada: true, bloqueo: true)
        }
        return SytueWidgetEntorno(epoca: lines[0], confirmada: lines[3], marca: marca,
                                  cerrada: closed(directory), bloqueo: try !unlocked(directory))
    }

    // nil si no hay fichero: el equipo trabaja con cuenta.
    private static func deviceEpoch(_ directory: URL) throws -> String? {
        let data: Data
        do {
            data = try read(directory.appendingPathComponent("equipo.epoca"), limit: 64)
        } catch let error as CocoaError where error.code == .fileReadNoSuchFile || error.code == .fileNoSuchFile {
            return nil
        }
        let text = String(data: data, encoding: .utf8) ?? ""
        guard text.range(of: "\\A[0-9a-f]{32}\\n\\z", options: .regularExpression) != nil else { return "?" }
        return String(text.dropLast())
    }

    // Listar no depende de la protección de datos; si no se puede, como si hubiera cierre.
    private static func closed(_ directory: URL) -> Bool {
        guard let names = try? FileManager.default.contentsOfDirectory(atPath: directory.path) else { return true }
        return names.contains { $0.hasSuffix(".cerrada") }
    }

    // NSFileProtectionComplete con el dispositivo bloqueado: el fichero existe pero no se
    // puede abrir. Distinto de «no existe», que es no tener datos.
    // Foundation no siempre lo envuelve igual: CocoaError 257, el POSIX pelado o un
    // NSCocoaErrorDomain con el POSIX como error subyacente.
    static func isProtected(_ error: Error) -> Bool {
        if let cocoa = error as? CocoaError, cocoa.code == .fileReadNoPermission { return true }
        let ns = error as NSError
        if ns.domain == NSCocoaErrorDomain && ns.code == CocoaError.fileReadNoPermission.rawValue { return true }
        if ns.domain == NSPOSIXErrorDomain && (ns.code == 1 || ns.code == 13) { return true } // EPERM, EACCES
        if let underlying = ns.userInfo[NSUnderlyingErrorKey] as? Error { return isProtected(underlying) }
        return false
    }

    private static func unlocked(_ directory: URL) throws -> Bool {
        let url = directory.appendingPathComponent("ajustes.json")
        struct Preferences: Decodable { let bloqueo: Bool? }
        let data: Data
        do {
            data = try read(url, limit: 16 << 10)
        } catch let error as CocoaError where error.code == .fileReadNoSuchFile || error.code == .fileNoSuchFile {
            // A fresh profile may not have changed any preference yet.
            return true
        }
        // Malformed settings stay private; a protected read propagates as protected.
        guard let preferences = try? JSONDecoder().decode(Preferences.self, from: data) else { return false }
        return preferences.bloqueo != true
    }

    private enum ReadError: Error { case oversized }

    static func read(_ url: URL, limit: Int) throws -> Data {
        let handle = try FileHandle(forReadingFrom: url)
        defer { try? handle.close() }
        guard let data = try handle.read(upToCount: limit + 1), data.count <= limit else { throw ReadError.oversized }
        return data
    }
}

// MARK: - Lo que se pide desde el widget (ADR 0096)

// La cola `widgets/acciones/<snapshot>.json`: el widget APUNTA la acción (completar una
// tarea) y la app la hace con su sesión (widgets.tomarAcciones en Go). La extensión sigue
// sin red, sin Keychain y sin sesión. Los mismos bytes que Java (testdata/cola.json).
enum SytueWidgetQueue {
    static let version = 1
    static let maxActions = 16
    static let actions: Set<String> = ["complete"]
    private static let maxBytes = 4 << 10

    struct Action: Codable, Equatable {
        let ref: String
        let action: String
        let at: Int64
    }

    private struct Queue: Codable {
        let version: Int
        let generation: String
        let actions: [Action]
    }

    // refPattern de Go: un identificador opaco, nunca una URL ni una ruta.
    static func isValid(ref: String, action: String) -> Bool {
        actions.contains(action)
            && ref.range(of: #"^[A-Za-z0-9][A-Za-z0-9._:-]{0,79}\z"#, options: .regularExpression) != nil
    }

    static func url(directory: URL, bundle: String, section: String = "") -> URL? {
        guard let name = SytueWidgetSnapshots.fileName(bundle: bundle, section: section) else { return nil }
        return directory.appendingPathComponent("widgets/acciones").appendingPathComponent(name)
    }

    // Lo ya pedido en esta época; vacío si no hay cola, es de otra o no se entiende.
    static func queued(directory: URL, bundle: String, section: String = "", generation: String) -> [Action] {
        guard let url = url(directory: directory, bundle: bundle, section: section),
              let data = try? SytueWidgetSnapshots.read(url, limit: maxBytes),
              let queue = try? JSONDecoder().decode(Queue.self, from: data),
              queue.version == version, queue.generation == generation else { return [] }
        return queue.actions.prefix(maxActions).filter { isValid(ref: $0.ref, action: $0.action) }
    }

    // La cola con `new` al final, sin repetir ref y como mucho maxActions.
    static func adding(_ previous: [Action], _ new: Action) -> [Action] {
        guard previous.count < maxActions, !previous.contains(where: { $0.ref == new.ref }) else { return previous }
        return previous + [new]
    }

    // A mano y no con JSONEncoder, que no promete el orden de las claves. Nada que escapar:
    // el ref y la acción ya han pasado por isValid y la época son 32 cifras hexadecimales.
    static func encode(generation: String, actions: [Action]) -> Data {
        let rows = actions.map { #"{"ref":"\#($0.ref)","action":"\#($0.action)","at":\#($0.at)}"# }
        return Data(#"{"version":\#(version),"generation":"\#(generation)","actions":[\#(rows.joined(separator: ","))]}"#.utf8)
    }

    // Pulsar la casilla: solo si el snapshot que se ve la ofrece. Devuelve si quedó apuntada.
    @discardableResult
    static func enqueue(directory: URL, bundle: String, product: String, section: String = "",
                        ref: String, action: String, now: Int64) -> Bool {
        guard let snapshot = SytueWidgetSnapshots.load(directory: directory, bundle: bundle, product: product,
                                                       section: section, now: now),
              snapshot.visualItems.contains(where: { $0.refText == ref && $0.actionText == action && !$0.isDone }),
              isValid(ref: ref, action: action),
              let url = url(directory: directory, bundle: bundle, section: section) else { return false }
        let previous = queued(directory: directory, bundle: bundle, section: section, generation: snapshot.generation)
        let actions = adding(previous, Action(ref: ref, action: action, at: now))
        return (try? SytueWidgetFiles.write(encode(generation: snapshot.generation, actions: actions), to: url)) != nil
    }
}

enum SytueWidgetFiles {
    // Entero o nada, y con la protección de los snapshots: con el teléfono bloqueado no se
    // escribe ni se lee.
    static func write(_ data: Data, to url: URL) throws {
        try FileManager.default.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
        #if os(iOS)
        try data.write(to: url, options: [.atomic, .completeFileProtection])
        #else
        try data.write(to: url, options: .atomic)
        #endif
    }
}

// MARK: - El lienzo diseñado con Fyne (ADR 0096)

// La app pinta su widget con Fyne (apps/fyne/lienzo) para cada superficie que se le pide y
// deja en `widgets/lienzos/<snapshot>/` las imágenes y un manifiesto con sus zonas. Vale
// solo si es de ESTE snapshot, antes de `valid_until`, con la huella de cada imagen y con
// zonas que piden algo que el widget ya ofrece. Si no, el widget se pinta en nativo.
struct SytueWidgetCanvasZone: Decodable, Equatable {
    let x: Double
    let y: Double
    let w: Double
    let h: Double
    let kind: String
    var route: String? = nil
    var ref: String? = nil
    var action: String? = nil
    var label: String? = nil

    var labelText: String { label ?? "" }
}

struct SytueWidgetCanvasRender: Decodable {
    let family: String
    let width: Double
    let height: Double
    let scale: Double
    let variant: String
    let sha256: String
    let zones: [SytueWidgetCanvasZone]?
}

struct SytueWidgetCanvas {
    struct Picture {
        let render: SytueWidgetCanvasRender
        let png: Data
    }

    let light: Picture
    let dark: Picture
    let validUntil: Date
}

enum SytueWidgetCanvases {
    static let version = 1
    static let maxZones = 24
    static let maxImageBytes = 2 << 20
    static let maxSurfaces = 8

    private struct Manifest: Decodable {
        let version: Int
        let product: String
        let generation: String
        let updated_at: Int64
        let valid_until: Int64
        let renders: [SytueWidgetCanvasRender]
    }

    struct Surface: Codable, Equatable {
        let family: String
        let width: Double
        let height: Double
        let scale: Double
    }

    private struct Surfaces: Codable {
        let version: Int
        let surfaces: [Surface]
    }

    static func folder(directory: URL, bundle: String, section: String = "") -> URL? {
        guard let name = SytueWidgetSnapshots.fileName(bundle: bundle, section: section) else { return nil }
        return directory.appendingPathComponent("widgets/lienzos").appendingPathComponent(String(name.dropLast(5)))
    }

    // zonaValida de Go: dentro de la imagen y pidiendo solo lo que el widget ofrece —la ruta
    // de una de sus filas, la acción de uno de sus elementos o una acción rápida declarada—.
    static func isValid(_ zone: SytueWidgetCanvasZone, width: Double, height: Double,
                        items: [SytueWidgetItem], declared: Set<String>) -> Bool {
        guard zone.x >= 0, zone.y >= 0, zone.w > 0, zone.h > 0,
              zone.x + zone.w <= width + 0.5, zone.y + zone.h <= height + 0.5,
              zone.labelText.utf8.count <= 120, !zone.labelText.lowercased().contains("enc:v1:") else { return false }
        switch (zone.kind, zone.route, zone.ref, zone.action) {
        case ("open", nil, nil, nil): return true
        case ("route", let route?, nil, nil): return route != "open" && declared.contains(route)
        case ("item", let route?, nil, nil): return !route.isEmpty && items.contains { $0.routeText == route }
        case ("action", nil, let ref?, let action?):
            return !ref.isEmpty && items.contains { $0.refText == ref && $0.actionText == action }
        default: return false
        }
    }

    // El lienzo de `family` para este snapshot, claro y oscuro, o nada.
    static func load(directory: URL, bundle: String, section: String = "", snapshot: SytueWidgetSnapshot,
                     family: String, declared: Set<String>, now: Int64) -> SytueWidgetCanvas? {
        guard let folder = folder(directory: directory, bundle: bundle, section: section),
              let data = try? SytueWidgetSnapshots.read(folder.appendingPathComponent("manifiesto.json"), limit: 32 << 10),
              let manifest = try? JSONDecoder().decode(Manifest.self, from: data),
              manifest.version == version, manifest.product == snapshot.product,
              manifest.generation == snapshot.generation, manifest.updated_at == snapshot.updated_at,
              now < manifest.valid_until else { return nil }
        func picture(_ variant: String) -> SytueWidgetCanvas.Picture? {
            guard let render = manifest.renders.first(where: { $0.family == family && $0.variant == variant }),
                  render.width >= 20, render.height >= 20, (render.zones ?? []).count <= maxZones,
                  (render.zones ?? []).allSatisfy({ isValid($0, width: render.width, height: render.height,
                                                            items: snapshot.visualItems, declared: declared) }),
                  let png = try? SytueWidgetSnapshots.read(folder.appendingPathComponent(family + "." + variant + ".png"),
                                                           limit: maxImageBytes),
                  SHA256.hash(data: png).map({ String(format: "%02x", $0) }).joined() == render.sha256 else { return nil }
            return SytueWidgetCanvas.Picture(render: render, png: png)
        }
        guard let light = picture("light"), let dark = picture("dark") else { return nil }
        return SytueWidgetCanvas(light: light, dark: dark,
                                 validUntil: Date(timeIntervalSince1970: TimeInterval(manifest.valid_until)))
    }

    // Dice a la app cuánto mide de verdad esta familia, para que la pinte a su tamaño. Solo
    // escribe si ha cambiado: se llama en cada línea de tiempo.
    static func request(_ surface: Surface, directory: URL, bundle: String, section: String = "") {
        guard surface.width >= 20, surface.height >= 20,
              let url = folder(directory: directory, bundle: bundle, section: section)?
                .appendingPathComponent("superficies.json") else { return }
        let previous = (try? SytueWidgetSnapshots.read(url, limit: 4 << 10))
            .flatMap { try? JSONDecoder().decode(Surfaces.self, from: $0) }?.surfaces ?? []
        guard !previous.contains(surface) else { return }
        let surfaces = Array((previous.filter { $0.family != surface.family } + [surface]).suffix(maxSurfaces))
        guard let data = try? JSONEncoder().encode(Surfaces(version: version, surfaces: surfaces)) else { return }
        try? SytueWidgetFiles.write(data, to: url)
    }
}
