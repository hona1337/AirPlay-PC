package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	starting = iota
	ready
	connected
	audio
	mirroring
	streaming
	stopping
	stopped
	failed
)

const diagnosticLines = 18

type receiver struct {
	name, pin, fps string
	quality        videoQuality
	cmd            *exec.Cmd
	control        io.WriteCloser
	done           chan struct{}

	mu                  sync.Mutex
	state               int
	log                 []string
	line                []byte
	detail              string
	inputFPS, outputFPS fpsReading
}

type fpsReading struct {
	value string
	at    time.Time
}

type videoQuality struct {
	label, resolution string
	hevc              bool
}

const defaultQuality = 1

var airplayQuality = [...]videoQuality{
	{"720p", "1280x720", false},
	{"1080p", "1920x1080", false},
	{"1440p", "2560x1440", true},
	{"4K", "3840x2160", true},
}

func startReceiver(name, fps string, quality videoQuality) (*receiver, error) {
	if len(name) < 1 || len(name) > 32 || strings.HasPrefix(name, "-") {
		return nil, errors.New(tr("length"))
	}
	for i, char := range name {
		alphanumeric := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9'
		if !alphanumeric && (i == 0 || !strings.ContainsRune(" -_", char)) {
			return nil, errors.New(tr("allowed"))
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}

	runtimeDir := filepath.Join(filepath.Dir(executable), "runtime")
	bin := filepath.Join(runtimeDir, "bin")
	engine := filepath.Join(bin, "uxplay.exe")
	if _, err := os.Stat(engine); err != nil {
		return nil, errors.New(tr("runtime"))
	}
	random, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return nil, err
	}
	pin := fmt.Sprintf("%04d", 1000+random.Int64())

	args := []string{"-rc", "receiver.conf", "-n", name, "-nh",
		"-pin", pin, "-s", quality.resolution + "@" + fps, "-fps", fps, "-avdec",
		"-vsync", "no", "-al", "0",
		// Drop stale decoded frames if presentation falls behind.
		"-vc", "queue max-size-buffers=1 max-size-bytes=0 max-size-time=0 leaky=downstream ! videoflip video-direction=auto ! videoconvert",
		"-vs", "d3d11videosink", "-as", "wasapisink"}
	if quality.hevc {
		args = append(args, "-h265")
	}
	cmd := exec.Command(engine, args...)
	cmd.Dir = bin
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	cmd.Env = append(os.Environ(),
		"AIRPLAY_PC_CONTROL=1",
		"GST_PLUGIN_SYSTEM_PATH_1_0="+filepath.Join(runtimeDir, "plugins"),
		"GST_PLUGIN_PATH_1_0=", "GST_PLUGIN_PATH=",
		"GST_PLUGIN_SCANNER_1_0="+filepath.Join(bin, "gst-plugin-scanner.exe"),
		"GST_DEBUG_NO_COLOR=1",
		"PATH="+bin+";"+os.Getenv("PATH"),
	)
	if cache, err := os.UserCacheDir(); err == nil {
		cache = filepath.Join(cache, "AirPlay-PC")
		if os.MkdirAll(cache, 0700) == nil {
			cmd.Env = append(cmd.Env, "GST_REGISTRY="+filepath.Join(cache, "registry-x64-hevc.bin"))
		}
	}

	control, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	r := &receiver{name: name, pin: pin, fps: fps, quality: quality, cmd: cmd, control: control,
		done: make(chan struct{}), state: starting}
	cmd.Stdout, cmd.Stderr = r, r
	if err := cmd.Start(); err != nil {
		control.Close()
		return nil, fmt.Errorf("%s %w", tr("engine"), err)
	}
	go r.wait()
	return r, nil
}

func (r *receiver) wait() {
	err := r.cmd.Wait()
	r.mu.Lock()
	if len(r.line) != 0 {
		r.record(string(r.line))
		r.line = nil
	}
	if r.state == stopping {
		r.state = stopped
	} else {
		r.state = failed
		if err != nil {
			r.detail = err.Error()
		}
	}
	r.mu.Unlock()
	close(r.done)
}

// Write collects complete lines. A bounded line buffer also handles progress output without newlines.
func (r *receiver) Write(b []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, char := range b {
		if char == '\n' || char == '\r' {
			r.record(string(r.line))
			r.line = r.line[:0]
		} else if len(r.line) < 800 {
			r.line = append(r.line, char)
		}
	}
	return len(b), nil
}

func (r *receiver) record(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	if value, ok := strings.CutPrefix(line, "AIRPLAY_PC_FPS_INPUT "); ok {
		r.inputFPS = fpsReading{value, time.Now()}
		return
	}
	if value, ok := strings.CutPrefix(line, "AIRPLAY_PC_FPS_OUTPUT "); ok {
		r.outputFPS = fpsReading{value, time.Now()}
		return
	}
	if line == "AirPlay: POST /feedback" {
		if r.state == ready {
			r.state = connected
		}
		return
	}
	if r.state != stopping {
		switch {
		case line == "AIRPLAY_PC_READY":
			r.state = ready
		case strings.Contains(line, "raop_rtp starting audio") && r.state < mirroring:
			r.state = audio
		case strings.Contains(line, "raop_rtp_mirror starting mirroring") && r.state < streaming:
			r.state = mirroring
		case strings.Contains(line, "Begin streaming to GStreamer video pipeline"):
			r.state = streaming
		case line == "AIRPLAY_PC_DISCONNECTED", strings.Contains(line, "lost connection with client"):
			r.state = ready
			r.inputFPS, r.outputFPS = fpsReading{}, fpsReading{}
		}
	}
	if len(r.log) == diagnosticLines {
		copy(r.log, r.log[1:])
		r.log[len(r.log)-1] = line
	} else {
		r.log = append(r.log, line)
	}
}

func (r *receiver) stop() {
	r.mu.Lock()
	if r.state == stopping || r.state == stopped || r.state == failed {
		r.mu.Unlock()
		return
	}
	r.state = stopping
	r.mu.Unlock()
	r.control.Close()
	go func() {
		timeout := time.NewTimer(6 * time.Second)
		defer timeout.Stop()
		select {
		case <-r.done:
		case <-timeout.C:
			r.cmd.Process.Kill()
		}
	}()
}

func (r *receiver) stateNow() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state
}

func (r *receiver) diagnostic() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	lines := []string{"AirPlay \u00b7 " + r.quality.resolution + " \u00b7 " + r.fps + " FPS"}
	if r.state == streaming {
		for _, fps := range []struct {
			label   string
			reading fpsReading
		}{{tr("input"), r.inputFPS}, {tr("output"), r.outputFPS}} {
			value := tr("stale")
			if time.Since(fps.reading.at) < 3*time.Second {
				value = fps.reading.value + " FPS"
			}
			lines = append(lines, fps.label+": "+value)
		}
	}
	lines = append(lines, r.log...)
	if r.detail != "" {
		lines = append(lines, r.detail)
	}
	return strings.Join(lines, "\r\n")
}
