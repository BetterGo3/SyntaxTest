package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

struct BookRow {
	ID      int
	Title   string
	Author  string
	Genre   string
	Pages   int
	Rating  float64
	InPrint bool
}

enum QueryMode {
	All
	ByGenre(string)
	TopRated(int)
}

func QueryAll() QueryMode {
	return All
}

func QueryByGenre(genre string) QueryMode {
	return ByGenre(genre)
}

func QueryTopRated(n int) QueryMode {
	return TopRated(n)
}

func Open(path string = ":memory:") *sql.DB! {
	conn := sql.Open("sqlite", path)!
	conn.Exec("PRAGMA foreign_keys = ON")!
	return conn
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

	tx := conn.Begin()!
	stmt, err := tx.Prepare(`INSERT INTO books (id, title, author, genre, pages, rating, in_print)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		err!
	}
	for _, b := range books {
		inPrint := if b.InPrint { 1 } else { 0 }
		_, err := stmt.Exec(b.ID, b.Title, b.Author, b.Genre, b.Pages, b.Rating, inPrint)
		if err != nil {
			stmt.Close()
			tx.Rollback()
			err!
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
			err!
		}
	}
	tx.Commit()!
	return len(books)
}

func QueryBooks(conn *sql.DB, mode QueryMode) []BookRow! {
	const selectBooks = `
		SELECT id, title, author, genre, pages, rating, in_print
		FROM books`

	var rows *sql.Rows
	switch mode {
	case All:
		rows = conn.Query(selectBooks + ` ORDER BY id`)!
	case ByGenre(g):
		rows = conn.Query(selectBooks + ` WHERE genre = $1 ORDER BY rating DESC`, g)!
	case TopRated(n):
		rows = conn.Query(selectBooks + ` ORDER BY rating DESC LIMIT ?`, n)!
	}
	defer rows.Close()

	var out []BookRow
	for rows.Next() {
		var b BookRow
		var inPrint int
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.Genre, &b.Pages, &b.Rating, &inPrint)!
		b.InPrint = inPrint == 1
		out = append(out, b)
	}
	rows.Err()!
	return out
}

func FetchCheckouts(conn *sql.DB) []struct {
	BookID int
	Reader string
	Days   int
}! {
	rows := conn.Query(`SELECT book_id, reader, days FROM checkouts ORDER BY id`)!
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
		rows.Scan(&row.BookID, &row.Reader, &row.Days)!
		out = append(out, row)
	}
	rows.Err()!
	return out
}
