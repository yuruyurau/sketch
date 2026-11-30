package sheet

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func makeContactSheet(pngs []string, outPath, tile, geometry, background, fill string, showLabel bool) error {
	sx, sy := extractSpacing(geometry)
	border := sx
	if sx != sy {
		border = sx + "x" + sy
	}

	montageArgs := []string{
		"montage",
		"-background", background,
		"-geometry", geometry,
		"-tile", tile,
	}

	if showLabel {
		montageArgs = append(montageArgs,
			"-pointsize", "11",
			"-fill", fill,
			"-label", "%f",
		)
	}

	montageArgs = append(montageArgs, pngs...)
	montageArgs = append(montageArgs, "miff:-")

	borderArgs := []string{
		"-",
		"-bordercolor", background,
		"-border", border,
		outPath,
	}

	cmdMontage := exec.Command("magick", montageArgs...)
	cmdBorder := exec.Command("magick", borderArgs...)

	pipe, err := cmdMontage.StdoutPipe()
	if err != nil {
		return err
	}
	cmdBorder.Stdin = pipe
	cmdBorder.Stdout = os.Stdout
	cmdBorder.Stderr = os.Stderr
	cmdMontage.Stderr = os.Stderr

	if err := cmdBorder.Start(); err != nil {
		return err
	}
	if err := cmdMontage.Start(); err != nil {
		return err
	}
	if err := cmdMontage.Wait(); err != nil {
		return err
	}
	return cmdBorder.Wait()
}

func extractSpacing(geometry string) (x, y string) {
	x, y = "0", "0"

	parts := strings.Split(geometry, "+")
	if len(parts) < 2 {
		return
	}

	var nums []string
	for i := len(parts) - 1; i >= 0 && len(nums) < 2; i-- {
		s := strings.TrimSpace(parts[i])
		if s == "" {
			continue
		}
		if _, err := strconv.Atoi(s); err == nil {
			nums = append([]string{s}, nums...)
		}
	}

	if len(nums) >= 1 {
		x = nums[0]
	}
	if len(nums) >= 2 {
		y = nums[1]
	} else if len(nums) == 1 {
		y = nums[0]
	}
	return
}
