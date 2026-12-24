# Sheeter

Sheeter 把 Excel 表格轉成 JSON 資料，並產生讀取這些資料的 Go、C#（Unity、.NET）、TypeScript、Python、GDScript（Godot）與 C++ 程式碼。企劃用 Excel 改數值，填錯的內容在產生檔案時就會被找出來，不會等到遊戲執行時才發現。

例如 `Card.xlsx` 的內容是：

| | A | B | C | D | E | F | G |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 標籤 | | B | B | B | B | |
| 2 | 型別 | int | string | int | int>Skill | int[]>Guest | |
| 3 | 名稱 | ID | Name | Cost | SkillID | GuestID | |
| 4 | 註解 | 編號 | 名稱 | 費用 | 技能 | 喜歡的顧客 | 企劃筆記 |
| 5 | | 101 | 招牌定食 | 2 | 311 | 1, 2 | 開場就有 |

Sheeter 會產生 `card.json`：

```json
{
    "101": {
        "ID": 101,
        "Name": "招牌定食",
        "Cost": 2,
        "SkillID": 311,
        "GuestID": [
            1,
            2
        ]
    }
}
```

完整的範例在 [Example](Example)。執行 `sheeter build --config Example/sheeter.yaml` 可以產生檔案，或把 `sheeter.exe` 複製到 `Example/` 後雙擊。

- [給企劃](#給企劃)：填表、產生檔案、處理錯誤
- [給開發者](#給開發者)：安裝、設定、載入資料、CI

## 給企劃

### 產生檔案

1. 在遊戲專案中找到 `sheeter.exe`，雙擊開啟。它要和 `sheeter.yaml` 放在同一個目錄，找不到時請詢問開發者。
2. 視窗會一直開著。每次在 Excel 存檔，Sheeter 就會自動檢查並更新檔案。
3. 看到綠色的 `✓` 表示成功，看到紅色的 `✗` 表示有內容要修正。
4. 用完後按 Ctrl+C，或直接關閉視窗。

### 填表

前 4 列是表頭，第 5 列起是資料：

| 列 | 內容 | 說明 |
| --- | --- | --- |
| 1 | 標籤 | 決定這一欄要不要輸出，由開發者決定用哪些字母 |
| 2 | 型別 | 這一欄可以填什麼內容 |
| 3 | 名稱 | 程式使用的英文名稱 |
| 4 | 註解 | 給人看的說明 |

- A 欄決定一筆資料要不要輸出。空白表示輸出，還沒完成的資料填 `ignore`。
- B 欄是編號，不可空白、重複或填 0。
- 沒有標籤的欄位不會輸出，也不會檢查，可以用來寫筆記。
- 只有編號、沒有其他輸出欄位的表格，請詢問開發者要不要在 B 欄填標籤。
- 資料中間不可有空白列。空白列之後還有內容時是錯誤，筆記請寫在沒有標籤的欄位。
- 檔名或工作表名稱以 `_` 開頭時會略過，可以用來試算或放草稿。

常用的型別：

| 型別 | 內容 | 範例 |
| --- | --- | --- |
| `int` | 整數 | `15` |
| `float` | 可以有小數的數字 | `0.75` |
| `bool` | 是或否 | `true`、`false` |
| `string` | 文字 | `招牌定食` |
| `int[]` | 多個整數，以半形逗號分隔 | `101, 102` |
| `int>Skill` | `Skill` 表格中的編號，0 或空白表示沒有 | `311` |

所有型別與完整的規則見[表格規則](Design/1.0.表格規則.md)。

### 看到錯誤時

```text
✗ 21:15:08  2 個錯誤，輸出仍是上一次成功的內容

  gamedata/Card.xlsx › Card › E5   SkillID
    找不到「999」，表格 Skill 沒有這個索引

  gamedata/Guest.xlsx › Guest › D6   Patience
    「三」不是整數
```

每個錯誤的第一行是位置，依序是檔案、工作表、儲存格與欄位名稱，第二行是原因。Sheeter 會一次列出所有錯誤，可以全部改完再存檔。存檔後會自動重新檢查。有錯誤時不會更新任何檔案，遊戲仍使用上一次成功的內容。

| 訊息 | 處理方式 |
| --- | --- |
| 請把儲存格改成文字格式再重新輸入 | Excel 自動改了輸入的內容，例如把 `1/2` 變成日期。把儲存格的格式改成「文字」，再輸入一次 |
| 找不到「999」，表格 Skill 沒有這個索引 | 編號打錯，或是那筆資料還標著 `ignore` |
| 前面有空白列，這裡以後的資料不會輸出 | 刪除中間的空白列 |
| 所有欄位都沒有標籤，無法決定輸出到哪一組 | 在要輸出的欄位填標籤。還沒完成的表格，把工作表名稱改成以 `_` 開頭 |
| 不可使用合併儲存格 | 取消合併，並在每一格填入內容 |
| 後續檢查失敗 | 檔案已經更新，但是遊戲專案自己的檢查沒有通過。依畫面上的訊息修正 |

## 給開發者

### 安裝

從 [Releases](https://github.com/yinweli/Sheeter/releases) 下載 Windows、Linux 或 macOS 的執行檔，或用 Go 安裝：

```sh
go install github.com/yinweli/Sheeter/v4/Source/cmd/sheeter@latest
```

企劃要雙擊使用時，把 `sheeter.exe` 和設定檔放在同一個目錄。

從 v3 升級時，請先看 [CHANGELOG](CHANGELOG.md) 的升級方式。

### 設定檔

在遊戲專案中建立 `sheeter.yaml`：

```yaml
source:           # 要讀取的 Excel 檔案或目錄
  - gamedata
tag: B            # 要輸出的標籤
data: sheetdata   # JSON 的輸出目錄
go: sheet         # Go 程式碼的輸出目錄，不需要時省略
```

程式碼可以產生多種語言，各自指定輸出目錄：

| 項目 | 語言 | 環境 |
| --- | --- | --- |
| `go` | Go | 只使用標準函式庫 |
| `csharp` | C# | Unity 6、.NET，需要安裝 Newtonsoft.Json |
| `typescript` | TypeScript | 4.9 以上，用在瀏覽器或 Node，不需要安裝套件 |
| `python` | Python | 3.11 以上，只使用標準函式庫 |
| `gdscript` | GDScript | Godot 4.4 以上，不需要外掛 |
| `cpp` | C++ | C++17 以上，需要 nlohmann/json 3.10 以上 |

- 路徑以設定檔所在的目錄為準，`/` 與 `\` 在各平台都能使用。
- 每個輸出目錄都要不同，只有大小寫不同時視為相同。
- 標籤的每個字母各自獨立，欄位有任一個相同的字母就會輸出。例如 `tag: BS` 會輸出標籤是 `B`、`S` 或 `BC` 的欄位。
- 使用 Prettier、ESLint 或 Black 等工具時，要排除輸出目錄。排版改變內容後，`sheeter check` 會認為檔案不是最新的。
- 輸出目錄由 Sheeter 管理。表格刪除後，它之前產生的檔案也會刪除。清單記錄在目錄中的 `.sheeter`，請一起提交到 Git。

伺服器與客戶端需要不同的欄位時，以 `output` 輸出成多組。每一組有自己的標籤與目錄：

```yaml
source:
  - gamedata
output:
  - tag: S
    data: server/sheetdata
    go: server/sheet
  - tag: C
    data: client/Assets/Resources/SheetData
    csharp: client/Assets/Script/SheetData
```

- 標籤是 `S` 的欄位只輸出到伺服器，`C` 只輸出到客戶端，`SC` 兩邊都輸出。
- 沒有任何欄位符合標籤的表格，不會出現在那一組。只有編號的表格，在 B 欄填標籤決定輸出到哪一組。
- 由一組改成多組時，所有欄位都沒有標籤的表格會變成錯誤，要補上標籤。

加上 `after`，可以在成功後執行遊戲專案自己的檢查。清單的第一項是程式，其餘是參數：

```yaml
after: [roditool, sheet, --data, sheetdata]
```

`after` 會執行設定檔指定的程式，只應在信任的專案使用。

### 命令

| 命令 | 作用 |
| --- | --- |
| `sheeter build` | 檢查表格並產生檔案 |
| `sheeter check` | 檢查表格，並確認產生的檔案是最新的，不寫入檔案 |
| `sheeter watch` | 監看表格，每次存檔後自動產生檔案。雙擊 `sheeter.exe` 時執行這個命令 |
| `sheeter version` | 顯示版本 |

設定檔不在目前的目錄時用 `--config` 指定路徑，`--tag` 可以取代設定檔的標籤，但設定檔有兩組以上的輸出時不可使用。執行 `sheeter build --help` 可以查看說明。

有任何錯誤時，結束碼是 1，而且不更新檔案。只有 `after` 失敗時，檔案已經更新。完整的規則見[命令與設定](Design/1.1.命令與設定.md)。

### 載入資料

載入時只要缺少檔案、內容損壞，或 JSON 與程式碼的欄位不同，都會失敗，不會讓資料無聲變成 0。

#### Go

```go
data, err := sheeter.Load(os.DirFS("sheetdata"))

if err != nil {
    return err
}

card := data.Card.Get(101)              // 沒有這個編號時是 nil
skill := data.Skill.Get(card.SkillID)   // 取得引用的資料
fmt.Println(card.Name, skill.Name)

for _, id := range data.Guest.Keys() {  // 編號由小到大
    fmt.Println(data.Guest.Get(id).Name)
}
```

- 產生的程式碼只使用標準函式庫，套件名稱是 `sheeter`。
- `Load` 的參數是 `fs.FS`，所以也能使用 `embed.FS`。

#### C# 與 Unity

.NET 專案先安裝 `Newtonsoft.Json`，再從目錄載入：

```csharp
using System;
using System.IO;
using SheeterData;

var data = Sheeter.Load(name => File.ReadAllText(Path.Combine("sheetdata", name)));
var card = data.Card.Get(101);              // 沒有這個編號時是 null
var skill = data.Skill.Get(card!.SkillID);  // 取得引用的資料
Console.WriteLine(card.Name + " " + skill!.Name);

foreach (var id in data.Guest.Keys())       // 編號由小到大
{
    Console.WriteLine(data.Guest.Get(id)!.Name);
}
```

Unity 專案在 Package Manager 選擇 Install package by name，安裝 `com.unity.nuget.newtonsoft-json`。JSON 輸出到 `Assets/Resources/SheetData` 時：

```csharp
using System.IO;
using SheeterData;
using UnityEngine;

var data = Sheeter.Load(name =>
    Resources.Load<TextAsset>("SheetData/" + Path.GetFileNameWithoutExtension(name)).text);
```

- 使用 Addressables 等非同步的方式時，先依 `Sheeter.FileName` 取得所有檔案的內容，再呼叫 `Load`。
- 失敗時丟出 `InvalidDataException`。
- 可以用 IL2CPP 打包，不需要設定 `link.xml`。
- 資料的類別是 `partial`，可以在其他檔案加入自己的方法。
- 表格與 Unity 的類別同名時，例如 `Random`，以 `var` 宣告變數，或以 `using RandomData = SheeterData.Random;` 指定別名。
- 欄位不可與所在的表格同名，表格不可命名為 `FileName`。

#### TypeScript

Node 從目錄載入，輸出目錄是 `sheet` 時：

```typescript
import { readFile } from "node:fs/promises";
import { Sheeter } from "./sheet/sheeter"; // 依專案的設定，可能要加上 .js 或 .ts

const data = await Sheeter.load((name) => readFile(`sheetdata/${name}`, "utf8"));
const card = data.Card.get(101); // 沒有這個編號時是 undefined

if (card !== undefined) {
    console.log(card.Name, data.Skill.get(card.SkillID)?.Name); // 取得引用的資料
}

for (const guest of data.Guest.data.values()) { // 編號由小到大
    console.log(guest.Name);
}
```

瀏覽器從網路載入：

```typescript
const data = await Sheeter.load(async (name) => {
    const response = await fetch(`/sheetdata/${name}`);

    if (response.ok === false) {
        throw new Error(`HTTP ${response.status}`);
    }

    return response.text();
});
```

- 失敗時以 `Error` 拒絕。
- 只能正確表示 -9007199254740991 到 9007199254740991 之間的整數。`long` 欄位超出範圍時，`sheeter build` 會列為錯誤，請把型別改為 `string`，或不輸出到這一組。

#### Python

輸出目錄是 `sheet` 時：

```python
from pathlib import Path

from sheet.sheeter import Sheeter

data = Sheeter.load(lambda name: Path("sheetdata", name).read_bytes())
card = data.Card.get(101)  # 沒有這個編號時是 None

if card is not None:
    skill = data.Skill.get(card.SkillID)  # 取得引用的資料
    print(card.Name, skill.Name if skill else "")

for guest in data.Guest.data.values():  # 編號由小到大
    print(guest.Name)
```

- 失敗時丟出 `ValueError`。
- 表格與欄位不可命名為 `None`、`True` 或 `False`。

#### GDScript

JSON 放在 Godot 專案的 `sheetdata` 目錄時：

```gdscript
extends Node


func _ready() -> void:
    var data: Sheeter = Sheeter.load(func(file: String) -> String:
        return FileAccess.get_file_as_string("res://sheetdata/" + file))

    if data == null:
        return # 失敗的原因在 Godot 的錯誤訊息中

    var card: Sheeter.CardRow = data.card.fetch(101) # 沒有這個編號時是 null

    if card != null:
        var skill: Sheeter.SkillRow = data.skill.fetch(card.skill_id) # 取得引用的資料
        print(card.name, " ", skill.name)

    for guest: Sheeter.GuestRow in data.guest.data.values(): # 編號由小到大
        print(guest.name)
```

- 表格與欄位的名稱改為小寫加底線，例如 `SkillID` 是 `skill_id`。Godot 不允許變數與內建類別同名，例如 `Image`。名稱是 GDScript 的保留字時，最後會加上底線，例如 `class_`。
- 失敗時回傳 `null`，並顯示錯誤。
- 只能正確表示 -9007199254740991 到 9007199254740991 之間的整數，規則與 TypeScript 相同。
- `double` 大約只有前 11 位有效數字與表格相同，需要完整的內容時改用 `string`。
- 一個 Godot 專案只能有一份 `sheeter.gd`。Godot 建立的 `sheeter.gd.uid` 要一起提交到 Git。
- 遊戲的 `class_name` 不可與產生的類別同名，例如 `CardRow` 與 `CardReader`。

#### C++

安裝 [nlohmann/json](https://github.com/nlohmann/json)，並把 `sheeter.cpp` 加入專案一起編譯。輸出目錄是 `sheet` 時：

```cpp
#include <fstream>
#include <iostream>
#include <iterator>
#include <string>

#include "sheet/sheeter.h"

int main() {
    const auto data = sheeter::Sheeter::Load([](const std::string& name) {
        std::ifstream file("sheetdata/" + name, std::ios::binary);
        return std::string(std::istreambuf_iterator<char>(file), {});
    });
    const auto* card = data.Card.Get(101); // 沒有這個編號時是 nullptr

    if (card != nullptr) {
        const auto* skill = data.Skill.Get(card->SkillID); // 取得引用的資料
        std::cout << card->Name << " " << (skill != nullptr ? skill->Name : "") << "\n";
    }

    for (const auto& guest : data.Guest.Data) { // 編號由小到大
        std::cout << guest.second.Name << "\n";
    }
}
```

- 失敗時丟出 `std::runtime_error`。
- 文字是 UTF-8。Windows 的終端機要先執行 `chcp 65001` 才能正確顯示中文。
- 自己的程式有中文註解時，Visual Studio 專案要加上編譯選項 `/utf-8`，否則註解的下一行可能失去作用。Sheeter 產生的檔案不受影響。
- Visual Studio 專案使用預先編譯標頭時，要對 `sheeter.cpp` 關閉這項設定。
- 使用 Visual Studio 而且表格超過約 100 張時，要對 `sheeter.cpp` 加上編譯選項 `/bigobj`，否則會出現錯誤 C1128。
- 欄位不可與所在的表格同名。`NULL`、`EOF`、`OVERFLOW` 等標準函式庫的巨集不能當成名稱，完整的清單見 [C++ 程式碼](Design/1.7.Cpp程式碼.md#名稱的限制)。
- 不支援關閉例外的專案，例如 Unreal Engine 的預設設定。

產生的內容見[輸出](Design/1.2.輸出.md)、[C# 程式碼](Design/1.3.CSharp程式碼.md)、[TypeScript 程式碼](Design/1.4.TypeScript程式碼.md)、[Python 程式碼](Design/1.5.Python程式碼.md)、[GDScript 程式碼](Design/1.6.GDScript程式碼.md)與 [C++ 程式碼](Design/1.7.Cpp程式碼.md)。

### GitHub Actions

`sheeter check` 會擋下填錯的表格，以及改了表格卻沒有重新產生檔案的情況。錯誤也會顯示在該次執行的摘要頁。

```yaml
name: sheet

on:
  pull_request:

jobs:
  sheet:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-go@v6
        with:
          go-version: stable
      - run: go install github.com/yinweli/Sheeter/v4/Source/cmd/sheeter@v4.3.0
      - run: sheeter check
```

指定版本可以避免新版本改變結果。

## 維護 Sheeter

行為的規格見[設計文件](Design/總覽.md)，工作規則見 [CLAUDE.md](CLAUDE.md)。

## 授權

[MIT](LICENSE)
