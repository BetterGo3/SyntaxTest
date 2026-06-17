package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type BookRow struct {
	ID       int
	Title    string
	Author   string
	Genre    string
	Pages    int
	Rating   float64
	InPrint  bool
}

enum QueryMode {
	All
	ByGenre(string)
	TopRated(int)
}

func Open(path string = ":memory:") *sql.DB! {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	conn.Exec("PRAGMA foreign_keys = ON")!
	return conn, nil
}

func Seed(conn *sql.DB) int! {
	conn.Exec(`
		CREATE TABLE books (
			id INTEGER PRIMARY KEY,
			title TEXT NOT NULL,
			author TEXT NOT NULL,
			genre TEXT NOT NULL,
			pages INTEGER NOT NULL,
			rating REAL NOT NULL,
			in_print INTEGER NOT NULL
		)
	`)!

	conn.Exec(`
		CREATE TABLE checkouts (
			id INTEGER PRIMARY KEY,
			book_id INTEGER NOT NULL REFERENCES books(id),
			reader TEXT NOT NULL,
			days INTEGER NOT NULL
		)
	`)!

	books := []BookRow{
		{1, "The Go Programming Language", "Donovan & Kernighan", "Technical", 380, 4.7, true},
		{2, "Structure and Interpretation of Computer Programs", "Abelson & Sussman", "Technical", 657, 4.9, true},
		{3, "Dune", "Frank Herbert", "Sci-Fi", 688, 4.6, true},
		{4, "Neuromancer", "William Gibson", "Sci-Fi", 271, 4.4, true},
		{5, "Clean Code", "Robert Martin", "Technical", 464, 4.2, true},
		{6, "The Left Hand of Darkness", "Ursula Le Guin", "Sci-Fi", 304, 4.5, false},
		{7, "Design Patterns", "Gamma et al.", "Technical", 395, 4.3, true},
		{8, "Snow Crash", "Neal Stephenson", "Sci-Fi", 480, 4.1, true},
	}

	tx, err := conn.Begin()
	if err != nil {
		return 0, err
	}
	stmt, err := tx.Prepare(`INSERT INTO books (id, title, author, genre, pages, rating, in_print)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	for _, b := range books {
		inPrint := if b.InPrint { 1 } else { 0 }
		_, err := stmt.Exec(b.ID, b.Title, b.Author, b.Genre, b.Pages, b.Rating, inPrint)
		if err != nil {
			stmt.Close()
			tx.Rollback()
			return 0, err
		}
	}
	stmt.Close()

	checkouts := []struct {
		bookID int
		reader string
		days   int
	}{
		{1, "Ada", 14}, {1, "Grace", 21}, {2, "Alan", 30}, {3, "Katherine", 10},
		{3, "Margaret", 12}, {4, "Nikola", 7}, {5, "Marie", 18}, {7, "Ada", 25},
		{8, "Grace", 9}, {3, "Alan", 15},
	}
	for i, c := range checkouts {
		_, err := tx.Exec(`INSERT INTO checkouts (id, book_id, reader, days) VALUES (?, ?, ?, ?)`,
			i+1, c.bookID, c.reader, c.days)
		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}
	err = tx.Commit()
	if err != nil {
		return 0, err
	}
	return len(books), nil
}

func QueryBooks(conn *sql.DB, mode QueryMode) []BookRow! {
	query := switch mode {
	case All:
		"SELECT id, title, author, genre, pages, rating, in_print FROM books ORDER BY id"
	case ByGenre(g):
		fmt.Sprintf("SELECT id, title, author, genre, pages, rating, in_print FROM books WHERE genre = %q ORDER BY rating DESC", g)
	case TopRated(n):
		fmt.Sprintf("SELECT id, title, author, genre, pages, rating, in_print FROM books ORDER BY rating DESC LIMIT %d", n)
	}

	rows, err := conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BookRow
	for rows.Next() {
		var b BookRow
		var inPrint int
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Genre, &b.Pages, &b.Rating, &inPrint); err != nil {
			return nil, err
		}
		b.InPrint = inPrint == 1
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func FetchCheckouts(conn *sql.DB) []struct {
	BookID int
	Reader string
	Days   int
}! {
	rows, err := conn.Query(`SELECT book_id, reader, days FROM checkouts ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		BookID int
		Reader string
		Days   int
	}
	for rows.Next() {
		var row struct {
			BookID int
			Reader string
			Days   int
		}
		if err := rows.Scan(&row.BookID, &row.Reader, &row.Days); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
