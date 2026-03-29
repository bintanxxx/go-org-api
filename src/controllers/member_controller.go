package controllers

import (
	"net/http"

	"go-org-api/src/models"
	"go-org-api/src/services"

	"github.com/gin-gonic/gin"
)

type MemberController struct {
	Service *services.MemberService
}

func (c *MemberController) Register(ctx *gin.Context) {
	var member models.Member

	// Membaca input JSON dari user dan memasukkannya ke struct Member
	if err := ctx.ShouldBindJSON(&member); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	// Memanggil service untuk menyimpan data
	createdMember, err := c.Service.RegisterMember(member)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data ke database"})
		return
	}

	// Sesuai kriteria task: Mengembalikan HTTP Status 201 Created [cite: 15, 30]
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Pendaftaran berhasil!",
		"data":    createdMember,
	})
}