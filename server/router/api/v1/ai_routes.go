package v1

import (
	"encoding/json"
	"net/http"

	"github.com/labstack/echo/v5"

	v1pb "github.com/usememos/memos/proto/gen/api/v1"
)

// RegisterAIRoutes registers the AI service HTTP endpoints.
// These are plain REST endpoints until buf generate creates the gRPC-Gateway handlers.
func (s *APIV1Service) RegisterAIRoutes(g *echo.Group) {
	g.POST("/api/v1/ai/chat", func(c *echo.Context) error {
		var req v1pb.ChatRequest
		if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
		}
		resp, err := s.Chat(c.Request().Context(), &req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, resp)
	})

	g.POST("/api/v1/:name/ai:regenerate", func(c *echo.Context) error {
		name := c.Param("name")
		req := &v1pb.RegenerateMemoAIRequest{Name: "memos/" + name}
		resp, err := s.RegenerateMemoAI(c.Request().Context(), req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, resp)
	})
}
