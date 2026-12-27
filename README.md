# Simple CLI tool for tracking and breaking bad habits

## Installation and Usage

```bash
git clone https://github.com/osfaldino/Bad-Habit-Break.git # clone the repository
cd Bad-Habit-Break
go build -o bhb . # compile the binary
sudo cp bhb /usr/local/bin/ # move the program to bin
```

### Run the tracker
```bash
bhb # launch the program
```

### Where is the data stored?
All habits and relapse stats are saved to `habits.json` in your current working directory

### How to use flags?
You can use:
```bash
bhb list  # Show all habits
bhb add  # Add a new habit
bhb edit  # Edit an existing habit
bhb delete  # Delete a habit
bhb relapse  # Log a relapse for a habit
```
You can use multiple flags!
```bash
bhb list delete  # Show the list first, then delete a habit
bhb add list  # Add a new habit, then show the updated list
```
