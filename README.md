# GitHub Activity CLI

A simple CLI tool to show recent GitHub event activity for a user, with support for filtering.

## Features
- Output each activity in a readable format
- Aggregate push events per repository
- Filter by event type

## Requirements
- Go 1.18 or newer

## Build

Clone the repository and build the binary:

```sh
git clone <your-repo-url>
cd github-activity
go build -o github-activity
```

## Usage

Fetch and display recent activity for a GitHub user:

```sh
./github-activity <username>
```

### Filter by event type

Show only a specific event type (e.g., only push events):

```sh
./github-activity <username> -t PushEvent
```

### Example Output

```
Pushed 2 commit(s) to repo1
Starred repo2 at 2025-10-20T12:34:56Z
Opened a new issue in repo3 at 2025-10-20T11:22:33Z
```

## License

MIT
