package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Creature struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Scientific  string   `json:"scientific"`
	Category    string   `json:"category"`
	Habitat     string   `json:"habitat"`
	LengthCm    float64  `json:"length_cm"`
	DangerLevel int      `json:"danger_level"`
	Image       string   `json:"image"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
}

type EncyclopediaState struct {
	Categories []string   `json:"categories"`
	Creatures  []Creature `json:"creatures"`
}

var state = EncyclopediaState{
	Categories: []string{"魚類", "猛禽類", "古代生物", "哺乳類", "節足動物"},
	Creatures: []Creature{
		{
			ID: "FISH-01", Name: "マゴチ", Scientific: "Platycephalus sp.",
			Category: "魚類", Habitat: "沿岸の砂泥底", LengthCm: 60, DangerLevel: 2,
			Image:       "https://upload.wikimedia.org/wikipedia/commons/thumb/4/45/Platycephalus_indicus_01.jpg/640px-Platycephalus_indicus_01.jpg",
			Tags:        []string{"底生魚", "待ち伏せ"},
			Description: "扁平な頭部を持ち、砂地に潜んで小魚や甲殻類を捕食する。",
		},
		{
			ID: "BIRD-01", Name: "ハヤブサ", Scientific: "Falco peregrinus",
			Category: "猛禽類", Habitat: "断崖・高層建築", LengthCm: 45, DangerLevel: 3,
			Image:       "https://upload.wikimedia.org/wikipedia/commons/thumb/9/9a/Falco_peregrinus_good_-_Christopher_Watson.jpg/640px-Falco_peregrinus_good_-_Christopher_Watson.jpg",
			Tags:        []string{"急降下", "高速"},
			Description: "急降下時の最高速度は時速300km以上に達する。",
		},
		{
			ID: "ANC-01", Name: "ティラノサウルス", Scientific: "Tyrannosaurus rex",
			Category: "古代生物", Habitat: "白亜紀後期の北米大陸", LengthCm: 1200, DangerLevel: 5,
			Image:       "https://upload.wikimedia.org/wikipedia/commons/thumb/9/94/Tyrannosaurus_Rex_Holotype.jpg/640px-Tyrannosaurus_Rex_Holotype.jpg",
			Tags:        []string{"獣脚類", "恐竜"},
			Description: "強靭な顎と歯を持つ白亜紀後期の大型肉食恐竜。",
		},
	},
}

func findCreatureIndex(id string) int {
	for i, c := range state.Creatures {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func resolveImageURL(img string, index int) string {
	trimmed := strings.TrimSpace(img)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "data:image/") {
		return trimmed
	}
	return fmt.Sprintf("/local-image/%d", index)
}

const galleryHTML = `<!DOCTYPE html>
<html lang="ja">
<head>
<meta charset="UTF-8">
<title>生物図鑑 写真ギャラリー (Go Server)</title>
<style>
  body { font-family: sans-serif; background: #0f172a; color: #f1f5f9; padding: 20px; margin: 0; }
  .wrap { max-width: 1080px; margin: 0 auto; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 16px; }
  .card { background: #1e293b; border: 1px solid #334155; border-radius: 10px; overflow: hidden; }
  .thumb { width: 100%; height: 190px; object-fit: cover; background: #020617; display: block; }
  .no-img { height: 190px; display: flex; align-items: center; justify-content: center; color: #64748b; background: #020617; }
  .body { padding: 14px; }
  .badge { background: #0284c7; padding: 2px 8px; border-radius: 999px; font-size: 0.75rem; }
  .tag { display: inline-block; background: #0f172a; border: 1px solid #334155; padding: 1px 6px; border-radius: 4px; font-size: 0.75rem; margin-right: 4px; }
</style>
</head>
<body>
<div class="wrap">
  <h1>生物図鑑 写真ギャラリー (Go Webサーバー)</h1>
  <div class="grid">
    {{range .}}
    <div class="card">
      {{if .ResolvedImg}}
        <img class="thumb" src="{{.ResolvedImg}}" alt="{{.Creature.Name}}">
      {{else}}
        <div class="no-img">NO IMAGE</div>
      {{end}}
      <div class="body">
        <span class="badge">{{.Creature.Category}}</span>
        <h3>{{.Creature.Name}} <small style="color:#94a3b8;">({{.Creature.Scientific}})</small></h3>
        <p style="font-size:0.88rem; color:#cbd5e1;">生息地: {{.Creature.Habitat}} / 全長: {{.Creature.LengthCm}}cm</p>
        <p style="font-size:0.86rem;">{{.Creature.Description}}</p>
        <div>{{range .Creature.Tags}}<span class="tag">#{{.}}</span>{{end}}</div>
      </div>
    </div>
    {{end}}
  </div>
</div>
</body>
</html>`

func startWebServer() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		type viewItem struct {
			Creature    Creature
			ResolvedImg string
		}
		var items []viewItem
		for i, c := range state.Creatures {
			items = append(items, viewItem{
				Creature:    c,
				ResolvedImg: resolveImageURL(c.Image, i),
			})
		}
		tmpl := template.Must(template.New("gallery").Parse(galleryHTML))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl.Execute(w, items)
	})

	http.HandleFunc("/local-image/", func(w http.ResponseWriter, r *http.Request) {
		idxStr := strings.TrimPrefix(r.URL.Path, "/local-image/")
		idx, err := strconv.Atoi(idxStr)
		if err != nil || idx < 0 || idx >= len(state.Creatures) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Clean(state.Creatures[idx].Image))
	})

	fmt.Println("写真付き図鑑サーバー起動: http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}

func promptLine(scanner *bufio.Scanner, label string) string {
	fmt.Print(label)
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func main() {
	serverMode := flag.Bool("server", false, "写真付きWebギャラリーとして起動")
	flag.Parse()

	if *serverMode {
		startWebServer()
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("=== 生物図鑑 CLI (新規登録 & 既存データ追記・編集対応) ===")
	fmt.Println("コマンド:")
	fmt.Println("  list                                : 一覧表示")
	fmt.Println("  add                                 : 新規生物を登録")
	fmt.Println("  edit <ID>                           : 既存生物の項目を部分編集（Enterで維持）")
	fmt.Println("  append-desc <ID> <追記内容>         : 既存生物の解説に文章を追記")
	fmt.Println("  add-tag <ID> <タグ名>               : 既存生物にタグを追加")
	fmt.Println("  set-img <ID> <URLまたは画像パス>    : 既存生物の写真を追加・更新")
	fmt.Println("  del <ID>                            : 削除")
	fmt.Println("  serve                               : 写真付きWebギャラリー起動")
	fmt.Println("  exit                                : 終了")

	for {
		fmt.Print("\nコマンド> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "exit" {
			break
		}

		switch {
		case line == "list":
			for _, c := range state.Creatures {
				imgState := "なし"
				if strings.TrimSpace(c.Image) != "" {
					imgState = "設定済"
				}
				fmt.Printf("[%s] %s (%s) | 全長: %.1fcm | 写真: %s | タグ: %v\n",
					c.ID, c.Name, c.Category, c.LengthCm, imgState, c.Tags)
				fmt.Printf("  解説: %s\n", c.Description)
			}

		case line == "add":
			id := promptLine(scanner, "  ID: ")
			name := promptLine(scanner, "  和名: ")
			sci := promptLine(scanner, "  学名: ")
			cat := promptLine(scanner, "  種類: ")
			hab := promptLine(scanner, "  生息地: ")
			lenVal, _ := strconv.ParseFloat(promptLine(scanner, "  全長(cm): "), 64)
			dngVal, _ := strconv.Atoi(promptLine(scanner, "  危険度(1-5): "))
			img := promptLine(scanner, "  写真URL または ローカルパス: ")
			desc := promptLine(scanner, "  解説: ")

			if id == "" || name == "" || lenVal <= 0 || findCreatureIndex(id) != -1 {
				fmt.Println("エラー: ID重複または必須項目不足です。")
				continue
			}
			if dngVal < 1 || dngVal > 5 {
				dngVal = 1
			}
			state.Creatures = append(state.Creatures, Creature{
				ID: id, Name: name, Scientific: sci, Category: cat,
				Habitat: hab, LengthCm: lenVal, DangerLevel: dngVal, Image: img, Description: desc,
			})
			fmt.Printf("[%s] %s を登録しました。\n", id, name)

		case strings.HasPrefix(line, "edit "):
			id := strings.TrimSpace(strings.TrimPrefix(line, "edit "))
			idx := findCreatureIndex(id)
			if idx == -1 {
				fmt.Printf("ID '%s' は見つかりません。\n", id)
				continue
			}
			c := &state.Creatures[idx]
			fmt.Printf("--- [%s] %s の編集（空Enterで現在値を維持） ---\n", c.ID, c.Name)

			if v := promptLine(scanner, fmt.Sprintf("  和名 [%s]: ", c.Name)); v != "" {
				c.Name = v
			}
			if v := promptLine(scanner, fmt.Sprintf("  学名 [%s]: ", c.Scientific)); v != "" {
				c.Scientific = v
			}
			if v := promptLine(scanner, fmt.Sprintf("  種類 [%s]: ", c.Category)); v != "" {
				c.Category = v
			}
			if v := promptLine(scanner, fmt.Sprintf("  生息地 [%s]: ", c.Habitat)); v != "" {
				c.Habitat = v
			}
			if v := promptLine(scanner, fmt.Sprintf("  全長cm [%.1f]: ", c.LengthCm)); v != "" {
				if parsed, err := strconv.ParseFloat(v, 64); err == nil && parsed > 0 {
					c.LengthCm = parsed
				}
			}
			if v := promptLine(scanner, fmt.Sprintf("  危険度1-5 [%d]: ", c.DangerLevel)); v != "" {
				if parsed, err := strconv.Atoi(v); err == nil && parsed >= 1 && parsed <= 5 {
					c.DangerLevel = parsed
				}
			}
			if v := promptLine(scanner, fmt.Sprintf("  写真URL/パス [%s]: ", c.Image)); v != "" {
				c.Image = v
			}
			if v := promptLine(scanner, fmt.Sprintf("  解説上書き [%s]: ", c.Description)); v != "" {
				c.Description = v
			}
			if v := promptLine(scanner, "  解説に追記する文章（任意）: "); v != "" {
				c.Description = strings.TrimSpace(c.Description + " " + v)
			}
			fmt.Printf("[%s] %s を更新しました。\n", c.ID, c.Name)

		case strings.HasPrefix(line, "append-desc "):
			parts := strings.SplitN(strings.TrimPrefix(line, "append-desc "), " ", 2)
			if len(parts) < 2 {
				fmt.Println("書式: append-desc <ID> <追記内容>")
				continue
			}
			idx := findCreatureIndex(parts[0])
			if idx == -1 {
				fmt.Printf("ID '%s' が見つかりません。\n", parts[0])
				continue
			}
			addition := strings.TrimSpace(parts[1])
			state.Creatures[idx].Description = strings.TrimSpace(state.Creatures[idx].Description + " " + addition)
			fmt.Printf("[%s] の解説に追記しました。\n", parts[0])

		case strings.HasPrefix(line, "add-tag "):
			parts := strings.SplitN(strings.TrimPrefix(line, "add-tag "), " ", 2)
			if len(parts) < 2 {
				fmt.Println("書式: add-tag <ID> <タグ名>")
				continue
			}
			idx := findCreatureIndex(parts[0])
			if idx == -1 {
				fmt.Printf("ID '%s' が見つかりません。\n", parts[0])
				continue
			}
			tag := strings.TrimSpace(parts[1])
			state.Creatures[idx].Tags = append(state.Creatures[idx].Tags, tag)
			fmt.Printf("[%s] にタグ '#%s' を追加しました。\n", parts[0], tag)

		case strings.HasPrefix(line, "set-img "):
			parts := strings.SplitN(strings.TrimPrefix(line, "set-img "), " ", 2)
			if len(parts) < 2 {
				fmt.Println("書式: set-img <ID> <URLまたは画像パス>")
				continue
			}
			idx := findCreatureIndex(parts[0])
			if idx == -1 {
				fmt.Printf("ID '%s' が見つかりません。\n", parts[0])
				continue
			}
			state.Creatures[idx].Image = strings.TrimSpace(parts[1])
			fmt.Printf("[%s] の写真を更新しました。\n", parts[0])

		case strings.HasPrefix(line, "del "):
			id := strings.TrimSpace(strings.TrimPrefix(line, "del "))
			idx := findCreatureIndex(id)
			if idx != -1 {
				state.Creatures = append(state.Creatures[:idx], state.Creatures[idx+1:]...)
				fmt.Printf("ID '%s' を削除しました。\n", id)
			}

		case line == "serve":
			startWebServer()
			return
		}
	}
}
