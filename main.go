package main

import (
	"server4/internal/album"
	"server4/internal/auth"
	db "server4/internal/database"
	"server4/internal/user"

	"github.com/gin-gonic/gin"
)

func main() {
	db.MongoDBConnect()
	router := gin.Default()

	router.POST("/login", user.LoginHandler)

	api := router.Group("/api")
	api.Use(auth.AuthMiddleware())

	//NOTE: Homework 1
	api.GET("/albums", album.GetAllAlbumsHandler)
	api.GET("/albums/:id", album.GetAlbumByIDHandler)
	api.POST("/albums", album.PostAlbumHandler)
	api.PUT("/albums/:id", album.PutAlbumHandler)
	api.PATCH("/albums/:id", album.PatchAlbumHandler)
	api.DELETE("/albums/:id", album.DeleteAlbumHandler)

	// NOTE: Kết nối với MySQL/MongoDB để lưu trữ dữ liệu Album và User

	router.Run(":9999")
}
