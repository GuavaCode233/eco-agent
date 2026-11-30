# 🖥️ Eco-Agent：Eco-Sensing 桌面能耗監測代理程式

![Go](https://img.shields.io/badge/Go-%2300ADD8.svg?style=flat&logo=go&logoColor=white)
![Windows](https://img.shields.io/badge/Windows-0078D6?style=flat&logo=windows&logoColor=white)
![macOS](https://img.shields.io/badge/macOS-000000?style=flat&logo=apple&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-07405E?style=flat&logo=sqlite&logoColor=white)
![Status](https://img.shields.io/badge/Status-Active_Development-brightgreen)

> **無人值守的背景常駐程式：並行採集電腦使用、印表機、雲端儲存三條數位能耗感測路徑，寫入本機持久化佇列，再由四重觸發批次上傳到後端。**

本 Repository 為 Eco-Sensing 系統「數位能耗監測」模組（Scope 2／Scope 3 Cat. 1）的**桌面 Agent（Go）**，其他元件見下方「相關 Repository」。

## 🔗 相關 Repository (Related Repositories)

| Repository | 內容 |
|------------|------|
| [eco_sensing_app](https://github.com/GuavaCode233/eco_sensing_app) | 員工端 Flutter App：掃 Eco-Agent 綁定 QR、手動上傳用紙量 |
| [eco_sensing_backend](https://github.com/UIE47061/eco_sensing_backend) | 後端 API（FastAPI + Supabase）：裝置綁定、集中配置、批次上傳端點、能耗與碳排換算 |
| **eco-agent**（本 Repo） | Eco-Agent 桌面代理程式（Go）：收集電腦、印表機、雲端儲存用量並上傳 |

> 各 Repository 的 README 未必與最新進度同步，系統規格以 App Repo 的 [專案 Context 文件](https://github.com/GuavaCode233/eco_sensing_app/tree/main/docs) 為準（本 Repo `docs/` 內的副本可能落後）。

---

## 📑 目錄

- [相關 Repository](#-相關-repository-related-repositories)
- [功能概述](#-功能概述-overview)
- [開發進度](#-開發進度-current-progress)
- [專案結構](#-專案結構-project-structure)
- [建置與執行](#建置與執行)
- [環境變數](#環境變數)
- [路徑 C：Google Drive API 憑證設定](#路徑-cgoogle-drive-api-憑證設定6)
- [路徑 B：個人專屬印表機 SNMP 設定](#路徑-b個人專屬印表機-snmp-設定2-step-3)
- [三路徑合併驗證](#三路徑合併驗證2m--3m)
- [上傳 payload 格式](#上傳-payload-格式v20-44-d12--d14)
- [「等後端」標記清單](#等後端標記清單7--86)
- [文件](#-文件-documentation)
- [團隊與專題資訊](#-團隊與專題資訊-team)
- [AI 使用聲明](#-ai-使用聲明-ai-usage-statement)

---

## 🧭 功能概述 (Overview)

| 路徑 | 感測內容 | 感測方式 | 上送量值 |
|------|----------|----------|----------|
| A：電腦使用 | active／idle 時數、平均 CPU 使用率 | 固定區間輪詢（Windows `GetLastInputInfo`／macOS IOHID，CPU 用 `gopsutil`） | `pc_active_hours`、`pc_idle_hours`、`pc_avg_cpu_util`、`cpu_model` |
| C：雲端儲存 | Google Drive 用量與垃圾桶用量 | Google Drive API v3，持久化時間戳到期判斷 | `drive_usage_gb`、`drive_trash_gb` |
| B：印表機 | 個人專屬印表機的累計頁數 | SNMP v2c 輪詢，持久化時間戳到期判斷 | `printer_page_counter`、`printer_serial` |

- **只送原始量**：Agent 不算能耗，能耗與碳排換算一律在後端完成。
- **本機持久化佇列**：SQLite 單檔，關機或崩潰後資料仍在；後端回 200 才清除（at-least-once），每筆帶穩定事件 ID 供後端冪等去重。
- **四重觸發上傳**：累積達量（主力）、關機／登出前 hook（兜底）、開機／喚醒後檢查（補送）、最長滯留時間（保底）。
- **去識別化**：上傳只帶 `id_token`，不帶姓名、Email 或員工 ID。
- **憑證保護**：Access／Refresh Token 存系統金鑰庫（Windows DPAPI／macOS Keychain），不寫純文字檔。
- **傳輸**：三路徑一律走 HTTPS 直進後端 REST，不連線 MQTT Broker（v20 §4.4 [D13]）。

---

## 🚀 開發進度 (Current Progress)

| 步驟 | 內容 | 狀態 |
|------|------|------|
| Step 0 | 地基：持久化佇列 + 配置 + 裝置綁定 + 四重觸發上傳骨架 | ✅ |
| Step 1（路徑 A） | 電腦使用（active/idle 分態、CPU 使用率） | ✅ |
| Step 2（路徑 C） | 雲端儲存（真串 Google Drive API v3 + 持久化時間戳觸發） | ✅ |
| Step 3（路徑 B） | 印表機（SNMP 輪詢歸戶 + 持久化時間戳觸發） | ✅ |
| Step 4 | 系統匣 UI：監督者迴圈、本機綁定 QR 網頁、系統匣、Windows 平台補齊 | 🟡 |
| 後端串接 | 集中配置、索取綁定碼／領取 token／換發／解綁、批次上傳端點 | ✅ Agent 端已接，⬜ 待對真實 Supabase 執行個體跑通 |

尚未完成：

- [ ] 對真實 Supabase 執行個體跑通批次上傳驗證
- [ ] 上傳回應夾帶配置版本號、版本不符再拉取（P2）
- [ ] 企業端／IT 遠端撤銷他人裝置（待企業端認證定案）
- [ ] macOS 平台補齊：關機／喚醒事件、開機自啟、正式通知 API（`TODO(platform)`）
- [ ] 即時功耗覆蓋（Intel RAPL／Apple `powermetrics`），作為精度增強（已預留、未實作）

> 串接細節見 [docs/Eco-Agent_後端串接進度表.md](docs/Eco-Agent_後端串接進度表.md)。未設定後端 base URL 的 demo 仍走 mock 綁定與 mock 上傳端點（`cmd/mock-ingest`），方便離線開發。

---

## 📂 專案結構 (Project Structure)

```text
cmd/
├── eco-agent/          # 正式進入點（系統匣／-headless／-unbind）
├── mock-ingest/        # 極簡 mock 上傳端點（可設定回 401/403 測撤銷）
└── *-demo/             # 各步驟獨立 demo（見「各步驟獨立 demo」）
internal/
├── agent/              # 組裝三路徑 goroutine、佇列巡檢與上傳
├── config/             # 集中配置（開機拉 sensor_config，失敗 fallback 本機常數）
├── enroll/             # 裝置綁定、雙 token、解綁
├── queue/              # SQLite 持久化佇列、事件 ID、持久化狀態（時間戳）
├── sensors/
│   ├── computer/       # 路徑 A
│   ├── drive/          # 路徑 C
│   └── printer/        # 路徑 B
├── uploader/           # 打包、去識別化、四重觸發、批次上傳、撤銷自清
├── platform/           # OS 差異：活動偵測、金鑰庫、關機事件、開機自啟、通知
└── ui/                 # 系統匣、本機綁定網頁、綁定提醒
docs/                   # Eco-Agent 規劃與後端串接文件
```

---

## 建置與執行

```sh
go build ./...                      # 全專案建置
go test ./...                       # 全部單元測試

# Windows 正式版（-H windowsgui：無主控台視窗，log 寫入檔案）
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui" -o dist/eco-agent.exe ./cmd/eco-agent

# Windows 開發版（保留主控台，log 同時印在畫面上）
GOOS=windows GOARCH=amd64 go build -o dist/eco-agent-console.exe ./cmd/eco-agent

# macOS：金鑰庫與系統匣皆需 cgo，須在 Mac 上建置（無法從 Windows 交叉編譯）
CGO_ENABLED=1 go build -o dist/eco-agent ./cmd/eco-agent
```

### 正式進入點 `cmd/eco-agent`

| 跑法 | 說明 |
|------|------|
| `eco-agent` | 系統匣模式（預設）：系統匣圖示＋本機狀態與綁定網頁；尚未綁定時自動開啟綁定頁，關頁後以系統通知提醒綁定 |
| `eco-agent -headless` | 不開系統匣與網頁，綁定 QR 內容印在 log（開發／demo／無桌面環境） |
| `eco-agent -unbind [-force]` | 命令列解綁（先送再丟；有送不出去的資料需加 `-force` 才捨棄）。Agent 執行中時請改用系統匣「解除綁定…」 |

- **單一實例**：本機已有 Eco-Agent 執行時，再次啟動會提示「已在執行中」並結束。
- **log 檔**：Windows `%AppData%\eco-agent\logs\agent.log`、macOS `~/Library/Logs/eco-agent/agent.log`（10MB×3 份輪替）。結束時記一行 `eco-agent stopped reason=<原因>`：

  | reason | 意義 |
  |--------|------|
  | `tray_quit` | 員工從系統匣選擇「結束 Eco-Agent」 |
  | `session_end` | Windows 登出／關機（Eco-Agent 的工作階段視窗收到 `WM_ENDSESSION`） |
  | `session_end_tray` | Windows 登出／關機（系統匣視窗先收到 `WM_ENDSESSION`） |
  | `signal_interrupt` | Ctrl+C |
  | `signal_terminate` | SIGTERM；Windows 主控台建置（未加 `-H windowsgui`）的關閉視窗、登出、關機也會轉成此訊號 |
  | `agent_exited` | agent 自行結束（非預期，請看前面的 log） |
  | `unknown` | 無法判斷 |
- **開機自動啟動**：系統匣勾選「開機自動啟動」（寫入 `HKCU\...\CurrentVersion\Run`）。以 `go run` 執行時不顯示此選項（暫存執行檔每次路徑不同）。
- **綁定提醒通知**：Windows 會在 `HKCU\Software\Classes\AppUserModelId\Eco-Agent` 登記通知用的程式名稱與圖示。
- 系統匣、綁定頁、提醒規則等設計見 `docs/Eco-Agent_系統匣UI規劃.md`。

### 各步驟獨立 demo

```sh
go run ./cmd/eco-agent-demo         # Step 0：四重觸發 + at-least-once + 撤銷自清
go run ./cmd/computer-demo          # Step 1：路徑 A 電腦使用感測端到端
go run ./cmd/drive-demo authorize   # Step 2.1：Google Drive OAuth 一次性授權
go run ./cmd/drive-demo             # Step 2.1：真串 Drive API 取 storageQuota
go run ./cmd/drive-sensor-demo      # Step 2.2–2.4：持久化時間戳觸發（冷啟動/到期/開機補查）
go run ./cmd/printer-demo -mock     # Step 3.1：對本機 mock SNMP responder 取 page counter 增量
go run ./cmd/printer-demo           # Step 3.1：對真實印表機 SNMP 輪詢（需設 ECO_AGENT_PRINTER_HOST）
go run ./cmd/printer-sensor-demo    # Step 3.2–3.4：時間戳觸發、當日累計、開機補查、不可達降級
go run ./cmd/all-paths-demo         # 2.M + 3.M：A+C+B 三路徑齊跑，單一佇列匯集、四重觸發統一上傳
```

以 `ECO_AGENT_PROFILE=testing` 切換測試值（大幅縮短時間類參數，數分鐘內觀察完整流程）。

```sh
go run ./cmd/mock-ingest                                     # 本機 mock 上傳端點（預設回 200）
ECO_AGENT_MOCK_RESPONSE_STATUS=401 go run ./cmd/mock-ingest  # 回 401，測撤銷自清
```

## 環境變數

完整範本見 [`.env.example`](.env.example)。程式只讀環境變數，不直接讀 `.env` 檔；`.env` 已列入 `.gitignore`，切勿提交版控。

| 環境變數 | 用途 |
|----------|------|
| `ECO_AGENT_PROFILE` | 設為 `testing` 時改用測試值（大幅縮短時間類參數） |
| `ECO_AGENT_API_BASE_URL` | 後端 API base URL；未設時依 profile 取預設值（production 為已部署的後端，testing 為 `http://127.0.0.1:7860`） |
| `ECO_AGENT_UPLOAD_URL` | 上傳端點覆寫，優先於 base URL，供本機 mock server／測試使用 |
| `ECO_AGENT_QUEUE_PATH` | 佇列 SQLite 檔路徑；未設時落於使用者設定目錄下 `eco-agent/queue.db` |
| `ECO_AGENT_MOCK_RESPONSE_STATUS` | 只有 `cmd/mock-ingest` 會讀：設為 `401`／`403` 測試撤銷自清 |
| `GOOGLE_OAUTH_*` | 路徑 C 憑證，見下節 |
| `ECO_AGENT_PRINTER_*` | 路徑 B 印表機設定，見「路徑 B」一節 |

## 路徑 C：Google Drive API 憑證設定（§6）

路徑 C 真串 Google Drive API v3（`about?fields=storageQuota`）。需人工提供 OAuth 憑證，**勿硬編碼、勿提交版控**（.env 與 token 檔已列入 `.gitignore`）：

1. 於 [Google Cloud Console](https://console.cloud.google.com/) 建立專案，啟用 **Google Drive API**。
2. 建立 OAuth 2.0 用戶端憑證，應用程式類型選 **Desktop app**。
3. 複製 [`.env.example`](.env.example) 為 `.env`，填入下列三處：

| 環境變數 | 用途 |
|----------|------|
| `GOOGLE_OAUTH_CLIENT_ID` | OAuth 2.0 用戶端 ID（必填） |
| `GOOGLE_OAUTH_CLIENT_SECRET` | OAuth 2.0 用戶端密鑰（必填） |
| `GOOGLE_OAUTH_TOKEN_PATH` | refresh token 落地路徑（可選，預設使用者設定目錄下 `eco-agent/google_oauth_token.json`） |

授權範圍固定為只讀 metadata：`https://www.googleapis.com/auth/drive.metadata.readonly`（取 storageQuota 已足夠，最小權限）。

4. 首次執行一次性授權（loopback 流程，瀏覽器同意後自動導回本機並保存 refresh token）：

```sh
go run ./cmd/drive-demo authorize
go run ./cmd/drive-demo             # 之後即可取用量
```

未設憑證或未授權時，路徑 C 優雅降級（記 log、跳過），不使整個 Agent 崩潰。

## 路徑 B：個人專屬印表機 SNMP 設定（§2 Step 3）

路徑 B 本階段只做「個人專屬印表機 SNMP 輪詢歸戶」一軌（印表機與員工一對一，故 page counter 增量可直接歸給本機 ID Token）。共用機的 Print Server Log / Pull Printing API 為未來實作，不在範圍。

查 SNMP v2c（UDP 161）OID `1.3.6.1.2.1.43.10.2.1.4`（`prtMarkerLifeCount`，出廠以來累計輸出頁數），**原樣上送、不在本機相減**——區間差分與 counter 重置防呆全部移至後端計算（v0.23 `[D15]`；baseline 若只活在 Agent 本機，重裝／換機／佇列毀損即遺失）。另查序號 OID 取 `printer_serial`，供以「印表機」而非「裝置」歸鍵（`[D14]` 缺口二：桌機＋筆電同指一台專屬印表機時，若以 `device_id` 歸鍵會重複計算頁數）。

輪詢節奏沿用路徑 C 的觸發模型：持久化時間戳 `lastPrinterPollAt` + `checkInterval` 巡檢到期判斷（**非絕對計時器**）。每次到期輪詢讀到什麼就送什麼、upsert 覆蓋同一筆事件，不需要任何跨重啟的本機基準狀態。payload 為 `{usage_date, printer_page_counter, printer_serial}`，**只送感測值** — 能耗（頁數 × 紙張生命週期係數）與頁數差分一律由後端換算，Agent 不算也不送係數。

序號依序試三個候選 OID：`prtGeneralSerialNumber`（Printer-MIB，首選）→ `entPhysicalSerialNum`（ENTITY-MIB，次選）→ `sysName`（末選，管理員可改、不保證唯一）；三者皆查無值時 payload 省略 `printer_serial`，由後端以 `device_id` 回退歸鍵並標記「印表機身份不明」。

| 環境變數 | 用途 |
|----------|------|
| `ECO_AGENT_PRINTER_HOST` | 印表機 IP 或主機名（必填；未設即視為本機無個人專屬印表機，路徑 B 跳過） |
| `ECO_AGENT_PRINTER_COMMUNITY` | SNMP v2c 唯讀 community（可選，預設 `public`） |
| `ECO_AGENT_PRINTER_PORT` | SNMP 埠（可選，預設 `161`） |
| `ECO_AGENT_PRINTER_OID` | page counter instance OID（可選，預設 `…43.10.2.1.4.1.1`；index 非 1.1 的機種可覆寫，未覆寫時程式會自動巡走該欄取第一筆） |
| `ECO_AGENT_PRINTER_SERIAL_OID` | 印表機序號 OID（可選）。設定時只查此單一 OID，略過三候選 fallback 鏈 |

前提：Agent 所在機器須與印表機**同網段**且對方開啟 SNMP。BYOD 情境下常不成立——查不通時記 log、跳過，不使 Agent 卡住；也**不因此永久停用路徑 B**（筆電可能稍後才接回辦公室網段），每次巡檢自然重試，連續失敗只記一次 Warn 後降為 Debug。

免真實印表機的驗證：`go run ./cmd/printer-demo -mock` 與 `go run ./cmd/printer-sensor-demo` 會在本機起一個 mock SNMP responder（`internal/sensors/printer/mocksnmp.go`，僅供開發驗證，不參與正式採集），可直接觀察增量換算、當日累計、開機補查與不可達降級。

## 三路徑合併驗證（2.M / 3.M）

```sh
go run ./cmd/all-paths-demo                  # 約 45 秒
go run ./cmd/all-paths-demo -duration 90s
go run ./cmd/all-paths-demo -mock-printer    # 忽略 .env 的印表機，強制用本機 mock
go run ./cmd/all-paths-demo -mock-drive      # 忽略 Google 憑證，強制用 mock 用量
```

A（電腦，真實取樣）、C（雲端，有憑證就真串 Drive API）、B（印表機，有目標就真查）各以獨立 goroutine、各自節奏採集 → 匯入**同一份持久化佇列** → 由四重觸發統一批次上傳（三路徑共用單一 HTTPS 傳輸，[D13]）。結束時 cancel 模擬關機，示範 shutdown hook 搶送零頭，最後彙總 mock 端點實際收到的批次（依路徑）。

任一路徑不可用只降級該路徑，其餘照跑——設了但當下連不到的印表機亦然（只記 log、不入列，不影響 A/C）。

## 上傳 payload 格式（v20 §4.4 [D12] / [D14]）

單次 HTTPS POST 送出一批（上限 `uploadBatchMax`），已去識別化 — 只帶 `id_token`，不帶姓名/Email。每筆為**扁平記錄**：共同欄位與該路徑量值同層，不另包一層 `payload` 物件。

```jsonc
{
  "id_token": "<per-device ID Token>",
  "events": [
    {
      "event_id":        "<id_token>|<usage_date>|<path_type>",  // 穩定鍵，供後端冪等 upsert 去重
      "path_type":       "computer",                             // 由 Agent 明送，不由後端推斷（[D12]）
      "usage_date":      "2026-07-16",                           // 用量所屬日期，唯一鍵組成
      "collected_at":    "2026-07-16T09:30:15.123Z",             // Agent 採集時間戳（UTC，[D14]）
      "pc_active_hours": 1.5,                                    // ↓ 以下為該路徑量值
      "pc_idle_hours":   0.25,
      "pc_avg_cpu_util": 17.4,
      "cpu_model":       "AMD Ryzen 9"
    }
  ]
}
```

- **`path_type`（[D12]）** — 列舉 `computer`／`printer`／`drive`。值域與後端 `DIGITAL_USAGE.path_type` 一致，**兩端無翻譯層**：此欄是冪等唯一鍵組成，若兩端詞彙不同而靠映射轉換，映射寫錯或漏改時去重會靜默失效而非報錯。
- **`usage_date` vs `collected_at`** — 前者是「哪一天的用量」（日期粒度、唯一鍵組成），後者是「何時採集到」（時刻粒度、亂序勝出判定），兩者不可混用。
- **`collected_at`（[D14]）** — 路徑 A／C 送的是「當日累計值」、後到覆蓋先到；重送的舊封包若晚於新封包抵達，會把較新的累計值蓋回舊值。後端以 `EXCLUDED.collected_at > digital_usage.collected_at` 判定勝出。取 **Agent 端**時間戳而非後端接收時間，因為要比較的是「哪一次採集較新」而非「哪一個封包先到」。同一事件 ID 每次 upsert 都會更新此戳（與佇列 `created_at` 相反 — 後者固定於首次入列，供 `maxAge` 正確計算滯留時間）。
- **`employee_id`／`device_id` 不上送** — Agent 只持有 `id_token`，後端以其查 `DEVICE_BINDING` 即同時解出兩者。故 [D14] 將 `device_id` 納入 `DIGITAL_USAGE` 唯一鍵一事，對 Agent payload 零改動。
- 各路徑量值：A `pc_active_hours`／`pc_idle_hours`／`pc_avg_cpu_util`／`cpu_model`；B `printer_page_counter`（SNMP 壽命累計讀數，非區間差值）／`printer_serial`（查無序號時省略，見「路徑 B」一節）；C `drive_usage_gb`／`drive_trash_gb`。一律只送原始量，能耗換算（含 B 的頁數差分）全在後端（[D7]／[D15]）。

## 「等後端」標記清單（§7 / §8.6）

暫以常數/mock 代替、日後要接後端或補平台實作的位置統一加標記，可 grep 一次列出：

```sh
grep -rn "TODO(backend)\|TODO(secrets)\|TODO(platform)\|MOCK:" --include="*.go" | grep -v _test.go
```

| 標記 | 含義 | 現有數量 |
|------|------|---------|
| `TODO(backend)` | 等後端就緒才能替換（sensor_config 版本比對 P2、idle 閾值／印表機位址下發、即時功耗覆蓋） | 6 |
| `TODO(secrets)` | 需人工填入的憑證（Google OAuth） | 4 |
| `TODO(platform)` | 需補真實 OS 實作（macOS 關機／喚醒事件、開機自啟、正式通知 API、活動偵測精度） | 4 |
| `MOCK:` | 回傳假值的函式/常數（mock token、mock 端點、mock sampler、mock SNMP responder、記憶體金鑰庫；未設 base URL 時的綁定／token 捷徑） | 14 |

> 數量為 2026-11-30 的快照，實際以 grep 結果為準。

---

## 📚 文件 (Documentation)

| 文件 | 內容 |
|------|------|
| [.claude/CLAUDE.md](.claude/CLAUDE.md) | Eco-Agent 開發脈絡與規格（Claude Code 常駐讀取） |
| [Eco-Agent 系統匣 UI 規劃](docs/Eco-Agent_系統匣UI規劃.md) | Step 4：系統匣、綁定頁、提醒規則、平台補齊 |
| [Eco-Agent 後端串接進度表](docs/Eco-Agent_後端串接進度表.md) | 後端／Agent 雙軌串接進度與端點形狀速查 |
| [Eco-Agent 後端串接改動清單](docs/Eco-Agent_後端串接改動清單.md) | Agent 端為串接所做的改動 |
| [Eco-Agent 後端串接手動測試檢查清單](docs/Eco-Agent_後端串接手動測試檢查清單.md) | 綁定、上傳、撤銷等手動測試步驟與結果 |
| [Eco-Agent 後端串接需求清單（0910）](docs/Eco-Agent_後端串接需求清單_0910.md) | 早期後端需求清單（已由進度表取代） |
| [專案 Context 文件（副本）](docs/Eco-Sensing_專案context文件_v33.md) | 全系統規格與決策記錄；最新版見 App Repo |

---

## 👥 團隊與專題資訊 (Team)

本專案為大學畢業專題，團隊成員、學校與指導教授等資訊見 [eco_sensing_app 的 README](https://github.com/GuavaCode233/eco_sensing_app#-團隊與專題資訊-team)。

---

## 🤖 AI 使用聲明 (AI Usage Statement)

### 一、開發過程中使用的 AI 工具

本 Repository 在開發過程中使用了以下生成式 AI 工具作為輔助：

| 工具 | 提供者 |
|------|--------|
| Claude / Claude Code | Anthropic |

**使用範圍：**

- **程式碼撰寫與重構**：產生、修改與重構 Go 程式碼（感測路徑、持久化佇列、上傳觸發、平台實作、系統匣 UI）。
- **除錯與測試**：協助找出錯誤原因、撰寫單元測試與各步驟 demo。
- **架構與規格討論**：討論系統設計與技術選型，整理規劃與後端串接文件。
- **文件與文字潤飾**：撰寫與潤飾 README、技術文件與 commit message。

**使用原則：**

1. 所有 AI 產出的程式碼與文字，都經團隊成員審閱、修改與測試後才採用。
2. 系統架構、設計決策與最終內容由團隊成員決定，並由團隊負完全責任。
3. 未將企業機密、真實員工個人資料或任何憑證（API key、密碼、token）提供給 AI 工具。

### 二、系統功能中使用的 AI

Eco-Agent **本身不包含任何 AI 功能**：三條感測路徑只採集並上送原始量（時數、CPU 使用率、儲存用量、頁數計數），能耗與碳排由後端依固定公式與排放係數計算。

Eco-Sensing 系統其他元件使用的 AI 技術（差旅單據辨識、廢棄物分類），見 [eco_sensing_app 的 AI 使用聲明](https://github.com/GuavaCode233/eco_sensing_app#-ai-使用聲明-ai-usage-statement)。
