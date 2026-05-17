package router

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/shin-lang/auth-service/internal/config"
	"github.com/shin-lang/auth-service/internal/handler"
	"github.com/shin-lang/auth-service/internal/middleware"
	"github.com/shin-lang/auth-service/internal/service"
	"gorm.io/gorm"
)

func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	bundle, err := middleware.NewBundle("./i18n")
	if err != nil {
		log.Fatalf("i18n bundle: %v", err)
	}

	authSvc := service.NewAuth(cfg, db)
	authH := handler.NewAuth(authSvc, cfg)

	r := gin.Default()
	r.Use(middleware.I18n(bundle))

	r.GET("/healthz", handler.Health)

	r.GET("/swagger/auth/openapi.yaml", func(c *gin.Context) {
		data, err := os.ReadFile(filepath.Join("docs", "openapi.yaml"))
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, "application/yaml", data)
	})
	r.GET("/swagger/auth", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", swaggerHTML("auth"))
	})

	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/login", authH.Login)
		api.GET("/auth/me", authH.Me)
	}
	return r
}

func swaggerHTML(service string) []byte {
	return []byte(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>` + service + ` API docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => SwaggerUIBundle({
      url: "/swagger/` + service + `/openapi.yaml",
      dom_id: "#swagger-ui"
    });
  </script>
</body>
</html>`)
}
