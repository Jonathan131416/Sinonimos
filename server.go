package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Servir archivos desde el directorio actual
	fs := http.FileServer(http.Dir("."))
	http.Handle("/", fs)

	fmt.Println("Servidor corriendo en http://localhost:8070")
	err := http.ListenAndServe(":8070", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
