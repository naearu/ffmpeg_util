package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("영상 파일을 실행 파일에 드래그 앤 드롭하세요.")
		return
	}

	inputPath := os.Args[1]
	ext := filepath.Ext(inputPath)
	base := strings.TrimSuffix(filepath.Base(inputPath), ext)
	outPath := filepath.Join(filepath.Dir(inputPath), base+"_h264.mp4")

	// Check if output file already exists and modify the name if necessary
	for i := 1; ; i++ {
		if _, err := os.Stat(outPath); os.IsNotExist(err) {
			// File doesn't exist, we can use this path
			break
		}

		// File exists, modify outPath with a number
		outPath = filepath.Join(filepath.Dir(inputPath), fmt.Sprintf("%s_h264(%d).mp4", base, i))
	}
	ffmpegPath := filepath.Join(filepath.Dir(os.Args[0]), "ffmpeg.exe")

	// -threads 0 옵션은 모든 가용 CPU 코어를 사용하도록 설정함
	cmd := exec.Command(ffmpegPath, "-i", inputPath, "-c:v", "libx264", "-crf", "18", "-preset", "slow", "-threads", "0", "-c:a", "aac", "-b:a", "128k", "-b:v", "2000k", outPath)
	// cmd := exec.Command(ffmpegPath, "-i", inputPath, "-c:v", "libx264", "-preset", "medium", "-crf", "23", outPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("변환 중: %s → %s\n", inputPath, outPath)
	if err := cmd.Run(); err != nil {
		fmt.Printf("변환 실패: %v\n", err)
		return
	}

	fmt.Println("파일 변환 작업이 완료되었습니다.")
	fmt.Print("창을 닫거나 Enter 키를 누르세요...")

	fmt.Scanln()

}
