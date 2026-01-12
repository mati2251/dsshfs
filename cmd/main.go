package main

import (
	"encoding/json"
	"flag"
	"fmt"
	e "github.com/mati2251/ddhondt/src"
	"os"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <election file> <cmd>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Commands:\n")
		fmt.Fprintf(os.Stderr, "  vote <district> <party> <candidate>   	Cast a vote\n")
		fmt.Fprintf(os.Stderr, "  vote-load <time in seconds> <votes count> 	Generate vote load\n")
		fmt.Fprintf(os.Stderr, "  clear                                	Clear all votes\n")
		fmt.Fprintf(os.Stderr, "  results                              	Calculate and display results\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	filePath := flag.Arg(0)

	if filePath == "" || flag.NArg() < 2 {
		flag.Usage()
		os.Exit(1)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	var election e.Election
	if err := json.Unmarshal(data, &election); err != nil {
		fmt.Printf("Invalid JSON: %v\n", err)
		os.Exit(1)
	}
	if len(election.Districts) == 0 {
		fmt.Println("Validation error: no districts found")
		os.Exit(1)
	}

	if len(election.Parties) == 0 {
		fmt.Println("Validation error: no parties found")
		os.Exit(1)
	}

	for districtId, districtCandidates := range election.Candidates {
		if len(districtCandidates) == 0 {
			fmt.Printf("Validation error: no candidates found for a %d district\n", districtId)
			os.Exit(1)
		}
		for partyId, partyCandidates := range districtCandidates {
			if len(partyCandidates) == 0 {
				fmt.Printf("Validation error: no candidates found for a %d district and %d party\n", districtId, partyId)
				os.Exit(1)
			}
		}
	}

	session, err := e.InitCassandraSession()
	if err != nil {
		fmt.Printf("Failed to connect to Cassandra: %v\n", err)
		os.Exit(1)
	}

	defer session.Close()

	e.InitQuery(session)

	cmd := flag.Arg(1)
	switch cmd {
	case "vote":
		if err := e.Vote(election); err != nil {
			fmt.Printf("Error voting, contant with administrator: %v\n", err)
			os.Exit(1)
		}
	case "retry-vote":
		if err := e.RetryVote(election); err != nil {
			fmt.Printf("Error retrying vote, contant with administrator: %v\n", err)
		}
	case "vote-load":
		if err := e.VoteLoad(election); err != nil {
			fmt.Printf("Error generating vote load: %v\n", err)
			os.Exit(1)
		}
	case "clear":
		if err := e.ClearVotes(); err != nil {
			fmt.Printf("Error clearing votes: %v\n", err)
		}
	case "results":
		if err := e.Results(election); err != nil {
			fmt.Printf("Error calculating results: %v\n", err)
		}
	case "official-results":
		if err := e.OfficalResults(election); err != nil {
			fmt.Printf("Error calculating official results: %v\n", err)
		}
	case "compare-results":
		if err := e.CompareResults(election); err != nil {
			fmt.Printf("Error comparing results: %v\n", err)
		}
	default:
		flag.Usage()
	}
}
