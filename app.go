package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// App struct
type App struct {
	ctx          context.Context
	recordingCmd *exec.Cmd
	tempDir      string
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
	log.Println("애플리케이션 시작. 블랙박스 녹화를 백그라운드에서 시작합니다.")
	go a.startJadongStufferRecording()
}

// shutdown
func (a *App) shutdown(ctx context.Context) {
	log.Println("애플리케이션 종료. 녹화 프로세스를 중지합니다.")
	if a.recordingCmd != nil && a.recordingCmd.Process != nil {
		if err := a.recordingCmd.Process.Kill(); err != nil {
			log.Println("FFmpeg 프로세스 종료 실패:", err)
		}
	}
	log.Println("임시 파일 정리:", a.tempDir)
	if err := os.RemoveAll(a.tempDir); err != nil {
		log.Println("임시 디렉터리 삭제 실패:", err)
	}
}

// // startJadongStufferRecording는 HLS 포맷으로 지속적인 화면 녹화를 시작합니다.
// func (a *App) startJadongStufferRecording() {
// 	playlistPath := filepath.Join(a.tempDir, "stream.m3u8")
// 	segmentPath := filepath.Join(a.tempDir, "segment%03d.ts")

// 	// --- 1. 비디오 입력 설정 (Windows gdigrab) ---
// 	videoArgs := []string{
// 		"-f", "gdigrab",
// 		"-framerate", "15",
// 		"-draw_mouse", "0", // 마우스 커서 숨기기
// 		"-i", "desktop",
// 	}

// 	// --- 2. [FIX] 오디오 입력을 dshow -> wasapi로 변경 ---
// 	// "loopback"은 "현재 기본 출력 장치(스피커)에서 나오는 소리"를 의미하는
// 	// wasapi의 특수 키워드입니다. 장치 이름이 필요 없어 모든 PC에서 작동합니다.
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

// 	// (이하 로직은 기존과 동일)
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

// startJadongStufferRecording는 HLS 포맷으로 지속적인 화면 녹화를 시작합니다.
func (a *App) startJadongStufferRecording() {
	playlistPath := filepath.Join(a.tempDir, "stream.m3u8")
	segmentPath := filepath.Join(a.tempDir, "segment%03d.ts")

	// --- 1. 비디오 입력 설정 (gdigrab) ---
	videoArgs := []string{
		"-f", "gdigrab",
		"-framerate", "15",
		"-draw_mouse", "0", // 마우스 커서 숨기기
		"-i", "desktop",
	}

	// // --- 2. [FIX] 오디오 입력을 wasapi -> dshow로 변경 ---
	// // [중요] "YOUR_AUDIO_DEVICE_NAME"을 1단계에서 찾은 "스테레오 믹스" 장치명으로 변경하세요.
	// // 예: "스테레오 믹스 (Realtek(R) Audio)"
	// audioDeviceName := "마이크 배열(Realtek(R) Audio)" // <--- [중요] 이 부분을 수정하세요!

	// audioArgs := []string{
	// 	"-f", "dshow",
	// 	"-i", "audio=" + audioDeviceName,
	// }

	// --- 3. HLS 출력 설정 ---
	hlsArgs := []string{
		// 비디오 코덱 (2초 간격)
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-preset", "ultrafast",
		"-tune", "zerolatency",
		"-g", "30",
		"-keyint_min", "30",
		"-sc_threshold", "0",

		// 오디오 코덱 (AAC)
		"-c:a", "aac",
		"-b:a", "128k",
		"-ac", "2", // 스테레오

		// HLS 설정 (2초*30개 = 1분)
		"-f", "hls",
		"-hls_time", "2",
		"-hls_list_size", "30",
		"-hls_flags", "delete_segments",
		"-hls_segment_filename", segmentPath,
		playlistPath,
	}

	// --- 4. 모든 인자 결합 ---
	var cmdArgs []string
	cmdArgs = append(cmdArgs, videoArgs...) // 비디오 입력
	// cmdArgs = append(cmdArgs, audioArgs...) // 오디오 입력
	cmdArgs = append(cmdArgs, hlsArgs...) // 출력 설정

	a.recordingCmd = exec.Command("ffmpeg", cmdArgs...)
	
	a.recordingCmd.Stderr = os.Stderr
	a.recordingCmd.Stdout = os.Stdout

	log.Println("FFmpeg 녹화 시작 시도:", a.recordingCmd.String())
	if err := a.recordingCmd.Start(); err != nil {
		log.Println("FFmpeg 녹화 Start() 실패:", err)
		return
	}

	log.Printf("FFmpeg 녹화 프로세스 시작됨 (PID: %d). Wait() 대기...", a.recordingCmd.Process.Pid)
	if err := a.recordingCmd.Wait(); err != nil {
		log.Println("FFmpeg 녹화 Wait() 종료 (프로세스 중지됨):", err)
	} else {
		log.Println("FFmpeg 녹화가 정상적으로 종료되었습니다.")
	}
}

// =================================================================
// [최종] Capture 함수 (스냅샷 방식)
// =================================================================
func (a *App) Capture() string {
	log.Println("캡처 신호 (1/4) - HLS 파일 스냅샷 생성 시작")

	// 1. 원본 소스 경로
	srcDir := a.tempDir
	srcPlaylist := filepath.Join(srcDir, "stream.m3u8")

	// 원본 m3u8 파일이 있는지 먼저 확인
	if _, err := os.Stat(srcPlaylist); os.IsNotExist(err) {
		log.Println("캡처 실패: 원본 stream.m3u8 파일이 없습니다. (녹화가 아직 시작되지 않음)")
		return "캡처 실패: 아직 녹화가 준비되지 않았습니다. 10초 후에 다시 시도해 주세요."
	}

	// 2. 고유한 스냅샷(임시) 폴더 생성
	captureTimestamp := time.Now().Format("20060102150405")
	snapshotDir := filepath.Join(os.TempDir(), fmt.Sprintf("jadong_stuffer_capture_%s", captureTimestamp))
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		log.Println("캡처 실패: 스냅샷 폴더 생성 실패:", err)
		return "캡처 실패: 스냅샷 폴더 생성에 실패했습니다."
	}
	// [중요] 캡처가 끝나면(성공하든 실패하든) 스냅샷 폴더 자동 삭제
	defer os.RemoveAll(snapshotDir)

	// 3. HLS 파일(.m3u8, .ts)을 스냅샷 폴더로 "복사"
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		log.Println("캡처 실패: 원본 임시 폴더 읽기 실패:", err)
		return "캡처 실패: 원본 폴더를 읽을 수 없습니다."
	}

	copiedFiles := 0
	for _, e := range entries {
		// .ts 파일과 stream.m3u8 파일만 복사
		if !e.IsDir() && (strings.HasSuffix(e.Name(), ".ts") || e.Name() == "stream.m3u8") {
			srcFile := filepath.Join(srcDir, e.Name())
			destFile := filepath.Join(snapshotDir, e.Name())

			// 파일 복사
			if err := copyFile(srcFile, destFile); err != nil {
				// 녹화 프로세스가 파일을 삭제하는 타이밍과 겹칠 수 있음 (정상)
				log.Println("경고: HLS 파일 복사 실패(무시):", err)
			} else {
				copiedFiles++
			}
		}
	}
	log.Printf("%d개의 HLS 파일을 스냅샷 폴더로 복사 완료", copiedFiles)
	if copiedFiles == 0 {
		return "캡처 실패: 복사할 HLS 파일이 없습니다."
	}

	// 4. [핵심] 복사된 m3u8 파일에 "ENDLIST" 태그 추가 (데드락 방지)
	copiedPlaylistPath := filepath.Join(snapshotDir, "stream.m3u8")
	f, err := os.OpenFile(copiedPlaylistPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("캡처 실패: 스냅샷 m3u8 파일 열기 실패:", err)
		return "캡처 실패: 스냅샷 m3u8 파일을 열 수 없습니다."
	}
	if _, err := f.WriteString("\n#EXT-X-ENDLIST\n"); err != nil {
		f.Close()
		log.Println("캡처 실패: 스냅샷 m3u8에 ENDLIST 쓰기 실패:", err)
		return "캡처 실패: 스냅샷 m3u8 파일에 쓰기 실패"
	}
	f.Close()

	// 5. 저장할 최종 경로 설정
	userVideoDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Sprintf("사용자 홈 디렉터리 찾기 실패: %v", err)
	}
	saveDir := filepath.Join(userVideoDir, "Videos", "JadongStuffer")
	os.MkdirAll(saveDir, 0755)
	filename := fmt.Sprintf("capture_%s.mp4", time.Now().Format("2006-01-02_15-04-05"))
	savePath := filepath.Join(saveDir, filename)

	// 6. [안전] 스냅샷 폴더의 m3u8을 상대로 FFmpeg 병합 실행
	log.Println("캡처 신호 (2/4) - 파일 병합 시작 (스냅샷 대상)")
	cmd := exec.Command("ffmpeg",
		"-i", copiedPlaylistPath, // 복사본을 읽음
		"-c", "copy",
		"-movflags", "+faststart",
		"-y",
		savePath,
	)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	var mergeErr error
	if err := cmd.Run(); err != nil { // 병합이 끝날 때까지 대기
		log.Println("캡처 저장 실패:", err)
		mergeErr = err
	}

	// 7. [변경] 녹화 재시작 로직이 *필요 없음*
	log.Println("캡처 신호 (3/4) - 병합 완료")

	// 8. 최종 결과 반환
	if mergeErr != nil {
		return fmt.Sprintf("저장 실패: %v", mergeErr)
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