package models

import "estudo-go-aplicacaoweb/db"

type Produto struct {
	Nome       string
	Descrição  string
	Preço      float64
	Quantidade int
}

func BuscaProdutos() []Produto {
	db := db.ConectarBanco()

	selecionarTodosProdutos, err := db.Query("select * from produtos")
	if err != nil {
		panic(err.Error())
	}

	p := Produto{}
	produtos := []Produto{}

	for selecionarTodosProdutos.Next() {
		var id, quantidade int
		var nome, descricao string
		var preco float64

		err = selecionarTodosProdutos.Scan(&id, &nome, &descricao, &preco, &quantidade)
		if err != nil {
			panic(err.Error())
		}

		p.Nome = nome
		p.Descrição = descricao
		p.Preço = preco
		p.Quantidade = quantidade

		produtos = append(produtos, p)
	}
	defer db.Close()
	return produtos
}
