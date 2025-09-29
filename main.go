package main

import (
	"database/sql"
	"errors"

	"github.com/kurai1979/gator/internal/database"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)
import (
	"fmt"
	"log"
	"os"

	"github.com/kurai1979/gator/internal/config"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	args := os.Args
	if len(args) < 2 {
		log.Fatal("No command provided")
	}

	configfile, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("postgres", configfile.DbUrl)
	if err != nil {
		log.Fatal("failed to connect to the database:", err)
	}
	defer db.Close()
	programState := &state{
		cfg: configfile,
		db:  database.New(db),
	}

	commands := &commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerListUsers)
	commands.register("agg", handlerFeed)
	commands.register("addfeed", middlewareLoggedIn(AddFeedHandler))
	commands.register("feeds", listFeedsHandler)
	commands.register("follow", middlewareLoggedIn(followFeedHandler))
	commands.register("following", getFollowingFeedsHandler)
	commands.register("unfollow", middlewareLoggedIn(unFollowFeedHandler))
	commands.register("browse", middlewareLoggedIn(browseHandler))

	command := command{Name: args[1], Args: args[2:]}

	if err := commands.run(programState, command); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" {
				fmt.Println("Error: User already exists")
			}
		}
		log.Fatal(err)
	}
}
