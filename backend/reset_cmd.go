package main

import (
	"errors"
	"fmt"

	"github.com/Prusika/prusika/backend/database"
	"github.com/Prusika/prusika/backend/handlers"
)

// resetPasswordCommand is the first argument that resets a password instead
// of starting the server.
const resetPasswordCommand = "reset-password"

// runResetPassword gives a user a new random password and prints it:
//
//	prusika reset-password EMAIL
//
// All sessions of the user end. Prusika sends no email, so this is how
// someone who forgot their password gets back in.
func runResetPassword(dbDriver, dbSource string, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: prusika " + resetPasswordCommand + " EMAIL")
	}
	db, err := database.InitDB(dbDriver, dbSource)
	if err != nil {
		return err
	}
	defer db.Close()

	password, err := handlers.ResetPassword(db, args[0])
	if err != nil {
		return err
	}
	fmt.Printf("New password for %s: %s\n", args[0], password)
	fmt.Println("All sessions of this user were ended. The password should be changed after signing in.")
	return nil
}
