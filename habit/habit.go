package habit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

type BadHabit struct {
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	StartTime    time.Time `json:"startTime"`
	LastRelapse  time.Time `json:"relapse"`
	RelapseCount int       `json:"relapseCount"`
}

type Controller struct {
	habits   []BadHabit
	fileName string
}

func NewController(filename string) (*Controller, error) {
	c := &Controller{fileName: filename}
	err := c.load()
	if err != nil {
		return nil, err
	}
	return c, err
}

func (c *Controller) Add(name string, description string) error {
	newHabit := BadHabit{
		Name:        name,
		Description: description,
		StartTime:   time.Now().UTC(),
	}
	c.habits = append(c.habits, newHabit)
	return c.save()
}

func (c *Controller) Edit(id int, name string, description string) error {
	if id < 1 || id > len(c.habits) {
		return fmt.Errorf("Id out of range")
	}

	c.habits[id-1].Name = name
	c.habits[id-1].Description = description
	return c.save()
}

func (c *Controller) Delete(id int) error {
	if id < 1 || id > len(c.habits) {
		return fmt.Errorf("Id out of range")
	}

	c.habits = append(c.habits[:id-1], c.habits[id:]...)
	return c.save()
}

func (c *Controller) Relapse(id int) error {
	if id < 1 || id > len(c.habits) {
		return fmt.Errorf("Id out of range")
	}

	c.habits[id-1].RelapseCount++
	c.habits[id-1].LastRelapse = time.Now().UTC()
	return c.save()
}

func (c *Controller) GetAll() []BadHabit {
	return c.habits
}

// save and load
func (c *Controller) save() error {
	file, err := os.OpenFile(c.fileName, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(c.habits); err != nil {
		return fmt.Errorf("failed to write JSON: %w", err)
	}

	return nil
}

func (c *Controller) load() error {
	file, err := os.OpenFile(c.fileName, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	var habits []BadHabit
	err = decoder.Decode(&habits)

	if errors.Is(err, io.EOF) { // if file is empty
		c.habits = []BadHabit{}
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read JSON: %w", err)
	}

	c.habits = habits
	return nil
}
