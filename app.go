package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"path/filepath"
	"time"
)

// App struct
type App struct {
	ctx            context.Context
	videoRecordCmd *exec.Cmd // 비디오 녹화 프로세스
	audioRecordCmd *exec.Cmd // 오디오 녹화 프로세스
	tempDir        string
}

// NewApp
func NewApp() *App {
	tempDir := filepath.Join(os.TempDir(), "jadong_stuffer")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		log.Fatal("임시 디렉터리 생성 실패:", err)
	}
	return &App{
		tempDir: tempDir,
	}
}

// startup
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	log.Println("애플리케이션 시작. HLS 녹화를 시작합니다.")
	go a.startJadongStufferRecording()
}

// shutdown
func (a *App) shutdown(ctx context.Context) {
	log.Println("애플리케이션 종료. 녹화 프로세스를 중지합니다.")
	
	// 녹화 프로세스 종료
	if a.videoRecordCmd != nil && a.videoRecordCmd.Process != nil {
		if err := a.videoRecordCmd.Process.Kill(); err != nil {
			log.Println("FFmpeg 프로세스 종료 실패:", err)
		}
	}
	
	// FFmpeg가 파일을 닫을 시간을 줌
	time.Sleep(500 * time.Millisecond)
	
	log.Println("임시 파일 정리:", a.tempDir)
	if err := os.RemoveAll(a.tempDir); err != nil {
		log.Println("임시 디렉터리 삭제 실패:", err)
	} else {
		log.Println("임시 파일 정리 완료")
	}
}

// startJadongStufferRecording는 HLS 방식으로 화면과 오디오를 녹화합니다
func (a *App) startJadongStufferRecording() {
	playlistPath := filepath.Join(a.tempDir, "stream.m3u8")
	segmentPath := filepath.Join(a.tempDir, "segment%03d.ts")

	// FFmpeg 경로 설정
	ffmpegPath := "ffmpeg"
	if localPath := filepath.Join("ffmpeg-7.1.1-full_build", "bin", "ffmpeg.exe"); fileExists(localPath) {
		ffmpegPath = localPath
	}

	args := []string{
		// 비디오 입력
		"-f", "gdigrab",
		"-framerate", "10",
		"-i", "desktop",

		// 오디오 입력 (VB-CABLE)
		"-f", "dshow",
		"-i", "audio=CABLE Output(VB-Audio Virtual Cable)",

		// 비디오 인코딩 (성능 최적화)
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", "32",
		"-vf", "scale=960:540",
		"-pix_fmt", "yuv420p",
		"-g", "20", // GOP (10fps * 2초)

		// 오디오 인코딩
		"-c:a", "aac",
		"-b:a", "128k",
		"-ac", "2",

		// HLS 설정 (최근 30개만 유지, 오래된 것 자동 삭제)
		"-f", "hls",
		"-hls_time", "2",
		"-hls_list_size", "30",          // m3u8에 최근 30개만 유지 (60초분)
		"-hls_flags", "delete_segments", // m3u8에서 제거된 세그먼트 자동 삭제
		"-hls_segment_filename", segmentPath,
		playlistPath,
	}

	a.videoRecordCmd = exec.Command(ffmpegPath, args...)
	a.videoRecordCmd.Stderr = os.Stderr
	a.videoRecordCmd.Stdout = os.Stdout

	log.Println("HLS 녹화 시작:", playlistPath)
	if err := a.videoRecordCmd.Start(); err != nil {
		log.Println("HLS 녹화 Start() 실패:", err)
		return
	}

	log.Printf("HLS 녹화 프로세스 시작됨 (PID: %d)", a.videoRecordCmd.Process.Pid)
	if err := a.videoRecordCmd.Wait(); err != nil {
		log.Println("HLS 녹화 종료:", err)
	} else {
		log.Println("HLS 녹화가 정상적으로 종료되었습니다.")
	}
}

// fileExists 헬퍼 함수
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// startJadongStufferRecording는 HLS 포맷으로 지속적인 화면 녹화를 시작합니다.
// func (a *App) startJadongStufferRecording() {
// 	playlistPath := filepath.Join(a.tempDir, "stream.m3u8")
// 	segmentPath := filepath.Join(a.tempDir, "segment%03d.ts")

// 	// --- 1. 비디오 입력 설정 (gdigrab) ---
// 	videoArgs := []string{
// 		"-f", "gdigrab",
// 		"-framerate", "15",
// 		"-draw_mouse", "0", // 마우스 커서 숨기기
// 		"-i", "desktop",
// 	}

// 	// // --- 2. [FIX] 오디오 입력을 wasapi -> dshow로 변경 ---
// 	// // [중요] "YOUR_AUDIO_DEVICE_NAME"을 1단계에서 찾은 "스테레오 믹스" 장치명으로 변경하세요.
// 	// // 예: "스테레오 믹스 (Realtek(R) Audio)"
// 	// audioDeviceName := "마이크 배열(Realtek(R) Audio)" // <--- [중요] 이 부분을 수정하세요!

// 	// audioArgs := []string{
// 	// 	"-f", "dshow",
// 	// 	"-i", "audio=" + audioDeviceName,
// 	// }
// 	audioArgs := []string{
// 		"-f", "wasapi",
// 		"-i", "loopback", // "스테레오 믹스" 대신 사용
// 	}

// 	// --- 3. HLS 출력 설정 ---
// 	hlsArgs := []string{
// 		// 비디오 코덱 (2초 간격)
// 		"-c:v", "libx264",
// 		"-pix_fmt", "yuv420p",
// 		"-preset", "ultrafast",
// 		"-tune", "zerolatency",
// 		"-g", "30",
// 		"-keyint_min", "30",
// 		"-sc_threshold", "0",

// 		// 오디오 코덱 (AAC)
// 		"-c:a", "aac",
// 		"-b:a", "128k",
// 		"-ac", "2", // 스테레오

// 		// HLS 설정 (2초*30개 = 1분)
// 		"-f", "hls",
// 		"-hls_time", "2",
// 		"-hls_list_size", "30",
// 		"-hls_flags", "delete_segments",
// 		"-hls_segment_filename", segmentPath,
// 		playlistPath,
// 	}

// 	// --- 4. 모든 인자 결합 ---
// 	var cmdArgs []string
// 	cmdArgs = append(cmdArgs, videoArgs...) // 비디오 입력
// 	cmdArgs = append(cmdArgs, audioArgs...) // 오디오 입력
// 	cmdArgs = append(cmdArgs, hlsArgs...) // 출력 설정

// 	a.recordingCmd = exec.Command("ffmpeg", cmdArgs...)
	
// 	a.recordingCmd.Stderr = os.Stderr
// 	a.recordingCmd.Stdout = os.Stdout

// 	log.Println("FFmpeg 녹화 시작 시도:", a.recordingCmd.String())
// 	if err := a.recordingCmd.Start(); err != nil {
// 		log.Println("FFmpeg 녹화 Start() 실패:", err)
// 		return
// 	}

// 	log.Printf("FFmpeg 녹화 프로세스 시작됨 (PID: %d). Wait() 대기...", a.recordingCmd.Process.Pid)
// 	if err := a.recordingCmd.Wait(); err != nil {
// 		log.Println("FFmpeg 녹화 Wait() 종료 (프로세스 중지됨):", err)
// 	} else {
// 		log.Println("FFmpeg 녹화가 정상적으로 종료되었습니다.")
// 	}
// }

// Capture 함수 - HLS 스트림에서 최근 60초(30개 세그먼트)를 MP4로 저장
func (a *App) Capture() string {
	log.Println("캡처 시작 - HLS 스트림에서 최근 60초 추출")

	// 1. m3u8 파일 확인
	playlistPath := filepath.Join(a.tempDir, "stream.m3u8")
	if _, err := os.Stat(playlistPath); os.IsNotExist(err) {
		log.Println("캡처 실패: stream.m3u8 파일이 없습니다.")
		return "캡처 실패: 녹화가 아직 시작되지 않았습니다. 잠시 후 다시 시도해 주세요."
	}

	// 2. m3u8 파일 읽기
	content, err := os.ReadFile(playlistPath)
	if err != nil {
		log.Println("m3u8 읽기 실패:", err)
		return fmt.Sprintf("캡처 실패: %v", err)
	}

	// 3. 세그먼트 파일 목록 추출
	lines := strings.Split(string(content), "\n")
	var segments []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			// 세그먼트 파일명
			segments = append(segments, line)
		}
	}

	if len(segments) == 0 {
		return "캡처 실패: 녹화된 세그먼트가 없습니다. 잠시 후 다시 시도해 주세요."
	}

	log.Printf("총 %d개 세그먼트 발견", len(segments))

	// 4. m3u8에 있는 모든 세그먼트 사용 (hls_list_size로 이미 30개로 제한됨)
	selectedSegments := segments

	log.Printf("병합할 세그먼트: %d개 (약 %d초)", len(selectedSegments), len(selectedSegments)*2)

	// 5. 스냅샷 폴더 생성 및 세그먼트 복사
	captureTimestamp := time.Now().Format("20060102150405")
	snapshotDir := filepath.Join(os.TempDir(), fmt.Sprintf("jadong_stuffer_capture_%s", captureTimestamp))
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		return fmt.Sprintf("캡처 실패: %v", err)
	}
	defer os.RemoveAll(snapshotDir)

	// 6. 선택된 세그먼트 복사 및 리스트 파일 생성
	listFile := filepath.Join(snapshotDir, "filelist.txt")
	f, err := os.Create(listFile)
	if err != nil {
		return fmt.Sprintf("캡처 실패: %v", err)
	}

	for _, seg := range selectedSegments {
		srcPath := filepath.Join(a.tempDir, seg)
		if _, err := os.Stat(srcPath); err == nil {
			// 절대 경로로 변환
			absPath, _ := filepath.Abs(srcPath)
			absPath = filepath.ToSlash(absPath)
			fmt.Fprintf(f, "file '%s'\n", absPath)
		}
	}
	f.Close()

	// 7. 저장 경로 설정
	userVideoDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Sprintf("사용자 홈 디렉터리 찾기 실패: %v", err)
	}
	saveDir := filepath.Join(userVideoDir, "Videos", "JadongStuffer")
	os.MkdirAll(saveDir, 0755)
	filename := fmt.Sprintf("capture_%s.mp4", time.Now().Format("2006-01-02_15-04-05"))
	savePath := filepath.Join(saveDir, filename)

	// 8. FFmpeg concat으로 병합
	log.Println("FFmpeg 병합 시작...")
	cmd := exec.Command("ffmpeg",
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
		"-c", "copy",
		"-movflags", "+faststart",
		"-y",
		savePath,
	)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		log.Println("병합 실패:", err)
		return fmt.Sprintf("병합 실패: %v", err)
	}

	log.Println("캡처 성공:", savePath)
	return fmt.Sprintf("캡처 성공! '%s'에 저장되었습니다.", savePath)
}

// --- 헬퍼 함수: 파일 복사 ---
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}
	return destFile.Sync()
}

// --- 헬퍼 함수: 가장 최근 파일 찾기 ---
func findLatestFile(files []string) string {
	if len(files) == 0 {
		return ""
	}
	
	latest := files[0]
	latestTime := time.Time{}
	
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		if info.ModTime().After(latestTime) {
			latestTime = info.ModTime()
			latest = f
		}
	}
	
	return latest
}

// --- 헬퍼 함수: 가장 오래된 파일 찾기 ---
func findOldestFile(files []string) string {
	if len(files) == 0 {
		return ""
	}
	
	oldest := files[0]
	oldestTime := time.Now().Add(24 * time.Hour) // 미래 시간으로 초기화
	
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		if info.ModTime().Before(oldestTime) {
			oldestTime = info.ModTime()
			oldest = f
		}
	}
	
	return oldest
}

// --- 헬퍼 함수: 파일 수정 시간 순으로 정렬 ---
func sortFilesByModTime(files []string) {
	// 파일 수정 시간 순으로 정렬 (오래된 것부터)
	for i := 0; i < len(files)-1; i++ {
		for j := i + 1; j < len(files); j++ {
			info1, err1 := os.Stat(files[i])
			info2, err2 := os.Stat(files[j])
			if err1 == nil && err2 == nil {
				if info1.ModTime().After(info2.ModTime()) {
					files[i], files[j] = files[j], files[i]
				}
			}
		}
	}
}

// --- 헬퍼 함수: 여러 파일을 concat으로 병합 ---
func concatFiles(inputFiles []string, outputFile string, fileType string) error {
	if len(inputFiles) == 0 {
		return fmt.Errorf("병합할 파일이 없습니다")
	}

	// 파일이 1개면 그냥 복사
	if len(inputFiles) == 1 {
		log.Printf("%s 파일 1개만 있음 - 복사합니다", fileType)
		return copyFile(inputFiles[0], outputFile)
	}

	// concat demuxer용 파일 리스트 생성
	listFile := filepath.Join(filepath.Dir(outputFile), fmt.Sprintf("%s_list.txt", fileType))
	f, err := os.Create(listFile)
	if err != nil {
		return err
	}
	defer os.Remove(listFile) // 완료 후 삭제

	for _, file := range inputFiles {
		// 절대 경로로 변환
		absPath, _ := filepath.Abs(file)
		// Windows 경로를 슬래시로 변환
		absPath = filepath.ToSlash(absPath)
		fmt.Fprintf(f, "file '%s'\n", absPath)
	}
	f.Close()

	// FFmpeg concat demuxer로 병합
	log.Printf("%s 파일 %d개 병합 시작...", fileType, len(inputFiles))
	cmd := exec.Command("ffmpeg",
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
		"-c", "copy",
		"-y",
		outputFile,
	)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	return cmd.Run()
}