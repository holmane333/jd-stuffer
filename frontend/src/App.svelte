<script>
  import { onMount } from 'svelte';
  
  // wailsjs/go/main/App.js에서 Go 함수를 자동으로 불러옵니다.
  // (wails dev 실행 시 자동 생성됨)
  import { Capture } from '../wailsjs/go/main/App';

  let message = "백그라운드에서 녹화가 실행 중입니다.";
  let isCapturing = false;

  // "캡처" 버튼을 눌렀을 때 실행될 함수
  async function handleCapture() {
    isCapturing = true;
    message = "저장 중... (최대 1분 소요)";

    try {
      // Go의 App.Capture() 함수 호출
      const result = await Capture();
      message = result;
    } catch (err) {
      message = "캡처 오류: " + err;
    } finally {
      isCapturing = false;
    }
  }

  // 앱이 시작될 때 메시지 설정
  onMount(() => {
    message = "백그라운드에서 녹화가 실행 중입니다.";
  });

</script>

<main>
  <div class="container">
    <h1>🖥️ Jadong Stuffer 캡처</h1>
    <p>이 프로그램은 백그라운드에서 항상 화면을 녹화합니다.</p>
    
    <button 
      class="capture-button" 
      on:click={handleCapture} 
      disabled={isCapturing}
    >
      {#if isCapturing}
        저장 중...
      {:else}
        지난 1분 캡처하기
      {/if}
    </button>
    
    <p class="message">{message}</p>
  </div>
</main>

<style>
  main {
    display: flex;
    justify-content: center;
    align-items: center;
    height: 100vh;
    text-align: center;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
  }
  .container {
    max-width: 400px;
    padding: 20px;
  }
  .capture-button {
    font-size: 16px;
    padding: 12px 24px;
    border: none;
    border-radius: 8px;
    background-color: #ff4500;
    color: white;
    cursor: pointer;
    transition: background-color 0.2s;
  }
  .capture-button:hover {
    background-color: #e03e00;
  }
  .capture-button:disabled {
    background-color: #cccccc;
    cursor: not-allowed;
  }
  .message {
    margin-top: 20px;
    font-size: 14px;
    color: #333;
    word-break: keep-all; /* 메시지가 깨지지 않도록 함 */
  }
</style>