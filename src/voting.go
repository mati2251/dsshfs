package src

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"

	"gonum.org/v1/gonum/stat/distuv"
)

const (
	voteThreshold = 5
	workers       = 10
)

func Vote(election Election) error {
	if flag.NArg() < 5 {
		return fmt.Errorf("not enough arguments for voting")
	}

	district, districtID, ok := parseArgToItem(flag.Arg(2), election.Districts)
	if !ok {
		fmt.Printf("Invalid district: %s\n", flag.Arg(2))
		os.Exit(1)
	}

	party, partyID, ok := parseArgToItem(flag.Arg(3), election.Parties)
	if !ok {
		fmt.Printf("Invalid party: %s\n", flag.Arg(3))
		os.Exit(1)
	}
	candidate, candidateID, ok := parseArgToItem(flag.Arg(4), election.Candidates[districtID][partyID])
	if !ok {
		fmt.Printf("Invalid candidate: %s\n", flag.Arg(4))
		os.Exit(1)
	}

	fmt.Printf("Voting for candidate %s (ID: %d) from party %s (ID: %d) in district %s (ID: %d)\n",
		candidate.Name, candidateID, party.Name, partyID, district.Name, districtID)

	uuid := GenerateUUID()

	err := castVote(districtID, partyID, candidateID, uuid)
	if err != nil {
		return err
	}

	return nil
}

func RetryVote(election Election) error {
	if flag.NArg() < 6 {
		return fmt.Errorf("not enough arguments for voting")
	}

	district, districtID, ok := parseArgToItem(flag.Arg(2), election.Districts)
	if !ok {
		fmt.Printf("Invalid district: %s\n", flag.Arg(2))
		os.Exit(1)
	}

	party, partyID, ok := parseArgToItem(flag.Arg(3), election.Parties)
	if !ok {
		fmt.Printf("Invalid party: %s\n", flag.Arg(3))
		os.Exit(1)
	}
	candidate, candidateID, ok := parseArgToItem(flag.Arg(4), election.Candidates[districtID][partyID])
	if !ok {
		fmt.Printf("Invalid candidate: %s\n", flag.Arg(4))
		os.Exit(1)
	}

	uuid := flag.Arg(5)

	fmt.Printf("Voting for candidate %s (ID: %d) from party %s (ID: %d) in district %s (ID: %d)\n",
		candidate.Name, candidateID, party.Name, partyID, district.Name, districtID)

	err := retryVote(districtID, partyID, candidateID, uuid)
	if err != nil {
		return err
	}

	return nil
}

func VoteLoad(election Election) error {
	if flag.NArg() < 5 {
		return fmt.Errorf("not enough arguments for vote load")
	}

	typ := flag.Arg(2)
	timeArg := flag.Arg(3)
	votesArg := flag.Arg(4)

	durationSeconds, err := strconv.Atoi(timeArg)
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	votesCount, err := strconv.Atoi(votesArg)
	if err != nil {
		return fmt.Errorf("invalid votes count: %w", err)
	}

	if durationSeconds <= 0 || votesCount <= 0 {
		return fmt.Errorf("duration and votes count must be positive integers")
	}

	votesChan := make(chan vote)

	wg := sync.WaitGroup{}

	interval := time.Duration(durationSeconds) * time.Second / time.Duration(votesCount)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	voutesCount := 0

	var preferences Preferences
	if typ == "random" {
		preferences = generatePreferences(election)
	} else {
		preferences = generatePreferencesDirichlet(election, votesCount)
	}
	preferences = weightsToVotes(preferences, votesCount)

	for range workers {
		go voter(votesChan, &wg)
	}
	for districtId := range preferences.Districts {
		for partyId := range preferences.Parties[districtId] {
			for candidateId := range preferences.Candidates[districtId][partyId] {
				candidateVotes := preferences.Candidates[districtId][partyId][candidateId]
				for range candidateVotes {
					votesChan <- vote{
						districtID:  districtId,
						partyID:     partyId,
						candidateID: candidateId,
					}
					voutesCount++
					<-ticker.C
				}
			}
		}
	}
	fmt.Printf("Submitted %d votes in %d seconds\n", voutesCount, durationSeconds)
	close(votesChan)
	wg.Wait()
	return nil
}

func voter(votesChan <-chan vote, wg *sync.WaitGroup) {
	wg.Add(1)
	count := 0
	for vote := range votesChan {
		uuid := GenerateUUID()
		err := castVote(vote.districtID, vote.partyID, vote.candidateID, uuid)
		if err != nil {
			fmt.Printf("Failed to cast vote: %v\n", err)
		}
		count++
	}
	wg.Done()
	fmt.Printf("Voter finished, cast %d votes\n", count)
}

func weightsToVotes(weights Preferences, votesCount int) Preferences {
	weights.Districts = normalizeVotes(weights.Districts, votesCount)

	for districtID := range weights.Districts {
		weights.Parties[districtID] = normalizeVotes(weights.Parties[districtID], weights.Districts[districtID])
	}

	for districtID := range weights.Parties {
		for partyID := range weights.Parties[districtID] {
			candWeights := weights.Candidates[districtID][partyID]
			weights.Candidates[districtID][partyID] = normalizeVotes(candWeights, weights.Parties[districtID][partyID])
		}
	}

	totalVotes := 0
	for _, v := range weights.Districts {
		totalVotes += v
	}
	if totalVotes != votesCount {
		fmt.Printf("Warning: total votes after normalization (%d) does not match expected votes count (%d)\n", totalVotes, votesCount)
	}

	for districtID := range weights.Districts {
		districtVotes := 0
		for _, v := range weights.Parties[districtID] {
			districtVotes += v
		}
		if districtVotes != weights.Districts[districtID] {
			fmt.Printf("Warning: district %d votes after normalization (%d) does not match expected district votes (%d)\n",
				districtID, districtVotes, weights.Districts[districtID])
		}
		for partyID := range weights.Parties[districtID] {
			partyVotes := 0
			for _, v := range weights.Candidates[districtID][partyID] {
				partyVotes += v
			}
			if partyVotes != weights.Parties[districtID][partyID] {
				fmt.Printf("Warning: district %d party %d votes after normalization (%d) does not match expected party votes (%d)\n",
					districtID, partyID, partyVotes, weights.Parties[districtID][partyID])
			}
		}
	}

	return weights
}

func normalizeVotes(weights map[int]int, totalVotes int) map[int]int {
	result := make(map[int]int)
	sumWeights := 0
	for _, w := range weights {
		sumWeights += w
	}

	if sumWeights == 0 {
		n := len(weights)
		for k := range weights {
			result[k] = totalVotes / n
		}
		return result
	}

	votesSum := 0
	for k, w := range weights {
		result[k] = w * totalVotes / sumWeights
		votesSum += result[k]
	}

	for k := range result {
		if votesSum < totalVotes {
			result[k] += totalVotes - votesSum
		}
		break
	}

	return result
}

func generatePreferences(e Election) Preferences {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	p := Preferences{
		Districts:  make(map[int]int),
		Parties:    make(map[int]map[int]int),
		Candidates: make(map[int]map[int]map[int]int),
	}

	partyIDs := e.GetPartyIDs()
	partiesWeights := make(map[int]int)
	usedWeights := 0
	for _, partyID := range partyIDs {
		var weight int
		max_val := min(58, 98-usedWeights)
		if max_val <= 0 {
			max_val = 1
		}
		weight = rng.Intn(max_val) + 3
		partiesWeights[partyID] = weight
		usedWeights += weight
	}
	if usedWeights < 100 {
		partiesWeights[partyIDs[0]] += 100 - usedWeights
	}

	for districtID := range e.Districts {
		p.Districts[districtID] = rng.Intn(100)
		p.Parties[districtID] = make(map[int]int)
		p.Candidates[districtID] = make(map[int]map[int]int)
		for partyID := range e.Parties {
			p.Parties[districtID][partyID] = rng.Intn(partiesWeights[partyID]) + partiesWeights[partyID]/2
			p.Candidates[districtID][partyID] = make(map[int]int)
			for candidateID := range e.Candidates[districtID][partyID] {
				p.Candidates[districtID][partyID][candidateID] = rng.Intn(100)
			}
		}
	}

	return p
}

func dirichlet(alpha []float64, rng *rand.Rand) []float64 {
	out := make([]float64, len(alpha))
	sum := 0.0

	for i, a := range alpha {
		g := distuv.Gamma{
			Alpha: a,
			Beta:  1.0,
			Src:   rng,
		}
		x := g.Rand()
		out[i] = x
		sum += x
	}

	for i := range out {
		out[i] /= sum
	}

	return out
}

func generatePreferencesDirichlet(e Election, totalVotes int) Preferences {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	p := Preferences{
		Districts:  make(map[int]int),
		Parties:    make(map[int]map[int]int),
		Candidates: make(map[int]map[int]map[int]int),
	}

	partyIDs := e.GetPartyIDs()
	districtCount := len(e.Districts)

	alphaParties := make([]float64, len(partyIDs))
	for i := range alphaParties {
		switch {
		case i < 2:
			alphaParties[i] = 8.0
		case i == 2:
			alphaParties[i] = 4.0
		default:
			alphaParties[i] = 1.2
		}
	}

	for districtID := range e.Districts {
		dVotes := totalVotes / districtCount
		p.Districts[districtID] = dVotes

		p.Parties[districtID] = make(map[int]int)
		p.Candidates[districtID] = make(map[int]map[int]int)

		partyShares := dirichlet(alphaParties, rng)

		for i, partyID := range partyIDs {
			share := partyShares[i]

			if share < voteThreshold/100.0 {
				p.Parties[districtID][partyID] = 0
				p.Candidates[districtID][partyID] = map[int]int{}
				continue
			}

			partyVotes := int(share * float64(dVotes))
			p.Parties[districtID][partyID] = partyVotes

			candidateIDs := e.GetCandidateIDs(districtID, partyID)

			alphaCandidates := make([]float64, len(candidateIDs))
			for i := range alphaCandidates {
				alphaCandidates[i] = 2.0 / float64(i+1)
			}

			cShares := dirichlet(alphaCandidates, rng)

			p.Candidates[districtID][partyID] = make(map[int]int)
			assigned := 0
			for i, cid := range candidateIDs {
				v := int(cShares[i] * float64(partyVotes))
				p.Candidates[districtID][partyID][cid] = v
				assigned += v
			}

			for cid := range p.Candidates[districtID][partyID] {
				if assigned < partyVotes {
					p.Candidates[districtID][partyID][cid]++
					assigned++
				}
			}
		}
	}

	return p
}
