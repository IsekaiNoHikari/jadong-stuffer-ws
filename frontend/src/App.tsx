import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { StartRecording, StopRecording, KillRecording, IsRecording } from "../wailsjs/go/main/App";
import { recorder } from "../wailsjs/go/models";
type StartOptions = recorder.StartOptions;

export default function App() {
  const [running, setRunning] = useState(false);
  const [logs, setLogs] = useState<string[]>([]);

  useEffect(() => {
    const onLog = (line: any) => {
      setLogs(prev => [...prev.slice(-400), String(line)]);
    };
    Events.On("recorder:log", onLog);
    (async () => setRunning(await IsRecording()))();
    return () => {
      Events.Off("recorder:log"); // 콜백 인자 없이 쓰는 시그니처가 안전
    };
  }, []);

  const start = async () => {
    const opts: StartOptions = {
      OutputPath: "",
      FPS: 30,
      WithAudio: false,
      AudioDevice: "",
      FFmpegPath: "",
      Region: "full",
    };
    try {
      await StartRecording(opts);
      setRunning(true);
    } catch (e: any) {
      setLogs(p => [...p, `start error: ${e?.message ?? String(e)}`]);
      setRunning(await IsRecording());
    }
  };

  const stop = async () => { try { await StopRecording(); } finally { setRunning(false); } };
  const kill = async () => { try { await KillRecording(); } finally { setRunning(false); } };

  return (
    <div style={{ padding: 16 }}>
      <h1>Screen Recorder (Wails + ffmpeg)</h1>
      {!running ? (
        <button onClick={start}>Start</button>
      ) : (
        <>
          <button onClick={stop}>Stop</button>
          <button onClick={kill}>Kill</button>
        </>
      )}
      <pre style={{ border: "1px solid #ccc", padding: 8, maxHeight: 320, overflow: "auto" }}>
        {logs.join("\n")}
      </pre>
    </div>
  );
}
