package core

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
)

type Command struct {
	ID        string           `json:"id"`
	Direction commandDirection `json:"direction"`
	Type      commandType      `json:"type"`
	Payload   any              `json:"payload"`
}

type commandDirection string

const (
	CommandDirectionRequest  = "request"
	CommandDirectionResponse = "response"
)

type commandType string

const CommandTypePing = "ping"

func (c *Core) StartProcessRequestCommands() {
	go func() {
		for {
			select {
			case <-c.done:
				return
			case command, ok := <-c.requestCommandsChan:
				if !ok {
					return
				}

				switch command.Type {
				case CommandTypePing:

					if err := c.responsePingRequest(command); err != nil {
						if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) {
							return
						}

						c.logger.Warn("произошла неизвестная ошибка ответа на ping", slog.Any("error", err))
					}

				default:
					c.logger.Warn("пришла неизвестная команда", slog.Any("type", command.Type))
				}
			}
		}
	}()
}

func (c *Core) responsePingRequest(command Command) error {
	responseCommand := Command{
		ID:        command.ID,
		Type:      command.Type,
		Direction: CommandDirectionResponse,
	}

	if err := c.tcpEncoder.Encode(responseCommand); err != nil {
		return fmt.Errorf("ошибка отправки ответа на ping: %w", err)
	}

	return nil
}
