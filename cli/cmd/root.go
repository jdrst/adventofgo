package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cli [year] [day]",
	Short: "AoC util CLI",
	Long:  `A CLI to create a new day from templates and get the respective input file`,
	Args:  cobra.ExactArgs(2),
	RunE:  Run,
}

func Run(cmd *cobra.Command, args []string) error {

	//validation
	year, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("Couldn't parse year: %s", err)
	}

	day, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("Couldn't parse day: %s", err)
	}

	today := time.Now()
	if year < 2015 || year > today.Year() {
		return fmt.Errorf("Year must be between 2015 and %v. Was: %v", today.Year(), year)
	}

	maxDay := 12
	if year < 2025 {
		maxDay = 25
	}

	if day < 1 || day > maxDay {
		return fmt.Errorf("For year %v the day must be between 1 and %v. Was: %v", year, maxDay, day)
	}
	if year == today.Year() && day > today.Day() {
		return fmt.Errorf("Day can't be in the future. Was: %v", day)
	}

	return writeFiles(year, day)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func getInput(year, day int, session string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://adventofcode.com/%v/day/%v/input", year, day), nil)
	if err != nil {
		return nil, fmt.Errorf("Error creating request: %v\n", err)
	}

	cookie := &http.Cookie{
		Name:  "session",
		Value: session,
	}

	req.AddCookie(cookie)

	req.Header.Set("User-Agent", "adventofgo CLI by https://github.com/jdrst")

	client := http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error getting input: %v\n", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading input: %v\n", err)
	}

	return body, nil
}

func writeFiles(year, day int) error {
	dir := fmt.Sprintf("../%v/%02d", year, day)
	if !pathExists(dir) {
		os.MkdirAll(dir, os.ModePerm)
	}

	templMain := "../templ/main.go"
	maingo := fmt.Sprintf("%v/main.go", dir)

	err := copyFileIfNotExist(templMain, maingo)
	if err != nil {
		return err
	}

	templTest := "../templ/main_test.go"
	testgo := fmt.Sprintf("%v/main_test.go", dir)
	err = copyFileIfNotExist(templTest, testgo)
	if err != nil {
		return err
	}

	input := fmt.Sprintf("%v/input.txt", dir)
	sF := "session.txt"

	if !pathExists(sF) {
		fmt.Println("Found no 'session.txt'. Skipping getting the input")
		return nil
	}
	session, err := os.ReadFile(sF)
	if err != nil {
		return fmt.Errorf("Error reading session.txt:\n  %s", err)
	}

	if !pathExists(input) {
		fmt.Printf("%v does not exist. Getting it.", input)
		i, err := getInput(year, day, strings.Trim(string(session), " \r\n"))
		if err != nil {
			return fmt.Errorf("Error getting input:\n  %s", err)
		}
		err = os.WriteFile(input, i, 0644)
		if err != nil {
			return fmt.Errorf("Error writing input:\n  %s", err)
		}
	} else {
		fmt.Printf("%v already exists. Skipping.\n", input)
	}

	return nil
}

func copyFileIfNotExist(source string, target string) error {
	if !pathExists(target) {
		fmt.Printf("%v does not exist. Creating from %v.\n", target, source)
		s, err := os.ReadFile(source)
		if err != nil {
			return fmt.Errorf("Error reading %v: %v", source, err)
		}

		err = os.WriteFile(target, s, 0644)
		if err != nil {
			return fmt.Errorf("Error writing %v: %v", target, err)
		}
	} else {
		fmt.Printf("%v already exists. Skipping.\n", target)
	}
	return nil
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
