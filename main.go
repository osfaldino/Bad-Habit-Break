package main

import (
	"bhb/color"
	"bhb/habit"
	"bufio"
	"fmt"
	"os"
)

func main() {
	c, err := habit.NewController("habits.json")
	if err != nil {
		fmt.Printf("%sError:%s %s", color.Red, err, color.Reset)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		printMenu()
		ch, err := readInt(reader)
		if err != nil {
			fmt.Printf("%sError:%s %s", color.Red, err, color.Reset)
			continue
		}

		switch ch {
		case 1: // list
			handleList(c, reader)
		case 2: // add
			handleAdd(c, reader)
		case 3: // edit
			handleEdit(c, reader)
		case 4: // delete
			handleDelete(c, reader)
		case 5: // relapse
			handleRelapse(c, reader)
		case 0: // exit
			fmt.Println(color.Yellow + "Bye!" + color.Reset)
			return
		default:
			fmt.Println(color.Red + "Invalid option" + color.Reset)
		}
	}
}
