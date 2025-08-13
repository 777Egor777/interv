package competition

type MemberStat struct {
	ID     int
	Amount int
}

type Champs struct {
	IDS    []int
	Amount int
}

type MemberResult struct {
	Amount    int
	DaysCount int
}

func getChamps(stat [][]MemberStat) Champs {
	memberResults := make(map[int]MemberResult)
	for _, dayResult := range stat {
		for _, playerDayResult := range dayResult {
			if _, ok := memberResults[playerDayResult.ID]; !ok {
				memberResults[playerDayResult.ID] = MemberResult{}
			}
			memberResult := memberResults[playerDayResult.ID]
			memberResult.DaysCount++
			memberResult.Amount += playerDayResult.Amount
			memberResults[playerDayResult.ID] = memberResult
		}
	}
	totalCountOfDays := len(stat)
	result := Champs{}
	maxAmount := 0
	for _, memberResult := range memberResults {
		if memberResult.DaysCount < totalCountOfDays {
			continue
		}
		maxAmount = max(maxAmount, memberResult.Amount)
	}
	result.Amount = maxAmount
	for memberID, memberResult := range memberResults {
		if memberResult.DaysCount == totalCountOfDays && memberResult.Amount == maxAmount {
			result.IDS = append(result.IDS, memberID)
		}
	}
	return result
}
