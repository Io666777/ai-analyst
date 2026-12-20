package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
)

type pythonWorker struct {
	mu      sync.Mutex
	probeMu sync.Mutex
	process *exec.Cmd
	stdin   io.WriteCloser
	encoder *json.Encoder
	decoder *json.Decoder
}

func (worker *pythonWorker) start() error {
	python := os.Getenv("PYTHON_EXECUTABLE")
	if python == "" {
		python = "python"
		venvPython := filepath.Join("..", "backend", "venv", "bin", "python")
		if runtime.GOOS == "windows" {
			venvPython = filepath.Join("..", "backend", "venv", "Scripts", "python.exe")
		}
		if info, err := os.Stat(venvPython); err == nil && !info.IsDir() {
			python, err = filepath.Abs(venvPython)
			if err != nil {
				return err
			}
		}
	}
	process := exec.Command(python, "-X", "utf8", "-m", "app.worker")
	process.Dir = "../backend"
	process.Stderr = os.Stderr

	stdin, err := process.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := process.StdoutPipe()
	if err != nil {
		stdin.Close()
		return err
	}
	if err := process.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		return err
	}

	worker.process = process
	worker.stdin = stdin
	worker.encoder = json.NewEncoder(stdin)
	worker.decoder = json.NewDecoder(stdout)
	return nil
}

func (worker *pythonWorker) stop() {
	worker.stdin.Close()
	worker.process.Process.Kill()
	worker.process.Wait()
	worker.process = nil
}

func (worker *pythonWorker) call(command workerCommand) (workerReply, error) {
	// Одна команда за раз: ответы в общем stdout идут в порядке запросов.
	worker.mu.Lock()
	defer worker.mu.Unlock()

	if worker.process == nil {
		if err := worker.start(); err != nil {
			return workerReply{}, err
		}
	}
	if err := worker.encoder.Encode(command); err != nil {
		worker.stop()
		return workerReply{}, err
	}
	var reply workerReply
	if err := worker.decoder.Decode(&reply); err != nil {
		worker.stop()
		return workerReply{}, err
	}
	if reply.Error == "" && len(reply.Result) == 0 {
		worker.stop()
		return workerReply{}, errors.New("Python worker returned an empty reply")
	}
	return reply, nil
}
