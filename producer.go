package main

import (
	"encoding/csv"
	"os"
)

func loadPerson(filepath string, ch chan Person) error {
	defer close(ch)

	//file reaading
	f, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return err
	}

	//parsing records
	for _, record := range records[1:] {
		ch <- Person{Name: record[0], Email: record[1]}
	}

	return nil
}
