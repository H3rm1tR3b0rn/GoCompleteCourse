package main

import (
	"bufio"
	"errors"
	"fmt"
	"notetaking/note"
	"os"
	"strings"
)

func main() {
	var title, content string
	var err error
	var userNote *note.Note
	title, content, err = getNoteData()

	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	fmt.Println(title)
	userNote, err = note.New(title, content)

	(*userNote).Display()

	(*userNote).Save("file.txt")

}

func getNoteData() (title, content string, err error) {
	title, err = getUserInput("Title for note: ")
	if err != nil {
		return "", "", errors.New("Title cannot be empty")
	}
	content, err = getUserInput("Content: ")

	return
}

func getUserInput(prompt string) (userInput string, err error) {
	var reader *bufio.Reader
	fmt.Print(prompt)
	//fmt.Scanln(&userInput)
	err = nil

	reader = bufio.NewReader(os.Stdin)

	userInput, err = reader.ReadString('\n')

	userInput = strings.TrimSuffix(userInput, "\n")
	userInput = strings.TrimSuffix(userInput, "\r")

	if userInput == "" {
		err = errors.New("Empty user input")
	}
	return
}
