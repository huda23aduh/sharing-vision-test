package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/joho/godotenv"

	"github.com/huda23aduh/sharing-vision-test/config"
	"github.com/huda23aduh/sharing-vision-test/internal/article"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	db := config.ConnectDB()
	statuses := []string{"publish", "draft", "thrash"}
	rand.Seed(time.Now().UnixNano())

	var posts []article.Post

	for i := 1; i <= 50; i++ {
		posts = append(posts, article.Post{
			Title:    fmt.Sprintf("Sample Article Title Number %d", i),
			Content:  lorem(),
			Category: fmt.Sprintf("category-%d", rand.Intn(5)+1),
			Status:   statuses[rand.Intn(len(statuses))],
		})
	}

	if err := db.Create(&posts).Error; err != nil {
		log.Fatal("failed to seed posts:", err)
	}

	log.Println("✅ Seeded 50 articles successfully")
}

func lorem() string {
	return `Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.
Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur.
Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.`
}
