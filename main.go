package main

import (
	"log"
)

func main() {
	users, err := getDados()
	if err != nil {
		log.Println("Erro ao obter dados:", err)
	}

	WriteToFile(users, "data/db.json")
	if err != nil {
		log.Println("Erro ao escrever no arquivo:", err)
		return
	}

	showUsuarios("data/db.json")
}
