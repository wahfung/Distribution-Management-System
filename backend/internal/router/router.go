package router

import (
	"io/fs"
	"net/http"

	"dispatch-server/backend/internal/handler"
	"dispatch-server/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Setup(
	logger *zap.Logger,
	siteH *handler.SiteHandler,
	taskH *handler.TaskHandler,
	issueH *handler.IssueHandler,
	wsH *handler.WSHandler,
	uploadDir string,
	frontendFS fs.FS,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.Logger(logger))

	api := r.Group("/api")
	{
		sites := api.Group("/sites")
		{
			sites.GET("", siteH.List)
			sites.POST("", siteH.Create)
			sites.PUT("/:id", siteH.Update)
			sites.DELETE("/:id", siteH.Delete)
		}

		tasks := api.Group("/tasks")
		{
			tasks.GET("", taskH.List)
			tasks.POST("", taskH.Create)
			tasks.PUT("/:id", taskH.Update)
			tasks.DELETE("/:id", taskH.Delete)
		}

		issues := api.Group("/issues")
		{
			issues.GET("", issueH.List)
			issues.PUT("/:id/flag", issueH.UpdateFlag)
			issues.GET("/:id/log", issueH.GetLog)
		}
	}

	r.GET("/ws", wsH.Handle)

	r.Static("/static/uploads", uploadDir)

	if frontendFS != nil {
		r.NoRoute(func(c *gin.Context) {
			// Try to serve the requested file
			path := c.Request.URL.Path
			if path == "/" {
				path = "index.html"
			} else {
				path = path[1:] // remove leading slash
			}

			if f, err := frontendFS.Open(path); err == nil {
				f.Close()
				http.FileServer(http.FS(frontendFS)).ServeHTTP(c.Writer, c.Request)
				return
			}

			// SPA fallback: serve index.html for unmatched routes
			c.Request.URL.Path = "/"
			http.FileServer(http.FS(frontendFS)).ServeHTTP(c.Writer, c.Request)
		})
	}

	return r
}
