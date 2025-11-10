package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// App 객체 생성
	app := NewApp() // (app.go에 정의된 NewApp() 함수)

	// 애플리케이션 생성
	err := wails.Run(&options.App{
		Title:  "Jadong Stuffer", // 앱 제목
		Width:  480,
		Height: 320,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		
		// --- [중요] 이 부분을 추가하거나 수정하세요 ---
		OnStartup:  app.startup,  // app.go의 startup 함수 연결
		OnShutdown: app.shutdown, // app.go의 shutdown 함수 연결
		Bind: []interface{}{
			app,
		},
		// --- 여기까지 ---
	})

	if err != nil {
		println("Error:", err.Error())
	}
}