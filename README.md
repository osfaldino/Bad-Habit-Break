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
All habits and relapse stats are automatically saved to `habits.json` in your current working directory ;3
