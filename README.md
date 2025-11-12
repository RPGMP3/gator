Gator is a command-line RSS aggregator written in Go.
It lets you register users, add and follow RSS feeds, scrape new posts, and browse your own personalized news feed — all from the terminal.

**Prerequisites**

You’ll need the following installed:

Go (1.22 or newer) — https://go.dev/dl
PostgreSQL (15 or newer) — https://www.postgresql.org/download/

Make sure Postgres is running and that you have a database and user ready for Gator.

sudo -u postgres psql
CREATE DATABASE gator;
CREATE USER gator_user WITH PASSWORD 'password';
GRANT ALL PRIVILEGES ON DATABASE gator TO gator_user;
\q
Then set your database URL in your shell:

bash
Copy code
export DATABASE_URL="postgres://gator_user:password@localhost:5432/gator?sslmode=disable"

**Installation**

Clone the repository and install the CLI:

git clone https://github.com/<your-username>/gator.git
cd gator
go install


That will build a binary named gator and install it in your $GOBIN (usually ~/go/bin).
Make sure that directory is on your PATH:

export PATH="$PATH:$(go env GOPATH)/bin"


Now you can run Gator from anywhere:

gator --help

**Configuration**

Gator stores its configuration in a file named .gatorconfig.json inside your home directory (it’s created automatically when you register/login).

Typical config file:

{
  "db_url": "postgres://gator_user:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": "your-username"
}

**Usage**

First-time setup
gator reset                 # reset the database (deletes all data)
gator register alice        # create a new user
gator login alice           # log in as alice

Add and follow feeds
gator addfeed "TechCrunch" "https://techcrunch.com/feed/"
gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
gator feeds                 # list all known feeds
gator following             # list feeds you follow

Aggregate (scrape) posts
gator agg 1m


This will:

fetch the next RSS feed every 1 minute

store new posts in your database

Press Ctrl+C to stop.

Browse your personalized feed
gator browse          # show 2 most recent posts
gator browse 5        # show 5 most recent posts

Follow / Unfollow
gator follow "https://news.ycombinator.com/rss"
gator unfollow "https://news.ycombinator.com/rss"


