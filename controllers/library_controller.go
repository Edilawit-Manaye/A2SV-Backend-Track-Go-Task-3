package controllers

import (
	"bufio"
	"fmt"
	"library_management/models"
	"library_management/services"
	"os"
	"strconv"
	"strings"
)

type LibraryController struct {
	service services.LibraryManager
	reader  *bufio.Reader
}

func NewLibraryController(service services.LibraryManager) *LibraryController {
	return &LibraryController{
		service: service,
		reader:  bufio.NewReader(os.Stdin),
	}
}

func (c *LibraryController) Run() {
	for {
		c.showMenu()
		choiceStr, _ := c.reader.ReadString('\n')
		choice, err := strconv.Atoi(strings.TrimSpace(choiceStr))
		if err != nil {
			fmt.Println("Invalid choice. Please enter a number.")
			continue
		}
		switch choice {
		case 1:
			c.addBook()
		case 2:
			c.removeBook()
		case 3:
			c.borrowBook()
		case 4:
			c.returnBook()
		case 5:
			c.listAvailableBooks()
		case 6:
			c.listBorrowedBooks()
		case 7:
			fmt.Println("Exiting the library system. Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
		fmt.Println()
	}
}

func (c *LibraryController) showMenu() {
	fmt.Println("--- Library Management System ---")
	fmt.Println("1. Add a new book")
	fmt.Println("2. Remove an existing book")
	fmt.Println("3. Borrow a book")
	fmt.Println("4. Return a book")
	fmt.Println("5. List all available books")
	fmt.Println("6. List borrowed books by a member")
	fmt.Println("7. Exit")
	fmt.Print("Enter your choice: ")
}

func (c *LibraryController) addBook() {
	fmt.Print("Enter Book ID: ")
	idStr, _ := c.reader.ReadString('\n')
	id, _ := strconv.Atoi(strings.TrimSpace(idStr))
	fmt.Print("Enter Book Title: ")
	title, _ := c.reader.ReadString('\n')
	fmt.Print("Enter Book Author: ")
	author, _ := c.reader.ReadString('\n')
	book := models.Book{
		ID:     id,
		Title:  strings.TrimSpace(title),
		Author: strings.TrimSpace(author),
		Status: "Available",
	}
	err := c.service.AddBook(book)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func (c *LibraryController) removeBook() {
	fmt.Print("Enter Book ID to remove: ")
	idStr, _ := c.reader.ReadString('\n')
	id, _ := strconv.Atoi(strings.TrimSpace(idStr))
	err := c.service.RemoveBook(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func (c *LibraryController) borrowBook() {
	fmt.Print("Enter Book ID to borrow: ")
	bookIDStr, _ := c.reader.ReadString('\n')
	bookID, _ := strconv.Atoi(strings.TrimSpace(bookIDStr))
	fmt.Print("Enter your Member ID: ")
	memberIDStr, _ := c.reader.ReadString('\n')
	memberID, _ := strconv.Atoi(strings.TrimSpace(memberIDStr))
	err := c.service.BorrowBook(bookID, memberID)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func (c *LibraryController) returnBook() {
	fmt.Print("Enter Book ID to return: ")
	bookIDStr, _ := c.reader.ReadString('\n')
	bookID, _ := strconv.Atoi(strings.TrimSpace(bookIDStr))
	fmt.Print("Enter your Member ID: ")
	memberIDStr, _ := c.reader.ReadString('\n')
	memberID, _ := strconv.Atoi(strings.TrimSpace(memberIDStr))
	err := c.service.ReturnBook(bookID, memberID)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func (c *LibraryController) listAvailableBooks() {
	books := c.service.ListAvailableBooks()
	fmt.Println("\n--- Available Books ---")
	if len(books) == 0 {
		fmt.Println("No books are currently available.")
		return
	}
	for _, book := range books {
		fmt.Printf("ID: %d, Title: %s, Author: %s\n", book.ID, book.Title, book.Author)
	}
}

func (c *LibraryController) listBorrowedBooks() {
	fmt.Print("Enter Member ID to list their borrowed books: ")
	memberIDStr, _ := c.reader.ReadString('\n')
	memberID, _ := strconv.Atoi(strings.TrimSpace(memberIDStr))
	books, err := c.service.ListBorrowedBooks(memberID)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("\n--- Books Borrowed by Member %d ---\n", memberID)
	if len(books) == 0 {
		fmt.Println("This member has not borrowed any books.")
		return
	}
	for _, book := range books {
		fmt.Printf("ID: %d, Title: %s, Author: %s\n", book.ID, book.Title, book.Author)
	}
}