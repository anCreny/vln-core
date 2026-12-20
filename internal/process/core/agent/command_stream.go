package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/anCreny/vln-core/internal/pkg/id"
)

func (a *Agent) InitCommandStream(mtu int) <-chan Command {
	readCh := make(chan Command)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		defer close(readCh)

		for {
			var command Command
			if err := a.tcpDecoder.Decode(&command); err != nil {
				if errors.Is(err, io.EOF) {
					a.setCloseReason("разрыв TCP соединения")
					return
				}

				if errors.Is(err, net.ErrClosed) {
					a.setCloseReason("закрытие UDP соединения")
					return
				}

				continue
			}

			// запросы и ответы обрабатываем отдельно

			// если это запрос, направляем его в распределение запросов
			if command.Direction == CommandDirectionRequest {
				select {
				case readCh <- command:
				case <-a.done:
					return
				}

				continue
			}

			// если это ответ, отдадим его тому, кто запросил
			a.commandsMu.RLock()
			typedGets := a.commandGets[command.Type]
			get, ok := typedGets[command.ID]
			if !ok {
				fmt.Printf("WARN: пришел ответ, который никто не ждет: %s\n", command.Type)
				a.commandsMu.RUnlock()
				continue
			}
			select {
			case get <- command.Payload:
			default:
			}

			a.commandsMu.RUnlock()

		}
	}()

	a.tcpWriteChan = make(chan Command, StreamBufferCapacity)

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		for {
			select {
			case command, ok := <-a.tcpWriteChan:
				if !ok {
					return
				}

				if err := a.tcpEncoder.Encode(command); err != nil {
					if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
						return
					}

					continue
				}

			case <-a.done:
				return
			}
		}
	}()

	a.tcpStreamUp.Store(true)
	return readCh
}

// отправляет команду агенту по TСP
func (a *Agent) sendCommand(command Command) error {
	if !a.tcpStreamUp.Load() {
		return CommandErrStreamDown
	}

	select {
	case <-a.done:
		return AgentErrStoped
	default:
	}

	select {
	case a.tcpWriteChan <- command:
	default:
		return CommandErrStreamBusy
	}

	return nil
}

// блокируется, пока не получит ответ
func (a *Agent) Ping(ctx context.Context) error {

	// создаем команду
	command := Command{
		ID:        id.GenerateID(),
		Direction: CommandDirectionRequest,
		Type:      CommandTypePing,
	}

	// отправляем команду
	if err := a.sendCommand(command); err != nil {
		return fmt.Errorf("ошибка отправки команды: %w", err)
	}

	// регистрируем получателя
	get := make(chan any, 1)

	a.commandsMu.Lock()
	gets, ok := a.commandGets[command.Type]
	if !ok {
		gets = make(map[string]chan any)
	}

	gets[command.ID] = get
	a.commandGets[command.Type] = gets
	a.commandsMu.Unlock()

	// ответ не требуется, тело пустое,
	// нужен сам факт ответа
	select {
	case <-a.done:
		return AgentErrStoped
	case <-get:
	case <-ctx.Done():
		return ctx.Err()
	}

	a.commandsMu.Lock()
	gets = a.commandGets[command.Type]
	delete(gets, command.ID)
	if len(gets) == 0 {
		delete(a.commandGets, command.Type)
	} else {
		a.commandGets[command.Type] = gets
	}
	a.commandsMu.Unlock()

	return nil
}
