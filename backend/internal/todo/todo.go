package todo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tilcer/backend/internal/db"
	"github.com/tilcer/backend/internal/models"
)

func CreateTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo.UserID = userID.(int)

	err := db.DB.QueryRow("INSERT INTO todos (user_id, title, content, is_public) VALUES ($1, $2, $3, $4) RETURNING id, created_at",
		todo.UserID, todo.Title, todo.Content, todo.IsPublic).Scan(&todo.ID, &todo.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create todo"})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func GetUserTodos(c *gin.Context) {
	userID, _ := c.Get("user_id")
	rows, err := db.DB.Query("SELECT id, user_id, title, content, is_public, created_at FROM todos WHERE user_id = $1 ORDER BY created_at DESC", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch todos"})
		return
	}
	defer rows.Close()

	todos := []models.Todo{}
	for rows.Next() {
		var t models.Todo
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Content, &t.IsPublic, &t.CreatedAt); err != nil {
			continue
		}
		todos = append(todos, t)
	}

	c.JSON(http.StatusOK, todos)
}

func GetPublicTodos(c *gin.Context) {
	rows, err := db.DB.Query("SELECT id, user_id, title, content, is_public, created_at FROM todos WHERE is_public = true ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch public todos"})
		return
	}
	defer rows.Close()

	todos := []models.Todo{}
	for rows.Next() {
		var t models.Todo
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Content, &t.IsPublic, &t.CreatedAt); err != nil {
			continue
		}
		todos = append(todos, t)
	}

	c.JSON(http.StatusOK, todos)
}

func UpdateTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	todoID := c.Param("id")

	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := db.DB.Exec("UPDATE todos SET title = $1, content = $2, is_public = $3 WHERE id = $4 AND user_id = $5",
		todo.Title, todo.Content, todo.IsPublic, todoID, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update todo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo updated"})
}

func DeleteTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	todoID := c.Param("id")

	_, err := db.DB.Exec("DELETE FROM todos WHERE id = $1 AND user_id = $2", todoID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete todo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted"})
}
