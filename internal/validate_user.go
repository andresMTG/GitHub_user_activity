package internal

import (
	"fmt"
	"log"
	"os"
)

func GenerateUri() (string, string) {
	// Verify if has an argument to search
	if len(os.Args) < 2 {
		log.Fatal("You need to add a user in the research")
	}

	// Save the user we want to search
	user := os.Args[1]

	// Build our uri with the specfied user
	uri := fmt.Sprintf("https://api.github.com/users/%v/events", user)


	return uri, user
}