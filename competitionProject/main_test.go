package competition

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetChamps_WhenSingleChampionThenWorksCorrect(t *testing.T) {
	stat := [][]MemberStat{
		{{ID: 1, Amount: 5}, {ID: 2, Amount: 6}},
		{{ID: 1, Amount: 15}, {ID: 2, Amount: 10}},
	}

	got := getChamps(stat)
	want := Champs{IDS: []int{1}, Amount: 20}

	assert.ElementsMatch(t, want.IDS, got.IDS, "должен вернуть только ID чемпиона")
	assert.Equal(t, want.Amount, got.Amount, "сумма очков должна быть максимальной")
}

func TestGetChamps_WhenPotentialChampionMissedOneDayThenHeIsNotChampion(t *testing.T) {
	stat := [][]MemberStat{
		{{ID: 1, Amount: 5}, {ID: 2, Amount: 6}, {ID: 3, Amount: 1000000}},
		{{ID: 1, Amount: 15}, {ID: 2, Amount: 10}},
	}

	got := getChamps(stat)
	want := Champs{IDS: []int{1}, Amount: 20}

	assert.ElementsMatch(t, want.IDS, got.IDS, "должен вернуть только ID чемпиона")
	assert.Equal(t, want.Amount, got.Amount, "сумма очков должна быть максимальной")
}

func TestGetChamps_WhenTwoChampionsThenWorksCorrect(t *testing.T) {
	stat := [][]MemberStat{
		{{ID: 1, Amount: 5}, {ID: 2, Amount: 6}, {ID: 10, Amount: 19}},
		{{ID: 1, Amount: 15}, {ID: 2, Amount: 10}, {ID: 10, Amount: 1}},
	}

	got := getChamps(stat)
	want := Champs{IDS: []int{1, 10}, Amount: 20}

	assert.ElementsMatch(t, want.IDS, got.IDS, "должен вернуть только ID чемпиона")
	assert.Equal(t, want.Amount, got.Amount, "сумма очков должна быть максимальной")
}

func TestGetChamps_WhenAllMembersMissedSomeDayThenNoChampions(t *testing.T) {
	stat := [][]MemberStat{
		{{ID: 1, Amount: 5}, {ID: 2, Amount: 6}, {ID: 10, Amount: 19}},
		{{ID: 3, Amount: 15}, {ID: 4, Amount: 10}, {ID: 5, Amount: 1}},
	}

	got := getChamps(stat)
	want := Champs{}

	assert.ElementsMatch(t, want.IDS, got.IDS, "должен вернуть только ID чемпиона")
	assert.Equal(t, want.Amount, got.Amount, "сумма очков должна быть максимальной")
}
