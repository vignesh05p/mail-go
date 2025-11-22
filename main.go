package main

type Person struct {
	Name  string
	Email string
}

func main() {
	loadPerson("./test.csv")

}
