# CHANGELOG

本文件記錄使用者會注意到的改變，新的版本在前。

## v4.1.0（2026-12-24）

### 新增

- C# 程式碼，可以用在 Unity 6 與 .NET，需要安裝 Newtonsoft.Json。在設定檔以 `csharp` 指定輸出目錄。
- 一份設定檔可以輸出多組，例如伺服器與客戶端各取得自己需要的欄位。在設定檔以 `output` 列出每一組的標籤與目錄。
- 設定檔可以用 `go` 指定 Go 程式碼的輸出目錄，意義與 `code` 相同。

v4.0.0 的設定檔不需要修改，`code` 仍可使用，產生的檔案也相同。

### 由一組改成多組

1. 把設定檔最外層的 `tag`、`data` 與 `code` 移到 `output` 的第一項，並把 `code` 改為 `go`。
2. 所有欄位都沒有標籤的表格會變成錯誤，在要輸出的欄位填上標籤。只有編號的表格填在 B 欄。
3. 執行 `sheeter build`。沒有欄位符合標籤的表格不再輸出到該組，原本產生的檔案會刪除。

### 從 v3 的 C# 程式碼升級

先依 v4.0.0 的「從 v3 升級」修改表格與設定檔，再修改載入資料的程式碼：

1. 命名空間改為 `SheeterData`。
2. 以 `Sheeter.Load` 取代 v3 的載入方式，並以 `Get` 取得資料，沒有這個索引時是 `null`。用法見 [README](https://github.com/yinweli/Sheeter/blob/v4.1.0/README.md#c-與-unity)。
3. 刪除 v3 產生的 C# 檔案。

## v4.0.0（2026-12-23）

Sheeter 重新製作，設定檔、產生的程式碼與安裝路徑都和 v3 不相容。v3 的說明見 [v3.0.11](https://github.com/yinweli/Sheeter/tree/v3.0.11)。

### 新增

- `sheeter watch`：監看表格，每次存檔後自動更新檔案。在 Windows 雙擊 `sheeter.exe` 也會執行。
- `sheeter check`：檢查表格，並確認產生的檔案是最新的，不寫入檔案，供 CI 使用。
- 跨表引用：型別寫成 `int>Skill` 時，檢查內容是 `Skill` 表格中的編號。
- 設定檔的 `after`：成功後執行遊戲專案自己的檢查。
- 在 GitHub Actions 執行時，錯誤會顯示在該次執行的摘要頁。
- 提供 ARM64 的執行檔。

### 改變

- 有任何錯誤時結束碼是 1，而且不更新檔案。v3 失敗時結束碼仍是 0。
- 一次列出所有錯誤，並指出檔案、工作表與儲存格。
- 以下情況現在是錯誤：來源不存在、表格名稱重複、空白列之後還有資料、使用合併儲存格、日期格式的數值、陣列中有空白的元素、整數索引是 0、輸出欄填了 `ignore` 以外的內容。
- JSON 的欄位名稱改為第一個字母大寫，與程式碼相同。例如 `name` 變成 `Name`。
- 空白的文字陣列在 JSON 中由 `[""]` 變成 `[]`。
- 標籤中的 `ignore` 不再有特殊意義，不輸出的欄位把標籤留空。
- 讀取所有的欄位。v3 遇到第一個沒有標籤的欄位就停止，右邊的欄位都不輸出。
- 名稱以 `_` 開頭的檔案與工作表會略過，名稱包含 `ignore` 的不再略過。
- 設定檔的相對路徑以設定檔所在的目錄為準，不是執行時的目錄。
- 路徑的 `/` 與 `\` 在各平台都能使用。
- 同樣的表格在各平台產生完全相同的檔案，換行固定是 LF。

### 移除

- C# 程式碼。仍需要時請繼續使用 v3.0.11。
- 合併表格（`merge`）與排除表格（`exclude`）。
- `--config` 與 `--tag` 以外的旗標。
- 產生的程式碼中的 `NewSheeter`、`FromData`、`MergeData`、`Clear`、`Values`、`Count`，以及解析文字用的輔助函式。

### 從 v3 升級

1. 改用新的安裝路徑：`go install github.com/yinweli/Sheeter/v4/Source/cmd/sheeter@latest`。
2. 確認每張表格的表頭依序是標籤、型別、名稱、註解，資料從第 5 列開始。順序不同時，在 Excel 調整。
3. 把陣列型別 `[]int` 與 `intArray` 改為 `int[]`，其他型別相同。
4. 檢查標籤列。以下兩種情況不一定會有錯誤訊息，需要逐一確認：
   - 標籤含有 `ignore` 時，把整個標籤清空。
   - 沒有標籤的欄位，右邊如果還有舊的欄位，把不需要的標籤也清空。
5. 檢查檔名與工作表名稱。不輸出的改成以 `_` 開頭，原本以 `_` 開頭而要輸出的改用其他名稱，空格則移除或改用底線。
6. 有編號是 0 的資料時，改用其他編號。0 現在表示沒有指定。
7. 把設定檔命名為 `sheeter.yaml`，不加旗標與雙擊時才找得到。修改內容：
   - 刪除 `output`、`merge`、`exclude` 與所有 `lineOf` 開頭的項目。
   - 加上 `data`，指定 JSON 的輸出目錄。需要 Go 程式碼時加上 `code`。兩者直接指向遊戲專案使用的目錄，不需要再用腳本複製。
   - 所有的相對路徑改為以設定檔所在的目錄為準。
   - `source` 列出的檔案與目錄都必須存在。
8. 使用合併表格時，把資料集中到同一張工作表，或在遊戲的程式中依序查詢各張表格。
9. 刪除 v3 產生的檔案，再執行 `sheeter build`。Sheeter 不會覆蓋不是它產生的檔案。
10. 修改載入資料的程式碼：以 `sheeter.Load(os.DirFS("sheetdata"))` 取代 `NewSheeter`、`FromData` 與自己寫的 `Loader`。取得資料仍使用 `Get`，所有資料在各表格的 `Data`。
11. 有其他程式直接讀取 JSON 時，改用第一個字母大寫的欄位名稱，並把空白的文字陣列視為 `[]`。
12. 比較升級前後的 JSON，確認沒有多出或缺少表格與欄位。

## [3.0.11] - 2026-04-15

### Added

- build workflow 自動從 CHANGELOG 產生 Release 說明

### Fixed

- 修正 C# 版本的 `Parse.TryParse<T>(string[])` 全部成功時仍回傳 `false` 的錯誤

### Changed

- 改善 C# 版本產生的程式碼 (目標 Unity 6 / .NET Standard 2.1)
  - `Reader.FromData` 使用 `Dictionary.TryAdd` 取代 `ContainsKey` + 指派, 減少一次雜湊查找
  - `Parse` 解析列表改用 `ConcurrentDictionary` 取代 `Dictionary` + `ReaderWriterLockSlim`, 簡化執行緒同步
  - `Progress.Set` 移除冗餘的初始賦值
  - `Loader.Load` 介面回傳型別改為 `string?`, 與實際可回傳 null 的行為一致
- workflows 在僅變更 `.github` / `.idea` / `doc` 時略過 lint 與 test
- `.idea` 僅保留團隊共用設定, 其餘加入 `.gitignore`

## [3.0.10] - 2026-04-15

### Changed

- 套用 Go 1.22~1.25 新語法簡化程式碼
  - 使用 `sync.WaitGroup.Go` 取代手動 `Add` / `Done` 管理 goroutine
  - 使用 `for range N` 取代計數式 for 迴圈
  - 移除 loop 變數的中間拷貝 (Go 1.22 per-iteration scope)
  - 使用 `slices.SortFunc` + `cmp.Compare` 取代 `sort.Slice`
  - 使用 `strings.SplitSeq` 取代 `strings.Split` 的 range 迭代

## [3.0.9] - 2026-04-09

### Changed

- 更新第三方函式庫

## [3.0.8] - 2026-03-03

### Changed

- 更新 Go 版本至 1.25.0
- 更新依賴函式庫版本 (spf13/cobra, stretchr/testify, mattn/go-runewidth, spf13/pflag, golang.org/x/sync, golang.org/x/sys)
- 重構 .golangci.yml 配置至 golangci-lint v2 格式
- 更新 Taskfile.yml 使用 golangci-lint fmt 取代獨立的 gofmt/goimports 指令，新增 markdownlint-cli 安裝
- 重構程式碼: 使用 fmt.Fprintf 取代 WriteString + Sprintf 組合
- 修正 WriteFile 檔案權限: 使用明確的權限常數取代 os.ModePerm

## [3.0.7] - 2025-09-11

### Fixed

- 修正 C# 版本的 using 項目

## [3.0.6] - 2025-09-11

### Added

- 新增陣列解析功能

### Fixed

- 修正預設解析失敗時的回傳值

## [3.0.5] - 2025-09-10

### Fixed

- 修正 C# 版本的 nullable 警告問題

## [3.0.4] - 2025-09-02

### Fixed

- 修正 C# 版本的 using 項目

## [3.0.3] - 2025-08-27

### Changed

- 讓 C# 程式碼可以修改表單內容

## [3.0.2] - 2025-08-27

### Fixed

- 修正 C# 版本的 using 項目

## [3.0.1] - 2025-08-27

### Fixed

- 修正 C# 版本的類型名稱

## [3.0.0] - 2025-08-26

### Added

- 新增字串解析組件
- 新增時長類型
- 新增比例類型
- 讀取 JSON 檔案的時候使用多執行緒
- 讀取 JSON 檔案的時候提供目前進度/最大進度

### Removed

- 移除 AutoKey 選項
- 移除 Pkey, SKey LKey 欄位類型
- 移除查詢版本命令

### Changed

- 更新命令說明文字
- 有欄位資訊的空表單會正確轉出空 JSON 資料
- 欄位名稱, 欄位註解, 欄位類型忽略前後空白
- 索引欄固定在表格的第二欄
- 陣列分割後忽略前後空白

### Fixed

- 修正欄位內容為通用或數字格式時, 浮點數的轉換錯誤

## [2.3.14] - 2025-07-25

### Changed

- 改善讀取器的錯誤訊息

## [2.3.13] - 2025-03-10

### Fixed

- 修正排序

## [2.3.12] - 2025-03-10

### Changed

- 改善 sheeter.cs / sheeter.go 程式碼中的表單物件排序方式為字典順序

## [2.3.11] - 2024-08-14

### Fixed

- 修正錯誤輸出

## [2.3.10] - 2024-08-14

### Changed

- build action改為等待lint, test action完成後才執行

### Removed

- 移除test-race action

## [2.3.9] - 2024-08-14

### Fixed

- 修正版本問題

## [2.3.8] - 2024-08-14

### Changed

- 標準輸出物件增加顏色功能

## [2.3.7] - 2024-08-14

### Changed

- 錯誤訊息改顯示到錯誤輸出

## [2.3.6] - 2024-05-24

### Fixed

- 優化多表合一語法

### Changed

- 更新格式化方式

## [2.3.5] - 2024-05-24

### Fixed

- 優化多表合一語法

## [2.3.4] - 2024-05-07

### Fixed

- 修正多表合一語法錯誤

## [2.3.3] - 2024-05-07

### Fixed

- 修正cs檔案語法錯誤

## [2.3.2] - 2024-04-15

### Added

- 現在會自動產生安裝包

## [2.3.1] - 2024-01-10

### Added

- 新增重複索引檢查

## [2.3.0] - 2023-12-11

### Added

- 新增多表合一功能

## [2.2.0] - 2023-08-10

### Added

- go版本的讀取程式碼新增取得全部內容的any版本

### Changed

- 變更結構說明字串

## [2.1.5] - 2023-05-09

### Fixed

- 修正版本編號錯誤

## [2.1.3] - 2023-05-08

### Changed

- 添加錯誤訊息

## [2.1.2] - 2023-03-24

### Changed

- 整理測試機制

## [2.1.1] - 2023-03-17

### Changed

- 排序輸出程式碼中的表格列表與欄位列表

## [2.1.0] - 2023-03-16

### Added

- 新增排除列表

## [2.0.1] - 2023-03-16

### Changed

- 新增輸出路徑功能
- 整理輸出檔名規則

## [2.0.0] - 2023-03-16

### Removed

- 移除proto支援
- 移除enum功能
- 移除階層功能

### Changed

- 變更sheeter支援的excel格式, 因此v2之後的sheeter不再能讀取v1的excel檔案

## [1.11.0] - 2022-12-02

### Changed

- 模板中新增FileName類別, 用來取得檔名, 副檔名等
- 更改Reader介面, 把DataName, DataExt, DataFile合併成FileName函式, 並統一回傳FileName物件
- 更改Depot.Loader介面, 改用FileName物件來做處理
- 把標籤從欄位行獨立出來, 標籤改成單字元, 並且改成正相關方式判斷是否要輸出

### Fixed

- 修正測試環境機制在env資料夾未建立的狀況下會拋出錯誤

## [1.10.2] - 2022-11-04

### Added

- 新增測試環境機制
- 新增build指令的單元測試
- 新增tmpl指令的單元測試
- 新增version指令的單元測試

### Changed

- 改變單元測試的工作路徑與測試資料機制, 改用測試環境機制
- 設置最大可以開啟的excel數量為999999個

## [1.10.1] - 2022-11-01

### Added

- 新增多重輸入驗證專案

### Fixed

- 修正重複的路徑/excel/sheet會被重複執行的問題

## [1.10.0] - 2022-10-31

### Added

- build命令可從指定目錄中搜尋excel檔案, 並辨別帶有"@"符號或是"$"符號的表單來建置成資料檔案或是列舉檔案

### Changed

- 設定檔中的element與enum區塊被inputs區塊代替
- 產生出來的讀取器程式碼中的DataExt函式, 回傳的副檔名字串會在最前面添加"."符號

## [1.9.4] - 2022-10-28

### Changed

- 更新範例檔案, 加入關於多執行緒相關的說明
- 驗證程式加入多執行緒驗證

### Fixed

- 修正sheet組件的next會造成無法判斷是否到達最後一行的問題

## [1.9.3] - 2022-10-25

### Changed

- text, testArray類型更名為string, stringArray
- 更新範例檔案

## [1.9.2] - 2022-10-24

### Changed

- 精簡程式碼, 並增加組件說明
- 更新範例檔案

## [1.9.1] - 2022-10-21

### Changed

- 簡化layoutType機制
- 變更進度條顯示文字

## [1.9.0] - 2022-10-20

### Added

- 新增從excel產生列舉

### Removed

- 不再產生proto**.bat/.sh

### Changed

- 內部流程改用管線機制重構
- 變更模板檔案名稱
- 後製時會執行protoc產生程式碼
- 變更範例專案
- 產生的cs程式碼一律為大寫開頭

## [1.8.1] - 2022-10-14

### Changed

- 欄位名稱從欄位行中獨立成名稱行

### Fixed

- 修正初始化遭遇錯誤不會正確顯示錯誤訊息的問題

## [1.7.2] - 2022-10-13

### Changed

- excel函式庫改用xlsxreader, 對於轉換大量excel檔案或是大型excel檔案時效能增加

## [1.7.0] - 2022-10-12

### Added

- 新增clear功能, 可以在執行期清空表格資料

## [1.6.0] - 2022-10-11

### Added

- 新增產生倉庫程式碼

### Changed

- 改進讀取器介面
- 改進json儲存器
- 改進模板參數機制

## [1.5.2] - 2022-10-07

### Changed

- 簡化讀取器
- 調整支援專案目錄結構

## [1.5.1] - 2022-10-06

### Changed

- 修改proto資料檔案副檔名為bytes

## [1.5.0] - 2022-10-06

### Added

- 新增設定, 可選擇是否是用簡單命名空間名稱

## [1.4.0] - 2022-10-05

### Added

- 新增設定, 可選擇要輸出json或是proto, 或是兩者皆有

## [1.3.2] - 2022-10-05

### Fixed

- 把experimental_allow_proto3_optional旗標還原回來

## [1.3.0] - 2022-10-05

### Added

- 新增merge系列函式

## [1.2.1] - 2022-10-03

### Fixed

- 移除quicktype安裝檢查

## [1.2.0] - 2022-09-30

### Added

- 新增排除標籤功能

## [1.1.1] - 2022-09-30

### Fixed

- 修正json-cs, json-go的結構模板加入是否要產生storer的判斷

## [1.1.0] - 2022-09-29

### Removed

- 刪除讀取器的FromPathFull函式

### Changed

- 讀取器的FromPathHalf改名為FromPath

## [1.0.1] - 2022-09-29

### Fixed

- 修正產生的proto-cs讀取器檔名, 使其與proto產生的結構檔名格式一致

## [1.0.0] - 2022-09-29

### Added

- 增加輸出proto檔案, proto資料功能

## [0.3.8] - 2022-09-20

### Fixed

- 修正go的讀取器模板程式碼名稱衝突錯誤

## [0.3.7] - 2022-09-17

### Added

- 新增模板機制, 使用者可以按自己需要寫模板檔案, 變更產生的程式碼內容

### Changed

- 不再使用quicktype來產生程式碼, 改用模板來產生

## [0.3.6] - 2022-09-12

### Added

- 完成cs程式碼驗證
- 完成go程式碼驗證

### Removed

- 移除bom支援

## [0.3.5] - 2022-09-12

### Added

- code指令新增清理旗標

## [0.3.4] - 2022-09-11

### Added

- 新增產生程式碼的驗證程序

### Fixed

- 修正go模板的語法錯誤
- 修正json檔案路徑錯誤

## [0.3.3] - 2022-09-11

### Added

- 新增code命令

### Fixed

- 修正命令旗標錯誤

## [0.3.2] - 2022-09-07

### Changed

- 變更產出的程式碼為單一檔案, 讓重複的結構可以被程式碼重複使用

## [0.3.1] - 2022-08-27

### Changed

- 重新安排輸出路徑與命名空間, 避免相同結構名稱問題

## [0.3.0] - 2022-08-26

### Removed

- 移除lua支援

### Changed

- 改造成結構化表格轉換
