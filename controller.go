package main

import (
	"encoding/json"
	"log"
	"os"
)

type Dados struct {
	Name  string `json:"name"`
	Senha string `json:"senha"`
}

// MenuInicial TODO
func MenuInicial() {
}

func WriteToFile(usuario []Dados, filleName string) error {
	b, err := json.MarshalIndent(usuario, "", " ")
	if err != nil {
		log.Printf("erro ao converter: %v", err)
		return err
	}

	return os.WriteFile(filleName, b, 0644)
}

func ReadDataFromFile(fileName string) ([]Dados, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return []Dados{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []Dados{}, nil
	}

	var users []Dados

	// Tenta como array
	if err := json.Unmarshal(data, &users); err != nil {
		// Tenta como objeto único
		var user Dados
		if err := json.Unmarshal(data, &user); err != nil {
			return nil, err
		}
		users = []Dados{user}
	}

	return users, nil
}
