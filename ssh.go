package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed remote.sh
var remoteCommand string

const (
	sshTimeout    = 9 * time.Second
	maxStdoutSize = 1 << 20 // 1 MiB
	maxStderrSize = 16 << 10
)

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	remaining := b.limit - b.buf.Len()
	if remaining <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > remaining {
		b.buf.Write(p[:remaining])
		b.truncated = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

func fetchGPUs(ctx context.Context, rawHost string) ([]gpu, error) {
	host, ok := normalizedHost(rawHost)
	if !ok {
		return nil, errors.New("SSH 主机别名无效")
	}
	ctx, cancel := context.WithTimeout(ctx, sshTimeout)
	defer cancel()

	// Disable PTY allocation (-T) and stream the POSIX script via stdin to /bin/sh -s
	// so hosts with non-POSIX login shells (fish, tcsh, csh) still execute cleanly.
	cmd := exec.CommandContext(
		ctx,
		"/usr/bin/ssh",
		"-T",
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=6",
		"-o", "ConnectionAttempts=1",
		"-o", "ServerAliveInterval=5",
		"-o", "ServerAliveCountMax=1",
		"-o", "ClearAllForwardings=yes",
		"--", host, "/bin/sh -s",
	)
	cmd.Stdin = strings.NewReader(remoteCommand)
	cmd.WaitDelay = 500 * time.Millisecond

	stdout := &limitedBuffer{limit: maxStdoutSize}
	stderr := &limitedBuffer{limit: maxStderrSize}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, errors.New("连接超时")
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			raw := strings.TrimSpace(stderr.buf.String())
			if raw != "" {
				var clean []string
				for line := range strings.SplitSeq(raw, "\n") {
					line = strings.TrimSpace(line)
					if line != "" {
						clean = append(clean, line)
						if len(clean) == 2 {
							break
						}
					}
				}
				if len(clean) > 0 {
					return nil, errors.New(strings.Join(clean, " "))
				}
			}
			return nil, errors.New("SSH 或 nvidia-smi 执行失败")
		}
		return nil, err
	}
	if stdout.truncated {
		return nil, errors.New("服务器返回数据超出限制")
	}
	outBytes := stdout.buf.Bytes()
	if !utf8.Valid(outBytes) {
		return nil, errors.New("服务器返回了无效文本")
	}
	return parseGPUs(string(outBytes))
}
