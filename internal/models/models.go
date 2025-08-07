package models

import (
    "time"
    "errors"
    "database/sql"
)

// User соответствует таблице users
type User struct {
    ID           int    `json:"id"`
    Username     string `json:"username"`
    PasswordHash string `json:"-"`
}

// Note соответствует таблице notes
type Note struct {
    ID        int       `json:"id"`
    UserID    int       `json:"user_id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
}

// Credentials используется для передачи логина и пароля
// при регистрации и авторизации
type Credentials struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

// LoginResponse используется для ответа при успешной авторизации
type LoginResponse struct {
    Token string `json:"token"`
}

// Validate проверяет корректность данных Credentials
func (c *Credentials) Validate() error {
    if len(c.Username) < 3 {
        return errors.New("имя пользователя слишком короткое")
    }
    if len(c.Password) < 6 {
        return errors.New("пароль слишком короткий")
    }
    return nil
}

// Validate проверяет корректность данных Note
func (n *Note) Validate() error {
    if n.Title == "" {
        return errors.New("заголовок не может быть пустым")
    }
    return nil
}

// GetUserByUsername ищет пользователя по username
func GetUserByUsername(db *sql.DB, username string) (*User, error) {
    var user User
    err := db.QueryRow("SELECT id, username, password_hash FROM users WHERE username=$1", username).
        Scan(&user.ID, &user.Username, &user.PasswordHash)
    if err != nil {
        return nil, err
    }
    return &user, nil
}

// CreateUser добавляет нового пользователя
func CreateUser(db *sql.DB, user *User) error {
    return db.QueryRow(
        "INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING id",
        user.Username, user.PasswordHash,
    ).Scan(&user.ID)
}

// CreateNote добавляет новую заметку
func CreateNote(db *sql.DB, note *Note) error {
    return db.QueryRow(
        "INSERT INTO notes (user_id, title, content) VALUES ($1, $2, $3) RETURNING id",
        note.UserID, note.Title, note.Content,
    ).Scan(&note.ID)
}

// GetNotesByUser возвращает все заметки пользователя
func GetNotesByUser(db *sql.DB, userID int) ([]Note, error) {
    rows, err := db.Query("SELECT id, user_id, title, content, created_at FROM notes WHERE user_id=$1", userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var notes []Note
    for rows.Next() {
        var note Note
        if err := rows.Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.CreatedAt); err != nil {
            return nil, err
        }
        notes = append(notes, note)
    }
    return notes, nil
}

// UpdateNote обновляет заметку по id и user_id
func UpdateNote(db *sql.DB, noteID int, userID int, note *Note) (bool, error) {
    res, err := db.Exec("UPDATE notes SET title=$1, content=$2 WHERE id=$3 AND user_id=$4", note.Title, note.Content, noteID, userID)
    if err != nil {
        return false, err
    }
    rowsAffected, err := res.RowsAffected()
    if err != nil {
        return false, err
    }
    return rowsAffected > 0, nil
}

// DeleteNote удаляет заметку по id и user_id
func DeleteNote(db *sql.DB, noteID int, userID int) (bool, error) {
    res, err := db.Exec("DELETE FROM notes WHERE id=$1 AND user_id=$2", noteID, userID)
    if err != nil {
        return false, err
    }
    rowsAffected, err := res.RowsAffected()
    if err != nil {
        return false, err
    }
    return rowsAffected > 0, nil
}