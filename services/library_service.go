package services

import (
	"fmt"
	"library_management/models"
)

type LibraryManager interface {
	AddBook(book models.Book) error
	RemoveBook(bookID int) error
	BorrowBook(bookID int, memberID int) error
	ReturnBook(bookID int, memberID int) error
	ListAvailableBooks() []models.Book
	ListBorrowedBooks(memberID int) ([]models.Book, error)
}

type Library struct {
	books   map[int]models.Book
	members map[int]models.Member
}

func NewLibrary() *Library {
	return &Library{
		books:   make(map[int]models.Book),
		members: make(map[int]models.Member),
	}
}

func (l *Library) AddBook(book models.Book) error {
	if _, exists := l.books[book.ID]; exists {
		return fmt.Errorf("book with ID %d already exists", book.ID)
	}
	l.books[book.ID] = book
	fmt.Printf("Book '%s' added successfully.\n", book.Title)
	return nil
}

func (l *Library) AddMember(member models.Member) {
	l.members[member.ID] = member
}

func (l *Library) RemoveBook(bookID int) error {
	if _, exists := l.books[bookID]; !exists {
		return fmt.Errorf("book with ID %d not found", bookID)
	}
	delete(l.books, bookID)
	fmt.Printf("Book with ID %d removed successfully.\n", bookID)
	return nil
}

func (l *Library) BorrowBook(bookID int, memberID int) error {
	book, bookExists := l.books[bookID]
	if !bookExists {
		return fmt.Errorf("book with ID %d not found", bookID)
	}
	if book.Status == "Borrowed" {
		return fmt.Errorf("book '%s' is already borrowed", book.Title)
	}
	member, memberExists := l.members[memberID]
	if !memberExists {
		return fmt.Errorf("member with ID %d not found", memberID)
	}
	book.Status = "Borrowed"
	l.books[bookID] = book
	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.members[memberID] = member
	fmt.Printf("Member '%s' borrowed '%s'.\n", member.Name, book.Title)
	return nil
}

func (l *Library) ReturnBook(bookID int, memberID int) error {
	book, bookExists := l.books[bookID]
	if !bookExists {
		return fmt.Errorf("book with ID %d not found", bookID)
	}
	member, memberExists := l.members[memberID]
	if !memberExists {
		return fmt.Errorf("member with ID %d not found", memberID)
	}
	bookFound := false
	updatedBorrowedBooks := []models.Book{}
	for _, borrowedBook := range member.BorrowedBooks {
		if borrowedBook.ID == bookID {
			bookFound = true
		} else {
			updatedBorrowedBooks = append(updatedBorrowedBooks, borrowedBook)
		}
	}
	if !bookFound {
		return fmt.Errorf("member '%s' did not borrow book '%s'", member.Name, book.Title)
	}
	member.BorrowedBooks = updatedBorrowedBooks
	l.members[memberID] = member
	book.Status = "Available"
	l.books[bookID] = book
	fmt.Printf("Member '%s' returned '%s'.\n", member.Name, book.Title)
	return nil
}

func (l *Library) ListAvailableBooks() []models.Book {
	var availableBooks []models.Book
	for _, book := range l.books {
		if book.Status == "Available" {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}

func (l *Library) ListBorrowedBooks(memberID int) ([]models.Book, error) {
	member, exists := l.members[memberID]
	if !exists {
		return nil, fmt.Errorf("member with ID %d not found", memberID)
	}
	return member.BorrowedBooks, nil
}