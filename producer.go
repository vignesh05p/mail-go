package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func loadPerson(filepath string) error {

	//file reaading
	f, err := os.Open(filepath)
	if err != nil {
		return err
	}

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return err
	}
	for _, record := range records[1:] {
		fmt.Println(record)

	}

	return nil
}
