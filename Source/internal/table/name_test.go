package table

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJoinName(t *testing.T) {
	testcase := []struct{ file, sheet, expected string }{
		{"Card", "Card", "Card"},
		{"Card", "card", "Card"},
		{"card", "CARD", "Card"},
		{"Card", "data", "CardData"},
		{"card_group", "data", "CardGroupData"},
		{"card_group", "CardGroup", "CardGroup"},
		{"Card", "1", "Card1"},
		{"card__group_", "my_Data2", "CardGroupMyData2"},
	}

	for _, itor := range testcase {
		require.Equal(t, itor.expected, joinName(itor.file, itor.sheet), "%s %s", itor.file, itor.sheet)
	} // for
}

func TestFileName(t *testing.T) {
	require.Equal(t, "cardData", FileName("CardData"))
	require.Equal(t, "c", FileName("C"))
}
