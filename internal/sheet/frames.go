package sheet

import (
	"sort"
	"strconv"
	"strings"
)

func parseFrames(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return []int{0}
	}

	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})

	var frames []int
	seen := map[int]bool{}

	for _, part := range fields {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		nums := expandRange(part)
		for _, n := range nums {
			if n >= 0 && !seen[n] {
				frames = append(frames, n)
				seen[n] = true
			}
		}
	}

	if len(frames) == 0 {
		return []int{0}
	}
	sort.Ints(frames)
	return frames
}

// 30           → [30]
// 0..10        → [0 1 2 3 4 5 6 7 8 9]
// 1..5         → [1 2 3 4]
// 0..10..2     → [0 2 4 6 8]
// 10..0..-2    → [10 8 6 4 2]
// 0..100/5     → [0 20 40 60 80]
// 0..100/6     → [0 16 32 48 64 80]
func expandRange(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	if strings.Contains(s, "/") {
		parts := strings.SplitN(s, "/", 2)
		if len(parts) != 2 {
			return nil
		}
		rangePart := strings.TrimSpace(parts[0])
		n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || n <= 0 {
			return nil
		}

		rp := strings.Split(rangePart, "..")
		if len(rp) != 2 {
			return nil
		}
		start, err1 := strconv.Atoi(strings.TrimSpace(rp[0]))
		end, err2 := strconv.Atoi(strings.TrimSpace(rp[1]))
		if err1 != nil || err2 != nil || start < 0 || end < 0 || start >= end {
			return nil
		}

		var result []int
		span := end - start
		for i := range n {
			v := start + (span*i)/n
			result = append(result, v)
		}
		return result
	}

	if !strings.Contains(s, "..") {
		if i, err := strconv.Atoi(s); err == nil && i >= 0 {
			return []int{i}
		}
		return nil
	}

	parts := strings.Split(s, "..")
	if len(parts) < 2 || len(parts) > 3 {
		return nil
	}

	start, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	end, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || start < 0 || end < 0 {
		return nil
	}

	step := 1
	if len(parts) == 3 {
		st, err := strconv.Atoi(strings.TrimSpace(parts[2]))
		if err != nil || st == 0 {
			return nil
		}
		step = st
	}

	var result []int
	if step > 0 {
		for i := start; i < end; i += step {
			result = append(result, i)
		}
	} else {
		for i := start; i > end; i += step {
			result = append(result, i)
		}
	}
	return result
}

func isValidFrames(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}

	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})

	if len(fields) == 0 {
		return false
	}

	for _, part := range fields {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if expandRange(part) == nil {
			return false
		}
	}
	return true
}
