package errors

import (
	"github.com/gofiber/fiber/v2"
)

type ProblemDetails struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance,omitempty"`
}

func SendProblemDetails(c *fiber.Ctx, status int, problemType, title, detail string) error {
	c.Set("Content-Type", "application/problem+json")
	return c.Status(status).JSON(ProblemDetails{
		Type:     problemType,
		Title:    title,
		Status:   status,
		Detail:   detail,
		Instance: c.Path(),
	})
}
