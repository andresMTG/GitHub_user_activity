package main

import (
	"log"
	"net/http"

	"github.com/andresMTG/GitHub_user_activity/internal"
)

func main() {

	// Validate if has user and generate uri
	uri, user := internal.GenerateUri()
	
	// Call to the GithHub API
	resp, err := http.Get(uri)
	if err != nil {
		log.Println(err)
	}
	
	// Decode array raw into gitUser struct slice
	sliceGitUser := internal.DecodeUser(resp)

	// Print relevant data
	internal.PrintUser(sliceGitUser, user)
}