package main

import (
	"fmt"
	"net/smtp"
	"sync"
)

func emailWorker(id int, ch chan Person, wg *sync.WaitGroup) {
	defer wg.Done()

	for person := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"

		// formatedMsg := fmt.Sprintf("To: %s\r\n"+
		// 	"Subject: Hello %s\r\n"+
		// 	"\r\n"+
		// 	"This is a test email for %s.\r\n", person.Email, person.Name, person.Name)
		// msg := []byte(formatedMsg)

		msg, err := excuteEmailTemplate(person)
		if err != nil {
			fmt.Println("worker : %d Error executing template for", person.Email, ":", err)
			continue
		}

		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "manipa@example.com", []string{person.Email}, []byte(msg))
		if err != nil {
			// Silent error handling for speed
			continue
		}
	}
}
