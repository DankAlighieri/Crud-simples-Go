package main

import (
	"fmt"
)

func getDados() ([]Dados, error) {
	var usuarios []Dados

	for {
		usuario := Dados{}

		fmt.Println("Digite seu nome:")
		fmt.Scanln(&usuario.Name)
		fmt.Println("Digite sua senha:")
		fmt.Scanln(&usuario.Senha)

		usuarios = append(usuarios, usuario)

		var continuar string
		fmt.Println("Deseja cadastrar mais um usuário? (s/n)")
		fmt.Scanln(&continuar)

		if continuar == "n" || continuar == "N" {
			break
		}
	}

	return usuarios, nil
}

func showUsuarios(fileName string) {
	usuarios, err := ReadDataFromFile(fileName)

	if nil != err {
		fmt.Println("Erro ao ler o arquivo:", err)
	}
	if len(usuarios) == 0 {
		fmt.Println("Nenhum usuário cadastrado.")
		return
	}

	fmt.Println("Lista de usuários cadastrados:")
	for i := range usuarios {
		fmt.Printf("%d. Nome: %s\n", i+1, usuarios[i].Name)
	}
}
