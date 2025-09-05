package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-demo/internal/model"
	"github.com/gin-demo/internal/user"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserAPI 用户API处理
type UserAPI struct {
	userService *user.Service
}

// NewUserAPI 创建用户API实例
func NewUserAPI(db *gorm.DB) *UserAPI {
	return &UserAPI{
		userService: user.NewService(db),
	}
}

// Create 创建用户
// @Summary      创建用户
// @Description  创建新用户
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        user  body      model.User  true  "用户信息"
// @Success      200   {object}  model.User
// @Failure      400   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /user [post]
func (api *UserAPI) Create(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := api.userService.Create(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GetByID 根据ID获取用户
// @Summary      获取用户
// @Description  根据ID获取用户信息
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "用户ID"
// @Success      200  {object}  model.User
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /user/{id} [get]
func (api *UserAPI) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := api.userService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GetAll 获取所有用户
// @Summary      获取所有用户
// @Description  获取用户列表
// @Tags         用户
// @Accept       json
// @Produce      json
// @Success      200  {array}   model.User
// @Failure      500  {object}  map[string]string
// @Router       /users [get]
func (api *UserAPI) GetAll(c *gin.Context) {
	users, err := api.userService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetUserGifts 获取用户关联的礼品
// @Summary      获取用户礼品
// @Description  获取指定用户关联的所有礼品
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "用户ID"
// @Success      200  {array}   model.Gift
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /user/{id}/gifts [get]
func (api *UserAPI) GetUserGifts(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	gifts, err := api.userService.GetUserGifts(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gifts)
}