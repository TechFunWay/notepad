package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"notepad/auth"
	"notepad/logger"
	"notepad/model"
	"notepad/session"
)

type registerRequest struct {
	Username          string                        `json:"username" binding:"required,min=3,max=50"`
	Password          string                        `json:"password" binding:"required,min=6"`
	SecurityQuestions []model.SecurityQuestionInput `json:"security_questions"`
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

type updateSecurityQuestionRequest struct {
	SecurityQuestions []model.SecurityQuestionInput `json:"security_questions"`
}

type forgotPasswordRequest struct {
	Username        string   `json:"username" binding:"required"`
	SecurityAnswers []string `json:"security_answers"`
	SecurityAnswer  string   `json:"security_answer"`
	NewPassword     string   `json:"new_password" binding:"required,min=6"`
}

func GetSetupStatus(c *gin.Context) {
	count, err := model.CountUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户状态失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"needs_setup": count == 0})
}

func Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	count, _ := model.CountUsers()

	if count > 0 {
		publicCfg, _ := model.GetPublicConfigs()
		if publicCfg["allow_register"] != "true" {
			c.JSON(http.StatusForbidden, gin.H{"error": "管理员已关闭注册"})
			return
		}
	}

	role := "user"
	if count == 0 {
		role = "admin"
	}

	normalizedQuestions, err := model.NormalizeSecurityQuestions(req.SecurityQuestions)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := model.CreateUserWithQuestions(req.Username, req.Password, normalizedQuestions, role)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
		return
	}

	logger.Audit("User registered: %s (role: %s)", req.Username, role)
	token, _ := auth.GenerateToken(user.ID, user.Username, user.Role)
	// 网关域上 Authorization 送不进应用，注册后的会话改由 HttpOnly cookie 承载。
	session.Set(c, token, auth.TokenValiditySeconds())
	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user":  user,
	})
}

func Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}

	user, err := model.AuthenticateUser(req.Username, req.Password)
	if err != nil {
		logger.Audit("Login failed: %s from %s", req.Username, c.ClientIP())
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	logger.Audit("Login success: %s from %s", req.Username, c.ClientIP())
	token, _ := auth.GenerateToken(user.ID, user.Username, user.Role)
	// 网关域上 Authorization 送不进应用，账密登录换来的 JWT 改由 HttpOnly cookie
	// 承载（Path=网关前缀），后续请求据此维持会话，无需绑定飞牛 NAS 账号。
	session.Set(c, token, auth.TokenValiditySeconds())
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

func Logout(c *gin.Context) {
	// 网关域上退出必须清掉应用会话 cookie，否则会被网关身份重新认回来。
	session.Clear(c)
	c.JSON(http.StatusOK, gin.H{"message": "已登出"})
}

func GetSecurityQuestion(c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供用户名"})
		return
	}

	user, err := model.GetUserByUsername(username)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	questions, err := model.GetSecurityQuestions(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取安全问题失败"})
		return
	}
	names := make([]string, 0, len(questions))
	for _, question := range questions {
		names = append(names, question.Question)
	}
	payload := gin.H{
		"security_questions": names,
		"security_question":  "",
	}
	if len(names) > 0 {
		payload["security_question"] = names[0]
	}
	c.JSON(http.StatusOK, payload)
}

type verifyAnswerRequest struct {
	Username        string   `json:"username" binding:"required"`
	SecurityAnswers []string `json:"security_answers"`
	SecurityAnswer  string   `json:"security_answer"`
}

func requestedSecurityAnswers(answers []string, legacyAnswer string) []string {
	if len(answers) > 0 {
		return answers
	}
	if legacyAnswer != "" {
		return []string{legacyAnswer}
	}
	return nil
}

func verifySecurityAnswers(username string, answers []string) (bool, string) {
	user, err := model.GetUserByUsername(username)
	if err != nil {
		return false, "用户不存在"
	}
	valid, err := model.VerifySecurityAnswers(user.ID, answers)
	if err != nil {
		return false, err.Error()
	}
	if !valid {
		return false, "安全答案错误"
	}
	return true, ""
}

func VerifyAnswer(c *gin.Context) {
	var req verifyAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	valid, message := verifySecurityAnswers(req.Username, requestedSecurityAnswers(req.SecurityAnswers, req.SecurityAnswer))
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "验证成功"})
}

func ForgotPassword(c *gin.Context) {
	var req forgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 验证用户已设置的全部安全问题。
	valid, message := verifySecurityAnswers(req.Username, requestedSecurityAnswers(req.SecurityAnswers, req.SecurityAnswer))
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	if err := model.UpdatePasswordByUsername(req.Username, req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码重置失败"})
		return
	}

	logger.Audit("Password reset: %s from %s", req.Username, c.ClientIP())
	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

func ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID, _ := c.Get("userID")
	username, _ := c.Get("username")

	user, err := model.AuthenticateUser(username.(string), req.CurrentPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "当前密码错误"})
		return
	}

	if err := model.UpdatePassword(user.ID, req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码修改失败"})
		return
	}

	_ = userID // used for auth check
	logger.Audit("Password changed: %s", username)
	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功"})
}

func UpdateSecurityQuestion(c *gin.Context) {
	var req updateSecurityQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if _, err := model.NormalizeSecurityQuestions(req.SecurityQuestions); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	username, _ := c.Get("username")
	if err := model.ReplaceSecurityQuestions(userID.(int64), req.SecurityQuestions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "安全问题修改失败"})
		return
	}

	logger.Audit("Security questions updated: %s", username)
	c.JSON(http.StatusOK, gin.H{"message": "安全问题修改成功"})
}
