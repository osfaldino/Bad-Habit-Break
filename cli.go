package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"

	"bhb/color"
	"bhb/habit"
)

func printMenu() {
	fmt.Printf("%s1.%s List of habits\n", color.Green, color.Reset)
	fmt.Printf("%s2.%s Add habit\n", color.Green, color.Reset)
	fmt.Printf("%s3.%s Edit habit\n", color.Green, color.Reset)
	fmt.Printf("%s4.%s Delete habit\n", color.Green, color.Reset)
	fmt.Printf("%s5.%s Relapse\n", color.Green, color.Reset)
	fmt.Printf("%s0.%s Exit\n", color.Red, color.Reset)
	fmt.Println(color.Cyan + "-------------" + color.Reset)
}

func readInt(reader *bufio.Reader) (int, error) {
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(input))
}

// Хелпер: спрашивает ID привычки (с отменой по 0) и проверяет диапазон
func readHabitID(reader *bufio.Reader, total int) (int, bool) {
	fmt.Println(color.Yellow + "Write 0 to cancel" + color.Reset)
	fmt.Print("Write habit id: ")

	id, err := readInt(reader)
	if err != nil {
		fmt.Println(color.Red + "Invalid number" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return 0, false
	}
	if id == 0 {
		fmt.Println(color.Yellow + "Canceled" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return 0, false
	}
	if id < 1 || id > total {
		fmt.Println(color.Red + "Number out of range" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return 0, false
	}
	return id, true
}

// Хелпер: читает непустую строку с отменой по "q"
func readText(reader *bufio.Reader, prompt string) (string, bool) {
	for {
		fmt.Print(prompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("%sError: %s%s\n", color.Red, err, color.Reset)
			fmt.Println(color.Cyan + "-------------" + color.Reset)
			return "", false
		}
		input = strings.TrimSpace(input)

		if input == "q" {
			fmt.Println(color.Yellow + "Canceled" + color.Reset)
			fmt.Println(color.Cyan + "-------------" + color.Reset)
			return "", false
		}
		if input == "" {
			fmt.Println(color.Red + "Field cannot be empty" + color.Reset)
			continue
		}
		return input, true
	}
}

func handleList(c *habit.Controller, reader *bufio.Reader) {
	habits := c.GetAll()
	if len(habits) == 0 {
		fmt.Println(color.Yellow + "No habits tracked yet" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	for i, h := range habits {
		var streak time.Duration
		if h.LastRelapse.IsZero() {
			streak = time.Since(h.StartTime)
		} else {
			streak = time.Since(h.LastRelapse)
		}

		days := int(streak.Hours()) / 24
		hours := int(streak.Hours()) % 24
		minutes := int(streak.Minutes()) % 60
		seconds := int(streak.Seconds()) % 60

		fmt.Println(color.Cyan + "-------------" + color.Reset)
		fmt.Printf("%s[%d]%s %sName:%s %s\n", color.Bold+color.Yellow, i+1, color.Reset, color.Bold, color.Reset, h.Name)
		fmt.Printf("    %sDescription:%s  %s\n", color.Bold, color.Reset, h.Description)
		fmt.Printf("    %sStarted at:%s   %s\n", color.Bold, color.Reset, h.StartTime.Local().Format("02 Jan 2006 15:04"))
		fmt.Printf("    %sClean time:%s   %s%dd %dh %dm %ds%s\n", color.Bold, color.Reset, color.Green, days, hours, minutes, seconds, color.Reset)
		fmt.Printf("    %sRelapses:%s     %s%d%s\n", color.Bold, color.Reset, color.Red, h.RelapseCount, color.Reset)
		if h.LastRelapse.IsZero() {
			fmt.Printf("    %sLast relapse:%s %sNever%s\n", color.Bold, color.Reset, color.Green, color.Reset)
		} else {
			fmt.Printf("    %sLast relapse:%s %s%s%s\n", color.Bold, color.Reset, color.Yellow, h.LastRelapse.Local().Format("02 Jan 2006 15:04"), color.Reset)
		}
	}

	fmt.Println(color.Cyan + "-------------" + color.Reset)
	fmt.Println(color.Blue + "Press Enter to continue" + color.Reset)

	if _, err := reader.ReadString('\n'); err != nil {
		fmt.Printf("%sError: %s%s\n", color.Red, err, color.Reset)
		return
	}
	fmt.Println(color.Cyan + "-------------" + color.Reset)
}

func handleAdd(c *habit.Controller, reader *bufio.Reader) {
	fmt.Println(color.Cyan + "-------------" + color.Reset)
	fmt.Println(color.Yellow + "Write q to cancel" + color.Reset)

	name, ok := readText(reader, "\nName of habit: ")
	if !ok {
		return
	}

	description, ok := readText(reader, "Habit's description: ")
	if !ok {
		return
	}

	if err := c.Add(name, description); err != nil {
		fmt.Printf("%sError: %s%s\n", color.Red, err, color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	fmt.Println(color.Green + "Habit added" + color.Reset)
	fmt.Println(color.Cyan + "-------------" + color.Reset)
}

func handleEdit(c *habit.Controller, reader *bufio.Reader) {
	habits := c.GetAll()
	if len(habits) == 0 {
		fmt.Println(color.Yellow + "No habits to edit" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	id, ok := readHabitID(reader, len(habits))
	if !ok {
		return
	}

	fmt.Println(color.Yellow + "Write q to cancel" + color.Reset)

	name, ok := readText(reader, "\nName of habit: ")
	if !ok {
		return
	}

	description, ok := readText(reader, "Habit's description: ")
	if !ok {
		return
	}

	if err := c.Edit(id, name, description); err != nil {
		fmt.Printf("%sError: %s%s\n", color.Red, err, color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	fmt.Println(color.Green + "Habit updated" + color.Reset)
	fmt.Println(color.Cyan + "-------------" + color.Reset)
}

func handleDelete(c *habit.Controller, reader *bufio.Reader) {
	habits := c.GetAll()
	if len(habits) == 0 {
		fmt.Println(color.Yellow + "No habits to delete" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	id, ok := readHabitID(reader, len(habits))
	if !ok {
		return
	}

	if err := c.Delete(id); err != nil {
		fmt.Printf("%sError: %s%s\n", color.Red, err, color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	fmt.Println(color.Green + "Habit deleted" + color.Reset)
	fmt.Println(color.Cyan + "-------------" + color.Reset)
}

func handleRelapse(c *habit.Controller, reader *bufio.Reader) {
	habits := c.GetAll()
	if len(habits) == 0 {
		fmt.Println(color.Yellow + "No habits to relapse" + color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	id, ok := readHabitID(reader, len(habits))
	if !ok {
		return
	}

	if err := c.Relapse(id); err != nil {
		fmt.Printf("%sError: %s%s\n", color.Red, err, color.Reset)
		fmt.Println(color.Cyan + "-------------" + color.Reset)
		return
	}

	fmt.Println(color.Purple + "Relapse recorded" + color.Reset)
	fmt.Println(color.Cyan + "-------------" + color.Reset)
}
