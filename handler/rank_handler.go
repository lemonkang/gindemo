package handler

import (
	"demo2/dto"
	"demo2/service"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetTop10(c *gin.Context) {
	data, err := service.GetTop10()
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, data)
}

func UpdateScore(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	score, _ := strconv.ParseFloat(c.Query("score"), 64)

	err := service.UpdateScore(id, score)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, "ok")
}

func CreateStudent(c *gin.Context) {
	var req dto.CreateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	student, err := service.CreateStudent(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, student)
}

func GetRank(c *gin.Context) {
	member := c.Query("member")
	if member == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "member is required"})
		return
	}

	rank, err := service.GetRank(member)
	if err != nil {
		if errors.Is(err, service.ErrRankMemberNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "member not found in rank"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"member": member,
		"rank":   rank,
	})
}
