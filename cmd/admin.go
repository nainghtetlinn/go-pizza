package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginData struct {
	Error string
}

type AdminDashboardData struct {
	Username string
}

func (h *Handler) HandleLoginGet(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "login.tmpl", LoginData{})
}

func (h *Handler) HandleLoginPost(ctx *gin.Context) {
	var form struct {
		Username string `form:"username" binding:"required,min=3,max=50"`
		Password string `form:"password" binding:"required,min=5"`
	}

	if err := ctx.ShouldBind(&form); err != nil {
		ctx.HTML(http.StatusOK, "login.tmpl", LoginData{Error: "Invalid input " + err.Error()})
		return
	}

	user, err := h.users.AuthenticateUser(form.Username, form.Password)
	if err != nil {
		ctx.HTML(http.StatusOK, "login.tmpl", LoginData{Error: "Invalid credentials"})
		return
	}

	SetSessionValue(ctx, "userID", fmt.Sprintf("%v", user.ID))
	SetSessionValue(ctx, "username", user.Username)

	ctx.Redirect(http.StatusSeeOther, "/admin")
}

func (h *Handler) HandleLogout(ctx *gin.Context) {
	if err := ClearSession(ctx); err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}

	ctx.Redirect(http.StatusSeeOther, "/login")
}

func (h *Handler) ServeAdminDashboard(ctx *gin.Context) {
	username := GetSessionString(ctx, "username")

	ctx.HTML(http.StatusOK, "admin.tmpl", AdminDashboardData{
		Username: username,
	})
}
