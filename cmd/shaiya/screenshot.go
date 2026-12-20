package main

import (
	"github.com/Spelunkern/Shaiya-GX/internal/clientfolder"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
)

// Allow one PNG writer at a time to bound screenshot memory.
type gameScreenshots struct {
	writing <-chan screenshotResult
}

type screenshotResult struct {
	path string
	err  error
}

func (r screenshotResult) report(a *app.App) {
	if r.err != nil {
		log.Printf("Screenshot: %v", r.err)
		if a != nil {
			a.ReportScreenshot("")
		}
	} else {
		log.Printf("Screenshot saved to %s", r.path)
		if a != nil {
			a.ReportScreenshot(filepath.Base(r.path))
		}
	}
}

func (s *gameScreenshots) poll(a *app.App) {
	if s.writing != nil {
		select {
		case result := <-s.writing:
			s.writing = nil
			result.report(a)
		default:
			return
		}
	}
}

func (s *gameScreenshots) write(frame image.Image, at time.Time) {
	result := make(chan screenshotResult, 1)
	s.writing = result
	go func() {
		path, err := saveGameScreenshot(frame, at)
		result <- screenshotResult{path: path, err: err}
	}()
}

func (s *gameScreenshots) close() {
	if s.writing != nil {
		(<-s.writing).report(nil)
		s.writing = nil
	}

}

func saveGameScreenshot(frame image.Image, capturedAt time.Time) (string, error) {
	folder, err := clientfolder.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(folder, "screenshot")
	if err = os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, capturedAt.Format("2006-01-02_15-04-05")+"-*.png")
	if err != nil {
		return "", err
	}
	path := file.Name()
	err = png.Encode(file, frame)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}
