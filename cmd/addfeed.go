package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/RPGMP3/gator/internal/database"
)

func CommandAddFeed(q *database.Queries) func(args []string) error {
	return func(args []string) error {
		if len(args) != 2 {
			return errors.New("usage: addfeed <name> <url>")
		}
		name := args[0]
		url := args[1]

		ctx := context.Background()

		// Get the current user from your DB. Replace this with your app’s approach.
		user, err := getCurrentUser(ctx, q)
		if err != nil {
			return fmt.Errorf("could not resolve current user: %w", err)
		}

		feed, err := q.CreateFeed(ctx, database.CreateFeedParams{
			Name:   name,
			Url:    url,
			UserID: user.ID,
		})
		if err != nil {
			// Likely a duplicate URL if it already exists due to UNIQUE(url)
			return fmt.Errorf("create feed failed: %w", err)
		}

		// Print the newly created feed’s fields
		fmt.Fprintf(os.Stdout, "Feed created:\n")
		fmt.Fprintf(os.Stdout, "  id:         %s\n", feed.ID)
		fmt.Fprintf(os.Stdout, "  created_at: %s\n", feed.CreatedAt.Format("2006-01-02 15:04:05Z07:00"))
		fmt.Fprintf(os.Stdout, "  updated_at: %s\n", feed.UpdatedAt.Format("2006-01-02 15:04:05Z07:00"))
		fmt.Fprintf(os.Stdout, "  name:       %s\n", feed.Name)
		fmt.Fprintf(os.Stdout, "  url:        %s\n", feed.Url)
		fmt.Fprintf(os.Stdout, "  user_id:    %s\n", feed.UserID)

		return nil
	}
}

