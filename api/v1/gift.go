package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-demo/internal/gift"
	"github.com/gin-demo/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GiftAPI 礼品API处理
type GiftAPI struct {
	giftService *gift.Service
}

// NewGiftAPI 创建礼品API实例
func NewGiftAPI(db *gorm.DB) *GiftAPI {
	return &GiftAPI{
		giftService: gift.NewService(db),
	}
}

// Create 创建礼品
// @Summary      创建礼品
// @Description  创建新礼品
// @Tags         礼品
// @Accept       json
// @Produce      json
// @Param        gift  body      model.Gift  true  "礼品信息"
// @Success      200   {object}  model.Gift
// @Failure      400   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /gift [post]
func (api *GiftAPI) Create(c *gin.Context) {
	var gift model.Gift
	if err := c.ShouldBindJSON(&gift); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := api.giftService.Create(&gift); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gift)
}

// GetByID 根据ID获取礼品
// @Summary      获取礼品
// @Description  根据ID获取礼品信息
// @Tags         礼品
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "礼品ID"
// @Success      200  {object}  model.Gift
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /gift/{id} [get]
func (api *GiftAPI) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gift ID"})
		return
	}

	gift, err := api.giftService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gift not found"})
		return
	}

	c.JSON(http.StatusOK, gift)
}

// GetAll 获取所有礼品
// @Summary      获取所有礼品
// @Description  获取礼品列表
// @Tags         礼品
// @Accept       json
// @Produce      json
// @Success      200  {array}   model.Gift
// @Failure      500  {object}  map[string]string
// @Router       /gifts [get]
func (api *GiftAPI) GetAll(c *gin.Context) {
	gifts, err := api.giftService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gifts)
}

// GetGiftUsers 获取礼品关联的用户
// @Summary      获取礼品用户
// @Description  获取指定礼品关联的所有用户
// @Tags         礼品
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "礼品ID"
// @Success      200  {array}   model.User
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /gift/{id}/users [get]
func (api *GiftAPI) GetGiftUsers(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gift ID"})
		return
	}

	users, err := api.giftService.GetGiftUsers(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gift not found"})
		return
	}

	c.JSON(http.StatusOK, users)
}