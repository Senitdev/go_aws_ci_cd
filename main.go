package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", GetAllProduit)
	fmt.Println("Serveur starting at port 8080")
	http.ListenAndServe(":8080", nil)
}
func GetAllProduit(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Liste des utilisateurs")
}
