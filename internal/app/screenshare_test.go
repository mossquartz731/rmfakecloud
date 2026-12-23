package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ddvk/rmfakecloud/internal/screenshare"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestInvalidSignallingDoesNotMutateRoom(t *testing.T) {
	app := &App{roomManager: screenshare.NewRoomManager()}
	room := app.roomManager.CreateRoom("user", "tablet")
	app.roomManager.AddBroadcast(room.RoomID, "tablet", []byte(`{"type":"offer"}`))
	for _, tc := range []struct {
		handler gin.HandlerFunc
		body    string
	}{
		{app.screenshareBroadcast, "null"},
		{app.screenshareBroadcast, `{"payload":null}`},
		{app.screenshareDirect, `{"targetClientId":"tablet","payload":null}`},
		{app.screenshareDirect, `{"payload":[]}`},
	} {
		response := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(response)
		c.Params = gin.Params{{Key: "roomId", Value: room.RoomID}}
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		tc.handler(c)
		require.Equal(t, http.StatusBadRequest, response.Code, tc.body)
		messages := app.roomManager.GetMessages(room.RoomID, 0)
		require.Len(t, messages, 1)
		require.JSONEq(t, `{"type":"offer"}`, string(messages[0].Payload))
	}
}
