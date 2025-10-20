package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// AggregatePushEvents returns a map of repo name to the number of PushEvent objects for that repo
func AggregatePushEvents(events []Event) map[string]int {
	result := make(map[string]int)
	for _, event := range events {
		if event.Type == "PushEvent" {
			result[event.Repo.Name]++
		}
	}
	return result
}

// FetchUserEvents fetches public events for a given user from the GitHub API
func FetchUserEvents(username string) ([]Event, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var events []Event
	if err := json.Unmarshal(body, &events); err != nil {
		return nil, err
	}
	return events, nil
}

// PrettifyEvent returns a human-readable string for supported GitHub event types
func PrettifyEvent(event Event) string {
	switch event.Type {
	case "CreateEvent":
		return fmt.Sprintf("Created something in %s", event.Repo.Name)
	case "DeleteEvent":
		return fmt.Sprintf("Deleted something in %s", event.Repo.Name)
	case "DiscussionEvent":
		return fmt.Sprintf("Participated in a discussion in %s", event.Repo.Name)
	case "IssuesEvent":
		return fmt.Sprintf("Interacted with an issue in %s", event.Repo.Name)
	case "PullRequestEvent":
		return fmt.Sprintf("Interacted with a pull request in %s", event.Repo.Name)
	case "WatchEvent":
		return fmt.Sprintf("Starred %s", event.Repo.Name)
	default:
		return fmt.Sprintf("%s on %s", event.Type, event.Repo.Name)
	}
}
