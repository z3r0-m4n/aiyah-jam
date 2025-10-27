package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"api/internal/api"
	"api/internal/domain"
	"api/internal/service"
)

// CrossingHandler handles HTTP requests for border crossing information
type CrossingHandler struct {
	trafficService service.TrafficService
}

// NewCrossingHandler creates a new crossing handler
func NewCrossingHandler(trafficService service.TrafficService) *CrossingHandler {
	return &CrossingHandler{
		trafficService: trafficService,
	}
}

// GetAllCrossings returns traffic info for all border crossings
// @Summary      Get all border crossings
// @Description  Get traffic information for all Singapore-Malaysia border crossings
// @Tags         crossings
// @Produce      json
// @Success      200  {object}  api.CrossingsResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /crossings [get]
func (h *CrossingHandler) GetAllCrossings(c *gin.Context) {
	crossings, err := h.trafficService.GetAllCrossingsInfo(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed_to_fetch_crossings",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, api.CrossingsResponse{
		Crossings: api.FromDomainSlice(crossings),
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// GetCauseway returns traffic info for the Johor-Singapore Causeway
// @Summary      Get Causeway traffic
// @Description  Get traffic information for the Johor-Singapore Causeway in a specific direction
// @Tags         crossings
// @Produce      json
// @Param        direction  query     string  false  "Direction (sg-to-my or my-to-sg)"  default(sg-to-my)
// @Success      200        {object}  api.CrossingInfoResponse
// @Failure      500        {object}  api.ErrorResponse
// @Router       /crossings/causeway [get]
func (h *CrossingHandler) GetCauseway(c *gin.Context) {
	direction := parseDirection(c.Query("direction"))

	crossing, err := h.trafficService.GetCrossingInfo(c.Request.Context(), domain.Causeway, direction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed_to_fetch_causeway",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, api.FromDomain(*crossing))
}

// GetTuasSecondLink returns traffic info for the Tuas Second Link
// @Summary      Get Tuas Second Link traffic
// @Description  Get traffic information for the Tuas Second Link in a specific direction
// @Tags         crossings
// @Produce      json
// @Param        direction  query     string  false  "Direction (sg-to-my or my-to-sg)"  default(sg-to-my)
// @Success      200        {object}  api.CrossingInfoResponse
// @Failure      500        {object}  api.ErrorResponse
// @Router       /crossings/tuas [get]
func (h *CrossingHandler) GetTuasSecondLink(c *gin.Context) {
	direction := parseDirection(c.Query("direction"))

	crossing, err := h.trafficService.GetCrossingInfo(c.Request.Context(), domain.TuasSecondLink, direction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   "failed_to_fetch_tuas",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, api.FromDomain(*crossing))
}

// GetCausewayBothDirections returns traffic info for both directions on the Causeway
// @Summary      Get Causeway traffic for both directions
// @Description  Get traffic information for both directions (SG to MY and MY to SG) on the Johor-Singapore Causeway
// @Tags         crossings
// @Produce      json
// @Success      200  {object}  api.CrossingsResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /crossings/causeway/both [get]
func (h *CrossingHandler) GetCausewayBothDirections(c *gin.Context) {
	h.getBothDirections(c, domain.Causeway, "failed_to_fetch_causeway")
}

// GetTuasBothDirections returns traffic info for both directions on the Tuas Second Link
// @Summary      Get Tuas Second Link traffic for both directions
// @Description  Get traffic information for both directions (SG to MY and MY to SG) on the Tuas Second Link
// @Tags         crossings
// @Produce      json
// @Success      200  {object}  api.CrossingsResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /crossings/tuas/both [get]
func (h *CrossingHandler) GetTuasBothDirections(c *gin.Context) {
	h.getBothDirections(c, domain.TuasSecondLink, "failed_to_fetch_tuas")
}

// getBothDirections is a helper method to fetch traffic for both directions
func (h *CrossingHandler) getBothDirections(c *gin.Context, crossing domain.BorderCrossing, errorCode string) {
	var crossings []domain.CrossingInfo

	sgToMY, err := h.trafficService.GetCrossingInfo(c.Request.Context(), crossing, domain.DirectionSGToMY)
	if err == nil {
		crossings = append(crossings, *sgToMY)
	}

	myToSG, err := h.trafficService.GetCrossingInfo(c.Request.Context(), crossing, domain.DirectionMYToSG)
	if err == nil {
		crossings = append(crossings, *myToSG)
	}

	if len(crossings) == 0 {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error:   errorCode,
			Message: "unable to retrieve traffic information",
		})
		return
	}

	c.JSON(http.StatusOK, api.CrossingsResponse{
		Crossings: api.FromDomainSlice(crossings),
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

// parseDirection converts a string to domain.Direction with default value
func parseDirection(dirStr string) domain.Direction {
	switch dirStr {
	case string(domain.DirectionMYToSG):
		return domain.DirectionMYToSG
	default:
		return domain.DirectionSGToMY
	}
}
