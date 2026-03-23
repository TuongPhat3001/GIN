package album

import (
	"fmt"
	"net/http"
	"server4/internal/auth"
	"server4/internal/user"

	"github.com/gin-gonic/gin"
)

type createAlbumRequest struct {
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

type updateAlbumRequest struct {
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

type patchAlbumRequest struct {
	Title  *string  `json:"title,omitempty"`
	Artist *string  `json:"artist,omitempty"`
	Price  *float64 `json:"price,omitempty"`
}

var lastID = 3

func GenerateAlbumID() string {
	lastID++
	return fmt.Sprintf("%d", lastID)
}

func EnsureArtistOwnerID(ctx *gin.Context, a *Album) bool {
	role := auth.GetRole(ctx)
	userID := auth.GetUserID(ctx)

	if role != string(user.RoleArtist) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Only Artist could access"})
		return false
	}

	if a.OwnerID != userID {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "It is not owned by you"})
		return false
	}

	return true
}

func canViewAlbum(c *gin.Context, a *Album) bool {
	role := auth.GetRole(c)
	userID := auth.GetUserID(c)

	if role == string(user.RoleAdmin) {
		return true
	}

	if role == string(user.RoleArtist) && a.OwnerID == userID {
		return true
	}

	return false
}

func GetAllAlbumsHandler(ctx *gin.Context) {
	role := auth.GetRole(ctx)

	if role != string(user.RoleAdmin) {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "only admin can view all albums"})
		return
	}

	albums, err := GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch albums"})
		return
	}

	ctx.JSON(http.StatusOK, albums)
}

func GetAlbumByIDHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	album, err := GetByID(id)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "failed to fetch album"})
		return
	}
	if album == nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"msg": "Album Not Found"})
		return
	}

	if !canViewAlbum(ctx, album) {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "You are not allowed to view this album"})
		return
	}

	ctx.JSON(http.StatusOK, album)
}

func PostAlbumHandler(ctx *gin.Context) {
	role := auth.GetRole(ctx)
	if role != string(user.RoleArtist) {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "admin cannot create albums"})
		return
	}

	var req createAlbumRequest
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	ownerID := auth.GetUserID(ctx)

	newAlbum := Album{
		ID:      GenerateAlbumID(),
		Title:   req.Title,
		Artist:  req.Artist,
		Price:   req.Price,
		OwnerID: ownerID,
	}

	created, err := Create(newAlbum)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create album"})
		return
	}

	ctx.JSON(http.StatusCreated, created)
}

func PutAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	existing, err := GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch album"})
		return
	}
	if existing == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "album not found"})
		return
	}

	if !EnsureArtistOwnerID(ctx, existing) {
		return
	}

	var req updateAlbumRequest
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	updated := Album{
		ID:      id,
		Title:   req.Title,
		Artist:  req.Artist,
		Price:   req.Price,
		OwnerID: existing.OwnerID,
	}

	res, ok, err := Update(id, updated)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update album"})
		return
	}
	if !ok {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "album not found"})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func PatchAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	existing, err := GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch album"})
		return
	}
	if existing == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "album not found"})
		return
	}

	if !EnsureArtistOwnerID(ctx, existing) {
		return
	}

	var req patchAlbumRequest
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Artist != nil {
		existing.Artist = *req.Artist
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}

	res, ok, err := Update(id, *existing)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update album"})
		return
	}
	if !ok {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "album not found"})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func DeleteAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	existing, err := GetByID(id)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "failed to fetch album"})
		return
	}
	if existing == nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"msg": "Album Not Found"})
		return
	}

	if !EnsureArtistOwnerID(ctx, existing) {
		return
	}

	ok, err := Delete(id)
	if err != nil || !ok {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "can not delete album"})
		return
	}

	ctx.Status(http.StatusNoContent)
}
