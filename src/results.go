package src

import (
	"encoding/json"
	"fmt"
	"sort"
)

func Results(election Election) error {
	election, err := GetResults(election)
	if err != nil {
		return fmt.Errorf("error getting results: %w", err)
	}
	return results(election)
}

func OfficalResults(election Election) error {
	election, err := GetResultsOffical(election)
	if err != nil {
		return fmt.Errorf("error getting official results: %w", err)
	}
	return results(election)
}

func CompareResults(e Election) error {
	var clone Election
	data, _ := json.Marshal(e)
	json.Unmarshal(data, &clone)
	fastResults, err := GetResults(e)
	if err != nil {
		return fmt.Errorf("error getting fast results: %w", err)
	}
	officialResults, err := GetResultsOffical(clone)
	if err != nil {
		return fmt.Errorf("error getting official results: %w", err)
	}
	districtIDs := e.GetDistrictIDs()
	for _, dID := range districtIDs {
		partyIDs := e.GetPartyIDs()
		for _, pID := range partyIDs {
			candidateIDs := e.GetCandidateIDs(dID, pID)
			for _, cID := range candidateIDs {
				fastCandidate := fastResults.Candidates[dID][pID][cID]
				officialCandidate := officialResults.Candidates[dID][pID][cID]
				if fastCandidate.Votes != officialCandidate.Votes {
					fmt.Printf("Discrepancy found for Candidate %s ID %d in District %s ID %d, Party %s ID %d: Fast Votes = %d, Official Votes = %d\n",
						fastCandidate.GetName(), cID,
						e.Districts[dID].GetName(), dID,
						e.Parties[pID].GetName(), pID,
						fastCandidate.Votes, officialCandidate.Votes)
				}
			}
		}
	}
	return nil
}

func results(election Election) error {
	districtIDs := election.GetDistrictIDs()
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
	countPassed := 0

	fmt.Printf("Total Votes: %d\n", totalVotes)
	fmt.Println()
	fmt.Println("-------------------------")
	fmt.Println("Party Results:")
	for partyID, votes := range perPartyTotals {
		percentage := (float64(votes) / float64(totalVotes)) * 100
		fmt.Printf("Party: %s (%d), Votes: %d, Percentage: %.2f%%\n", election.Parties[partyID].GetName(), partyID, votes, percentage)
		if votes >= passThresholdVotes {
			isPassed[partyID] = true
			countPassed++
		} else {
			isPassed[partyID] = false
			fmt.Printf("Party %s ID %d did not pass the threshold with %d votes\n", election.Parties[partyID].GetName(), partyID, votes)
		}
	}

	fmt.Println("-------------------------")
	fmt.Println()

	fmt.Println()
	fmt.Println("-------------------------")

	totalMandatesPerParty := make(map[int]int)

	for _, DID := range districtIDs {
		districtTotalVotes := 0
		partyResults := make(map[int]int)
		for _, PID := range partyIDs {
			if !isPassed[PID] {
				continue
			}
			partyVotes := 0
			for _, candidate := range election.Candidates[DID][PID] {
				partyVotes += candidate.Votes
			}
			partyResults[PID] = partyVotes
			districtTotalVotes += partyVotes
		}

		quotients := make([]quotient, 0)
		maxDivider := election.Districts[DID].Mandates * countPassed

		for partyID, votes := range partyResults {
			for divider := 1; divider <= maxDivider; divider++ {
				quotients = append(quotients, quotient{
					partyID: partyID,
					divider: divider,
					value:   float64(votes) / float64(divider),
				})
			}
		}

		sort.Slice(quotients, func(i, j int) bool {
			return quotients[i].value > quotients[j].value
		})

		mandateCount := make(map[int]int)
		for i := 0; i < election.Districts[DID].Mandates; i++ {
			q := quotients[i]
			mandateCount[q.partyID]++
		}

		fmt.Printf("District %s ID %d Results:\n", election.Districts[DID].GetName(), DID)
		for partyID, votes := range partyResults {
			percentage := (float64(votes) / float64(districtTotalVotes)) * 100
			totalMandatesPerParty[partyID] += mandateCount[partyID]
			fmt.Printf("Party: %s ID %d, Votes: %d, Percentage: %.2f%%, Mandates: %d\n",
				election.Parties[partyID].GetName(),
				partyID,
				votes,
				percentage,
				mandateCount[partyID])
			candidates := election.GetCandidateIDs(DID, partyID)
			sort.Slice(candidates, func(i, j int) bool {
				return election.Candidates[DID][partyID][candidates[i]].Votes >
					election.Candidates[DID][partyID][candidates[j]].Votes
			})
			for i := 0; i < mandateCount[partyID]; i++ {
				candidateID := candidates[i]
				candidate := election.Candidates[DID][partyID][candidateID]
				fmt.Printf("	Elected Candidate: %s ID %d, Votes: %d\n",
					candidate.GetName(),
					candidateID,
					candidate.Votes)
			}
		}
	}

	fmt.Println("-------------------------")
	fmt.Println()

	fmt.Println()
	fmt.Println("-------------------------")
	fmt.Println("Overall Mandates:")
	for partyID, mandates := range totalMandatesPerParty {
		fmt.Printf("Party: %s ID %d, Total Mandates: %d\n",
			election.Parties[partyID].GetName(),
			partyID,
			mandates)
	}

	return nil
}
