package message

import "github.com/anCreny/vln-core/internal/tui/ui/entity"

// возвращает экран agents для перехода к экрану кадров
type ChangeScreenWithParams struct {
	NextScreen entity.ScreenLabel
	Params     []any
}

type FrameDirection string

const FrameDirectionIncome FrameDirection = "Income ↓"
const FrameDirectionOutcome FrameDirection = "Outcome ↑"

type NewFrame struct {
	Source      string
	Destination string
	Protocol    string
	Length      uint32
	Info        string
}

type SetDirection struct {
	Direction FrameDirection
}
