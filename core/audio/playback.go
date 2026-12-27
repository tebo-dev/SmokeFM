package audio

import (
	"github.com/gopxl/beep"
	"github.com/gopxl/beep/effects"
	"github.com/gopxl/beep/speaker"
)

// Playback Class

type Playback struct {
	ctrl   *beep.Ctrl
	volume *effects.Volume
	source beep.StreamSeekCloser
}

func (playback *Playback) Streamer() beep.Streamer {
	return playback.volume
}

func (playback *Playback) TogglePause() {
	speaker.Lock()
	playback.ctrl.Paused = !playback.ctrl.Paused
	speaker.Unlock()
}

func (playback *Playback) IncreaseVolume() {
	speaker.Lock()
	playback.volume.Volume += 0.5
	speaker.Unlock()
}

func (playback *Playback) DecreaseVolume() {
	speaker.Lock()
	playback.volume.Volume -= 0.5
	speaker.Unlock()
}

func (playback *Playback) Close() error {
	return playback.source.Close()
}
