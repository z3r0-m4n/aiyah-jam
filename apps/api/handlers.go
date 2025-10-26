package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	trafficService *TrafficService
}

func NewHandlers(trafficService *TrafficService) *Handlers {
	return &Handlers{
		trafficService: trafficService,
	}
}

// GetAllCrossings returns traffic info for all border crossings
func (h *Handlers) GetAllCrossings(c *gin.Context) {
	crossings, err := h.trafficService.GetAllCrossingsInfo(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "failed_to_fetch_crossings",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, CrossingsResponse{
		Crossings: crossings,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// GetCauseway returns traffic info for the Johor-Singapore Causeway
func (h *Handlers) GetCauseway(c *gin.Context) {
	direction := c.Query("direction")
	if direction == "" {
		direction = "sg-to-my"
	}

	crossing, err := h.trafficService.GetCrossingInfo(c.Request.Context(), Causeway, direction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "failed_to_fetch_causeway",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, crossing)
}

// GetTuasSecondLink returns traffic info for the Tuas Second Link
func (h *Handlers) GetTuasSecondLink(c *gin.Context) {
	direction := c.Query("direction")
	if direction == "" {
		direction = "sg-to-my"
	}

	crossing, err := h.trafficService.GetCrossingInfo(c.Request.Context(), TuasSecondLink, direction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "failed_to_fetch_tuas",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, crossing)
}

// GetCausewayBothDirections returns traffic info for both directions on the Causeway
func (h *Handlers) GetCausewayBothDirections(c *gin.Context) {
	var crossings []CrossingInfo

	sgToMY, err := h.trafficService.GetCrossingInfo(c.Request.Context(), Causeway, "sg-to-my")
	if err == nil {
		crossings = append(crossings, *sgToMY)
	}

	myToSG, err := h.trafficService.GetCrossingInfo(c.Request.Context(), Causeway, "my-to-sg")
	if err == nil {
		crossings = append(crossings, *myToSG)
	}

	if len(crossings) == 0 {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "failed_to_fetch_causeway",
			Message: "unable to retrieve traffic information",
		})
		return
	}

	c.JSON(http.StatusOK, CrossingsResponse{
		Crossings: crossings,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// GetTuasBothDirections returns traffic info for both directions on the Tuas Second Link
func (h *Handlers) GetTuasBothDirections(c *gin.Context) {
	var crossings []CrossingInfo

	sgToMY, err := h.trafficService.GetCrossingInfo(c.Request.Context(), TuasSecondLink, "sg-to-my")
	if err == nil {
		crossings = append(crossings, *sgToMY)
	}

	myToSG, err := h.trafficService.GetCrossingInfo(c.Request.Context(), TuasSecondLink, "my-to-sg")
	if err == nil {
		crossings = append(crossings, *myToSG)
	}

	if len(crossings) == 0 {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "failed_to_fetch_tuas",
			Message: "unable to retrieve traffic information",
		})
		return
	}

	c.JSON(http.StatusOK, CrossingsResponse{
		Crossings: crossings,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}
