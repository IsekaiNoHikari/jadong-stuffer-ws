package main

import (
	"context"
	"jadong-stuffer/internal/recorder"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
	rec *recorder.Recorder
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.rec = recorder.New(func(line string) {
		runtime.EventsEmit(ctx, "recorder:log", line)
	})
}

func (a *App) IsRecording() bool {
	return a.rec.IsRunning()
}

func (a *App) StartRecording(opts recorder.StartOptions) error {
	// OutputPath 미지정이면 저장 다이얼로그
	if opts.OutputPath == "" {
		p, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           "녹화 파일 저장",
			DefaultFilename: "capture.mp4",
			Filters: []runtime.FileFilter{
				{DisplayName: "MP4", Pattern: "*.mp4"},
				{DisplayName: "MKV", Pattern: "*.mkv"},
			},
		})
		if err != nil {
			return err
		}
		opts.OutputPath = p
	}
	return a.rec.Start(opts)
}

func (a *App) StopRecording() error {
	return a.rec.Stop()
}

func (a *App) KillRecording() error {
	return a.rec.Kill()
}
