package main

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) notificationHandler(ctx *gin.Context) {
	orderID := ctx.Query("orderId")
	if orderID == "" {
		ctx.String(http.StatusBadRequest, "invalid orderId")
		return
	}

	_, err := h.orders.GetOrderByID(orderID)
	if err != nil {
		ctx.String(http.StatusNotFound, "order not found")
		return
	}

	key := "order:" + orderID
	client := make(chan string, 10)
	h.notificationManager.AddClient(key, client)

	defer func() {
		h.notificationManager.RemoveClient(key, client)
		slog.Info("Customer client disconnected", "orderId", orderID)
	}()

	h.streamSSE(ctx, client)
}

func (h *Handler) adminNotificationHandler(ctx *gin.Context) {
	key := "admin:new_orders"
	client := make(chan string, 10)
	h.notificationManager.AddClient(key, client)

	defer func() {
		h.notificationManager.RemoveClient(key, client)
		slog.Info("Admin client disconnected")
	}()

	h.streamSSE(ctx, client)
}

func (h *Handler) streamSSE(ctx *gin.Context, client chan string) {
	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("Connection", "keep-alive")

	ctx.Stream(func(w io.Writer) bool {
		if msg, ok := <-client; ok {
			ctx.SSEvent("message", msg)
			return true
		}

		return false
	})
}
