package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"sync"
	"fmt"
)
//-----Model-----
type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
}

type UserRequest struct {
	Name string `json:"name" binding:"required"`
}

//-----temporary in memory Database-----
var UserDB map[int]User

var nextId int

var mu sync.Mutex


//-----Helpers----------

func parseId(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		fmt.Printf("Wrong Id provided, not parsable")
		c.JSON(http.StatusBadRequest, gin.H{"error" : "id not parsable"})
		return 0, false
	}
	return id, true
}

func getUser(c *gin.Context) {
	id, ok := parseId(c)
	if !ok {
		return
	}
	mu.Lock()
	userFound, found := UserDB[id]
	mu.Unlock()
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"Error":"User Not Found"})
		return
	}
	c.JSON(http.StatusOK, userFound)
}

func createUser(c *gin.Context) {
	var req UserRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error":"Invalid input"})
		return
	}
	mu.Lock()
	name := req.Name
	userToInclude := User{ID:nextId, Name:name}
	UserDB[nextId] = userToInclude
	nextId++
	mu.Unlock()

	c.JSON(http.StatusCreated, userToInclude)
}

func main() {
	nextId = 2
	UserDB = map[int]User{1:{ID:1, Name:"Alok"}}
	r := gin.Default()

	r.GET("user/:id", getUser)
	r.POST("user", createUser)
	fmt.Printf("Started server on /8080")
	r.Run(":8080")
}