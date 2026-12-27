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
		fmt.Printf("%sError:%s %s\n", color.Red, err, color.Reset)
		return
	}
	reader := bufio.NewReader(os.Stdin)
	args := os.Args[1:]
	if len(args) > 0 {
		for _, arg := range args {
			switch arg {
			case "list":
				handleList(c, reader)
			case "add":
				handleAdd(c, reader)
			case "edit":
				handleEdit(c, reader)
			case "delete":
				handleDelete(c, reader)
			case "relapse":
				handleRelapse(c, reader)
			default:
				fmt.Printf("%sUnknown command:%s %s\n", color.Red, color.Reset, arg)
			}
		}
		return
	}

	for {
		printMenu()
		ch, err := readInt(reader)
		if err != nil {
			fmt.Printf("%sError:%s %s\n", color.Red, err, color.Reset)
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
