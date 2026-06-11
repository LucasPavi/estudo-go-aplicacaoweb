package main

import (
	"net/http"
	"text/template"
)

type Produto struct {
	Nome       string
	Descrição  string
	Preço      float64
	Quantidade int
}

var temp = template.Must(template.ParseGlob("templates/*.html"))

func main() {
	http.HandleFunc("/", index)
	http.ListenAndServe(":8000", nil)
}

func index(w http.ResponseWriter, r *http.Request) {
	produtos := []Produto{
		{Nome: "Camiseta", Descrição: "Preta", Preço: 29, Quantidade: 2},
		{"Casaco", "Cinza", 150, 5},
	}

	temp.ExecuteTemplate(w, "Index", produtos)
}
