package recorder

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type StartOptions struct {
	OutputPath  string
	FPS         int
	WithAudio   bool
	AudioDevice string // 플랫폼별 장치 이름(dshow/avfoundation/pulse 등)
	FFmpegPath  string // 빈 값이면 PATH에서 ffmpeg 검색
	Region      string // "full" 또는 "x=0,y=0,w=1280,h=720"
}

type Recorder struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	running bool
	onLog   func(string)
}

func New(onLog func(string)) *Recorder { return &Recorder{onLog: onLog} }

func (r *Recorder) IsRunning() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

func (r *Recorder) Start(o StartOptions) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.running {
		return errors.New("already recording")
	}
	if o.FPS <= 0 {
		o.FPS = 30
	}
	if o.FFmpegPath == "" {
		o.FFmpegPath = "ffmpeg"
	}
	if o.OutputPath == "" {
		return errors.New("empty output path")
	}
	if ext := strings.ToLower(filepath.Ext(o.OutputPath)); ext == "" {
		o.OutputPath += ".mp4"
	}

	args, err := buildArgs(o)
	if err != nil {
		return err
	}

	cmd := exec.Command(o.FFmpegPath, args...)
	stdin, _ := cmd.StdinPipe()
	r.stdin = stdin

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	go scanLines(stdout, r.log)
	go scanLines(stderr, r.log)

	if err := cmd.Start(); err != nil {
		return err
	}
	r.cmd = cmd
	r.running = true

	go func() {
		_ = cmd.Wait()
		r.mu.Lock()
		r.running = false
		r.mu.Unlock()
		r.log("ffmpeg: stopped")
	}()
	r.log("ffmpeg: started " + strings.Join(args, " "))
	return nil
}

func (r *Recorder) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running || r.cmd == nil {
		return errors.New("not recording")
	}
	_, _ = r.stdin.Write([]byte("q\n"))
	_ = r.stdin.Close()
	return nil
}

func (r *Recorder) Kill() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running || r.cmd == nil {
		return errors.New("not recording")
	}
	return r.cmd.Process.Kill()
}

func (r *Recorder) log(s string) {
	if r.onLog != nil {
		r.onLog(fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), s))
	}
}

func scanLines(rc io.Reader, fn func(string)) {
	sc := bufio.NewScanner(rc)
	for sc.Scan() {
		fn(sc.Text())
	}
}

// ---------- ffmpeg 인자 구성 ----------

func buildArgs(o StartOptions) ([]string, error) {
	inVid := []string{}
	inAud := []string{}
	vf := []string{}

	// region → crop 필터로 처리
	if crop := regionToCrop(o.Region); crop != "" {
		vf = append(vf, "-vf", crop)
	}

	switch runtime.GOOS {
	case "windows":
		// 전체 화면
		inVid = []string{"-f", "gdigrab", "-framerate", itoa(o.FPS), "-i", "desktop"}
		if o.WithAudio {
			dev := o.AudioDevice
			if dev == "" {
				// 설치되어 있으면 사용 가능: https://github.com/rdp/screen-capture-recorder-to-video-windows-free
				dev = "audio=virtual-audio-capturer"
			}
			inAud = []string{"-f", "dshow", "-i", dev}
		}
	case "darwin":
		// 주 모니터(환경에 따라 "1:none"/"0:none")
		inVid = []string{"-f", "avfoundation", "-framerate", itoa(o.FPS), "-i", "1:none"}
		if o.WithAudio && o.AudioDevice != "" {
			// 별도 오디오 입력
			inAud = []string{"-f", "avfoundation", "-i", o.AudioDevice}
		}
	default: // linux
		display := os.Getenv("DISPLAY")
		if display == "" {
			display = ":0.0"
		}
		inVid = []string{"-f", "x11grab", "-framerate", itoa(o.FPS), "-i", display}
		if o.WithAudio && o.AudioDevice != "" {
			inAud = []string{"-f", "pulse", "-i", o.AudioDevice}
		}
	}

	args := []string{"-y"}
	args = append(args, inVid...)
	if len(inAud) > 0 {
		args = append(args, inAud...)
	}
	if len(vf) > 0 {
		args = append(args, vf...)
	}
	// 인코딩: 기본 SW h264/aac
	args = append(args,
		"-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p",
	)
	if o.WithAudio {
		args = append(args, "-c:a", "aac", "-b:a", "192k")
	}
	args = append(args, o.OutputPath)
	return args, nil
}

func regionToCrop(region string) string {
	// "x=0,y=0,w=1280,h=720" → crop=w:h:x:y
	if region == "" || region == "full" {
		return ""
	}
	m := map[string]int{}
	for _, p := range strings.Split(region, ",") {
		kv := strings.Split(strings.TrimSpace(p), "=")
		if len(kv) != 2 {
			continue
		}
		n, _ := strconv.Atoi(kv[1])
		m[kv[0]] = n
	}
	if m["w"] > 0 && m["h"] > 0 {
		return fmt.Sprintf("crop=%d:%d:%d:%d", m["w"], m["h"], m["x"], m["y"])
	}
	return ""
}

func itoa(i int) string { return strconv.Itoa(i) }
