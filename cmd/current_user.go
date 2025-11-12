package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/RPGMP3/gator/internal/database"
)

// OPTION A: If your config stores the current user's username:
func getCurrentUser(ctx context.Context, q *database.Queries) (database.User, error) {
	// Example: read username from config or env (replace with your real config)
	username := os.Getenv("GATOR_CURRENT_USERNAME")
	if username == "" {
		return database.User{}, fmt.Errorf("no current user set; try 'login' or set GATOR_CURRENT_USERNAME")
	}
	user, err := q.GetUserByName(ctx, username) // Ensure you have this query in your users.sql
	if err != nil {
		return database.User{}, err
	}
	return user, nil
}

/*
// OPTION B: If your config stores the current user's ID:
func getCurrentUser(ctx context.Context, q *database.Queries) (database.User, error) {
	idStr := os.Getenv("GATOR_CURRENT_USER_ID")
	if idStr == "" {
		return database.User{}, fmt.Errorf("no current user set; try 'login' or set GATOR_CURRENT_USER_ID")
	}
	uid, err := uuid.Parse(idStr)
	if err != nil {
		return database.User{}, fmt.Errorf("invalid user id in config: %w", err)
	}
	return q.GetUserByID(ctx, uid) // Ensure you have this query in your users.sql
}
*/

