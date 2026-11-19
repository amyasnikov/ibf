package main

import (
	"fmt"
	"os"
)

//go:generate go run github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc5 init -g main.go -d .,../internal --parseInternal --parseDependency --v3.1 -o ../internal/api/rest --outputTypes json
//go:generate sed -i "s/\"openapi\": \"3.1.0\"/\"openapi\": \"3.0.3\"/" ../internal/api/rest/swagger.json

// @title InfraBuffet API
// @version 0.1.0
// @description API for low-code infrastructure change management.
// @description Protected endpoints accept the session_id cookie or an API token in the Authorization: Bearer header.
// @BasePath /api
// @Accept json
// @Produce json
// @securityDefinitions.apikey CookieAuth
// @in cookie
// @name session_id

// @securityDefinitions.bearerauth BearerAuth
func main() {
	root, err := newRootCommand()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
