package main

import (
	"fmt"

	"github.com/lucasisoppo/go-api-rest-sample/database"
	"github.com/lucasisoppo/go-api-rest-sample/routes"
)

func main() {
	database.ConectaBanco()
	fmt.Println("Iniciando server Rest com Go")
	routes.HandleRequest()
}
