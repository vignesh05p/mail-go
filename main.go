package main

import (
	"bytes"
	"sync"
	"text/template"
)

type Person struct {
	Name  string
	Email string
}

var emailTemplate *template.Template

func init() {
	// Parse template once at startup
	var err error
	emailTemplate, err = template.ParseFiles("./email.tmpl")
	if err != nil {
		panic(err)
	}
}

func main() {

	personchannel := make(chan Person, 5000) // Large buffer to hold all emails

	go func() {
		loadPerson("./test.csv", personchannel)
	}()

	var wg sync.WaitGroup

	workerCount := 100 // Optimal worker count
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, personchannel, &wg)
	}

	wg.Wait()

}

func excuteEmailTemplate(person Person) (string, error) {
	var tpl bytes.Buffer
	err := emailTemplate.Execute(&tpl, person)
	if err != nil {
		return "", err
	}
	return tpl.String(), nil
}
