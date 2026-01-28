package handlers

import (
	"encoding/json"
	"net/http"
	"sync"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

var (
	users = make(map[string]User)
	mu    sync.RWMutex
)

func init() {
	// Sample data
	users["1"] = User{ID: "1", Name: "Taro Yamada", Email: "taro@example.com"}
	users["2"] = User{ID: "2", Name: "Hanako Suzuki", Email: "hanako@example.com"}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    map[string]string{"status": "healthy"},
	})
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	userList := make([]User, 0, len(users))
	for _, u := range users {
		userList = append(userList, u)
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    userList,
	})
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mu.RLock()
	user, exists := users[id]
	mu.RUnlock()

	if !exists {
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Error:   "User not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    user,
	})
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request body",
		})
		return
	}

	if user.ID == "" || user.Name == "" || user.Email == "" {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Error:   "ID, Name, and Email are required",
		})
		return
	}

	mu.Lock()
	if _, exists := users[user.ID]; exists {
		mu.Unlock()
		writeJSON(w, http.StatusConflict, Response{
			Success: false,
			Error:   "User already exists",
		})
		return
	}
	users[user.ID] = user
	mu.Unlock()

	writeJSON(w, http.StatusCreated, Response{
		Success: true,
		Data:    user,
	})
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request body",
		})
		return
	}

	mu.Lock()
	if _, exists := users[id]; !exists {
		mu.Unlock()
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Error:   "User not found",
		})
		return
	}
	user.ID = id
	users[id] = user
	mu.Unlock()

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    user,
	})
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mu.Lock()
	if _, exists := users[id]; !exists {
		mu.Unlock()
		writeJSON(w, http.StatusNotFound, Response{
			Success: false,
			Error:   "User not found",
		})
		return
	}
	delete(users, id)
	mu.Unlock()

	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    map[string]string{"message": "User deleted successfully"},
	})
}
