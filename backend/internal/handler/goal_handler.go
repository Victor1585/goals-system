package handler

import (
	"net/http"
	"strconv"

	"goals-system/backend/internal/dto"
	"goals-system/backend/internal/middleware"
	"goals-system/backend/internal/models"
	"goals-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type GoalHandler struct {
	goalSvc *service.GoalService
}

func NewGoalHandler(goalSvc *service.GoalService) *GoalHandler {
	return &GoalHandler{goalSvc: goalSvc}
}

// GET /api/v1/goals
func (h *GoalHandler) ListGoals(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	status := c.Query("status")
	complexity := c.Query("complexity")

	goals, err := h.goalSvc.ListGoals(userID, status, complexity)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	responses := make([]dto.GoalResponse, len(goals))
	for i, g := range goals {
		responses[i] = goalToDTO(g)
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"goals": responses}})
}

// POST /api/v1/goals
func (h *GoalHandler) CreateGoal(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req dto.CreateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	goal, err := h.goalSvc.CreateGoal(userID, req)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"goal": goalToDTO(*goal)}})
}

// GET /api/v1/goals/stats
func (h *GoalHandler) GetStats(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	stats, err := h.goalSvc.GetStats(userID)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": stats})
}

// GET /api/v1/goals/:id
func (h *GoalHandler) GetGoal(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	id, err := parseID(c)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid goal id")
		return
	}

	goal, err := h.goalSvc.GetGoal(id, userID)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"goal": goalToDTO(*goal)}})
}

// PATCH /api/v1/goals/:id
func (h *GoalHandler) UpdateGoal(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	id, err := parseID(c)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid goal id")
		return
	}

	var req dto.UpdateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	goal, err := h.goalSvc.UpdateGoal(id, userID, req)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"goal": goalToDTO(*goal)}})
}

// DELETE /api/v1/goals/:id
func (h *GoalHandler) DeleteGoal(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	id, err := parseID(c)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid goal id")
		return
	}

	if err := h.goalSvc.DeleteGoal(id, userID); err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func goalToDTO(g models.Goal) dto.GoalResponse {
	resp := dto.GoalResponse{
		ID:          g.ID,
		Title:       g.Title,
		Description: g.Description,
		Complexity:  g.Complexity,
		Status:      g.Status,
		ParentID:    g.ParentID,
		DueDate:     g.DueDate,
		CompletedAt: g.CompletedAt,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
	for _, child := range g.Children {
		resp.Children = append(resp.Children, goalToDTO(child))
	}
	return resp
}

