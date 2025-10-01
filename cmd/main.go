package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type UpdateUser struct {
	Name string `json:"name"`
}

type CreateUser struct {
	Name string `json:"name"`
}

type User struct {
	Id  int    `json:"id"`
	Name string `json:"name"`	
}

var users = []User{
	{Id: 1, Name: "Alice"},
	{Id: 2, Name: "Bob"},
	{Id: 3, Name: "Charlie"},
}


func getUserFromDB(id int) (User, error) {
	for _, user := range users {
		if user.Id == id {
			return  user, nil
		}
	}
	return User{}, fmt.Errorf("User %d not found", id)
}


func getAllUsers(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.Split(path, "/")

	if r.Method != http.MethodGet {
		http.Error(w, "Method for GET only", http.StatusMethodNotAllowed)
		return
	}

	if len(parts) == 2 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
		return
	}
	if len(parts) == 3 {
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}
		
		user, err := getUserFromDB(id)
		if err == nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	http.Error(w, "Invalid request", http.StatusBadRequest)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method for POST only", http.StatusMethodNotAllowed)
		return
	}

	var newUser CreateUser
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	maxId := 0
	for _, user := range users {
		if user.Id > maxId {
			maxId = user.Id
		}
	}
	maxId++

	user := User{
		Name: newUser.Name,
		Id:  maxId,
	}

	users = append(users, user)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) != 3 {
		http.Error(w, "Invalid request path", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	for i, user := range users {
		if user.Id == id {
			users = append(users[:i], users[i+1:]...)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) != 3 {
		http.Error(w, "Invalid request path", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var userUpdate UpdateUser
	err = json.NewDecoder(r.Body).Decode(&userUpdate)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	for i, user := range users {
		if user.Id == id {
			users[i].Name = userUpdate.Name
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(users[i])
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}


func userHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getAllUsers(w, r)
	case http.MethodPost:
		createUser(w, r)
	case http.MethodDelete:
		deleteUser(w, r)
	case http.MethodPut:
		updateUser(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}


func main() {
	http.HandleFunc("/users", userHandler)
	http.HandleFunc("/users/", userHandler)
	
	http.ListenAndServe(":8080", nil)
}