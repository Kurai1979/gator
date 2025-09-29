# Gator RSS Aggregator

A command-line RSS feed aggregator built in Go that allows users to follow RSS feeds and browse posts directly from the terminal.

## Features

- 🔐 User management (register, login, reset)
- 📰 RSS feed management (add feeds, follow/unfollow)
- 🔄 Automatic feed aggregation with configurable intervals
- 📖 Browse posts from followed feeds in the terminal
- 🗄️ PostgreSQL database storage
- 🔍 Duplicate post detection and handling
- 📅 Intelligent RSS date parsing (multiple format support)
- 🎨 HTML entity unescaping for clean text display

## Prerequisites

- Go 1.25.1 or later
- PostgreSQL database
- `goose` for database migrations
- `sqlc` for generating database code

## Installation

1. Clone the repository:
```bash
git clone https://github.com/kurai1979/gator
cd gator
```

2. Install dependencies:
```bash
go mod tidy
```

3. Set up your PostgreSQL database and update the connection string in your config file.

4. Run database migrations:
```bash
cd sql/schema
bash upgrade.sh
```

5. Generate database code with sqlc:
```bash
sqlc generate
```

6. Build the application:
```bash
go build -o bin/gator
```

## Configuration

The application uses a configuration file to store database connection details and the current user. The config is managed automatically through the application commands.

## Commands

### User Management

- **`register <username>`** - Register a new user
- **`login <username>`** - Login as an existing user
- **`users`** - List all registered users
- **`reset`** - Reset the database (removes all users and feeds)

### Feed Management

- **`addfeed <name> <url>`** - Add a new RSS feed and automatically follow it
- **`feeds`** - List all feeds in the system
- **`follow <url>`** - Follow an existing feed
- **`following`** - Show feeds you're following
- **`unfollow <url>`** - Unfollow a feed

### Post Management

- **`agg <duration>`** - Start the aggregator to fetch posts from feeds
  - `duration` examples: `1s`, `30s`, `1m`, `5m`, `1h`
- **`browse [limit]`** - Browse posts from your followed feeds
  - `limit` is optional (default: 2 posts)

## Usage Examples

### Getting Started

1. Register a new user:
```bash
./bin/gator register john
```

2. Add and follow RSS feeds:
```bash
./bin/gator addfeed "BBC News" "http://feeds.bbci.co.uk/news/rss.xml"
./bin/gator addfeed "TechCrunch" "https://techcrunch.com/feed/"
```

3. Start aggregating posts:
```bash
./bin/gator agg 1m
```

4. Browse your posts:
```bash
./bin/gator browse 5
```

### Managing Feeds

```bash
# See all available feeds
./bin/gator feeds

# Follow an existing feed
./bin/gator follow "http://feeds.bbci.co.uk/news/rss.xml"

# See what feeds you're following
./bin/gator following

# Unfollow a feed
./bin/gator unfollow "http://feeds.bbci.co.uk/news/rss.xml"
```

### Browsing Posts

```bash
# Browse latest 2 posts (default)
./bin/gator browse

# Browse latest 10 posts
./bin/gator browse 10

# Browse latest 50 posts
./bin/gator browse 50
```

## Database Schema

### Users Table
- `id` (UUID, Primary Key)
- `created_at`, `updated_at` (Timestamps)
- `name` (String, Unique)

### Feeds Table
- `id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to Users)
- `name` (String, Unique)
- `url` (String, Unique)
- `created_at`, `updated_at` (Timestamps)
- `last_fetched_at` (Nullable Timestamp)

### Feed Follows Table
- `id` (Integer, Primary Key)
- `user_id` (UUID, Foreign Key to Users)
- `feed_id` (UUID, Foreign Key to Feeds)
- `created_at`, `updated_at` (Timestamps)

### Posts Table
- `id` (UUID, Primary Key)
- `created_at`, `updated_at` (Timestamps)
- `title` (Nullable Text)
- `url` (String, Unique)
- `description` (Nullable Text)
- `published_at` (Nullable Timestamp)
- `feed_id` (UUID, Foreign Key to Feeds)

## RSS Feed Support

Gator supports standard RSS 2.0 feeds and handles:
- Multiple date formats (RFC1123, RFC822, ISO 8601, etc.)
- HTML entity unescaping in titles and descriptions
- Duplicate post detection by URL
- Error handling for malformed feeds

## Development

### Project Structure

```
gator/
├── main.go                 # Application entry point
├── command.go              # Command registration and middleware
├── handler_*.go           # Command handlers
├── rss_feed.go            # RSS parsing logic
├── scrape_feeds.go        # Feed aggregation logic
├── internal/
│   ├── config/            # Configuration management
│   └── database/          # Generated database code (sqlc)
├── sql/
│   ├── queries/           # SQL queries for sqlc
│   └── schema/            # Database migrations (goose)
└── bin/                   # Built binaries
```

### Adding New Commands

1. Create a handler function in an appropriate `handler_*.go` file
2. Register the command in `main.go`
3. Use `middlewareLoggedIn()` wrapper for commands requiring authentication

### Database Changes

1. Create new migration file in `sql/schema/`
2. Add queries to appropriate file in `sql/queries/`
3. Run `goose up` to apply migrations
4. Run `sqlc generate` to generate Go code

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is open source and available under the MIT License.

## Troubleshooting

### Common Issues

**"No command provided" error:**
- Make sure you're passing a command as the first argument

**Database connection errors:**
- Verify your PostgreSQL connection string in the config
- Ensure PostgreSQL is running and accessible

**RSS parsing errors:**
- Some feeds may have malformed XML - this is handled gracefully
- Check that the feed URL returns valid RSS/XML content

**"Command not found" error:**
- Make sure you're using a valid command (see Commands section above)
- Check that you're logged in for commands that require authentication
