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
	// 1. Check if API Key is already configured
	if ctx.Config.APIKey != "" {
		// Verify the existing key
		user, err := ctx.API.GetUser()
		if err == nil {
			fmt.Printf("Logged in as: %s (%s)\n", user.Name, user.Email)
			fmt.Println("To login with another user, please run 'xeodocs logout' first.")
			return nil
		}

		// If verification failed, treat as invalid/expired
		fmt.Println("Current configured API Key is invalid or expired.")
		fmt.Println("Logging out...")
		if err := ctx.Config.SaveAPIKey(""); err != nil {
			return fmt.Errorf("failed to clear invalid API Key: %w", err)
		}
		// Clear the API key in the current client instance so it doesn't use the old one
		ctx.API.APIKey = ""
	}

	// 2. Prompt for new API Key
	fmt.Print("Enter your API Key: ")
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("failed to read API Key: %w", err)
	}
	fmt.Println() // Add a newline after input

	apiKey := strings.TrimSpace(string(bytePassword))
	if apiKey == "" {
		return fmt.Errorf("API Key is required")
	}

	// 3. Verify the new API Key
	fmt.Println("Verifying API Key...")

	// Temporarily set the key on the client to verify it
	// We preserve the old key just in case, though we cleared it above if it was invalid.
	// But if we came here from scratch, ctx.API.APIKey is empty.
	ctx.API.APIKey = apiKey

	user, err := ctx.API.GetUser()
	if err != nil {
		// If verification fails, we don't save it
		// Reset client key to be safe (though it doesn't matter much as we return error)
		ctx.API.APIKey = ""
		return fmt.Errorf("invalid API Key: %w", err)
	}

	// 4. Save API Key
	fmt.Println("Saving API Key...")
	if err := ctx.Config.SaveAPIKey(apiKey); err != nil {
		return fmt.Errorf("failed to save API key: %w", err)
	}

	fmt.Printf("Logged in successfully as %s (%s).\n", user.Name, user.Email)
	return nil
}
