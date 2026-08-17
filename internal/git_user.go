package internal

import "time"

type Actor struct {
	Avatar_url    string
	Display_login string
	Gravatar_id   string
	Id            int
	Login         string
	Url           string
}

type Payload struct {
	Description   string
	Full_red      string
	Master_branch string
	Pusher_type   string
	Ref           string
	Ref_type      string
}

type Repo struct {
	Id   int
	Name string
	Url  string
}

type GitUser struct {
	Actor      Actor
	Created_at time.Time
	Id         string
	Payload    Payload
	Public     bool
	Repo       Repo
	Type       string
}