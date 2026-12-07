package main

import(
	"net/http"
	"fmt"
	"encoding/json"
	"log"
	"strconv"
	"sync"
)

type User struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Age int `json:"age"`
}

var usersDb map[int]User = map[int]User{1:{ID:"1", Name:"Alok", Age:25}}
var mu sync.Mutex
var nextID int = 2

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello from go"))
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{"Error":"User Id not provided"})
		return
	}
	mu.Lock()
	u, ok := usersDb[id]
	mu.Unlock()
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]string{"Error":"UserIdNotFound"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(u)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Age string `json:"age"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Name == ""{
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{"Error": "No Name provided or not manageble"})
		return
	}

	mu.Lock()
	age, _ := strconv.Atoi(req.Age)
	usersDb[nextID] = User{ID:strconv.Itoa(nextID), Name:req.Name, Age:age}
	nextID++
	mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode("Successfully added user")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", hello)
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("POST /users", CreateUser)
	fmt.Printf("Server started listening on 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}