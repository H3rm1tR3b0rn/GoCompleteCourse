package note

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func New(title, content string) (note *Note, err error) {
	if title == "" {
		err = errors.New("Empty title!!! Title connot be empty")
		return nil, err
	}
	return &Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}

func (note Note) Display() {
	fmt.Println(note.Title)
	fmt.Println(note.Content)
	fmt.Println(note.CreatedAt)
}

func (note Note) Save(filename string) error {
	json, err := json.Marshal(note)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, json, 0644)
}
