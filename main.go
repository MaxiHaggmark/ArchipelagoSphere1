package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func givePlayerName(rowOfText string) string {
	where := strings.Index(rowOfText, ": ")
	return rowOfText[where+2:]
}

type Tuple struct {
	ok bool
	b  string
}

func containsPlayerName(players []string, str string) Tuple {
	firstIndex := len(str)
	firstPlayer := ""

	for _, player := range players {
		index := strings.Index(str, "("+player)

		if index != -1 && index < firstIndex {
			firstIndex = index
			firstPlayer = player
		}
	}

	if firstPlayer != "" {
		return Tuple{true, firstPlayer}
	}

	return Tuple{false, ""}
}

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	players := make(map[string][]string)
	scanner := bufio.NewScanner(file)
	counter := 1
	playerCheck := ""
	defer scanner.Err()
	for scanner.Scan() {
		playerCheck = fmt.Sprintf("Player %d: ", counter)
		line := scanner.Text()

		if strings.HasPrefix(line, playerCheck) {
			player := givePlayerName(line)
			players[player] = []string{}
			counter++
		}
		if strings.Contains(line, "Spoiler") {
			break
		}
	}
	playerNames := []string{}
	for p, _ := range players {
		playerNames = append(playerNames, p)
	}

	matchymatchy := ""
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "1: {") {
			for scanner.Scan() {
				innerLine := scanner.Text()
				if Tuplething := containsPlayerName(playerNames, innerLine); Tuplething.ok {
					matchymatchy = fmt.Sprintf("(%s", Tuplething.b)
					if indexWhereMatchy := strings.Index(innerLine, matchymatchy); indexWhereMatchy != -1 {
						resultingString := innerLine[:indexWhereMatchy]
						players[Tuplething.b] = append(players[Tuplething.b], resultingString)
					}
				}
				if strings.Contains(innerLine, "2: {") {
					break
				}
			}
		}
	}
	outputFile, err := os.Create("output.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	for p, list := range players {
		fmt.Fprintf(outputFile, "Here are the sphere 1 checks for %s\n", p)
		for _, check := range list {
			fmt.Fprintln(outputFile, check)
		}
		fmt.Fprintln(outputFile)
	}
}
