package main

import (
	"database/sql"
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type Item struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	db, err := sql.Open("postgres", "user=postgres password=postgres dbname=pagination_demo sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	r.GET("/items", func(c *gin.Context) {
		// Parse page and limit
		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 {
			page = 1
		}
		limit := 10

		offset := (page - 1) * limit

		// Query DB
		rows, err := db.Query("SELECT id, name, created_at FROM items ORDER BY id LIMIT 10 OFFSET $1", offset)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch items"})
			return
		}
		defer rows.Close()

		// Parse rows
		items := []Item{}
		for rows.Next() {
			var it Item
			if err := rows.Scan(&it.ID, &it.Name, &it.CreatedAt); err != nil {
				c.JSON(500, gin.H{"error": "Failed to scan items"})
				return
			}
			items = append(items, it)
		}

		// Send JSON response
		c.JSON(200, gin.H{
			"page":  page,
			"limit": limit,
			"items": items,
		})
	})

	log.Println("Server is running at http://localhost:8080")
	r.Run(":8080")
}
