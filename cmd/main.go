package main

import (
	"fmt"
	"log"

	"github.com/Maratik05/storage/internal/storage"
)

func main() {
	strg := storage.NewStorage()

	file, err := strg.Upload("text.txt", []byte("chepushila"))
	if err != nil {
		log.Fatal("Error upload")
	}
	fmt.Println(file)
	restfile, err := strg.GetByID(file.ID)
	if err != nil {
		log.Fatal("Error find")
	}
	fmt.Println(restfile)
}
