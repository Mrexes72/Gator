package main

import (
	"context"
	"fmt"

	"gator/internal/database"
)

// middlewareLoggedIn wrapper en handler som krever innlogget bruker
// Den henter brukeren fra databasen og sender den som parameter til handleren
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	// Returner en "normal" handler-funksjon
	return func(s *state, cmd command) error {
		// 1. Sjekk at en bruker er logget inn i config
		currentUser := s.cfg.CurrentUserName
		if currentUser == "" {
			return fmt.Errorf("no user is logged in")
		}

		// 2. Hent brukeren fra databasen
		user, err := s.db.GetUser(context.Background(), currentUser)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		// 3. Kall den originale handleren med brukeren
		return handler(s, cmd, user)
	}
}
