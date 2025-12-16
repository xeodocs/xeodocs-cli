package commands

import (
	"fmt"
)

type LogoutCmd struct{}

func (c *LogoutCmd) Run(ctx *Context) error {
	fmt.Println("Logging out...")

	// Clear the API Key by saving an empty string
	if err := ctx.Config.SaveAPIKey(""); err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	fmt.Println("Logged out successfully.")
	return nil
}
