# gator

`gator` is a small RSS aggregation CLI written in Go with PostgreSQL for storage. It lets you register users, add and follow feeds, scrape posts into a local database, and browse saved posts from the terminal.

## Requirements

You need the following installed before running `gator`:

- Go
- PostgreSQL

You will also need a PostgreSQL database that `gator` can connect to.

## Installation

For production-style usage, install the compiled CLI with `go install`:

```bash
go install github.com/buondevid/go-gator@latest
```

After installation, run the binary directly:

```bash
gator
```

`go run .` is intended for local development. Once installed or built, the program should be run as a normal compiled binary.

The Go module path for this project is `github.com/buondevid/go-gator`.

## Local development

To run the project locally from source:

```bash
git clone https://github.com/buondevid/go-gator.git
cd go-gator
go build -o gator
```

This builds a local binary in the repo root. You can then run it with:

```bash
./gator
```

## Database setup

Create a PostgreSQL database, then apply the migrations in `sql/schema`.

One common approach is to use `goose`:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir sql/schema postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
```

Adjust the connection string to match your local PostgreSQL setup.

## Config file

`gator` reads its config from:

```bash
~/.gatorconfig.json
```

Example:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_username": ""
}
```

`db_url` should point to your PostgreSQL database.

`current_username` is updated by the CLI when you register or log in.

## Running the program

After building or installing the binary, you can run commands like:

```bash
gator register lane
gator login lane
gator addfeed "Hacker News" "https://news.ycombinator.com/rss"
gator follow "https://news.ycombinator.com/rss"
gator following
gator browse 5
gator agg 1m
```

During development, the equivalent commands are:

```bash
go run . register lane
go run . login lane
go run . addfeed "Hacker News" "https://news.ycombinator.com/rss"
```

## Commands

The CLI currently supports these commands:

- `register <username>`: create a user and set them as the current user
- `login <username>`: switch the current user
- `users`: list all users
- `reset`: delete all users
- `addfeed <name> <url>`: add a feed for the current user
- `feeds`: list feeds
- `follow <url>`: follow a feed by URL
- `following`: list feeds followed by the current user
- `unfollow <url>`: unfollow a feed by URL
- `agg <duration>`: continuously fetch feeds on an interval like `5s`, `30s`, or `1m`
- `browse [limit]`: print recent posts, defaulting to `2`

## Aggregation

The `agg` command is designed to run continuously in its own terminal:

```bash
gator agg 1m
```

It will repeatedly:

- select the next feed to fetch
- request the RSS feed
- insert new posts into the database
- skip duplicate posts that were already saved

Use `Ctrl+C` to stop it.

When testing aggregation, use a sensible interval so you do not make too many requests to third-party servers too quickly.
