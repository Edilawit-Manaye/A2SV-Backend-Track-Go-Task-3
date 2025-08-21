package main

import (
	"library_management/controllers"
	"library_management/models"
	"library_management/services"
)

func main() {
	libraryService := services.NewLibrary()

	libraryService.AddBook(models.Book{ID: 1, Title: "The Go Programming Language", Author: "Alan Donovan", Status: "Available"})
	libraryService.AddBook(models.Book{ID: 2, Title: "Structure and Interpretation of Computer Programs", Author: "Harold Abelson", Status: "Available"})
	libraryService.AddBook(models.Book{ID: 3, Title: "The Lord of the Rings", Author: "J.R.R. Tolkien", Status: "Available"})

	libraryService.AddMember(models.Member{ID: 101, Name: "Alice"})
	libraryService.AddMember(models.Member{ID: 102, Name: "Bob"})

	controller := controllers.NewLibraryController(libraryService)
	controller.Run()
}
