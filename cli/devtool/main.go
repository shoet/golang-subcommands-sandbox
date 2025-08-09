package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/subcommands"
)

type ListUsersCommand struct{}

var _ subcommands.Command = (*ListUsersCommand)(nil)

func (c *ListUsersCommand) Name() string {
	return "list-users"
}
func (c *ListUsersCommand) Synopsis() string {
	return "list all users"
}
func (c *ListUsersCommand) Usage() string {
	return `list-users [OPTIONS]:

Print all users to stdout.

OPTIONS:
`
}
func (c *ListUsersCommand) SetFlags(f *flag.FlagSet) {
	f.Int("limit", 10, "limit")
}
func (c *ListUsersCommand) Execute(ctx context.Context, f *flag.FlagSet, args ...interface{}) subcommands.ExitStatus {
	return subcommands.ExitSuccess
}

type RegisterUserCommand struct {
	Email    string
	Password string
}

var _ subcommands.Command = (*RegisterUserCommand)(nil)

func (c *RegisterUserCommand) Name() string {
	return "register-user"
}
func (c *RegisterUserCommand) Synopsis() string {
	return "Register a new user"
}
func (c *RegisterUserCommand) Usage() string {
	return `register-user [OPTIONS]:

Register a new user with the provided email and password.

OPTIONS:
`
}
func (c *RegisterUserCommand) SetFlags(f *flag.FlagSet) {
	f.StringVar(&c.Email, "email", "", "Email")
	f.StringVar(&c.Password, "password", "", "Password")
}
func (c *RegisterUserCommand) Execute(_ context.Context, f *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
	fmt.Printf("Registering user with email: %s, password: %s\n", c.Email, c.Password)
	return subcommands.ExitSuccess
}

func main() {
	subcommands.Register(subcommands.HelpCommand(), "global")     // helpサブコマンド
	subcommands.Register(subcommands.FlagsCommand(), "global")    // flagsサブコマンド
	subcommands.Register(subcommands.CommandsCommand(), "global") // commandsサブコマンド

	subcommands.Register(&ListUsersCommand{}, "dev")
	subcommands.Register(&RegisterUserCommand{}, "dev")

	flag.Parse()
	ctx := context.Background()
	os.Exit(int(subcommands.Execute(ctx)))
}
