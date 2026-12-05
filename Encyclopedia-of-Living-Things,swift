import Foundation

struct Creature: Identifiable, Codable {
    let id: String
    var name: String
    var scientificName: String
    var category: String
    var habitat: String
    var lengthCm: Double
    var dangerLevel: Int
    var imageSource: String
    var tags: [String]
    var summary: String

    func display() {
        let stars = String(repeating: "★", count: dangerLevel) + String(repeating: "☆", count: 5 - dangerLevel)
        let imgText = imageSource.isEmpty ? "未設定" : imageSource
        print("[\(id)] \(name) (\(scientificName))")
        print("  種類: \(category) | 生息域: \(habitat) | 体長: \(lengthCm)cm | 危険度: \(stars)")
        print("  写真: \(imgText)")
        if !tags.isEmpty {
            print("  タグ: \(tags.map { "#\($0)" }.joined(separator: " "))")
        }
        print("  特徴: \(summary)")
        print(String(repeating "-", count: 58))
    }
}

final class BioEncyclopedia {
    private(set) var categories: [String] = ["魚類", "猛禽類", "古代生物", "哺乳類", "節足動物"]
    private(set) var entries: [Creature] = [
        Creature(
            id: "FISH-01", name: "マゴチ", scientificName: "Platycephalus sp.",
            category: "魚類", habitat: "沿岸砂泥底", lengthCm: 60.0, dangerLevel: 2,
            imageSource: "https://upload.wikimedia.org/wikipedia/commons/thumb/4/45/Platycephalus_indicus_01.jpg/640px-Platycephalus_indicus_01.jpg",
            tags: ["底生魚", "待ち伏せ"],
            summary: "砂地に潜み、接近する小魚や甲殻類を瞬時に捕らえる。"
        ),
        Creature(
            id: "BIRD-01", name: "ハヤブサ", scientificName: "Falco peregrinus",
            category: "猛禽類", habitat: "断崖・高層建築", lengthCm: 45.0, dangerLevel: 3,
            imageSource: "https://upload.wikimedia.org/wikipedia/commons/thumb/9/9a/Falco_peregrinus_good_-_Christopher_Watson.jpg/640px-Falco_peregrinus_good_-_Christopher_Watson.jpg",
            tags: ["急降下", "高速"],
            summary: "急降下時に時速300km超に達するスピードを誇る。"
        ),
        Creature(
            id: "ANC-01", name: "ティラノサウルス", scientificName: "Tyrannosaurus rex",
            category: "古代生物", habitat: "白亜紀後期・北米", lengthCm: 1200.0, dangerLevel: 5,
            imageSource: "https://upload.wikimedia.org/wikipedia/commons/thumb/9/94/Tyrannosaurus_Rex_Holotype.jpg/640px-Tyrannosaurus_Rex_Holotype.jpg",
            tags: ["獣脚類", "恐竜"],
            summary: "強大な咬合力を持つ白亜紀後期の大型肉食恐竜。"
        )
    ]

    func index(of id: String) -> Int? {
        entries.firstIndex(where: { $0.id == id })
    }

    func updateCreature(
        id: String,
        name: String? = nil,
        scientificName: String? = nil,
        category: String? = nil,
        habitat: String? = nil,
        lengthCm: Double? = nil,
        dangerLevel: Int? = nil,
        imageSource: String? = nil,
        summary: String? = nil,
        appendSummary: String? = nil,
        addTag: String? = nil
    ) -> Bool {
        guard let idx = index(of: id) else { return false }

        if let v = name, !v.isEmpty { entries[idx].name = v }
        if let v = scientificName, !v.isEmpty { entries[idx].scientificName = v }
        if let v = category, !v.isEmpty {
            entries[idx].category = v
            if !categories.contains(v) { categories.append(v) }
        }
        if let v = habitat, !v.isEmpty { entries[idx].habitat = v }
        if let v = lengthCm, v > 0 { entries[idx].lengthCm = v }
        if let v = dangerLevel, (1...5).contains(v) { entries[idx].dangerLevel = v }
        if let v = imageSource, !v.isEmpty { entries[idx].imageSource = v }
        if let v = summary, !v.isEmpty { entries[idx].summary = v }
        if let v = appendSummary, !v.isEmpty {
            entries[idx].summary = (entries[idx].summary + " " + v).trimmingCharacters(in: .whitespaces)
        }
        if let t = addTag, !t.isEmpty, !entries[idx].tags.contains(t) {
            entries[idx].tags.append(t)
        }
        return true
    }
}

let db = BioEncyclopedia()
print("=== 生物図鑑 システム (Swift 既存データ追記・編集対応) ===")
print("コマンド: all / edit <ID> / append-desc <ID> <追記> / add-tag <ID> <タグ> / set-img <ID> <URL/パス> / exit")

while true {
    print("\n入力> ", terminator: "")
    guard let raw = readLine() else { break }
    let line = raw.trimmingCharacters(in: .whitespacesAndNewlines)
    if line == "exit" { break }

    if line == "all" {
        db.entries.forEach { $0.display() }
    } else if line.hasPrefix("edit ") {
        let id = String(line.dropFirst("edit ".count)).trimmingCharacters(in: .whitespaces)
        guard let idx = db.index(of: id) else {
            print("ID '\(id)' は見つかりません。")
            continue
        }
        let current = db.entries[idx]
        print("--- [\(current.id)] \(current.name) の編集（空Enterで現状維持） ---")

        print("和名 [\(current.name)]: ", terminator: ""); let name = readLine()?.trimmingCharacters(in: .whitespaces)
        print("学名 [\(current.scientificName)]: ", terminator: ""); let sci = readLine()?.trimmingCharacters(in: .whitespaces)
        print("種類 [\(current.category)]: ", terminator: ""); let cat = readLine()?.trimmingCharacters(in: .whitespaces)
        print("生息地 [\(current.habitat)]: ", terminator: ""); let hab = readLine()?.trimmingCharacters(in: .whitespaces)
        print("体長cm [\(current.lengthCm)]: ", terminator: ""); let len = Double(readLine() ?? "")
        print("危険度1-5 [\(current.dangerLevel)]: ", terminator: ""); let dng = Int(readLine() ?? "")
        print("写真URL/パス [\(current.imageSource)]: ", terminator: ""); let img = readLine()?.trimmingCharacters(in: .whitespaces)
        print("特徴への追記（任意）: ", terminator: ""); let addDesc = readLine()?.trimmingCharacters(in: .whitespaces)
        print("追加タグ（任意）: ", terminator: ""); let tag = readLine()?.trimmingCharacters(in: .whitespaces)

        _ = db.updateCreature(
            id: id, name: name, scientificName: sci, category: cat,
            habitat: hab, lengthCm: len, dangerLevel: dng,
            imageSource: img, appendSummary: addDesc, addTag: tag
        )
        print("[\(id)] を更新しました。")
    } else if line.hasPrefix("append-desc ") {
        let parts = line.dropFirst("append-desc ".count).split(separator: " ", maxSplits: 1).map(String.init)
        if parts.count == 2, db.updateCreature(id: parts[0], appendSummary: parts[1]) {
            print("[\(parts[0])] の特徴に追記しました。")
        } else {
            print("書式: append-desc <ID> <追記内容>")
        }
    } else if line.hasPrefix("add-tag ") {
        let parts = line.dropFirst("add-tag ".count).split(separator: " ", maxSplits: 1).map(String.init)
        if parts.count == 2, db.updateCreature(id: parts[0], addTag: parts[1]) {
            print("[\(parts[0])] にタグを追加しました。")
        } else {
            print("書式: add-tag <ID> <タグ名>")
        }
    } else if line.hasPrefix("set-img ") {
        let parts = line.dropFirst("set-img ".count).split(separator: " ", maxSplits: 1).map(String.init)
        if parts.count == 2, db.updateCreature(id: parts[0], imageSource: parts[1]) {
            print("[\(parts[0])] の写真を更新しました。")
        } else {
            print("書式: set-img <ID> <URLまたはパス>")
        }
    }
}
