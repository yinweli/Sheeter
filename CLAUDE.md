# CLAUDE.md

本文件供維護 Sheeter 的 AI 代理閱讀，適用於所有工作。

Sheeter 是命令列工具，把 Excel 表格轉成 JSON 資料，並產生 Go、C#、TypeScript、Python、GDScript 與 C++ 程式碼。目標與使用者見 `Design/0.0.產品願景.md`。

## 一直生效的規則

- 回覆、文件、註解與給使用者看的訊息使用繁體中文，程式識別字使用英文。
- `Design/` 是行為的唯一依據，入口是 `Design/總覽.md`。只讀與任務相關的文件。
- 改變行為時，先改規格，再改測試與程式，放在同一個 PR。完整的要求見 `Design/2.1.開發與發布.md`「AI 維護的規則」與「文件」。
- 規格與程式不一致時，不可自行決定哪一邊正確，先回報使用者。
- 不可推送 `main` 或版本標籤，也不可執行 `task release`。使用者要求發布時，列出指令請使用者執行。
- 依工作類型使用對應的 skill：程式用 `code-craft` 與 `use-modern-go`，文件用 `doc-craft`，規格用 `spec-keeper`，Git 與 PR 用 `repo-flow`。
- 本文件與 skill 不同時，以本文件為準。

## 目錄

| 目錄 | 內容 |
| --- | --- |
| `Design/` | 設計文件 |
| `Source/cmd/sheeter/` | 命令、旗標與畫面 |
| `Source/internal/` | 各步驟的套件，分工見 `Design/2.0.系統架構.md`「套件」 |
| `Test/` | 執行整個程式的測試，案例在 `Test/Case/`，各語言程式碼的測試在 `Test/Language/` |
| `Example/` | 可以直接執行的範例，改變行為後要重新產生 |
| `Tool/` | 發布用的程式 |
| `Output/` | 編譯出的執行檔，不進 Git |
| `.tmp/` | 暫存檔與實作計畫，不進 Git，每個任務使用自己的子目錄 |

## 指令

| 指令 | 作用 |
| --- | --- |
| `task lint` | 檢查格式與 lint，不修改檔案 |
| `task format` | 整理格式 |
| `task test` | 執行所有測試 |
| `task build` | 編譯到 `Output/` |

提交前執行 `task lint` 與 `task test`。

## 程式慣例

- 方法的接收者固定命名為 `this`。
- 表格與設定的錯誤以 `report.Issue` 收集並一次回報，不在第一個錯誤停止。
- 不使用全域的可變狀態。
- 測試的預期結果依規格手寫，不可執行程式後把結果存成預期結果。

## 分支與發布

- 發布模型 B：主幹 `dev`，發布指標 `main`，版號 `vX.Y.Z`。流程見 `Design/2.1.開發與發布.md`「發布」。
- 分支、提交訊息與 PR 依 `repo-flow`。
