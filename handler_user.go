package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kurai1979/gator/internal/database"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't delete users: %w", err)
	}
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	name := cmd.Args[0]

	_, dbErr := s.db.GetUserByName(context.Background(), name)
	if dbErr != nil {
		return fmt.Errorf("couldn't find user: %w", dbErr)
	}

	err := s.cfg.SetCurrentUserName(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("User switched successfully!")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	params := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	}
	createdUser, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}
	if err := s.cfg.SetCurrentUserName(createdUser.Name); err != nil {
		return err
	}

	fmt.Printf("Created user with ID %v\n", createdUser)
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list users: %w", err)
	}
	for _, user := range users {
		name := user.Name
		if name == s.cfg.CurrentUserName {
			name = user.Name + " (current)"
		}
		fmt.Printf("* %s\n", name)
	}

	return nil
}
