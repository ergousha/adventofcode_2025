package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	inputPath   = "day10/input.txt"
	maxCounters = 60
	maxLineSize = 1 << 20
)

type Button struct {
	indices []int
	mask    uint64
	fanout  int
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, maxLineSize)

	total := 0
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		presses, err := solveMachinePart2(line)
		if err != nil {
			return fmt.Errorf("line %d: %w", lineNum, err)
		}
		total += presses
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	fmt.Println(total)
	return nil
}

func solveMachinePart2(line string) (int, error) {
	targets, buttons, err := parseMachine(line)
	if err != nil {
		return 0, err
	}

	fixedCost, residualTargets, remainingButtons, err := reduceSystem(targets, buttons)
	if err != nil {
		return 0, err
	}

	if allZero(residualTargets) {
		return fixedCost, nil
	}

	positiveMask := uint64(0)
	for i, v := range residualTargets {
		if v > 0 {
			positiveMask |= uint64(1) << uint(i)
		}
	}
	fullMask := fullMaskFor(len(residualTargets))
	zeroMask := fullMask & ^positiveMask

	filtered := make([]Button, 0, len(remainingButtons))
	for _, btn := range remainingButtons {
		if btn.mask&zeroMask != 0 {
			continue
		}
		filtered = append(filtered, btn)
	}
	if len(filtered) == 0 {
		return 0, fmt.Errorf("no admissible buttons remain for residual requirements")
	}

	variableCost, err := searchMinPress(residualTargets, filtered)
	if err != nil {
		return 0, err
	}
	return fixedCost + variableCost, nil
}

func parseMachine(line string) ([]int, []Button, error) {
	startBrace := strings.Index(line, "{")
	endBrace := strings.LastIndex(line, "}")
	if startBrace == -1 || endBrace == -1 || endBrace <= startBrace {
		return nil, nil, fmt.Errorf("missing joltage block")
	}
	targetBlock := line[startBrace+1 : endBrace]
	targetParts := strings.Split(targetBlock, ",")

	targets := make([]int, 0, len(targetParts))
	for _, part := range targetParts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		v, err := strconv.Atoi(part)
		if err != nil {
			return nil, nil, fmt.Errorf("bad target %q: %w", part, err)
		}
		if v < 0 {
			return nil, nil, fmt.Errorf("negative target %d", v)
		}
		targets = append(targets, v)
	}

	if len(targets) == 0 {
		return nil, nil, fmt.Errorf("machine has no counters")
	}
	if len(targets) > maxCounters {
		return nil, nil, fmt.Errorf("too many counters (%d > %d)", len(targets), maxCounters)
	}

	endBracket := strings.LastIndex(line, "]")
	if endBracket == -1 || endBracket >= startBrace {
		return nil, nil, fmt.Errorf("missing button block")
	}
	buttonChunk := line[endBracket+1 : startBrace]

	buttons := make([]Button, 0, 8)
	cursor := 0
	for {
		lp := strings.Index(buttonChunk[cursor:], "(")
		if lp == -1 {
			break
		}
		lp += cursor
		rp := strings.Index(buttonChunk[lp:], ")")
		if rp == -1 {
			return nil, nil, fmt.Errorf("unmatched '(' in button list")
		}
		rp += lp

		content := strings.TrimSpace(buttonChunk[lp+1 : rp])
		if content != "" {
			fields := strings.Split(content, ",")
			indices := make([]int, 0, len(fields))
			var mask uint64
			for _, field := range fields {
				field = strings.TrimSpace(field)
				if field == "" {
					continue
				}
				idx, err := strconv.Atoi(field)
				if err != nil {
					return nil, nil, fmt.Errorf("bad button index %q: %w", field, err)
				}
				if idx < 0 || idx >= len(targets) {
					return nil, nil, fmt.Errorf("button index %d out of range", idx)
				}
				bit := uint64(1) << uint(idx)
				if mask&bit != 0 {
					return nil, nil, fmt.Errorf("duplicate counter %d in button", idx)
				}
				mask |= bit
				indices = append(indices, idx)
			}
			if len(indices) > 0 {
				sort.Ints(indices)
				buttons = append(buttons, Button{
					indices: indices,
					mask:    mask,
					fanout:  len(indices),
				})
			}
		}
		cursor = rp + 1
	}

	return targets, buttons, nil
}

func reduceSystem(targets []int, buttons []Button) (int, []int, []Button, error) {
	numCounters := len(targets)
	residual := append([]int(nil), targets...)

	counterToButtons := make([][]int, numCounters)
	for idx, btn := range buttons {
		for _, counterIdx := range btn.indices {
			counterToButtons[counterIdx] = append(counterToButtons[counterIdx], idx)
		}
	}

	for counterIdx := 0; counterIdx < numCounters; counterIdx++ {
		if residual[counterIdx] > 0 && len(counterToButtons[counterIdx]) == 0 {
			return 0, nil, nil, fmt.Errorf("counter %d has target %d but no buttons touch it", counterIdx, residual[counterIdx])
		}
	}

	active := make([]bool, len(buttons))
	for i := range active {
		active[i] = true
	}

	fixedCost := 0
	changed := true

	for changed {
		changed = false
		for counterIdx := 0; counterIdx < numCounters; counterIdx++ {
			need := residual[counterIdx]
			if need < 0 {
				return 0, nil, nil, fmt.Errorf("counter %d requirement became negative", counterIdx)
			}
			if need == 0 {
				continue
			}
			count := 0
			sole := -1
			for _, buttonIdx := range counterToButtons[counterIdx] {
				if active[buttonIdx] {
					count++
					sole = buttonIdx
					if count > 1 {
						break
					}
				}
			}
			if count == 0 {
				return 0, nil, nil, fmt.Errorf("counter %d still needs %d but no buttons remain", counterIdx, need)
			}
			if count > 1 {
				continue
			}
			active[sole] = false
			fixedCost += need
			for _, idx := range buttons[sole].indices {
				residual[idx] -= need
				if residual[idx] < 0 {
					return 0, nil, nil, fmt.Errorf("forcing button %d overshoots counter %d", sole, idx)
				}
			}
			changed = true
		}
	}

	remaining := make([]Button, 0, len(buttons))
	for idx, ok := range active {
		if ok {
			remaining = append(remaining, buttons[idx])
		}
	}
	return fixedCost, residual, remaining, nil
}

func searchMinPress(targets []int, buttons []Button) (int, error) {
	numCounters := len(targets)
	usable := make([]Button, 0, len(buttons))
	for _, btn := range buttons {
		if len(btn.indices) > 0 {
			usable = append(usable, btn)
		}
	}
	buttons = usable

	if len(buttons) == 0 {
		if allZero(targets) {
			return 0, nil
		}
		return 0, fmt.Errorf("residual requirement exists but no buttons remain")
	}

	coverage := make([]int, numCounters)
	for _, btn := range buttons {
		for _, idx := range btn.indices {
			coverage[idx]++
		}
	}

	for idx := 0; idx < numCounters; idx++ {
		if targets[idx] > 0 && coverage[idx] == 0 {
			return 0, fmt.Errorf("counter %d still needs %d but no buttons remain", idx, targets[idx])
		}
	}

	type scoredButton struct {
		btn   Button
		score float64
	}
	scored := make([]scoredButton, len(buttons))
	for i, btn := range buttons {
		rarity := 0.0
		for _, idx := range btn.indices {
			cov := coverage[idx]
			if cov == 0 {
				cov = 1
			}
			rarity += 1.0 / float64(cov)
		}
		scored[i] = scoredButton{btn: btn, score: rarity}
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			if scored[i].btn.fanout == scored[j].btn.fanout {
				return scored[i].btn.mask > scored[j].btn.mask
			}
			return scored[i].btn.fanout > scored[j].btn.fanout
		}
		return scored[i].score > scored[j].score
	})
	ordered := make([]Button, len(scored))
	for i, sb := range scored {
		ordered[i] = sb.btn
	}

	m := len(ordered)
	suffixMask := make([]uint64, m+1)
	suffixMaxFanout := make([]int, m+1)
	coverageSuffix := make([][]uint16, m+1)
	for i := range coverageSuffix {
		coverageSuffix[i] = make([]uint16, numCounters)
	}
	for i := m - 1; i >= 0; i-- {
		suffixMask[i] = suffixMask[i+1] | ordered[i].mask
		if ordered[i].fanout > suffixMaxFanout[i+1] {
			suffixMaxFanout[i] = ordered[i].fanout
		} else {
			suffixMaxFanout[i] = suffixMaxFanout[i+1]
		}
		copy(coverageSuffix[i], coverageSuffix[i+1])
		for _, idx := range ordered[i].indices {
			coverageSuffix[i][idx]++
		}
	}

	current := make([]int, numCounters)
	best := int(math.MaxInt32)

	var dfs func(idx int, used int)
	dfs = func(idx int, used int) {
		if used >= best {
			return
		}

		remTotal := 0
		maxRem := 0
		var remMask uint64
		for c := 0; c < numCounters; c++ {
			rem := targets[c] - current[c]
			if rem < 0 {
				return
			}
			if rem > 0 {
				remTotal += rem
				if rem > maxRem {
					maxRem = rem
				}
				remMask |= uint64(1) << uint(c)
			}
		}

		if remTotal == 0 {
			if used < best {
				best = used
			}
			return
		}
		if idx == m {
			return
		}
		if remMask&^suffixMask[idx] != 0 {
			return
		}

		maxFanout := suffixMaxFanout[idx]
		if maxFanout == 0 {
			return
		}
		minAdditional := maxRem
		sumLB := (remTotal + maxFanout - 1) / maxFanout
		if sumLB > minAdditional {
			minAdditional = sumLB
		}
		if minAdditional >= best-used {
			return
		}

		btn := ordered[idx]
		maxPress := int(math.MaxInt32)
		for _, counterIdx := range btn.indices {
			rem := targets[counterIdx] - current[counterIdx]
			if rem < 0 {
				return
			}
			if rem < maxPress {
				maxPress = rem
			}
		}
		if maxPress == int(math.MaxInt32) {
			dfs(idx+1, used)
			return
		}

		fixedPress := -1
		for _, counterIdx := range btn.indices {
			rem := targets[counterIdx] - current[counterIdx]
			if coverageSuffix[idx+1][counterIdx] == 0 {
				if rem < 0 {
					return
				}
				if fixedPress == -1 {
					fixedPress = rem
				} else if fixedPress != rem {
					return
				}
			}
		}

		minPress := 0
		if fixedPress != -1 {
			minPress = fixedPress
			maxPress = fixedPress
		}
		if maxPress < minPress {
			return
		}

		for press := maxPress; press >= minPress; press-- {
			newUsed := used + press
			if newUsed >= best {
				continue
			}
			for _, counterIdx := range btn.indices {
				current[counterIdx] += press
			}
			dfs(idx+1, newUsed)
			for _, counterIdx := range btn.indices {
				current[counterIdx] -= press
			}
		}
	}

	dfs(0, 0)
	if best == int(math.MaxInt32) {
		return 0, fmt.Errorf("no solution for residual system")
	}
	return best, nil
}

func fullMaskFor(n int) uint64 {
	if n <= 0 {
		return 0
	}
	if n >= 64 {
		return ^uint64(0)
	}
	return (uint64(1) << uint(n)) - 1
}

func allZero(vals []int) bool {
	for _, v := range vals {
		if v != 0 {
			return false
		}
	}
	return true
}
