package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type BadHabit struct {
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	StartTime    time.Time `json:"startTime"`
	LastRelapse  time.Time `json:"relapse"`
	RelapseCount int32     `json:"relapseCount"`
}

func readInt(reader *bufio.Reader) (int, error) {
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(input))
}

func AddHabit(badHabits []BadHabit, reader *bufio.Reader) ([]BadHabit, error) {
	fmt.Println(Cyan + "-------------" + Reset)
	fmt.Println(Yellow + "Write q to cancel" + Reset)
	fmt.Print("\nName of habit: ")

	name, err := reader.ReadString('\n')
	if err != nil {
		return badHabits, err
	}
	name = strings.TrimSpace(name)
	if name == "q" {
		fmt.Println(Yellow + "Canceled" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return badHabits, nil
	}

	fmt.Print("Habit's description: ")
	description, err := reader.ReadString('\n')
	if err != nil {
		return badHabits, err
	}
	description = strings.TrimSpace(description)
	if description == "q" {
		fmt.Println(Yellow + "Canceled" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return badHabits, nil
	}

	habit := BadHabit{
		Name:        name,
		Description: description,
		StartTime:   time.Now().UTC(),
	}

	badHabits = append(badHabits, habit)
	fmt.Println(Green + "Habit added" + Reset)
	fmt.Println(Cyan + "-------------" + Reset)
	return badHabits, SaveHabits(badHabits)
}

func EditHabit(badHabits []BadHabit, reader *bufio.Reader) error {
	if len(badHabits) == 0 {
		fmt.Println(Yellow + "No habits to edit" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	fmt.Print("Write habit id: ")
	ch, err := readInt(reader)
	if err != nil {
		fmt.Println(Red + "Invalid number" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	if ch < 1 || ch > len(badHabits) {
		fmt.Println(Red + "Number out of range" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	fmt.Println(Yellow + "Write q to cancel" + Reset)
	fmt.Print("\nName of habit: ")

	name, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "q" {
		fmt.Println(Yellow + "Canceled" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	fmt.Print("Habit's description: ")
	description, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	description = strings.TrimSpace(description)
	if description == "q" {
		fmt.Println(Yellow + "Canceled" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	idx := ch - 1

	badHabits[idx].Name = name
	badHabits[idx].Description = description

	fmt.Println(Green + "Habit updated" + Reset)
	fmt.Println(Cyan + "-------------" + Reset)
	return SaveHabits(badHabits)
}

func DeleteHabit(badHabits []BadHabit, reader *bufio.Reader) ([]BadHabit, error) {
	if len(badHabits) == 0 {
		fmt.Println(Yellow + "No habits to delete" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return badHabits, nil
	}
	fmt.Println(Yellow + "Write 0 to cancel" + Reset)

	fmt.Print("Write habit id: ")
	ch, err := readInt(reader)
	if err != nil {
		fmt.Println(Red + "Invalid number" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return badHabits, nil
	}

	if ch == 0 {
		fmt.Println(Yellow + "Canceled" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return badHabits, nil
	}

	if ch < 1 || ch > len(badHabits) {
		fmt.Println(Red + "Number out of range" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return badHabits, nil
	}

	idx := ch - 1
	badHabits = append(badHabits[:idx], badHabits[idx+1:]...)

	fmt.Println(Green + "Habit deleted" + Reset)
	fmt.Println(Cyan + "-------------" + Reset)
	return badHabits, SaveHabits(badHabits)
}

func Relapse(badHabits []BadHabit, reader *bufio.Reader) error {
	if len(badHabits) == 0 {
		fmt.Println(Yellow + "No habits to relapse" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	fmt.Print("Write habit id: ")
	ch, err := readInt(reader)
	if err != nil {
		fmt.Println(Red + "Invalid number" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	if ch < 1 || ch > len(badHabits) {
		fmt.Println(Red + "Number out of range" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return nil
	}

	idx := ch - 1
	now := time.Now().UTC()

	badHabits[idx].RelapseCount++
	badHabits[idx].LastRelapse = now

	fmt.Println(Purple + "Relapse recorded" + Reset)
	fmt.Println(Cyan + "-------------" + Reset)
	return SaveHabits(badHabits)
}

func ListOfHabits(badHabits []BadHabit, reader *bufio.Reader) {
	if len(badHabits) == 0 {
		fmt.Println(Yellow + "No habits tracked yet" + Reset)
		fmt.Println(Cyan + "-------------" + Reset)
		return
	}

	for i, habit := range badHabits {
		var streak time.Duration
		if habit.LastRelapse.IsZero() {
			streak = time.Since(habit.StartTime)
		} else {
			streak = time.Since(habit.LastRelapse)
		}

		days := int(streak.Hours()) / 24
		hours := int(streak.Hours()) % 24
		minutes := int(streak.Minutes()) % 60
		secondes := int(streak.Seconds()) % 60

		fmt.Println(Cyan + "-------------" + Reset)
		fmt.Printf("%s[%d]%s %sName:%s %s\n", Bold+Yellow, i+1, Reset, Bold, Reset, habit.Name)
		fmt.Printf("    %sDescription:%s  %s\n", Bold, Reset, habit.Description)
		fmt.Printf("    %sStarted at:%s   %s\n", Bold, Reset, habit.StartTime.Local().Format("02 Jan 2006 15:04"))
		fmt.Printf("    %sClean time:%s   %s%dd %dh %dm %ds%s\n", Bold, Reset, Green, days, hours, minutes, secondes, Reset)
		fmt.Printf("    %sRelapses:%s     %s%d%s\n", Bold, Reset, Red, habit.RelapseCount, Reset)
		if habit.LastRelapse.IsZero() {
			fmt.Printf("    %sLast relapse:%s %sNever%s\n", Bold, Reset, Green, Reset)
		} else {
			fmt.Printf("    %sLast relapse:%s %s%s%s\n", Bold, Reset, Yellow, habit.LastRelapse.Local().Format("02 Jan 2006 15:04"), Reset)
		}
	}
	fmt.Println(Cyan + "-------------" + Reset)
	fmt.Println(Blue + "Press Enter to continue" + Reset)

	if _, err := reader.ReadString('\n'); err != nil {
		fmt.Printf("%sError: %s%s\n", Red, err, Reset)
		return
	}
	fmt.Println(Cyan + "-------------" + Reset)
}

func LoadHabits() ([]BadHabit, error) {
	file, err := os.OpenFile("habits.json", os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	var habits []BadHabit
	err = decoder.Decode(&habits)

	if errors.Is(err, io.EOF) {
		return []BadHabit{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON: %w", err)
	}

	return habits, nil
}

func SaveHabits(habits []BadHabit) error {
	file, err := os.OpenFile("habits.json", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(habits); err != nil {
		return fmt.Errorf("failed to write JSON: %w", err)
	}

	return nil
}
