import { useEffect, useRef, useState } from 'react';
import { Tooltip } from 'antd';
import { Video } from 'lucide-react';
import { useTranslation } from 'react-i18next';

export const Recorder = () => {
  const { t } = useTranslation();
  const videoElement = document.getElementById('screen') as HTMLVideoElement;
  const [isRecording, setIsRecording] = useState(false);
  const [elapsedMs, setElapsedMs] = useState(0);
  const mediaRecorderRef = useRef<MediaRecorder>();
  const fileWritableRef = useRef<FileSystemWritableFileStream | null>(null);
  const writeQueueRef = useRef<Promise<void>>(Promise.resolve());
  const timerRef = useRef<number | null>(null);
  const startTimeRef = useRef<number>(0);
  const mountedRef = useRef(true);

  const stopTimer = () => {
    if (timerRef.current !== null) {
      window.clearInterval(timerRef.current);
      timerRef.current = null;
    }
  };

  const startTimer = () => {
    stopTimer();
    startTimeRef.current = Date.now();
    setElapsedMs(0);
    timerRef.current = window.setInterval(() => {
      setElapsedMs(Date.now() - startTimeRef.current);
    }, 1000);
  };

  useEffect(() => {
    return () => {
      mountedRef.current = false;
      stopTimer();

      const recorder = mediaRecorderRef.current;
      if (recorder && recorder.state !== 'inactive') {
        // onstop awaits the pending writes and closes the file.
        recorder.stop();
        return;
      }
      if (fileWritableRef.current) {
        void fileWritableRef.current.close();
        fileWritableRef.current = null;
      }
    };
  }, []);

  const formatElapsed = (ms: number) => {
    const totalSeconds = Math.floor(ms / 1000);
    const minutes = Math.floor(totalSeconds / 60);
    const seconds = totalSeconds % 60;
    return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
  };

  const handleStartRecording = async () => {
    const stream = (videoElement as any).captureStream();
    if (!stream) {
      return;
    }

    try {
      const handle = await (window as any).showSaveFilePicker({
        suggestedName: `recording-${new Date().toISOString().slice(0, 19).replace(/:/g, '-')}.webm`,
        types: [
          {
            description: 'Sipeed NanoKVM Recorder',
            accept: { 'video/webm': ['.webm'] }
          }
        ]
      });

      const writable = await handle.createWritable();
      if (!mountedRef.current) {
        await writable.close();
        return;
      }
      fileWritableRef.current = writable;

      const recorder = new MediaRecorder(stream, {
        mimeType: 'video/webm'
      });

      writeQueueRef.current = Promise.resolve();
      recorder.ondataavailable = (event) => {
        if (!event.data || event.data.size === 0) return;
        const writable = fileWritableRef.current;
        if (!writable) {
          recorder.stop();
          return;
        }
        writeQueueRef.current = writeQueueRef.current.then(async () => {
          await writable.write(event.data);
        });
      };

      recorder.onstop = async () => {
        await writeQueueRef.current;
        if (fileWritableRef.current) {
          await fileWritableRef.current.close();
          fileWritableRef.current = null;
        }
        stopTimer();
        if (mountedRef.current) {
          setElapsedMs(0);
          setIsRecording(false);
        }
      };

      recorder.start(1000);
      mediaRecorderRef.current = recorder;
      setIsRecording(true);
      startTimer();
    } catch (err) {
      console.error(err);
    }
  };

  const handleStopRecording = () => {
    const recorder = mediaRecorderRef.current;
    if (recorder && recorder.state !== 'inactive') {
      recorder.stop();
      stopTimer();
      setElapsedMs(0);
      setIsRecording(false);
    }
  };

  return (
    <Tooltip
      title={isRecording ? t('recorder.toggleStop') : t('recorder.toggleStart')}
      placement="bottom"
      mouseEnterDelay={0.6}
    >
      <div
        className={`flex h-[28px] cursor-pointer items-center justify-center rounded p-1 text-white hover:bg-neutral-700/70 ${'showSaveFilePicker' in window ? '' : 'pointer-events-none'}`}
        onClick={isRecording ? handleStopRecording : handleStartRecording}
      >
        <Video className={isRecording ? 'animate-pulse text-red-400' : ''} size={18} />
        {isRecording && (
          <span className="p-1 text-xs text-red-300">{formatElapsed(elapsedMs)}</span>
        )}
      </div>
    </Tooltip>
  );
};
