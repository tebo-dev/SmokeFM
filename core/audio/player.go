package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/vorbis"
	"github.com/gopxl/beep/wav"
)

// Helpers

func openFile(path string) (string, *os.File, error) {

	file, err := os.Open(path)

	if err != nil {
		log.Fatal(err)
	}

	allowedFormats := []string{".mp3", ".wav", ".flac", ".ogg"}
	ext := filepath.Ext(path)

	if slices.Contains(allowedFormats, ext) {
		return strings.ToLower(ext), file, nil
	}

	return ext, nil, errors.New("Format is not supported.")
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
	return nil, beep.Format{}, nil
}

func playSong(streamer beep.StreamSeekCloser, format beep.Format) {

	defer streamer.Close()

	resampled := beep.Resample(4, format.SampleRate, targetSampleRate, streamer)

	done := make(chan bool)
	speaker.Play(beep.Seq(resampled, beep.Callback(func() {
		done <- true
	})))

	<-done
}

func stopIfError(err error) {
	if err != nil {
		panic(err)
	}
}

// Main

const targetSampleRate = beep.SampleRate(44100)

func main() {

	err := speaker.Init(targetSampleRate, targetSampleRate.N(time.Second/10))

	song_path := os.Args[1]

	ext, file, err := openFile(song_path)
	stopIfError(err)
	streamer, format, err := decodeFile(ext, file)
	stopIfError(err)

	playSong(streamer, format)
}
