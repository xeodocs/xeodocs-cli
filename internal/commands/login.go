package commands

import (
	"fmt"
	"strings"
	"syscall"

	"golang.org/x/term"

	"github.com/xeodocs/xeodocs-cli/internal/api"
	"github.com/xeodocs/xeodocs-cli/internal/config"
)

type Context struct {
	Config *config.Config
	API    *api.Client
}

type LoginCmd struct {
}

func (c *LoginCmd) Run(ctx *Context) error {
	fmt.Print("Enter your API Key: ")
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("failed to read API Key: %w", err)
	}
	fmt.Println() // Add a newline after input since ReadPassword doesn't add one

	apiKey := strings.TrimSpace(string(bytePassword))

	if apiKey == "" {
		return fmt.Errorf("API Key is required")
	}

	fmt.Println("Saving API Key...")
	if err := ctx.Config.SaveAPIKey(apiKey); err != nil {
		return fmt.Errorf("failed to save API key: %w", err)
	}
	fmt.Println("API Key saved successfully.")
	return nil
}
