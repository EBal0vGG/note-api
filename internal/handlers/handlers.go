package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"

    "golang.org/x/crypto/bcrypt"
    "note-api/internal/utils"
    "note-api/internal/middleware"
    "note-api/internal/models"
)

// RegisterHandler регистрирует нового пользователя
// @Summary Регистрация
// @Description Создаёт нового пользователя с логином и паролем
// @Tags auth
// @Accept json
// @Produce plain
// @Param credentials body models.Credentials true "Имя пользователя и пароль"
// @Success 201 {string} string "Пользователь успешно зарегистрирован"
// @Failure 400 {string} string "Неверный формат данных"
// @Failure 409 {string} string "Пользователь с таким именем уже существует"
// @Router /register [post]
func RegisterHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var creds models.Credentials

        err := json.NewDecoder(r.Body).Decode(&creds)
        if err != nil {
            http.Error(w, "Неверный формат данных", http.StatusBadRequest)
            return
        }
        if err := creds.Validate(); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        // Хешируем пароль
        hashedPassword, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
        if err != nil {
            http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
            return
        }

        // Создаём структуру пользователя
        user := models.User{
            Username:     creds.Username,
            PasswordHash: string(hashedPassword),
        }
        // Пытаемся добавить пользователя в БД через функцию модели
        err = models.CreateUser(db, &user)
        if err != nil {
            http.Error(w, "Пользователь с таким именем уже существует", http.StatusConflict)
            return
        }

        w.WriteHeader(http.StatusCreated)
        w.Write([]byte("Пользователь успешно зарегистрирован"))
    }
}

// LoginHandler обрабатывает логин пользователя
// @Summary Авторизация
// @Description Возвращает JWT по имени и паролю
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body models.Credentials true "Имя пользователя и пароль"
// @Success 200 {object} models.LoginResponse
// @Failure 400 {string} string "Неверный формат данных"
// @Failure 401 {string} string "Пользователь не найден или неверный пароль"
// @Router /login [post]
func LoginHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var creds models.Credentials

        // Парсим JSON
        err := json.NewDecoder(r.Body).Decode(&creds)
        if err != nil {
            http.Error(w, "Неверный формат данных", http.StatusBadRequest)
            return
        }
        if err := creds.Validate(); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        user, err := models.GetUserByUsername(db, creds.Username)
        if err != nil {
            http.Error(w, "Пользователь не найден", http.StatusUnauthorized)
            return
        }

        // Проверяем пароль
        err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password))
        if err != nil {
            http.Error(w, "Неверный пароль", http.StatusUnauthorized)
            return
        }

        // Генерируем JWT
        token, err := utils.GenerateJWT(user.ID, user.Username)
        if err != nil {
            http.Error(w, "Ошибка генерации токена", http.StatusInternalServerError)
            return
        }

        resp := models.LoginResponse{Token: token}

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(resp)
    }
}

// CreateNoteHandler создаёт новую заметку
// @Summary Создать заметку
// @Description Добавляет заметку для текущего пользователя
// @Tags notes
// @Security BearerAuth
// @Accept json
// @Produce plain
// @Param note body models.Note true "Заметка"
// @Success 201 {string} string "Заметка успешно создана"
// @Failure 400 {string} string "Неверный формат данных"
// @Failure 401 {string} string "Неавторизованный запрос"
// @Failure 500 {string} string "Ошибка сервера"
// @Router /notes [post]
func CreateNoteHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Получаем userID из контекста
        userID, ok := middleware.GetUserID(r)
        if !ok {
            http.Error(w, "Неавторизованный запрос", http.StatusUnauthorized)
            return
        }

        // Парсим тело запроса в структуру Note
        var note models.Note
        err := json.NewDecoder(r.Body).Decode(&note)
        if err != nil {
            http.Error(w, "Неверный формат данных", http.StatusBadRequest)
            return
        }
        if err := note.Validate(); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        // Сохраняем заметку в БД через функцию модели
        note.UserID = userID
        err = models.CreateNote(db, &note)
        if err != nil {
            http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusCreated)
        w.Write([]byte("Заметка успешно создана"))
    }
}

// GetNotesHandler возвращает список заметок пользователя
// @Summary Получить заметки
// @Description Получает все заметки текущего пользователя
// @Tags notes
// @Security BearerAuth
// @Produce json
// @Success 200 {array} models.Note
// @Failure 401 {string} string "Неавторизованный запрос"
// @Failure 500 {string} string "Ошибка сервера"
// @Router /notes [get]
func GetNotesHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID, ok := middleware.GetUserID(r)
        if !ok {
            http.Error(w, "Неавторизованный запрос", http.StatusUnauthorized)
            return
        }

        notes, err := models.GetNotesByUser(db, userID)
        if err != nil {
            http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(notes)
    }
}

// UpdateNoteHandler обновляет заметку
// @Summary Обновить заметку
// @Description Обновляет заголовок и содержимое заметки по ID
// @Tags notes
// @Security BearerAuth
// @Accept json
// @Produce plain
// @Param id path int true "ID заметки"
// @Param note body models.Note true "Обновлённая заметка"
// @Success 200 {string} string "Заметка обновлена"
// @Failure 400 {string} string "Неверный формат данных"
// @Failure 401 {string} string "Неавторизованный запрос"
// @Failure 404 {string} string "Заметка не найдена или нет доступа"
// @Router /notes/{id} [put]
func UpdateNoteHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID, ok := middleware.GetUserID(r)
        if !ok {
            http.Error(w, "Неавторизованный запрос", http.StatusUnauthorized)
            return
        }

        vars := mux.Vars(r)
        noteID, err := strconv.Atoi(vars["id"])
        if err != nil {
            http.Error(w, "Неверный формат ID заметки", http.StatusBadRequest)
            return
        }

        var note models.Note
        if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
            http.Error(w, "Неверный формат данных", http.StatusBadRequest)
            return
        }
        if err := note.Validate(); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        ok, err = models.UpdateNote(db, noteID, userID, &note)
        if err != nil {
            http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
            return
        }
        if !ok {
            http.Error(w, "Заметка не найдена или нет доступа", http.StatusNotFound)
            return
        }

        w.Write([]byte("Заметка обновлена"))
    }
}

// DeleteNoteHandler удаляет заметку
// @Summary Удалить заметку
// @Description Удаляет заметку по ID, если она принадлежит пользователю
// @Tags notes
// @Security BearerAuth
// @Produce plain
// @Param id path int true "ID заметки"
// @Success 200 {string} string "Заметка удалена"
// @Failure 401 {string} string "Неавторизованный запрос"
// @Failure 404 {string} string "Заметка не найдена или нет доступа"
// @Router /notes/{id} [delete]
func DeleteNoteHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID, ok := middleware.GetUserID(r)
        if !ok {
            http.Error(w, "Неавторизованный запрос", http.StatusUnauthorized)
            return
        }

        vars := mux.Vars(r)
        noteID, err := strconv.Atoi(vars["id"])
        if err != nil {
            http.Error(w, "Неверный формат ID заметки", http.StatusBadRequest)
            return
        }

        ok, err = models.DeleteNote(db, noteID, userID)
        if err != nil {
            http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
            return
        }
        if !ok {
            http.Error(w, "Заметка не найдена или нет доступа", http.StatusNotFound)
            return
        }

        w.Write([]byte("Заметка удалена"))
    }
}
