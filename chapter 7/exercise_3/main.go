package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

type Team struct {
	name    string
	players []string
}

type League struct {
	Teams []Team
	Wins  map[string]int
}

func (l *League) MatchResult(team1 string, team1Score int, team2 string, team2Score int) {
	if team1Score > team2Score {
		l.Wins[team1]++
	} else if team1Score < team2Score {
		l.Wins[team2]++
	}
}

func (l *League) Ranking() []string {
	return slices.SortedFunc(maps.Keys(l.Wins), func(a, b string) int {
		if res := cmp.Compare(l.Wins[b], l.Wins[a]); res != 0 {
			return res
		}
		return cmp.Compare(a, b) // compares alphabetically if it's a tie
	})
}

type Ranker interface {
	Ranking() []string
}

func RankPrinter(ranker Ranker, writer io.Writer) error {
	for _, team := range ranker.Ranking() {
		_, err := io.WriteString(writer, team+"\n")
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	chelsea := Team{
		name:    "Chelsea",
		players: []string{"Cole Palmer", "Reece James", "Estavao"},
	}

	manCity := Team{
		name:    "Manchester City",
		players: []string{"Haaland", "Foden", "Cherki", "Doku"},
	}

	arsenal := Team{
		name:    "Arsenal",
		players: []string{"Saka", "Odegaard", "Rice"},
	}

	manUtd := Team{
		name:    "Manchester United",
		players: []string{"Fernandes", "Mbeumo", "Sesko", "Baleba"},
	}

	premierLeague := League{
		Teams: []Team{chelsea, manCity, arsenal, manUtd},
		Wins: map[string]int{
			chelsea.name: 0,
			manCity.name: 0,
			arsenal.name: 1,
			manUtd.name:  2,
		},
	}

	premierLeague.MatchResult(chelsea.name, 2, manCity.name, 3)
	premierLeague.MatchResult(manUtd.name, 5, arsenal.name, 2)
	fmt.Println(premierLeague.Wins)
	fmt.Println(premierLeague.Ranking())
	RankPrinter(&premierLeague, os.Stdout)
}
