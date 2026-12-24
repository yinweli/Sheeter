package table

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

func TestCheckName(t *testing.T) {
	item := []*Table{
		parse(t, "a/Card.xlsx", "int", "string"),
		parse(t, "b/card.xlsx", "int", "string"),
		parse(t, "Sheeter.xlsx", "int", "string"),
		parse(t, "LOAD.xlsx", "int", "string"),
		parse(t, "Skill.xlsx", "int", "string"),
		parse(t, "SkillReader.xlsx", "int", "string"),
	}
	issue := Check(item, true)
	report.Sort(issue)
	require.Equal(t, []report.Issue{
		{File: "LOAD.xlsx", Sheet: "Data", Message: "表格不可命名為 LOAD"},
		{File: "Sheeter.xlsx", Sheet: "Data", Message: "表格不可命名為 Sheeter"},
		{File: "SkillReader.xlsx", Sheet: "Data", Message: "表格 SkillReader 與表格 Skill 產生的程式碼衝突，請改用其他名稱"},
		{File: "a/Card.xlsx", Sheet: "Data", Message: "表格名稱 Card 與 b/card.xlsx › Data 重複"},
		{File: "b/card.xlsx", Sheet: "Data", Message: "表格名稱 Card 與 a/Card.xlsx › Data 重複"},
	}, issue)
}

func TestCheckReference(t *testing.T) {
	skill := parse(t, "Skill.xlsx", "int", "string", []any{nil, 311, "重擊"}, []any{"ignore", 312, "還沒想好"}, []any{nil, 313, "治療"})
	stage := parse(t, "Stage.xlsx", "long", "string", []any{nil, 1, "一"})
	setting := parse(t, "Setting.xlsx", "string", "string", []any{nil, "Start", "1"})
	testcase := []struct {
		name     string
		kind     string
		value    []any
		expected []report.Issue
	}{
		{"存在", "int>Skill", []any{311, "313"}, nil},
		{"沒有指定", "int>Skill", []any{nil, 0, "0"}, nil},
		{"找不到", "int>Skill", []any{311, 305}, []report.Issue{at("C6", "Value", "找不到「305」，表格 Skill 沒有這個索引")}},
		{"略過的資料列", "int>Skill", []any{312}, []report.Issue{at("C5", "Value", "找不到「312」，表格 Skill 沒有這個索引")}},
		{"陣列", "int[]>Skill", []any{"311,0,305,306", nil}, []report.Issue{
			at("C5", "Value", "找不到「305」，表格 Skill 沒有這個索引"),
			at("C5", "Value", "找不到「306」，表格 Skill 沒有這個索引"),
		}},
		{"long", "long>Stage", []any{1, 0, 2}, []report.Issue{at("C7", "Value", "找不到「2」，表格 Stage 沒有這個索引")}},
		{"long 陣列", "long[]>Stage", []any{"1,0", "1,2"}, []report.Issue{at("C6", "Value", "找不到「2」，表格 Stage 沒有這個索引")}},
		{"文字", "string>Setting", []any{"Start", nil, "start"}, []report.Issue{at("C7", "Value", "找不到「start」，表格 Setting 沒有這個索引")}},
		{"文字的 0", "string[]>Setting", []any{"0"}, []report.Issue{at("C5", "Value", "找不到「0」，表格 Setting 沒有這個索引")}},
		{"找不到表格", "int>Skil", []any{311}, []report.Issue{at("C2", "Value", "找不到表格「Skil」")}},
		{"表格名稱區分大小寫", "int>skill", []any{311}, []report.Issue{at("C2", "Value", "找不到表格「skill」")}},
		{"型別不同", "long>Skill", []any{311}, []report.Issue{at("C2", "Value", "表格 Skill 的索引是 int，不能用 long 引用")}},
		{"引用自己", "int>Card", []any{2, 3}, []report.Issue{at("C6", "Value", "找不到「3」，表格 Card 沒有這個索引")}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			row := [][]any{}

			for i, value := range itor.value {
				row = append(row, []any{nil, i + 1, value})
			} // for

			card := parse(t, "Card.xlsx", "int", itor.kind, row...)
			card.Name, card.Sheet = "Card", "Card"
			issue := Check([]*Table{card, skill, stage, setting}, true)
			report.Sort(issue)
			require.Equal(t, itor.expected, issue)
		})
	} // for
}

func TestCheckReferenceIndex(t *testing.T) {
	skill := parse(t, "Skill.xlsx", "int", "string", []any{nil, 1, "重擊"})
	detail := parse(t, "Detail.xlsx", "int>Skill", "string", []any{nil, 1, "一"}, []any{nil, 2, "二"})
	require.Equal(t, []report.Issue{{File: "Detail.xlsx", Sheet: "Data", Row: 6, Column: 2, Field: "ID", Message: "找不到「2」，表格 Skill 沒有這個索引"}}, Check([]*Table{skill, detail}, true))
}

func TestCheckReferenceHidden(t *testing.T) {
	card, issue := Parse("Card.xlsx", sheet("Card", [][]any{{nil, nil, "C"}, {nil, "int", "int>Skil"}, {nil, "ID", "SkillID"}, {nil}, {nil, 1, 305}}), "B")
	require.Empty(t, issue)
	require.Equal(t, []report.Issue{at("C2", "SkillID", "找不到表格「Skil」")}, Check([]*Table{card}, true))
}

// TestCheckChain 測試一個錯誤不會引出一連串錯誤
func TestCheckChain(t *testing.T) {
	card := parse(t, "Card.xlsx", "int", "int>Skill", []any{nil, 1, 305}, []any{nil, 2, 311})

	// 索引的型別有錯時, 不知道有哪些索引
	broken, issue := Parse("Skill.xlsx", sheet("Skill", [][]any{{nil, nil, "B"}, {nil, "Int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, 311}}), "B")
	require.Len(t, issue, 1)
	require.Empty(t, Check([]*Table{card, broken}, true))

	// 其他欄位的表頭有錯時, 索引仍然可以引用
	broken, issue = Parse("Skill.xlsx", sheet("Skill", [][]any{{nil, nil, "B"}, {nil, "int", "Int"}, {nil, "ID", "Cost"}, {nil}, {nil, 311}}), "B")
	require.Len(t, issue, 1)
	require.Len(t, Check([]*Table{card, broken}, true), 1)
	require.Empty(t, Check([]*Table{card}, false)) // 有檔案無法讀取時, 不知道缺少哪些表格

	// 其他欄位有錯時, 索引仍然可以引用
	half, issue := Parse("Skill.xlsx", sheet("Skill", [][]any{{nil, nil, "B"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, 311, "三"}, {nil, 305}}), "B")
	require.Len(t, issue, 1)
	require.Empty(t, Check([]*Table{card, half}, true))

	// 有索引無法解析時, 不知道缺少哪些索引
	for _, itor := range [][][]any{{{nil, "311x"}}, {{nil, nil, 1}}, {{nil, 0}}, {{nil, 1}, {}, {nil, "31l"}}} {
		half, issue = Parse("Skill.xlsx", sheet("Skill", append([][]any{{nil, nil, "B"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}}, itor...)), "B")
		require.NotEmpty(t, issue)
		require.Empty(t, Check([]*Table{card, half}, true))
	} // for

	// 索引重複時仍然知道有哪些索引
	half, issue = Parse("Skill.xlsx", sheet("Skill", [][]any{{nil}, {nil, "int"}, {nil, "ID"}, {nil}, {nil, 311}, {nil, 311}}), "B")
	require.Len(t, issue, 1)
	require.Len(t, Check([]*Table{card, half}, true), 1)

	// 引用的內容有錯時不重複回報
	wrong, issue := Parse("Guest.xlsx", sheet("Guest", [][]any{{nil, nil, "B"}, {nil, "int", "int>Card"}, {nil, "ID", "CardID"}, {nil}, {nil, 1, "三"}}), "B")
	require.Len(t, issue, 1)
	require.Empty(t, Check([]*Table{wrong, parse(t, "Card.xlsx", "int", "string")}, true))

	// 檔名有錯時, 不知道引用的是不是這張表格
	unnamed, issue := Parse("技能.xlsx", sheet("Skill", [][]any{{nil}, {nil, "int"}, {nil, "ID"}}), "B")
	require.Len(t, issue, 1)
	require.Empty(t, Check([]*Table{card, unnamed}, true))

	// 名稱重複時不知道引用的是哪一張
	first, second := parse(t, "a/Skill.xlsx", "int", "string"), parse(t, "b/Skill.xlsx", "int", "string")
	first.Name, second.Name = "Skill", "Skill"
	require.Len(t, Check([]*Table{card, first, second}, true), 2)
}

// parse 產生有兩個欄位的表格; 工作表名稱是 Data, 但表格名稱只取檔名
func parse(t *testing.T, file, index, kind string, row ...[]any) *Table {
	t.Helper()
	result, issue := Parse(file, sheet("Data", append([][]any{{nil, nil, "B"}, {nil, index, kind}, {nil, "ID", "Value"}, {nil}}, row...)), "B")
	require.Empty(t, issue)
	result.Name = result.Name[:len(result.Name)-len("Data")]
	return result
}
