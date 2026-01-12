package src

import (
	"fmt"

	gocql "github.com/apache/cassandra-gocql-driver/v2"
)

var (
	ballotQuery       *gocql.Query
	checkBallotQuery  *gocql.Query
	voteQuery         *gocql.Query
	resultQuery       *gocql.Query
	resultBallotQuery *gocql.Query
	clearQuery        *gocql.Query
	clearBallotsQuery *gocql.Query
)

func InitCassandraSession() (*gocql.Session, error) {
	cluster := gocql.NewCluster("172.28.0.10", "172.28.0.11", "172.28.0.12", "172.28.0.13")
	return cluster.CreateSession()
}

func InitQuery(session *gocql.Session) {
	ballotQuery = session.Query(`INSERT INTO elections.ballots (district_id, voter_id, party_id, candidate_id, voted_at) VALUES (?, ?, ?, ?, toTimestamp(now()))`).Consistency(gocql.Two)
	checkBallotQuery = session.Query(`SELECT COUNT(*) FROM elections.ballots WHERE district_id = ? AND voter_id = ?`).Consistency(gocql.Two)
	voteQuery = session.Query(`UPDATE elections.votes SET votes = votes + 1 WHERE district_id = ? AND party_id = ? AND candidate_id = ?`).Consistency(gocql.Two)
	resultQuery = session.Query(`SELECT district_id, party_id, candidate_id, votes FROM elections.votes WHERE district_id = ?`).Consistency(gocql.All)
	resultBallotQuery = session.Query(`SELECT voter_id, candidate_id, party_id FROM elections.ballots WHERE district_id = ?`).Consistency(gocql.All)
	clearQuery = session.Query(`TRUNCATE elections.votes`).Consistency(gocql.All)
	clearBallotsQuery = session.Query(`TRUNCATE elections.ballots`).Consistency(gocql.All)
}

func GenerateUUID() gocql.UUID {
	return gocql.TimeUUID()
}

func castVote(districtID, partyID, candidateID int, voterID gocql.UUID) error {
	err := ballotQuery.Bind(districtID, voterID, partyID, candidateID).Exec()
	if err != nil {
		return fmt.Errorf("error casting vote for voter %s: %w", voterID, err)
	}

	err = voteQuery.Bind(districtID, partyID, candidateID).Consistency(gocql.Quorum).Exec()
	if err != nil {
		return fmt.Errorf("error updating vote count for voter %s: %w", voterID, err)
	}

	var count int
	err = checkBallotQuery.Bind(districtID, voterID).Consistency(gocql.Quorum).Scan(&count)
	if err != nil {
		return fmt.Errorf("error verifying ballot for voter %s: %w", voterID, err)
	}

	return nil
}

func retryVote(districtID, partyID, candidateID int, voterID string) error {
	var count int
	err := checkBallotQuery.Bind(districtID, voterID).Scan(&count)
	if err != nil {
		return fmt.Errorf("error verifying ballot for voter %s: %w", voterID, err)
	}

	if count > 0 {
		fmt.Printf("Voter %s has already voted in district %d, skipping\n", voterID, districtID)
		return nil
	}

	uuid, err := gocql.ParseUUID(voterID)
	if err != nil {
		return fmt.Errorf("error parsing UUID for voter %s: %w", voterID, err)
	}

	err = ballotQuery.Bind(districtID, uuid, partyID, candidateID).Exec()
	if err != nil {
		return fmt.Errorf("error casting vote for voter %s: %w", voterID, err)
	}

	return nil
}

func ClearVotes() error {
	err := clearQuery.Exec()
	if err != nil {
		return fmt.Errorf("error clearing votes: %w", err)
	}
	err = clearBallotsQuery.Exec()
	if err != nil {
		return fmt.Errorf("error clearing ballots: %w", err)
	}
	return nil
}

func GetResults(e Election) (Election, error) {
	districtIDs := e.GetDistrictIDs()
	for _, dID := range districtIDs {
		result := resultQuery.Bind(dID).Iter()
		var districtID, partyID, candidateID, votes int
		for result.Scan(&districtID, &partyID, &candidateID, &votes) {
			candidate := e.Candidates[districtID][partyID][candidateID]
			candidate.Votes = votes
			e.Candidates[districtID][partyID][candidateID] = candidate
		}
	}
	return e, nil
}

func GetResultsOffical(e Election) (Election, error) {
	districtIDs := e.GetDistrictIDs()
	for _, dID := range districtIDs {
		districtResults := make(map[int]map[int]int)
		i := 0
		result := resultBallotQuery.Bind(dID).Iter()
		i++
		if i == 4 {
			break
		}
		var voterID gocql.UUID
		var partyID, candidateID int
		for result.Scan(&voterID, &candidateID, &partyID) {
			if districtResults[partyID] == nil {
				districtResults[partyID] = make(map[int]int)
			}
			districtResults[partyID][candidateID]++
		}
		for pID, candidates := range districtResults {
			for cID, votes := range candidates {
				candidate := e.Candidates[dID][pID][cID]
				candidate.Votes = votes
				e.Candidates[dID][pID][cID] = candidate
			}
		}
		err := result.Close()
		if err != nil {
			return e, fmt.Errorf("error getting official results for district %d: %w", dID, err)
		}
	}
	return e, nil
}
