package handlers

import (
	"golearn/database"
	"golearn/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetCourses(c *gin.Context) {
	var courses []models.Course

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	category := c.Query("category")
	sortQuery := c.DefaultQuery("sort", "created_at desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	query := database.DB.Model(&models.Course{}).Preload("Teacher")
	if category != "" {
		query = query.Where("category = ?", category)
	}

	var total int64
	query.Count(&total)

	sortField := "created_at"
	sortDir := "desc"
	allowedSortFields := map[string]bool{
		"created_at": true,
		"title":      true,
	}
	parts := strings.Fields(sortQuery)
	if len(parts) >= 1 && allowedSortFields[parts[0]] {
		sortField = parts[0]
	}
	if len(parts) >= 2 {
		dir := strings.ToLower(parts[1])
		if dir == "asc" || dir == "desc" {
			sortDir = dir
		}
	}
	sort := sortField + " " + sortDir

	query.Order(sort).Offset(offset).Limit(limit).Find(&courses)

	c.JSON(http.StatusOK, gin.H{
		"data":  courses,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func GetCourse(c *gin.Context) {
	var course models.Course
	if err := database.DB.Preload("Teacher").Preload("Lessons").First(&course, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kurs bulunamadı"})
		return
	}
	c.JSON(http.StatusOK, course)
}

func CreateCourse(c *gin.Context) {
	var course models.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	course.TeacherID = userID

	database.DB.Create(&course)
	c.JSON(http.StatusCreated, course)
}

func UpdateCourse(c *gin.Context) {
	var course models.Course
	if err := database.DB.First(&course, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kurs bulunamadı"})
		return
	}

	userID := c.GetUint("user_id")
	if course.TeacherID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Bu kursu sadece sahibi düzenleyebilir"})
		return
	}

	var input models.Course
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Title != "" {
		course.Title = input.Title
	}
	course.Description = input.Description
	course.Category = input.Category

	database.DB.Save(&course)
	c.JSON(http.StatusOK, course)
}

func DeleteCourse(c *gin.Context) {
	var course models.Course
	if err := database.DB.First(&course, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kurs bulunamadı"})
		return
	}

	userID := c.GetUint("user_id")
	if course.TeacherID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Bu kursu sadece sahibi silebilir"})
		return
	}

	database.DB.Delete(&course)
	c.JSON(http.StatusOK, gin.H{"message": "Kurs silindi"})
}
