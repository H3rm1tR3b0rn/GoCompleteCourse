package fileops

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func GetFloatFromFile(filename string) (float64, error) {
	data, err := os.ReadFile(filename)

	if err != nil {
		return 1000, errors.New("Failed to find file.")
	}

	floatText := string(data)
	float, err := strconv.ParseFloat(floatText, 64)

	if err != nil {
		return 1000, errors.New("Failed to parse stored value to float64.")
	}

	return float, nil
}

func WriteFloatToFile(value float64, filename string) {
	valueText := fmt.Sprint(value)
	os.WriteFile(filename, []byte(valueText), 0644)
}
