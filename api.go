package main

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog/log"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
)

type request struct {
	Channel string `json:"channel"`
	Message string `json:"message"`
}

func postHandler(c echo.Context) error {
	var req request
	if err := c.Bind(&req); err != nil {
		return err
	}

	prompts := logic.ParseMessage(req.Message)
	if len(prompts) == 0 {
		return nil
	}

	for _, prompt := range prompts {
		resultID, err := logic.ProcessQuery(req.Channel, logic.ParseTokens(prompt))
		if err != nil {
			return c.String(
				http.StatusInternalServerError,
				err.Error(),
			)
		}
		log.Info().
			Strs("prompt", prompt).
			Str("resultID", resultID).
			Msg("processed prompt")
	}

	return nil
}

func runApi() error {
	e := echo.New()
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))
	assetHandler := http.FileServer(http.FS(os.DirFS(".")))
	e.GET("/static/*",
		echo.WrapHandler(http.StripPrefix("/static/", assetHandler)),
	)
	e.POST("/", postHandler)

	const addr = ":1323"
	return e.Start(addr)
}
