package match

import (
	"context"
	"time"

	"github.com/delta/arcadia-backend-v2/server/dto"
	"github.com/delta/arcadia-backend-v2/server/engine"
)

func startPvPRuntime(ctx context.Context, m *dto.Match) {

	in := make(chan engine.ServerInput, 64)
	out := make(chan []byte, 64)

	go func() {
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.Mu.Lock()
				ios := make(map[uint]dto.MatchIO, len(m.IO))
				for pid, io := range m.IO {
					ios[pid] = io
				}
				m.Mu.Unlock()

				for pid, io := range ios {
					select {
					case msg := <-io.Input:
						in <- engine.ServerInput{
							PlayerID: pid,
							Payload:  msg,
						}
					default:
					}
				}
			}
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-out:
				m.Mu.Lock()
				outs := make([]chan<- []byte, 0, len(m.IO))
				for _, io := range m.IO {
					outs = append(outs, io.Output)
				}
				m.Mu.Unlock()

				for _, ch := range outs {
					select {
					case ch <- msg:
					default:
					}
				}
			}
		}
	}()

	go engine.TCGEnginePvP(ctx, Manager, m, in, out)
}
