package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/google/uuid"

	"github.com/RPGMP3/gator/internal/config"
	"github.com/RPGMP3/gator/internal/database"
)

// ===== RSS types =====

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// fetchFeed downloads and parses an RSS XML feed.
func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("User-Agent", "gator")

	client := &http.Client{Timeout: 15 * time.Second}

	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http do: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("bad status %d: %s", res.StatusCode, string(b))
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var feed RSSFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("xml unmarshal: %w", err)
	}

	// Unescape HTML entities in titles/descriptions
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}

// ===== CLI app types =====

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func (c *commands) register(name string, f func(*state, command) error) {
	if c.handlers == nil {
		c.handlers = make(map[string]func(*state, command) error)
	}
	c.handlers[name] = f
}

func (c *commands) run(s *state, cmd command) error {
	h, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	return h(s, cmd)
}

// ===== Middleware =====

// middlewareLoggedIn wraps a handler that requires a logged-in user.
// It loads the current user and passes it to the inner handler.
func middlewareLoggedIn(
	handler func(s *state, cmd command, user database.User) error,
) func(*state, command) error {
	return func(s *state, cmd command) error {
		if s.cfg.CurrentUserName == "" {
			return fmt.Errorf("no current user set; run `gator login <username>` first")
		}
		ctx := context.Background()
		u, err := s.db.GetUser(ctx, s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("load current user: %w", err)
		}
		return handler(s, cmd, u)
	}
}

// ===== Handlers (no login required) =====

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username required: usage: gator login <username>")
	}
	username := cmd.args[0]

	_, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("no such user %q (register first)", username)
		}
		return fmt.Errorf("lookup user: %w", err)
	}

	if err := s.cfg.SetUser(username); err != nil {
		return fmt.Errorf("set user: %w", err)
	}
	fmt.Printf("user set to %q\n", username)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username required: usage: gator register <username>")
	}
	name := cmd.args[0]

	now := time.Now().UTC()
	u, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("could not create user %q: %w", name, err)
	}

	if err := s.cfg.SetUser(u.Name); err != nil {
		return fmt.Errorf("update config current_user_name: %w", err)
	}

	fmt.Printf("user %q created\n", u.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return fmt.Errorf("reset failed: %w", err)
	}
	fmt.Println("database reset")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("get users: %w", err)
	}
	current := s.cfg.CurrentUserName
	for _, u := range users {
		line := "* " + u.Name
		if current != "" && u.Name == current {
			line += " (current)"
		}
		fmt.Println(line)
	}
	return nil
}

// ===== Aggregation =====

// scrapeFeeds picks the next feed to fetch, marks it fetched, pulls the RSS,
// and prints item titles.
func scrapeFeeds(s *state) error {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No feeds found to fetch.")
			return nil
		}
		return fmt.Errorf("get next feed: %w", err)
	}

	// Mark as fetched *before* fetching to advance the schedule even if we crash.
	if err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		return fmt.Errorf("mark feed fetched: %w", err)
	}

	fmt.Printf("Fetching feed: %s (%s)\n", feed.Name, feed.Url)

	rss, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return fmt.Errorf("fetchFeed: %w", err)
	}

	for _, it := range rss.Channel.Item {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		fmt.Printf(" - %s\n", title)
	}

	return nil
}

// handlerAgg now runs scrapeFeeds in a loop based on a duration argument.
func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: gator agg <time_between_reqs>  (e.g. 1s, 30s, 1m, 5m)")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", cmd.args[0], err)
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	// Run immediately once, then on every tick.
	if err := scrapeFeeds(s); err != nil {
		fmt.Fprintln(os.Stderr, "scrape error:", err)
	}

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for range ticker.C {
		if err := scrapeFeeds(s); err != nil {
			fmt.Fprintln(os.Stderr, "scrape error:", err)
		}
	}

	// Satisfy the compiler; we never actually reach here due to the ticker loop.
	return nil
}

// ===== Handlers (require login via middleware) =====

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: gator addfeed <name> <url>")
	}
	name := cmd.args[0]
	url := cmd.args[1]

	ctx := context.Background()

	feed, err := s.db.CreateFeed(ctx, database.CreateFeedParams{
		Name:   name,
		Url:    url,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("create feed: %w", err)
	}

	fmt.Printf("Feed created:\n")
	fmt.Printf("  id:         %s\n", feed.ID)
	fmt.Printf("  created_at: %s\n", feed.CreatedAt.Format(time.RFC3339))
	fmt.Printf("  updated_at: %s\n", feed.UpdatedAt.Format(time.RFC3339))
	fmt.Printf("  name:       %s\n", feed.Name)
	fmt.Printf("  url:        %s\n", feed.Url)
	fmt.Printf("  user_id:    %s\n", feed.UserID)

	// Auto-follow the feed for the current user
	row, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("auto-follow feed: %w", err)
	}
	fmt.Printf("Auto-followed %q as %q\n", row.FeedName, row.UserName)

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: gator follow <feed-url>")
	}
	url := cmd.args[0]
	ctx := context.Background()

	feed, err := s.db.GetFeedByURL(ctx, url)
	if err != nil {
		return fmt.Errorf("find feed by url: %w", err)
	}

	row, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("create feed follow: %w", err)
	}

	fmt.Printf("Now following %q as %q\n", row.FeedName, row.UserName)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: gator unfollow <feed-url>")
	}
	url := cmd.args[0]
	ctx := context.Background()

	feed, err := s.db.GetFeedByURL(ctx, url)
	if err != nil {
		return fmt.Errorf("find feed by url: %w", err)
	}

	if err := s.db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}); err != nil {
		return fmt.Errorf("unfollow: %w", err)
	}

	fmt.Printf("Unfollowed %q as %q\n", feed.Name, user.Name)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: gator following")
	}
	ctx := context.Background()

	rows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("get follows: %w", err)
	}

	if len(rows) == 0 {
		fmt.Println("You’re not following any feeds yet.")
		return nil
	}

	fmt.Println("Following:")
	for _, r := range rows {
		fmt.Printf(" - %s\n", r.FeedName)
	}
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: gator feeds")
	}

	rows, err := s.db.ListFeedsWithUsers(context.Background())
	if err != nil {
		return fmt.Errorf("list feeds: %w", err)
	}

	if len(rows) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}

	fmt.Println("Feeds:")
	for _, r := range rows {
		fmt.Printf(" - %s\n", r.Name)
		fmt.Printf("   URL: %s\n", r.Url)
		fmt.Printf("   By:  %s\n", r.UserName)
	}
	return nil
}

func main() {
	// Load config
	cfg, err := config.Read()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read config:", err)
		os.Exit(1)
	}

	// Open DB connection
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to open database:", err)
		os.Exit(1)
	}
	if err := db.Ping(); err != nil {
		fmt.Fprintln(os.Stderr, "failed to connect to database:", err)
		os.Exit(1)
	}
	queries := database.New(db)

	// Build state
	st := &state{
		db:  queries,
		cfg: &cfg,
	}

	// Register commands
	cmds := &commands{handlers: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)

	// Aggregator (no login required)
	cmds.register("agg", handlerAgg)

	// Wrapped with login middleware:
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))

	// Public list of feeds:
	cmds.register("feeds", handlerFeeds)

	// Parse CLI args
	args := os.Args
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "not enough arguments: expected a command (e.g., `gator login <username>`)")
		os.Exit(1)
	}
	cmdName := args[1]
	cmdArgs := []string{}
	if len(args) > 2 {
		cmdArgs = args[2:]
	}

	// Run command
	if err := cmds.run(st, command{name: cmdName, args: cmdArgs}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

