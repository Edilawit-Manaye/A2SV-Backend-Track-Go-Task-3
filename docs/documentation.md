Console-Based Library Management System in Go

This project is a simple, command-line-based library management system. It is built to demonstrate core Go principles, including structs, interfaces, methods, slices, and maps, all organized within a clean, multi-package architecture.

Key Features
        Add Book: Add a new book to the library collection.
        Remove Book: Remove a book from the library using its unique ID.
        Borrow Book: Allow a registered member to borrow an available book.
        Return Book: Allow a member to return a book they have borrowed.
        List Available Books: Display a list of all books that are currently available.
        List Borrowed Books: Display a list of all books currently borrowed by a specific member.

Project Structure

The project follows a clean architecture to separate concerns, making the code more organized and maintainable.

library_management/
├── main.go               # Entry point, initializes and starts the application
├── controllers/          # Handles user input and directs traffic
│   └── library_controller.go
├── models/               # Defines the core data structures (the "blueprints")
│   ├── book.go
│   └── member.go
├── services/             # Contains the core business logic (the "brain")
│   └── library_service.go
├── docs/                 # Project documentation
│   └── documentation.md
└── go.mod                # Go module definition

models: Defines the data blueprints for Book and Member.

services: Contains the application's core logic. The LibraryManager interface defines the contract for what the library can do, and the Library struct provides the concrete implementation.

controllers: Acts as the user interface layer, handling all console input/output and calling the appropriate service methods.

Core Concepts Demonstrated

        This project effectively showcases several fundamental Go concepts:

        Structs: To model real-world entities (Book, Member).

        Interfaces: To define a clear contract (LibraryManager) for the library's behavior, decoupling the business logic from the user interface.

        Maps: For efficient, key-based storage and retrieval of books and members (map[int]models.Book).

        Slices: To manage dynamic collections, such as a member's list of BorrowedBooks.

        Pointers: Used in method receivers (*Library) to ensure that methods modify the original library instance, not a copy.

        Clean Architecture: Separating the project into models, services, and controllers promotes organization and separation of concerns.

        Error Handling: Using Go's built-in error type to manage and report issues gracefully, such as a book or member not being found.