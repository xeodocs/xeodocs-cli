package main

import (
	"github.com/alecthomas/kong"
	"github.com/xeodocs/xeodocs-cli/internal/api"
	"github.com/xeodocs/xeodocs-cli/internal/commands"
	"github.com/xeodocs/xeodocs-cli/internal/config"
)

var cli struct {
	Login  commands.LoginCmd  `cmd:"" help:"Authenticate with XeoDocs."`
	Clone  commands.CloneCmd  `cmd:"" help:"Clone a XeoDocs project."`
	Sync   commands.SyncCmd   `cmd:"" help:"Synchronize local environment with upstream."`
	Status commands.StatusCmd `cmd:"" help:"Show translation status."`
	List   commands.ListCmd   `cmd:"" help:"List files requiring attention."`
	Next   commands.NextCmd   `cmd:"" help:"Get next file to translate."`
	Submit commands.SubmitCmd `cmd:"" help:"Submit completed work."`
	Logout commands.LogoutCmd `cmd:"" help:"Log out and remove stored API key."`
}

func main() {
	cfg := config.Load()

	// Prepare context for commands
	ctx := kong.Parse(&cli)

	// Create API client (might be nil or unauthenticated for login command initially, but we pass cfg)
	client := api.NewClient(cfg)

	// Bind dependencies to be injectable into commands
	err := ctx.Run(&commands.Context{
		Config: cfg,
		API:    client,
	})

	ctx.FatalIfErrorf(err)
}
