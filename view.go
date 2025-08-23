package main

import (
	"fmt"
	"log"
)

// MenuInicial TODO
func MenuInicial() {
	for {
		var continuar, opcao string
		fmt.Println("====== Menu ======")
		fmt.Println("1. Cadastrar usuário")
		fmt.Println("2. Listar usuários")
		fmt.Println("3. Sair")

		fmt.Scanln(&opcao)

		switch opcao {
		case "1":
			user, err := getDados()
			if err != nil {
				log.Println("Erro ao obter dados:", err)
				break
			}
			WriteToFile(user, "data/db.json")
		case "2":
			showUsuarios("data/db.json")
		default:
			return
		}

		fmt.Println("Deseja realizar outra operacao? (s/n)")
		fmt.Scanln(&continuar)
		if continuar == "n" || continuar == "N" {
			break
		}
	}
}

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
