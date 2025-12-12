package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

/*
CREATE TABLE items (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
*/

type Item struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type PaginationQuery struct {
	NextQuery    string
	PrevQuery    string
	NextPageArgs []interface{}
	PrevPageArgs []interface{}
}

var db *sql.DB

func GetPagesInfo(
	pageQuery *PaginationQuery,
) (bool, bool, error) {

	var hasNext, hasPrev bool

	err := db.QueryRow(pageQuery.NextQuery, pageQuery.NextPageArgs...).Scan(&hasNext)
	if err != nil {
		return false, false, err
	}

	err = db.QueryRow(pageQuery.PrevQuery, pageQuery.PrevPageArgs...).Scan(&hasPrev)
	if err != nil {
		return false, false, err
	}
	return hasNext, hasPrev, nil
}

func main() {
	db, err := sql.Open("postgres", "user=postgres password=postgres dbname=pagination_demo sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	r.GET("/items", func(c *gin.Context) {
		baseQuery := `SELECT id, name, created_at FROM items`
		cursorId64 := c.Query("cursor")

		cursorIdBytes, err := base64.StdEncoding.DecodeString(cursorId64)

		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"Error": fmt.Sprintf("failed to decode cursorid ", err)})
			return
		}
		cursorId := string(cursorIdBytes)
		if cursorId != "" {
			baseQuery += fmt.Sprint(` WHERE id > $1`)
		}

		baseQuery += fmt.Sprint(` ORDER BY id limit 10`)

		var rows *sql.Rows
		if cursorId != "" {
			rows, err = db.Query(baseQuery, cursorId)
			if err != nil {
				c.AbortWithStatusJSON(500, gin.H{"Error": fmt.Sprintf("failed to get items %s", err)})
				return
			}
		} else {
			rows, err = db.Query(baseQuery)
			if err != nil {
				c.AbortWithStatusJSON(500, gin.H{"Error": fmt.Sprintf("failed to get items %s", err)})
				return
			}
		}

		defer rows.Close()

		entries := []*Item{}
		for rows.Next() {
			e := &Item{}
			if err := rows.Scan(&e.ID, &e.Name, &e.CreatedAt); err != nil {
				c.AbortWithStatusJSON(500, gin.H{"Error": fmt.Sprintf("cannot scan into model %s", err)})
				return
			}
			entries = append(entries, e)
		}

		if len(entries) == 0 {
			c.AbortWithStatusJSON(500, gin.H{"Error": "entries array is null"})
		}

		var hasNext, hasPrev bool
		firstId := entries[0].ID
		lastId := entries[len(entries)-1].ID

		hasNextQuery := fmt.Sprint(`SELECT EXISTS (SELECT 1 FROM items WHERE id > $1)`)
		hasPrevQuery := fmt.Sprint(`SELECT EXISTS (SELECT 1 FROM items WHERE id < $1)`)

		db.QueryRow(hasNextQuery, lastId).Scan(&hasNext)
		db.QueryRow(hasPrevQuery, firstId).Scan(&hasPrev)

		var nextId, prevId string
		firstIdSTR := strconv.Itoa(firstId)
		lastIdSTR := strconv.Itoa(lastId)
		if hasNext {
			nextId = base64.StdEncoding.EncodeToString(
				[]byte(firstIdSTR),
			)
		}

		if hasPrev {
			prevId = base64.StdEncoding.EncodeToString(
				[]byte(lastIdSTR),
			)
		}

		c.JSON(200, gin.H{
			"items":    entries,
			"nextPage": nextId,
			"prevPage": prevId,
		})

	})

	r.Run(":8080")
}
