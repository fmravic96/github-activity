package cmd

import (
	"fmt"
	"os"
	"strings"

	"github-activity/internal/github"

	"github.com/spf13/cobra"
)

var eventType string

var rootCmd = &cobra.Command{
	Use:   "github-activity <username>",
	Short: "Show GitHub event activity for a user",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]
		events, err := github.FetchUserEvents(username)
		if err != nil {
			return fmt.Errorf("failed to fetch events: %w", err)
		}
		if eventType == "" {
			// No filter: show aggregated push events and all other events
			pushAgg := github.AggregatePushEvents(events)
			for repo, commits := range pushAgg {
				if commits > 0 {
					fmt.Printf("Pushed %d commit(s) to %s\n", commits, repo)
				}
			}
			for _, event := range events {
				if event.Type == "PushEvent" {
					continue // already aggregated
				}
				fmt.Printf("%s at %s\n", github.PrettifyEvent(event), event.CreatedAt)
			}
		} else if strings.EqualFold(eventType, "PushEvent") {
			// Only show aggregated push events
			pushAgg := github.AggregatePushEvents(events)
			for repo, commits := range pushAgg {
				if commits > 0 {
					fmt.Printf("Pushed %d commit(s) to %s\n", commits, repo)
				}
			}
		} else {
			// Only show filtered non-push events
			for _, event := range events {
				if strings.EqualFold(event.Type, eventType) {
					fmt.Printf("%s at %s\n", github.PrettifyEvent(event), event.CreatedAt)
				}
			}
		}
		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&eventType, "type", "t", "", "Filter by event type (e.g. PushEvent)")
}
