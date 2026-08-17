package internal

import (
	"encoding/json"
	"log"
	"net/http"
)

func DecodeUser(resp *http.Response) ([]GitUser){
	var sliceGitUser []GitUser

	// Convert the array response into our slice of struct GitUSer
	if err := json.NewDecoder(resp.Body).Decode(&sliceGitUser); err != nil {
		log.Fatalf("Failed to decode JSON: %v", err)
	}

	return sliceGitUser
}
