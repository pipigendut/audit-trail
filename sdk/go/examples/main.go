package main

import (
	"context"
	"log"

	audit "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go"
	auditgin "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	client := audit.NewFromEnv()
	client.Start(context.Background())
	defer client.Close()

	r := gin.New()
	r.Use(auditgin.GinMiddleware(client, auditgin.GinOptions{}))
	r.POST("/members/:id", func(c *gin.Context) {
		if err := audit.ClientFromCtx(c.Request.Context()).Track(c.Request.Context(), audit.Event{
			Action:         "member.updated",
			ResourceType:   "members",
			ResourceID:     c.Param("id"),
			SourceDatabase: "primary",
		}); err != nil {
			log.Printf("audit track error: %v", err)
		}
		c.Status(204)
	})
	_ = r.Run(":8080")
}
