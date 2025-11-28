package processing

import (
	"os/exec"
)

func Transcode(input, output string) error {
	cmd := exec.Command(
		"ffmpeg", "-y",
		"-i", input,
		"-c:v", "libx264",
		"-preset", "fast",
		"-c:a", "aac",
		output,
	)
	return cmd.Run()
}

func GetThumbnail(input, output string) error {
	cmd := exec.Command(
		"ffmpeg", "-y",
		"-i", input,
		"-ss", "00:00:02.000",
		"-vframes", "1",
		output,
	)
	return cmd.Run()
}

func IsAvailable() error {
	_, err := exec.LookPath("ffmpeg")
	return err
}
