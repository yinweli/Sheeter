package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

// BenchmarkBuild 量測 4 個檔案, 共 8 萬列, 每列 20 欄的建置時間; 目標見 Design/2.0.系統架構「效能」
func BenchmarkBuild(b *testing.B) {
	path, err := program()
	require.NoError(b, err)
	root := b.TempDir()
	require.NoError(b, os.Mkdir(filepath.Join(root, "gamedata"), 0o750))
	require.NoError(b, os.WriteFile(filepath.Join(root, "sheeter.yaml"), []byte("source: [gamedata]\ntag: B\ncode: sheet\ndata: sheetdata\n"), 0o600))
	kind := []string{"int", "string", "int[]", "float", "int>Card1"}

	for file := range 4 {
		row := [][]any{{nil, nil}, {nil, "int"}, {nil, "ID"}, {nil, "編號"}}

		for i := range 19 {
			row[0] = append(row[0], "B")
			row[1] = append(row[1], kind[i%len(kind)])
			row[2] = append(row[2], fmt.Sprintf("Field%d", i))
			row[3] = append(row[3], "註解")
		} // for

		for i := range 20000 {
			line := []any{nil, i + 1}

			for j := range 19 {
				line = append(line, []any{i * j, fmt.Sprintf("第 %d 張卡牌", i), "1, 2,3", float64(j) + 0.5, i + 1}[j%len(kind)])
			} // for

			row = append(row, line)
		} // for

		name := fmt.Sprintf("Card%d", file+1)
		require.NoError(b, workbook.Write(filepath.Join(root, "gamedata", name+".xlsx"), []workbook.Sheet{{Name: name, Row: row}}))
	} // for

	for b.Loop() {
		require.NoError(b, os.RemoveAll(filepath.Join(root, "sheetdata")))
		command := exec.CommandContext(b.Context(), path, "build")
		command.Dir = root
		output, err := command.CombinedOutput()
		require.NoError(b, err, string(output))
	} // for
}
