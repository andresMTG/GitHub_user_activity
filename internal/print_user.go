package internal

import "fmt"

func PrintUser(sliceGitUser []GitUser, user string) {
	fmt.Printf("All recent activities from the user %v: ", user)

	// Print relevant data
	for i := range sliceGitUser {
		fmt.Println(sliceGitUser[i].Actor.Login)
		fmt.Println(sliceGitUser[i].Repo.Name)
		fmt.Println(sliceGitUser[i].Type)
		fmt.Println("")
	}

}