package main

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type process struct {
	pid         int
	owner, name string
	memory      int
}

func (p process) displayName() string {
	trimmed := strings.TrimSpace(p.name)
	if trimmed == "" {
		return "unknown"
	}
	if strings.Contains(trimmed, "/") {
		base := path.Base(trimmed)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}
	return trimmed
}

type gpu struct {
	uuid                            string
	index, utilization, used, total int
	name                            string
	temperature, watts, limit       *float64
	processes                       []process
}

type activity int

const (
	free activity = iota
	reserved
	active
)

var activityNames = [...]string{"空闲", "已占用", "运行中"}

func (g gpu) activity() activity {
	if g.utilization >= 10 {
		return active
	}
	if len(g.processes) > 0 || g.used >= max(1024, g.total/20) {
		return reserved
	}
	return free
}

func (g gpu) shortName() string {
	name := strings.TrimSpace(g.name)
	name = strings.TrimPrefix(name, "NVIDIA ")
	name = strings.TrimPrefix(name, "GeForce ")
	name = strings.TrimSuffix(name, " Generation")
	name = strings.TrimSuffix(name, " PCIe")
	return strings.TrimSpace(name)
}

func (g gpu) compactMem() string {
	gib := float64(g.used) / 1024.0
	if gib >= 9.95 {
		return fmt.Sprintf("%.0fG", gib)
	}
	if gib >= 0.95 {
		return fmt.Sprintf("%.1fG", gib)
	}
	return fmt.Sprintf("%dM", g.used)
}

func (g gpu) memRatio() float32 {
	if g.total <= 0 {
		return 0
	}
	r := float32(g.used) / float32(g.total)
	return min(1, max(0, r))
}

func normalizedHost(raw string) (string, bool) {
	host := strings.TrimSpace(raw)
	if host == "" || host[0] == '-' || utf8.RuneCountInString(host) > 253 {
		return "", false
	}
	for _, r := range host {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) && !strings.ContainsRune("._-@", r) {
			return "", false
		}
	}
	return host, true
}

func metric(raw string) *float64 {
	raw = strings.TrimSpace(raw)
	end := strings.IndexFunc(raw, func(r rune) bool { return (r < '0' || r > '9') && r != '-' && r != '.' })
	if end >= 0 {
		raw = raw[:end]
	}
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil
	}
	return &n
}

func nvidiaDiagnosticError(raw string) error {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "gpu requires reset"):
		return errors.New("显卡异常（GPU requires reset），需重置驱动或重启服务器")
	case strings.Contains(lower, "gpu is lost"):
		return errors.New("显卡掉卡（GPU is lost），需重启服务器")
	case strings.Contains(lower, "insufficient permissions"):
		return errors.New("权限不足，无法读取完整 GPU 状态")
	case strings.Contains(lower, "unknown error"):
		return errors.New("NVIDIA 驱动返回 Unknown Error，请登录服务器检查 nvidia-smi")
	default:
		return nil
	}
}

func parseGPUs(output string) ([]gpu, error) {
	malformed := errors.New("服务器返回了无法识别的 nvidia-smi 数据")
	if _, after, hasMarker := strings.Cut(output, "__GPU_METRICS__"); hasMarker {
		output = after
	}
	cards, rows, complete := strings.Cut(output, "__GPU_PROCESSES__")
	if !complete {
		if diag := nvidiaDiagnosticError(output); diag != nil {
			return nil, diag
		}
		return nil, errors.New("服务器未返回完整的进程查询结果")
	}
	if diag := nvidiaDiagnosticError(cards); diag != nil {
		return nil, diag
	}
	byUUID := map[string][]process{}
	for line := range strings.SplitSeq(rows, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			return nil, malformed
		}
		pid, err := strconv.Atoi(strings.TrimSpace(fields[1]))
		mem := metric(fields[4])
		id := strings.TrimSpace(fields[0])
		if id == "" || err != nil {
			if diag := nvidiaDiagnosticError(rows); diag != nil {
				return nil, diag
			}
			return nil, malformed
		}
		memory := -1
		if mem != nil {
			memory = int(math.Round(*mem))
		}
		byUUID[id] = append(byUUID[id], process{
			pid: pid, owner: strings.TrimSpace(fields[2]), name: strings.TrimSpace(fields[3]), memory: memory,
		})
	}
	var result []gpu
	for line := range strings.SplitSeq(cards, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, ",")
		if len(fields) < 9 {
			return nil, malformed
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		index, err := strconv.Atoi(fields[0])
		util, used, total := metric(fields[3]), metric(fields[4]), metric(fields[5])
		if err != nil || util == nil || used == nil || total == nil {
			if err == nil && (strings.Contains(fields[3], "N/A") || strings.Contains(fields[3], "Not Supported")) {
				return nil, errors.New("GPU 利用率不可用（nvidia-smi 返回 N/A），驱动可能异常")
			}
			return nil, malformed
		}
		processes := byUUID[fields[1]]
		slices.SortStableFunc(processes, func(a, b process) int { return cmp.Compare(b.memory, a.memory) })
		result = append(result, gpu{
			index: index, uuid: fields[1], name: fields[2],
			utilization: int(math.Round(*util)),
			used:        int(math.Round(*used)), total: int(math.Round(*total)),
			temperature: metric(fields[6]), watts: metric(fields[7]), limit: metric(fields[8]),
			processes: processes,
		})
	}
	if len(result) == 0 {
		return nil, errors.New("没有读到 GPU 数据")
	}
	slices.SortFunc(result, func(a, b gpu) int { return cmp.Compare(a.index, b.index) })
	return result, nil
}

func (g gpu) detail() string {
	var s strings.Builder
	fmt.Fprintf(&s, "GPU %d · %s\n%s · 利用率 %d%%\n显存 %.1f / %.1f GiB", g.index, g.name, activityNames[g.activity()], g.utilization, float64(g.used)/1024, float64(g.total)/1024)
	if g.temperature != nil {
		fmt.Fprintf(&s, "\n温度 %.0f °C", *g.temperature)
	}
	if g.watts != nil {
		fmt.Fprintf(&s, "\n功耗 %.0f W", *g.watts)
		if g.limit != nil {
			fmt.Fprintf(&s, " / %.0f W", *g.limit)
		}
	}
	for _, p := range g.processes[:min(len(g.processes), 6)] {
		fmt.Fprintf(&s, "\n%s · %s · PID %d", p.owner, p.name, p.pid)
		if p.memory >= 0 {
			fmt.Fprintf(&s, " · %.1f GiB", float64(p.memory)/1024)
		}
	}
	if len(g.processes) > 6 {
		fmt.Fprintf(&s, "\n另有 %d 个进程", len(g.processes)-6)
	}
	return s.String()
}
