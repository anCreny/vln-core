package entity

import tea "charm.land/bubbletea/v2"

type Model interface {
	UpdateProgramModel(tea.Model)
	ProgramModel() tea.Model
	Flush()
}

type Process interface {
	Start(params ...any) error
	Stop()
}

type Screen struct {
	Label ScreenLabel
	Model
	Process
}
