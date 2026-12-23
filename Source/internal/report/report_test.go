package report

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestColumnName(t *testing.T) {
	for k, v := range map[int]string{1: "A", 26: "Z", 27: "AA", 702: "ZZ", 703: "AAA"} {
		require.Equal(t, v, ColumnName(k))
	} // for
}

func TestSort(t *testing.T) {
	issue := []Issue{
		{File: "b.xlsx"},
		{File: "a.xlsx", Sheet: "Two", Row: 1, Column: 1},
		{File: "a.xlsx", Sheet: "One", Row: 10, Column: 1},
		{File: "a.xlsx", Sheet: "One", Row: 9, Column: 27},
		{File: "a.xlsx", Sheet: "One", Row: 9, Column: 3, Message: "2"},
		{File: "a.xlsx", Sheet: "One", Row: 9, Column: 3, Message: "1"},
		{Message: "設定"},
	}
	expected := []Issue{issue[6], issue[5], issue[4], issue[3], issue[2], issue[1], issue[0]}
	Sort(issue)
	require.Equal(t, expected, issue)
}

func TestText(t *testing.T) {
	issue := []Issue{
		{Message: "找不到任何表格"},
		{File: "gamedata/Bad.xlsx", Message: "檔案已損壞"},
		{File: "gamedata/Card.xlsx", Sheet: "Card", Message: "名稱重複"},
		{File: "gamedata/Card.xlsx", Sheet: "Card", Row: 12, Column: 4, Field: "SkillID", Message: "找不到「305」，表格 Skill 沒有這個索引"},
		{File: "gamedata/Card.xlsx", Sheet: "Card", Row: 13, Column: 1, Message: "第一行\n第二行"},
		{File: "sheeter.yaml", Row: 3, Message: "不認得設定「autoKey」"},
	}
	require.Equal(t, `  找不到任何表格

  gamedata/Bad.xlsx
    檔案已損壞

  gamedata/Card.xlsx › Card
    名稱重複

  gamedata/Card.xlsx › Card › D12   SkillID
    找不到「305」，表格 Skill 沒有這個索引

  gamedata/Card.xlsx › Card › A13
    第一行
    第二行

  sheeter.yaml › 第 3 行
    不認得設定「autoKey」
`, Text(issue))
	require.Empty(t, Text(nil))
}

func TestGitHub(t *testing.T) {
	issue := []Issue{
		{File: "gamedata/Card.xlsx", Sheet: "Card", Row: 12, Column: 4, Field: "SkillID", Message: "找不到「305」，表格 Skill 沒有這個索引"},
		{File: "a,b:c.xlsx", Message: "50%\n第二行"},
		{Message: "找不到任何表格"},
		{File: "sheeter.yaml", Row: 3, Message: "不認得設定「autoKey」"},
	}
	require.Equal(t, `::error file=game/gamedata/Card.xlsx,title=Card › D12 SkillID::找不到「305」，表格 Skill 沒有這個索引
::error file=game/a%2Cb%3Ac.xlsx::50%25%0A第二行
::error::找不到任何表格
::error file=game/sheeter.yaml,line=3::不認得設定「autoKey」
`, GitHub(issue, "game"))
}
