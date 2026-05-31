package main

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
)

type Member struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"created_at"`
}

type Book struct {
	ID            int64  `json:"id"`
	MemberID      int64  `json:"member_id"`
	MemberName    string `json:"member_name"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	ISBN          string `json:"isbn"`
	Condition     string `json:"condition"`
	BorrowOnly    int    `json:"borrow_only"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type Exchange struct {
	ID            int64  `json:"id"`
	RequesterID   int64  `json:"requester_id"`
	RequesterName string `json:"requester_name"`
	BookID        int64  `json:"book_id"`
	BookTitle     string `json:"book_title"`
	BookOwnerID   int64  `json:"book_owner_id"`
	OfferedBookID int64  `json:"offered_book_id"`
	OfferedBookTitle string `json:"offered_book_title"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type MemberStats struct {
	MemberID        int64  `json:"member_id"`
	Nickname        string `json:"nickname"`
	PublishedBooks  int    `json:"published_books"`
	CompletedExchanges int `json:"completed_exchanges"`
}

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	createTablesSQL := `
	CREATE TABLE IF NOT EXISTS members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		phone TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS books (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		member_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		isbn TEXT,
		condition TEXT NOT NULL,
		borrow_only INTEGER DEFAULT 0,
		status TEXT DEFAULT 'available',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (member_id) REFERENCES members(id)
	);

	CREATE TABLE IF NOT EXISTS exchanges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		requester_id INTEGER NOT NULL,
		book_id INTEGER NOT NULL,
		book_owner_id INTEGER NOT NULL,
		offered_book_id INTEGER,
		status TEXT DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (requester_id) REFERENCES members(id),
		FOREIGN KEY (book_id) REFERENCES books(id),
		FOREIGN KEY (book_owner_id) REFERENCES members(id),
		FOREIGN KEY (offered_book_id) REFERENCES books(id)
	);
	`

	_, err = db.Exec(createTablesSQL)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func CreateMember(db *sql.DB, nickname, phone string) (int64, error) {
	result, err := db.Exec("INSERT INTO members (nickname, phone) VALUES (?, ?)", nickname, phone)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetMemberByPhone(db *sql.DB, phone string) (*Member, error) {
	var member Member
	err := db.QueryRow("SELECT id, nickname, phone, created_at FROM members WHERE phone = ?", phone).
		Scan(&member.ID, &member.Nickname, &member.Phone, &member.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func GetAllMembers(db *sql.DB) ([]Member, error) {
	rows, err := db.Query("SELECT id, nickname, phone, created_at FROM members ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []Member
	for rows.Next() {
		var m Member
		err := rows.Scan(&m.ID, &m.Nickname, &m.Phone, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}

var validConditions = map[string]bool{
	"全新":   true,
	"九成新": true,
	"七八成新": true,
	"有破损": true,
}

func CreateBook(db *sql.DB, memberID int64, title, author, isbn, condition string, borrowOnly bool) (int64, error) {
	if !validConditions[condition] {
		return 0, fmt.Errorf("无效的品相值，必须是：全新、九成新、七八成新、有破损")
	}

	borrowOnlyInt := 0
	if borrowOnly {
		borrowOnlyInt = 1
	}
	result, err := db.Exec(`
		INSERT INTO books (member_id, title, author, isbn, condition, borrow_only, status)
		VALUES (?, ?, ?, ?, ?, ?, 'available')
	`, memberID, title, author, isbn, condition, borrowOnlyInt)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetAllBooks(db *sql.DB) ([]Book, error) {
	rows, err := db.Query(`
		SELECT b.id, b.member_id, m.nickname, b.title, b.author, b.isbn, b.condition, b.borrow_only, b.status, b.created_at
		FROM books b
		JOIN members m ON b.member_id = m.id
		ORDER BY b.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		err := rows.Scan(&b.ID, &b.MemberID, &b.MemberName, &b.Title, &b.Author, &b.ISBN, &b.Condition, &b.BorrowOnly, &b.Status, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func GetBooksByMember(db *sql.DB, memberID int64) ([]Book, error) {
	rows, err := db.Query(`
		SELECT b.id, b.member_id, m.nickname, b.title, b.author, b.isbn, b.condition, b.borrow_only, b.status, b.created_at
		FROM books b
		JOIN members m ON b.member_id = m.id
		WHERE b.member_id = ?
		ORDER BY b.id DESC
	`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		err := rows.Scan(&b.ID, &b.MemberID, &b.MemberName, &b.Title, &b.Author, &b.ISBN, &b.Condition, &b.BorrowOnly, &b.Status, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func GetAvailableBooksByMember(db *sql.DB, memberID int64) ([]Book, error) {
	rows, err := db.Query(`
		SELECT b.id, b.member_id, m.nickname, b.title, b.author, b.isbn, b.condition, b.borrow_only, b.status, b.created_at
		FROM books b
		JOIN members m ON b.member_id = m.id
		WHERE b.member_id = ? AND b.status = 'available'
		ORDER BY b.id DESC
	`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		err := rows.Scan(&b.ID, &b.MemberID, &b.MemberName, &b.Title, &b.Author, &b.ISBN, &b.Condition, &b.BorrowOnly, &b.Status, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func CreateExchange(db *sql.DB, requesterID, bookID, offeredBookID int64) (int64, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}

	var bookOwnerID int64
	var bookStatus string
	err = tx.QueryRow("SELECT member_id, status FROM books WHERE id = ?", bookID).Scan(&bookOwnerID, &bookStatus)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	if bookStatus != "available" {
		tx.Rollback()
		return 0, fmt.Errorf("该书籍已换出，无法申请")
	}

	if bookOwnerID == requesterID {
		tx.Rollback()
		return 0, fmt.Errorf("不能申请自己的书籍")
	}

	if offeredBookID > 0 {
		var offeredBookStatus string
		err = tx.QueryRow("SELECT status FROM books WHERE id = ?", offeredBookID).Scan(&offeredBookStatus)
		if err != nil {
			tx.Rollback()
			return 0, err
		}
		if offeredBookStatus != "available" {
			tx.Rollback()
			return 0, fmt.Errorf("用于交换的书籍已不可用")
		}
	}

	result, err := tx.Exec(`
		INSERT INTO exchanges (requester_id, book_id, book_owner_id, offered_book_id, status)
		VALUES (?, ?, ?, ?, 'pending')
	`, requesterID, bookID, bookOwnerID, offeredBookID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	exchangeID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	return exchangeID, tx.Commit()
}

func GetExchangesByOwner(db *sql.DB, ownerID int64) ([]Exchange, error) {
	rows, err := db.Query(`
		SELECT e.id, e.requester_id, r.nickname, e.book_id, b.title, e.book_owner_id, 
		       e.offered_book_id, ob.title, e.status, e.created_at
		FROM exchanges e
		JOIN members r ON e.requester_id = r.id
		JOIN books b ON e.book_id = b.id
		LEFT JOIN books ob ON e.offered_book_id = ob.id
		WHERE e.book_owner_id = ?
		ORDER BY e.id DESC
	`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exchanges []Exchange
	for rows.Next() {
		var e Exchange
		var offeredBookTitle sql.NullString
		err := rows.Scan(&e.ID, &e.RequesterID, &e.RequesterName, &e.BookID, &e.BookTitle, &e.BookOwnerID,
			&e.OfferedBookID, &offeredBookTitle, &e.Status, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		e.OfferedBookTitle = offeredBookTitle.String
		exchanges = append(exchanges, e)
	}
	return exchanges, nil
}

func GetExchangesByRequester(db *sql.DB, requesterID int64) ([]Exchange, error) {
	rows, err := db.Query(`
		SELECT e.id, e.requester_id, r.nickname, e.book_id, b.title, e.book_owner_id, 
		       e.offered_book_id, ob.title, e.status, e.created_at
		FROM exchanges e
		JOIN members r ON e.requester_id = r.id
		JOIN books b ON e.book_id = b.id
		LEFT JOIN books ob ON e.offered_book_id = ob.id
		WHERE e.requester_id = ?
		ORDER BY e.id DESC
	`, requesterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exchanges []Exchange
	for rows.Next() {
		var e Exchange
		var offeredBookTitle sql.NullString
		err := rows.Scan(&e.ID, &e.RequesterID, &e.RequesterName, &e.BookID, &e.BookTitle, &e.BookOwnerID,
			&e.OfferedBookID, &offeredBookTitle, &e.Status, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		e.OfferedBookTitle = offeredBookTitle.String
		exchanges = append(exchanges, e)
	}
	return exchanges, nil
}

func ConfirmExchange(db *sql.DB, exchangeID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	var bookID int64
	var offeredBookID sql.NullInt64
	err = tx.QueryRow("SELECT book_id, offered_book_id FROM exchanges WHERE id = ?", exchangeID).Scan(&bookID, &offeredBookID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("UPDATE books SET status = 'exchanged' WHERE id = ?", bookID)
	if err != nil {
		tx.Rollback()
		return err
	}

	if offeredBookID.Valid {
		_, err = tx.Exec("UPDATE books SET status = 'exchanged' WHERE id = ?", offeredBookID.Int64)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	_, err = tx.Exec("UPDATE exchanges SET status = 'completed' WHERE id = ?", exchangeID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func RejectExchange(db *sql.DB, exchangeID int64) error {
	_, err := db.Exec("UPDATE exchanges SET status = 'rejected' WHERE id = ?", exchangeID)
	return err
}

func GetMemberStats(db *sql.DB, memberID int64) (*MemberStats, error) {
	var stats MemberStats
	stats.MemberID = memberID

	err := db.QueryRow("SELECT nickname FROM members WHERE id = ?", memberID).Scan(&stats.Nickname)
	if err != nil {
		return nil, err
	}

	err = db.QueryRow("SELECT COUNT(*) FROM books WHERE member_id = ?", memberID).Scan(&stats.PublishedBooks)
	if err != nil {
		return nil, err
	}

	err = db.QueryRow(`
		SELECT COUNT(*) FROM exchanges 
		WHERE status = 'completed' AND (book_owner_id = ? OR requester_id = ?)
	`, memberID, memberID).Scan(&stats.CompletedExchanges)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func GetAllMemberStats(db *sql.DB) ([]MemberStats, error) {
	rows, err := db.Query(`
		SELECT m.id, m.nickname,
		       COUNT(DISTINCT b.id) as published_books,
		       COUNT(DISTINCT CASE WHEN e.status = 'completed' THEN e.id END) as completed_exchanges
		FROM members m
		LEFT JOIN books b ON m.id = b.member_id
		LEFT JOIN exchanges e ON (e.book_owner_id = m.id OR e.requester_id = m.id) AND e.status = 'completed'
		GROUP BY m.id, m.nickname
		ORDER BY m.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []MemberStats
	for rows.Next() {
		var s MemberStats
		err := rows.Scan(&s.MemberID, &s.Nickname, &s.PublishedBooks, &s.CompletedExchanges)
		if err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}
