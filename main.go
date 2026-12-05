package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	Bold   = "\033[1m"
)

func main() {
	badHabits, err := LoadHabits()
	if err != nil {
		fmt.Printf("\n%sError: %s%s\n", Red, err, Reset)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("%s1.%s List of habits\n", Green, Reset)
		fmt.Printf("%s2.%s Add habit\n", Green, Reset)
		fmt.Printf("%s3.%s Edit habit\n", Green, Reset)
		fmt.Printf("%s4.%s Delete habit\n", Green, Reset)
		fmt.Printf("%s5.%s Relapse\n", Green, Reset)
		fmt.Printf("%s0.%s Exit\n", Red, Reset)
		fmt.Println(Cyan + "-------------" + Reset)

		ch, err := readInt(reader)
		if err != nil {
			fmt.Printf("\n%sInvalid input%s\n\n", Red, Reset)
			continue
		}

		switch ch {
		case 1: // list
			ListOfHabits(badHabits, reader)
		case 2: // add
			badHabits, err = AddHabit(badHabits, reader)
		case 3: // edit
			err = EditHabit(badHabits, reader)
		case 4: // delete
			badHabits, err = DeleteHabit(badHabits, reader)
		case 5: // relapse
			err = Relapse(badHabits, reader)
		case 0: // exit
			fmt.Println(Green + "Bye" + Reset)
			return
		default:
			fmt.Printf("\n%sUnknown option%s\n\n", Yellow, Reset)
		}

		if err != nil {
			fmt.Printf("\n%sError: %s%s\n", Red, err, Reset)
			return
		}
	}
}
