package ws

import (
	"bytes"
	"context"
	"time"

	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gorilla/websocket"
)

const (
	writeWait = 10 * time.Second

	pongWait = 60 * time.Second

	pingPeriod = (pongWait * 9) / 10

	maxMessageSize = 10 * 1024
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

func ReadRoutine(ctx context.Context, conn *websocket.Conn, dataProcess chan []byte) {
	log := utils.GetFunctionLogger("ReadRoutine")
	defer func() {
		close(dataProcess)
		log.Debug("ReadRoutine exited")
	}()
	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error { conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		select {
		case <-ctx.Done():
			return
		default:
			_, data, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNoStatusReceived) {
					log.Errorf("error reading message: %v", err)
				}
				return
			}
			data = bytes.TrimSpace(bytes.Replace(data, newline, space, -1))
			dataProcess <- (data)
		}
	}
}

func WriteRoutine(ctx context.Context, conn *websocket.Conn, processedData <-chan []byte) {
	log := utils.GetFunctionLogger("WriteRoutine")
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		log.Debug("WriteRoutine exited")
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-processedData:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := conn.NextWriter(websocket.TextMessage)
			if err != nil {
				log.Errorf("next writer error: %v", err)
				return
			}
			w.Write(message)

			n := len(processedData)
			for i := 0; i < n; i++ {
				w.Write(newline)
				w.Write(<-processedData)
			}

			if err := w.Close(); err != nil {
				log.Errorf("writer close error: %v", err)
				return
			}
		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Errorf("ping error: %v", err)
				return
			}
		}
	}
}
