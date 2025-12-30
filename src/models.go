package src

import "strconv"

type Election struct {
	ElectionID   string           `json:"election_id"`
	Districts    map[int]District `json:"districts"`
	districtIDs  []int
	Parties      map[int]Party `json:"parties"`
	partiesIDs   []int
	Candidates   map[int]map[int]map[int]Candidate `json:"candidates"`
	candidatesIDs map[int]map[int][]int
}

type District struct {
	Name     string `json:"name"`
	Mandates int    `json:"mandates"`
}

type Party struct {
	Name string `json:"name"`
}

type Candidate struct {
	Name  string `json:"name"`
	Votes int    `json:",omitempty"`
}

type Identifiable interface {
	GetName() string
}

func (e Election) GetDistrictIDs() []int {
	if e.districtIDs == nil {
		for districtID := range e.Districts {
			e.districtIDs = append(e.districtIDs, districtID)
		}
	}
	return e.districtIDs
}

func (e Election) GetPartyIDs() []int {
	if e.partiesIDs == nil {
		for partyID := range e.Parties {
			e.partiesIDs = append(e.partiesIDs, partyID)
		}
	}
	return e.partiesIDs
}

func (e Election) GetCandidateIDs(districtID int, partyID int) []int {
	if e.candidatesIDs == nil {
		e.candidatesIDs = make(map[int]map[int][]int)
	}
	if e.candidatesIDs[districtID] == nil {
		e.candidatesIDs[districtID] = make(map[int][]int)
	}
	if e.candidatesIDs[districtID][partyID] == nil {
		candidates, ok := e.Candidates[districtID][partyID]
		if ok {
			candidatesIDs := make([]int, 0, len(candidates))
			for candidateID := range candidates {
				candidatesIDs = append(candidatesIDs, candidateID)
			}
			e.candidatesIDs[districtID][partyID] = candidatesIDs
		} else {
			e.candidatesIDs[districtID][partyID] = []int{}
		}
	}

	return e.candidatesIDs[districtID][partyID]
}



func (d District) GetName() string { return d.Name }

func (p Party) GetName() string { return p.Name }

func (c Candidate) GetName() string { return c.Name }

//	func (e Election) GetCandidate(district string, party string, candidate string) (Candidate, int, bool) {
//		_, districtID, found := parseArgToItem(district, e.Districts)
//		if !found {
//			var zero Candidate
//			return zero, -1, false
//		}
//		_, partyID, found := parseArgToItem(party, e.Parties)
//		if !found {
//			var zero Candidate
//			return zero, -1, false
//		}
//		candidatesList, ok := e.Candidates[strconv.Itoa(districtID)][strconv.Itoa(partyID)]
//		if !ok {
//			var zero Candidate
//			return zero, -1, false
//		}
//		return parseArgToItem(candidate, candidatesList)
//	}
func parseArgToItem[T Identifiable](arg string, items map[int]T) (T, int, bool) {
	var zero T
	id, err := strconv.Atoi(arg)
	if err == nil {
		item, ok := items[id]
		if ok {
			return item, id, true
		}
		return zero, -1, false
	} else {
		for itemID, item := range items {
			if item.GetName() == arg {
				return item, itemID, true
			}
		}
	}

	return zero, -1, false
}
