package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Serve static files
	r.Static("/static", "/app/static")

	// Load templates
	r.LoadHTMLGlob("./templates/pages/*.html")

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	r.GET("/about", func(c *gin.Context) {
		c.HTML(200, "about.html", nil)
	})

	r.GET("/contact", func(c *gin.Context) {
		c.HTML(200, "contact.html", nil)
	})

	// Start server
	r.Run(":8080")
}
