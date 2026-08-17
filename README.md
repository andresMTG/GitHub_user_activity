# GitHub_user_activity

Simple command-line application to check recent activity for a GitHub user.

## Requirements

- Go installed on your machine
- Internet access to consume the public GitHub API

## Step-by-step: how to use the application

### 1. Open the terminal

Go to the project folder:

```bash
git clone <repository-url>
cd GitHub_user_activity
```

### 2. Run the application

To check recent activity for a user, use:

```bash
go run ./cmd <username>
```

Example:

```bash
go run ./cmd octocat
```

### 3. View the output

The app will query the GitHub API and print recent data for the provided user, such as:

- actor login
- repository name
- activity type

Example output:

```bash
All recent activities from the user octocat: 
octocat
hello-world
PushEvent
```

### 4. Build an executable

If you want to generate a binary for direct terminal use:

```bash
go build -o github-user-activity ./cmd
```

Then run:

```bash
./github-user-activity octocat
```

## Note

The application expects the username to be passed as an argument. If no user is provided, it exits with an error message.

## Reference

https://roadmap.sh/projects/github-user-activity