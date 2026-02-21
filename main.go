package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/nazwadi/gator/internal/config"
	"github.com/nazwadi/gator/internal/database"
)

func main() {
	// Read Config
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("Error reading config: %v", err)
	}

	// Make state
	var appState state
	appState.cfg = &cfg

	db, err := sql.Open("postgres", appState.cfg.DBURL)
	dbQueries := database.New(db)
	appState.db = dbQueries

	// Make commands map
	cmds := commands{handlers: make(map[string]func(*state, command) error)}

	// Register commands
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", handlerBrowse)

	// Parse OS args into a command
	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s <command>\n", os.Args[0])
		os.Exit(1)
	}
	cmd := command{name: os.Args[1], args: os.Args[2:]}

	// Run
	if err := cmds.run(&appState, cmd); err != nil {
		fmt.Printf("received an error: %v, while trying to run command: %s\n", err, cmd.name)
		os.Exit(1)
	}
}
