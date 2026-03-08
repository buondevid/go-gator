package main

import (
	"context"
	"database/sql"
	"strconv"
	"strings"

	"encoding/xml"
	"fmt"
	"github.com/buondevid/go-gator/internal/config"
	"github.com/buondevid/go-gator/internal/database"
	"html"

	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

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

type state struct {
	config *config.Config
	db     *database.Queries
}

type command struct {
	name      string
	arguments []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.commands[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}

	return handler(s, cmd)
}

func (c *commands) register(name string, handler func(*state, command) error) {
	c.commands[name] = handler
}

/*

Write an aggregation function, I called mine scrapeFeeds. It should:
Get the next feed to fetch from the DB.
Mark it as fetched.
Fetch the feed using the URL (we already wrote this function)
Iterate over the items in the feed and print their titles to the console.
*/

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't fetch next feed to fetch")
	}

	s.db.UpdateFeedLastFetchedAt(context.Background(), database.UpdateFeedLastFetchedAtParams{
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt:     time.Now(),
		ID:            feed.ID,
	})

	feedRSS, err := fetchFeed(context.Background(), feed.Url)
	for _, RSS := range feedRSS.Channel.Item {
		fmt.Println(RSS.Title)
		publishedAt, err := time.Parse(time.RFC1123Z, RSS.PubDate)

		var pub sql.NullTime
		if err != nil {
			pub = sql.NullTime{Valid: false}
		} else {
			pub = sql.NullTime{Time: publishedAt, Valid: true}
		}

		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			Title:       sql.NullString{String: RSS.Title, Valid: true},
			Url:         sql.NullString{String: RSS.Link, Valid: true},
			Description: sql.NullString{String: RSS.Description, Valid: true},
			FeedID:      uuid.NullUUID{UUID: feed.ID, Valid: true},
			PublishedAt: pub,
		})
		if err != nil {
			if strings.Contains(err.Error(), "posts_url_key") {
				fmt.Println("\033[33msame url, skipping\033[0m")
				continue
			}

			fmt.Printf("\033[31merror creating post: %v\033[0m\n", err)
			continue
		}
	}
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("login command requires a username argument")
	}

	username := cmd.arguments[0]
	user, err := s.db.GetUserByUsername(context.Background(), username)
	if err != nil {
		os.Exit(1)
	}

	s.config.SetUser(user.Username)
	fmt.Print("User has been set to" + user.Username)

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("register command requires a username argument")
	}

	username := cmd.arguments[0]
	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Username:  username,
	})
	if err != nil {
		return err
	}

	s.config.SetUser(user.Username)
	fmt.Printf("User %s was created! %v", username, user)
	return nil
}

func handleDeleteAllUsers(s *state, cmd command) error {
	err := s.db.DeleteAllUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("All users were deleted!")
	os.Exit(0)
	return nil
}

func handleGetAllUsers(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("get all users: %w", err)
	}

	if len(users) == 0 {
		fmt.Println("No users.")
		return nil
	}

	for _, user := range users {
		line := fmt.Sprintf("* %s", user.Username)
		if user.Username == s.config.CurrentUsername {
			line += " (current)"
		}
		fmt.Println(line)
	}
	return nil
}

// Improved fetchFeed with better error handling and recommended best practices
func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "gator")

	client := http.DefaultClient
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	var feed RSSFeed
	decoder := xml.NewDecoder(res.Body)
	if err := decoder.Decode(&feed); err != nil {
		return nil, fmt.Errorf("decoding XML: %w", err)
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}

func handleAgg(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("no time between requests provided to scrape")
	}

	timeBetweenRequests := cmd.arguments[0]
	parsedTime, err := time.ParseDuration(timeBetweenRequests)
	if err != nil {
		return fmt.Errorf("couldn't parse duration")
	}

	fmt.Printf("Collecting feeds every %v\n", parsedTime)

	ticker := time.NewTicker(parsedTime)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handleAddFeed(s *state, cmd command, usr database.User) error {
	name := cmd.arguments[0]
	url := cmd.arguments[1]

	feed, err := s.db.AddFeed(context.Background(), database.AddFeedParams{
		ID:        uuid.New(),
		Name:      name,
		Url:       url,
		UserID:    usr.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return err
	}
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    feed.ID,
		UserID:    feed.UserID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("Couldn't create a feed_follow entry")
	}

	fmt.Println(feed)
	return nil
}

func handleGetAllFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, f := range feeds {
		user, err := s.db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("%v by %s", f, user.Username)
	}

	return nil

}

func handleFollow(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("No url provided!")
	}

	url := cmd.arguments[0]

	user, err := s.db.GetUserByUsername(context.Background(), s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("current user not found: %w", err)
	}

	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("get feeds: %w", err)
	}

	var feed database.Feed
	for _, f := range feeds {
		if f.Url == url {
			feed = f
			break
		}
	}
	if feed.ID == uuid.Nil {
		return fmt.Errorf("feed not found for url %q", url)
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    feed.ID,
		UserID:    user.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("create feed follow: %w", err)
	}

	fmt.Println(feedFollow.FeedName + " by " + feedFollow.UserName)
	return nil
}

func handleFollowing(s *state, cmd command) error {
	currentUser := s.config.CurrentUsername

	currentUserFeeds, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser)
	if err != nil {
		return fmt.Errorf("Cant' find any user feeds")
	}

	for _, f := range currentUserFeeds {
		fmt.Println("-" + f.FeedName)
	}
	return nil
}

func handleUnfollow(s *state, cmd command, user database.User) error {
	allFeeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("%s", "can't fetch feeds"+err.Error())
	}

	if len(cmd.arguments) == 0 {
		return fmt.Errorf("no url provided to unfollow")
	}
	url := cmd.arguments[0]

	var feedID uuid.UUID
	for _, feed := range allFeeds {
		if feed.Url == url {
			feedID = feed.ID
		}
	}

	if err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feedID,
	}); err != nil {
		return fmt.Errorf("couldn't unfollow %s", url)
	}

	return nil
}

func handleBrowse(s *state, cmd command) error {
	const defaultBrowseLimit int32 = 2

	limit := defaultBrowseLimit
	if len(cmd.arguments) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.arguments[0])
		if err != nil {
			return fmt.Errorf("parse browse limit: %w", err)
		}
		if parsedLimit <= 0 {
			return fmt.Errorf("browse limit must be greater than 0")
		}

		limit = int32(parsedLimit)
	}

	posts, err := s.db.BrowsePosts(context.Background(), limit)
	if err != nil {
		return fmt.Errorf("browse posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf(
			"\nTitle: %s\nURL: %s\nDescription: %s\nPublishedAt: %v\nFeedID: %v\n",
			post.Title.String,
			post.Url.String,
			post.Description.String,
			post.PublishedAt.Time.Format(time.RFC1123),
			post.FeedID.UUID,
		)
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUserByUsername(context.Background(), s.config.CurrentUsername)
		if err != nil {
			return fmt.Errorf("current user not found: %w", err)
		}
		return handler(s, cmd, user)
	}
}

func main() {
	cfg := config.Read()

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		panic("Can't open DB connection" + err.Error())
	}
	dbQueries := database.New(db)

	appState := state{config: &cfg, db: dbQueries}

	cmds := commands{
		commands: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handleDeleteAllUsers)
	cmds.register("users", handleGetAllUsers)
	cmds.register("agg", handleAgg)
	cmds.register("addfeed", middlewareLoggedIn(handleAddFeed))
	cmds.register("feeds", handleGetAllFeeds)
	cmds.register("follow", handleFollow)
	cmds.register("following", handleFollowing)
	cmds.register("unfollow", middlewareLoggedIn(handleUnfollow))
	cmds.register("browse", handleBrowse)

	// Use os.Args to get the command-line arguments
	if len(os.Args) < 2 {
		fmt.Println("No command provided.")
		os.Exit(1)
	}

	cmdName := os.Args[1]
	args := os.Args[2:]

	cmd := command{
		name:      cmdName,
		arguments: args,
	}

	// Run the command
	if err := cmds.run(&appState, cmd); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
