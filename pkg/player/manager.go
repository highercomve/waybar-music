package player

import (
	mpris2 "github.com/highercomve/waybar-music/pkg/mpris2client"
)

type Manager struct {
	Mpris2 *mpris2.Mpris2
}

func NewManager(mpris2 *mpris2.Mpris2) *Manager {
	return &Manager{Mpris2: mpris2}
}

func (pl *Manager) JSON(opts *JSONOptions) string {
	if len(pl.Mpris2.List) != 0 {
		return JSON(&Player{pl.Mpris2.List[pl.Mpris2.Current], false}, opts)
	}
	return "{}"
}

func (pl *Manager) Next() {
	if len(pl.Mpris2.List) > 0 {
		pl.Mpris2.List[pl.Mpris2.Current].Next()
	}
}

func (pl *Manager) Prev() {
	if len(pl.Mpris2.List) > 0 {
		pl.Mpris2.List[pl.Mpris2.Current].Previous()
	}
}

func (pl *Manager) Toggle() {
	if len(pl.Mpris2.List) > 0 {
		pl.Mpris2.List[pl.Mpris2.Current].Toggle()
	}
}
