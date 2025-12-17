package article

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

// Create godoc
// @Summary Create article
// @Description Create a new article
// @Tags articles
// @Accept json
// @Produce json
// @Param article body PostRequest true "Article payload"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /articles [post]
func (h *Handler) Create(c *gin.Context) {
	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.service.Create(req)
	c.JSON(http.StatusCreated, gin.H{"message": "article created"})
}

// GetAll godoc
// @Summary List articles
// @Description Get all articles with optional status filter
// @Tags articles
// @Accept json
// @Produce json
// @Param status query string false "Status filter"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /articles [get]
func (h *Handler) GetAll(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	var status *string
	if s := c.Query("status"); s != "" {
		status = &s
	}

	data, total, err := h.service.GetAll(limit, offset, status)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"data": data,
		"meta": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  total,
		},
	})
}

// GetByID godoc
// @Summary Get article by ID
// @Description Get a single article by its ID
// @Tags articles
// @Accept json
// @Produce json
// @Param id path int true "Article ID"
// @Success 200 {object} Post
// @Failure 404 {object} map[string]string
// @Router /articles/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	data, _ := h.service.GetByID(uint(id))
	c.JSON(http.StatusOK, data)
}

// Update godoc
// @Summary Update article
// @Description Update article by ID
// @Tags articles
// @Accept json
// @Produce json
// @Param id path int true "Article ID"
// @Param article body PostRequest true "Article payload"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /articles/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req PostRequest
	c.ShouldBindJSON(&req)
	h.service.Update(uint(id), req)
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

// Delete godoc
// @Summary Delete article
// @Description Delete article by ID
// @Tags articles
// @Accept json
// @Produce json
// @Param id path int true "Article ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /articles/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	h.service.Delete(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
