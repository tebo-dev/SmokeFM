package audio

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/effects"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/vorbis"
	"github.com/gopxl/beep/wav"
)

// Helpers

var ErrUnsupportedFormat = errors.New("unsupported audio format")

func openFile(path string) (string, *os.File, error) {

	allowedFormats := []string{".mp3", ".wav", ".flac", ".ogg"}
	ext := strings.ToLower(filepath.Ext(path))

	if slices.Contains(allowedFormats, ext) {

		file, err := os.Open(path)
		if err != nil {
			return "", nil, fmt.Errorf("open audio file %q: %w", path, err)
		}

		return ext, file, nil
	}

	return "", nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, ext)
}

func decodeFile(ext string, file *os.File) (beep.StreamSeekCloser, beep.Format, error) {

	switch ext {
	case ".mp3":
		return mp3.Decode(file)
	case ".wav":
		return wav.Decode(file)
	case ".flac":
		return flac.Decode(file)
	case ".ogg":
		return vorbis.Decode(file)
	}
	return nil, beep.Format{}, fmt.Errorf("%w: %s", ErrUnsupportedFormat, ext)
}

// Config player components

func configureSong(streamer beep.StreamSeekCloser, format beep.Format) *Playback {

	resampled := beep.Resample(4, format.SampleRate, targetSampleRate, streamer)

	ctrl := &beep.Ctrl{
		Streamer: resampled,
		Paused:   false,
	}

	volume := &effects.Volume{
		Streamer: ctrl,
		Base:     2,
		Volume:   0,
		Silent:   false,
	}

	return &Playback{
		ctrl:   ctrl,
		volume: volume,
		source: streamer,
	}
}

// Set constant sample rate for the speaker

const targetSampleRate = beep.SampleRate(44100)

func InitSpeaker(sample beep.SampleRate, buffer int) error {
	err := speaker.Init(targetSampleRate, targetSampleRate.N(time.Second/10))
	if err != nil {
		return fmt.Errorf("initialize audio speaker: %w", err)
	}
	return nil
}

// Main

func GetSong(song_path string) (*Playback, error) {

	ext, file, err := openFile(song_path)
	if err != nil {
		return nil, err
	}

	closeFile := true

	defer func() {
		if closeFile {
			_ = file.Close()
		}
	}()

	streamer, format, err := decodeFile(ext, file)
	if err != nil {
		return nil, fmt.Errorf("decode audio file %q: %w", song_path, err)
	}

	closeFile = false

	return configureSong(streamer, format), nil
}
