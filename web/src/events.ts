// The API emits LF-delimited data frames and comment heartbeats.
export function watchProject(
  token: string,
  project: number,
  sync: () => Promise<void>,
  setStatus: (status: string) => void,
) {
  let stopped = false;
  let retry: number;
  let delay = 1000;
  let controller: AbortController;

  async function connect() {
    controller = new AbortController();
    const { signal } = controller;
    const timeout = () => window.setTimeout(() => controller.abort(), 30000);
    let watchdog = timeout();
    try {
      const response = await fetch("/v1/projects/" + project + "/events", {
        headers: { Authorization: "Bearer " + token },
        signal,
      });
      if (stopped) return;
      if ([401, 403, 404].includes(response.status)) {
        setStatus("Live access unavailable. Sign in again.");
        return;
      }
      if (!response.ok || !response.body) throw new Error();
      const reader = response.body
        .pipeThrough(new TextDecoderStream())
        .getReader();
      let buffer = "";
      while (!signal.aborted) {
        const { done, value } = await reader.read();
        if (done) break;
        clearTimeout(watchdog);
        watchdog = timeout();
        const frames = (buffer + value).split("\n\n");
        buffer = frames.pop()!;
        if (frames.some((frame) => frame.startsWith("data:"))) {
          await sync();
          if (stopped) return;
          setStatus("");
          delay = 1000;
        }
      }
    } catch {
      // Reopening the stream also retries a failed snapshot.
    } finally {
      clearTimeout(watchdog);
      controller.abort();
    }
    if (!stopped) {
      setStatus("Reconnecting to live updates…");
      retry = window.setTimeout(connect, delay);
      delay = Math.min(delay * 2, 15000);
    }
  }

  void connect();
  return () => {
    stopped = true;
    clearTimeout(retry);
    controller.abort();
  };
}
