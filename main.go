package main

import "C"
import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type user struct {
	ID      int    `json:"id"`
	NAME    string `json:"name"`
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

var users = []user{
	{ID: 1, NAME: "Sam", Phone: "8964804839", Message: " hello "},
	{ID: 2, NAME: "Rohit", Phone: "8942754839", Message: " hello from rohit "},
	{ID: 3, NAME: "Gaurav", Phone: "8964233839", Message: " have a nice day "},
}

func main() {
	router := gin.Default()
	router.GET("/users", getUsers)
	router.POST("/users", postUsers)
	router.GET("/user/:id", getUserById)
	router.PUT("/user/:id", updatedUser)
	router.Run("localhost:5000")
}
func getUsers(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, users)
}

func postUsers(c *gin.Context) {
	var newUser user
	if err := c.BindJSON(&newUser); err != nil {
		return
	}
	users = append(users, newUser)
	c.IndentedJSON(http.StatusCreated, newUser)
}
func getUserById(c *gin.Context) {
	idstr := c.Param("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid user Id"})
		return
	}
	for _, a := range users {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "User Not Found"})

}
func updatedUser(c *gin.Context) {
	idstr := c.Param("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid user id"})
		return
	}
	var updatedUser user
	if err := c.BindJSON(&updatedUser); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, u := range users {
		if u.ID == id {
			updatedUser.ID = id
			users[i] = updatedUser
			c.IndentedJSON(http.StatusOK, updatedUser)
			return
		}
	}
	c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "User Not Found"})
}
