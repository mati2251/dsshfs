package src

import "fmt"

func Results(election Election) error {
	districtIDs := election.GetDistrictIDs()
	for _, dID := range districtIDs {
		result := resultQuery.Bind(dID).Iter()
		var districtID, partyID, candidateID, votes int
		for result.Scan(&districtID, &partyID, &candidateID, &votes) {
			candidate := election.Candidates[districtID][partyID][candidateID]
			candidate.Votes = votes
			election.Candidates[districtID][partyID][candidateID] = candidate
		}
	}

	perPartyTotals := make(map[int]int)
	partyIDs := election.GetPartyIDs()
	for _, dID := range districtIDs {
		for _, pID := range partyIDs {
			for _, candidate := range election.Candidates[dID][pID] {
				perPartyTotals[pID] += candidate.Votes
			}
		}
	}

	totalVotes := 0
	for _, v := range perPartyTotals {
		totalVotes += v
	}

	passThresholdVotes := totalVotes * voteThreshold / 100
	isPassed := make(map[int]bool)

	fmt.Printf("Total Votes: %d\n", totalVotes)
	fmt.Println("Party Results:")
	for partyID, votes := range perPartyTotals {
		percentage := (float64(votes) / float64(totalVotes)) * 100
		fmt.Printf("Party: %d, Votes: %d, Percentage: %.2f%%\n", partyID, votes, percentage)
		if votes >= passThresholdVotes {
			isPassed[partyID] = true
		} else {
			isPassed[partyID] = false
			fmt.Printf("Party ID %d did not pass the threshold with %d votes\n", partyID, votes)
		}
	}

	return nil
}
